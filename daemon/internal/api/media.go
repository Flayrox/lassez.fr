package api

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Proxy médias du studio Slide : les exports PNG doivent embarquer les images
// externes en dataURL (html-to-image refuse les canvas "taintés" CORS).
// Le navigateur ne peut pas les lire directement (CORS/COEP) → le daemon les
// relaye. Garde-fou SSRF : http(s) uniquement, hôtes privés/bouclage refusés,
// types image/vidéo uniquement, taille plafonnée.
//
//	GET /api/media/proxy?url=https://… → binaire (content-type d'origine)

var (
	// Surchargé en tests (réseau local).
	mediaAllowPrivate = false
	mediaMaxBytes     = int64(4 << 20) // 4 Mo
	cgnatCIDR         = func() *net.IPNet {
		_, n, _ := net.ParseCIDR("100.64.0.0/10")
		return n
	}()
	mediaHTTPClient = &http.Client{
		Timeout: 15 * time.Second,
		Transport: &http.Transport{
			DialContext:         ssrfSafeDialContext,
			MaxIdleConns:        16,
			MaxIdleConnsPerHost: 4,
			IdleConnTimeout:     45 * time.Second,
		},
		CheckRedirect: mediaCheckRedirect,
	}
)

func ssrfSafeDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("adresse invalide : %w", err)
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	if mediaAllowPrivate {
		return dialer.DialContext(ctx, network, addr)
	}
	if isBlockedHostname(host) {
		return nil, fmt.Errorf("hôte privé ou local interdit")
	}
	ips, err := lookupIP(ctx, host)
	if err != nil || len(ips) == 0 {
		return nil, fmt.Errorf("résolution DNS impossible")
	}
	for _, ip := range ips {
		if isBlockedIP(ip) {
			return nil, fmt.Errorf("IP privée ou réservée interdite")
		}
	}
	// Dial directly on the validated IP literal to prevent DNS rebinding.
	return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].String(), port))
}

func mediaCheckRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 5 {
		return fmt.Errorf("trop de redirections")
	}
	if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
		return fmt.Errorf("schéma de redirection interdit")
	}
	if req.URL.User != nil {
		return fmt.Errorf("userinfo interdit dans la redirection")
	}
	if !mediaAllowPrivate && isPrivateHost(strings.ToLower(req.URL.Hostname())) {
		return fmt.Errorf("redirection vers un hôte privé ou local interdite")
	}
	return nil
}

func (srv *Server) mediaProxy(w http.ResponseWriter, r *http.Request) {
	raw := strings.TrimSpace(r.URL.Query().Get("url"))
	if raw == "" {
		writeJSON(w, 400, map[string]any{"error": "paramètre url manquant"})
		return
	}
	target, err := url.Parse(raw)
	if err != nil || (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" {
		writeJSON(w, 400, map[string]any{"error": "URL http(s) absolue requise"})
		return
	}
	if target.User != nil {
		writeJSON(w, 400, map[string]any{"error": "userinfo interdit dans l'URL"})
		return
	}
	if !mediaAllowPrivate {
		host := strings.ToLower(target.Hostname())
		if isPrivateHost(host) {
			writeJSON(w, 403, map[string]any{"error": "hôte privé ou local interdit"})
			return
		}
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target.String(), nil)
	if err != nil {
		writeJSON(w, 400, map[string]any{"error": "requête invalide"})
		return
	}
	req.Header.Set("User-Agent", "LassezStudio/1.0 (media-proxy)")
	req.Header.Set("Accept", "image/*,video/*,*/*;q=0.1")

	resp, err := mediaHTTPClient.Do(req)
	if err != nil {
		writeJSON(w, 502, map[string]any{"error": fmt.Sprintf("amont injoignable : %v", err)})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		writeJSON(w, 502, map[string]any{"error": fmt.Sprintf("amont HTTP %d", resp.StatusCode)})
		return
	}
	if resp.ContentLength > mediaMaxBytes {
		writeJSON(w, 413, map[string]any{"error": "fichier trop volumineux"})
		return
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = "application/octet-stream"
	}
	base := strings.ToLower(strings.TrimSpace(strings.SplitN(ct, ";", 2)[0]))
	if !strings.HasPrefix(base, "image/") && !strings.HasPrefix(base, "video/") {
		writeJSON(w, 415, map[string]any{"error": fmt.Sprintf("type non média : %s", base)})
		return
	}

	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	w.WriteHeader(200)
	_, _ = io.Copy(w, io.LimitReader(resp.Body, mediaMaxBytes))
}

// Résolution DNS injectable (tests déterministes, sans réseau).
var lookupIP = func(ctx context.Context, host string) ([]net.IP, error) {
	return net.DefaultResolver.LookupIP(ctx, "ip", host)
}

func isBlockedIP(ip net.IP) bool {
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
	if cgnatCIDR != nil && cgnatCIDR.Contains(ip) {
		return true
	}
	return false
}

func isBlockedHostname(host string) bool {
	lower := strings.ToLower(strings.TrimSpace(host))
	if lower == "" || lower == "localhost" {
		return true
	}
	if ip := net.ParseIP(strings.Trim(lower, "[]")); ip != nil {
		return isBlockedIP(ip)
	}
	for _, suffix := range []string{".local", ".internal", ".invalid", ".test", ".localhost"} {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}

// isPrivateHost refuse bouclage, RFC1918, lien-local, CGNAT, ULA, donné brut ou résolu.
// La résolution DNS reste best-effort : échec → refus (fail-closed).
func isPrivateHost(host string) bool {
	lower := strings.ToLower(strings.TrimSpace(host))
	if isBlockedHostname(lower) {
		return true
	}
	if net.ParseIP(strings.Trim(lower, "[]")) != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ips, err := lookupIP(ctx, lower)
	if err != nil || len(ips) == 0 {
		return true
	}
	for _, ip := range ips {
		if isBlockedIP(ip) {
			return true
		}
	}
	return false
}
