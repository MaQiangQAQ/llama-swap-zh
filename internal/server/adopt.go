package server

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mostlygeek/llama-swap/internal/config"
	"github.com/mostlygeek/llama-swap/internal/process"
	"github.com/mostlygeek/llama-swap/internal/swaputil"
)

const (
	adoptProbeTimeout          = 2500 * time.Millisecond
	adoptProbeRetryDelay       = 250 * time.Millisecond
	adoptProbeMaxAttempts      = 2
	adoptSlowProbeWarn         = 1200 * time.Millisecond
	detachedDefaultTTL         = 60 * time.Second
	defaultAdoptReconcileEvery = 20 * time.Second
)

type detachedStateFile struct {
	Timestamp time.Time `json:"timestamp"`
	Models    []string  `json:"models"`
}

// WriteDetachedState persists the list of models that were ready right before
// ShutdownDetach so a freshly restarted llama-swap process can adopt them even
// if a lightweight local proxy wrapper (e.g. Caddy) exited during detach.
func WriteDetachedState(path string, models []string) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	if len(models) == 0 {
		_ = os.Remove(path)
		return nil
	}
	payload, err := json.Marshal(detachedStateFile{
		Timestamp: time.Now().UTC(),
		Models:    models,
	})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, payload, 0o600)
}

// ConsumeDetachedState reads and deletes the detached handoff file. Returns
// nil if the file is missing, unreadable, or older than maxAge.
func ConsumeDetachedState(path string, maxAge time.Duration) []string {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	raw, err := os.ReadFile(path)
	_ = os.Remove(path)
	if err != nil {
		return nil
	}
	var st detachedStateFile
	if err := json.Unmarshal(raw, &st); err != nil {
		return nil
	}
	if maxAge <= 0 {
		maxAge = detachedDefaultTTL
	}
	if st.Timestamp.IsZero() || time.Since(st.Timestamp) > maxAge {
		return nil
	}
	return st.Models
}

// RunningModelIDs returns a sorted slice of local model IDs currently in
// StateReady.
func (s *Server) RunningModelIDs() []string {
	if s.local == nil {
		return nil
	}
	running := s.local.RunningModels()
	ids := make([]string, 0, len(running))
	for id, st := range running {
		if st == process.StateReady {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

// StartAdoptReconciler launches a background loop tied to s.shutdownCtx that
// periodically re-probes stopped models and adopts any that are healthy
// externally (for example after a transient SSH tunnel drop, a wrapper exit,
// or an out-of-band manual start). It never touches or evicts already-running
// models.
func (s *Server) StartAdoptReconciler(interval time.Duration) {
	if s.local == nil || interval <= 0 {
		return
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-s.shutdownCtx.Done():
				return
			case <-ticker.C:
				if s.shuttingDown.Load() || s.pause.Paused() {
					continue
				}
				s.adoptRunningInternal(nil, true)
			}
		}
	}()
}

// AdoptRunning discovers already-healthy external local models (plus any
// recently detached hints from the previous Server instance), validates them
// against the active concurrency matrix, and brings each compatible model into
// StateReady in the background.
func (s *Server) AdoptRunning(hints []string) {
	s.adoptRunningInternal(hints, false)
}

func (s *Server) adoptRunningInternal(hints []string, periodic bool) {
	if s.local == nil || s.shuttingDown.Load() || s.pause.Paused() {
		return
	}
	if !s.adoptInFlight.CompareAndSwap(false, true) {
		return
	}

	// Snapshot currently active models so we never re-probe them and never
	// adopt a candidate that would evict an already-running model.
	activeMap := s.local.RunningModels()
	alreadyActive := make([]string, 0, len(activeMap))
	for id, st := range activeMap {
		if st != process.StateStopped && st != process.StateShutdown {
			alreadyActive = append(alreadyActive, id)
		}
	}
	sort.Strings(alreadyActive)

	hintSet := make(map[string]struct{}, len(hints))
	for _, id := range hints {
		if s.local.Handles(id) {
			if st, ok := activeMap[id]; !ok || st == process.StateStopped {
				hintSet[id] = struct{}{}
			}
		}
	}

	// Probe all currently-stopped configured local models concurrently.
	type probeRes struct {
		id      string
		healthy bool
	}
	modelIDs := make([]string, 0, len(s.cfg.Models))
	for id := range s.cfg.Models {
		if !s.local.Handles(id) {
			continue
		}
		if st, ok := activeMap[id]; ok && st != process.StateStopped {
			continue
		}
		modelIDs = append(modelIDs, id)
	}
	if len(modelIDs) == 0 {
		s.adoptInFlight.Store(false)
		return
	}
	sort.Strings(modelIDs)

	resCh := make(chan probeRes, len(modelIDs))
	client := &http.Client{Timeout: adoptProbeTimeout}
	var wg sync.WaitGroup
	for _, id := range modelIDs {
		mc := s.cfg.Models[id]
		if _, isHint := hintSet[id]; isHint {
			resCh <- probeRes{id: id, healthy: true}
			continue
		}
		probeURL := modelHealthURL(mc)
		if probeURL == "" {
			continue
		}
		wg.Add(1)
		go func(modelID, targetURL string) {
			defer wg.Done()
			if s.probeModelHealth(client, modelID, targetURL, periodic) {
				resCh <- probeRes{id: modelID, healthy: true}
			}
		}(id, probeURL)
	}
	go func() {
		wg.Wait()
		close(resCh)
	}()

	found := make(map[string]struct{})
	for r := range resCh {
		if r.healthy {
			found[r.id] = struct{}{}
		}
	}
	if len(found) == 0 {
		s.adoptInFlight.Store(false)
		return
	}

	// Order candidates deterministically: previously-detached hints first,
	// then freshly probed models alphabetically.
	candidates := make([]string, 0, len(found))
	for _, id := range hints {
		if _, ok := found[id]; ok {
			candidates = append(candidates, id)
			delete(found, id)
		}
	}
	rest := make([]string, 0, len(found))
	for id := range found {
		rest = append(rest, id)
	}
	sort.Strings(rest)
	candidates = append(candidates, rest...)

	adopted := s.filterAdoptMatrix(alreadyActive, candidates)
	if len(adopted) == 0 {
		s.adoptInFlight.Store(false)
		return
	}

	if periodic {
		s.logs.ProxyLogs.Infof("adopt-reconcile: discovered %d running model(s) not tracked by gateway: %s", len(adopted), strings.Join(adopted, ", "))
	} else {
		s.logs.ProxyLogs.Infof("adopt: adopting %d already-running model(s): %s", len(adopted), strings.Join(adopted, ", "))
	}

	go func() {
		defer s.adoptInFlight.Store(false)
		var adoptWG sync.WaitGroup
		for _, modelID := range adopted {
			adoptWG.Add(1)
			go func(id string) {
				defer adoptWG.Done()
				mc := s.cfg.Models[id]
				reqPath := strings.TrimSpace(mc.CheckEndpoint)
				if reqPath == "" || reqPath == "none" {
					reqPath = "/"
				}
				if !strings.HasPrefix(reqPath, "/") {
					reqPath = "/" + reqPath
				}
				req, err := http.NewRequestWithContext(s.shutdownCtx, http.MethodGet, reqPath, nil)
				if err != nil {
					return
				}
				req = req.WithContext(swaputil.SetContext(req.Context(), swaputil.ReqContextData{
					Model:    id,
					ModelID:  id,
					Metadata: make(map[string]string),
				}))
				dw := &discardResponseWriter{status: http.StatusOK}
				s.local.ServeHTTP(dw, req)
				if dw.status >= http.StatusBadRequest {
					s.logs.ProxyLogs.Warnf("adopt: model %s returned HTTP %d", id, dw.status)
				} else {
					s.logs.ProxyLogs.Infof("adopt: model %s is ready", id)
				}
			}(modelID)
		}
		adoptWG.Wait()
	}()
}

// probeModelHealth probes targetURL with up to adoptProbeMaxAttempts attempts.
// Fast errors (such as ECONNREFUSED / ECONNRESET on an idle port) return
// immediately without retrying; timeout errors are retried once and logged so
// slow tunnels or overloaded backends are visible instead of silently dropped.
func (s *Server) probeModelHealth(client *http.Client, modelID, targetURL string, periodic bool) bool {
	for attempt := 1; attempt <= adoptProbeMaxAttempts; attempt++ {
		if s.shutdownCtx.Err() != nil {
			return false
		}
		start := time.Now()
		ctx, cancel := context.WithTimeout(s.shutdownCtx, adoptProbeTimeout)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
		if err != nil {
			cancel()
			return false
		}
		resp, err := client.Do(req)
		elapsed := time.Since(start)
		cancel()
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				if elapsed >= adoptSlowProbeWarn {
					s.logs.ProxyLogs.Warnf("adopt: slow health probe for %s on %s (%s)", modelID, targetURL, elapsed.Round(time.Millisecond))
				}
				return true
			}
			return false
		}
		if !isProbeTimeout(err) {
			return false
		}
		if attempt < adoptProbeMaxAttempts {
			select {
			case <-s.shutdownCtx.Done():
				return false
			case <-time.After(adoptProbeRetryDelay):
			}
			continue
		}
		if !periodic {
			s.logs.ProxyLogs.Warnf("adopt: health probe timed out for %s on %s after %d attempts (%s): %v", modelID, targetURL, attempt, elapsed.Round(time.Millisecond), err)
		} else {
			s.logs.ProxyLogs.Debugf("adopt-reconcile: health probe timed out for %s on %s (%s)", modelID, targetURL, elapsed.Round(time.Millisecond))
		}
	}
	return false
}

func isProbeTimeout(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

// filterAdoptMatrix ensures adopted models never violate the active matrix
// constraints alongside alreadyActive models. If the combined set is valid,
// all candidates are kept; otherwise a greedy compatible subset is chosen and
// skipped conflicts are logged.
func (s *Server) filterAdoptMatrix(alreadyActive, candidates []string) []string {
	if s.cfg.Routing.Router.Use != "matrix" {
		return candidates
	}
	prog := s.cfg.Matrix.Program()
	if prog == nil {
		return candidates
	}
	combined := make([]string, 0, len(alreadyActive)+len(candidates))
	combined = append(combined, alreadyActive...)
	combined = append(combined, candidates...)
	if prog.CanContainAll(combined) {
		return candidates
	}
	base := append([]string(nil), alreadyActive...)
	kept := make([]string, 0, len(candidates))
	for _, id := range candidates {
		trial := append(append([]string(nil), base...), id)
		if prog.CanContainAll(trial) {
			base = trial
			kept = append(kept, id)
		} else {
			s.logs.ProxyLogs.Warnf("adopt: skipping %s because it conflicts with matrix rules alongside [%s]", id, strings.Join(base, ", "))
		}
	}
	return kept
}

func modelHealthURL(mc config.ModelConfig) string {
	ep := strings.TrimSpace(mc.CheckEndpoint)
	if ep == "" || ep == "none" || strings.TrimSpace(mc.Proxy) == "" {
		return ""
	}
	base, err := url.Parse(mc.Proxy)
	if err != nil {
		return ""
	}
	rel, err := url.Parse(ep)
	if err != nil {
		return ""
	}
	return base.ResolveReference(rel).String()
}
