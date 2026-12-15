package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/skip2/go-qrcode"

	"qr-menu/db"
	"qr-menu/logger"
	"qr-menu/models"
)

// menuQRPath è il percorso (senza "/" iniziale) del QR di un menu, salvato in
// Menu.QRCodePath. L'immagine è generata a ogni richiesta: su disco si
// perderebbe a ogni deploy.
func menuQRPath(menuID string) string { return fmt.Sprintf("menu/%s/qr.png", menuID) }

// qrTarget è l'URL nel QR: la pagina del ristorante, che porta sempre al menu
// attivo, così il codice stampato resta valido quando il menu cambia.
func qrTarget(baseURL string, restaurant *models.Restaurant, menu *models.Menu) string {
	if restaurant != nil && restaurant.Username != "" {
		return fmt.Sprintf("%s/r/%s", baseURL, restaurant.Username)
	}
	return fmt.Sprintf("%s/menu/%s", baseURL, menu.ID)
}

// MenuQRHandler mostra il QR di un menu completato.
func MenuQRHandler(w http.ResponseWriter, r *http.Request) { serveMenuQR(w, r, 256, false) }

// DownloadQRHandler scarica il QR di un menu, più grande per la stampa.
func DownloadQRHandler(w http.ResponseWriter, r *http.Request) { serveMenuQR(w, r, 1024, true) }

func serveMenuQR(w http.ResponseWriter, r *http.Request, size int, download bool) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()

	menu, err := db.MongoInstance.GetMenuByID(ctx, mux.Vars(r)["id"])
	if err != nil || menu == nil || !menu.IsCompleted {
		http.Error(w, "QR Code non trovato", http.StatusNotFound)
		return
	}
	restaurant, err := db.MongoInstance.GetRestaurantByID(ctx, menu.RestaurantID)
	if err != nil {
		logger.Error("Errore nella lettura del ristorante per il QR", map[string]interface{}{"menu_id": menu.ID, "error": err.Error()})
		http.Error(w, "Errore nella generazione del QR code", http.StatusInternalServerError)
		return
	}
	png, err := qrcode.Encode(qrTarget(getBaseURL(r), restaurant, menu), qrcode.Medium, size)
	if err != nil {
		http.Error(w, "Errore nella generazione del QR code", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Length", strconv.Itoa(len(png)))
	if download {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="qrcode_%s.png"`, fileSlug(menu.Name)))
	}
	_, _ = w.Write(png)
}

// fileSlug riduce un nome a lettere ASCII, cifre e trattini, per i nomi di file.
func fileSlug(name string) string {
	s := strings.Map(func(c rune) rune {
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
			return c
		default:
			return '-'
		}
	}, strings.ToLower(name))
	s = strings.Join(strings.FieldsFunc(s, func(c rune) bool { return c == '-' }), "-")
	if s == "" {
		return "menu"
	}
	return s
}
