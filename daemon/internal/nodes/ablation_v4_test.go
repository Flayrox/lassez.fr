package nodes

import (
	"testing"
)

func TestBuildGeminiBodySafetySettings(t *testing.T) {
	base := geminiParams{
		model:       "gemini-4-hydrogen",
		system:      "sys",
		user:        "user",
		temperature: 0.9,
		topP:        0.95,
		maxTokens:   1024,
	}
	body := buildGeminiBody(base, providerStudio)
	if _, exists := body["safetySettings"]; exists {
		t.Fatalf("safetySettings must be omitted when safetyThreshold is empty")
	}

	base.safetyThreshold = "BLOCK_ONLY_HIGH"
	body = buildGeminiBody(base, providerStudio)
	ss, ok := body["safetySettings"].([]any)
	if !ok || len(ss) != len(geminiSafetyCategories) {
		t.Fatalf("expected %d safetySettings entries, got %#v", len(geminiSafetyCategories), body["safetySettings"])
	}
	first, _ := ss[0].(map[string]any)
	if first["threshold"] != "BLOCK_ONLY_HIGH" || first["category"] != "HARM_CATEGORY_HARASSMENT" {
		t.Fatalf("unexpected first safety setting: %#v", first)
	}

	bodyVertex := buildGeminiBody(base, providerVertex)
	if _, ok := bodyVertex["safetySettings"].([]any); !ok {
		t.Fatalf("expected safetySettings on Vertex too")
	}
}
