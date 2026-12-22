package nodes

import (
	"strings"
	"testing"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestParseXArchiveEntriesTweetsAndLikes(t *testing.T) {
	tweetsJS := `window.YTD.tweets.part0 = [
		{"tweet":{"id_str":"101","full_text":"RT @AlertesInfos Le programme de LFI repris à l'international"}},
		{"tweet":{"id_str":"102","in_reply_to_screen_name":"LeParisien","full_text":"Première fois que la photo de Mélenchon n'est pas choisie pour le faire passer pour énervé."}}
	]`
	got := parseXArchiveEntries(tweetsJS, "xnaowb", "tweet")
	if len(got) != 2 {
		t.Fatalf("expected 2 tweets parsed, got %d", len(got))
	}
	if got[0].Kind != "rt" || got[1].Kind != "reply" {
		t.Fatalf("unexpected kinds: %+v / %+v", got[0].Kind, got[1].Kind)
	}

	likeJS := `window.YTD.like.part0 = [{"like":{"tweetId":"202","fullText":"Analyse géopolitique implacable sur la souveraineté africaine.","expandedUrl":"https://x.com/i/status/202"}}]`
	likes := parseXArchiveEntries(likeJS, "xnaowb", "like")
	if len(likes) != 1 || likes[0].Kind != "like" || likes[0].ExternalID != "xlike:202" {
		t.Fatalf("unexpected like parse: %+v", likes)
	}
}

func TestParseRawPersonaText(t *testing.T) {
	raw := "Court\nTout le monde reprend le programme de LFI après le buzz de 500k likes.\n\nUn autre exemple politique très clair sur le cadrage médiatique."
	got := parseRawPersonaText(raw, "xnaowb", "tweet")
	if len(got) != 2 {
		t.Fatalf("expected 2 valid lines (ignoring short line), got %d", len(got))
	}
}

func TestComputePersonaAffinity(t *testing.T) {
	q := normalizeL2([]float32{1, 0, 0, 0})
	entries := []store.PersonaMemoryEntry{
		{Kind: "tweet", Content: "Programme LFI repris à l'étranger", Embedding: EncodeFloat32(normalizeL2([]float32{0.85, 0.527, 0, 0}))},
		{Kind: "negative", Content: "Deux agents IA se marient", Embedding: EncodeFloat32(normalizeL2([]float32{0.3, 0.954, 0, 0}))},
	}
	pos, neg, snip := ComputePersonaAffinity(q, entries)
	if pos < 0.80 || neg > 0.40 || snip == "" {
		t.Fatalf("unexpected affinity: pos=%f neg=%f snip=%q", pos, neg, snip)
	}
}

func TestIsTrustedLocalRSSHubURL(t *testing.T) {
	t.Setenv("RSSHUB_BASE_URL", "http://127.0.0.1:1200")
	if !isTrustedLocalRSSHubURL("http://127.0.0.1:1200/twitter/user/xnaowb") {
		t.Fatalf("expected local RSSHub URL accepted")
	}
	if isTrustedLocalRSSHubURL("http://127.0.0.1:4406/api/secrets") {
		t.Fatalf("expected daemon loopback URL rejected")
	}
	if isTrustedLocalRSSHubURL("http://169.254.169.254/latest/meta-data/") {
		t.Fatalf("expected cloud metadata URL rejected")
	}
	if isTrustedLocalRSSHubURL("http://127.0.0.1:1200.evil.com/x") {
		t.Fatalf("expected prefix spoofing URL rejected")
	}
}

func TestParseRSSHubTweetHTMLQuoteAndMedia(t *testing.T) {
	raw := `Regardez bien le cadrage photo ce matin.<br><img src="https://pbs.twimg.com/media/AbCd123.jpg" /><img src="https://abs.twimg.com/emoji/v2/svg/1f525.svg" /><video poster="https://pbs.twimg.com/ext_tw_video_thumb/999/img/frame.jpg"></video><div class="rsshub-quote">@LeParisien : Première une sans photo énervée de Mélenchon depuis des mois.</div>`
	mainText, qAuthor, qText, media := parseRSSHubTweetHTML(raw)
	if !strings.Contains(mainText, "cadrage photo") || strings.Contains(mainText, "Première une") {
		t.Fatalf("main text not cleanly separated from quote: %q", mainText)
	}
	if qAuthor != "leparisien" || !strings.Contains(qText, "Première une") {
		t.Fatalf("unexpected quote parse: author=%q text=%q", qAuthor, qText)
	}
	if len(media) != 2 {
		t.Fatalf("expected 2 media URLs (emoji filtered out), got %v", media)
	}
}

func TestRecencyWeightAndMP4Priority(t *testing.T) {
	now := time.Date(2026, 12, 22, 14, 0, 0, 0, time.UTC)
	if got := recencyWeight("Tue Dec 20 12:00:00 +0000 2026", now); got != 1.0 {
		t.Fatalf("recent 2026 tweet must weigh 1.0, got %f", got)
	}
	if got := recencyWeight("Mon May 10 12:00:00 +0000 2020", now); got != 0.25 {
		t.Fatalf("old 2020 tweet must weigh 0.25, got %f", got)
	}
	raw := `Violences en manif<video poster="https://pbs.twimg.com/thumb.jpg"><source src="https://video.twimg.com/clip.mp4?tag=12"></video>`
	_, _, _, media := parseRSSHubTweetHTML(raw)
	if len(media) != 2 || !strings.Contains(media[0], ".mp4") {
		t.Fatalf("expected MP4 prioritized before poster, got %v", media)
	}
}
