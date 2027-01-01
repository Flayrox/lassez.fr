package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func resolveMediaBankServeDir() string {
	if p := strings.TrimSpace(os.Getenv("MEDIA_BANK_DIR")); p != "" {
		return p
	}
	if st, err := os.Stat("/var/www/lassez-v2/data/media-bank"); err == nil && st.IsDir() {
		return "/var/www/lassez-v2/data/media-bank"
	}
	return filepath.Join(".", "data", "media-bank")
}

// serveMediaBankFile sert en lecture seule les images locales sauvegardées depuis Discord.
func (srv *Server) serveMediaBankFile(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PathValue("file"))
	if name == "" || strings.Contains(name, "/") || strings.Contains(name, `\`) || strings.Contains(name, "..") {
		http.NotFound(w, r)
		return
	}
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".mp4", ".webm":
	default:
		http.NotFound(w, r)
		return
	}
	full := filepath.Join(resolveMediaBankServeDir(), filepath.Base(name))
	st, err := os.Stat(full)
	if err != nil || st.IsDir() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=604800")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
	http.ServeFile(w, r, full)
}
