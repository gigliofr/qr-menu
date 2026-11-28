package logger

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/gigliofr/gokit/logx"
)

func TestLoggerGoesThroughLogxWithMasking(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	defer slog.SetDefault(old)
	slog.SetDefault(logx.New(logx.Options{App: "qr-menu", JSON: true, Output: &buf}))
	_ = Init(INFO, t.TempDir())

	SecurityEvent("LOGIN_FAILED", "Credenziali non valide", "", "93.44.12.201", "Mozilla/5.0", map[string]interface{}{
		"username": "vale@example.com",
		"reason":   "invalid_credentials",
	})
	Debug("nascosto", nil)
	out := buf.String()
	for _, leak := range []string{"vale@example.com", "93.44.12.201", "Mozilla"} {
		if strings.Contains(out, leak) {
			t.Fatalf("dato personale non mascherato %q: %s", leak, out)
		}
	}
	for _, want := range []string{`"v***@example.com"`, `"ip":"93.44.12.0"`, `"reason":"invalid_credentials"`, `"app":"qr-menu"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("manca %s nel log: %s", want, out)
		}
	}
	if strings.Contains(out, "nascosto") {
		t.Fatal("il livello minimo non è rispettato")
	}
}
