package trailers

import (
	"context"
	"sync"

	"github.com/plu-nz/app.lounge/internal/stremio"
)

type Player interface {
	Command(...string) error
	LoadPreview(string, int, bool) error
}

// Preview coordinates cancellation and exclusive use of the shared player.
type Preview struct {
	mu       sync.Mutex
	resolver Resolver
	serial   int
	cancel   context.CancelFunc
	playing  bool
	main     bool
}

func (p *Preview) Start(mp Player, serial int, meta stremio.Meta, sound bool) {
	p.mu.Lock()
	if serial <= p.serial || p.main {
		p.mu.Unlock()
		return
	}
	p.stop(mp)
	p.serial = serial
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	p.mu.Unlock()
	defer cancel()

	url := p.resolver.Resolve(ctx, meta)
	p.mu.Lock()
	defer p.mu.Unlock()
	if url == "" || ctx.Err() != nil || p.main || p.serial != serial {
		return
	}
	p.playing = mp.LoadPreview(url, serial, sound) == nil
}

func (p *Preview) Stop(mp Player, serial int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if serial < p.serial {
		return
	}
	p.serial = serial
	p.stop(mp)
}

func (p *Preview) BeginMain(mp Player) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.main = true
	p.stop(mp)
}

func (p *Preview) EndMain() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.main = false
}

func (p *Preview) stop(mp Player) {
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
	if p.playing {
		_ = mp.Command("stop")
		p.playing = false
	}
}
