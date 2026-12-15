package handlers

import (
	"bytes"
	"html/template"
	"testing"
	"time"

	"qr-menu/models"
)

func TestAdminTemplateRenders(t *testing.T) {
	tmpl, err := template.ParseFiles("../templates/admin.html")
	if err != nil {
		t.Fatalf("parse admin.html: %v", err)
	}

	data := struct {
		Restaurant   *models.Restaurant
		Menus        []*models.Menu
		Welcome      bool
		Success      string
		Stats        map[string]int
		ActiveMenuID string
		BaseURL      string
		CSRFToken    string
	}{
		Restaurant: &models.Restaurant{
			ID:           "r1",
			Username:     "trattoria",
			Name:         "Trattoria Test",
			ActiveMenuID: "m1",
		},
		Menus: []*models.Menu{
			{
				ID:           "m1",
				RestaurantID: "r1",
				Name:         "Menu Pranzo",
				Description:  "Piatti del giorno",
				Categories:   []models.MenuCategory{{ID: "c1", Name: "Primi"}},
				UpdatedAt:    time.Now(),
				IsCompleted:  true,
				IsActive:     true,
			},
		},
		Welcome:      true,
		Stats:        map[string]int{"menus_count": 1},
		ActiveMenuID: "m1",
		BaseURL:      "https://qr-menu.geniuscrafters.it",
		CSRFToken:    "tok",
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		t.Fatalf("execute admin.html: %v", err)
	}
	if buf.Len() == 0 {
		t.Fatal("rendered empty admin.html")
	}
	// I pulsanti di ogni menu usano l'ID del menu, non l'indice nello slice.
	for _, want := range []string{`href="/admin/menu/m1"`, `action="/admin/menu/m1/delete"`, `action="/admin/menu/m1/duplicate"`} {
		if !bytes.Contains(buf.Bytes(), []byte(want)) {
			t.Errorf("admin.html senza %s", want)
		}
	}
}
