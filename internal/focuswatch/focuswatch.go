// Package focuswatch tells when another window takes the focus from this
// process on Hyprland.
//
// It follows the compositor's active window rather than the GTK window's
// focus. A layer-shell overlay that borrows the keyboard, such as the Nexus
// panel or a launcher, does not change Hyprland's active window, so it does
// not count as leaving.
package focuswatch

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Hyprland watches the active window through Hyprland's sockets.
type Hyprland struct {
	dir string
	pid int
	// Retry is the wait before reconnecting after the event socket closes.
	Retry time.Duration
}

// Detect returns a watcher for the windows of process pid when Lounge runs
// under Hyprland, and false otherwise.
func Detect(pid int) (*Hyprland, bool) {
	sig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	runtime := os.Getenv("XDG_RUNTIME_DIR")
	if sig == "" || runtime == "" {
		return nil, false
	}
	dir := filepath.Join(runtime, "hypr", sig)
	if _, err := os.Stat(filepath.Join(dir, ".socket2.sock")); err != nil {
		return nil, false
	}
	return New(dir, pid), true
}

// New returns a watcher that uses the sockets in dir.
func New(dir string, pid int) *Hyprland {
	return &Hyprland{dir: dir, pid: pid, Retry: 2 * time.Second}
}

// Watch calls left each time the active window changes from one of the
// process's windows to another window, or to none. It runs until ctx ends
// and reconnects when Hyprland's event socket closes.
func (h *Hyprland) Watch(ctx context.Context, left func()) {
	for ctx.Err() == nil {
		err := h.watch(ctx, left)
		if ctx.Err() != nil {
			return
		}
		log.Printf("focus watch: %v", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(h.Retry):
		}
	}
}

func (h *Hyprland) watch(ctx context.Context, left func()) error {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", filepath.Join(h.dir, ".socket2.sock"))
	if err != nil {
		return err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()

	focused := false
	if w, err := h.request("j/activewindow"); err == nil {
		var active window
		focused = json.Unmarshal(w, &active) == nil && active.PID == h.pid
	}
	lines := bufio.NewScanner(conn)
	for lines.Scan() {
		address, ok := strings.CutPrefix(lines.Text(), "activewindowv2>>")
		if !ok {
			continue
		}
		now := address != "" && h.owns("0x"+address)
		if focused && !now {
			left()
		}
		focused = now
	}
	if err := lines.Err(); err != nil {
		return err
	}
	return io.EOF
}

type window struct {
	Address string `json:"address"`
	PID     int    `json:"pid"`
}

// owns reports whether the window at address belongs to the process.
func (h *Hyprland) owns(address string) bool {
	out, err := h.request("j/clients")
	if err != nil {
		log.Printf("focus watch: %v", err)
		return false
	}
	var clients []window
	if err := json.Unmarshal(out, &clients); err != nil {
		return false
	}
	for _, c := range clients {
		if c.Address == address {
			return c.PID == h.pid
		}
	}
	return false
}

// request sends one command to Hyprland's request socket and returns the
// reply.
func (h *Hyprland) request(command string) ([]byte, error) {
	conn, err := net.DialTimeout("unix", filepath.Join(h.dir, ".socket.sock"), time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.WriteString(conn, command); err != nil {
		return nil, err
	}
	out, err := io.ReadAll(conn)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return out, nil
}
