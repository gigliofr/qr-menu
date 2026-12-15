package app

import (
	"crypto/subtle"
	"net/http"
	"os"
	"strings"

	"github.com/gigliofr/gokit/authx/session"
	"github.com/gigliofr/gokit/logx"
	// "qr-menu/api" // Temporaneamente disabilitato - API legacy non compatibili
	"qr-menu/handlers"
	"qr-menu/middleware"
	"qr-menu/security"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/gorilla/mux"
)

// RouteDefinition definisce una singola route
type RouteDefinition struct {
	Path    string
	Handler http.HandlerFunc
	Methods []string
}

// SetupRouter configura tutte le route dell'applicazione
func SetupRouter(services *Services) *mux.Router {
	r := mux.NewRouter()

	// File statici
	r.PathPrefix("/static/").Handler(revalidate(http.StripPrefix("/static/", http.FileServer(http.Dir("./static/")))))
	// Serve template preview files (used by pa11y / preview links)
	r.PathPrefix("/templates/").Handler(http.StripPrefix("/templates/", http.FileServer(http.Dir("./templates/"))))
	r.PathPrefix("/qr/").Handler(http.StripPrefix("/qr/", http.FileServer(http.Dir("./static/qrcodes/"))))

	// Middleware stack (ordine importante!)
	r.Use(services.CORSMiddleware.Middleware)
	r.Use(services.SecurityHeaders.Middleware)
	// CSRF su tutte le richieste che modificano dati: controllo dell'origine e
	// token "double submit" (cookie csrf_token + campo o intestazione X-CSRF-Token).
	// renderTemplate inserisce il token in ogni form POST.
	r.Use(mux.MiddlewareFunc(session.CSRF(session.CSRFOptions{
		Secure: isProductionEnv(),
		Exempt: func(req *http.Request) bool {
			// Beacon anonimo delle condivisioni dai menu pubblici: nessuna sessione da proteggere.
			return req.URL.Path == "/api/track/share"
		},
	})))
	r.Use(services.RateLimiter.RateLimitMiddleware)
	r.Use(security.NewAuditMiddleware(services.AuditLogger).Middleware)
	// Metrics middleware (Prometheus)
	r.Use(middleware.MetricsMiddleware)
	// Una riga per richiesta con request ID, senza query string e con IP anonimizzato.
	r.Use(mux.MiddlewareFunc(logx.Middleware(nil, logx.MiddlewareOptions{SkipPaths: []string{"/api/v1/health"}, TrustProxy: true})))
	r.Use(middleware.SecurityMiddleware)
	r.Use(middleware.AuthMiddleware)

	// Route pubbliche
	setupPublicRoutes(r)

	// Route protette
	setupProtectedRoutes(r)

	// API REST v2 - Temporaneamente disabilitato
	// api.SetupAPIRoutes(r)
	// api.SetupSecurityRoutes(r, services.AuditLogger, services.GDPRManager)

	// Route amministrative
	setupAdminRoutes(r)

	return r
}

// revalidate fa ricontrollare i file statici a ogni richiesta (304 se invariati):
// senza Cache-Control, dopo un deploy browser e CDN potrebbero abbinare pagine
// nuove a script vecchi.
func revalidate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

// registerProtectedRoutes è un helper per registrare route protette con autenticazione
func registerProtectedRoutes(r *mux.Router, routes []RouteDefinition) {
	for _, route := range routes {
		r.HandleFunc(route.Path, handlers.RequireAuth(route.Handler)).Methods(route.Methods...)
	}
}

func setupPublicRoutes(r *mux.Router) {
	// PWA/public app shell files
	r.HandleFunc("/favicon.svg", func(w http.ResponseWriter, req *http.Request) {
		http.ServeFile(w, req, "./static/favicon.svg")
	}).Methods("GET")
	r.HandleFunc("/favicon.ico", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		http.ServeFile(w, req, "./static/favicon.svg")
	}).Methods("GET")
	r.HandleFunc("/manifest.json", func(w http.ResponseWriter, req *http.Request) {
		http.ServeFile(w, req, "./static/manifest.json")
	}).Methods("GET")
	r.HandleFunc("/service-worker.js", func(w http.ResponseWriter, req *http.Request) {
		http.ServeFile(w, req, "./static/service-worker.js")
	}).Methods("GET")
	r.HandleFunc("/offline.html", func(w http.ResponseWriter, req *http.Request) {
		http.ServeFile(w, req, "./static/offline.html")
	}).Methods("GET")

	// Pagine pubbliche
	r.HandleFunc("/", handlers.HomeHandler).Methods("GET")
	r.HandleFunc("/login", handlers.LoginHandler).Methods("GET", "POST")
	r.HandleFunc("/register", handlers.RegisterHandler).Methods("GET", "POST")

	// Legal pages (Italian law compliance)
	r.HandleFunc("/privacy", handlers.PrivacyPolicyHandler).Methods("GET")
	r.HandleFunc("/cookie-policy", handlers.CookiePolicyHandler).Methods("GET")
	r.HandleFunc("/terms", handlers.TermsOfServiceHandler).Methods("GET")
	r.HandleFunc("/legal", handlers.LegalNotesHandler).Methods("GET")

	// Menu pubblici
	r.HandleFunc("/menu/{id}", handlers.PublicMenuHandler).Methods("GET")
	r.HandleFunc("/r/{username}", handlers.GetActiveMenuHandler).Methods("GET")
	r.HandleFunc("/menu/{id}/share", handlers.ShareMenuHandler).Methods("GET")
	r.HandleFunc("/menu/{id}/qr.png", handlers.MenuQRHandler).Methods("GET")
	r.HandleFunc("/images/dishes/{id}", handlers.DishImageHandler).Methods("GET")
	r.HandleFunc("/menu/{id}/qr-download", handlers.DownloadQRHandler).Methods("GET")

	// Prometheus metrics endpoint
	r.Handle("/metrics", requireMetricsToken(prometheusHandler()))

	// Cache endpoint (public stats endpoint)
	r.Handle("/cache/stats", requireMetricsToken(http.HandlerFunc(handlers.CacheStatsHandler))).Methods("GET")

	// Analytics tracking
	// Health check (used by platforms like Railway)
	r.HandleFunc("/api/v1/health", handlers.HealthHandler).Methods("GET")

	r.HandleFunc("/api/track/share", handlers.TrackShareHandler).Methods("POST")
}

// prometheusHandler returns a promhttp handler
func prometheusHandler() http.Handler {
	return promhttp.Handler()
}

func setupProtectedRoutes(r *mux.Router) {
	// Dashboard e admin base
	r.HandleFunc("/admin", handlers.RequireAuth(handlers.AdminHandler)).Methods("GET")
	r.HandleFunc("/admin/analytics", handlers.RequireAuth(handlers.AnalyticsDashboardHandler)).Methods("GET")
	r.HandleFunc("/logout", handlers.RequireUser(handlers.LogoutHandler)).Methods("GET", "POST")
	
	// Multi-restaurant: selezione ristorante
	r.HandleFunc("/select-restaurant", handlers.RequireUser(handlers.SelectRestaurantHandler)).Methods("GET")
	r.HandleFunc("/select-restaurant", handlers.RequireUser(handlers.SelectRestaurantPostHandler)).Methods("POST")
	
	// Multi-restaurant: aggiungi nuovo ristorante
	r.HandleFunc("/add-restaurant", handlers.RequireUser(handlers.AddRestaurantHandler)).Methods("GET")
	r.HandleFunc("/add-restaurant", handlers.RequireUser(handlers.AddRestaurantPostHandler)).Methods("POST")

	// Gestione menu
	menuRoutes := []RouteDefinition{
		{"/admin/menu/create", handlers.CreateMenuHandler, []string{"GET"}},
		{"/admin/menu/create", handlers.CreateMenuPostHandler, []string{"POST"}},
		{"/admin/menu/{id}", handlers.EditMenuHandler, []string{"GET"}},
		{"/admin/menu/{id}/update", handlers.UpdateMenuHandler, []string{"POST"}},
		{"/admin/menu/{id}/complete", handlers.CompleteMenuHandler, []string{"POST"}},
		{"/admin/menu/{id}/activate", handlers.SetActiveMenuHandler, []string{"POST"}},
		{"/admin/menu/{id}/delete", handlers.DeleteMenuHandler, []string{"POST"}},
		{"/admin/menu/{id}/duplicate", handlers.DuplicateMenuHandler, []string{"POST"}},
		{"/admin/menu/{id}/add-item", handlers.AddItemHandler, []string{"POST"}},
	}
	registerProtectedRoutes(r, menuRoutes)

	// Gestione item menu
	r.HandleFunc("/admin/menu/{menuId}/category/{categoryId}/item/{itemId}/duplicate",
		handlers.RequireAuth(handlers.DuplicateItemHandler)).Methods("POST")
	r.HandleFunc("/admin/menu/{menuId}/category/{categoryId}/item/{itemId}/edit",
		handlers.RequireAuth(handlers.EditItemHandler)).Methods("POST")
	r.HandleFunc("/admin/menu/{menuId}/category/{categoryId}/item/{itemId}/delete",
		handlers.RequireAuth(handlers.DeleteItemHandler)).Methods("POST")
	r.HandleFunc("/admin/menu/{menuId}/category/{categoryId}/item/{itemId}/upload-image",
		handlers.RequireAuth(handlers.UploadItemImageHandler)).Methods("POST")

	// API JSON
	r.HandleFunc("/api/analytics", handlers.RequireAuth(handlers.AnalyticsAPIHandler)).Methods("GET")
	r.HandleFunc("/api/menus", handlers.RequireAuth(handlers.GetMenusHandler)).Methods("GET")
	r.HandleFunc("/api/menu/{id}", handlers.GetMenuHandler).Methods("GET")
	r.HandleFunc("/api/menu", handlers.RequireAuth(handlers.CreateMenuAPIHandler)).Methods("POST")
	r.HandleFunc("/api/menu/{id}/generate-qr", handlers.RequireAuth(handlers.GenerateQRHandler)).Methods("POST")
}

func setupAdminRoutes(r *mux.Router) {
	// Admin routes reserved for future features
}

func isProductionEnv() bool {
	env := strings.ToLower(os.Getenv("ENVIRONMENT"))
	return env == "production" || env == "staging"
}

// requireMetricsToken espone metriche e statistiche interne solo a chi presenta
// "Authorization: Bearer $METRICS_TOKEN"; senza METRICS_TOKEN restano nascoste (404).
func requireMetricsToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := os.Getenv("METRICS_TOKEN")
		got := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if token == "" || subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
