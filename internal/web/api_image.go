package web

import (
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/media"
)

// The browser cannot reach JavDB's image CDN directly in some networks (proxy
// or certificate issues), even though the Go client can via the system proxy.
// This handler fetches images server-side and streams them to the browser, so
// every cover/thumbnail rendered by the UI works reliably.

var imageProxyClient = &http.Client{
	Timeout: 20 * time.Second,
}

// Only JavDB's image hosts are allowed, to avoid turning this into an open
// proxy. Matching is done on the host suffix.
var imageAllowedSuffixes = []string{
	"mllsh.com",
	"javdb.com",
	"javdb.cool",
	"javdb.se",
	"javdb.su",
	"javdb.icu",
	"javdb.li",
}

type cachedImage struct {
	data        []byte
	contentType string
	at          time.Time
}

var (
	imageCacheMu sync.RWMutex
	imageCache   = map[string]*cachedImage{}
)

func imageHostAllowed(rawurl string) bool {
	u, err := url.Parse(rawurl)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	for _, suffix := range imageAllowedSuffixes {
		if host == suffix || strings.HasSuffix(host, "."+suffix) {
			return true
		}
	}
	return false
}

// decodeCdnImage reverses JavDB's image obfuscation. The CDN returns bytes
// whose FIRST byte is an XOR key; every remaining byte must be XORed with it
// to recover the real image. This mirrors media.decodeImagePayload so the
// browser receives a valid image instead of the scrambled payload.
func decodeCdnImage(raw []byte) ([]byte, string) {
	if format, ok := media.ImagePayloadFormat(raw); ok {
		return raw, mimeForFormat(format)
	}
	if len(raw) < 2 {
		return nil, ""
	}
	key := raw[0]
	decoded := make([]byte, len(raw)-1)
	for i := range decoded {
		decoded[i] = raw[i+1] ^ key
	}
	if format, ok := media.ImagePayloadFormat(decoded); ok {
		return decoded, mimeForFormat(format)
	}
	return nil, ""
}

func mimeForFormat(format string) string {
	switch format {
	case "png":
		return "image/png"
	case "gif":
		return "image/gif"
	case "webp":
		return "image/webp"
	case "avif":
		return "image/avif"
	case "heic":
		return "image/heic"
	default:
		return "image/jpeg"
	}
}

func (s *Server) handleImage(w http.ResponseWriter, r *http.Request) {
	target := r.URL.Query().Get("url")
	if target == "" {
		writeError(w, http.StatusBadRequest, "url is required")
		return
	}
	if !imageHostAllowed(target) {
		writeError(w, http.StatusBadRequest, "image host is not allowed")
		return
	}

	// Serve from the in-memory cache when possible (images are immutable).
	imageCacheMu.RLock()
	cached, ok := imageCache[target]
	imageCacheMu.RUnlock()
	if ok && time.Since(cached.at) < 24*time.Hour {
		w.Header().Set("Content-Type", cached.contentType)
		// Short browser cache: if decoding logic changes, stale broken images
		// won't linger for a full day. The in-memory cache still saves upstream hits.
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.Write(cached.data)
		return
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target, nil)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.Header.Set("Referer", "https://javdb.com/")
	resp, err := imageProxyClient.Do(req)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		writeError(w, http.StatusBadGateway, "upstream image status "+strconv.Itoa(resp.StatusCode))
		return
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20)) // cap at 8 MB
	if err != nil {
		writeAPIError(w, err)
		return
	}
	// The CDN obfuscates images with a leading XOR key byte. Decode it before
	// serving, otherwise the browser shows a broken image.
	data, ct := decodeCdnImage(raw)
	if data == nil {
		writeError(w, http.StatusBadGateway, "upstream response is not a recognized image")
		return
	}

	imageCacheMu.Lock()
	imageCache[target] = &cachedImage{data: data, contentType: ct, at: time.Now()}
	imageCacheMu.Unlock()

	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Write(data)
}
