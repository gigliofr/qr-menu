package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Un cookie di sessione firmato con un'altra chiave (es. dopo un cambio di
// SESSION_SECRET) non deve impedire login e registrazione.
func TestFreshCookieSessionIgnoresInvalidCookie(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/login", nil)
	r.AddCookie(&http.Cookie{Name: "qr-menu-session", Value: "firmato-con-una-chiave-vecchia"})

	session, err := freshCookieSession(r)
	if err != nil || session == nil {
		t.Fatalf("sessione = %v, err = %v", session, err)
	}
	session.Values["session_id"] = "s1"
	w := httptest.NewRecorder()
	if err := session.Save(r, w); err != nil {
		t.Fatal(err)
	}
	if len(w.Result().Cookies()) == 0 {
		t.Fatal("il cookie nuovo non è stato scritto")
	}
}
