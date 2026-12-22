package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

type quoteSignalRequest struct {
	ParentID int64    `json:"parent_id"`
	Angle    string   `json:"angle"`
	Save     bool     `json:"save"`
	Headline string   `json:"headline"`
	Body     string   `json:"body"`
	Tags     []string `json:"tags"`
}

func extractSignalHeadlineAndBody(sig *store.Signal) (string, string) {
	var draft struct {
		Headline string `json:"headline"`
		Body     string `json:"body"`
	}
	if len(sig.FinalDraft) > 0 {
		_ = json.Unmarshal(sig.FinalDraft, &draft)
	}
	headline := strings.TrimSpace(draft.Headline)
	body := strings.TrimSpace(draft.Body)
	if headline == "" && len(sig.RawData) > 0 {
		var raw struct {
			ClusterTitle string `json:"clusterTitle"`
		}
		_ = json.Unmarshal(sig.RawData, &raw)
		headline = strings.TrimSpace(raw.ClusterTitle)
	}
	return headline, body
}

// POST /api/signals/quote — mode manuel « Citer & analyser ».
//   - save=false : génère un aperçu via Gemini SANS écrire en base.
//   - save=true  : enregistre le signal enfant (parent_signal_id, taxonomy=ANALYSE, status=QUEUED)
//     et réveille la boucle publisher.
func (srv *Server) quoteSignal(w http.ResponseWriter, r *http.Request) {
	if srv.Client == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "base de données indisponible"})
		return
	}
	var req quoteSignalRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
		return
	}
	if req.ParentID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "parent_id requis"})
		return
	}
	parent, err := srv.Client.GetSignal(store.ID(strconv.FormatInt(req.ParentID, 10)))
	if err != nil || parent == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "signal parent introuvable"})
		return
	}
	parentHeadline, parentBody := extractSignalHeadlineAndBody(parent)
	geo := strings.TrimSpace(parent.Geo)
	if geo == "" {
		geo = "france"
	}

	if !req.Save {
		keyPool := nodes.GeminiAPIKeyPool(srv.Resolver, "editor")
		draft, genErr := nodes.GenerateQuoteAnalysis(r.Context(), keyPool, parentHeadline, parentBody, req.Angle, geo, srv.Resolver)
		if genErr != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": genErr.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":              true,
			"parent_id":       req.ParentID,
			"parent_headline": parentHeadline,
			"headline":        draft.Headline,
			"body":            draft.Body,
			"tags":            draft.Tags,
			"geo":             geo,
		})
		return
	}

	headline := strings.TrimSpace(req.Headline)
	body := strings.TrimSpace(req.Body)
	if headline == "" || body == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "headline et body requis pour publier"})
		return
	}
	tags := make([]string, 0, len(req.Tags))
	for _, t := range req.Tags {
		if c := strings.TrimSpace(t); c != "" {
			tags = append(tags, c)
		}
	}
	tagsJSON, _ := json.Marshal(tags)
	rawJSON, _ := json.Marshal(map[string]any{
		"clusterTitle": headline,
		"parentTitle":  parentHeadline,
		"angle":        strings.TrimSpace(req.Angle),
		"articles":     []any{},
	})
	draftJSON, _ := json.Marshal(map[string]any{
		"taxonomie": "ANALYSE",
		"geo":       geo,
		"headline":  headline,
		"body":      body,
		"tags":      tags,
		"metadata":  map[string]any{"accent_color": "#7C3AED"},
	})
	parentID := req.ParentID
	childID, insErr := srv.Client.InsertChildSignal(&store.Signal{
		RawData:        rawJSON,
		FinalDraft:     draftJSON,
		Tags:           tagsJSON,
		Status:         "QUEUED",
		Taxonomy:       "ANALYSE",
		Geo:            geo,
		ParentSignalID: &parentID,
		CreatedAt:      time.Now().UTC().Format(time.RFC3339),
	})
	if insErr != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": insErr.Error()})
		return
	}
	if srv.PublishTrigger != nil {
		select {
		case srv.PublishTrigger <- struct{}{}:
		default:
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"id":        childID,
		"parent_id": parentID,
	})
}
