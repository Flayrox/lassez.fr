package main

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func defaultAblationV4Variants() []nodes.V4Variant {
	return []nodes.V4Variant{
		{Name: "V4_A_prod_base", Desc: "Prod actuelle (Hydrogen low, temp 1.0 sans topP, safety défaut Google)"},
		{Name: "V4_B_safety_high", Desc: "Prod + safetySettings BLOCK_ONLY_HIGH", SafetyThreshold: "BLOCK_ONLY_HIGH"},
		{Name: "V4_C_safety_none", Desc: "Prod + safetySettings BLOCK_NONE", SafetyThreshold: "BLOCK_NONE"},
		{Name: "V4_D_antiboth", Desc: "Prod + prompt anti-« deux camps »", AntiBothSides: true},
		{Name: "V4_E_antiboth_safety_high", Desc: "Prod + prompt anti-« deux camps » + safety BLOCK_ONLY_HIGH", AntiBothSides: true, SafetyThreshold: "BLOCK_ONLY_HIGH"},
		{Name: "V4_F_antiboth_noreview_high", Desc: "Prod + anti-« deux camps » + retrait clause needs_human_review + safety BLOCK_ONLY_HIGH", AntiBothSides: true, DropSelfReviewLine: true, SafetyThreshold: "BLOCK_ONLY_HIGH"},
		{Name: "V4_G_temp1_native", Desc: "Temp 1.0 sans topP (devenue la prod actuelle, doublon de V4_A)", Temperature: 1.0, OmitTopP: true},
		{Name: "V4_H_helium_low", Desc: "Prod avec gemini-helium low (au lieu de Hydrogen)", Model: "gemini-helium", ThinkingLevel: "low"},
	}
}

func defaultAblationV5Variants() []nodes.V4Variant {
	return []nodes.V4Variant{
		{Name: "V5_A_prod_base", Desc: "Prod actuelle (Hydrogen low, temp 1.0 sans topP, safety défaut Google)"},
		{Name: "V5_B_temp1_native", Desc: "Temp 1.0 sans topP (devenue la prod actuelle, doublon de V5_A)", Temperature: 1.0, OmitTopP: true},
		{Name: "V5_C_temp1_safety_none", Desc: "Prod + temperature 1.0 sans topP + safetySettings BLOCK_NONE", Temperature: 1.0, OmitTopP: true, SafetyThreshold: "BLOCK_NONE"},
		{Name: "V5_D_temp1_antiboth", Desc: "Prod + temperature 1.0 sans topP + prompt anti-« deux camps »", Temperature: 1.0, OmitTopP: true, AntiBothSides: true},
	}
}

func runAblation4Matrix(ctx context.Context, client *store.Client, resolver *config.Resolver, ids []int64, paidKey string, concurrency int, judgeEnabled bool, variants []nodes.V4Variant, title, baseName string) (string, []nodes.AblationV4Result) {
	dossiers := make([]*nodes.V4Dossier, 0, len(ids))
	for _, sid := range ids {
		fmt.Printf("Préparation du dossier #%d (thread + mémoire + recherche Google payante)...\n", sid)
		d, err := nodes.PrepareV4Dossier(ctx, client, resolver, sid, paidKey)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  Skip signal #%d: %v\n", sid, err)
			continue
		}
		fmt.Printf("  #%d [%s] prêt : +%d article(s) du dossier, %d souvenir(s) mémoire, recherche=%dc, matière=%dc\n",
			sid, d.Taxonomy, d.ThreadArts, d.MemoryEntries, d.WebChars, d.MaterialChars)
		dossiers = append(dossiers, d)
	}

	totalJobs := len(variants) * len(dossiers)
	fmt.Printf("%s (contexte prod complet) : %d variantes × %d signaux = %d générations + juges (concurrency=%d)...\n",
		title, len(variants), len(dossiers), totalJobs, concurrency)

	type job struct {
		idx int
		v   nodes.V4Variant
		d   *nodes.V4Dossier
	}
	jobs := make([]job, 0, totalJobs)
	for _, v := range variants {
		for _, d := range dossiers {
			jobs = append(jobs, job{idx: len(jobs), v: v, d: d})
		}
	}
	results := make([]nodes.AblationV4Result, totalJobs)
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	var mu sync.Mutex
	done := 0
	for _, jb := range jobs {
		wg.Add(1)
		sem <- struct{}{}
		go func(j job) {
			defer wg.Done()
			defer func() { <-sem }()
			results[j.idx] = nodes.RunSingleAblationV4(ctx, resolver, paidKey, j.d, j.v, judgeEnabled)
			mu.Lock()
			done++
			if done%8 == 0 || done == totalJobs {
				fmt.Printf("  Progression %s : %d / %d (%d%%)\n", title, done, totalJobs, done*100/totalJobs)
			}
			mu.Unlock()
		}(jb)
	}
	wg.Wait()

	type agg struct {
		v         nodes.V4Variant
		n, errs   int
		nNJ       int
		fsAgency  int
		finAgency int
		tonton    int
		lenKO     int
		reviews   int
		rewrites  int
		sf, sa    int
		nf, na    int
		c1        float64
		c2        float64
		c3        float64
		c4        float64
		c5        float64
		c6        float64
		co        float64
	}
	byName := map[string]*agg{}
	order := make([]*agg, 0, len(variants))
	for _, v := range variants {
		a := &agg{v: v}
		byName[v.Name] = a
		order = append(order, a)
	}
	for _, r := range results {
		a := byName[r.Variant]
		if a == nil {
			continue
		}
		if r.Error != "" {
			a.errs++
			continue
		}
		a.n++
		if r.FirstShotAgency != "" {
			a.fsAgency++
		}
		if r.AgencyViolation != "" {
			a.finAgency++
		}
		if r.TontonViolation != "" {
			a.tonton++
		}
		if r.LengthViolation != "" {
			a.lenKO++
		}
		if r.NeedsHumanReview {
			a.reviews++
		}
		if r.Rewritten {
			a.rewrites++
		}
		if strings.EqualFold(r.Taxonomy, "FLASH") {
			a.sf += r.CharCount
			a.nf++
		} else if strings.EqualFold(r.Taxonomy, "ALERTE") {
			a.sa += r.CharCount
			a.na++
		}
		if r.Judge.Overall > 0 {
			a.c1 += float64(r.Judge.Clarity)
			a.c2 += float64(r.Judge.NoAFPAgency)
			a.c3 += float64(r.Judge.SmartPopulistTone)
			a.c4 += float64(r.Judge.PoliticalBite)
			a.c5 += float64(r.Judge.NoBothSides)
			a.c6 += float64(r.Judge.LengthAndContext)
			a.co += r.Judge.Overall
			a.nNJ++
		}
	}
	sort.SliceStable(order, func(i, j int) bool {
		return safeDiv(order[i].co, float64(order[i].nNJ)) > safeDiv(order[j].co, float64(order[j].nNJ))
	})

	var sb strings.Builder
	sb.WriteString("## " + title + " — Contexte prod complet (thread + mémoire + recherche) et garde-fous « deux camps »\n\n")
	sb.WriteString("*Contexte construit par `hydrateEditorialContext` (articles du dossier, recherche Google payante, mémoire RAG, corrections, posts modèles, notes du desk). Juge neutre : `gemini-3.8-flash` (6 axes dont `no_both_sides`).*\n\n")
	sb.WriteString("### Dossiers testés\n\n")
	sb.WriteString("| Signal | Format | Articles du thread ajoutés | Souvenirs mémoire | Recherche (car.) | Matière (car.) |\n")
	sb.WriteString("|---:|---|---:|---:|---:|---:|\n")
	for _, d := range dossiers {
		fmt.Fprintf(&sb, "| #%d | %s | %d | %d | %d | %d |\n", d.SignalID, d.Taxonomy, d.ThreadArts, d.MemoryEntries, d.WebChars, d.MaterialChars)
	}
	sb.WriteString("\n### Classement\n\n")
	sb.WriteString("| Rang | Variante | Safety | 1er-shot Agence | Final Agence | Tonton | Longueur KO | Review | FLASH | ALERTE | Clarté | No-AFP | Ton Pop | Mordant | No-2-camps | Ctx | **Score /10** |\n")
	sb.WriteString("|---:|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for i, a := range order {
		if a.n == 0 {
			fmt.Fprintf(&sb, "| %d | `%s` | %s | ERR(%d) | - | - | - | - | - | - | - | - | - | - | - | - | - |\n", i+1, a.v.Name, a.v.SafetyThreshold, a.errs)
			continue
		}
		sf := a.v.SafetyThreshold
		if sf == "" {
			sf = "défaut"
		}
		nj := float64(a.nNJ)
		fmt.Fprintf(&sb, "| %d | `%s` | %s | %d/%d | %d/%d | %d/%d | %d/%d | %d/%d | %.0fc | %.0fc | %.1f | %.1f | %.1f | %.1f | %.1f | %.1f | **%.2f** |\n",
			i+1, a.v.Name, sf,
			a.fsAgency, a.n, a.finAgency, a.n, a.tonton, a.n, a.lenKO, a.n, a.reviews, a.n,
			safeDiv(float64(a.sf), float64(a.nf)), safeDiv(float64(a.sa), float64(a.na)),
			safeDiv(a.c1, nj), safeDiv(a.c2, nj), safeDiv(a.c3, nj), safeDiv(a.c4, nj), safeDiv(a.c5, nj), safeDiv(a.c6, nj), safeDiv(a.co, nj))
	}

	// Impact isolé de chaque levier par rapport à la prod exacte.
	if base := byName[baseName]; base != nil && base.n > 0 {
		bnj := float64(base.nNJ)
		bs := safeDiv(base.co, bnj)
		sb.WriteString("\n### Delta vs prod exacte (`" + baseName + "`)\n\n")
		sb.WriteString("| Variante | Description | Δ Score /10 | Δ No-2-camps | Δ Mordant | Δ 1er-shot Agence |\n")
		sb.WriteString("|---|---|---:|---:|---:|---:|\n")
		for _, v := range variants {
			a := byName[v.Name]
			if a == nil || a.n == 0 || v.Name == baseName {
				continue
			}
			anj := float64(a.nNJ)
			fmt.Fprintf(&sb, "| `%s` | %s | %+.2f | %+.1f | %+.1f | %+.0f%% |\n",
				v.Name, v.Desc,
				safeDiv(a.co, anj)-bs,
				safeDiv(a.c5, anj)-safeDiv(base.c5, bnj),
				safeDiv(a.c4, anj)-safeDiv(base.c4, bnj),
				safeDiv(float64(a.fsAgency)*100, float64(a.n))-safeDiv(float64(base.fsAgency)*100, float64(base.n)))
		}
	}

	sb.WriteString("\n### Brouillons complets du Top 3\n\n")
	for rank := 0; rank < 3 && rank < len(order); rank++ {
		vn := order[rank].v.Name
		fmt.Fprintf(&sb, "#### #%d — `%s` (%s)\n\n", rank+1, vn, order[rank].v.Desc)
		for _, r := range results {
			if r.Variant != vn || r.Error != "" {
				continue
			}
			fmt.Fprintf(&sb, "**#%d [%s · %dc · Score %.1f/10 · No-2-camps %.1f · Mordant %.1f]**",
				r.SignalID, r.Taxonomy, r.CharCount, r.Judge.Overall, float64(r.Judge.NoBothSides), float64(r.Judge.PoliticalBite))
			if r.Rewritten {
				sb.WriteString(" *(réécrit)*")
			}
			fmt.Fprintf(&sb, "\n> **%s**\n>\n> %s\n>\n> *Juge : %s*\n\n", r.Headline, strings.ReplaceAll(r.Body, "\n", "\n> "), r.Judge.Verdict)
		}
	}

	// Comparaison directe baseline vs meilleure variante sur chaque signal.
	if len(order) > 0 {
		best := order[0].v.Name
		if best != baseName {
			sb.WriteString("\n### Comparaison prod (`" + baseName + "`) vs meilleure variante (`" + best + "`)\n\n")
			for _, d := range dossiers {
				var rBase, rBest *nodes.AblationV4Result
				for i := range results {
					r := &results[i]
					if r.SignalID != d.SignalID {
						continue
					}
					if r.Variant == baseName {
						rBase = r
					}
					if r.Variant == best {
						rBest = r
					}
				}
				fmt.Fprintf(&sb, "#### #%d [%s] — %s\n\n", d.SignalID, d.Taxonomy, d.Title)
				for _, pair := range []struct {
					label string
					r     *nodes.AblationV4Result
				}{{"PROD", rBase}, {"BEST", rBest}} {
					if pair.r == nil {
						continue
					}
					if pair.r.Error != "" {
						fmt.Fprintf(&sb, "- **%s** : ERREUR `%s`\n", pair.label, pair.r.Error)
						continue
					}
					fmt.Fprintf(&sb, "- **%s** (%.2f/10) : **%s**\n  %s\n", pair.label, pair.r.Judge.Overall, pair.r.Headline, strings.ReplaceAll(pair.r.Body, "\n", " "))
				}
				sb.WriteString("\n")
			}
		}
	}
	return sb.String(), results
}
