package nodes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestInferMediaCampAndMood(t *testing.T) {
	if got := InferMediaCamp("Manuel Bompard", "souriant"); got != "ally" {
		t.Fatalf("expected ally for Bompard, got %q", got)
	}
	if got := InferMediaCamp("Gabriel Attal", "meeting salle vide"); got != "opponent" {
		t.Fatalf("expected opponent for Attal, got %q", got)
	}
	if got := InferMediaCamp("Hôpital public", ""); got != "neutral" {
		t.Fatalf("expected neutral, got %q", got)
	}
	if mood := inferMediaMood("Photo souriant au meeting avec la foule"); !strings.Contains(mood, "souriant") || !strings.Contains(mood, "foule") {
		t.Fatalf("unexpected mood: %q", mood)
	}
}

func TestExtractKnownFigure(t *testing.T) {
	if got := ExtractKnownFigure("🏛️ BUDGET : MANUEL BOMPARD DÉNONCE LES ALLIANCES"); got != "Manuel Bompard" {
		t.Fatalf("expected Manuel Bompard, got %q", got)
	}
	if got := ExtractKnownFigure("Meeting de JLM à Marseille"); got != "Jean-Luc Mélenchon" {
		t.Fatalf("expected Jean-Luc Mélenchon, got %q", got)
	}
	if got := ExtractKnownFigure("Un fait divers quelconque"); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}

func TestSearchMediaBankAndSanitizeSlug(t *testing.T) {
	if got := sanitizeMediaSlug("Jean-Luc Mélenchon / Meeting!"); got != "jean-luc-melenchon-meeting" {
		t.Fatalf("unexpected slug: %q", got)
	}
	dir := t.TempDir()
	client, err := store.NewLocal(filepath.Join(dir, "test.db"), func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	_, err = client.InsertMediaBankItem(store.MediaBankItem{
		Subject:     "Manuel Bompard",
		Camp:        "ally",
		ContextTags: "souriant assemblée",
		Mood:        "souriant",
		LocalPath:   "/tmp/bompard.jpg",
		PublicURL:   "https://lassez.fr/media-bank/bompard.jpg",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.InsertMediaBankItem(store.MediaBankItem{
		Subject:     "Gabriel Attal",
		Camp:        "opponent",
		ContextTags: "meeting salle vide moche",
		Mood:        "vide, moche",
		LocalPath:   "/tmp/attal.jpg",
		PublicURL:   "https://lassez.fr/media-bank/attal.jpg",
	})
	if err != nil {
		t.Fatal(err)
	}

	hits, err := client.SearchMediaBank("Budget : Manuel Bompard dénonce les alliances", 3)
	if err != nil || len(hits) != 1 || hits[0].Subject != "Manuel Bompard" {
		t.Fatalf("expected Bompard match, got %+v err=%v", hits, err)
	}
}

func TestSaveMediaBankImageRejectsBadMime(t *testing.T) {
	// Ensure ssrf transport only runs against public or mock via direct unit test of mimeToImageExt
	if ext, ok := mimeToImageExt("image/jpeg; charset=utf-8"); !ok || ext != ".jpg" {
		t.Fatalf("expected .jpg, got %q %v", ext, ok)
	}
	if _, ok := mimeToImageExt("text/html"); ok {
		t.Fatalf("text/html must be rejected")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(make([]byte, 3000))
	}))
	defer srv.Close()
	// Loopback is blocked by newSSRFTransport by design — confirm error instead of bypass
	dir := t.TempDir()
	client, _ := store.NewLocal(filepath.Join(dir, "test.db"), func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	defer client.Close()
	t.Setenv("MEDIA_BANK_DIR", filepath.Join(dir, "bank"))
	if _, err := SaveMediaBankImage(context.Background(), client, "Test", "souriant", "", srv.URL); err == nil {
		t.Fatalf("expected SSRF block on loopback URL")
	}
	_ = os.RemoveAll(dir)
}
