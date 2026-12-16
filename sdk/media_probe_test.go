package javdb

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	sdkdevice "github.com/FlanChanXwO/javdb-cli/sdk/device"
	sdkmedia "github.com/FlanChanXwO/javdb-cli/sdk/media"
)

func probePNGFixture(t *testing.T, width, height int) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatalf("encode PNG fixture: %v", err)
	}
	return out.Bytes()
}

// TestMediaProbePreservesOrderDeduplicatesAndUsesBestEffort covers the SDK probe contract:
// input order, Type+URL deduplication, successful metadata, HTTP errors, transport timeouts,
// and unsupported types, with overall best-effort success.
func TestMediaProbePreservesOrderDeduplicatesAndUsesBestEffort(t *testing.T) {
	payload := probePNGFixture(t, 31, 17)
	// slowRelease lets the blocked /slow.png handler exit before closing the server,
	// avoiding an indefinite httptest.Server.Close wait.
	slowRelease := make(chan struct{})
	var (
		mu       sync.Mutex
		requests = map[string]int{}
	)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		mu.Lock()
		requests[request.URL.Path]++
		mu.Unlock()
		switch request.URL.Path {
		case "/good.png":
			_, _ = writer.Write(payload)
		case "/bad.png":
			http.Error(writer, "broken", http.StatusBadGateway)
		case "/slow.png":
			// Flush headers before blocking beyond the client timeout.
			writer.WriteHeader(http.StatusOK)
			if flusher, ok := writer.(http.Flusher); ok {
				flusher.Flush()
			}
			<-slowRelease
		default:
			http.NotFound(writer, request)
		}
	}))
	// Release the blocked handler before closing the server; one defer fixes the order.
	defer func() {
		close(slowRelease)
		server.Close()
	}()

	// Transport timeouts are rounded to seconds and require at least one second.
	client, err := New(WithHost(server.URL), WithDeviceCredentials(sdkdevice.Credentials{DeviceID: "fixture-device", DeviceSecret: "fixture-device-secret"}), WithTimeout(1*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	assets := []sdkmedia.Asset{
		{Type: "image", URL: server.URL + "/good.png"},
		{Type: "image", URL: server.URL + "/bad.png"},
		{Type: "image", URL: server.URL + "/slow.png"},
		{Type: "image", URL: server.URL + "/good.png"},
		{Type: "video", URL: server.URL + "/good.png"},
		{Type: "audio", URL: server.URL + "/good.png"},
	}
	// Negative concurrency is rejected before sending requests.
	if _, err := client.ProbeAssets(context.Background(), assets, sdkmedia.ProbeOptions{Concurrency: -1}); err == nil {
		t.Fatal("ProbeAssets() accepted negative concurrency")
	}
	infos, err := client.ProbeAssets(context.Background(), assets, sdkmedia.ProbeOptions{Concurrency: 2})
	if err != nil {
		t.Fatalf("ProbeAssets() error = %v", err)
	}
	if len(infos) != len(assets) {
		t.Fatalf("infos length = %d, want %d", len(infos), len(assets))
	}
	for index := range assets {
		if !reflect.DeepEqual(infos[index].Asset, assets[index]) {
			t.Fatalf("infos[%d].Asset = %+v, want %+v", index, infos[index].Asset, assets[index])
		}
	}
	wantImage := sdkmedia.Metadata{Width: 31, Height: 17}
	if infos[0].Metadata != wantImage || infos[3].Metadata != wantImage {
		t.Fatalf("deduplicated image metadata = %+v / %+v, want %+v", infos[0].Metadata, infos[3].Metadata, wantImage)
	}
	// HTTP failures, transport timeouts and unsupported types leave only metadata absent.
	for _, index := range []int{1, 2, 4, 5} {
		if infos[index].Metadata != (sdkmedia.Metadata{}) {
			t.Fatalf("infos[%d].Metadata = %+v, want zero value", index, infos[index].Metadata)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if requests["/good.png"] != 2 {
		t.Fatalf("good URL requests = %d, want 2 (one image + one video)", requests["/good.png"])
	}
	if requests["/bad.png"] != 1 {
		t.Fatalf("bad URL requests = %d, want 1", requests["/bad.png"])
	}
	if requests["/slow.png"] != 1 {
		t.Fatalf("slow URL requests = %d, want 1", requests["/slow.png"])
	}
}

// TestMediaProbeUsesBoundedWorkerPool checks that concurrency bounds in-flight requests
// and that each unique asset produces exactly one request.
func TestMediaProbeUsesBoundedWorkerPool(t *testing.T) {
	const (
		assetCount  = 16
		concurrency = 3
	)
	payload := probePNGFixture(t, 11, 7)
	started := make(chan struct{}, concurrency)
	release := make(chan struct{})
	var active, maxActive, requestCount atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		current := active.Add(1)
		defer active.Add(-1)
		requestCount.Add(1)
		updateAtomicMax(&maxActive, current)
		select {
		case started <- struct{}{}:
		default:
		}
		<-release
		_, _ = writer.Write(payload)
	}))
	defer server.Close()

	client, err := New(WithHost(server.URL), WithDeviceCredentials(sdkdevice.Credentials{DeviceID: "fixture-device", DeviceSecret: "fixture-device-secret"}))
	if err != nil {
		t.Fatal(err)
	}
	assets := make([]sdkmedia.Asset, assetCount)
	for index := range assets {
		assets[index] = sdkmedia.Asset{Type: "image", URL: server.URL + "/image/" + strconv.Itoa(index)}
	}
	type probeResult struct {
		infos []sdkmedia.AssetWithMetadata
		err   error
	}
	result := make(chan probeResult, 1)
	go func() {
		infos, err := client.ProbeAssets(context.Background(), assets, sdkmedia.ProbeOptions{Concurrency: concurrency})
		result <- probeResult{infos: infos, err: err}
	}()
	for range concurrency {
		<-started
	}
	close(release)
	got := <-result
	if got.err != nil {
		t.Fatalf("ProbeAssets() error = %v", got.err)
	}
	if len(got.infos) != assetCount {
		t.Fatalf("infos length = %d, want %d", len(got.infos), assetCount)
	}
	if gotMax := maxActive.Load(); gotMax > concurrency {
		t.Fatalf("max active requests = %d, want <= %d", gotMax, concurrency)
	}
	if gotRequests := requestCount.Load(); gotRequests != assetCount {
		t.Fatalf("requests = %d, want %d", gotRequests, assetCount)
	}
}

func TestMediaProbeReturnsContextCancellation(t *testing.T) {
	started := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		started <- struct{}{}
		<-request.Context().Done()
	}))
	defer server.Close()
	client, err := New(WithHost(server.URL), WithDeviceCredentials(sdkdevice.Credentials{DeviceID: "fixture-device", DeviceSecret: "fixture-device-secret"}))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() {
		_, err := client.ProbeAssets(ctx, []sdkmedia.Asset{{Type: "image", URL: server.URL + "/blocked.png"}}, sdkmedia.ProbeOptions{})
		result <- err
	}()
	<-started
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("ProbeAssets() error = %v, want context.Canceled", err)
	}
}

// updateAtomicMax uses CAS to share a peak counter across concurrency and stress tests.
func updateAtomicMax(target *atomic.Int64, value int64) {
	for {
		current := target.Load()
		if value <= current || target.CompareAndSwap(current, value) {
			return
		}
	}
}
