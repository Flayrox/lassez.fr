package nodes

import (
	"strings"
	"testing"
)

func TestParseXStatusURL(t *testing.T) {
	h, id, ok := parseXStatusURL("https://x.com/realmarcel1/status/2135413094494957900?s=20")
	if !ok || h != "realmarcel1" || id != "2135413094494957900" {
		t.Fatalf("unexpected parse: %q %q %v", h, id, ok)
	}
	h, id, ok = parseXStatusURL("https://twitter.com/AlertesInfos/status/123456")
	if !ok || h != "AlertesInfos" || id != "123456" {
		t.Fatalf("unexpected twitter parse: %q %q %v", h, id, ok)
	}
	if _, _, ok := parseXStatusURL("https://www.lemonde.fr/politique/article"); ok {
		t.Fatalf("non-X URL must return false")
	}
}

func TestParseFXTweetJSON(t *testing.T) {
	sample := `{
		"code": 200,
		"tweet": {
			"text": "Entretien exceptionnel avec JLM sur les mobilisations du 19 décembre.",
			"author": {"name": "Marcel", "screen_name": "realmarcel1"},
			"quote": {
				"text": "Lula apporte son soutien à Mélenchon.",
				"author": {"name": "Clémence Guetté", "screen_name": "Clemence_Guette"}
			},
			"media": {
				"videos": [{"url": "https://video.twimg.com/clip.mp4", "thumbnail_url": "https://pbs.twimg.com/thumb.jpg"}]
			}
		}
	}`
	title, content, media, video, err := parseFXTweetJSON([]byte(sample))
	if err != nil {
		t.Fatalf("parseFXTweetJSON error: %v", err)
	}
	if !strings.Contains(title, "Entretien exceptionnel") {
		t.Fatalf("unexpected title: %q", title)
	}
	if !strings.Contains(content, "@realmarcel1") || !strings.Contains(content, "Clemence_Guette") || !strings.Contains(content, "Lula") {
		t.Fatalf("missing author or quote in content: %s", content)
	}
	if video != "https://video.twimg.com/clip.mp4" || len(media) != 2 {
		t.Fatalf("unexpected media/video: video=%q media=%v", video, media)
	}
}

func TestExtractExternalURLsFromText(t *testing.T) {
	text := "Un long entretien https://legrandcontinent.eu/fr/2026/12/21/entretien/ et aussi https://x.com/foo/status/123 et https://pbs.twimg.com/media/abc.jpg et https://t.co/xyz123."
	urls := extractExternalURLsFromText(text)
	if len(urls) != 2 {
		t.Fatalf("expected 2 external URLs, got %d: %v", len(urls), urls)
	}
	if urls[0] != "https://legrandcontinent.eu/fr/2026/12/21/entretien/" {
		t.Fatalf("unexpected first URL: %q", urls[0])
	}
	if urls[1] != "https://t.co/xyz123" {
		t.Fatalf("unexpected second URL: %q", urls[1])
	}
}

func TestParseLinkAnglesJSON(t *testing.T) {
	rawSkip := `{"worth_posting": false, "skip_reason": "Rien de nouveau ni d'assez fort.", "angles": []}`
	resSkip, err := parseLinkAnglesJSON(rawSkip)
	if err != nil || resSkip.WorthPosting || len(resSkip.Angles) != 0 || !strings.Contains(resSkip.SkipReason, "Rien de nouveau") {
		t.Fatalf("unexpected skip result: %+v err=%v", resSkip, err)
	}

	rawKeep := "```json\n" + `{
		"worth_posting": true,
		"skip_reason": "",
		"angles": [
			{"title": "Angle 1", "angle": "Constituante", "taxonomy": "ALERTE", "geo": "france", "summary": "Détails concrets."},
			{"title": "Angle 2", "angle": "Salaire", "taxonomy": "INVALID", "geo": "mars", "summary": "Hausse du SMIC."},
			{"title": "Angle 3", "angle": "Écologie", "taxonomy": "FLASH", "geo": "france", "summary": "Planification."},
			{"title": "Angle 4", "angle": "Trop", "taxonomy": "FLASH", "geo": "france", "summary": "Ignoré."}
		]
	}` + "\n```"
	resKeep, err := parseLinkAnglesJSON(rawKeep)
	if err != nil {
		t.Fatalf("parseLinkAnglesJSON error: %v", err)
	}
	if !resKeep.WorthPosting || len(resKeep.Angles) != 3 {
		t.Fatalf("expected 3 capped angles, got %+v", resKeep)
	}
	if resKeep.Angles[1].Taxonomy != "FLASH" || resKeep.Angles[1].Geo != "france" {
		t.Fatalf("expected normalized fallback taxonomy/geo, got %+v", resKeep.Angles[1])
	}
}
