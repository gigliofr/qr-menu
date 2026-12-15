package handlers

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/mux"

	"qr-menu/db"
	"qr-menu/models"
)

// sharePageData sono i dati del template share_menu.
type sharePageData struct {
	Menu        *models.Menu
	Restaurant  *models.Restaurant
	MenuURL     string
	ShareText   string
	WhatsAppURL string
	TelegramURL string
	FacebookURL string
	TwitterURL  string
}

func newSharePageData(menu *models.Menu, restaurant *models.Restaurant, menuURL string) sharePageData {
	text := fmt.Sprintf("Scopri il menu di %s! 🍽️", restaurant.Name)
	// Spazi come %20: alcune app mostrano il "+" così com'è.
	esc := func(v string) string { return strings.ReplaceAll(url.QueryEscape(v), "+", "%20") }
	u, t, both := esc(menuURL), esc(text), esc(text+" "+menuURL)
	return sharePageData{
		Menu:        menu,
		Restaurant:  restaurant,
		MenuURL:     menuURL,
		ShareText:   text,
		WhatsAppURL: "https://wa.me/?text=" + both,
		TelegramURL: "https://t.me/share/url?url=" + u + "&text=" + t,
		FacebookURL: "https://www.facebook.com/sharer/sharer.php?u=" + u,
		TwitterURL:  "https://twitter.com/intent/tweet?text=" + both,
	}
}

// ShareMenuHandler mostra la pagina pubblica per condividere un menu.
func ShareMenuHandler(w http.ResponseWriter, r *http.Request) {
	menuID := mux.Vars(r)["id"]
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	menu, err := db.MongoInstance.GetMenuByID(ctx, menuID)
	if err != nil || menu == nil {
		w.WriteHeader(http.StatusNotFound)
		renderTemplate(w, r, "404", struct{ Title, Message string }{
			"Menu Non Trovato",
			"Il menu che stai cercando non esiste più o è stato rimosso dal ristorante.",
		})
		return
	}
	restaurant, err := db.MongoInstance.GetRestaurantByID(ctx, menu.RestaurantID)
	if err != nil || restaurant == nil {
		restaurant = &models.Restaurant{ID: menu.RestaurantID, Name: "Ristorante"}
	}

	renderTemplate(w, r, "share_menu", newSharePageData(menu, restaurant, fmt.Sprintf("%s/menu/%s", getBaseURL(r), menu.ID)))
}
