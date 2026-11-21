package trailers

import (
	"context"
	"testing"

	"github.com/plu-nz/app.lounge/internal/stremio"
)

type fakePlayer struct{ loaded, stopped int }

func (p *fakePlayer) Command(...string) error             { p.stopped++; return nil }
func (p *fakePlayer) LoadPreview(string, int, bool) error { p.loaded++; return nil }

func TestMainPlaybackCancelsPendingPreview(t *testing.T) {
	started, done := make(chan struct{}), make(chan struct{})
	preview := Preview{resolver: Resolver{run: func(ctx context.Context, _ string) ([]byte, error) {
		close(started)
		<-ctx.Done()
		return []byte("https://example.test/trailer.mp4"), nil
	}}}
	mp := &fakePlayer{}
	go func() {
		defer close(done)
		preview.Start(mp, 1, stremio.Meta{Trailers: []any{"abcdefghijk"}}, false)
	}()
	<-started
	preview.BeginMain(mp)
	<-done
	if mp.loaded != 0 || mp.stopped != 0 {
		t.Fatalf("pending preview touched mpv: %+v", mp)
	}
	preview.Stop(mp, 2)
	preview.EndMain()
	meta := stremio.Meta{TrailerStreams: []stremio.TrailerStream{{URL: "https://example.test/trailer.mp4"}}}
	preview.Start(mp, 2, meta, false)
	if mp.loaded != 0 {
		t.Fatal("stale preview started")
	}
	preview.Start(mp, 3, meta, false)
	preview.BeginMain(mp)
	if mp.loaded != 1 || mp.stopped != 1 {
		t.Fatalf("main playback did not stop preview: %+v", mp)
	}
}
