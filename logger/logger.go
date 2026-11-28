package logger

import (
	"context"
	"log/slog"
	"sort"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// LogLevel definisce i livelli di logging
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

var levelNames = map[LogLevel]string{
	DEBUG: "DEBUG",
	INFO:  "INFO",
	WARN:  "WARN",
	ERROR: "ERROR",
	FATAL: "FATAL",
}

// LogEntry rappresenta una singola voce di log strutturata
type LogEntry struct {
	Timestamp string                 `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Source    string                 `json:"source"`
	Data      map[string]interface{} `json:"data,omitempty"`
	UserID    string                 `json:"user_id,omitempty"`
	IP        string                 `json:"ip,omitempty"`
	UserAgent string                 `json:"user_agent,omitempty"`
}

// Logger rappresenta il logger personalizzato
type Logger struct {
	level      LogLevel
	output     io.Writer
	fileWriter *os.File
	logDir     string
}

var (
	defaultLogger *Logger
)

// Init imposta il livello minimo. I log non vanno più su file (nel container
// erano temporanei e duplicavano stdout): passano tutti da slog, configurato con
// gokit/logx in main.go (JSON, mascheramento di email, IP e token). logDir resta
// per CleanOldLogs.
func Init(level LogLevel, logDir string) error {
	defaultLogger = &Logger{level: level, output: io.Discard, logDir: logDir}
	return nil
}

// Close chiude il logger e i file aperti
func Close() {
	if defaultLogger != nil && defaultLogger.fileWriter != nil {
		defaultLogger.fileWriter.Close()
	}
}

// GetDefaultLogger restituisce l'istanza del logger globale
func GetDefaultLogger() *Logger {
	if defaultLogger == nil {
		// Se non è stato inizializzato, crea un logger di base
		Init(INFO, "logs")
	}
	return defaultLogger
}

// getSource ottiene informazioni sulla funzione chiamante
func getSource() string {
	_, file, line, ok := runtime.Caller(3)
	if !ok {
		return "unknown"
	}

	// Estrae solo il nome del file senza il percorso completo
	filename := filepath.Base(file)
	return fmt.Sprintf("%s:%d", filename, line)
}

// writeLog scrive una voce di log tramite slog: ogni chiave di data diventa un
// campo del gruppo "data", così il mascheramento di logx si applica campo per campo.
func (l *Logger) writeLog(level LogLevel, message string, data map[string]interface{}, userID, ip, userAgent string) {
	if level < l.level {
		return
	}
	attrs := []any{slog.String("source", getSource())}
	if len(data) > 0 {
		keys := make([]string, 0, len(data))
		for k := range data {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		group := make([]any, 0, len(keys))
		for _, k := range keys {
			group = append(group, slog.Any(k, data[k]))
		}
		attrs = append(attrs, slog.Group("data", group...))
	}
	if userID != "" {
		attrs = append(attrs, slog.String("user_id", userID))
	}
	if ip != "" {
		attrs = append(attrs, slog.String("ip", ip)) // anonimizzato da logx
	}
	_ = userAgent // non registrato: non serve e aiuta a identificare la persona
	slevel := slog.LevelInfo
	switch level {
	case DEBUG:
		slevel = slog.LevelDebug
	case WARN:
		slevel = slog.LevelWarn
	case ERROR, FATAL:
		slevel = slog.LevelError
	}
	if level == FATAL {
		attrs = append(attrs, slog.Bool("fatal", true))
	}
	slog.Default().Log(context.Background(), slevel, message, attrs...)
}

// Funzioni di logging pubbliche

// Debug scrive un log di debug
func Debug(message string, data map[string]interface{}) {
	if defaultLogger != nil {
		defaultLogger.writeLog(DEBUG, message, data, "", "", "")
	}
}

// Info scrive un log informativo
func Info(message string, data map[string]interface{}) {
	if defaultLogger != nil {
		defaultLogger.writeLog(INFO, message, data, "", "", "")
	}
}

// Warn scrive un log di warning
func Warn(message string, data map[string]interface{}) {
	if defaultLogger != nil {
		defaultLogger.writeLog(WARN, message, data, "", "", "")
	}
}

// Error scrive un log di errore
func Error(message string, data map[string]interface{}) {
	if defaultLogger != nil {
		defaultLogger.writeLog(ERROR, message, data, "", "", "")
	}
}

// Fatal scrive un log critico e termina l'applicazione
func Fatal(message string, data map[string]interface{}) {
	if defaultLogger != nil {
		defaultLogger.writeLog(FATAL, message, data, "", "", "")
	}
	os.Exit(1)
}

// Funzioni con contesto utente per audit e sicurezza

// InfoWithContext scrive un log informativo con contesto utente
func InfoWithContext(message string, data map[string]interface{}, userID, ip, userAgent string) {
	if defaultLogger != nil {
		defaultLogger.writeLog(INFO, message, data, userID, ip, userAgent)
	}
}

// WarnWithContext scrive un log di warning con contesto utente
func WarnWithContext(message string, data map[string]interface{}, userID, ip, userAgent string) {
	if defaultLogger != nil {
		defaultLogger.writeLog(WARN, message, data, userID, ip, userAgent)
	}
}

// ErrorWithContext scrive un log di errore con contesto utente
func ErrorWithContext(message string, data map[string]interface{}, userID, ip, userAgent string) {
	if defaultLogger != nil {
		defaultLogger.writeLog(ERROR, message, data, userID, ip, userAgent)
	}
}

// Funzioni specializzate per sicurezza

// SecurityEvent registra un evento di sicurezza
func SecurityEvent(eventType, message string, userID, ip, userAgent string, data map[string]interface{}) {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["security_event"] = true
	data["event_type"] = eventType

	WarnWithContext(fmt.Sprintf("SECURITY: %s - %s", eventType, message), data, userID, ip, userAgent)
}

// AuditLog registra un evento di audit
func AuditLog(action, resource, message string, userID, ip, userAgent string, data map[string]interface{}) {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["audit"] = true
	data["action"] = action
	data["resource"] = resource

	InfoWithContext(fmt.Sprintf("AUDIT: %s on %s - %s", action, resource, message), data, userID, ip, userAgent)
}

// PerformanceLog registra metriche di performance
func PerformanceLog(operation string, duration time.Duration, data map[string]interface{}) {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["performance"] = true
	data["operation"] = operation
	data["duration_ms"] = duration.Milliseconds()

	if duration > time.Second {
		Warn(fmt.Sprintf("PERFORMANCE: Operazione lenta - %s (durata: %v)", operation, duration), data)
	} else {
		Debug(fmt.Sprintf("PERFORMANCE: %s (durata: %v)", operation, duration), data)
	}
}

// CleanOldLogs rimuove i file di log più vecchi di N giorni
func CleanOldLogs(daysToKeep int) error {
	if defaultLogger == nil {
		return fmt.Errorf("logger non inizializzato")
	}

	cutoff := time.Now().AddDate(0, 0, -daysToKeep)

	entries, err := os.ReadDir(defaultLogger.logDir)
	if err != nil {
		return fmt.Errorf("errore nella lettura della directory log: %v", err)
	}

	deletedCount := 0
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), "qr-menu-") && strings.HasSuffix(entry.Name(), ".log") {
			info, err := entry.Info()
			if err != nil {
				continue
			}

			if info.ModTime().Before(cutoff) {
				filePath := filepath.Join(defaultLogger.logDir, entry.Name())
				if err := os.Remove(filePath); err == nil {
					deletedCount++
				}
			}
		}
	}

	Info("Pulizia log completata", map[string]interface{}{
		"files_deleted": deletedCount,
		"days_kept":     daysToKeep,
	})

	return nil
}
