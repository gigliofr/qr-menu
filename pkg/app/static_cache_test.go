package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRevalidateSetsNoCache(t *testing.T) {
	w := httptest.NewRecorder()
	revalidate(http.NotFoundHandler()).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/static/js/actions.js", nil))
	if got := w.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("Cache-Control = %q", got)
	}
}
