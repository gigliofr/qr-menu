package handlers

import (
    "context"
    "encoding/json"
    "net/http"
    "time"
)

// HomeHandler pagina principale
func HomeHandler(w http.ResponseWriter, r *http.Request) {
    setSecurityHeaders(w)
    renderTemplate(w, r, "guest_access", nil)
}

// HealthHandler healthcheck
func HealthHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// helper: context with timeout
func contextWithTimeout(r *http.Request) (context.Context, context.CancelFunc) {
    return context.WithTimeout(r.Context(), 5*time.Second)
}

