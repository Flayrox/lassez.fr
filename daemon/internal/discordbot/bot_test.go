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
	cases := []struct {
		raw, wantAct, wantID string
	}{
		{"img_next:349", "img_next", "349"},
		{"post_ok:371", "post_ok", "371"},
		{"note_open:351", "note_open", "351"},
		{"desk_pub:42", "desk_pub", "42"},
		{"desk_edit:42", "desk_edit", "42"},
		{"desk_drop:42", "desk_drop", "42"},
		{"desk_photo:42", "desk_photo", "42"},
		{"token_update_open:TWITTER_AUTH_TOKEN", "token_update_open", "TWITTER_AUTH_TOKEN"},
	}
	for _, tc := range cases {
		act, sid, ok := parseCustomID(tc.raw)
		if !ok || act != tc.wantAct || sid != tc.wantID {
			t.Fatalf("parseCustomID(%q) = %q %q %v", tc.raw, act, sid, ok)
		}
	}
	if _, _, ok := parseCustomID("unknown:1"); ok {
		t.Fatalf("unknown prefix must fail")
	}
	if _, _, ok := parseCustomID("img_ok:"); ok {
		t.Fatalf("empty id must fail")
	}
	mCases := []struct {
		raw, wantKind, wantID string
	}{
		{"note_submit:351", "note_submit", "351"},
		{"desk_edit_submit:42", "desk_edit_submit", "42"},
		{"token_update_submit:TWITTER_AUTH_TOKEN", "token_update_submit", "TWITTER_AUTH_TOKEN"},
	}
	for _, tc := range mCases {
		k, id, ok := parseModalID(tc.raw)
		if !ok || k != tc.wantKind || id != tc.wantID {
			t.Fatalf("parseModalID(%q) = %q %q %v", tc.raw, k, id, ok)
		}
	}
	if _, _, ok := parseModalID("other:351"); ok {
		t.Fatalf("unexpected modal prefix must fail")
	}
}

func assertModalLimits(t *testing.T, name string, data *discordgo.InteractionResponseData) {
	t.Helper()
	if utf8.RuneCountInString(data.Title) < 1 || utf8.RuneCountInString(data.Title) > 45 {
		t.Fatalf("%s modal title exceeds Discord 45-char limit (%d): %q", name, utf8.RuneCountInString(data.Title), data.Title)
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
					t.Fatalf("%s TextInput %q label exceeds Discord 45-char limit (%d): %q", name, ti.CustomID, n, ti.Label)
				}
			}
		}
	}
}

func TestBuildAllModalsDiscordLimits(t *testing.T) {
	assertModalLimits(t, "feedback", buildFeedbackModal("351"))
	assertModalLimits(t, "desk_edit", buildDeskEditModal("351"))
	assertModalLimits(t, "token_update", buildTokenUpdateModal("TWITTER_AUTH_TOKEN"))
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

	resOK, err := handleButtonAction(client, "img_ok", string(sid))
	if err != nil || !strings.Contains(resOK.FooterText, "validé") {
		t.Fatalf("img_ok failed: %+v err=%v", resOK, err)
	}

	resNext, err := handleButtonAction(client, "img_next", string(sid))
	if err != nil || resNext.NewImageURL != "https://img.example.com/2.jpg" {
		t.Fatalf("img_next failed: %+v err=%v", resNext, err)
	}

	resDrop, err := handleButtonAction(client, "img_drop", string(sid))
	if err != nil || !resDrop.RemoveImage {
		t.Fatalf("img_drop failed: %+v err=%v", resDrop, err)
	}
	updated, err := client.GetSignal(sid)
	if err != nil || updated.ImageURL != "" {
		t.Fatalf("expected empty image_url after drop, got %q err=%v", updated.ImageURL, err)
	}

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

func TestHandleDeskReviewActionsAndEdit(t *testing.T) {
	tmpDir := t.TempDir()
	client, err := store.NewLocal(filepath.Join(tmpDir, "test.db"), func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	makeReviewSig := func() store.ID {
		draft, _ := json.Marshal(map[string]any{"headline": "Proposition test", "body": "Corps"})
		id, err := client.InsertChildSignal(&store.Signal{
			RawData:    []byte(`{"clusterTitle":"Test","require_review":true,"articles":[{"title":"Test","content":"Base"}]}`),
			FinalDraft: draft,
			Tags:       []byte(`[]`),
			Status:     "REVIEW",
			Taxonomy:   "ALERTE",
			Geo:        "france",
		})
		if err != nil {
			t.Fatal(err)
		}
		return store.ID(jsonInt(id))
	}

	// Publish
	s1 := makeReviewSig()
	if _, err := handleDeskReviewAction(context.Background(), client, nil, "desk_pub", string(s1)); err != nil {
		t.Fatal(err)
	}
	got1, _ := client.GetSignal(s1)
	if got1.Status != "QUEUED" {
		t.Fatalf("expected QUEUED after desk_pub, got %s", got1.Status)
	}

	// Edit -> RESEARCHED + correction recorded
	s2 := makeReviewSig()
	if _, err := handleDeskEditModalSubmit(context.Background(), client, nil, string(s2), "Insiste sur la contradiction"); err != nil {
		t.Fatal(err)
	}
	got2, _ := client.GetSignal(s2)
	if got2.Status != "RESEARCHED" || !strings.Contains(string(got2.RawData), "contradiction") {
		t.Fatalf("expected RESEARCHED with adjustment in raw_data, got %s %s", got2.Status, string(got2.RawData))
	}

	// Drop -> REJECTED + negative correction recorded
	s3 := makeReviewSig()
	if _, err := handleDeskReviewAction(context.Background(), client, nil, "desk_drop", string(s3)); err != nil {
		t.Fatal(err)
	}
	got3, _ := client.GetSignal(s3)
	if got3.Status != "REJECTED" {
		t.Fatalf("expected REJECTED after desk_drop, got %s", got3.Status)
	}
	corrs, _ := client.ListEditorialCorrections(10)
	if len(corrs) < 2 {
		t.Fatalf("expected corrections logged for edit and drop, got %d", len(corrs))
	}
}

func jsonInt(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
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
	tmpDir := t.TempDir()
	client, err := store.NewLocal(filepath.Join(tmpDir, "test.db"), func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	kind, _, err := saveFreeDeskContext(context.Background(), client, nil, "19 déc : 73k selon l'Intérieur alors qu'il y avait 70k policiers, mensonge récurrent.")
	if err != nil {
		t.Fatalf("saveFreeDeskContext failed: %v", err)
	}
	if kind != "both" {
		t.Fatalf("expected kind=both for hot context + recurrence, got %q", kind)
	}
	notes, err := client.ListActiveHotContext(10)
	if err != nil || len(notes) != 1 {
		t.Fatalf("expected 1 hot_context note, got %+v err=%v", notes, err)
	}
	items, err := client.ListEditorialCorrections(10)
	if err != nil || len(items) != 1 || !strings.Contains(items[0].Reason, "70k policiers") {
		t.Fatalf("unexpected stored correction: %+v err=%v", items, err)
	}
}

func TestMediaBankAttachmentAndChannelHelpers(t *testing.T) {
	atts := []*discordgo.MessageAttachment{
		{URL: "https://cdn.discordapp.com/a.jpg", Filename: "bompard.jpg", ContentType: "image/jpeg"},
		{URL: "https://cdn.discordapp.com/b.pdf", Filename: "doc.pdf", ContentType: "application/pdf"},
		{URL: "https://cdn.discordapp.com/c.webp", Filename: "melenchon.webp", ContentType: ""},
	}
	got := extractImageAttachments(atts)
	if len(got) != 2 || got[0] != "https://cdn.discordapp.com/a.jpg" || got[1] != "https://cdn.discordapp.com/c.webp" {
		t.Fatalf("unexpected extracted attachments: %v", got)
	}
	if !isDirectImageURL("https://example.com/photo.png?size=large") || isDirectImageURL("https://example.com/page.html") {
		t.Fatalf("unexpected isDirectImageURL result")
	}
	cfg := Config{MediaBankChannelID: "bank1", FeedChannelID: "feed1", DeskChannelID: "desk1"}
	if !isManagedBankChannel(cfg, "bank1", false, "") {
		t.Fatalf("bank channel must be managed")
	}
	if !isManagedBankChannel(cfg, "thread9", true, "bank1") || !isManagedBankChannel(cfg, "thread8", true, "feed1") {
		t.Fatalf("threads under bank/feed must be managed")
	}
	if isManagedBankChannel(cfg, "random", true, "other") {
		t.Fatalf("unrelated thread must not be managed")
	}
}

func TestInferSubjectFromContextAndAttachCandidate(t *testing.T) {
	if got := inferSubjectFromContext("Images better", "", "🏛️ BUDGET : MANUEL BOMPARD DÉNONCE"); got != "Manuel Bompard" {
		t.Fatalf("expected Manuel Bompard from parent headline, got %q", got)
	}
	if got := inferSubjectFromContext("Meeting Mélenchon", "", "Autre titre"); got != "Jean-Luc Mélenchon" {
		t.Fatalf("expected Jean-Luc Mélenchon from thread name, got %q", got)
	}
	if got := inferSubjectFromContext("Thread", "Gabriel Attal salle vide", "Manuel Bompard"); got != "Gabriel Attal" {
		t.Fatalf("expected Gabriel Attal from explicit message, got %q", got)
	}

	dir := t.TempDir()
	client, err := store.NewLocal(filepath.Join(dir, "test.db"), func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	draft, _ := json.Marshal(map[string]any{
		"headline":         "Bompard",
		"image_candidates": []string{"https://old.example/1.jpg"},
	})
	id, err := client.InsertChildSignal(&store.Signal{
		RawData:    []byte(`{"clusterTitle":"Bompard"}`),
		FinalDraft: draft,
		Tags:       []byte(`[]`),
		Status:     "PUBLISHED",
		Taxonomy:   "FLASH",
		Geo:        "france",
	})
	if err != nil {
		t.Fatal(err)
	}
	sid := jsonInt(id)
	if err := appendImageCandidateToSignal(client, sid, "https://lassez.fr/media-bank/bompard-new.jpg"); err != nil {
		t.Fatal(err)
	}
	updated, _ := client.GetSignal(store.ID(sid))
	var d map[string]any
	_ = json.Unmarshal(updated.FinalDraft, &d)
	cands, _ := d["image_candidates"].([]any)
	if len(cands) != 2 || cands[0] != "https://lassez.fr/media-bank/bompard-new.jpg" {
		t.Fatalf("expected new local bank image prepended, got %v", cands)
	}
}

func TestDeskVideoReplyHelpers(t *testing.T) {
	atts := []*discordgo.MessageAttachment{
		{URL: "https://cdn.discordapp.com/manif.mp4", Filename: "manif.mp4", ContentType: "video/mp4"},
		{URL: "https://cdn.discordapp.com/doc.pdf", Filename: "doc.pdf", ContentType: "application/pdf"},
	}
	got := extractMediaAttachments(atts)
	if len(got) != 1 || got[0] != "https://cdn.discordapp.com/manif.mp4" {
		t.Fatalf("unexpected media attachments: %v", got)
	}
	if !isNoVideoReply("non pas de vidéo, mets une photo") || !isNoVideoReply("photo") {
		t.Fatalf("expected isNoVideoReply to return true")
	}
	if isNoVideoReply("regarde ce lien") {
		t.Fatalf("expected isNoVideoReply false")
	}

	dir := t.TempDir()
	client, err := store.NewLocal(filepath.Join(dir, "test.db"), func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	draft, _ := json.Marshal(map[string]any{"headline": "Manif", "needs_video_from_desk": true})
	id, err := client.InsertChildSignal(&store.Signal{
		RawData:    []byte(`{"clusterTitle":"Manif"}`),
		FinalDraft: draft,
		Tags:       []byte(`[]`),
		Status:     "REVIEW",
		Taxonomy:   "FLASH",
		Geo:        "france",
	})
	if err != nil {
		t.Fatal(err)
	}
	sid := jsonInt(id)
	if err := attachPrimaryMediaToSignal(client, sid, "https://lassez.fr/media-bank/manif.mp4"); err != nil {
		t.Fatal(err)
	}
	sig, _ := client.GetSignal(store.ID(sid))
	if sig.ImageURL != "https://lassez.fr/media-bank/manif.mp4" {
		t.Fatalf("expected image_url updated, got %q", sig.ImageURL)
	}
	var d map[string]any
	_ = json.Unmarshal(sig.FinalDraft, &d)
	if d["needs_video_from_desk"] != false {
		t.Fatalf("expected needs_video_from_desk cleared, got %v", d["needs_video_from_desk"])
	}
}

func TestHandlePostOkButton(t *testing.T) {
	dir := t.TempDir()
	client, err := store.NewLocal(filepath.Join(dir, "test.db"), func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	draft, _ := json.Marshal(map[string]any{
		"taxonomie": "FLASH",
		"headline":  "🗳️ FONCTION PUBLIQUE : LA CGT EN TÊTE",
		"body":      "🚨 🇫🇷 FLASH | Plus de 2,4 millions de fonctionnaires ont voté.",
	})
	id, err := client.InsertChildSignal(&store.Signal{
		RawData:    []byte(`{"clusterTitle":"Fonction publique"}`),
		FinalDraft: draft,
		Tags:       []byte(`[]`),
		Status:     "PUBLISHED",
		Taxonomy:   "FLASH",
		Geo:        "france",
	})
	if err != nil {
		t.Fatal(err)
	}
	sid := jsonInt(id)
	res, err := handleButtonAction(client, "post_ok", sid)
	if err != nil {
		t.Fatalf("handleButtonAction post_ok failed: %v", err)
	}
	if res.PositiveExampleID <= 0 || !strings.Contains(res.FooterText, "modèle") || !res.KeepButtons {
		t.Fatalf("unexpected button result: %+v", res)
	}
	list, err := client.ListPositiveExamples("FLASH", 10)
	if err != nil || len(list) != 1 {
		t.Fatalf("expected 1 saved positive example, got %d (err=%v)", len(list), err)
	}
	if list[0].Headline != "🗳️ FONCTION PUBLIQUE : LA CGT EN TÊTE" {
		t.Fatalf("unexpected headline: %q", list[0].Headline)
	}
	// Clicking again should upsert (no duplicate row)
	if _, err := handleButtonAction(client, "post_ok", sid); err != nil {
		t.Fatalf("second post_ok failed: %v", err)
	}
	list2, _ := client.ListPositiveExamples("FLASH", 10)
	if len(list2) != 1 {
		t.Fatalf("expected upsert deduplication, got %d rows", len(list2))
	}
}
