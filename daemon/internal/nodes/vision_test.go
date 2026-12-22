package nodes

import "testing"

func TestVisionModelCandidates(t *testing.T) {
	video := visionModelCandidates(true)
	if len(video) != 3 || video[0] != "gemini-4-hydrogen" || video[1] != "gemini-helium" || video[2] != "gemini-3.5-flash-lite" {
		t.Fatalf("unexpected video model candidates: %v", video)
	}
	image := visionModelCandidates(false)
	if len(image) != 1 || image[0] != "gemini-3.5-flash-lite" {
		t.Fatalf("unexpected image model candidates: %v", image)
	}
}
