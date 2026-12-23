package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
	"github.com/mmcdole/gofeed"
	_ "modernc.org/sqlite"
)

func main() {
	cfgPath := flag.String("config", "config/config.yaml", "chemin du fichier de configuration YAML")
	dbPath := flag.String("db", "", "chemin vers pipeline.db (mode lecture seule sur signaux existants)")
	idsFlag := flag.String("ids", "", "liste d'IDs de signaux séparés par des virgules (ex: 358,359)")
	mediaOnly := flag.Bool("media", false, "tester uniquement SelectBestMedia sur les signaux sélectionnés")
	flag.Parse()

	// Rétrocompatibilité : premier argument positionnel = config path.
	if *cfgPath == "config/config.yaml" && len(flag.Args()) > 0 {
		*cfgPath = flag.Args()[0]
	}

	resolver := config.NewResolverFromProvider(config.FileProvider(*cfgPath))
	ctx := context.Background()

	if strings.TrimSpace(*dbPath) != "" {
		client, err := store.NewLocal(*dbPath, func() (map[string]any, error) {
			return resolver.Settings()
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "SQLite indisponible (%s) : %v\n", *dbPath, err)
			os.Exit(1)
		}
		var ids []int64
		for _, p := range strings.Split(*idsFlag, ",") {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			n, err := strconv.ParseInt(p, 10, 64)
			if err != nil {
				fmt.Fprintf(os.Stderr, "ID invalide %q : %v\n", p, err)
				os.Exit(1)
			}
			ids = append(ids, n)
		}
		if len(ids) == 0 {
			fmt.Fprintln(os.Stderr, "Précise -ids (ex: -ids 358,359) avec -db.")
			os.Exit(1)
		}
		for _, sid := range ids {
			fmt.Printf("\n================================================================\n")
			fmt.Printf("SIGNAL #%d (READ-ONLY PREVIEW)\n", sid)
			if *mediaOnly {
				runMediaPreview(ctx, client, resolver, sid)
				continue
			}
			res := nodes.PreviewSignalDraft(ctx, client, resolver, sid)
			fmt.Printf("TITRE BRUT : %s\n", res.ArticleTitle)
			fmt.Printf("URL        : %s\n", res.SourceURL)
			if res.Error != "" {
				fmt.Printf("RÉSULTAT   : %s\n", res.Error)
				continue
			}
			fmt.Printf("MODÈLE     : %s | TAXONOMIE : %s\n", res.ModelUsed, res.Taxonomy)
			fmt.Printf("--- TITRE ---\n%s\n", res.Headline)
			fmt.Printf("--- CORPS ---\n%s\n", res.Body)
		}
		return
	}

	feeds := []struct {
		label    string
		url      string
		taxonomy string
		trust    int
		bias     string
	}{
		{"FRANCE POLITIQUE (L'Humanité)", "https://www.humanite.fr/feed", "ALERTE", 9, "Gauche"},
		{"AFRIQUE (RFI Afrique)", "https://www.rfi.fr/fr/afrique/rss", "FLASH", 7, "Centre"},
		{"ÉCOLOGIE (Vert.eco)", "https://vert.eco/feed", "FLASH", 9, "Gauche"},
	}

	parser := gofeed.NewParser()
	for _, f := range feeds {
		fmt.Printf("\n================================================================\n")
		fmt.Printf("SOURCE : %s\n", f.label)
		fCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		feed, err := parser.ParseURLWithContext(f.url, fCtx)
		cancel()
		if err != nil || feed == nil || len(feed.Items) == 0 {
			fmt.Printf("ERREUR FLUX : %v\n", err)
			continue
		}
		it := feed.Items[0]
		art := nodes.IngestedArticle{
			Title:      strings.TrimSpace(it.Title),
			URL:        strings.TrimSpace(it.Link),
			Content:    strings.TrimSpace(it.Description),
			SourceName: f.label,
			SourceBias: f.bias,
			TrustScore: f.trust,
		}
		fmt.Printf("TITRE BRUT : %s\n", art.Title)
		fmt.Printf("URL        : %s\n", art.URL)

		res := nodes.PreviewArticleDraft(ctx, resolver, art, f.taxonomy)
		if res.Brief != nil {
			fmt.Printf("SOURCE UNIQUE : %s | MATIÈRE : %v | PRÉCÉDENTS : %d\n", res.Brief.SourcePrincipale, res.Brief.MatiereSuffisante, len(res.Brief.PrecedentsDirects))
		}
		if res.Error != "" {
			fmt.Printf("RÉSULTAT   : %s\n", res.Error)
			continue
		}
		fmt.Printf("MODÈLE     : %s | TAXONOMIE : %s\n", res.ModelUsed, res.Taxonomy)
		fmt.Printf("--- TITRE ---\n%s\n", res.Headline)
		fmt.Printf("--- CORPS ---\n%s\n", res.Body)
	}
}

func runMediaPreview(ctx context.Context, client *store.Client, resolver *config.Resolver, sid int64) {
	sig, err := client.GetSignal(store.ID(strconv.FormatInt(sid, 10)))
	if err != nil || sig == nil {
		fmt.Printf("ERREUR signal #%d : %v\n", sid, err)
		return
	}
	var fd struct {
		Headline           string   `json:"headline"`
		Body               string   `json:"body"`
		ImageSearchQueries []string `json:"image_search_queries"`
		ImageURL           string   `json:"image_url"`
	}
	_ = json.Unmarshal(sig.FinalDraft, &fd)
	var raw struct {
		ClusterTitle string                  `json:"clusterTitle"`
		Articles     []nodes.IngestedArticle `json:"articles"`
	}
	_ = json.Unmarshal(sig.RawData, &raw)
	articleURL := ""
	if len(raw.Articles) > 0 {
		articleURL = raw.Articles[0].URL
	}
	keyPool := nodes.GeminiAPIKeyPool(resolver, "editor")
	bankItems, _ := client.SearchMediaBank(fd.Headline+" "+raw.ClusterTitle, 3)
	selCtx, cancel := context.WithTimeout(ctx, 75*time.Second)
	defer cancel()
	sel := nodes.SelectBestMedia(selCtx, keyPool, fd.Headline, fd.Body, fd.ImageSearchQueries, articleURL, nil, bankItems, nil, "", resolver)
	fmt.Printf("TITRE    : %s\n", fd.Headline)
	fmt.Printf("ANCIENNE : %s\n", fd.ImageURL)
	if sel == nil {
		fmt.Printf("NOUVELLE : (nil)\n")
		return
	}
	fmt.Printf("NOUVELLE : %s\n", sel.URL)
	fmt.Printf("RAISON   : %s\n", sel.Reason)
	fmt.Printf("CANDS    : %v\n", sel.Candidates)
}
