package nodes

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
)

// TestBuildGeminiBodyRechercheWeb — l'outil google_search (grounding) est
// attaché quand search=true : c'est ce qui fait réellement chercher le modèle
// sur internet à chaque appel.
func TestBuildGeminiBodyRechercheWeb(t *testing.T) {
	body := buildGeminiBody(geminiParams{
		apiKey: "K", model: "gemini-x", system: "S", user: "U",
		temperature: 0.9, topP: 0.95, maxTokens: 8192, search: true,
		responseSchema: schemaEditorialist(),
	}, providerStudio)
	tools, ok := body["tools"].([]any)
	if !ok || len(tools) != 1 {
		t.Fatalf("tools attendu : %v", body["tools"])
	}
	first, ok := tools[0].(map[string]any)
	if !ok || first["google_search"] == nil {
		t.Fatalf("outil google_search attendu : %v", tools[0])
	}

	gc := body["generationConfig"].(map[string]any)
	if gc["temperature"] != float32(0.9) {
		t.Errorf("temperature attendue 0.9, obtenu %v", gc["temperature"])
	}
	if gc["maxOutputTokens"] != int32(8192) {
		t.Errorf("maxOutputTokens attendu 8192, obtenu %v", gc["maxOutputTokens"])
	}
	if gc["responseMimeType"] != "application/json" {
		t.Errorf("responseMimeType attendu application/json, obtenu %v", gc["responseMimeType"])
	}
	if _, ok := gc["responseSchema"].(map[string]any); !ok {
		t.Errorf("responseSchema attendu, obtenu %v", gc["responseSchema"])
	}
}

// TestBuildGeminiBodySansRecherche — search=false → aucun outil, et le
// système/le contenu user sont bien séparés (system_instruction).
func TestBuildGeminiBodySansRecherche(t *testing.T) {
	body := buildGeminiBody(geminiParams{
		apiKey: "K", model: "gemini-x", system: "SYSTÈME", user: "USER",
		search: false,
	}, providerStudio)
	if _, ok := body["tools"]; ok {
		t.Errorf("tools ne doit pas exister sans recherche : %v", body["tools"])
	}
	sys := body["system_instruction"].(map[string]any)
	parts := sys["parts"].([]any)
	text := parts[0].(map[string]any)["text"]
	if text != "SYSTÈME" {
		t.Errorf("system_instruction attendu SYSTÈME, obtenu %v", text)
	}
	contents := body["contents"].([]any)
	first := contents[0].(map[string]any)
	if first["role"] != "user" {
		t.Errorf("role user attendu, obtenu %v", first["role"])
	}
}

// TestBuildGeminiBodyThinking — un thinkingBudget > 0 doit ajouter
// generationConfig.thinkingConfig.thinkingBudget (le mode raisonnement),
// absent quand le budget est à 0.
func TestBuildGeminiBodyThinking(t *testing.T) {
	body := buildGeminiBody(geminiParams{apiKey: "K", model: "m", system: "S", user: "U", thinkingBudget: 8192}, providerStudio)
	gc := body["generationConfig"].(map[string]any)
	th, ok := gc["thinkingConfig"].(map[string]any)
	if !ok {
		t.Fatalf("thinkingConfig attendu avec budget > 0 : %v", gc)
	}
	if th["thinkingBudget"] != int32(8192) {
		t.Errorf("thinkingBudget attendu 8192, obtenu %v", th["thinkingBudget"])
	}
	// Budget à 0 → pas de thinkingConfig.
	body0 := buildGeminiBody(geminiParams{apiKey: "K", model: "m", system: "S", user: "U"}, providerStudio)
	gc0 := body0["generationConfig"].(map[string]any)
	if _, ok := gc0["thinkingConfig"]; ok {
		t.Errorf("thinkingConfig ne doit pas exister avec budget 0 : %v", gc0)
	}
}

func TestOrderedSchemaAndBestPracticeBodyFields(t *testing.T) {
	rawSchema := orderedSchemaEditorialistJSON()
	if !json.Valid(rawSchema) {
		t.Fatalf("orderedSchemaEditorialistJSON must be valid JSON")
	}
	s := string(rawSchema)
	idxTax := strings.Index(s, `"taxonomie"`)
	idxGeo := strings.Index(s, `"geo"`)
	idxAngle := strings.Index(s, `"angle_editorial"`)
	idxHead := strings.Index(s, `"headline"`)
	idxBody := strings.Index(s, `"body"`)
	if !(idxTax < idxGeo && idxGeo < idxAngle && idxAngle < idxHead && idxHead < idxBody) {
		t.Fatalf("expected logical property order taxonomie < geo < angle_editorial < headline < body")
	}

	body := buildGeminiBody(geminiParams{
		apiKey:            "K",
		model:             "gemini-4-hydrogen",
		system:            "S",
		user:              "FINAL",
		fewShotTurns:      []geminiTurn{{Role: "user", Text: "EX_IN"}, {Role: "model", Text: "EX_OUT"}},
		temperature:       1.0,
		omitTopP:          true,
		thinkingLevel:     "low",
		includeThoughts:   true,
		responseSchemaRaw: rawSchema,
	}, providerStudio)
	gc := body["generationConfig"].(map[string]any)
	if _, hasTopP := gc["topP"]; hasTopP {
		t.Fatalf("topP must be omitted when omitTopP=true")
	}
	tc := gc["thinkingConfig"].(map[string]any)
	if tc["includeThoughts"] != true || tc["thinkingLevel"] != "low" {
		t.Fatalf("unexpected thinkingConfig: %#v", tc)
	}
	contents := body["contents"].([]any)
	if len(contents) != 3 {
		t.Fatalf("expected 3 contents turns (2 few-shot + 1 final user), got %d", len(contents))
	}
	if contents[1].(map[string]any)["role"] != "model" {
		t.Fatalf("expected second turn role=model")
	}
}

// TestBuildGeminiBodyVertex — le corps pour Vertex AI est en camelCase
// (systemInstruction) et porte l'outil googleSearch : c'est ce qui
// fait chercher le modèle sur internet sur le chemin payant fiable.
func TestBuildGeminiBodyVertex(t *testing.T) {
	body := buildGeminiBody(geminiParams{
		apiKey: "K", model: "gemini-x", system: "S", user: "U", search: true,
		responseSchema: jsonObj(map[string]any{
			"approved": jsonBool("true si accepté"),
			"score":    map[string]any{"type": "integer", "description": "Note 0-100"},
			"reason":   jsonStr("Justification"),
		}, []string{"approved", "score", "reason"}),
	}, providerVertex)
	if _, ok := body["system_instruction"]; ok {
		t.Errorf("Vertex ne doit PAS utiliser system_instruction (snake_case) : %v", body["system_instruction"])
	}
	sys, ok := body["systemInstruction"].(map[string]any)
	if !ok {
		t.Fatalf("systemInstruction camelCase attendu : %v", body)
	}
	parts := sys["parts"].([]any)
	if parts[0].(map[string]any)["text"] != "S" {
		t.Errorf("systemInstruction texte attendu S, obtenu %v", parts[0])
	}
	tools, ok := body["tools"].([]any)
	if !ok || len(tools) != 1 {
		t.Fatalf("tools attendu : %v", body["tools"])
	}
	first, ok := tools[0].(map[string]any)
	if !ok || first["googleSearch"] == nil {
		t.Fatalf("outil googleSearch attendu : %v", tools[0])
	}
	gc := body["generationConfig"].(map[string]any)
	if gc["responseMimeType"] != "application/json" {
		t.Errorf("responseMimeType attendu application/json, obtenu %v", gc["responseMimeType"])
	}
}

// TestFetchVertexToken — l'échange JWT → token OAuth2 complet, sans réseau :
// une clé RSA générée, un faux serveur de token qui vérifie la signature du
// JWT, et le token récupéré doit être celui du serveur.
func TestFetchVertexToken(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	pemKey := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})

	var ts *httptest.Server
	ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("form illisible : %v", err)
		}
		if got := r.Form.Get("grant_type"); got != "urn:ietf:params:oauth:grant-type:jwt-bearer" {
			t.Errorf("grant_type attendu jwt-bearer, obtenu %q", got)
		}
		assertion := r.Form.Get("assertion")
		parts := strings.Split(assertion, ".")
		if len(parts) != 3 {
			t.Fatalf("assertion JWT mal formée (%d segments)", len(parts))
		}
		// Vérifie la signature RS256 du JWT avec la clé publique.
		sig, err := base64.RawURLEncoding.DecodeString(parts[2])
		if err != nil {
			t.Fatalf("signature JWT illisible : %v", err)
		}
		digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
		if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, digest[:], sig); err != nil {
			t.Fatalf("signature JWT invalide : %v", err)
		}
		// Le JWT doit demander le scope cloud-platform et l'audience = token_uri.
		claimsRaw, _ := base64.RawURLEncoding.DecodeString(parts[1])
		var claims map[string]any
		_ = json.Unmarshal(claimsRaw, &claims)
		if claims["scope"] != "https://www.googleapis.com/auth/cloud-platform" {
			t.Errorf("scope cloud-platform attendu, obtenu %v", claims["scope"])
		}
		if claims["aud"] != ts.URL {
			t.Errorf("audience = token_uri attendue, obtenue %v", claims["aud"])
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-123", "expires_in": 3599})
	}))
	defer ts.Close()

	saJSON := fmt.Sprintf(`{"client_email":"robot@proj.iam.gserviceaccount.com","private_key":%q,"token_uri":%q}`, string(pemKey), ts.URL)
	tok, exp, err := fetchVertexToken(context.Background(), saJSON)
	if err != nil {
		t.Fatal(err)
	}
	if tok != "tok-123" {
		t.Errorf("token attendu tok-123, obtenu %s", tok)
	}
	if !exp.After(time.Now()) {
		t.Errorf("expiration du token dans le passé")
	}
}

// TestFetchVertexTokenErreur — un JSON invalide ou une clé PEM cassée doivent
// renvoyer une erreur claire, pas un crash.
func TestFetchVertexTokenErreur(t *testing.T) {
	if _, _, err := fetchVertexToken(context.Background(), "pas du json"); err == nil {
		t.Errorf("JSON invalide doit échouer")
	}
	if _, _, err := fetchVertexToken(context.Background(), `{"client_email":"a@b","private_key":"pas une clé"}`); err == nil {
		t.Errorf("clé PEM invalide doit échouer")
	}
}

// TestVertexAIConfig — la résolution du secours depuis les settings : sans
// compte de service → nil (pas de secours) ; avec → project_id extrait du
// JSON et région par défaut « global ».
func TestVertexAIConfig(t *testing.T) {
	saJSON := `{"project_id":"lassez-prod-123","client_email":"r@x","private_key":"k"}`
	resolver := config.NewResolverFromProvider(func() (map[string]any, error) {
		return map[string]any{"vertexServiceAccount": saJSON}, nil
	})
	vc := VertexAIConfig(resolver)
	if vc == nil {
		t.Fatal("vertex config attendue")
	}
	if vc.ProjectID != "lassez-prod-123" {
		t.Errorf("project_id attendu lassez-prod-123, obtenu %s", vc.ProjectID)
	}
	if vc.Region != "global" {
		t.Errorf("région par défaut global attendue, obtenue %s", vc.Region)
	}
	if vc.ServiceAccountJSON != saJSON {
		t.Errorf("le JSON du compte de service doit être conservé")
	}

	resolver2 := config.NewResolverFromProvider(func() (map[string]any, error) {
		return map[string]any{"vertexRegion": "europe-west1"}, nil
	})
	if vc2 := VertexAIConfig(resolver2); vc2 != nil {
		t.Errorf("sans compte de service → nil attendu, obtenu %+v", vc2)
	}
}

// TestBuildGeminiBodyPresets — les presets par nœud respectent les contrats :
// Tri strict (basse température), Rédaction créative (haute).
func TestBuildGeminiBodyPresets(t *testing.T) {
	if researchTemp != 0.1 {
		t.Errorf("Tri doit être strict (temp 0.1) : research=%v", researchTemp)
	}
	if editorTemp < 0.8 {
		t.Errorf("Rédaction doit être créative (temp ≥ 0.8) : %v", editorTemp)
	}
	if editorTokens < 4096 {
		t.Errorf("Rédaction doit pouvoir produire de longs brouillons : %v tokens", editorTokens)
	}
}

func TestBuildGeminiBodyGemini4ThinkingLevel(t *testing.T) {
	body := buildGeminiBody(geminiParams{
		apiKey: "K", model: "gemini-4-hydrogen", system: "S", user: "U",
		maxTokens: 8192, thinkingBudget: 8192,
	}, providerStudio)
	gc := body["generationConfig"].(map[string]any)
	th, ok := gc["thinkingConfig"].(map[string]any)
	if !ok {
		t.Fatalf("thinkingConfig attendu pour gemini-4-hydrogen : %v", gc)
	}
	if th["thinkingLevel"] != "high" {
		t.Errorf("thinkingLevel attendu high, obtenu %v", th["thinkingLevel"])
	}
	if _, hasBudget := th["thinkingBudget"]; hasBudget {
		t.Errorf("thinkingBudget ne doit PAS être envoyé à Gemini 4 : %v", th)
	}
	if gc["maxOutputTokens"].(int32) < 16384 {
		t.Errorf("maxOutputTokens attendu >= 16384 pour Gemini 4, obtenu %v", gc["maxOutputTokens"])
	}

	// Gemini 3.x conserve thinkingBudget.
	body3 := buildGeminiBody(geminiParams{
		apiKey: "K", model: "gemini-3.8-flash", system: "S", user: "U",
		maxTokens: 8192, thinkingBudget: 8192,
	}, providerStudio)
	gc3 := body3["generationConfig"].(map[string]any)
	th3 := gc3["thinkingConfig"].(map[string]any)
	if th3["thinkingBudget"] != int32(8192) {
		t.Errorf("thinkingBudget attendu 8192 pour gemini-3.8-flash, obtenu %v", th3["thinkingBudget"])
	}
}

func TestGeminiHTTPTimeoutExceedsEditorialist(t *testing.T) {
	if geminiHTTPClient.Timeout < 250*time.Second {
		t.Fatalf("geminiHTTPClient.Timeout doit être >= 250s, obtenu %v", geminiHTTPClient.Timeout)
	}
}

func TestCallGeminiWithPoolRotatesWithGroundingIntact(t *testing.T) {
	var seenKeys []string
	var seenTools []bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("x-goog-api-key")
		seenKeys = append(seenKeys, key)
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, hasTools := body["tools"]
		seenTools = append(seenTools, hasTools)

		w.Header().Set("Content-Type", "application/json")
		if key == "pool-1" {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":429,"message":"quota exceeded per minute"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"OK"}]}}]}`))
	}))
	defer srv.Close()

	prevBase := geminiRESTBase
	geminiRESTBase = srv.URL
	defer func() { geminiRESTBase = prevBase }()

	keys := []NamedAPIKey{
		{Index: 91, Key: "pool-1"},
		{Index: 92, Key: "pool-2"},
	}
	text, usedKey, err := CallGeminiWithPool(context.Background(), keys, geminiParams{
		model:       "gemini-helium",
		system:      "sys",
		user:        "usr",
		temperature: 0.2,
		topP:        0.9,
		maxTokens:   64,
		search:      true,
	})
	if err != nil {
		t.Fatalf("CallGeminiWithPool failed: %v", err)
	}
	if text != "OK" || usedKey.Index != 92 {
		t.Fatalf("attendu OK sur clé #92, obtenu text=%q key=%+v", text, usedKey)
	}
	if len(seenKeys) != 2 || !seenTools[0] || !seenTools[1] {
		t.Fatalf("google_search doit être préservé lors de la rotation entre clés: keys=%v tools=%v", seenKeys, seenTools)
	}
}
