package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/mmcdole/gofeed"
)

func main() {
	cfgPath := "config/config.yaml"
	if len(os.Args) > 1 {
		cfgPath = os.Args[1]
	}
	resolver := config.NewResolverFromProvider(config.FileProvider(cfgPath))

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
	ctx := context.Background()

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
