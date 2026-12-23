package publish

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDiscordBotPublishWithImageAndButtons(t *testing.T) {
	var gotAuth string
	var gotPath string
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"123"}`))
	}))
	defer srv.Close()

	origBase := discordAPIBase
	discordAPIBase = srv.URL
	defer func() { discordAPIBase = origBase }()

	ch := NewDiscord(DiscordConfig{
		BotToken:  "test-bot-tok",
		ChannelID: "999888",
		Footer:    "L'Assez",
	})
	err := ch.Publish(Message{
		Headline: "Test titre",
		Body:     "Corps de test",
		Taxonomy: "ALERTE",
		Geo:      "france",
		ImageURL: "https://cdn.example.com/photo.jpg",
		SignalID: "349",
	})
	if err != nil {
		t.Fatalf("Publish bot error: %v", err)
	}
	if gotAuth != "Bot test-bot-tok" || gotPath != "/channels/999888/messages" {
		t.Fatalf("unexpected auth/path: %q / %q", gotAuth, gotPath)
	}
	embeds, _ := gotBody["embeds"].([]any)
	if len(embeds) != 1 {
		t.Fatalf("expected 1 embed, got %v", gotBody)
	}
	em, _ := embeds[0].(map[string]any)
	img, _ := em["image"].(map[string]any)
	if img["url"] != "https://cdn.example.com/photo.jpg" {
		t.Fatalf("expected embed image URL, got %v", em["image"])
	}
	comps, _ := gotBody["components"].([]any)
	if len(comps) != 1 {
		t.Fatalf("expected 1 component row, got %v", gotBody["components"])
	}
	rowBytes, _ := json.Marshal(comps[0])
	for _, want := range []string{"img_ok:349", "post_ok:349", "img_next:349", "img_drop:349", "note_open:349"} {
		if !strings.Contains(string(rowBytes), want) {
			t.Fatalf("missing button %q in %s", want, string(rowBytes))
		}
	}
}
