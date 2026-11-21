package trailers

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/plu-nz/app.lounge/internal/stremio"
)

func TestResolveDirectWithoutDownloader(t *testing.T) {
	r := Resolver{run: func(context.Context, string) ([]byte, error) {
		t.Fatal("direct stream should not invoke the downloader")
		return nil, nil
	}}
	meta := stremio.Meta{TrailerStreams: []stremio.TrailerStream{
		{YouTubeID: "abcdefghijk"}, {URL: "file:///tmp/video"}, {URL: "https://example.test/trailer.mp4"},
	}}
	if got := r.Resolve(context.Background(), meta); got != "https://example.test/trailer.mp4" {
		t.Fatalf("unexpected direct trailer %q", got)
	}
}

func TestResolveYouTubeFallbackAndExpiry(t *testing.T) {
	var calls []string
	r := Resolver{run: func(ctx context.Context, id string) ([]byte, error) {
		calls = append(calls, id)
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("missing deadline")
		}
		if id == "abcdefghijk" {
			return nil, errors.New("video unavailable")
		}
		return []byte("https://example.test/trailer.mp4\n"), nil
	}}
	meta := stremio.Meta{
		MetaPreview:    stremio.MetaPreview{ID: "tt123", Type: "movie"},
		TrailerStreams: []stremio.TrailerStream{{YouTubeID: "abcdefghijk"}},
		Trailers:       []any{map[string]any{"source": "01234567890"}},
	}
	for range 2 {
		if got := r.Resolve(context.Background(), meta); got == "" {
			t.Fatal("no fallback trailer")
		}
	}
	if len(calls) != 3 || calls[1] != "01234567890" {
		t.Fatalf("unexpected calls %v", calls)
	}
	r.cache["movie:tt123:01234567890"] = cachedURL{"https://example.test/expired", time.Now().Add(-time.Second)}
	if got := r.Resolve(context.Background(), meta); got != "https://example.test/trailer.mp4" || len(calls) != 5 {
		t.Fatalf("expired result %q, calls %v", got, calls)
	}
}
