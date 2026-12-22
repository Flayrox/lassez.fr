package nodes

// FactualBrief est conservé uniquement pour compatibilité avec PreviewResult.Brief
// (cmd/preview/main.go). L'étage 1 d'extraction LLM (flash-lite) a été retiré
// afin de transmettre directement la matière brute + Bing News + mémoire à la rédaction.
type FactualBrief struct {
	FaitPrincipal            string   `json:"fait_principal"`
	ProfilIdeologiqueAuteurs string   `json:"profil_ideologique_auteurs"`
	ReponsesOfficielles      string   `json:"reponses_officielles"`
	PrecedentsDirects        []string `json:"precedents_directs"`
	CitationsExactes         []string `json:"citations_exactes"`
	SourcePrincipale         string   `json:"source_principale"`
	MatiereSuffisante        bool     `json:"matiere_suffisante"`
}
