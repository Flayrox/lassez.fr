// Récupération du contenu COMPLET des articles — la « matière première » des
// nœuds IA. Avant ceci, le pipeline ne transmettait aux modèles que le titre
// du cluster (le mergedTopic persisté ne contenait ni excerpt ni
// source_content) : le researcher et l'éditorialiste travaillaient à
// l'aveugle. Ici on lit le vrai texte de l'article (go-readability), avec
// timeout, limite de taille et repli propre sur l'extrait RSS en cas d'échec
// (paywall, page JS, réseau…).
package nodes

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/go-shiori/go-readability"
)

const (
	// maxFetchBytes : HTML brut maximum téléchargé par article (1,5 Mo).
	maxFetchBytes = 1_500_000
	// maxContentChars : texte lisible conservé par article (~12k caractères).
	maxContentChars = 12_000
	// minContentChars : en dessous, on considère le fetch comme un échec
	// (page de login, contenu rendu en JS, page vide…).
	minContentChars = 300
	// fullFetchLimit : nombre d'articles dont on récupère le contenu complet
	// par sujet (les meilleures sources d'abord).
	fullFetchLimit = 2
	// snippetLimit : taille maximale d'un extrait RSS injecté dans le prompt.
	snippetLimit = 600
	// maxHTTPResponseBytes : plafond de lecture pour les flux RSS et pages distantes (4 Mo).
	maxHTTPResponseBytes int64 = 4 << 20
)

var nodeCGNATCIDR = func() *net.IPNet {
	_, n, _ := net.ParseCIDR("100.64.0.0/10")
	return n
}()

func isNodeBlockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	if nodeCGNATCIDR != nil && nodeCGNATCIDR.Contains(ip) {
		return true
	}
	return false
}

func isSafeExternalURL(rawURL string) error {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("URL http(s) absolue requise")
	}
	if u.User != nil {
		return fmt.Errorf("userinfo interdit dans l'URL")
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" || host == "localhost" {
		return fmt.Errorf("hôte local interdit")
	}
	if ip := net.ParseIP(strings.Trim(host, "[]")); ip != nil {
		if isNodeBlockedIP(ip) {
			return fmt.Errorf("IP privée ou réservée interdite")
		}
		return nil
	}
	for _, suffix := range []string{".local", ".internal", ".invalid", ".test", ".localhost"} {
		if strings.HasSuffix(host, suffix) {
			return fmt.Errorf("domaine local ou réservé interdit")
		}
	}
	return nil
}

func ssrfSafeDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("adresse invalide : %w", err)
	}
	lower := strings.ToLower(strings.TrimSpace(host))
	if lower == "" || lower == "localhost" {
		return nil, fmt.Errorf("hôte local interdit")
	}
	for _, suffix := range []string{".local", ".internal", ".invalid", ".test", ".localhost"} {
		if strings.HasSuffix(lower, suffix) {
			return nil, fmt.Errorf("domaine local ou réservé interdit")
		}
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	if ip := net.ParseIP(strings.Trim(lower, "[]")); ip != nil {
		if isNodeBlockedIP(ip) {
			return nil, fmt.Errorf("IP privée ou réservée interdite")
		}
		return dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
	}
	lookupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIP(lookupCtx, "ip", lower)
	if err != nil || len(ips) == 0 {
		return nil, fmt.Errorf("résolution DNS impossible")
	}
	for _, ip := range ips {
		if isNodeBlockedIP(ip) {
			return nil, fmt.Errorf("IP privée ou réservée interdite")
		}
	}
	return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].String(), port))
}

func ssrfCheckRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 5 {
		return fmt.Errorf("trop de redirections")
	}
	if err := isSafeExternalURL(req.URL.String()); err != nil {
		return fmt.Errorf("redirection bloquée : %w", err)
	}
	return nil
}

func newSSRFTransport() *http.Transport {
	return &http.Transport{
		DialContext:         ssrfSafeDialContext,
		MaxIdleConns:        16,
		MaxIdleConnsPerHost: 4,
		IdleConnTimeout:     45 * time.Second,
	}
}

var fetchClient = &http.Client{
	Timeout:       15 * time.Second,
	Transport:     newSSRFTransport(),
	CheckRedirect: ssrfCheckRedirect,
}

// fetchFullContent retourne le texte lisible d'un article, ou une erreur
// (réseau, HTTP ≠ 200, HTML illisible, contenu trop court). L'appelant garde
// l'extrait RSS en repli — le fetch ne doit jamais bloquer le pipeline.
func fetchFullContent(ctx context.Context, pageURL string) (string, error) {
	if err := isSafeExternalURL(pageURL); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36 LassezBot/1.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "fr,fr-FR;q=0.9,en;q=0.8")

	resp, err := fetchClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxFetchBytes))
	if err != nil {
		return "", err
	}
	parsedURL, err := url.Parse(pageURL)
	if err != nil {
		return "", err
	}
	article, err := readability.FromReader(strings.NewReader(string(body)), parsedURL)
	if err != nil {
		return "", err
	}
	text := strings.TrimSpace(article.TextContent)
	if len(text) < minContentChars {
		return "", fmt.Errorf("contenu trop court (%d caractères)", len(text))
	}
	if len([]rune(text)) > maxContentChars {
		text = truncateRunes(text, maxContentChars)
	}
	return text, nil
}

// buildSourceMaterial construit la section « MATIÈRE PREMIÈRE » d'un sujet :
// les extraits RSS de tous les articles (avec biais + confiance de chaque
// source), puis le contenu COMPLET des meilleures sources (confiance la plus
// haute), récupéré en direct. Vide si le sujet n'a pas d'articles.
func buildSourceMaterial(articles []IngestedArticle) string {
	if len(articles) == 0 {
		return ""
	}
	sorted := append([]IngestedArticle(nil), articles...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].TrustScore > sorted[j].TrustScore })

	var sb strings.Builder
	sb.WriteString("\n\nMATIÈRE PREMIÈRE (les articles réels du sujet) :\n")
	for i, a := range sorted {
		if i >= 8 {
			sb.WriteString("… (autres articles du sujet non listés)\n")
			break
		}
		sb.WriteString(fmt.Sprintf("--- Article %d : %s (%s)\n", i+1, orTitle(a.Title), orSource(a.SourceName)))
		sb.WriteString(fmt.Sprintf("Biais de la source : %s | Confiance : %d/10\n", orBias(a.SourceBias), a.TrustScore))
		snip := strings.TrimSpace(a.Content)
		if len([]rune(snip)) > snippetLimit {
			snip = truncateRunes(snip, snippetLimit) + "…"
		}
		if snip != "" {
			sb.WriteString("Extrait RSS : " + snip + "\n")
		}
	}

	// Contenu complet des meilleures sources — la vraie matière de rédaction.
	fetched := 0
	for _, a := range sorted {
		if fetched >= fullFetchLimit {
			break
		}
		if strings.TrimSpace(a.URL) == "" {
			continue
		}
		lowURL := strings.ToLower(a.URL)
		if strings.Contains(lowURL, "/en-direct") || strings.Contains(lowURL, "/live") {
			log.Printf("[Editorialist] ⏭️ Page EN DIRECT/LIVE ignorée pour le scraping plein texte (%s) — recoupement via Bing News.", a.URL)
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		full, err := fetchFullContent(ctx, a.URL)
		cancel()
		if err != nil || full == "" {
			log.Printf("[Editorialist] ⚠️ Contenu complet indisponible (%s) : %v", a.URL, err)
			continue
		}
		fetched++
		sb.WriteString(fmt.Sprintf("\n=== CONTENU COMPLET (%s, %s) ===\n%s\n", orSource(a.SourceName), a.URL, full))
	}
	return sb.String()
}

func orSource(s string) string {
	if s == "" {
		return "Inconnue"
	}
	return s
}

func orBias(s string) string {
	if s == "" {
		return "Inconnu"
	}
	return s
}
