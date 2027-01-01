package api

import (
	"crypto/subtle"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	siteSettingsWriteMu sync.Mutex
	devAuthWarnOnce     sync.Once
)

// SiteBanner représente un bandeau de prévention programmable depuis La Régie.
type SiteBanner struct {
	Enabled  bool   `json:"enabled"`
	Text     string `json:"text"`
	Level    string `json:"level"` // "info" | "alerte"
	StartsAt string `json:"startsAt,omitempty"`
	EndsAt   string `json:"endsAt,omitempty"`
}

// SocialLink représente un compte social du média géré depuis La Planque.
type SocialLink struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Handle      string `json:"handle"`
	URL         string `json:"url"`
	Enabled     bool   `json:"enabled"`
	Description string `json:"description,omitempty"`
}

// SupportConfig pilote le contenu et les blocs modulables de la page /soutenir.
type SupportConfig struct {
	Mode                string `json:"mode"` // "communaute" | "qoe_tiers" | "campagne"
	Eyebrow             string `json:"eyebrow"`
	Headline            string `json:"headline"`
	Intro               string `json:"intro"`
	ShowHomeSupportCard bool   `json:"showHomeSupportCard"`
	ShowSocials         bool   `json:"showSocials"`
	ShowNewsletter      bool   `json:"showNewsletter"`
	ShowShareBlock      bool   `json:"showShareBlock"`
	ShowBudget          bool   `json:"showBudget"`
	ShowFaq             bool   `json:"showFaq"`
	CampaignCtaLabel    string `json:"campaignCtaLabel,omitempty"`
	CampaignUrl         string `json:"campaignUrl,omitempty"`
	CampaignNote        string `json:"campaignNote,omitempty"`
}

// HeaderNavItem définit un lien configurable du header public (ordre, libellé, mise à la Une).
type HeaderNavItem struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Href        string `json:"href"`
	Enabled     bool   `json:"enabled"`
	Highlighted bool   `json:"highlighted"`
	Badge       string `json:"badge,omitempty"`
}

// ElectionsLink représente un raccourci spécial dans le dossier /elections (ex. Municipales 2026).
type ElectionsLink struct {
	Label string `json:"label"`
	Href  string `json:"href"`
	Badge string `json:"badge,omitempty"`
}

// ElectionsConfig pilote le dossier public /elections et son rattachement d'articles.
type ElectionsConfig struct {
	Enabled       bool            `json:"enabled"`
	Title         string          `json:"title"`
	Subtitle      string          `json:"subtitle"`
	Keywords      []string        `json:"keywords"`
	PinnedSlugs   []string        `json:"pinnedSlugs"`
	FeaturedLinks []ElectionsLink `json:"featuredLinks"`
}

// LegalConfig regroupe les mentions légales (LCEN / RGPD) éditables depuis La Planque.
type LegalConfig struct {
	SiteName            string `json:"siteName"`
	Domain              string `json:"domain"`
	LegalForm           string `json:"legalForm"`
	RegistrationNumber  string `json:"registrationNumber"`
	PublicationDirector string `json:"publicationDirector"`
	EditorialEmail      string `json:"editorialEmail"`
	HostName            string `json:"hostName"`
	HostAddress         string `json:"hostAddress"`
	HostPhone           string `json:"hostPhone"`
	RgpdEmail           string `json:"rgpdEmail"`
	ExtraNotice         string `json:"extraNotice"`
}

// SiteSettings pilote la disponibilité du front public Astro (apps/web).
type SiteSettings struct {
	Mode                 string           `json:"mode"` // "normal" | "maintenance" | "incident" | "degrade"
	Message              string           `json:"message"`
	WindowLabel          string           `json:"windowLabel"`
	DisabledServices     []string         `json:"disabledServices"`
	DisabledCategories   []string         `json:"disabledCategories"`
	FeaturedSlugs        []string         `json:"featuredSlugs"`
	FeaturedCategorySlug string           `json:"featuredCategorySlug"`
	HeaderNav            []HeaderNavItem  `json:"headerNav"`
	Elections            *ElectionsConfig `json:"elections"`
	Banner               *SiteBanner      `json:"banner"`
	Socials              []SocialLink     `json:"socials"`
	Support              *SupportConfig   `json:"support"`
	Legal                *LegalConfig     `json:"legal"`
	UpdatedAt            string           `json:"updatedAt"`
}

func defaultSocials() []SocialLink {
	return []SocialLink{
		{
			ID:          "qoefi",
			Label:       "qoe.fi",
			Handle:      "assez.qoe.fi",
			URL:         "https://assez.qoe.fi",
			Enabled:     true,
			Description: "Nos enquêtes complètes, notes de lecture et la dépêche par e-mail.",
		},
		{
			ID:          "instagram",
			Label:       "Instagram",
			Handle:      "",
			URL:         "",
			Enabled:     true,
			Description: "Nos décryptages en carrousels visuels et coulisses de la rédaction.",
		},
		{
			ID:          "bluesky",
			Label:       "Bluesky",
			Handle:      "",
			URL:         "",
			Enabled:     true,
			Description: "Nos fils d’actu, alertes et sources directes au fil de la journée.",
		},
		{
			ID:          "x",
			Label:       "X",
			Handle:      "",
			URL:         "",
			Enabled:     true,
			Description: "Suivre nos publications et réactions en temps réel.",
		},
		{
			ID:          "tiktok",
			Label:       "TikTok",
			Handle:      "",
			URL:         "",
			Enabled:     false,
			Description: "Formats courts pour résumer les dossiers en moins de deux minutes.",
		},
		{
			ID:          "youtube",
			Label:       "YouTube",
			Handle:      "",
			URL:         "",
			Enabled:     false,
			Description: "Enquêtes en vidéo, entretiens longs et rediffusions.",
		},
		{
			ID:          "discord",
			Label:       "Discord",
			Handle:      "",
			URL:         "",
			Enabled:     false,
			Description: "Discuter avec l’équipe et proposer des pistes de reportage.",
		},
	}
}

func defaultSupportConfig() *SupportConfig {
	return &SupportConfig{
		Mode:                "communaute",
		Eyebrow:             "Rejoindre L’Assez",
		Headline:            "Un journal indépendant, ça se porte ensemble.",
		Intro:               "Les abonnements ouvrent bientôt. En attendant, vous pouvez nous suivre sur les réseaux, vous inscrire à la newsletter ou partager nos articles.",
		ShowHomeSupportCard: true,
		ShowSocials:         true,
		ShowNewsletter:      true,
		ShowShareBlock:      true,
		ShowBudget:          false,
		ShowFaq:             true,
	}
}

func defaultElectionsConfig() *ElectionsConfig {
	return &ElectionsConfig{
		Enabled:  true,
		Title:    "Élections & Municipales",
		Subtitle: "Suivi des campagnes, résultats locaux et décryptages électoraux.",
		Keywords: []string{
			"municipales",
			"élection",
			"élections",
			"scrutin",
			"maire",
			"mairie",
			"législatives",
			"présidentielle",
		},
		PinnedSlugs: []string{},
		FeaturedLinks: []ElectionsLink{
			{
				Label: "Municipales 2026",
				Href:  "/elections/municipales-2026",
				Badge: "Spécial",
			},
		},
	}
}

func defaultLegalConfig() *LegalConfig {
	return &LegalConfig{
		SiteName:            "L’Assez",
		Domain:              "lassez.fr",
		LegalForm:           "",
		RegistrationNumber:  "",
		PublicationDirector: "",
		EditorialEmail:      "redaction@lassez.fr",
		HostName:            "",
		HostAddress:         "",
		HostPhone:           "",
		RgpdEmail:           "redaction@lassez.fr",
		ExtraNotice:         "",
	}
}

func defaultSiteSettings() SiteSettings {
	return SiteSettings{
		Mode:                 "normal",
		Message:              "Une opération de maintenance est en cours sur nos serveurs. Le site reviendra rapidement.",
		WindowLabel:          "Reprise estimée prochainement",
		DisabledServices:     []string{},
		DisabledCategories:   []string{},
		FeaturedSlugs:        []string{},
		FeaturedCategorySlug: "",
		HeaderNav:            []HeaderNavItem{},
		Elections:            defaultElectionsConfig(),
		Banner:               nil,
		Socials:              defaultSocials(),
		Support:              defaultSupportConfig(),
		Legal:                defaultLegalConfig(),
		UpdatedAt:            time.Now().UTC().Format(time.RFC3339),
	}
}

func (srv *Server) siteSettingsPath() string {
	return filepath.Join(filepath.Dir(srv.ConfigPath), "site-settings.json")
}

func trimBounded(s string, maxRunes int) string {
	s = strings.TrimSpace(s)
	if maxRunes <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) > maxRunes {
		return string(runes[:maxRunes])
	}
	return s
}

func normalizeSiteSettings(out *SiteSettings) {
	if !isValidSiteMode(out.Mode) {
		out.Mode = "normal"
	}
	if out.DisabledServices == nil {
		out.DisabledServices = []string{}
	}
	if out.DisabledCategories == nil {
		out.DisabledCategories = []string{}
	}
	if out.FeaturedSlugs == nil {
		out.FeaturedSlugs = []string{}
	}
	if out.HeaderNav == nil {
		out.HeaderNav = []HeaderNavItem{}
	}
	if out.Elections == nil {
		out.Elections = defaultElectionsConfig()
	} else {
		if out.Elections.Keywords == nil {
			out.Elections.Keywords = []string{}
		}
		if out.Elections.PinnedSlugs == nil {
			out.Elections.PinnedSlugs = []string{}
		}
		if out.Elections.FeaturedLinks == nil {
			out.Elections.FeaturedLinks = []ElectionsLink{}
		}
	}
	if out.Socials == nil {
		out.Socials = defaultSocials()
	}
	if out.Support == nil {
		out.Support = defaultSupportConfig()
	} else if !isValidSupportMode(out.Support.Mode) {
		out.Support.Mode = "communaute"
	}
	if out.Legal == nil {
		out.Legal = defaultLegalConfig()
	} else {
		defaults := defaultLegalConfig()
		out.Legal.SiteName = trimBounded(out.Legal.SiteName, 160)
		if out.Legal.SiteName == "" {
			out.Legal.SiteName = defaults.SiteName
		}
		out.Legal.Domain = trimBounded(out.Legal.Domain, 160)
		if out.Legal.Domain == "" {
			out.Legal.Domain = defaults.Domain
		}
		out.Legal.LegalForm = trimBounded(out.Legal.LegalForm, 160)
		out.Legal.RegistrationNumber = trimBounded(out.Legal.RegistrationNumber, 160)
		out.Legal.PublicationDirector = trimBounded(out.Legal.PublicationDirector, 160)
		out.Legal.EditorialEmail = trimBounded(out.Legal.EditorialEmail, 160)
		if out.Legal.EditorialEmail == "" {
			out.Legal.EditorialEmail = defaults.EditorialEmail
		}
		out.Legal.HostName = trimBounded(out.Legal.HostName, 160)
		out.Legal.HostAddress = trimBounded(out.Legal.HostAddress, 320)
		out.Legal.HostPhone = trimBounded(out.Legal.HostPhone, 160)
		out.Legal.RgpdEmail = trimBounded(out.Legal.RgpdEmail, 160)
		if out.Legal.RgpdEmail == "" {
			out.Legal.RgpdEmail = defaults.RgpdEmail
		}
		out.Legal.ExtraNotice = trimBounded(out.Legal.ExtraNotice, 2000)
	}
}

func (srv *Server) readSiteSettings() SiteSettings {
	data, err := os.ReadFile(srv.siteSettingsPath())
	if err != nil {
		return defaultSiteSettings()
	}
	var out SiteSettings
	if err := json.Unmarshal(data, &out); err != nil {
		return defaultSiteSettings()
	}
	normalizeSiteSettings(&out)
	return out
}

func (srv *Server) writeSiteSettings(s SiteSettings) error {
	siteSettingsWriteMu.Lock()
	defer siteSettingsWriteMu.Unlock()

	path := srv.siteSettingsPath()
	payload, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return atomicWriteFile(path, payload, 0o644)
}

func isValidSiteMode(mode string) bool {
	switch mode {
	case "normal", "maintenance", "incident", "degrade":
		return true
	default:
		return false
	}
}

func isValidSupportMode(mode string) bool {
	switch mode {
	case "communaute", "qoe_tiers", "campagne":
		return true
	default:
		return false
	}
}

func isSafeHTTPURL(u string) bool {
	u = strings.TrimSpace(u)
	if u == "" {
		return true
	}
	lower := strings.ToLower(u)
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}

func isSafeNavHref(href string) bool {
	href = strings.TrimSpace(href)
	if href == "" {
		return false
	}
	if strings.HasPrefix(href, "/") && !strings.HasPrefix(href, "//") {
		return true
	}
	lower := strings.ToLower(href)
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}

func normalizeSlugList(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, raw := range in {
		clean := strings.ToLower(strings.TrimSpace(raw))
		if clean == "" {
			continue
		}
		if _, exists := seen[clean]; exists {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, clean)
	}
	return out
}

// GET /api/site/settings — lecture publique rapide consommée par apps/web (Astro).
func (srv *Server) getSiteSettings(w http.ResponseWriter, r *http.Request) {
	settings := srv.readSiteSettings()
	w.Header().Set("Cache-Control", "public, max-age=15")
	writeJSON(w, http.StatusOK, settings)
}

// PATCH /api/site/settings — mise à jour atomique pilotée par La Régie.
func (srv *Server) patchSiteSettings(w http.ResponseWriter, r *http.Request) {
	var patch struct {
		Mode                 *string          `json:"mode"`
		Message              *string          `json:"message"`
		WindowLabel          *string          `json:"windowLabel"`
		DisabledServices     *[]string        `json:"disabledServices"`
		DisabledCategories   *[]string        `json:"disabledCategories"`
		FeaturedSlugs        *[]string        `json:"featuredSlugs"`
		FeaturedCategorySlug *string          `json:"featuredCategorySlug"`
		HeaderNav            *[]HeaderNavItem `json:"headerNav"`
		Elections            *ElectionsConfig `json:"elections"`
		Banner               *SiteBanner      `json:"banner"`
		ClearBanner          bool             `json:"clearBanner"`
		Socials              *[]SocialLink    `json:"socials"`
		Support              *SupportConfig   `json:"support"`
		Legal                *LegalConfig     `json:"legal"`
	}
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		if writeMaxBytesIfTooLarge(w, err) {
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "JSON invalide : " + err.Error()})
		return
	}

	current := srv.readSiteSettings()

	if patch.Mode != nil {
		mode := strings.ToLower(strings.TrimSpace(*patch.Mode))
		if !isValidSiteMode(mode) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "mode invalide (normal, maintenance, incident, degrade)"})
			return
		}
		current.Mode = mode
	}
	if patch.Message != nil {
		current.Message = strings.TrimSpace(*patch.Message)
	}
	if patch.WindowLabel != nil {
		current.WindowLabel = strings.TrimSpace(*patch.WindowLabel)
	}
	if patch.DisabledServices != nil {
		current.DisabledServices = normalizeSlugList(*patch.DisabledServices)
	}
	if patch.DisabledCategories != nil {
		current.DisabledCategories = normalizeSlugList(*patch.DisabledCategories)
	}
	if patch.FeaturedSlugs != nil {
		slugs := normalizeSlugList(*patch.FeaturedSlugs)
		if len(slugs) > 3 {
			slugs = slugs[:3]
		}
		current.FeaturedSlugs = slugs
	}
	if patch.FeaturedCategorySlug != nil {
		current.FeaturedCategorySlug = strings.ToLower(strings.TrimSpace(*patch.FeaturedCategorySlug))
	}
	if patch.HeaderNav != nil {
		cleaned := make([]HeaderNavItem, 0, len(*patch.HeaderNav))
		for _, item := range *patch.HeaderNav {
			label := strings.TrimSpace(item.Label)
			if label == "" {
				continue
			}
			href := strings.TrimSpace(item.Href)
			if !isSafeNavHref(href) {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "headerNav.href invalide (/chemin, http:// ou https:// requis)"})
				return
			}
			id := strings.ToLower(strings.TrimSpace(item.ID))
			if id == "" {
				id = strings.ToLower(strings.ReplaceAll(label, " ", "-"))
			}
			cleaned = append(cleaned, HeaderNavItem{
				ID:          id,
				Label:       label,
				Href:        href,
				Enabled:     item.Enabled,
				Highlighted: item.Highlighted,
				Badge:       strings.TrimSpace(item.Badge),
			})
		}
		current.HeaderNav = cleaned
	}
	if patch.Elections != nil {
		links := make([]ElectionsLink, 0, len(patch.Elections.FeaturedLinks))
		for _, lnk := range patch.Elections.FeaturedLinks {
			label := strings.TrimSpace(lnk.Label)
			if label == "" {
				continue
			}
			href := strings.TrimSpace(lnk.Href)
			if !isSafeNavHref(href) {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "elections.featuredLinks.href invalide (/chemin, http:// ou https:// requis)"})
				return
			}
			links = append(links, ElectionsLink{
				Label: label,
				Href:  href,
				Badge: strings.TrimSpace(lnk.Badge),
			})
		}
		current.Elections = &ElectionsConfig{
			Enabled:       patch.Elections.Enabled,
			Title:         strings.TrimSpace(patch.Elections.Title),
			Subtitle:      strings.TrimSpace(patch.Elections.Subtitle),
			Keywords:      normalizeSlugList(patch.Elections.Keywords),
			PinnedSlugs:   normalizeSlugList(patch.Elections.PinnedSlugs),
			FeaturedLinks: links,
		}
	}
	if patch.ClearBanner {
		current.Banner = nil
	} else if patch.Banner != nil {
		level := strings.ToLower(strings.TrimSpace(patch.Banner.Level))
		if level == "" {
			level = "info"
		}
		if level != "info" && level != "alerte" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "banner.level invalide (info, alerte)"})
			return
		}
		current.Banner = &SiteBanner{
			Enabled:  patch.Banner.Enabled,
			Text:     strings.TrimSpace(patch.Banner.Text),
			Level:    level,
			StartsAt: strings.TrimSpace(patch.Banner.StartsAt),
			EndsAt:   strings.TrimSpace(patch.Banner.EndsAt),
		}
	}
	if patch.Socials != nil {
		cleaned := make([]SocialLink, 0, len(*patch.Socials))
		for _, item := range *patch.Socials {
			label := strings.TrimSpace(item.Label)
			if label == "" {
				continue
			}
			url := strings.TrimSpace(item.URL)
			if !isSafeHTTPURL(url) {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "socials.url invalide (http:// ou https:// requis)"})
				return
			}
			id := strings.ToLower(strings.TrimSpace(item.ID))
			if id == "" {
				id = strings.ToLower(strings.ReplaceAll(label, " ", "-"))
			}
			cleaned = append(cleaned, SocialLink{
				ID:          id,
				Label:       label,
				Handle:      strings.TrimSpace(item.Handle),
				URL:         url,
				Enabled:     item.Enabled,
				Description: strings.TrimSpace(item.Description),
			})
		}
		current.Socials = cleaned
	}
	if patch.Support != nil {
		mode := strings.ToLower(strings.TrimSpace(patch.Support.Mode))
		if mode == "" {
			mode = "communaute"
		}
		if !isValidSupportMode(mode) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "support.mode invalide (communaute, qoe_tiers, campagne)"})
			return
		}
		campaignURL := strings.TrimSpace(patch.Support.CampaignUrl)
		if !isSafeHTTPURL(campaignURL) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "support.campaignUrl invalide (http:// ou https:// requis)"})
			return
		}
		current.Support = &SupportConfig{
			Mode:                mode,
			Eyebrow:             strings.TrimSpace(patch.Support.Eyebrow),
			Headline:            strings.TrimSpace(patch.Support.Headline),
			Intro:               strings.TrimSpace(patch.Support.Intro),
			ShowHomeSupportCard: patch.Support.ShowHomeSupportCard,
			ShowSocials:         patch.Support.ShowSocials,
			ShowNewsletter:      patch.Support.ShowNewsletter,
			ShowShareBlock:      patch.Support.ShowShareBlock,
			ShowBudget:          patch.Support.ShowBudget,
			ShowFaq:             patch.Support.ShowFaq,
			CampaignCtaLabel:    strings.TrimSpace(patch.Support.CampaignCtaLabel),
			CampaignUrl:         campaignURL,
			CampaignNote:        strings.TrimSpace(patch.Support.CampaignNote),
		}
	}
	if patch.Legal != nil {
		copied := *patch.Legal
		current.Legal = &copied
	}

	normalizeSiteSettings(&current)
	current.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	if err := srv.writeSiteSettings(current); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "écriture impossible : " + err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, current)
}

func isPublicDaemonRoute(method, path string) bool {
	if method == http.MethodOptions {
		return true
	}
	if method == http.MethodGet && (path == "/api/healthz" || path == "/api/site/settings" || path == "/api/site/live-feed" || strings.HasPrefix(path, "/api/site/live-feed/") || path == "/api/oauth/userinfo" || path == "/api/elections" || strings.HasPrefix(path, "/media-bank/")) {
		return true
	}
	if method == http.MethodGet && strings.HasPrefix(path, "/api/elections/") {
		parts := strings.Split(strings.TrimPrefix(path, "/api/elections/"), "/")
		if len(parts) >= 2 && electionSlugRe.MatchString(parts[0]) {
			switch parts[1] {
			case "summary", "results", "overview", "suggest":
				if len(parts) == 2 {
					return true
				}
			case "departments":
				if len(parts) == 3 || (len(parts) == 4 && parts[3] == "slugs") {
					return true
				}
			case "communes":
				if len(parts) == 3 {
					return true
				}
			}
		}
	}
	if method == http.MethodPost && path == "/api/oauth/token" {
		return true
	}
	return false
}

func isProductionEnv() bool {
	for _, key := range []string{"APP_ENV", "LASSEZ_ENV"} {
		if strings.EqualFold(strings.TrimSpace(os.Getenv(key)), "production") {
			return true
		}
	}
	return false
}

// AuthMiddleware protège les routes admin du daemon.
// Fail-closed en production ou si srv.RequireAuth est true et DAEMON_API_TOKEN absent.
// Sur /api/events (SSE browser EventSource), accepte aussi ?token= en repli.
func (srv *Server) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isPublicDaemonRoute(r.Method, r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		token := strings.TrimSpace(os.Getenv("DAEMON_API_TOKEN"))
		if token == "" {
			if srv.RequireAuth || isProductionEnv() {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "authentification requise (DAEMON_API_TOKEN non configuré)"})
				return
			}
			devAuthWarnOnce.Do(func() {
				log.Printf("[API] ⚠️  DAEMON_API_TOKEN absent en mode dev loopback : routes admin non protégées !")
			})
			next.ServeHTTP(w, r)
			return
		}
		provided := ""
		auth := r.Header.Get("Authorization")
		const prefix = "Bearer "
		if strings.HasPrefix(auth, prefix) {
			provided = strings.TrimSpace(strings.TrimPrefix(auth, prefix))
		} else if r.Method == http.MethodGet && r.URL.Path == "/api/events" {
			provided = strings.TrimSpace(r.URL.Query().Get("token"))
		}
		if provided == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "authentification requise"})
			return
		}
		if subtle.ConstantTimeCompare([]byte(provided), []byte(token)) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "jeton invalide"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (srv *Server) hasValidAdminToken(r *http.Request) bool {
	token := strings.TrimSpace(os.Getenv("DAEMON_API_TOKEN"))
	if token == "" {
		return false
	}
	auth := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if !strings.HasPrefix(auth, prefix) {
		return false
	}
	provided := strings.TrimSpace(strings.TrimPrefix(auth, prefix))
	return provided != "" && subtle.ConstantTimeCompare([]byte(provided), []byte(token)) == 1
}

// Handler retourne le mux complet entouré de la récupération de panique, des en-têtes de sécurité,
// du CORS strict, de l'auth middleware et de la limite de taille des requêtes.
func (srv *Server) Handler() http.Handler {
	return RecoverMiddleware(SecurityHeaders(CORS(srv.AuthMiddleware(MaxBodyMiddleware(maxRequestBodyBytes, srv.Mux)))))
}
