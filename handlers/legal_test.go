package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// Le pagine legali leggono i testi da content-hub: qui un finto content-hub.
func TestLegalPagesFromContentHub(t *testing.T) {
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slug := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		body := map[string]string{
			"privacy":       "<h2>1. Titolare</h2><p>Mario Rossi</p>",
			"cookie-policy": "<h3>4.1 Pannello</h3>\n<p>[[pannello-cookie]]</p>\n<p>altro</p>",
		}[slug]
		if body == "" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"kind": "page", "slug": slug, "locale": "it", "title": "Titolo " + slug, "html": body})
	}))
	defer hub.Close()
	os.Setenv("CONTENT_HUB_URL", hub.URL)
	defer os.Unsetenv("CONTENT_HUB_URL")
	wd, _ := os.Getwd()
	if err := os.Chdir(".."); err != nil { // i template sono letti da templates/
		t.Fatal(err)
	}
	defer os.Chdir(wd)

	rec := httptest.NewRecorder()
	PrivacyPolicyHandler(rec, httptest.NewRequest(http.MethodGet, "/privacy", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<h1>Titolo privacy</h1>") || !strings.Contains(rec.Body.String(), "Mario Rossi") {
		t.Fatalf("privacy: %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `data-action="openCookieSettings"`) {
		t.Fatal("il pannello cookie deve comparire solo nella cookie policy")
	}

	rec = httptest.NewRecorder()
	CookiePolicyHandler(rec, httptest.NewRequest(http.MethodGet, "/cookie-policy", nil))
	out := rec.Body.String()
	if !strings.Contains(out, `class="consent-box"`) || strings.Contains(out, "[[pannello-cookie]]") || !strings.Contains(out, "/static/js/pages/cookie-panel.js") {
		t.Fatalf("pannello cookie non inserito: %s", out)
	}

	rec = httptest.NewRecorder()
	TermsOfServiceHandler(rec, httptest.NewRequest(http.MethodGet, "/terms", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("contenuto assente: atteso 503, ottenuto %d", rec.Code)
	}
}
