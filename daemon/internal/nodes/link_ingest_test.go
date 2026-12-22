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
