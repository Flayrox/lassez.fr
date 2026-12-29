package publish

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var (
	blueskyPublicAPI = "https://bsky.social"
	plcDirectoryURL  = "https://plc.directory"
	bskyURLRe        = regexp.MustCompile(`https?://[^\s<>"']+`)
)

const blueskyMaxImageBytes = 950_000

// BlueskyConfig configures the Bluesky channel (ATProto).
type BlueskyConfig struct {
	Identifier       string // handle, e.g. lassez.bsky.social (BLUESKY_IDENTIFIER)
	AppPassword      string // app password, not the account password (BLUESKY_APP_PASSWORD)
	MaxLength        int    // 300 by default
	IncludeSourceURL bool
	HTTP             *http.Client
}

type blueskyChannel struct {
	cfg BlueskyConfig
}

type bskyPostRef struct {
	URI string `json:"uri"`
	CID string `json:"cid"`
}

// NewBluesky creates the Bluesky channel.
func NewBluesky(cfg BlueskyConfig) Channel {
	if cfg.MaxLength <= 0 {
		cfg.MaxLength = 300
	}
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{Timeout: 30 * time.Second}
	}
	return &blueskyChannel{cfg: cfg}
}

func (c *blueskyChannel) Name() string { return "BLUESKY" }

func (c *blueskyChannel) Publish(msg Message) error {
	identifier := credential(c.cfg.Identifier, "BLUESKY_IDENTIFIER")
	appPassword := credential(c.cfg.AppPassword, "BLUESKY_APP_PASSWORD")
	if identifier == "" || appPassword == "" {
		return fmt.Errorf("[BLUESKY] identifier/mot de passe app manquants (BLUESKY_IDENTIFIER, BLUESKY_APP_PASSWORD)")
	}

	// 1. Handle → DID (via the public API), then PDS from the DID document.
	did, err := c.resolveHandle(identifier)
	if err != nil {
		return err
	}
	pdsURL, err := c.pdsFor(did)
	if err != nil {
		return err
	}

	// 2. Create an app session to get an access JWT.
	accessJWT, err := c.createSession(pdsURL, identifier, appPassword)
	if err != nil {
		return err
	}

	// 3. Build clean thread chunks (1 post if it fits, otherwise (1/N) .. (N/N)).
	chunks := SplitThread(BuildSocialBody(msg), msg.URL, c.cfg.IncludeSourceURL, c.cfg.MaxLength)
	if len(chunks) == 0 {
		return fmt.Errorf("[BLUESKY] message vide")
	}

	// 4. Optional image upload (best-effort: falls back to text-only if download/upload fails).
	var imageBlob map[string]any
	if strings.TrimSpace(msg.ImageURL) != "" {
		data, ct, _, imgErr := downloadPublishImage(c.cfg.HTTP, msg.ImageURL, blueskyMaxImageBytes)
		if imgErr != nil {
			log.Printf("[BLUESKY] ⚠️ Image ignorée (%v) — publication texte seul.", imgErr)
		} else if blob, upErr := c.uploadBlob(pdsURL, accessJWT, data, ct); upErr != nil {
			log.Printf("[BLUESKY] ⚠️ Upload blob échoué (%v) — publication texte seul.", upErr)
		} else {
			imageBlob = blob
		}
	}

	// 5. Publish chunk(s) as a chained ATProto thread.
	var rootRef, prevRef bskyPostRef
	alt := Truncate(strings.TrimSpace(msg.Headline), 300)
	if alt == "" {
		alt = "Illustration L'Assez"
	}
	for i, text := range chunks {
		post := map[string]any{
			"$type":     "app.bsky.feed.post",
			"text":      text,
			"langs":     []string{"fr"},
			"createdAt": time.Now().UTC().Format(time.RFC3339),
		}
		if facets := extractURLFacets(text); len(facets) > 0 {
			post["facets"] = facets
		}
		if i == 0 && imageBlob != nil {
			post["embed"] = map[string]any{
				"$type": "app.bsky.embed.images",
				"images": []map[string]any{
					{"alt": alt, "image": imageBlob},
				},
			}
		}
		if i > 0 && rootRef.URI != "" && prevRef.URI != "" {
			post["reply"] = map[string]any{
				"root":   map[string]string{"uri": rootRef.URI, "cid": rootRef.CID},
				"parent": map[string]string{"uri": prevRef.URI, "cid": prevRef.CID},
			}
		}

		ref, err := c.createRecord(pdsURL, accessJWT, did, post)
		if err != nil {
			return err
		}
		if i == 0 {
			rootRef = ref
		}
		prevRef = ref
	}
	return nil
}

func extractURLFacets(text string) []map[string]any {
	idxs := bskyURLRe.FindAllStringIndex(text, -1)
	if len(idxs) == 0 {
		return nil
	}
	var facets []map[string]any
	for _, pair := range idxs {
		start, end := pair[0], pair[1]
		raw := text[start:end]
		trimmed := strings.TrimRight(raw, ".,;:!?)»\"")
		if trimmed == "" {
			continue
		}
		end = start + len(trimmed)
		facets = append(facets, map[string]any{
			"index": map[string]int{
				"byteStart": start,
				"byteEnd":   end,
			},
			"features": []map[string]any{
				{
					"$type": "app.bsky.richtext.facet#link",
					"uri":   trimmed,
				},
			},
		})
	}
	return facets
}

func (c *blueskyChannel) uploadBlob(pdsURL, accessJWT string, data []byte, contentType string) (map[string]any, error) {
	req, err := http.NewRequest(http.MethodPost, pdsURL+"/xrpc/com.atproto.repo.uploadBlob", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", "Bearer "+accessJWT)

	resp, err := c.cfg.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return nil, fmt.Errorf("uploadBlob HTTP %d: %s", resp.StatusCode, truncateStr(string(b), 300))
	}
	var out struct {
		Blob map[string]any `json:"blob"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	if len(out.Blob) == 0 {
		return nil, fmt.Errorf("uploadBlob sans objet blob")
	}
	return out.Blob, nil
}

func (c *blueskyChannel) createRecord(pdsURL, accessJWT, did string, post map[string]any) (bskyPostRef, error) {
	record := map[string]any{
		"repo":       did,
		"collection": "app.bsky.feed.post",
		"record":     post,
	}
	body, _ := json.Marshal(record)

	req, err := http.NewRequest(http.MethodPost, pdsURL+"/xrpc/com.atproto.repo.createRecord", bytes.NewReader(body))
	if err != nil {
		return bskyPostRef{}, fmt.Errorf("[BLUESKY] %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessJWT)

	resp, err := c.cfg.HTTP.Do(req)
	if err != nil {
		return bskyPostRef{}, fmt.Errorf("[BLUESKY] %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return bskyPostRef{}, fmt.Errorf("[BLUESKY] erreur HTTP %d: %s", resp.StatusCode, truncateStr(string(data), 300))
	}
	var ref bskyPostRef
	_ = json.NewDecoder(resp.Body).Decode(&ref)
	return ref, nil
}

func (c *blueskyChannel) resolveHandle(handle string) (string, error) {
	endpoint := strings.TrimRight(blueskyPublicAPI, "/") + "/xrpc/com.atproto.identity.resolveHandle?handle=" + url.QueryEscape(handle)
	req, _ := http.NewRequest(http.MethodGet, endpoint, nil)
	resp, err := c.cfg.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("[BLUESKY] resolveHandle: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("[BLUESKY] resolveHandle HTTP %d pour %s", resp.StatusCode, handle)
	}
	var out struct {
		DID string `json:"did"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("[BLUESKY] decode resolveHandle: %w", err)
	}
	if out.DID == "" {
		return "", fmt.Errorf("[BLUESKY] handle %s introuvable", handle)
	}
	return out.DID, nil
}

// pdsFor finds the atproto PDS endpoint from the DID document hosted on the
// PLC directory, falling back to the public API.
func (c *blueskyChannel) pdsFor(did string) (string, error) {
	req, _ := http.NewRequest(http.MethodGet, strings.TrimRight(plcDirectoryURL, "/")+"/"+url.PathEscape(did), nil)
	resp, err := c.cfg.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("[BLUESKY] DID document: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return blueskyPublicAPI, nil
	}
	var doc struct {
		Service []struct {
			ID              string `json:"id"`
			ServiceEndpoint string `json:"serviceEndpoint"`
		} `json:"service"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return blueskyPublicAPI, nil
	}
	for _, s := range doc.Service {
		if s.ID == "#atproto_pds" && (strings.HasPrefix(s.ServiceEndpoint, "https://") || strings.HasPrefix(s.ServiceEndpoint, "http://")) {
			return strings.TrimRight(s.ServiceEndpoint, "/"), nil
		}
	}
	return blueskyPublicAPI, nil
}

func (c *blueskyChannel) createSession(pdsURL, identifier, appPassword string) (string, error) {
	body, _ := json.Marshal(map[string]string{"identifier": identifier, "password": appPassword})
	req, err := http.NewRequest(http.MethodPost, pdsURL+"/xrpc/com.atproto.server.createSession", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("[BLUESKY] %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.cfg.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("[BLUESKY] createSession: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return "", fmt.Errorf("[BLUESKY] createSession HTTP %d: %s", resp.StatusCode, truncateStr(string(data), 300))
	}
	var out struct {
		AccessJWT string `json:"accessJwt"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("[BLUESKY] decode createSession: %w", err)
	}
	if out.AccessJWT == "" {
		return "", fmt.Errorf("[BLUESKY] createSession sans JWT (identifiants invalides?)")
	}
	return out.AccessJWT, nil
}
