package handlers

import (
	"context"
	"html/template"
	"net/http"
	"strings"
	"sync"
	"time"

	"qr-menu/content"
	"qr-menu/logger"
)

// ==========================================
// PAGINE LEGALI (testi su content-hub)
// ==========================================
//
// I testi sono gestiti su content-hub (spazio "qr-menu"); qui resta solo la
// grafica della pagina. Il segnaposto [[pannello-cookie]] nel testo della
// cookie policy viene sostituito dal riquadro con i pulsanti delle preferenze.

const cookiePanelMarker = "<p>[[pannello-cookie]]</p>"

const cookiePanelHTML = `<div class="consent-box">
    <h3>🎛️ Gestisci le Tue Preferenze</h3>
    <p>Puoi modificare in qualsiasi momento le tue scelte sui cookie:</p>
    <button type="button" data-action="openCookieSettings">⚙️ Apri Impostazioni Cookie</button>
    <button type="button" class="secondary" data-action="rejectAllCookies">❌ Rifiuta Tutti (eccetto tecnici)</button>
</div>`

var (
	legalTmplOnce sync.Once
	legalTmpl     *template.Template
	legalTmplErr  error
)

func legalTemplate() (*template.Template, error) {
	legalTmplOnce.Do(func() {
		legalTmpl, legalTmplErr = template.ParseFiles("templates/legal_page.html")
	})
	return legalTmpl, legalTmplErr
}

type legalPageData struct {
	Title       string
	Body        template.HTML
	CookiePanel bool
}

func legalPage(slug string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w)
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		page, err := content.Client().Page(ctx, slug, "it")
		if err != nil {
			logger.Error("Pagina legale non disponibile", map[string]interface{}{"slug": slug, "error": err.Error()})
			http.Error(w, "Pagina momentaneamente non disponibile", http.StatusServiceUnavailable)
			return
		}
		tmpl, err := legalTemplate()
		if err != nil {
			logger.Error("Template pagine legali non caricato", map[string]interface{}{"error": err.Error()})
			http.Error(w, "Error loading page", http.StatusInternalServerError)
			return
		}

		body := page.HTML
		hasPanel := strings.Contains(body, cookiePanelMarker)
		body = strings.Replace(body, cookiePanelMarker, cookiePanelHTML, 1)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, legalPageData{
			Title:       page.Title,
			Body:        template.HTML(body), //nolint:gosec // HTML ripulito da content-hub; il riquadro è nostro
			CookiePanel: hasPanel,
		}); err != nil {
			logger.Error("Errore rendering pagina legale", map[string]interface{}{"slug": slug, "error": err.Error()})
		}
	}
}

// PrivacyPolicyHandler serve /privacy.
var PrivacyPolicyHandler = legalPage("privacy")

// CookiePolicyHandler serve /cookie-policy.
var CookiePolicyHandler = legalPage("cookie-policy")

// TermsOfServiceHandler serve /terms.
var TermsOfServiceHandler = legalPage("terms")

// LegalNotesHandler serve /legal (note legali, D.lgs. 70/2003).
var LegalNotesHandler = legalPage("legal")
