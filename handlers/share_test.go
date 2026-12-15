package handlers

import (
	"bytes"
	"html/template"
	"net/url"
	"strings"
	"testing"

	"qr-menu/models"
)

func TestShareMenuTemplateRenders(t *testing.T) {
	tmpl, err := template.ParseFiles("../templates/share_menu.html")
	if err != nil {
		t.Fatal(err)
	}
	const menuURL = "https://example.test/menu/m1"
	data := newSharePageData(&models.Menu{ID: "m1", Name: "Pranzo"}, &models.Restaurant{Name: "Gatto & Volpe"}, menuURL)

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `data-share-url="`+menuURL+`"`) {
		t.Error("URL del menu mancante nel pulsante di condivisione")
	}

	// La "&" nel nome del ristorante non deve spezzare i parametri.
	u, err := url.Parse(data.TelegramURL)
	if err != nil {
		t.Fatal(err)
	}
	if u.Query().Get("url") != menuURL || u.Query().Get("text") != data.ShareText {
		t.Errorf("parametri Telegram errati: %s", data.TelegramURL)
	}
}
