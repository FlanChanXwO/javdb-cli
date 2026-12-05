package web

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/FlanChanXwO/javdb-cli/internal/common/proxyutil"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/media"
)

// The browser cannot reach JavDB's image CDN directly in some networks (proxy
// or certificate issues), even though the Go client can via the system proxy.
// This handler fetches images server-side and streams them to the browser, so
// every cover/thumbnail rendered by the UI works reliably.

// newImageClient builds the fetcher used by the image proxy. It reuses the
// proxy the session already resolved (flag, environment or config.toml): a
// default transport would only read environment variables, so a proxy set in
// the config file would make search work while every cover failed.
func newImageClient(proxy string) *http.Client {
	client := &http.Client{
		Timeout: 20 * time.Second,
		// Re-check every redirect hop against the allow-list. Without this an
		// allowlisted host could redirect the proxy to a disallowed or internal
		// address and the follow-up request would be made on its behalf.
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			if !imageHostAllowed(req.URL.String()) {
				return fmt.Errorf("redirect to disallowed host %q", req.URL.Hostname())
			}
			return nil
		},
	}
	if strings.TrimSpace(proxy) == "" {
		return client
	}
	transport, err := proxyutil.Transport(proxy)
	if err != nil || transport == nil {
		// The session already validated the proxy, so this is unexpected; fall
		// back to the default transport rather than breaking the whole UI.
		return client
	}
	client.Transport = transport
	return client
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

// imageCacheMaxEntries bounds the in-memory image cache. Browsing a large
// library touches hundreds of distinct URLs, so without a cap the process would
// keep every decoded image until it runs out of memory.
const imageCacheMaxEntries = 400

// imageMaxBytes caps one upstream image. Covers are far smaller; the cap only
// exists so a hostile or broken CDN response cannot exhaust memory.
const imageMaxBytes = int64(8 << 20)

func imageCacheGet(key string) (*cachedImage, bool) {
	imageCacheMu.RLock()
	img, ok := imageCache[key]
	imageCacheMu.RUnlock()
	if !ok || time.Since(img.at) >= time.Hour {
		return nil, false
	}
	return img, true
}

func imageCachePut(key string, img *cachedImage) {
	imageCacheMu.Lock()
	if _, exists := imageCache[key]; !exists && len(imageCache) >= imageCacheMaxEntries {
		// Evict the least recently fetched entry; exact LRU is unnecessary for
		// immutable covers.
		var oldestKey string
		var oldest time.Time
		for k, v := range imageCache {
			if oldestKey == "" || v.at.Before(oldest) {
				oldestKey, oldest = k, v.at
			}
		}
		if oldestKey != "" {
			delete(imageCache, oldestKey)
		}
	}
	imageCache[key] = img
	imageCacheMu.Unlock()
}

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
	if cached, ok := imageCacheGet(target); ok {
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
	resp, err := s.imageClient.Do(req)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		writeError(w, http.StatusBadGateway, "upstream image status "+strconv.Itoa(resp.StatusCode))
		return
	}
	// Read at most one byte past the cap: a LimitReader alone would silently
	// truncate an oversized payload, and the truncated bytes would still pass
	// the magic-number check and get cached as a broken image.
	raw, err := io.ReadAll(io.LimitReader(resp.Body, imageMaxBytes+1))
	if err != nil {
		writeAPIError(w, err)
		return
	}
	if int64(len(raw)) > imageMaxBytes {
		writeError(w, http.StatusBadGateway, "upstream image exceeds the size limit")
		return
	}
	// The CDN obfuscates images with a leading XOR key byte. Decode it before
	// serving, otherwise the browser shows a broken image.
	data, ct := decodeCdnImage(raw)
	if data == nil {
		writeError(w, http.StatusBadGateway, "upstream response is not a recognized image")
		return
	}

	imageCachePut(target, &cachedImage{data: data, contentType: ct, at: time.Now()})

	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Write(data)
}
