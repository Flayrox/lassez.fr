package discordbot

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestParseCustomID(t *testing.T) {
	act, sid, ok := parseCustomID("img_next:349")
	if !ok || act != "img_next" || sid != "349" {
		t.Fatalf("unexpected parse: %q %q %v", act, sid, ok)
	}
	if _, _, ok := parseCustomID("unknown:1"); ok {
		t.Fatalf("unknown prefix must fail")
	}
	if _, _, ok := parseCustomID("img_ok:"); ok {
		t.Fatalf("empty id must fail")
	}
}

func TestHandleButtonActions(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "discordbot_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)
	client, err := store.NewLocal(filepath.Join(tmpDir, "test.db"), func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	draft, _ := json.Marshal(map[string]any{
		"headline":         "Test actu",
		"body":             "Contenu",
		"image_url":        "https://img.example.com/1.jpg",
		"image_candidates": []string{"https://img.example.com/1.jpg", "https://img.example.com/2.jpg"},
	})
	id, err := client.InsertChildSignal(&store.Signal{
		RawData:    []byte(`{"clusterTitle":"Test actu"}`),
		FinalDraft: draft,
		Tags:       []byte(`[]`),
		Status:     "PUBLISHED",
		Taxonomy:   "FLASH",
		Geo:        "france",
		ImageURL:   "https://img.example.com/1.jpg",
	})
	if err != nil {
		t.Fatal(err)
	}
	sid := store.ID(jsonInt(id))

	// img_ok
	resOK, err := handleButtonAction(client, "img_ok", string(sid))
	if err != nil || !strings.Contains(resOK.FooterText, "validé") {
		t.Fatalf("img_ok failed: %+v err=%v", resOK, err)
	}

	// img_next
	resNext, err := handleButtonAction(client, "img_next", string(sid))
	if err != nil || resNext.NewImageURL != "https://img.example.com/2.jpg" {
		t.Fatalf("img_next failed: %+v err=%v", resNext, err)
	}

	// img_drop
	resDrop, err := handleButtonAction(client, "img_drop", string(sid))
	if err != nil || !resDrop.RemoveImage {
		t.Fatalf("img_drop failed: %+v err=%v", resDrop, err)
	}
	updated, err := client.GetSignal(sid)
	if err != nil || updated.ImageURL != "" {
		t.Fatalf("expected empty image_url after drop, got %q err=%v", updated.ImageURL, err)
	}
}

func jsonInt(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
