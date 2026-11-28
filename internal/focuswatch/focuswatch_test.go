package focuswatch

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const ownPID = 4242

// fakeHyprland serves the request socket with a fixed window list and sends
// events through the event socket.
type fakeHyprland struct {
	dir    string
	events chan string
}

func newFake(t *testing.T, active int) *fakeHyprland {
	t.Helper()
	// Unix socket paths are short; t.TempDir can exceed the limit.
	dir, err := os.MkdirTemp("", "fw")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	f := &fakeHyprland{dir: dir, events: make(chan string, 16)}
	clients := fmt.Sprintf(`[{"address":"0xa1","pid":%d},{"address":"0xb2","pid":7}]`, ownPID)
	activeWindow := fmt.Sprintf(`{"address":"0xa1","pid":%d}`, active)

	requests, err := net.Listen("unix", filepath.Join(dir, ".socket.sock"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { requests.Close() })
	go func() {
		for {
			conn, err := requests.Accept()
			if err != nil {
				return
			}
			buf := make([]byte, 64)
			n, _ := conn.Read(buf)
			switch string(buf[:n]) {
			case "j/clients":
				io.WriteString(conn, clients)
			case "j/activewindow":
				io.WriteString(conn, activeWindow)
			}
			conn.Close()
		}
	}()

	events, err := net.Listen("unix", filepath.Join(dir, ".socket2.sock"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { events.Close() })
	go func() {
		conn, err := events.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		for e := range f.events {
			io.WriteString(conn, e+"\n")
		}
	}()
	return f
}

func watch(t *testing.T, f *fakeHyprland) <-chan struct{} {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	left := make(chan struct{}, 16)
	go New(f.dir, ownPID).Watch(ctx, func() { left <- struct{}{} })
	return left
}

func expect(t *testing.T, left <-chan struct{}, want int) {
	t.Helper()
	got := 0
	timeout := time.After(300 * time.Millisecond)
	for {
		select {
		case <-left:
			got++
		case <-timeout:
			if got != want {
				t.Fatalf("left called %d times, want %d", got, want)
			}
			return
		}
	}
}

func TestLeavesWhenAnotherWindowTakesFocus(t *testing.T) {
	f := newFake(t, ownPID)
	left := watch(t, f)
	f.events <- "openlayer>>nexus"
	f.events <- "activewindowv2>>b2"
	expect(t, left, 1)
}

func TestOverlayDoesNotCount(t *testing.T) {
	// A layer-shell overlay sends no active window change, and closing it
	// gives the focus back to the same window.
	f := newFake(t, ownPID)
	left := watch(t, f)
	f.events <- "openlayer>>nexus"
	f.events <- "closelayer>>nexus"
	f.events <- "activewindowv2>>a1"
	expect(t, left, 0)
}

func TestLeavesWhenNoWindowIsActive(t *testing.T) {
	f := newFake(t, ownPID)
	left := watch(t, f)
	f.events <- "activewindowv2>>"
	expect(t, left, 1)
}

func TestOnlyLeavingCounts(t *testing.T) {
	// Starts unfocused: moving between other windows is not leaving, and
	// the first leave comes after Lounge was focused.
	f := newFake(t, 7)
	left := watch(t, f)
	f.events <- "activewindowv2>>b2"
	f.events <- "activewindowv2>>a1"
	f.events <- "activewindowv2>>b2"
	f.events <- "activewindowv2>>"
	expect(t, left, 1)
}
