package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mostlygeek/llama-swap/internal/config"
	"github.com/mostlygeek/llama-swap/internal/logmon"
	"github.com/mostlygeek/llama-swap/internal/store/sqlite"
)

func TestAdopt_SlowProbeAndPeriodicReconcile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX sh wrapper command")
	}
	// Upstream starts unhealthy, then turns healthy with a 700ms latency
	// (which previously failed under the hardcoded 500ms timeout).
	var ready atomic.Bool
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !ready.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		time.Sleep(700 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	cfgYaml := `
models:
  ext-slow:
    cmd: sh -c 'trap "exit 0" TERM INT; while true; do sleep 1; done'
    proxy: ` + upstream.URL + `
    checkEndpoint: /health
`
	cfg, err := config.LoadConfigFromReader(strings.NewReader(cfgYaml))
	if err != nil {
		t.Fatalf("LoadConfigFromReader: %v", err)
	}
	logs := logmon.NewGroup(io.Discard, false, false, false)
	st, err := sqlite.New("", "")
	if err != nil {
		t.Fatalf("sqlite.New: %v", err)
	}
	defer st.Close()
	srv, err := New(cfg, logs, nil, st, BuildInfo{}, nil, nil, nil, NewPauseState())
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Shutdown(3 * time.Second) }()

	// Initial adopt while upstream is 503 should find nothing.
	srv.AdoptRunning(nil)
	if ids := srv.RunningModelIDs(); len(ids) != 0 {
		t.Fatalf("expected 0 adopted models initially, got %v", ids)
	}

	// Start fast periodic reconciler and flip upstream healthy (with 700ms delay).
	srv.StartAdoptReconciler(150 * time.Millisecond)
	ready.Store(true)

	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		ids := srv.RunningModelIDs()
		if len(ids) == 1 && ids[0] == "ext-slow" {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("periodic reconciler did not adopt slow healthy model; running=%v", srv.RunningModelIDs())
}

func TestAdopt_FilterMatrixNeverEvictsAlreadyActive(t *testing.T) {
	cfgYaml := `
models:
  mA:
    cmd: echo a
    proxy: http://127.0.0.1:19991
    checkEndpoint: /health
  mB:
    cmd: echo b
    proxy: http://127.0.0.1:19992
    checkEndpoint: /health
  mC:
    cmd: echo c
    proxy: http://127.0.0.1:19993
    checkEndpoint: /health
routing:
  router:
    use: matrix
    settings:
      matrix:
        sets:
          s1: "(mA | mB) & mC"
`
	cfg, err := config.LoadConfigFromReader(strings.NewReader(cfgYaml))
	if err != nil {
		t.Fatalf("LoadConfigFromReader: %v", err)
	}
	logs := logmon.NewGroup(io.Discard, false, false, false)
	st, err := sqlite.New("", "")
	if err != nil {
		t.Fatalf("sqlite.New: %v", err)
	}
	defer st.Close()
	srv, err := New(cfg, logs, nil, st, BuildInfo{}, nil, nil, nil, NewPauseState())
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Shutdown(2 * time.Second) }()

	// mA is already active; mB conflicts with mA, mC is compatible with mA.
	got := srv.filterAdoptMatrix([]string{"mA"}, []string{"mB", "mC"})
	if len(got) != 1 || got[0] != "mC" {
		t.Fatalf("expected only [mC] to be adopted alongside active mA, got %v", got)
	}
}
