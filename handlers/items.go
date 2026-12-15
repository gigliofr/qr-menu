package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif" // decoder
	"image/jpeg"
	_ "image/png" // decoder
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // decoder

	"qr-menu/db"
	"qr-menu/logger"
	"qr-menu/models"
)

const (
	maxFileSize    = int64(5 << 20) // 5MB per foto
	maxImagePixels = 50_000_000     // oltre, la decodifica userebbe troppa memoria
	maxImageSide   = 800            // lato massimo della foto salvata
)

// itemForm sono i campi di un piatto inviati dal form.
type itemForm struct {
	Name        string
	Description string
	Price       float64
}

// parseItemForm valida i campi comuni ad aggiunta e modifica.
func parseItemForm(r *http.Request) (itemForm, error) {
	f := itemForm{
		Name:        strings.TrimSpace(r.FormValue("name")),
		Description: strings.TrimSpace(r.FormValue("description")),
	}
	if f.Name == "" {
		return f, errors.New("il nome del piatto è obbligatorio")
	}
	price, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(r.FormValue("price")), ",", ".", 1), 64)
	if err != nil || math.IsNaN(price) || math.IsInf(price, 0) || price < 0 {
		return f, errors.New("il prezzo non è valido")
	}
	f.Price = price
	return f, nil
}

// findCategory restituisce la categoria del menu, o nil.
func findCategory(menu *models.Menu, categoryID string) *models.MenuCategory {
	for i := range menu.Categories {
		if menu.Categories[i].ID == categoryID {
			return &menu.Categories[i]
		}
	}
	return nil
}

// findItem restituisce la categoria e la posizione del piatto, o nil e -1.
func findItem(menu *models.Menu, categoryID, itemID string) (*models.MenuCategory, int) {
	if cat := findCategory(menu, categoryID); cat != nil {
		for i := range cat.Items {
			if cat.Items[i].ID == itemID {
				return cat, i
			}
		}
	}
	return nil, -1
}

// ownedMenu carica il menu se appartiene al ristorante della sessione;
// altrimenti risponde alla richiesta e restituisce nil.
func ownedMenu(ctx context.Context, w http.ResponseWriter, r *http.Request, menuID string) *models.Menu {
	restaurant, err := getCurrentRestaurant(r)
	if handleAuthError(w, r, err) {
		return nil
	}
	menu, err := db.MongoInstance.GetMenuByID(ctx, menuID)
	if err != nil {
		logger.Error("Errore nella lettura del menu", map[string]interface{}{"menu_id": menuID, "error": err.Error()})
		http.Error(w, "Errore nella lettura del menu", http.StatusInternalServerError)
		return nil
	}
	if menu == nil || menu.RestaurantID != restaurant.ID {
		http.NotFound(w, r)
		return nil
	}
	return menu
}

// saveMenu salva il menu; in caso di errore risponde e restituisce false.
func saveMenu(ctx context.Context, w http.ResponseWriter, menu *models.Menu) bool {
	menu.UpdatedAt = time.Now()
	if err := db.MongoInstance.UpdateMenu(ctx, menu); err != nil {
		logger.Error("Errore nell'aggiornamento del menu", map[string]interface{}{"menu_id": menu.ID, "error": err.Error()})
		http.Error(w, "Errore nell'aggiornamento del menu", http.StatusInternalServerError)
		return false
	}
	return true
}

// dropImage elimina la foto non più usata; un errore lascia solo un file orfano.
func dropImage(ctx context.Context, restaurantID, imageURL string) {
	if err := db.MongoInstance.DeleteDishImageIfUnused(ctx, restaurantID, imageURL); err != nil {
		logger.Warn("Foto del piatto non eliminata", map[string]interface{}{"image": imageURL, "error": err.Error()})
	}
}

func redirectToMenu(w http.ResponseWriter, r *http.Request, menuID, anchor string) {
	http.Redirect(w, r, fmt.Sprintf("/admin/menu/%s%s", menuID, anchor), http.StatusSeeOther)
}

// AddItemHandler aggiunge un piatto a una categoria del menu.
func AddItemHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	menu := ownedMenu(ctx, w, r, mux.Vars(r)["id"])
	if menu == nil {
		return
	}
	f, err := parseItemForm(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	cat := findCategory(menu, r.FormValue("category_id"))
	if cat == nil {
		http.Error(w, "Categoria non trovata", http.StatusNotFound)
		return
	}
	item := models.MenuItem{
		ID:          uuid.New().String(),
		Name:        f.Name,
		Description: f.Description,
		Price:       f.Price,
		Category:    cat.Name,
		Available:   true,
	}
	cat.Items = append(cat.Items, item)
	if saveMenu(ctx, w, menu) {
		redirectToMenu(w, r, menu.ID, "#item-"+item.ID)
	}
}

// EditItemHandler modifica nome, descrizione, prezzo e disponibilità di un piatto.
func EditItemHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	vars := mux.Vars(r)
	menu := ownedMenu(ctx, w, r, vars["menuId"])
	if menu == nil {
		return
	}
	f, err := parseItemForm(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	cat, i := findItem(menu, vars["categoryId"], vars["itemId"])
	if cat == nil {
		http.Error(w, "Piatto non trovato", http.StatusNotFound)
		return
	}
	item := &cat.Items[i]
	item.Name, item.Description, item.Price = f.Name, f.Description, f.Price
	item.Available = r.FormValue("available") != "" // checkbox: assente se non spuntata
	if saveMenu(ctx, w, menu) {
		redirectToMenu(w, r, menu.ID, "#item-"+item.ID)
	}
}

// DeleteItemHandler elimina un piatto.
func DeleteItemHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	vars := mux.Vars(r)
	menu := ownedMenu(ctx, w, r, vars["menuId"])
	if menu == nil {
		return
	}
	cat, i := findItem(menu, vars["categoryId"], vars["itemId"])
	if cat == nil {
		http.Error(w, "Piatto non trovato", http.StatusNotFound)
		return
	}
	imageURL := cat.Items[i].ImageURL
	cat.Items = append(cat.Items[:i], cat.Items[i+1:]...)
	if saveMenu(ctx, w, menu) {
		dropImage(ctx, menu.RestaurantID, imageURL)
		redirectToMenu(w, r, menu.ID, "")
	}
}

// UploadItemImageHandler salva la foto di un piatto (campo "image").
func UploadItemImageHandler(w http.ResponseWriter, r *http.Request) {
	// Margine per le intestazioni multipart.
	r.Body = http.MaxBytesReader(w, r.Body, maxFileSize+1<<20)

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	vars := mux.Vars(r)
	menu := ownedMenu(ctx, w, r, vars["menuId"])
	if menu == nil {
		return
	}
	cat, i := findItem(menu, vars["categoryId"], vars["itemId"])
	if cat == nil {
		http.Error(w, "Piatto non trovato", http.StatusNotFound)
		return
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			http.Error(w, "La foto è troppo grande (massimo 5 MB)", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Nessuna immagine caricata", http.StatusBadRequest)
		return
	}
	defer file.Close()
	if header.Size > maxFileSize {
		http.Error(w, "La foto è troppo grande (massimo 5 MB)", http.StatusRequestEntityTooLarge)
		return
	}
	data, err := shrinkImage(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	img := &db.DishImage{
		ID:           uuid.New().String() + ".jpg",
		RestaurantID: menu.RestaurantID,
		ContentType:  "image/jpeg",
		Data:         data,
		CreatedAt:    time.Now(),
	}
	if err := db.MongoInstance.SaveDishImage(ctx, img); err != nil {
		logger.Error("Errore nel salvataggio della foto", map[string]interface{}{"menu_id": menu.ID, "error": err.Error()})
		http.Error(w, "Errore nel salvataggio della foto", http.StatusInternalServerError)
		return
	}
	old := cat.Items[i].ImageURL
	cat.Items[i].ImageURL = img.URL()
	if !saveMenu(ctx, w, menu) {
		dropImage(ctx, menu.RestaurantID, img.URL())
		return
	}
	dropImage(ctx, menu.RestaurantID, old)
	redirectToMenu(w, r, menu.ID, "#item-"+vars["itemId"])
}

// shrinkImage decodifica JPEG, PNG, GIF o WebP e restituisce un JPEG con lato
// massimo maxImageSide, su fondo bianco. Ricodificare scarta anche i metadati
// (posizione GPS compresa) e qualsiasi contenuto che non sia un'immagine.
func shrinkImage(src io.ReadSeeker) ([]byte, error) {
	errFormat := errors.New("il file non è un'immagine valida (JPEG, PNG, GIF o WebP)")
	cfg, _, err := image.DecodeConfig(src)
	if err != nil || cfg.Width < 1 || cfg.Height < 1 {
		return nil, errFormat
	}
	if cfg.Width*cfg.Height > maxImagePixels {
		return nil, errors.New("la foto ha una risoluzione troppo alta")
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(src)
	if err != nil {
		return nil, errFormat
	}

	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if side := max(w, h); side > maxImageSide {
		w, h = max(1, w*maxImageSide/side), max(1, h*maxImageSide/side)
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)

	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// DishImageHandler serve la foto di un piatto. Ogni caricamento ha un ID nuovo,
// quindi la risposta si può tenere in cache per sempre.
func DishImageHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	img, err := db.MongoInstance.GetDishImage(ctx, mux.Vars(r)["id"])
	if err != nil {
		logger.Error("Errore nella lettura della foto", map[string]interface{}{"error": err.Error()})
		http.Error(w, "Errore nella lettura della foto", http.StatusInternalServerError)
		return
	}
	if img == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", img.ContentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeContent(w, r, "", img.CreatedAt, bytes.NewReader(img.Data))
}
