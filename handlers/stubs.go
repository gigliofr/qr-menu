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

// Add/Edit/Delete/Upload item handlers - simple stubs that redirect back
func AddItemHandler(w http.ResponseWriter, r *http.Request) {
    http.Redirect(w, r, "/admin", http.StatusSeeOther)
}
func EditItemHandler(w http.ResponseWriter, r *http.Request) {
    http.Redirect(w, r, "/admin", http.StatusSeeOther)
}
func DeleteItemHandler(w http.ResponseWriter, r *http.Request) {
    http.Redirect(w, r, "/admin", http.StatusSeeOther)
}
func UploadItemImageHandler(w http.ResponseWriter, r *http.Request) {
    // In real implementation handle file upload; here stub
    http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// helper: context with timeout
func contextWithTimeout(r *http.Request) (context.Context, context.CancelFunc) {
    return context.WithTimeout(r.Context(), 5*time.Second)
}

