package publish

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"
)

func makeTinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{R: 220, G: 38, B: 38, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

func TestSplitThreadSingleAndMulti(t *testing.T) {
	// Court : 1 seul chunk, aucun suffixe (1/2).
	single := SplitThread("Un flash très court.", "https://ex.com/a", true, 300)
	if len(single) != 1 || strings.Contains(single[0], "(1/") {
		t.Fatalf("expected single post without suffix, got %+v", single)
	}

	// FLASH long (~580 car.) en 300 runes max -> 2-3 chunks <= 300, URL sur le dernier.
	flash := "🚨🇨🇺🇺🇸 FLASH | L'armée américaine a commis un attentat en bombardant le port de La Havane cette nuit, sans mandat de l'ONU ni vote du Congrès. Donald Trump s'est vanté sur son réseau social tout en menaçant l'île d'une nouvelle attaque.\n\nCette agression s'ajoute à plus de 60 ans d'asphyxie organisée pour affamer tout un peuple : 20 à 30 heures de coupures d'électricité par jour et 300 médicaments de base en pénurie. La gauche française et la CGT appellent à manifester dès ce soir partout en France contre ce crime impérialiste."
	urlStr := "https://lassez.fr/article/cuba"
	bskyChunks := SplitThread(flash, urlStr, true, 300)
	if len(bskyChunks) < 2 || len(bskyChunks) > 4 {
		t.Fatalf("expected 2-4 chunks for 580-char FLASH at 300, got %d: %+v", len(bskyChunks), bskyChunks)
	}
	for i, c := range bskyChunks {
		if n := utf8.RuneCountInString(c); n > 300 {
			t.Fatalf("chunk %d exceeds 300 runes (%d): %q", i, n, c)
		}
		wantSuffix := fmt.Sprintf("(%d/%d)", i+1, len(bskyChunks))
		if !strings.HasSuffix(c, wantSuffix) {
			t.Fatalf("chunk %d missing suffix %q: %q", i, wantSuffix, c)
		}
	}
	if !strings.Contains(bskyChunks[len(bskyChunks)-1], urlStr) {
		t.Fatalf("expected URL in last chunk, got %q", bskyChunks[len(bskyChunks)-1])
	}

	// ALERTE longue (~780 car.) en 500 runes max -> 2 chunks <= 500.
	alerte := "🔴 ALERTE INFO !\n\n" + flash + "\n\n" + strings.Repeat("Des rassemblements massifs sont annoncés dans tout le pays. ", 4)
	mastoChunks := SplitThread(alerte, "", false, 500)
	if len(mastoChunks) < 2 {
		t.Fatalf("expected >= 2 chunks for ALERTE at 500, got %d", len(mastoChunks))
	}
	for i, c := range mastoChunks {
		if n := utf8.RuneCountInString(c); n > 500 {
			t.Fatalf("masto chunk %d exceeds 500 runes (%d): %q", i, n, c)
		}
	}
}

func TestBlueskyPublishThreadWithImageAndFacets(t *testing.T) {
	pngBytes := makeTinyPNG(t)
	var blobUploaded bool
	var records []map[string]any
	recIdx := 0

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/img.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(pngBytes)
		case "/xrpc/com.atproto.identity.resolveHandle":
			_ = json.NewEncoder(w).Encode(map[string]string{"did": "did:plc:test123"})
		case "/did:plc:test123":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"service": []map[string]string{
					{"id": "#atproto_pds", "serviceEndpoint": srv.URL},
				},
			})
		case "/xrpc/com.atproto.server.createSession":
			_ = json.NewEncoder(w).Encode(map[string]string{"accessJwt": "jwt-test"})
		case "/xrpc/com.atproto.repo.uploadBlob":
			if r.Header.Get("Content-Type") != "image/png" {
				t.Errorf("expected image/png content-type, got %q", r.Header.Get("Content-Type"))
			}
			blobUploaded = true
			_ = json.NewEncoder(w).Encode(map[string]any{
				"blob": map[string]any{"$type": "blob", "mimeType": "image/png", "size": len(pngBytes)},
			})
		case "/xrpc/com.atproto.repo.createRecord":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			rec := body["record"].(map[string]any)
			records = append(records, rec)
			recIdx++
			_ = json.NewEncoder(w).Encode(map[string]string{
				"uri": fmt.Sprintf("at://did:plc:test123/app.bsky.feed.post/p%d", recIdx),
				"cid": fmt.Sprintf("cid%d", recIdx),
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	origAPI, origPLC := blueskyPublicAPI, plcDirectoryURL
	blueskyPublicAPI, plcDirectoryURL = srv.URL, srv.URL
	defer func() { blueskyPublicAPI, plcDirectoryURL = origAPI, origPLC }()

	ch := NewBluesky(BlueskyConfig{
		Identifier:       "lassez.bsky.social",
		AppPassword:      "xxxx-xxxx",
		MaxLength:        300,
		IncludeSourceURL: true,
		HTTP:             srv.Client(),
	})

	sourceURL := "https://lassez.fr/article/test"
	longBody := "🚨🇨🇺 FLASH | Déclaration avec émojis et accents éàç : les États-Unis commettent un attentat à La Havane sans mandat de l'ONU ni vote du Congrès.\n\n" +
		"Cette agression s'ajoute à plus de 60 ans de siège économique organisé pour affamer toute une population : 20 à 30 heures de coupures d'électricité par jour et pénurie de 300 médicaments essentiels."
	if err := ch.Publish(Message{
		Headline: "CUBA : ATTENTAT",
		Body:     longBody,
		URL:      sourceURL,
		ImageURL: srv.URL + "/img.png",
	}); err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	if !blobUploaded {
		t.Fatalf("expected uploadBlob to be called")
	}
	if len(records) < 2 {
		t.Fatalf("expected >= 2 thread posts, got %d", len(records))
	}
	// Image uniquement sur le post 1.
	if _, hasEmbed := records[0]["embed"]; !hasEmbed {
		t.Fatalf("expected embed image on first post")
	}
	if _, hasEmbed := records[1]["embed"]; hasEmbed {
		t.Fatalf("second post must not duplicate embed image")
	}
	// langs: ["fr"]
	langs, _ := records[0]["langs"].([]any)
	if len(langs) != 1 || langs[0] != "fr" {
		t.Fatalf("expected langs=[fr], got %+v", records[0]["langs"])
	}
	// reply.root / reply.parent sur le post 2.
	reply, ok := records[1]["reply"].(map[string]any)
	if !ok {
		t.Fatalf("expected reply on second post")
	}
	root := reply["root"].(map[string]any)
	if root["uri"] != "at://did:plc:test123/app.bsky.feed.post/p1" {
		t.Fatalf("unexpected reply.root.uri: %+v", root)
	}
	// Vérifie les offsets UTF-8 de la facet lien sur le dernier post.
	lastRec := records[len(records)-1]
	lastText := lastRec["text"].(string)
	facets, ok := lastRec["facets"].([]any)
	if !ok || len(facets) == 0 {
		t.Fatalf("expected link facet on last post %q", lastText)
	}
	f0 := facets[0].(map[string]any)
	idx := f0["index"].(map[string]any)
	bs, be := int(idx["byteStart"].(float64)), int(idx["byteEnd"].(float64))
	if gotSlice := lastText[bs:be]; gotSlice != sourceURL {
		t.Fatalf("facet UTF-8 byte slice = %q, want %q", gotSlice, sourceURL)
	}
}

func TestMastodonPublishThreadWithImageAndFallback(t *testing.T) {
	pngBytes := makeTinyPNG(t)
	var mediaUploaded bool
	var gotAlt string
	var statuses []map[string]string
	statusIdx := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/img.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(pngBytes)
		case "/missing.png":
			http.NotFound(w, r)
		case "/api/v2/media":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("ParseMultipartForm: %v", err)
			}
			f, _, err := r.FormFile("file")
			if err != nil {
				t.Errorf("missing file part: %v", err)
			} else {
				b, _ := io.ReadAll(f)
				f.Close()
				if len(b) != len(pngBytes) {
					t.Errorf("uploaded bytes=%d, want %d", len(b), len(pngBytes))
				}
			}
			gotAlt = r.FormValue("description")
			mediaUploaded = true
			w.WriteHeader(http.StatusAccepted)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "media-42"})
		case "/api/v1/statuses":
			_ = r.ParseForm()
			statusIdx++
			statuses = append(statuses, map[string]string{
				"status":         r.Form.Get("status"),
				"language":       r.Form.Get("language"),
				"media_id":       r.Form.Get("media_ids[]"),
				"in_reply_to_id": r.Form.Get("in_reply_to_id"),
			})
			_ = json.NewEncoder(w).Encode(map[string]string{"id": fmt.Sprintf("st-%d", statusIdx)})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	ch := NewMastodon(MastodonConfig{
		InstanceURL:      srv.URL,
		AccessToken:      "tok-test",
		MaxLength:        500,
		IncludeSourceURL: true,
		HTTP:             srv.Client(),
	})

	longBody := "🔴 ALERTE INFO !\n\n" + strings.Repeat("Une phrase factuelle et engagée sur le droit international à Gaza. ", 11)
	if err := ch.Publish(Message{
		Headline: "GAZA : ALERTE",
		Body:     longBody,
		URL:      "https://lassez.fr/article/gaza",
		ImageURL: srv.URL + "/img.png",
	}); err != nil {
		t.Fatalf("Mastodon Publish failed: %v", err)
	}
	if !mediaUploaded || gotAlt != "GAZA : ALERTE" {
		t.Fatalf("expected media uploaded with alt, uploaded=%v alt=%q", mediaUploaded, gotAlt)
	}
	if len(statuses) < 2 {
		t.Fatalf("expected >= 2 Mastodon statuses, got %d", len(statuses))
	}
	if statuses[0]["media_id"] != "media-42" || statuses[0]["language"] != "fr" {
		t.Fatalf("unexpected first status: %+v", statuses[0])
	}
	if statuses[1]["media_id"] != "" || statuses[1]["in_reply_to_id"] != "st-1" {
		t.Fatalf("unexpected second status: %+v", statuses[1])
	}

	// Dégradation douce : image 404 -> publication texte seul sans erreur.
	statuses = nil
	if err := ch.Publish(Message{
		Headline: "TEST 404",
		Body:     "Petit flash propre.",
		ImageURL: srv.URL + "/missing.png",
	}); err != nil {
		t.Fatalf("expected graceful fallback on 404 image, got %v", err)
	}
	if len(statuses) != 1 || statuses[0]["media_id"] != "" {
		t.Fatalf("expected single text-only status, got %+v", statuses)
	}
}
