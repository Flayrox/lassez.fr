package nodes

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
	"github.com/mmcdole/gofeed"
)

// PersonaImportRequest permet d'alimenter daemon_persona_memory depuis :
//   - un flux RSS (rss.app pour @xnaowb, @AlertesInfos, @Impact...)
//   - un export officiel X (tweets.js / like.js)
//   - du texte collé librement (1 post ou extrait par ligne/paragraphe)
type PersonaImportRequest struct {
	Author      string `json:"author"`
	Kind        string `json:"kind"` // "tweet" | "rt" | "reply" | "like" | "positive" | "negative"
	RSSURL      string `json:"rssUrl"`
	XArchiveRaw string `json:"xArchiveRaw"`
	Text        string `json:"text"`
}

// PersonaImportResult résume le nombre d'éléments ajoutés et vectorisés.
type PersonaImportResult struct {
	Parsed   int `json:"parsed"`
	Inserted int `json:"inserted"`
	Embedded int `json:"embedded"`
}

func radarHashID(prefix, s string) string {
	sum := sha256.Sum256([]byte(prefix + "|" + strings.TrimSpace(strings.ToLower(s))))
	return prefix + ":" + hex.EncodeToString(sum[:10])
}

// RunRadarIngestion lit les flux configurés dans radar.feeds (ex : rss.app pour
// @xnaowb, @AlertesInfos, @Impact...) et stocke les nouveaux posts vectorisés
// dans daemon_persona_memory.
func RunRadarIngestion(ctx context.Context, client *store.Client, resolver *config.Resolver) (int, error) {
	if resolver == nil || !boolParam(resolver, "radar", "enabled", true) {
		return 0, nil
	}
	settings, err := resolver.Settings()
	if err != nil || settings == nil {
		return 0, nil
	}
	rawFeeds, _ := settings["radar.feeds"].([]any)
	if len(rawFeeds) == 0 {
		return 0, nil
	}
	personaHandle, _ := settings["radar.personaHandle"].(string)
	if strings.TrimSpace(personaHandle) == "" {
		personaHandle = "xnaowb"
	}

	totalInserted := 0
	for _, rf := range rawFeeds {
		u, ok := rf.(string)
		if !ok || !strings.HasPrefix(strings.TrimSpace(u), "http") {
			continue
		}
		res, err := ImportPersonaItems(ctx, client, resolver, PersonaImportRequest{
			Author: personaHandle,
			Kind:   "tweet",
			RSSURL: strings.TrimSpace(u),
		})
		if err != nil {
			log.Printf("[Radar] ⚠️ Flux %s indisponible : %v", u, err)
			continue
		}
		totalInserted += res.Inserted
		if res.Inserted > 0 {
			log.Printf("[Radar] 📡 %d nouveau(x) post(s) ingéré(s) depuis %s", res.Inserted, u)
		}
	}
	return totalInserted, nil
}

// ImportPersonaItems ingère des tweets/posts depuis un flux RSS, un fichier
// d'archive X (tweets.js / like.js) ou du texte brut collé.
func ImportPersonaItems(ctx context.Context, client *store.Client, resolver *config.Resolver, req PersonaImportRequest) (*PersonaImportResult, error) {
	author := strings.TrimPrefix(strings.TrimSpace(req.Author), "@")
	if author == "" {
		author = "xnaowb"
	}
	kind := strings.ToLower(strings.TrimSpace(req.Kind))
	if kind == "" {
		kind = "tweet"
	}
	entries := make([]store.PersonaMemoryEntry, 0, 32)

	if strings.TrimSpace(req.RSSURL) != "" {
		rssItems, err := fetchRadarRSS(ctx, strings.TrimSpace(req.RSSURL), author, kind)
		if err != nil {
			return nil, err
		}
		entries = append(entries, rssItems...)
	}
	if strings.TrimSpace(req.XArchiveRaw) != "" {
		entries = append(entries, parseXArchiveEntries(req.XArchiveRaw, author, kind)...)
	}
	if strings.TrimSpace(req.Text) != "" {
		entries = append(entries, parseRawPersonaText(req.Text, author, kind)...)
	}

	out := &PersonaImportResult{Parsed: len(entries)}
	if len(entries) == 0 {
		return out, nil
	}

	keyPool := GeminiAPIKeyPool(resolver, "research")
	for _, e := range entries {
		if ctx.Err() != nil {
			break
		}
		if e.ExternalID == "" {
			e.ExternalID = radarHashID(e.Source+":"+e.Kind, e.Content)
		}
		// Plafonne la vectorisation en direct à 60 items par appel pour protéger le RPM.
		if len(keyPool) > 0 && out.Embedded < 60 && len(e.Embedding) == 0 {
			embCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			if vec, err := ComputeEmbeddingPool(embCtx, keyPool, cleanForEmbedding(e.Content)); err == nil && len(vec) > 0 {
				e.Embedding = EncodeFloat32(vec)
				out.Embedded++
			}
			cancel()
		}
		inserted, err := client.InsertPersonaMemory(e)
		if err == nil && inserted {
			out.Inserted++
		}
	}
	return out, nil
}

func trustedLocalRSSHubBase() string {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("RSSHUB_BASE_URL")), "/")
	if base == "" {
		base = "http://127.0.0.1:1200"
	}
	return base
}

func isTrustedLocalRSSHubURL(feedURL string) bool {
	u := strings.TrimSpace(feedURL)
	if u == "" {
		return false
	}
	base := trustedLocalRSSHubBase()
	return strings.HasPrefix(u, base+"/")
}

func fetchRadarRSS(ctx context.Context, feedURL, author, kind string) ([]store.PersonaMemoryEntry, error) {
	httpClient := &http.Client{
		Timeout:       10 * time.Second,
		Transport:     newSSRFTransport(),
		CheckRedirect: ssrfCheckRedirect,
	}
	if isTrustedLocalRSSHubURL(feedURL) {
		// Boucle locale strictement limitée au conteneur RSSHub souverain (RSSHUB_BASE_URL).
		httpClient = &http.Client{Timeout: 12 * time.Second}
	}
	parser := gofeed.NewParser()
	parser.Client = httpClient
	fCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	feed, err := parser.ParseURLWithContext(feedURL, fCtx)
	if err != nil {
		return nil, err
	}
	out := make([]store.PersonaMemoryEntry, 0, len(feed.Items))
	for _, it := range feed.Items {
		text := strings.TrimSpace(stripHTMLTags(it.Title))
		desc := strings.TrimSpace(stripHTMLTags(it.Description))
		content := text
		if desc != "" && !strings.Contains(text, desc) && len([]rune(desc)) > len([]rune(text)) {
			content = desc
		}
		if len([]rune(content)) < 12 {
			continue
		}
		itemKind := kind
		if strings.HasPrefix(content, "RT @") {
			itemKind = "rt"
		}
		itemAuthor := author
		if it.Author != nil && strings.TrimSpace(it.Author.Name) != "" {
			itemAuthor = strings.TrimSpace(it.Author.Name)
		}
		pub := ""
		if it.PublishedParsed != nil {
			pub = it.PublishedParsed.UTC().Format(time.RFC3339)
		}
		extID := strings.TrimSpace(it.Link)
		if extID == "" {
			extID = radarHashID("rss", content)
		}
		out = append(out, store.PersonaMemoryEntry{
			Source:      "x_radar",
			Kind:        itemKind,
			Author:      itemAuthor,
			ExternalID:  extID,
			Content:     truncateRunes(content, 1000),
			URL:         strings.TrimSpace(it.Link),
			PublishedAt: pub,
		})
	}
	return out, nil
}

// parseXArchiveEntries décode les fichiers officiels X (tweets.js / like.js) en retirant
// le préfixe « window.YTD.tweets.part0 = » ou « window.YTD.like.part0 = ».
func parseXArchiveEntries(raw, author, defaultKind string) []store.PersonaMemoryEntry {
	s := strings.TrimSpace(raw)
	if eq := strings.IndexByte(s, '='); eq >= 0 && eq < 80 {
		s = strings.TrimSpace(s[eq+1:])
	}
	var items []map[string]any
	if err := json.Unmarshal([]byte(s), &items); err != nil {
		return nil
	}
	out := make([]store.PersonaMemoryEntry, 0, len(items))
	for _, row := range items {
		if tw, ok := row["tweet"].(map[string]any); ok {
			txt, _ := tw["full_text"].(string)
			txt = strings.TrimSpace(txt)
			if len([]rune(txt)) < 10 {
				continue
			}
			idStr, _ := tw["id_str"].(string)
			createdAt, _ := tw["created_at"].(string)
			kind := defaultKind
			if strings.HasPrefix(txt, "RT @") {
				kind = "rt"
			} else if replyTo, _ := tw["in_reply_to_screen_name"].(string); replyTo != "" {
				kind = "reply"
			}
			extID := "x:" + idStr
			if idStr == "" {
				extID = radarHashID("x_tweet", txt)
			}
			out = append(out, store.PersonaMemoryEntry{
				Source:      "x_archive",
				Kind:        kind,
				Author:      author,
				ExternalID:  extID,
				Content:     truncateRunes(txt, 1000),
				PublishedAt: createdAt,
			})
			continue
		}
		if lk, ok := row["like"].(map[string]any); ok {
			txt, _ := lk["fullText"].(string)
			txt = strings.TrimSpace(txt)
			if len([]rune(txt)) < 10 {
				continue
			}
			tweetID, _ := lk["tweetId"].(string)
			urlStr, _ := lk["expandedUrl"].(string)
			extID := "xlike:" + tweetID
			if tweetID == "" {
				extID = radarHashID("x_like", txt)
			}
			out = append(out, store.PersonaMemoryEntry{
				Source:     "x_archive",
				Kind:       "like",
				Author:     author,
				ExternalID: extID,
				Content:    truncateRunes(txt, 1000),
				URL:        urlStr,
			})
		}
	}
	return out
}

func parseRawPersonaText(raw, author, kind string) []store.PersonaMemoryEntry {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	out := make([]store.PersonaMemoryEntry, 0, len(lines))
	for _, line := range lines {
		l := strings.TrimSpace(line)
		if len([]rune(l)) < 15 {
			continue
		}
		out = append(out, store.PersonaMemoryEntry{
			Source:     "manual",
			Kind:       kind,
			Author:     author,
			ExternalID: radarHashID("manual:"+kind, l),
			Content:    truncateRunes(l, 1000),
		})
	}
	return out
}

// ComputePersonaAffinity mesure la proximité maximale d'un sujet entrant avec
// les exemples positifs (tweets, RT, réponses, likes, validations) et négatifs
// (rejets studio) dans daemon_persona_memory.
func ComputePersonaAffinity(queryVec []float32, entries []store.PersonaMemoryEntry) (posSim, negSim float64, bestSnippet string) {
	if len(queryVec) == 0 || len(entries) == 0 {
		return 0, 0, ""
	}
	for _, e := range entries {
		if len(e.Embedding) == 0 {
			continue
		}
		sim := CosineSimilarity(queryVec, DecodeFloat32(e.Embedding))
		if e.Kind == "negative" {
			if sim > negSim {
				negSim = sim
			}
			continue
		}
		if sim > posSim {
			posSim = sim
			bestSnippet = truncateRunes(e.Content, 160)
		}
	}
	return posSim, negSim, bestSnippet
}

// RecordSignalFeedback apprend en continu des validations (QUEUED) et rejets (REJECTED)
// réalisés dans La Planque.
func RecordSignalFeedback(ctx context.Context, client *store.Client, resolver *config.Resolver, sig *store.Signal, kind string) {
	if sig == nil || (kind != "positive" && kind != "negative") {
		return
	}
	text := strings.TrimSpace(signalTitleForFeedback(sig))
	if len([]rune(text)) < 10 {
		return
	}
	var emb []byte
	keyPool := GeminiAPIKeyPool(resolver, "research")
	if len(keyPool) > 0 {
		embCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		if vec, err := ComputeEmbeddingPool(embCtx, keyPool, cleanForEmbedding(text)); err == nil && len(vec) > 0 {
			emb = EncodeFloat32(vec)
		}
		cancel()
	}
	_, _ = client.InsertPersonaMemory(store.PersonaMemoryEntry{
		Source:     "feedback",
		Kind:       kind,
		Author:     "studio",
		ExternalID: fmt.Sprintf("feedback:%s:%s", kind, sig.ID),
		Content:    truncateRunes(text, 600),
		Embedding:  emb,
	})
}

func signalTitleForFeedback(sig *store.Signal) string {
	var raw struct {
		ClusterTitle string `json:"clusterTitle"`
	}
	_ = json.Unmarshal(sig.RawData, &raw)
	var draft struct {
		Headline string `json:"headline"`
		Body     string `json:"body"`
	}
	_ = json.Unmarshal(sig.FinalDraft, &draft)
	if strings.TrimSpace(draft.Headline) != "" {
		return draft.Headline + " " + truncateRunes(draft.Body, 240)
	}
	return raw.ClusterTitle
}
