package main

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func runTriageEval(ctx context.Context, client *store.Client, resolver *config.Resolver, items []datasetItem, keyPool []nodes.NamedAPIKey, concurrency int) []nodes.TriageEvalResult {
	out := make([]nodes.TriageEvalResult, len(items))
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	for i, it := range items {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, item datasetItem) {
			defer wg.Done()
			defer func() { <-sem }()
			art := nodes.IngestedArticle{
				Title:      item.Title,
				URL:        item.URL,
				Content:    item.Content,
				SourceName: item.SourceName,
				SourceBias: item.SourceBias,
				TrustScore: item.TrustScore,
			}
			tCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
			r := nodes.EvaluateArticleTriagePreview(tCtx, client, resolver, art, keyPool, "")
			cancel()
			r.SignalID = item.SignalID
			r.Label = item.Label
			r.OrigScore = item.OrigScore
			out[idx] = r
		}(i, it)
	}
	wg.Wait()
	return out
}

func formatTriageReport(results []nodes.TriageEvalResult, thresholds []float64) string {
	var sb strings.Builder
	sb.WriteString("## Phase A — Benchmark Triage (`gemini-decision-2`)\n\n")
	sb.WriteString("| ID | Label | Orig | New | Fits (p) | Action | Tax | Modèle | Titre |\n")
	sb.WriteString("|---:|---|---:|---:|---|---|---|---|---|\n")

	sorted := append([]nodes.TriageEvalResult{}, results...)
	labelRank := map[string]int{"MUST_KEEP": 0, "BORDERLINE": 1, "MUST_DROP": 2}
	sort.SliceStable(sorted, func(i, j int) bool {
		if labelRank[sorted[i].Label] != labelRank[sorted[j].Label] {
			return labelRank[sorted[i].Label] < labelRank[sorted[j].Label]
		}
		return sorted[i].Score > sorted[j].Score
	})
	errs := 0
	for _, r := range sorted {
		if r.Error != "" {
			errs++
			fmt.Fprintf(&sb, "| #%d | %s | %.1f | ERR | - | - | - | - | %s (`%s`) |\n", r.SignalID, r.Label, r.OrigScore, truncateTitle(r.Title, 55), r.Error)
			continue
		}
		fits := "NON"
		if r.FitsEditorial {
			fits = "OUI"
		}
		idStr := fmt.Sprintf("#%d", r.SignalID)
		if r.SignalID == 0 {
			idStr = "RSS"
		}
		fmt.Fprintf(&sb, "| %s | %s | %.1f | **%.1f** | %s (%.2f) | %s | %s | %s | %s |\n",
			idStr, r.Label, r.OrigScore, r.Score, fits, r.FitsProb, r.Action, r.Taxonomy, r.ModelUsed, truncateTitle(r.Title, 58))
	}
	fmt.Fprintf(&sb, "\nErreurs d'évaluation : %d / %d\n\n", errs, len(results))

	// Balayage des seuils scoreThreshold.
	sb.WriteString("### Matrice de seuils (`scoreThreshold`)\n\n")
	sb.WriteString("| Seuil | MUST_KEEP gardés (Rappel) | BORDERLINE gardés | MUST_DROP rejetés | Précision (KEEP vs DROP) | F1 | Quotas économisés (sur le batch) |\n")
	sb.WriteString("|---:|---:|---:|---:|---:|---:|---:|\n")

	var nKeep, nBorder, nDrop int
	for _, r := range results {
		if r.Error != "" {
			continue
		}
		switch r.Label {
		case "MUST_KEEP":
			nKeep++
		case "BORDERLINE":
			nBorder++
		case "MUST_DROP":
			nDrop++
		}
	}
	totalValid := nKeep + nBorder + nDrop
	for _, thr := range thresholds {
		keepPass, borderPass, dropReject, dropPass, totalPass := 0, 0, 0, 0, 0
		for _, r := range results {
			if r.Error != "" {
				continue
			}
			passed := r.FitsEditorial && r.Action != "DROP" && r.Score >= thr
			if passed {
				totalPass++
			}
			switch r.Label {
			case "MUST_KEEP":
				if passed {
					keepPass++
				}
			case "BORDERLINE":
				if passed {
					borderPass++
				}
			case "MUST_DROP":
				if passed {
					dropPass++
				} else {
					dropReject++
				}
			}
		}
		recall := safeRatio(keepPass, nKeep)
		dropRate := safeRatio(dropReject, nDrop)
		precision := safeRatio(keepPass, keepPass+dropPass)
		f1 := 0.0
		if precision+recall > 0 {
			f1 = 2 * precision * recall / (precision + recall)
		}
		savedPct := 0.0
		if totalValid > 0 {
			savedPct = float64(totalValid-totalPass) / float64(totalValid) * 100.0
		}
		fmt.Fprintf(&sb, "| **%.0f** | %d/%d (**%.0f%%**) | %d/%d | %d/%d (**%.0f%%**) | %.0f%% | **%.2f** | %.0f%% (%d/%d coupés) |\n",
			thr, keepPass, nKeep, recall*100, borderPass, nBorder, dropReject, nDrop, dropRate*100, precision*100, f1, savedPct, totalValid-totalPass, totalValid)
	}
	sb.WriteString("\n")
	return sb.String()
}
