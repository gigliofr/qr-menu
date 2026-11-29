package content

import (
	"testing"

	"github.com/gigliofr/gokit/contentx"
)

// La copia di riserva deve contenere tutte le pagine servite dall'app.
func TestSnapshotHasLegalPages(t *testing.T) {
	s, err := contentx.ParseSnapshot(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, e := range s.Entries {
		if e.Kind == contentx.KindPage && e.HTML != "" {
			have[e.Slug] = true
		}
	}
	for _, slug := range []string{"privacy", "cookie-policy", "terms", "legal"} {
		if !have[slug] {
			t.Errorf("manca la pagina %q nello snapshot", slug)
		}
	}
}
