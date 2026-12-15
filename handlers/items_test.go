package handlers

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"

	"qr-menu/db"
	"qr-menu/models"
)

func testPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestShrinkImage(t *testing.T) {
	out, err := shrinkImage(bytes.NewReader(testPNG(t, 1600, 400)))
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 800 || b.Dy() != 200 {
		t.Errorf("dimensioni = %v, attese 800x200", b)
	}
	// Un PNG trasparente diventa bianco, non nero.
	if r, _, _, _ := img.At(10, 10).RGBA(); r>>8 < 250 {
		t.Errorf("fondo non bianco: %d", r>>8)
	}
	if _, err := shrinkImage(strings.NewReader("<svg onload=alert(1)>")); err == nil {
		t.Error("un file che non è un'immagine è stato accettato")
	}
}

func TestParseItemForm(t *testing.T) {
	for _, tc := range []struct {
		name, price string
		want        float64
		ok          bool
	}{
		{"Carbonara", "12.50", 12.5, true},
		{"Carbonara", "12,50", 12.5, true},
		{"Pane", "0", 0, true},
		{"  ", "12", 0, false},
		{"Carbonara", "", 0, false},
		{"Carbonara", "-1", 0, false},
		{"Carbonara", "NaN", 0, false},
		{"Carbonara", "Inf", 0, false},
	} {
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(url.Values{"name": {tc.name}, "price": {tc.price}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		f, err := parseItemForm(r)
		if (err == nil) != tc.ok || (tc.ok && f.Price != tc.want) {
			t.Errorf("%q %q: %+v, %v", tc.name, tc.price, f, err)
		}
	}
}

func TestQRTargetAndFileSlug(t *testing.T) {
	menu := &models.Menu{ID: "m1"}
	if got := qrTarget("https://x.test", &models.Restaurant{Username: "oste"}, menu); got != "https://x.test/r/oste" {
		t.Error(got)
	}
	if got := qrTarget("https://x.test", nil, menu); got != "https://x.test/menu/m1" {
		t.Error(got)
	}
	for in, want := range map[string]string{"Menù di \"Natale\"\r\n2026": "men-di-natale-2026", "🍕": "menu"} {
		if got := fileSlug(in); got != want {
			t.Errorf("fileSlug(%q) = %q, atteso %q", in, got, want)
		}
	}
}

// Ciclo completo di un piatto e del QR su un Mongo usa e getta (MONGODB_TEST_URI).
func TestItemsAndQRWithMongo(t *testing.T) {
	uri := os.Getenv("MONGODB_TEST_URI")
	if uri == "" {
		t.Skip("MONGODB_TEST_URI non impostato")
	}
	t.Setenv("MONGODB_URI", uri)
	t.Setenv("MONGODB_DB_NAME", fmt.Sprintf("qrmenu_test_%d", time.Now().UnixNano()))
	previous := db.MongoInstance
	if err := db.Connect(); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	t.Cleanup(func() {
		_ = db.MongoInstance.DB.Drop(ctx)
		_ = db.MongoInstance.Disconnect()
		db.MongoInstance = previous
	})
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"a", "b"} {
		check(db.MongoInstance.CreateRestaurant(ctx, &models.Restaurant{ID: id, Username: "rist-" + id, Email: id + "@example.test", Name: id, IsActive: true}))
		check(db.MongoInstance.CreateSession(ctx, &models.Session{ID: "s-" + id, UserID: "u-" + id, RestaurantID: id}))
	}
	check(db.MongoInstance.CreateMenu(ctx, &models.Menu{ID: "m1", RestaurantID: "a", Name: "Pranzo", Categories: []models.MenuCategory{{ID: "c1", Name: "Primi"}}}))

	router := mux.NewRouter()
	const item = "/admin/menu/{menuId}/category/{categoryId}/item/{itemId}"
	router.HandleFunc("/admin/menu/{id}/add-item", AddItemHandler)
	router.HandleFunc("/admin/menu/{id}/complete", CompleteMenuHandler)
	router.HandleFunc(item+"/edit", EditItemHandler)
	router.HandleFunc(item+"/delete", DeleteItemHandler)
	router.HandleFunc(item+"/duplicate", DuplicateItemHandler)
	router.HandleFunc(item+"/upload-image", UploadItemImageHandler)
	router.HandleFunc("/images/dishes/{id}", DishImageHandler)
	router.HandleFunc("/menu/{id}/qr.png", MenuQRHandler)
	router.HandleFunc("/menu/{id}/qr-download", DownloadQRHandler)

	send := func(who, path, contentType string, body []byte, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
		r.Header.Set("Content-Type", contentType)
		s, _ := store.New(r, "qr-menu-session")
		s.Values["session_id"] = "s-" + who
		rec := httptest.NewRecorder()
		check(s.Save(r, rec))
		r = httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
		r.Header.Set("Content-Type", contentType)
		for _, c := range rec.Result().Cookies() {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: stato %d, atteso %d: %s", who, path, w.Code, want, w.Body.String())
		}
		return w
	}
	form := func(who, path string, v url.Values, want int) {
		t.Helper()
		send(who, path, "application/x-www-form-urlencoded", []byte(v.Encode()), want)
	}
	upload := func(who, path string, data []byte, want int) {
		t.Helper()
		var b bytes.Buffer
		mw := multipart.NewWriter(&b)
		fw, _ := mw.CreateFormFile("image", "foto.jpg")
		_, _ = fw.Write(data)
		_ = mw.Close()
		send(who, path, mw.FormDataContentType(), b.Bytes(), want)
	}
	items := func() []models.MenuItem {
		t.Helper()
		m, err := db.MongoInstance.GetMenuByID(ctx, "m1")
		check(err)
		return m.Categories[0].Items
	}
	images := func() int64 {
		t.Helper()
		n, err := db.MongoInstance.DB.Collection("dish_images").CountDocuments(ctx, bson.M{})
		check(err)
		return n
	}

	dish := url.Values{"category_id": {"c1"}, "name": {"Carbonara"}, "description": {"Guanciale"}, "price": {"12.5"}}
	form("b", "/admin/menu/m1/add-item", dish, http.StatusNotFound) // menu di un altro ristorante
	form("a", "/admin/menu/m1/add-item", dish, http.StatusSeeOther)
	got := items()
	if len(got) != 1 || got[0].Name != "Carbonara" || got[0].Price != 12.5 || !got[0].Available {
		t.Fatalf("piatto aggiunto: %+v", got)
	}

	base := "/admin/menu/m1/category/c1/item/" + got[0].ID
	form("b", base+"/edit", dish, http.StatusNotFound)
	form("a", base+"/edit", url.Values{"name": {"Gricia"}, "price": {"11"}}, http.StatusSeeOther)
	if got = items(); got[0].Name != "Gricia" || got[0].Price != 11 || got[0].Available {
		t.Fatalf("piatto modificato: %+v", got)
	}

	upload("b", base+"/upload-image", testPNG(t, 20, 20), http.StatusNotFound)
	upload("a", base+"/upload-image", []byte("non è una foto"), http.StatusBadRequest)
	upload("a", base+"/upload-image", make([]byte, maxFileSize+2<<20), http.StatusRequestEntityTooLarge)
	upload("a", base+"/upload-image", testPNG(t, 20, 20), http.StatusSeeOther)
	first := items()[0].ImageURL
	upload("a", base+"/upload-image", testPNG(t, 30, 30), http.StatusSeeOther)
	second := items()[0].ImageURL
	if first == second || images() != 1 {
		t.Fatalf("la foto sostituita non è stata eliminata: %q %q, %d foto", first, second, images())
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/"+second, nil))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("foto: %d %s", w.Code, w.Header())
	}

	// Il duplicato condivide la foto: resta finché qualcuno la usa.
	form("a", base+"/duplicate", nil, http.StatusSeeOther)
	form("b", base+"/delete", nil, http.StatusNotFound)
	form("a", base+"/delete", nil, http.StatusSeeOther)
	if got = items(); len(got) != 1 || images() != 1 {
		t.Fatalf("dopo l'eliminazione: %d piatti, %d foto", len(got), images())
	}
	form("a", "/admin/menu/m1/category/c1/item/"+got[0].ID+"/delete", nil, http.StatusSeeOther)
	if len(items()) != 0 || images() != 0 {
		t.Fatalf("foto orfane: %d", images())
	}

	qr := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w
	}
	if w := qr("/menu/m1/qr.png"); w.Code != http.StatusNotFound {
		t.Fatalf("QR di una bozza: %d", w.Code)
	}
	form("a", "/admin/menu/m1/complete", nil, http.StatusFound)
	for _, p := range []string{"/menu/m1/qr.png", "/menu/m1/qr-download"} {
		w := qr(p)
		if _, err := png.Decode(w.Body); w.Code != http.StatusOK || err != nil {
			t.Fatalf("%s: %d %v", p, w.Code, err)
		}
	}
	if cd := qr("/menu/m1/qr-download").Header().Get("Content-Disposition"); cd != `attachment; filename="qrcode_pranzo.png"` {
		t.Errorf("Content-Disposition = %s", cd)
	}
}
