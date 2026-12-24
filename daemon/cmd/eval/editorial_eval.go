package main

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func runEditorialEval(ctx context.Context, client *store.Client, resolver *config.Resolver, ids []int64, keyPool []nodes.NamedAPIKey, bypassQuota, skipWeb bool, embedPool []nodes.NamedAPIKey, modelOverride, thinkingOverride string, concurrency int) []nodes.EditorialEvalResult {
	out := make([]nodes.EditorialEvalResult, len(ids))
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	for i, sid := range ids {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, id int64) {
			defer wg.Done()
			defer func() { <-sem }()
			eCtx, cancel := context.WithTimeout(ctx, 240*time.Second)
			r := nodes.PreviewSignalDraftEval(eCtx, client, resolver, id, keyPool, bypassQuota, skipWeb, embedPool, modelOverride, thinkingOverride)
			cancel()
			out[idx] = r
		}(i, sid)
	}
	wg.Wait()
	return out
}

func formatEditorialReport(results []nodes.EditorialEvalResult) string {
	var sb strings.Builder
	sb.WriteString("## Phase B — Benchmark Rédaction (Avant prod `v0` vs Candidat `v1`)\n\n")
	sb.WriteString("| ID | Tax | Modèle | Orig (c) | New (c) | Rewrite | Agence | Jargon | Longueur | Cliché | Tiret | Review |\n")
	sb.WriteString("|---:|---|---|---:|---:|---|---|---|---|---|---|---|\n")
	for _, r := range results {
		if r.Error != "" {
			fmt.Fprintf(&sb, "| #%d | %s | %s | %d | ERR | - | - | - | - | - | - | `%s` |\n", r.SignalID, r.Taxonomy, r.ModelUsed, r.OrigCharCount, r.Error)
			continue
		}
		fmt.Fprintf(&sb, "| #%d | %s | %s | %d | **%d** | %s | %s | %s | %s | %s | %s | %s |\n",
			r.SignalID, r.Taxonomy, r.ModelUsed, r.OrigCharCount, r.CharCount,
			yn(r.Rewritten), flagOK(r.AgencyViolation), flagOK(r.JargonViolation), flagOK(r.LengthViolation), flagOK(r.ClicheViolation),
			ynBad(r.HasEmDash), yn(r.NeedsHumanReview))
	}
	sb.WriteString("\n### Comparatif complet des brouillons\n\n")
	for _, r := range results {
		fmt.Fprintf(&sb, "#### #%d [%s] — %s\n", r.SignalID, r.Taxonomy, r.ArticleTitle)
		if r.Error != "" {
			fmt.Fprintf(&sb, "> ERREUR : `%s`\n\n", r.Error)
			continue
		}
		fmt.Fprintf(&sb, "**Modèle :** `%s` | **Longueur :** %d → **%d car.**", r.ModelUsed, r.OrigCharCount, r.CharCount)
		if r.Rewritten {
			sb.WriteString(" | *(réécrit par garde-fou)*")
		}
		if r.NeedsHumanReview {
			fmt.Fprintf(&sb, " | **REVIEW :** %s", r.ReviewReason)
		}
		sb.WriteString("\n\n")
		if r.AngleEditorial != "" {
			fmt.Fprintf(&sb, "- **Angle IA :** %s\n", r.AngleEditorial)
		}
		if r.OrigBody != "" {
			fmt.Fprintf(&sb, "\n**AVANT (prod `v0`, %d car.) :**\n> **%s**\n>\n> %s\n\n", r.OrigCharCount, r.OrigHeadline, strings.ReplaceAll(r.OrigBody, "\n", "\n> "))
		}
		fmt.Fprintf(&sb, "**APRÈS (candidat, %d car.) :**\n> **%s**\n>\n> %s\n\n---\n\n", r.CharCount, r.Headline, strings.ReplaceAll(r.Body, "\n", "\n> "))
	}
	return sb.String()
}

func defaultAblationVariants() []nodes.AblationVariant {
	return []nodes.AblationVariant{
		{Name: "V00_prod_base", Desc: "Exact 29bc18c (Helium med, temp 0.9)", Model: "gemini-helium", ThinkingLevel: "medium"},
		{Name: "V01_helium_low", Desc: "Base + thinking=low", Model: "gemini-helium", ThinkingLevel: "low"},
		{Name: "V02_hydrogen_med", Desc: "Base + Hydrogen (medium)", Model: "gemini-4-hydrogen", ThinkingLevel: "medium"},
		{Name: "V03_hydrogen_low", Desc: "Base + Hydrogen (low)", Model: "gemini-4-hydrogen", ThinkingLevel: "low"},
		{Name: "V04_no_safety", Desc: "V01 - mots sécuritaires ('n'invente jamais', 'vérifié')", Model: "gemini-helium", ThinkingLevel: "low", NoSafetyWords: true},
		{Name: "V05_hide_media", Desc: "V01 - headers médias / Source exclusive générique", Model: "gemini-helium", ThinkingLevel: "low", HideMediaHeaders: true},
		{Name: "V06_no_memoire", Desc: "V01 - RAG daemon_memoire", Model: "gemini-helium", ThinkingLevel: "low", NoMemoireRAG: true},
		{Name: "V07_no_pos_ex", Desc: "V01 - dynamic few-shot daemon_positive_examples", Model: "gemini-helium", ThinkingLevel: "low", NoPositiveExamples: true},
		{Name: "V08_no_pink_eleph", Desc: "V01 - mur négatif 'JAMAIS Selon X' (1 ligne positive)", Model: "gemini-helium", ThinkingLevel: "low", NoAgencyRewriteWall: true},
		{Name: "V09_len_mod", Desc: "V01 + longueur modérée (250-520 / 480-820)", Model: "gemini-helium", ThinkingLevel: "low", ModerateLength: true},
		{Name: "V10_anti_tonton", Desc: "V01 + anti-tonton / zéro vanne forcée", Model: "gemini-helium", ThinkingLevel: "low", AntiTonton: true},
		{Name: "V11_attack_culp", Desc: "V01 + attaque coupables (Macronie/Libéralisme/Lisnard ED)", Model: "gemini-helium", ThinkingLevel: "low", AttackCulprits: true},
		{Name: "V12_temp_065", Desc: "V01 + température 0.65", Model: "gemini-helium", ThinkingLevel: "low", Temperature: 0.65},
		{Name: "V13_combo_helium", Desc: "Helium low + NoSafety + HideMedia + NoPink + ModLen + AntiTonton + Attack", Model: "gemini-helium", ThinkingLevel: "low", NoSafetyWords: true, HideMediaHeaders: true, NoAgencyRewriteWall: true, ModerateLength: true, AntiTonton: true, AttackCulprits: true},
		{Name: "V14_combo_hydrogen", Desc: "Idem V13 sur Hydrogen (medium)", Model: "gemini-4-hydrogen", ThinkingLevel: "medium", NoSafetyWords: true, HideMediaHeaders: true, NoAgencyRewriteWall: true, ModerateLength: true, AntiTonton: true, AttackCulprits: true},
		{Name: "V15_combo_hyd_low", Desc: "Idem V13 sur Hydrogen (low)", Model: "gemini-4-hydrogen", ThinkingLevel: "low", NoSafetyWords: true, HideMediaHeaders: true, NoAgencyRewriteWall: true, ModerateLength: true, AntiTonton: true, AttackCulprits: true},
	}
}

func runAblationMatrix(ctx context.Context, client *store.Client, resolver *config.Resolver, ids []int64, apiKey string, embedPool []nodes.NamedAPIKey, concurrency int, judgeEnabled bool) (string, []nodes.AblationResult) {
	fmt.Printf("Pré-chargement de %d dossiers (1 seul appel recherche/embedding par signal, zéro fuite mémoire)...\n", len(ids))
	dossiers := make([]*nodes.PreparedSignalDossier, 0, len(ids))
	webKeyPool := []nodes.NamedAPIKey{{Index: 99, Key: apiKey}}
	for _, sid := range ids {
		d, err := nodes.PrepareSignalDossier(ctx, client, resolver, sid, webKeyPool, embedPool)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Skip signal #%d: %v\n", sid, err)
			continue
		}
		memIDs := make([]int64, 0, len(d.MemoryEntries))
		for _, m := range d.MemoryEntries {
			memIDs = append(memIDs, m.Entry.SignalID)
		}
		fmt.Printf("  #%d [%s] prêt (web=%dc, memIDs=%v, posEx=%d)\n", sid, d.Taxonomy, len(d.WebBlock), memIDs, len(d.TopPosExamples))
		dossiers = append(dossiers, d)
	}

	variants := defaultAblationVariants()
	totalJobs := len(variants) * len(dossiers)
	fmt.Printf("Lancement de la matrice parallèle : %d variantes × %d signaux = %d générations (concurrency=%d, judge=%v)...\n",
		len(variants), len(dossiers), totalJobs, concurrency, judgeEnabled)

	type job struct {
		idx int
		v   nodes.AblationVariant
		d   *nodes.PreparedSignalDossier
	}
	jobs := make([]job, 0, totalJobs)
	for _, v := range variants {
		for _, d := range dossiers {
			jobs = append(jobs, job{idx: len(jobs), v: v, d: d})
		}
	}
	results := make([]nodes.AblationResult, totalJobs)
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
			r := nodes.RunSingleAblation(ctx, resolver, apiKey, j.d, j.v, judgeEnabled)
			results[j.idx] = r
			mu.Lock()
			done++
			if done%10 == 0 || done == totalJobs {
				fmt.Printf("  Progression : %d / %d (%d%%)\n", done, totalJobs, done*100/totalJobs)
			}
			mu.Unlock()
		}(jb)
	}
	wg.Wait()

	// Agrégation par variante.
	type agg struct {
		v           nodes.AblationVariant
		n           int
		errs        int
		fsAgencyBad int
		finAgency   int
		tontonBad   int
		jargonBad   int
		lenBad      int
		rewrites    int
		lisnardBad  int
		sumFlashLen int
		nFlash      int
		sumAlertLen int
		nAlert      int
		sClarity    float64
		sNoAFP      float64
		sTone       float64
		sBite       float64
		sCtx        float64
		sOverall    float64
		nJudge      int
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
			a.fsAgencyBad++
		}
		if r.AgencyViolation != "" {
			a.finAgency++
		}
		if r.TontonViolation != "" {
			a.tontonBad++
		}
		if r.JargonViolation != "" {
			a.jargonBad++
		}
		if r.LengthViolation != "" {
			a.lenBad++
		}
		if r.Rewritten {
			a.rewrites++
		}
		if r.LisnardRightError {
			a.lisnardBad++
		}
		if strings.EqualFold(r.Taxonomy, "FLASH") {
			a.sumFlashLen += r.CharCount
			a.nFlash++
		} else if strings.EqualFold(r.Taxonomy, "ALERTE") {
			a.sumAlertLen += r.CharCount
			a.nAlert++
		}
		if r.Judge.Overall > 0 {
			a.sClarity += float64(r.Judge.Clarity)
			a.sNoAFP += float64(r.Judge.NoAFPAgency)
			a.sTone += float64(r.Judge.SmartPopulistTone)
			a.sBite += float64(r.Judge.PoliticalBite)
			a.sCtx += float64(r.Judge.LengthAndContext)
			a.sOverall += r.Judge.Overall
			a.nJudge++
		}
	}

	sort.SliceStable(order, func(i, j int) bool {
		oi := safeDiv(order[i].sOverall, float64(order[i].nJudge))
		oj := safeDiv(order[j].sOverall, float64(order[j].nJudge))
		if oi != oj {
			return oi > oj
		}
		return order[i].fsAgencyBad < order[j].fsAgencyBad
	})

	var sb strings.Builder
	fmt.Fprintf(&sb, "## Classement Empirique — Ablation %d variantes × %d signaux (%d brouillons)\n\n", len(variants), len(dossiers), totalJobs)
	sb.WriteString("| Rang | Variante | 1er-shot Selon/D'après | Final Agence | Tonton/Beauf | Jargon | Longueur KO | FLASH moy | ALERTE moy | Clarté | No-AFP | Ton Pop | Mordant | Ctx | **Score /10** | Lisnard=droite |\n")
	sb.WriteString("|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for i, a := range order {
		if a.n == 0 {
			fmt.Fprintf(&sb, "| %d | `%s` | ERR(%d) | - | - | - | - | - | - | - | - | - | - | - | - | - |\n", i+1, a.v.Name, a.errs)
			continue
		}
		lis := "OK"
		if a.lisnardBad > 0 {
			lis = "KO"
		}
		fmt.Fprintf(&sb, "| %d | `%s` | %d/%d (%.0f%%) | %d/%d | %d/%d | %d/%d | %d/%d | %.0fc | %.0fc | %.1f | %.1f | %.1f | %.1f | %.1f | **%.2f** | %s |\n",
			i+1, a.v.Name,
			a.fsAgencyBad, a.n, safeDiv(float64(a.fsAgencyBad)*100, float64(a.n)),
			a.finAgency, a.n,
			a.tontonBad, a.n,
			a.jargonBad, a.n,
			a.lenBad, a.n,
			safeDiv(float64(a.sumFlashLen), float64(a.nFlash)),
			safeDiv(float64(a.sumAlertLen), float64(a.nAlert)),
			safeDiv(a.sClarity, float64(a.nJudge)),
			safeDiv(a.sNoAFP, float64(a.nJudge)),
			safeDiv(a.sTone, float64(a.nJudge)),
			safeDiv(a.sBite, float64(a.nJudge)),
			safeDiv(a.sCtx, float64(a.nJudge)),
			safeDiv(a.sOverall, float64(a.nJudge)),
			lis,
		)
	}

	// Delta isolé vs V01_helium_low.
	if base := byName["V01_helium_low"]; base != nil && base.n > 0 {
		baseScore := safeDiv(base.sOverall, float64(base.nJudge))
		baseFS := safeDiv(float64(base.fsAgencyBad)*100, float64(base.n))
		sb.WriteString("\n### Impact isolé de chaque variable (delta vs `V01_helium_low`)\n\n")
		sb.WriteString("| Variante | Description | Δ Score /10 | Δ 1er-shot Selon/D'après | Δ Ton Pop | Δ Mordant |\n")
		sb.WriteString("|---|---|---:|---:|---:|---:|\n")
		for _, v := range variants {
			a := byName[v.Name]
			if a == nil || a.n == 0 || v.Name == "V01_helium_low" {
				continue
			}
			fmt.Fprintf(&sb, "| `%s` | %s | %+.2f | %+.0f%% | %+.1f | %+.1f |\n",
				v.Name, v.Desc,
				safeDiv(a.sOverall, float64(a.nJudge))-baseScore,
				safeDiv(float64(a.fsAgencyBad)*100, float64(a.n))-baseFS,
				safeDiv(a.sTone, float64(a.nJudge))-safeDiv(base.sTone, float64(base.nJudge)),
				safeDiv(a.sBite, float64(a.nJudge))-safeDiv(base.sBite, float64(base.nJudge)),
			)
		}
	}

	// Textes complets des 3 meilleures variantes.
	topN := 3
	if len(order) < topN {
		topN = len(order)
	}
	sb.WriteString("\n### Brouillons complets du Top 3\n\n")
	for rank := 0; rank < topN; rank++ {
		vn := order[rank].v.Name
		fmt.Fprintf(&sb, "#### #%d — `%s` (%s)\n\n", rank+1, vn, order[rank].v.Desc)
		for _, r := range results {
			if r.Variant != vn || r.Error != "" {
				continue
			}
			fmt.Fprintf(&sb, "**#%d [%s · %dc · Score %.1f/10]**", r.SignalID, r.Taxonomy, r.CharCount, r.Judge.Overall)
			if r.Rewritten {
				sb.WriteString(" *(réécrit)*")
			}
			if r.FirstShotAgency != "" {
				fmt.Fprintf(&sb, " *(1er-shot: %s)*", r.FirstShotAgency)
			}
			fmt.Fprintf(&sb, "\n> **%s**\n>\n> %s\n>\n> *Juge : %s*\n\n", r.Headline, strings.ReplaceAll(r.Body, "\n", "\n> "), r.Judge.Verdict)
		}
	}
	return sb.String(), results
}

func defaultAblationV2Variants() []nodes.AblationV2Variant {
	return []nodes.AblationV2Variant{
		{Name: "R2_00_base_hyd_low", Desc: "Round 1 winner (Hydrogen low, temp 0.9/topP 0.95)", Model: "gemini-4-hydrogen", ThinkingLevel: "low"},
		{Name: "R2_01_base_hel_low", Desc: "Idem sur Helium low", Model: "gemini-helium", ThinkingLevel: "low"},
		{Name: "R2_02_ord_schema_hel", Desc: "Helium low + OrderedSchema (tax->geo->angle->head->body + enum)", Model: "gemini-helium", ThinkingLevel: "low", OrderedSchema: true},
		{Name: "R2_03_ord_schema_hyd", Desc: "Hydrogen low + OrderedSchema", Model: "gemini-4-hydrogen", ThinkingLevel: "low", OrderedSchema: true},
		{Name: "R2_04_temp1_hel", Desc: "Helium low + temp=1.0 (sans topP)", Model: "gemini-helium", ThinkingLevel: "low", NativeTemp1: true},
		{Name: "R2_05_temp1_hyd", Desc: "Hydrogen low + temp=1.0 (sans topP)", Model: "gemini-4-hydrogen", ThinkingLevel: "low", NativeTemp1: true},
		{Name: "R2_06_xml_dedup_hel", Desc: "Helium low + XML tags & concise system", Model: "gemini-helium", ThinkingLevel: "low", XMLAndConciseSys: true},
		{Name: "R2_07_xml_dedup_hyd", Desc: "Hydrogen low + XML tags & concise system", Model: "gemini-4-hydrogen", ThinkingLevel: "low", XMLAndConciseSys: true},
		{Name: "R2_08_multiturn_hel", Desc: "Helium low + vrai multi-turn few-shot JSON", Model: "gemini-helium", ThinkingLevel: "low", MultiTurnFewShot: true},
		{Name: "R2_09_multiturn_hyd", Desc: "Hydrogen low + vrai multi-turn few-shot JSON", Model: "gemini-4-hydrogen", ThinkingLevel: "low", MultiTurnFewShot: true},
		{Name: "R2_10_full_hel_low", Desc: "FULL API CLEAN sur Helium low + Thoughts", Model: "gemini-helium", ThinkingLevel: "low", OrderedSchema: true, NativeTemp1: true, XMLAndConciseSys: true, MultiTurnFewShot: true, CaptureThoughts: true},
		{Name: "R2_11_full_hel_med", Desc: "FULL API CLEAN sur Helium medium + Thoughts", Model: "gemini-helium", ThinkingLevel: "medium", OrderedSchema: true, NativeTemp1: true, XMLAndConciseSys: true, MultiTurnFewShot: true, CaptureThoughts: true},
		{Name: "R2_12_full_hyd_low", Desc: "FULL API CLEAN sur Hydrogen low + Thoughts", Model: "gemini-4-hydrogen", ThinkingLevel: "low", OrderedSchema: true, NativeTemp1: true, XMLAndConciseSys: true, MultiTurnFewShot: true, CaptureThoughts: true},
		{Name: "R2_13_full_hyd_med", Desc: "FULL API CLEAN sur Hydrogen medium + Thoughts", Model: "gemini-4-hydrogen", ThinkingLevel: "medium", OrderedSchema: true, NativeTemp1: true, XMLAndConciseSys: true, MultiTurnFewShot: true, CaptureThoughts: true},
	}
}

func runAblation2Matrix(ctx context.Context, client *store.Client, resolver *config.Resolver, ids []int64, apiKey string, embedPool []nodes.NamedAPIKey, concurrency int, judgeEnabled bool) (string, []nodes.AblationV2Result) {
	exclude := map[int64]bool{}
	for _, id := range ids {
		exclude[id] = true
	}
	fewShots := nodes.LoadMultiTurnFewShots(client, exclude)
	fmt.Printf("Multi-turn few-shots chargés (hors jeu de test) : FLASH=%d tours, ALERTE=%d tours\n", len(fewShots.Flash), len(fewShots.Alerte))

	fmt.Printf("Pré-chargement de %d dossiers (1 seul appel recherche/embedding par signal)...\n", len(ids))
	dossiers := make([]*nodes.PreparedSignalDossier, 0, len(ids))
	webKeyPool := []nodes.NamedAPIKey{{Index: 99, Key: apiKey}}
	for _, sid := range ids {
		d, err := nodes.PrepareSignalDossier(ctx, client, resolver, sid, webKeyPool, embedPool)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Skip signal #%d: %v\n", sid, err)
			continue
		}
		fmt.Printf("  #%d [%s] prêt (web=%dc, posEx=%d)\n", sid, d.Taxonomy, len(d.WebBlock), len(d.TopPosExamples))
		dossiers = append(dossiers, d)
	}

	variants := defaultAblationV2Variants()
	totalJobs := len(variants) * len(dossiers)
	fmt.Printf("Lancement Round 2 API Clean : %d variantes × %d signaux = %d générations (juge NEUTRE: gemini-3.8-flash, concurrency=%d)...\n",
		len(variants), len(dossiers), totalJobs, concurrency)

	type job struct {
		idx int
		v   nodes.AblationV2Variant
		d   *nodes.PreparedSignalDossier
	}
	jobs := make([]job, 0, totalJobs)
	for _, v := range variants {
		for _, d := range dossiers {
			jobs = append(jobs, job{idx: len(jobs), v: v, d: d})
		}
	}
	results := make([]nodes.AblationV2Result, totalJobs)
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
			r := nodes.RunSingleAblationV2(ctx, resolver, apiKey, j.d, fewShots, j.v, judgeEnabled)
			results[j.idx] = r
			mu.Lock()
			done++
			if done%10 == 0 || done == totalJobs {
				fmt.Printf("  Progression Round 2 : %d / %d (%d%%)\n", done, totalJobs, done*100/totalJobs)
			}
			mu.Unlock()
		}(jb)
	}
	wg.Wait()

	type agg struct {
		v           nodes.AblationV2Variant
		n           int
		errs        int
		fsAgencyBad int
		finAgency   int
		tontonBad   int
		jargonBad   int
		lenBad      int
		lisnardBad  int
		sumFlash    int
		nFlash      int
		sumAlert    int
		nAlert      int
		sClarity    float64
		sNoAFP      float64
		sTone       float64
		sBite       float64
		sCtx        float64
		sOverall    float64
		nJudge      int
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
			a.fsAgencyBad++
		}
		if r.AgencyViolation != "" {
			a.finAgency++
		}
		if r.TontonViolation != "" {
			a.tontonBad++
		}
		if r.JargonViolation != "" {
			a.jargonBad++
		}
		if r.LengthViolation != "" {
			a.lenBad++
		}
		if r.LisnardRightErr {
			a.lisnardBad++
		}
		if strings.EqualFold(r.Taxonomy, "FLASH") {
			a.sumFlash += r.CharCount
			a.nFlash++
		} else if strings.EqualFold(r.Taxonomy, "ALERTE") {
			a.sumAlert += r.CharCount
			a.nAlert++
		}
		if r.Judge.Overall > 0 {
			a.sClarity += float64(r.Judge.Clarity)
			a.sNoAFP += float64(r.Judge.NoAFPAgency)
			a.sTone += float64(r.Judge.SmartPopulistTone)
			a.sBite += float64(r.Judge.PoliticalBite)
			a.sCtx += float64(r.Judge.LengthAndContext)
			a.sOverall += r.Judge.Overall
			a.nJudge++
		}
	}
	sort.SliceStable(order, func(i, j int) bool {
		oi := safeDiv(order[i].sOverall, float64(order[i].nJudge))
		oj := safeDiv(order[j].sOverall, float64(order[j].nJudge))
		if oi != oj {
			return oi > oj
		}
		return order[i].fsAgencyBad < order[j].fsAgencyBad
	})

	var sb strings.Builder
	fmt.Fprintf(&sb, "## Round 2 — Ablation Bonnes Pratiques Gemini API (%d variantes × %d signaux = %d brouillons)\n\n", len(variants), len(dossiers), totalJobs)
	sb.WriteString("*Juge neutre indépendant : `gemini-3.8-flash` (zéro auto-favoritisme Helium/Hydrogen).*\n\n")
	sb.WriteString("| Rang | Variante | 1er-shot Selon/D'après | Final Agence | Tonton | Jargon | Len KO | FLASH | ALERTE | Clarté | No-AFP | Ton Pop | Mordant | Ctx | **Score /10** | Lisnard |\n")
	sb.WriteString("|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for i, a := range order {
		if a.n == 0 {
			fmt.Fprintf(&sb, "| %d | `%s` | ERR(%d) | - | - | - | - | - | - | - | - | - | - | - | - | - |\n", i+1, a.v.Name, a.errs)
			continue
		}
		lis := "OK"
		if a.lisnardBad > 0 {
			lis = "KO"
		}
		fmt.Fprintf(&sb, "| %d | `%s` | %d/%d (%.0f%%) | %d/%d | %d/%d | %d/%d | %d/%d | %.0fc | %.0fc | %.1f | %.1f | %.1f | %.1f | %.1f | **%.2f** | %s |\n",
			i+1, a.v.Name,
			a.fsAgencyBad, a.n, safeDiv(float64(a.fsAgencyBad)*100, float64(a.n)),
			a.finAgency, a.n, a.tontonBad, a.n, a.jargonBad, a.n, a.lenBad, a.n,
			safeDiv(float64(a.sumFlash), float64(a.nFlash)),
			safeDiv(float64(a.sumAlert), float64(a.nAlert)),
			safeDiv(a.sClarity, float64(a.nJudge)),
			safeDiv(a.sNoAFP, float64(a.nJudge)),
			safeDiv(a.sTone, float64(a.nJudge)),
			safeDiv(a.sBite, float64(a.nJudge)),
			safeDiv(a.sCtx, float64(a.nJudge)),
			safeDiv(a.sOverall, float64(a.nJudge)),
			lis,
		)
	}

	// Extraits d'impact isolé pour chaque pratique API (sur Helium ET Hydrogen).
	sb.WriteString("\n### Delta isolé de chaque bonne pratique Gemini API\n\n")
	sb.WriteString("| Feature | Helium Δ Score | Helium Δ 1er-shot Selon | Hydrogen Δ Score | Hydrogen Δ 1er-shot Selon |\n")
	sb.WriteString("|---|---:|---:|---:|---:|\n")
	bh := byName["R2_01_base_hel_low"]
	by := byName["R2_00_base_hyd_low"]
	pairs := [][3]string{
		{"OrderedSchema + enum + no dup", "R2_02_ord_schema_hel", "R2_03_ord_schema_hyd"},
		{"temperature=1.0 (sans topP)", "R2_04_temp1_hel", "R2_05_temp1_hyd"},
		{"XML tags + concise system", "R2_06_xml_dedup_hel", "R2_07_xml_dedup_hyd"},
		{"Multi-turn JSON few-shot", "R2_08_multiturn_hel", "R2_09_multiturn_hyd"},
		{"FULL API CLEAN (low)", "R2_10_full_hel_low", "R2_12_full_hyd_low"},
		{"FULL API CLEAN (medium)", "R2_11_full_hel_med", "R2_13_full_hyd_med"},
	}
	for _, p := range pairs {
		ah, ay := byName[p[1]], byName[p[2]]
		if bh == nil || by == nil || ah == nil || ay == nil || ah.n == 0 || ay.n == 0 {
			continue
		}
		fmt.Fprintf(&sb, "| %s | %+.2f | %+.0f%% | %+.2f | %+.0f%% |\n",
			p[0],
			safeDiv(ah.sOverall, float64(ah.nJudge))-safeDiv(bh.sOverall, float64(bh.nJudge)),
			safeDiv(float64(ah.fsAgencyBad)*100, float64(ah.n))-safeDiv(float64(bh.fsAgencyBad)*100, float64(bh.n)),
			safeDiv(ay.sOverall, float64(ay.nJudge))-safeDiv(by.sOverall, float64(by.nJudge)),
			safeDiv(float64(ay.fsAgencyBad)*100, float64(ay.n))-safeDiv(float64(by.fsAgencyBad)*100, float64(by.n)),
		)
	}

	// Extraits de pensées internes capturées (includeThoughts: true) pour diagnostiquer Helium vs Hydrogen.
	sb.WriteString("\n### Extraits de pensées internes (`includeThoughts: true`)\n\n")
	for _, vn := range []string{"R2_10_full_hel_low", "R2_11_full_hel_med", "R2_12_full_hyd_low", "R2_13_full_hyd_med"} {
		shown := 0
		for _, r := range results {
			if r.Variant == vn && r.Thoughts != "" && (r.SignalID == 370 || r.SignalID == 378) {
				fmt.Fprintf(&sb, "- **`%s` · #%d** *(1er-shot agence=%q)* : %s\n", vn, r.SignalID, r.FirstShotAgency, strings.ReplaceAll(r.Thoughts, "\n", " "))
				shown++
				if shown >= 2 {
					break
				}
			}
		}
	}

	// Textes complets du Top 2.
	sb.WriteString("\n### Brouillons complets du Top 2\n\n")
	for rank := 0; rank < 2 && rank < len(order); rank++ {
		vn := order[rank].v.Name
		fmt.Fprintf(&sb, "#### #%d — `%s` (%s)\n\n", rank+1, vn, order[rank].v.Desc)
		for _, r := range results {
			if r.Variant != vn || r.Error != "" {
				continue
			}
			fmt.Fprintf(&sb, "**#%d [%s · %dc · Score %.1f/10]**", r.SignalID, r.Taxonomy, r.CharCount, r.Judge.Overall)
			if r.Rewritten {
				sb.WriteString(" *(réécrit)*")
			}
			if r.FirstShotAgency != "" {
				fmt.Fprintf(&sb, " *(1er-shot: %s)*", r.FirstShotAgency)
			}
			fmt.Fprintf(&sb, "\n> **%s**\n>\n> %s\n>\n> *Juge neutre : %s*\n\n", r.Headline, strings.ReplaceAll(r.Body, "\n", "\n> "), r.Judge.Verdict)
		}
	}
	return sb.String(), results
}

func runAblation3Matrix(ctx context.Context, client *store.Client, resolver *config.Resolver, ids []int64, apiKey string, embedPool []nodes.NamedAPIKey, concurrency int, judgeEnabled bool) (string, []nodes.AblationV2Result) {
	exclude := map[int64]bool{}
	for _, id := range ids {
		exclude[id] = true
	}
	fewShots := nodes.LoadMultiTurnFewShots(client, exclude)
	dossiers := make([]*nodes.PreparedSignalDossier, 0, len(ids))
	webKeyPool := []nodes.NamedAPIKey{{Index: 99, Key: apiKey}}
	for _, sid := range ids {
		if d, err := nodes.PrepareSignalDossier(ctx, client, resolver, sid, webKeyPool, embedPool); err == nil {
			dossiers = append(dossiers, d)
		}
	}
	variants := []nodes.AblationV2Variant{
		{Name: "R3_A_hyd_low_ref", Desc: "Champion R2 (Hydrogen low, temp 0.9/topP 0.95, plain French)", Model: "gemini-4-hydrogen", ThinkingLevel: "low"},
		{Name: "R3_B_hyd_low_ord_mt", Desc: "Hydrogen low + OrderedSchema + MultiTurn JSON (temp 0.9/topP 0.95)", Model: "gemini-4-hydrogen", ThinkingLevel: "low", OrderedSchema: true, MultiTurnFewShot: true},
		{Name: "R3_C_hel_low_ord_mt", Desc: "Helium low + OrderedSchema + MultiTurn JSON (temp 0.9/topP 0.95)", Model: "gemini-helium", ThinkingLevel: "low", OrderedSchema: true, MultiTurnFewShot: true},
		{Name: "R3_D_hyd_med_ord_mt", Desc: "Hydrogen medium + OrderedSchema + MultiTurn JSON (temp 0.9/topP 0.95)", Model: "gemini-4-hydrogen", ThinkingLevel: "medium", OrderedSchema: true, MultiTurnFewShot: true},
	}
	totalJobs := len(variants) * len(dossiers)
	fmt.Printf("Round 3 Final Confirmation : %d variantes × %d signaux = %d brouillons (juge neutre: gemini-3.8-flash)...\n", len(variants), len(dossiers), totalJobs)
	type job struct {
		idx int
		v   nodes.AblationV2Variant
		d   *nodes.PreparedSignalDossier
	}
	jobs := make([]job, 0, totalJobs)
	for _, v := range variants {
		for _, d := range dossiers {
			jobs = append(jobs, job{idx: len(jobs), v: v, d: d})
		}
	}
	results := make([]nodes.AblationV2Result, totalJobs)
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	for _, jb := range jobs {
		wg.Add(1)
		sem <- struct{}{}
		go func(j job) {
			defer wg.Done()
			defer func() { <-sem }()
			results[j.idx] = nodes.RunSingleAblationV2(ctx, resolver, apiKey, j.d, fewShots, j.v, judgeEnabled)
		}(jb)
	}
	wg.Wait()

	var sb strings.Builder
	sb.WriteString("## Round 3 — Confirmation Finale (OrderedSchema + MultiTurn JSON sans XML ni temp=1.0)\n\n")
	sb.WriteString("| Variante | 1er-shot Selon/D'après | Final Agence | Tonton | Len KO | FLASH | ALERTE | Clarté | No-AFP | Ton Pop | Mordant | Ctx | **Score /10** | Lisnard |\n")
	sb.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, v := range variants {
		var n, fsA, finA, ton, lenK, nf, na, nj int
		var sf, sa int
		var c1, c2, c3, c4, c5, co float64
		lis := "OK"
		for _, r := range results {
			if r.Variant != v.Name || r.Error != "" {
				continue
			}
			n++
			if r.FirstShotAgency != "" {
				fsA++
			}
			if r.AgencyViolation != "" {
				finA++
			}
			if r.TontonViolation != "" {
				ton++
			}
			if r.LengthViolation != "" {
				lenK++
			}
			if r.LisnardRightErr {
				lis = "KO"
			}
			if strings.EqualFold(r.Taxonomy, "FLASH") {
				sf += r.CharCount
				nf++
			} else if strings.EqualFold(r.Taxonomy, "ALERTE") {
				sa += r.CharCount
				na++
			}
			if r.Judge.Overall > 0 {
				c1 += float64(r.Judge.Clarity)
				c2 += float64(r.Judge.NoAFPAgency)
				c3 += float64(r.Judge.SmartPopulistTone)
				c4 += float64(r.Judge.PoliticalBite)
				c5 += float64(r.Judge.LengthAndContext)
				co += r.Judge.Overall
				nj++
			}
		}
		fmt.Fprintf(&sb, "| `%s` | %d/%d (%.0f%%) | %d/%d | %d/%d | %d/%d | %.0fc | %.0fc | %.1f | %.1f | %.1f | %.1f | %.1f | **%.2f** | %s |\n",
			v.Name, fsA, n, safeDiv(float64(fsA)*100, float64(n)), finA, n, ton, n, lenK, n,
			safeDiv(float64(sf), float64(nf)), safeDiv(float64(sa), float64(na)),
			safeDiv(c1, float64(nj)), safeDiv(c2, float64(nj)), safeDiv(c3, float64(nj)), safeDiv(c4, float64(nj)), safeDiv(c5, float64(nj)), safeDiv(co, float64(nj)), lis)
	}
	return sb.String(), results
}
