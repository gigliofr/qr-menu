package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// La CSP ammette solo script da file del sito (script-src 'self'): i template
// non devono contenere gestori di eventi inline, link javascript: né blocchi
// <script> eseguibili. Vale anche per il riquadro cookie di handlers/legal.go
// e per l'HTML generato dagli script in static/js.
func TestTemplatesCSPCompatible(t *testing.T) {
	// Template non serviti da nessuna rotta (bozze di un vecchio redesign).
	notServed := map[string]bool{
		"admin_redesigned.html":       true,
		"create_menu_redesigned.html": true,
		"edit_menu_redesigned.html":   true,
		"public_menu_redesigned.html": true,
	}

	files, err := filepath.Glob("templates/*.html")
	if err != nil || len(files) == 0 {
		t.Fatalf("template non trovati: %v", err)
	}
	files = append(files, "handlers/legal.go")
	scripts, _ := filepath.Glob("static/js/pages/*.js")
	files = append(files, scripts...)
	// script.js non è caricato da nessuna pagina (solo nella cache del service worker).
	files = append(files, "static/js/actions.js", "static/js/pwa-install.js")

	inlineHandler := regexp.MustCompile(`\son[a-z]+\s*=\s*["']`)
	jsURL := regexp.MustCompile(`(?i)href\s*=\s*["']javascript:`)
	script := regexp.MustCompile(`<script\b[^>]*>`)
	external := regexp.MustCompile(`<script[^>]*\bsrc=["']https?://`)

	for _, f := range files {
		if notServed[filepath.Base(f)] {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			if inlineHandler.MatchString(line) {
				t.Errorf("%s:%d: gestore inline: %s", f, i+1, strings.TrimSpace(line))
			}
			if jsURL.MatchString(line) {
				t.Errorf("%s:%d: link javascript:: %s", f, i+1, strings.TrimSpace(line))
			}
			if external.MatchString(line) {
				t.Errorf("%s:%d: script esterno (non ammesso dalla CSP): %s", f, i+1, strings.TrimSpace(line))
			}
			if strings.HasSuffix(f, ".html") {
				for _, tag := range script.FindAllString(line, -1) {
					if !strings.Contains(tag, "src=") && !strings.Contains(tag, `type="application/json"`) {
						t.Errorf("%s:%d: script inline: %s", f, i+1, tag)
					}
				}
			}
		}
	}
}
