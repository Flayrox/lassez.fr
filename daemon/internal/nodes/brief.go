package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
)

// FactualBrief représente la fiche factuelle structurée extraite à l'Étage 1
// (gemini-3.5-flash-lite) avant la rédaction pure par gemini-helium.
type FactualBrief struct {
	FaitPrincipal            string   `json:"fait_principal"`
	ProfilIdeologiqueAuteurs string   `json:"profil_ideologique_auteurs"`
	ReponsesOfficielles      string   `json:"reponses_officielles"`
	PrecedentsDirects        []string `json:"precedents_directs"`
	CitationsExactes         []string `json:"citations_exactes"`
	SourcePrincipale         string   `json:"source_principale"`
	MatiereSuffisante        bool     `json:"matiere_suffisante"`
}

func schemaFactualBrief() map[string]any {
	return map[string]any{
		"type": "OBJECT",
		"properties": map[string]any{
			"fait_principal": map[string]any{
				"type":        "STRING",
				"description": "Résumé sec et factuel des faits vérifiés présents dans les sources (qui, quoi, quand, lieu, chiffres exacts).",
			},
			"profil_ideologique_auteurs": map[string]any{
				"type":        "STRING",
				"description": "Profil idéologique ou politique des auteurs/suspects tel que documenté dans les sources (ex : extrême droite, ultradroite, néonazis, identitaires). Si les sources ne le précisent pas ou si les autorités/médias emploient des termes dépolitisants (« jeunes hommes », « nihilisme violent », « déséquilibré »), indique-le explicitement sans rien inventer.",
			},
			"reponses_officielles": map[string]any{
				"type":        "STRING",
				"description": "Réponse officielle exacte (ministre, gouvernement, police, parquet) ou silence/minimisation explicitement constaté dans les sources. Vide si non mentionné.",
			},
			"precedents_directs": map[string]any{
				"type":        "ARRAY",
				"items":       map[string]any{"type": "STRING"},
				"description": "UNIQUEMENT des précédents de MÊME NATURE visant la même affaire/cible ET explicitement attestés dans les textes. Tableau vide si aucun.",
			},
			"citations_exactes": map[string]any{
				"type":        "ARRAY",
				"items":       map[string]any{"type": "STRING"},
				"description": "UNIQUEMENT des citations courtes et politiquement révélatrices (propos d'un ministre, d'un élu ou d'une cible) issues mot pour mot des sources. EXCLURE les longues phrases bureaucratiques de « source judiciaire » ou de dépêche AFP.",
			},
			"source_principale": map[string]any{
				"type":        "STRING",
				"description": "UN SEUL nom de média principal (ex : RFI, Le Monde, Franceinfo, Mediapart) ayant fourni le plus de faits vérifiés.",
			},
			"matiere_suffisante": map[string]any{
				"type":        "BOOLEAN",
				"description": "false UNIQUEMENT s'il n'y a aucune substance concrète au-delà d'un simple titre ou teaser paywall vague ; true dès qu'au moins un fait précis et sourcé est établi.",
			},
		},
		"required": []string{"fait_principal", "profil_ideologique_auteurs", "reponses_officielles", "precedents_directs", "citations_exactes", "source_principale", "matiere_suffisante"},
	}
}

// ExtractFactualBrief lit les articles complets récupérés + la mémoire éditoriale
// via gemini-3.5-flash-lite (2 000 RPD gratuits sur 4 clés) pour produire une fiche
// factuelle propre et décider si la matière est suffisante pour rédiger sans broder.
func ExtractFactualBrief(ctx context.Context, keyPool []NamedAPIKey, clusterTitle, material, webBlock, memoryBlock string, resolver *config.Resolver) (*FactualBrief, error) {
	if len(keyPool) == 0 {
		return nil, fmt.Errorf("aucune clé disponible pour le dossier factuel")
	}
	rawContext := truncateRunes(material+webBlock+memoryBlock, 14000)
	if strings.TrimSpace(rawContext) == "" {
		return nil, fmt.Errorf("contexte vide")
	}

	system := "Tu es le documentaliste factuel en chef de L'Assez. Ta mission : extraire UNIQUEMENT les faits vérifiés présents dans les sources fournies, sans jamais extrapoler ni mélanger des affaires hors-sujet. Tu ne rédiges pas d'article d'opinion : tu livres une fiche de faits irréprochable."
	user := fmt.Sprintf(
		"SUJET PRINCIPAL : %s\n\nSOURCES & CONTEXTE :\n%s\n\n"+
			"CONSIGNES STRICTES :\n"+
			"- Extrais uniquement les faits vérifiés sur CE sujet précis.\n"+
			"- ProfilIdeologiqueAuteurs : relève le profil idéologique/politique des auteurs ou suspects documenté dans les sources (extrême droite, ultradroite, néonazis, identitaires...). Si les sources ne le précisent pas ou utilisent des euphémismes dépolitisants (« jeunes hommes », « nihilisme violent », « déséquilibré »), signale-le explicitement sans jamais rien inventer.\n"+
			"- ReponsesOfficielles : note la réponse du ministre / gouvernement / parquet ou le silence/minimisation explicitement documenté.\n"+
			"- PrecedentsDirects : ajoute un élément UNIQUEMENT s'il s'agit d'un précédent de MÊME NATURE visant la même cible et attesté dans les textes. Ne mets JAMAIS une autre polémique (ex : manifs, autre affaire) juste parce que le même ministre est cité.\n"+
			"- CitationsExactes : UNIQUEMENT des citations courtes et politiquement révélatrices (ministre, élu, cible), mot pour mot. EXCLURE les longues phrases bureaucratiques de « source judiciaire » ou de dépêche AFP.\n"+
			"- SourcePrincipale : UN SEUL média (privilégie toujours une source confiance=haute ou confiance=moyenne ; INTERDICTION de choisir un média confiance=faible ou d'extrême droite comme source factuelle principale, ne le mentionne que s'il faut citer et démonter sa propre déclaration).\n"+
			"- MatiereSuffisante : false uniquement s'il n'y a qu'un teaser paywall creux sans faits concrets ni reprise multi-sources.",
		strings.TrimSpace(clusterTitle), rawContext,
	)

	var lastErr error
	maxTries := len(keyPool)
	if maxTries > 3 {
		maxTries = 3
	}
	for i := 0; i < maxTries; i++ {
		if ctx.Err() != nil {
			lastErr = ctx.Err()
			break
		}
		key, ok := ReserveModelSlot(keyPool, "gemini-3.5-flash-lite")
		if !ok {
			lastErr = fmt.Errorf("aucun slot flash-lite disponible")
			break
		}
		callCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		globalQuota.limiterForKey(key.Index, "gemini-3.5-flash-lite").Wait()
		raw, err := callGemini(callCtx, geminiParams{
			apiKey:            key.Key,
			model:             "gemini-3.5-flash-lite",
			system:            system,
			user:              user,
			temperature:       0.1,
			topP:              0.9,
			maxTokens:         1536,
			thinkingBudget:    0,
			search:            false,
			noInlineFallbacks: true,
			responseSchema:    schemaFactualBrief(),
			vertex:            VertexAIConfig(resolver),
		})
		cancel()
		if err != nil {
			lastErr = err
			if isDailyQuotaError(err) || isTransientQuotaOrUnavailableError(err) {
				globalQuota.recordSlotFailure(key.Index, "gemini-3.5-flash-lite", err)
			} else {
				globalQuota.releaseKey(key.Index, "gemini-3.5-flash-lite")
			}
			continue
		}
		brief, parseErr := parseFactualBrief(raw)
		if parseErr != nil {
			globalQuota.releaseKey(key.Index, "gemini-3.5-flash-lite")
			lastErr = parseErr
			continue
		}
		return brief, nil
	}
	return nil, lastErr
}

func parseFactualBrief(raw string) (*FactualBrief, error) {
	cleaned := stripMarkdownFences(raw)
	var b FactualBrief
	if err := json.Unmarshal([]byte(cleaned), &b); err != nil {
		return nil, err
	}
	b.FaitPrincipal = strings.TrimSpace(b.FaitPrincipal)
	b.ProfilIdeologiqueAuteurs = strings.TrimSpace(b.ProfilIdeologiqueAuteurs)
	b.ReponsesOfficielles = strings.TrimSpace(b.ReponsesOfficielles)
	b.SourcePrincipale = strings.TrimSpace(b.SourcePrincipale)
	return &b, nil
}

// FormatFactualBrief formate la fiche validée en un bloc sobre pour gemini-helium.
func FormatFactualBrief(b *FactualBrief) string {
	if b == nil {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("\n\n=== DOSSIER FACTUEL VÉRIFIÉ ===\n")
	if b.FaitPrincipal != "" {
		sb.WriteString("Faits principaux : " + b.FaitPrincipal + "\n")
	}
	if b.ProfilIdeologiqueAuteurs != "" {
		sb.WriteString("Profil idéologique / qualification des auteurs : " + b.ProfilIdeologiqueAuteurs + "\n")
	}
	if b.ReponsesOfficielles != "" {
		sb.WriteString("Réaction officielle / silence documenté : " + b.ReponsesOfficielles + "\n")
	}
	if len(b.CitationsExactes) > 0 {
		sb.WriteString("Citations exactes :\n")
		for _, c := range b.CitationsExactes {
			c = strings.TrimSpace(c)
			if c != "" {
				sb.WriteString("- " + c + "\n")
			}
		}
	}
	if len(b.PrecedentsDirects) > 0 {
		sb.WriteString("Précédents directs de même nature :\n")
		for _, p := range b.PrecedentsDirects {
			p = strings.TrimSpace(p)
			if p != "" {
				sb.WriteString("- " + p + "\n")
			}
		}
	}
	if b.SourcePrincipale != "" {
		sb.WriteString("Source principale unique à créditer (max 1 dans tout le post) : " + b.SourcePrincipale + "\n")
	}
	return sb.String()
}
