package publish

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"
)

const mastodonMaxImageBytes = 8 * 1024 * 1024

// MastodonConfig configures the Mastodon channel (api/v1/statuses).
type MastodonConfig struct {
	InstanceURL      string // e.g. https://mastodon.social (MASTODON_INSTANCE_URL)
	AccessToken      string // MASTODON_ACCESS_TOKEN
	MaxLength        int    // 500 by default (instance-dependent)
	IncludeSourceURL bool
	HTTP             *http.Client
}

type mastodonChannel struct {
	cfg MastodonConfig
}

// NewMastodon creates the Mastodon channel.
func NewMastodon(cfg MastodonConfig) Channel {
	if cfg.MaxLength <= 0 {
		cfg.MaxLength = 500
	}
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{Timeout: 30 * time.Second}
	}
	return &mastodonChannel{cfg: cfg}
}

func (c *mastodonChannel) Name() string { return "MASTODON" }

func (c *mastodonChannel) Publish(msg Message) error {
	instanceURL := credential(c.cfg.InstanceURL, "MASTODON_INSTANCE_URL")
	accessToken := credential(c.cfg.AccessToken, "MASTODON_ACCESS_TOKEN")
	if instanceURL == "" || accessToken == "" {
		return fmt.Errorf("[MASTODON] instance/token manquants (MASTODON_INSTANCE_URL, MASTODON_ACCESS_TOKEN)")
	}
	instanceURL = strings.TrimRight(instanceURL, "/")

	chunks := SplitThread(BuildSocialBody(msg), msg.URL, c.cfg.IncludeSourceURL, c.cfg.MaxLength)
	if len(chunks) == 0 {
		return fmt.Errorf("[MASTODON] message vide")
	}

	// Upload d'image optionnel (dégradation douce texte seul si téléchargement ou upload échoue).
	var mediaID string
	if strings.TrimSpace(msg.ImageURL) != "" {
		data, ct, fname, imgErr := downloadPublishImage(c.cfg.HTTP, msg.ImageURL, mastodonMaxImageBytes)
		if imgErr != nil {
			log.Printf("[MASTODON] ⚠️ Image ignorée (%v) — publication texte seul.", imgErr)
		} else if id, upErr := c.uploadMedia(instanceURL, accessToken, data, ct, fname, Truncate(strings.TrimSpace(msg.Headline), 300)); upErr != nil {
			log.Printf("[MASTODON] ⚠️ Upload média échoué (%v) — publication texte seul.", upErr)
		} else {
			mediaID = id
		}
	}

	var prevID string
	for i, text := range chunks {
		form := url.Values{
			"status":   {text},
			"language": {"fr"},
		}
		if i == 0 && mediaID != "" {
			form.Add("media_ids[]", mediaID)
		}
		if i > 0 && prevID != "" {
			form.Set("in_reply_to_id", prevID)
		}
		req, err := http.NewRequest(http.MethodPost, instanceURL+"/api/v1/statuses", strings.NewReader(form.Encode()))
		if err != nil {
			return fmt.Errorf("[MASTODON] %w", err)
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Authorization", "Bearer "+accessToken)

		resp, err := c.cfg.HTTP.Do(req)
		if err != nil {
			return fmt.Errorf("[MASTODON] %w", err)
		}
		bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return fmt.Errorf("[MASTODON] erreur HTTP %d: %s", resp.StatusCode, truncateStr(string(bodyBytes), 300))
		}
		var out struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(bodyBytes, &out)
		if out.ID != "" {
			prevID = out.ID
		}
	}
	return nil
}

func (c *mastodonChannel) uploadMedia(instanceURL, accessToken string, data []byte, contentType, filename, alt string) (string, error) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)

	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
	h.Set("Content-Type", contentType)
	fw, err := mw.CreatePart(h)
	if err != nil {
		return "", err
	}
	if _, err := fw.Write(data); err != nil {
		return "", err
	}
	if strings.TrimSpace(alt) != "" {
		_ = mw.WriteField("description", strings.TrimSpace(alt))
	}
	if err := mw.Close(); err != nil {
		return "", err
	}

	req, err := http.NewRequest(http.MethodPost, instanceURL+"/api/v2/media", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := c.cfg.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return "", fmt.Errorf("upload média HTTP %d: %s", resp.StatusCode, truncateStr(string(b), 300))
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", fmt.Errorf("upload média sans id")
	}
	return out.ID, nil
}
