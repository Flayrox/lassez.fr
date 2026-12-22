package discordbot

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestParseCustomIDAndModalID(t *testing.T) {
	act, sid, ok := parseCustomID("img_next:349")
	if !ok || act != "img_next" || sid != "349" {
		t.Fatalf("unexpected parse: %q %q %v", act, sid, ok)
	}
	act, sid, ok = parseCustomID("note_open:351")
	if !ok || act != "note_open" || sid != "351" {
		t.Fatalf("unexpected note_open parse: %q %q %v", act, sid, ok)
	}
	if _, _, ok := parseCustomID("unknown:1"); ok {
		t.Fatalf("unknown prefix must fail")
	}
	if _, _, ok := parseCustomID("img_ok:"); ok {
		t.Fatalf("empty id must fail")
	}
	msid, ok := parseModalID("note_submit:351")
	if !ok || msid != "351" {
		t.Fatalf("unexpected modal parse: %q %v", msid, ok)
	}
	if _, ok := parseModalID("other:351"); ok {
		t.Fatalf("unexpected modal prefix must fail")
	}
}

func TestHandleButtonActionsAndModalSubmit(t *testing.T) {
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

	// modal feedback submit
	cid, err := handleFeedbackModalSubmit(context.Background(), client, nil, string(sid), "Éviter le titre hostile", "Nouveau titre propre")
	if err != nil || cid <= 0 {
		t.Fatalf("handleFeedbackModalSubmit failed: id=%d err=%v", cid, err)
	}
	updated2, err := client.GetSignal(sid)
	if err != nil {
		t.Fatal(err)
	}
	var d map[string]any
	_ = json.Unmarshal(updated2.FinalDraft, &d)
	if d["headline"] != "Nouveau titre propre" {
		t.Fatalf("expected headline updated via modal, got %v", d["headline"])
	}
}

func jsonInt(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestBuildFeedbackModalDiscordLimits(t *testing.T) {
	data := buildFeedbackModal("351")
	if utf8.RuneCountInString(data.Title) < 1 || utf8.RuneCountInString(data.Title) > 45 {
		t.Fatalf("modal title exceeds Discord 45-char limit (%d): %q", utf8.RuneCountInString(data.Title), data.Title)
	}
	for _, comp := range data.Components {
		row, ok := comp.(discordgo.ActionsRow)
		if !ok {
			continue
		}
		for _, inner := range row.Components {
			if ti, ok := inner.(discordgo.TextInput); ok {
				n := utf8.RuneCountInString(ti.Label)
				if n < 1 || n > 45 {
					t.Fatalf("TextInput %q label exceeds Discord 45-char limit (%d): %q", ti.CustomID, n, ti.Label)
				}
			}
		}
	}
}

func TestExtractFirstURLAndSignalID(t *testing.T) {
	got := extractFirstURL("Regarde cet entretien https://x.com/realmarcel1/status/2135413094494957900?s=20, super intéressant !")
	if got != "https://x.com/realmarcel1/status/2135413094494957900?s=20" {
		t.Fatalf("unexpected URL: %q", got)
	}
	if extractFirstURL("aucun lien ici") != "" {
		t.Fatalf("expected empty URL")
	}

	comps := []discordgo.MessageComponent{
		discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{CustomID: "img_ok:354"},
			},
		},
	}
	if sid := extractSignalIDFromComponents(comps); sid != "354" {
		t.Fatalf("expected signalID 354, got %q", sid)
	}
}

func TestSaveFreeDeskContext(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "discordbot_ctx_*")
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

	id, err := saveFreeDeskContext(context.Background(), client, nil, "19 déc : 73k selon l'Intérieur alors qu'il y avait 70k policiers.")
	if err != nil || id <= 0 {
		t.Fatalf("saveFreeDeskContext failed: id=%d err=%v", id, err)
	}
	items, err := client.ListEditorialCorrections(10)
	if err != nil || len(items) != 1 || !strings.Contains(items[0].Reason, "70k policiers") {
		t.Fatalf("unexpected stored context: %+v err=%v", items, err)
	}
}
