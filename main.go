package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"qr-menu/db"
	"qr-menu/logger"
	"qr-menu/pkg/app"
	pkgmw "qr-menu/pkg/middleware"

	"github.com/gigliofr/gokit/analyticsx"
	"github.com/gigliofr/gokit/logx"
	"github.com/gigliofr/gokit/httpx"
	"github.com/gigliofr/gokit/notifyx"
)

func main() {
	// Inizializza il logger PRIMA di tutto
	logLevel := logger.INFO
	if lvl := os.Getenv("LOG_LEVEL"); lvl == "DEBUG" {
		logLevel = logger.DEBUG
	}
	
	// Su Railway/Cloud usa directory temporanea, in locale usa ./logs
	logDir := "./logs"
	if os.Getenv("PORT") != "" {
		// In produzione (Railway) usa /tmp per i log
		logDir = "/tmp/logs"
	}
	
	// Log JSON in produzione con email, IP e token mascherati (gokit/logx):
	// passano da qui log.Printf e il logger interno.
	logx.Setup("qr-menu")
	if err := logger.Init(logLevel, logDir); err != nil {
		log.Printf("⚠️ Errore nell'inizializzazione del logger: %v (continuo con log.Println)", err)
	}
	defer logger.Close()

	// Avvisi operativi su Telegram (OPS_TELEGRAM_BOT_TOKEN / OPS_TELEGRAM_CHAT_ID).
	ops := notifyx.OpsFromEnv("qr-menu")
	pkgmw.PanicHook = ops.PanicHook()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	
	logger.Info("🚀 QR Menu System starting...", map[string]interface{}{
		"version": "1.0.0",
		"env":     os.Getenv("PORT") != "",
	})
	
	// Connetti a MongoDB Atlas (OBBLIGATORIO)
	log.Println("🔄 Connessione a MongoDB Atlas...")
	logger.Info("Connessione a MongoDB Atlas", nil)
	
	if err := db.Connect(); err != nil {
		errMsg := fmt.Sprintf("❌ Errore connessione MongoDB: %v\n\n"+
			"Configura le variabili d'ambiente:\n"+
			"  - MONGODB_URI: connection string MongoDB Atlas\n"+
			"    * auth standard: mongodb+srv://user:pass@cluster/...\n"+
			"    * X.509: mongodb+srv://.../?authSource=$external&authMechanism=MONGODB-X509\n"+
			"  - MONGODB_CERT_CONTENT: contenuto del certificato PEM (solo X.509)\n"+
			"  - MONGODB_CERT_PATH: path al file certificato (solo X.509 locale)\n"+
			"  - MONGODB_DB_NAME: nome del database (default: qr-menu)", err)
		ops.Error("mongo-init", "avvio fallito: MongoDB non raggiungibile", err)
		ops.Flush()
		log.Fatal(errMsg)
		logger.Fatal("Errore connessione MongoDB", map[string]interface{}{"error": err.Error()})
	}
	log.Println("✓ MongoDB connesso con successo")
	if db.MongoInstance != nil && db.MongoInstance.DB != nil {
		ops.Watch(ctx, "MongoDB", time.Minute, db.MongoInstance.Ping)
	}
	logger.Info("✅ MongoDB connesso con successo", nil)
	
	// Carica i template HTML (con embed per Railway)
	log.Println("🔄 Caricamento template HTML...")
	InitTemplates()
	
	defer func() {
		if db.MongoInstance != nil {
			db.MongoInstance.Disconnect()
		}
	}()

	// Prova migrazione da file storage a MongoDB (idempotente)
	if shouldMigrate := os.Getenv("MIGRATE_FROM_FILES"); shouldMigrate == "true" || shouldMigrate == "1" {
		if err := db.MongoInstance.MigrateFromFileStorage(); err != nil {
			log.Printf("⚠️  Errore durante la migrazione: %v (continuando comunque)", err)
		}
	}

	// Configurazione
	cfg := app.DefaultConfig()
	cfg.DatabaseURL = os.Getenv("DATABASE_URL")

	// Inizializza tutti i servizi
	services, err := app.InitializeServices(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize services: %v", err)
	}
	defer services.Shutdown()

	// Crea le directory necessarie
	createDirectories()

	// Setup router con tutte le route
	router := app.SetupRouter(services)

	// HTTPS Redirect Middleware (solo in staging/production)
	env := os.Getenv("ENVIRONMENT")
	if (env == "production" || env == "staging") && shouldEnableHTTPSRedirect() {
		router.Use(httpsRedirectMiddleware)
		logger.Info("HTTPS redirect enabled", map[string]interface{}{"env": env})
	} else if env == "production" || env == "staging" {
		logger.Info("HTTPS redirect disabled (proxy-managed TLS)", map[string]interface{}{"env": env})
	}

	// Determina porta
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Log startup
	logger.Info("QR Menu System ready", map[string]interface{}{
		"port":       port,
		"admin_url":  "http://localhost:" + port + "/admin",
		"login_url":  "http://localhost:" + port + "/login",
		"api_docs":   "http://localhost:" + port + "/api/v1/docs",
		"api_health": "http://localhost:" + port + "/api/v1/health",
	})

	siteAnalytics := analyticsx.FromEnv(slog.Default())
	defer siteAnalytics.Close(context.Background())

	// Avvia server con timeout (gokit/httpx) e arresto ordinato su SIGTERM:
	// prima http.ListenAndServe non aveva timeout e i defer non venivano mai eseguiti.
	ops.Started("1.0.0")
	if err := httpx.Run(ctx, httpx.NewServer(":"+port, siteAnalytics.Middleware(router)), 10*time.Second); err != nil {
		ops.Error("server", "server HTTP arrestato per errore", err)
		ops.Flush()
		logger.Error("Server failed", map[string]interface{}{"error": err.Error()})
		return
	}
	ops.Stopping("arresto richiesto (SIGTERM)")
}

// httpsRedirectMiddleware forza HTTPS in produzione/staging
func httpsRedirectMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isHTTPSRequest(r) || looksLikeInternalProxyHop(r) {
			next.ServeHTTP(w, r)
			return
		}

		if r.Host == "" {
			next.ServeHTTP(w, r)
			return
		}

			target := "https://" + r.Host + r.URL.Path
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusMovedPermanently)
			return
		
	})
}

func shouldEnableHTTPSRedirect() bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv("ENABLE_HTTPS_REDIRECT")))
	if value == "" {
		return false
	}
	enabled, err := strconv.ParseBool(value)
	if err != nil {
		return false
	}
	return enabled
}

func isHTTPSRequest(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}

	if strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") {
		return true
	}

	forwarded := strings.ToLower(r.Header.Get("Forwarded"))
	if strings.Contains(forwarded, "proto=https") {
		return true
	}

	if strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Ssl")), "on") {
		return true
	}

	if strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Url-Scheme")), "https") {
		return true
	}

	return false
}

func looksLikeInternalProxyHop(r *http.Request) bool {
	remoteHost := r.RemoteAddr
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		remoteHost = host
	}

	ip := net.ParseIP(strings.TrimSpace(remoteHost))
	if ip == nil {
		return false
	}

	return ip.IsLoopback() || ip.IsPrivate()
}

func createDirectories() {
	dirs := []string{
		"storage",
		"static/qrcodes",
		"static/css",
		"static/js",
		"templates",
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil && !os.IsExist(err) {
			log.Printf("Errore nella creazione della directory %s: %v", dir, err)
		}
	}
}
