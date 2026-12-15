package process

import (
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mostlygeek/llama-swap/internal/config"
	"github.com/mostlygeek/llama-swap/internal/logmon"
)

// TestProcessCommand_ReattachWhenUpstreamStaysHealthy verifies that when a
// wrapper exits unexpectedly (simulating an SSH/curl monitor glitch) while the
// external upstream HTTP server remains healthy, ProcessCommand reattaches a
// new wrapper instead of falsely transitioning to StateStopped.
func TestProcessCommand_ReattachWhenUpstreamStaysHealthy(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX sh wrapper command")
	}
	var hits atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer upstream.Close()

	cfg := config.ModelConfig{
		Cmd:           "sh -c 'sleep 1; exit 1'",
		Proxy:         upstream.URL,
		CheckEndpoint: "/health",
		Timeouts: config.TimeoutsConfig{
			Connect: 5,
		},
	}
	p, err := New(t.Context(), "test-reattach", cfg, logmon.New(), logmon.New())
	if err != nil {
		t.Fatalf("process.New: %v", err)
	}
	defer p.Stop(2 * time.Second)

	if err := p.EnsureReady(t.Context(), 5*time.Second); err != nil {
		t.Fatalf("initial EnsureReady failed: %v", err)
	}
	if p.State() != StateReady {
		t.Fatalf("expected StateReady, got %s", p.State())
	}

	// Wait past the first wrapper's 1s exit; upstream is still 200 OK so the
	// process should stay Ready via reattach rather than dropping to Stopped.
	time.Sleep(1600 * time.Millisecond)
	if p.State() != StateReady {
		t.Fatalf("expected StateReady after wrapper exit with live upstream, got %s", p.State())
	}

	// Now shut down the real upstream and verify it genuinely transitions to
	// StateStopped after the next wrapper exit.
	upstream.Close()
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		if p.State() == StateStopped {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("expected StateStopped after real upstream died, still %s", p.State())
}
