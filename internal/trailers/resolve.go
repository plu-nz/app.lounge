// Package trailers selects and resolves Stremio trailer streams.
package trailers

import (
	"context"
	"net/url"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/plu-nz/app.lounge/internal/stremio"
)

var youtubeID = regexp.MustCompile(`^[a-zA-Z0-9_-]{11}$`)

type cachedURL struct {
	url     string
	expires time.Time
}

type Resolver struct {
	mu    sync.Mutex
	cache map[string]cachedURL
	run   func(context.Context, string) ([]byte, error)
}

func webURL(value string) bool {
	u, err := url.Parse(value)
	return err == nil && u.Hostname() != "" && (u.Scheme == "https" || u.Scheme == "http")
}

func downloadURL(ctx context.Context, id string) ([]byte, error) {
	return exec.CommandContext(ctx, "yt-dlp", "--ignore-config", "--no-playlist",
		"--socket-timeout", "3", "--retries", "0", "--extractor-retries", "0",
		"-f", "best[height<=1080][protocol=https]", "--get-url",
		"https://www.youtube.com/watch?v="+id).Output()
}

// Resolve prefers direct streams and caches successful YouTube resolutions briefly.
func (r *Resolver) Resolve(ctx context.Context, meta stremio.Meta) string {
	var ids []string
	for _, stream := range meta.TrailerStreams {
		if webURL(stream.URL) {
			return stream.URL
		}
		ids = append(ids, stream.YouTubeID)
	}
	for _, trailer := range meta.Trailers {
		switch item := trailer.(type) {
		case string:
			ids = append(ids, item)
		case map[string]any:
			if id, ok := item["source"].(string); ok {
				ids = append(ids, id)
			}
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	run := r.run
	if run == nil {
		run = downloadURL
	}
	seen := make(map[string]bool)
	for _, id := range ids {
		if ctx.Err() != nil {
			break
		}
		if !youtubeID.MatchString(id) || seen[id] {
			continue
		}
		seen[id] = true
		key := meta.Type + ":" + meta.ID + ":" + id
		r.mu.Lock()
		cached := r.cache[key]
		r.mu.Unlock()
		if time.Now().Before(cached.expires) {
			return cached.url
		}
		out, err := run(ctx, id)
		resolved := strings.TrimSpace(string(out))
		if err != nil || !webURL(resolved) || ctx.Err() != nil {
			continue
		}
		r.mu.Lock()
		if r.cache == nil {
			r.cache = make(map[string]cachedURL)
		}
		now := time.Now()
		for k, v := range r.cache {
			if !now.Before(v.expires) {
				delete(r.cache, k)
			}
		}
		r.cache[key] = cachedURL{resolved, now.Add(5 * time.Minute)}
		r.mu.Unlock()
		return resolved
	}
	return ""
}
