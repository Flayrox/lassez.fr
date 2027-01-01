package nodes

import (
	"testing"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestApplyQuietHours(t *testing.T) {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatalf("load Europe/Paris: %v", err)
	}

	t.Run("default 00h-08h defers 03:15 to 08:00 with spacing", func(t *testing.T) {
		in := time.Date(2026, 12, 21, 3, 15, 0, 0, paris)
		got0 := applyQuietHours(in, nil, 0).In(paris)
		want0 := time.Date(2026, 12, 21, 8, 0, 0, 0, paris)
		if !got0.Equal(want0) {
			t.Fatalf("offset 0: got %v, want %v", got0, want0)
		}

		got2 := applyQuietHours(in, nil, 2).In(paris)
		want2 := time.Date(2026, 12, 21, 8, 10, 0, 0, paris)
		if !got2.Equal(want2) {
			t.Fatalf("offset 2: got %v, want %v", got2, want2)
		}
	})

	t.Run("daytime 14:30 is unchanged", func(t *testing.T) {
		in := time.Date(2026, 12, 21, 14, 30, 0, 0, paris)
		got := applyQuietHours(in, nil, 0)
		if !got.Equal(in) {
			t.Fatalf("got %v, want unchanged %v", got, in)
		}
	})

	t.Run("midnight-crossing range 23h-07h", func(t *testing.T) {
		settings := map[string]any{
			"quietHoursEnabled": true,
			"quietHoursStart":   float64(23),
			"quietHoursEnd":     float64(7),
		}

		late := time.Date(2026, 12, 21, 23, 30, 0, 0, paris)
		gotLate := applyQuietHours(late, settings, 0).In(paris)
		wantLate := time.Date(2026, 12, 22, 7, 0, 0, 0, paris)
		if !gotLate.Equal(wantLate) {
			t.Fatalf("23:30: got %v, want %v", gotLate, wantLate)
		}

		early := time.Date(2026, 12, 22, 2, 15, 0, 0, paris)
		gotEarly := applyQuietHours(early, settings, 1).In(paris)
		wantEarly := time.Date(2026, 12, 22, 7, 5, 0, 0, paris)
		if !gotEarly.Equal(wantEarly) {
			t.Fatalf("02:15: got %v, want %v", gotEarly, wantEarly)
		}

		day := time.Date(2026, 12, 22, 8, 0, 0, 0, paris)
		if gotDay := applyQuietHours(day, settings, 0); !gotDay.Equal(day) {
			t.Fatalf("08:00: got %v, want unchanged %v", gotDay, day)
		}
	})

	t.Run("disabled quiet hours leaves night time unchanged", func(t *testing.T) {
		settings := map[string]any{
			"quietHoursEnabled": false,
			"quietHoursStart":   0,
			"quietHoursEnd":     8,
		}
		in := time.Date(2026, 12, 21, 3, 15, 0, 0, paris)
		if got := applyQuietHours(in, settings, 0); !got.Equal(in) {
			t.Fatalf("disabled: got %v, want unchanged %v", got, in)
		}
	})
}

func TestShouldPublishOnPlatform(t *testing.T) {
	parentID := int64(42)
	cases := []struct {
		name           string
		platform       string
		topic          store.Signal
		socialMinScore float64
		want           bool
	}{
		{"score 68 FLASH discord allowed", "DISCORD", store.Signal{Taxonomy: "FLASH", TriageScore: 68}, 75, true},
		{"score 68 FLASH qoe allowed", "QOE", store.Signal{Taxonomy: "FLASH", TriageScore: 68}, 75, true},
		{"score 68 FLASH bluesky filtered", "BLUESKY", store.Signal{Taxonomy: "FLASH", TriageScore: 68}, 75, false},
		{"score 68 FLASH mastodon filtered", "MASTODON", store.Signal{Taxonomy: "FLASH", TriageScore: 68}, 75, false},
		{"score 68 FLASH x filtered", "X", store.Signal{Taxonomy: "FLASH", TriageScore: 68}, 75, false},
		{"score 75 FLASH bluesky allowed", "BLUESKY", store.Signal{Taxonomy: "FLASH", TriageScore: 75}, 75, true},
		{"score 75 FLASH mastodon allowed", "MASTODON", store.Signal{Taxonomy: "FLASH", TriageScore: 75}, 75, true},
		{"score 75 FLASH x allowed", "X", store.Signal{Taxonomy: "FLASH", TriageScore: 75}, 75, true},
		{"score 68 ALERTE bluesky allowed", "BLUESKY", store.Signal{Taxonomy: "ALERTE", TriageScore: 68}, 75, true},
		{"score 68 ALERTE mastodon allowed", "MASTODON", store.Signal{Taxonomy: "ALERTE", TriageScore: 68}, 75, true},
		{"score 0 manual bluesky allowed", "BLUESKY", store.Signal{Taxonomy: "FLASH", TriageScore: 0}, 75, true},
		{"score 0 manual mastodon allowed", "MASTODON", store.Signal{Taxonomy: "FLASH", TriageScore: 0}, 75, true},
		{"score 68 explicit child update bluesky allowed", "BLUESKY", store.Signal{Taxonomy: "FLASH", TriageScore: 68, IsUpdate: true, ParentSignalID: &parentID}, 75, true},
		{"score 68 generic thread followup bluesky filtered", "BLUESKY", store.Signal{Taxonomy: "FLASH", TriageScore: 68, IsUpdate: true}, 75, false},
		{"score 72 desk_brain FLASH bluesky filtered", "BLUESKY", store.Signal{Taxonomy: "FLASH", TriageScore: 72, TriageAction: "DESK_BRAIN"}, 75, false},
		{"disabled socialMinScore allows 60", "BLUESKY", store.Signal{Taxonomy: "FLASH", TriageScore: 60}, 0, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := shouldPublishOnPlatform(tc.platform, tc.topic, tc.socialMinScore); got != tc.want {
				t.Fatalf("shouldPublishOnPlatform(%q, %+v, %.0f) = %v, want %v", tc.platform, tc.topic, tc.socialMinScore, got, tc.want)
			}
		})
	}
}
