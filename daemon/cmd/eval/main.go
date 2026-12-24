package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
	_ "modernc.org/sqlite"
)

type datasetItem struct {
	SignalID   int64   `json:"signal_id"`
	Label      string  `json:"label"` // MUST_KEEP | BORDERLINE | MUST_DROP
	Title      string  `json:"title"`
	URL        string  `json:"url"`
	SourceName string  `json:"source_name"`
	SourceBias string  `json:"source_bias"`
	TrustScore int     `json:"trust_score"`
	Content    string  `json:"content"`
	OrigScore  float64 `json:"orig_score"`
	Taxonomy   string  `json:"taxonomy"`
}

func main() {
	dbPath := flag.String("db", "", "chemin vers une COPIE lecture seule de pipeline.db (requis)")
	cfgPath := flag.String("config", "config/config.yaml", "chemin vers config YAML candidate")
	mode := flag.String("mode", "all", "triage | editorial | ablation | ablation2 | ablation3 | ablation4 | ablation5 | all")
	datasetPath := flag.String("dataset", "", "fichier JSON labellisé pour le benchmark triage")
	signalIDsFlag := flag.String("signal-ids", "", "liste d'IDs de signaux séparés par des virgules (ex: 378,384)")
	thresholdsFlag := flag.String("thresholds", "42,46,50,55,60,65,70", "seuils scoreThreshold à balayer")
	usePaid := flag.Bool("paid", false, "utiliser GEMINI_PAID_API_KEY pour la rédaction sandbox (sans toucher au pool gratuit)")
	skipWeb := flag.Bool("skip-web", false, "désactiver EnrichWithWebResearch en mode editorial (comparaison rapide reproductible)")
	modelOverride := flag.String("model", "", "forcer un modèle éditorial (ex: gemini-helium, gemini-4-hydrogen, gemini-3.8-flash)")
	thinkingOverride := flag.String("thinking", "", "forcer thinkingLevel (low | medium | high)")
	concurrency := flag.Int("concurrency", 2, "parallélisme des appels")
	outPath := flag.String("out", "", "chemin du rapport Markdown de sortie")
	jsonOutPath := flag.String("json-out", "", "chemin du JSON brut des résultats d'ablation")
	noJudge := flag.Bool("no-judge", false, "désactiver la notation LLM-as-a-Judge en mode ablation")
	flag.Parse()

	if strings.TrimSpace(*dbPath) == "" {
		fmt.Fprintln(os.Stderr, "Erreur : -db est obligatoire (utiliser une copie /tmp/... de pipeline.db).")
		os.Exit(1)
	}
	absDB, _ := filepath.Abs(*dbPath)
	if absDB == "/var/www/lassez-v2/data/pipeline.db" {
		fmt.Fprintln(os.Stderr, "REFUS DE SÉCURITÉ : ne jamais exécuter cmd/eval directement sur la DB de production ! Copie-la d'abord dans /tmp/.")
		os.Exit(1)
	}
	if *concurrency < 1 {
		*concurrency = 1
	}

	resolver := config.NewResolverFromProvider(config.FileProvider(*cfgPath))
	client, err := store.NewLocal(*dbPath, func() (map[string]any, error) {
		return resolver.Settings()
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erreur SQLite (%s) : %v\n", *dbPath, err)
		os.Exit(1)
	}

	ctx := context.Background()
	freePool := nodes.GeminiAPIKeyPool(resolver, "research")
	editPool := nodes.GeminiAPIKeyPool(resolver, "editor")
	bypassQuota := false
	if *usePaid {
		paidKey := nodes.GeminiPaidAPIKey()
		if paidKey == "" {
			fmt.Fprintln(os.Stderr, "Avertissement : -paid activé mais GEMINI_PAID_API_KEY absente, repli sur le pool gratuit.")
		} else {
			editPool = []nodes.NamedAPIKey{{Index: 99, Key: paidKey}}
			bypassQuota = true
			fmt.Println("Mode -paid actif : rédaction sandbox routée vers GEMINI_PAID_API_KEY (pool gratuit préservé).")
		}
	}

	var report strings.Builder
	fmt.Fprintf(&report, "# Rapport de Simulation — L'Assez (`cmd/eval`)\n\n")
	fmt.Fprintf(&report, "- Date : %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Fprintf(&report, "- Config : `%s`\n", *cfgPath)
	fmt.Fprintf(&report, "- Mode : `%s` | `-paid=%v` | `-skip-web=%v` | `-model=%q` | `-thinking=%q`\n\n", *mode, *usePaid, *skipWeb, *modelOverride, *thinkingOverride)

	if *mode == "triage" || *mode == "all" {
		if strings.TrimSpace(*datasetPath) == "" {
			fmt.Fprintln(os.Stderr, "Erreur : -dataset requis pour -mode triage|all.")
			os.Exit(1)
		}
		raw, err := os.ReadFile(*datasetPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erreur lecture dataset : %v\n", err)
			os.Exit(1)
		}
		var items []datasetItem
		if err := json.Unmarshal(raw, &items); err != nil {
			fmt.Fprintf(os.Stderr, "Erreur JSON dataset : %v\n", err)
			os.Exit(1)
		}
		results := runTriageEval(ctx, client, resolver, items, freePool, *concurrency)
		thresholds := parseFloatList(*thresholdsFlag)
		section := formatTriageReport(results, thresholds)
		report.WriteString(section)
		fmt.Print(section)
	}

	if *mode == "ablation" {
		ids := parseInt64List(*signalIDsFlag)
		if len(ids) == 0 {
			ids = []int64{378, 384, 383, 371, 363, 370, 386, 369, 375, 360}
		}
		if len(editPool) == 0 {
			fmt.Fprintln(os.Stderr, "Erreur : aucune clé Gemini disponible pour l'ablation.")
			os.Exit(1)
		}
		section, rawResults := runAblationMatrix(ctx, client, resolver, ids, editPool[0].Key, freePool, *concurrency, !*noJudge)
		report.WriteString(section)
		fmt.Print(section)
		if strings.TrimSpace(*jsonOutPath) != "" {
			jb, _ := json.MarshalIndent(rawResults, "", "  ")
			if err := os.WriteFile(*jsonOutPath, jb, 0644); err != nil {
				fmt.Fprintf(os.Stderr, "Erreur écriture JSON (%s) : %v\n", *jsonOutPath, err)
			} else {
				fmt.Printf("\nJSON écrit dans : %s\n", *jsonOutPath)
			}
		}
	}

	if *mode == "ablation2" {
		ids := parseInt64List(*signalIDsFlag)
		if len(ids) == 0 {
			ids = []int64{378, 384, 383, 371, 363, 370, 386, 369, 375, 360}
		}
		if len(editPool) == 0 {
			fmt.Fprintln(os.Stderr, "Erreur : aucune clé Gemini disponible pour ablation2.")
			os.Exit(1)
		}
		section, rawResults := runAblation2Matrix(ctx, client, resolver, ids, editPool[0].Key, freePool, *concurrency, !*noJudge)
		report.WriteString(section)
		fmt.Print(section)
		if strings.TrimSpace(*jsonOutPath) != "" {
			jb, _ := json.MarshalIndent(rawResults, "", "  ")
			if err := os.WriteFile(*jsonOutPath, jb, 0644); err != nil {
				fmt.Fprintf(os.Stderr, "Erreur écriture JSON (%s) : %v\n", *jsonOutPath, err)
			} else {
				fmt.Printf("\nJSON écrit dans : %s\n", *jsonOutPath)
			}
		}
	}

	if *mode == "ablation3" {
		ids := parseInt64List(*signalIDsFlag)
		if len(ids) == 0 {
			ids = []int64{378, 384, 383, 371, 363, 370, 386, 369, 375, 360}
		}
		if len(editPool) == 0 {
			fmt.Fprintln(os.Stderr, "Erreur : aucune clé Gemini disponible pour ablation3.")
			os.Exit(1)
		}
		section, rawResults := runAblation3Matrix(ctx, client, resolver, ids, editPool[0].Key, freePool, *concurrency, !*noJudge)
		report.WriteString(section)
		fmt.Print(section)
		if strings.TrimSpace(*jsonOutPath) != "" {
			jb, _ := json.MarshalIndent(rawResults, "", "  ")
			_ = os.WriteFile(*jsonOutPath, jb, 0644)
		}
	}

	if *mode == "ablation4" {
		ids := parseInt64List(*signalIDsFlag)
		if len(ids) == 0 {
			ids = []int64{358, 360, 409, 410, 412, 413, 398, 378}
		}
		paidKey := nodes.GeminiPaidAPIKey()
		if strings.TrimSpace(paidKey) == "" {
			fmt.Fprintln(os.Stderr, "Erreur : GEMINI_PAID_API_KEY requise pour ablation4 (contexte prod + recherche payante).")
			os.Exit(1)
		}
		section, rawResults := runAblation4Matrix(ctx, client, resolver, ids, paidKey, *concurrency, !*noJudge, defaultAblationV4Variants(), "Round 4", "V4_A_prod_base")
		report.WriteString(section)
		fmt.Print(section)
		if strings.TrimSpace(*jsonOutPath) != "" {
			jb, _ := json.MarshalIndent(rawResults, "", "  ")
			if err := os.WriteFile(*jsonOutPath, jb, 0644); err != nil {
				fmt.Fprintf(os.Stderr, "Erreur écriture JSON (%s) : %v\n", *jsonOutPath, err)
			} else {
				fmt.Printf("\nJSON écrit dans : %s\n", *jsonOutPath)
			}
		}
	}

	if *mode == "ablation5" {
		ids := parseInt64List(*signalIDsFlag)
		if len(ids) == 0 {
			ids = []int64{358, 360, 368, 370, 371, 378, 383, 384, 386, 389, 399, 402, 403, 405, 409, 410}
		}
		paidKey := nodes.GeminiPaidAPIKey()
		if strings.TrimSpace(paidKey) == "" {
			fmt.Fprintln(os.Stderr, "Erreur : GEMINI_PAID_API_KEY requise pour ablation5.")
			os.Exit(1)
		}
		section, rawResults := runAblation4Matrix(ctx, client, resolver, ids, paidKey, *concurrency, !*noJudge, defaultAblationV5Variants(), "Round 5", "V5_A_prod_base")
		report.WriteString(section)
		fmt.Print(section)
		if strings.TrimSpace(*jsonOutPath) != "" {
			jb, _ := json.MarshalIndent(rawResults, "", "  ")
			if err := os.WriteFile(*jsonOutPath, jb, 0644); err != nil {
				fmt.Fprintf(os.Stderr, "Erreur écriture JSON (%s) : %v\n", *jsonOutPath, err)
			} else {
				fmt.Printf("\nJSON écrit dans : %s\n", *jsonOutPath)
			}
		}
	}

	if *mode == "editorial" || *mode == "all" {
		ids := parseInt64List(*signalIDsFlag)
		if len(ids) == 0 {
			ids = []int64{378, 384, 383, 371, 363, 370, 386, 369, 375, 360}
		}
		results := runEditorialEval(ctx, client, resolver, ids, editPool, bypassQuota, *skipWeb, freePool, *modelOverride, *thinkingOverride, *concurrency)
		section := formatEditorialReport(results)
		report.WriteString(section)
		fmt.Print(section)
	}

	if strings.TrimSpace(*outPath) != "" {
		if err := os.WriteFile(*outPath, []byte(report.String()), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Erreur écriture rapport (%s) : %v\n", *outPath, err)
			os.Exit(1)
		}
		fmt.Printf("\nRapport écrit dans : %s\n", *outPath)
	}
}

func safeRatio(num, den int) float64 {
	if den <= 0 {
		return 0
	}
	v := float64(num) / float64(den)
	if math.IsNaN(v) {
		return 0
	}
	return v
}

func flagOK(s string) string {
	if s == "" {
		return "OK"
	}
	return "KO"
}

func yn(b bool) string {
	if b {
		return "OUI"
	}
	return "non"
}

func ynBad(b bool) string {
	if b {
		return "KO"
	}
	return "OK"
}

func truncateTitle(s string, max int) string {
	r := []rune(strings.ReplaceAll(strings.TrimSpace(s), "|", "/"))
	if len(r) <= max {
		return string(r)
	}
	return string(r[:max]) + "…"
}

func parseFloatList(s string) []float64 {
	var out []float64
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if v, err := strconv.ParseFloat(p, 64); err == nil {
			out = append(out, v)
		}
	}
	return out
}

func parseInt64List(s string) []int64 {
	var out []int64
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if v, err := strconv.ParseInt(p, 10, 64); err == nil {
			out = append(out, v)
		}
	}
	return out
}

func safeDiv(num, den float64) float64 {
	if den <= 0 {
		return 0
	}
	return num / den
}
