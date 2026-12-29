package publish

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"path"
	"strings"
)

const maxPublishDownloadBytes = 10 * 1024 * 1024

func downloadPublishImage(httpClient *http.Client, imageURL string, maxBytes int64) (data []byte, contentType string, filename string, err error) {
	u := strings.TrimSpace(imageURL)
	low := strings.ToLower(u)
	if !strings.HasPrefix(low, "http://") && !strings.HasPrefix(low, "https://") {
		return nil, "", "", fmt.Errorf("URL image invalide: %q", u)
	}
	// Ignore les vidéos directes (.mp4, .webm, .mov).
	extCheck := low
	if q := strings.IndexByte(extCheck, '?'); q >= 0 {
		extCheck = extCheck[:q]
	}
	switch strings.ToLower(path.Ext(extCheck)) {
	case ".mp4", ".webm", ".mov":
		return nil, "", "", fmt.Errorf("média vidéo non supporté sur ce canal: %s", path.Ext(extCheck))
	}

	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, "", "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; LAssezBot/1.0)")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", "", fmt.Errorf("téléchargement image HTTP %d", resp.StatusCode)
	}
	data, err = io.ReadAll(io.LimitReader(resp.Body, maxPublishDownloadBytes+1))
	if err != nil {
		return nil, "", "", err
	}
	if int64(len(data)) > maxPublishDownloadBytes {
		return nil, "", "", fmt.Errorf("image trop volumineuse (> 10 Mo)")
	}
	if len(data) == 0 {
		return nil, "", "", fmt.Errorf("image vide")
	}

	ct := strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0])
	if ct == "" || strings.EqualFold(ct, "application/octet-stream") {
		ct = http.DetectContentType(data)
	}
	ct = strings.ToLower(ct)
	if !strings.HasPrefix(ct, "image/") {
		return nil, "", "", fmt.Errorf("type MIME non-image: %s", ct)
	}

	if maxBytes > 0 && int64(len(data)) > maxBytes {
		shrunk, sErr := shrinkImageToJPEG(data, maxBytes)
		if sErr != nil {
			return nil, "", "", fmt.Errorf("image > %d octets (%d) et recompression impossible: %w", maxBytes, len(data), sErr)
		}
		return shrunk, "image/jpeg", "image.jpg", nil
	}

	return data, ct, filenameForMIME(ct), nil
}

func filenameForMIME(ct string) string {
	switch ct {
	case "image/png":
		return "image.png"
	case "image/webp":
		return "image.webp"
	case "image/gif":
		return "image.gif"
	default:
		return "image.jpg"
	}
}

func shrinkImageToJPEG(raw []byte, maxBytes int64) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	for _, q := range []int{82, 72, 60} {
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: q}); err == nil && int64(buf.Len()) <= maxBytes {
			return buf.Bytes(), nil
		}
	}
	// Si toujours trop gros, réduit la résolution par 2 (sous-échantillonnage simple) jusqu'à 2 passes.
	cur := img
	for pass := 0; pass < 2; pass++ {
		cur = downsampleHalf(cur)
		for _, q := range []int{80, 68} {
			var buf bytes.Buffer
			if err := jpeg.Encode(&buf, cur, &jpeg.Options{Quality: q}); err == nil && int64(buf.Len()) <= maxBytes {
				return buf.Bytes(), nil
			}
		}
	}
	return nil, fmt.Errorf("impossible de descendre sous %d octets", maxBytes)
}

func downsampleHalf(src image.Image) image.Image {
	b := src.Bounds()
	w := b.Dx() / 2
	h := b.Dy() / 2
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, y, src.At(b.Min.X+x*2, b.Min.Y+y*2))
		}
	}
	return dst
}
