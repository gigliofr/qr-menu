package main

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	"qr-menu/analytics"
	"qr-menu/models"
)

// Esegue i template toccati dalla CSP con dati come quelli degli handler:
// un campo inesistente (es. .Menu.Visibility) rompe la pagina con un 500.
func TestTemplatesRender(t *testing.T) {
	tmpl, err := template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		t.Fatal(err)
	}
	render := func(name string, data interface{}) string {
		t.Helper()
		var buf bytes.Buffer
		if err := tmpl.ExecuteTemplate(&buf, name+".html", data); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return buf.String()
	}

	menu := &models.Menu{ID: "m1", Name: "Menu", Categories: []models.MenuCategory{{
		ID: "c1", Name: "Primi", Items: []models.MenuItem{{ID: "i1", Name: "Carbonara", Price: 12}},
	}}}
	out := render("edit_menu", struct {
		Menu       *models.Menu
		Restaurant *models.Restaurant
		CSRFToken  string
	}{menu, &models.Restaurant{ID: "r1", Name: "Trattoria"}, "tok"})
	if !strings.Contains(out, `data-action="uploadImage" data-menu-id="m1" data-category-id="c1" data-item-id="i1"`) {
		t.Error("edit_menu: pulsante foto senza gli ID nei data-*")
	}

	// Il menu è una bozza: gli script devono esserci anche senza la sezione QR.
	if !strings.Contains(out, "/static/js/actions.js") || !strings.Contains(out, "/static/js/pages/edit-menu.js") {
		t.Error("edit_menu: script mancanti su un menu non completato")
	}

	// GET /login passa nil; dopo un errore passa Error e Username.
	if out := render("login", nil); strings.Contains(out, "error-message show") {
		t.Error("login senza errore: messaggio visibile")
	}
	out = render("login", struct{ Error, Username string }{"Username o password non validi", "mario"})
	if !strings.Contains(out, `error-message show`) || !strings.Contains(out, "Username o password non validi") || !strings.Contains(out, `value="mario"`) {
		t.Error("login: errore del server o username non mostrati")
	}

	// Stesse chiavi di analytics.GetDashboardData.
	data := map[string]interface{}{
		"total_views": 3, "unique_views": 2, "total_shares": 1, "qr_scans": 1,
		"daily_trend":     []map[string]interface{}{{"date": "2026-12-14", "views": 3, "qr_scans": 1}},
		"device_stats":    map[string]int{"mobile": 3},
		"browser_stats":   map[string]int{"Safari": 3},
		"country_stats":   map[string]int{"IT": 3},
		"share_breakdown": analytics.ShareStats{WhatsApp: 1, Total: 1},
	}
	out = render("analytics_dashboard", struct {
		Restaurant *models.Restaurant
		Analytics  map[string]interface{}
	}{&models.Restaurant{Name: "Trattoria"}, data})
	if !strings.Contains(out, `<script type="application/json" id="analytics-data">{"dailyTrend": [{`) {
		t.Error("analytics: dati dei grafici mancanti")
	}
	if !strings.Contains(out, `id="qr-scans">1<`) {
		t.Error("analytics: scansioni QR non mostrate")
	}
}
