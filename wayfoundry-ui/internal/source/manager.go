package source

import (
	"fmt"
	"sync"
)

const maxRecentSources = 10

// RecentSource remembers a previously opened source for one-click switching.
type RecentSource struct {
	Mode         string `json:"mode"`
	Name         string `json:"name"`
	Path         string `json:"path,omitempty"`
	DBPath       string `json:"db_path,omitempty"`
	ManifestPath string `json:"manifest_path,omitempty"`
}

// ManagerInfo extends Info with active run selection and recent sources.
type ManagerInfo struct {
	Info
	ActiveRunID   string         `json:"active_run_id,omitempty"`
	RecentSources []RecentSource `json:"recent_sources"`
}

// Manager coordinates thread-safe runtime switching between DataSource instances
// (embedded demo, JSON bundles, and live read-only WayFoundry SQLite databases).
type Manager struct {
	mu          sync.RWMutex
	active      DataSource
	activeRunID string
	recent      []RecentSource
}

// NewManager initializes a Manager with initial as the active DataSource.
func NewManager(initial DataSource) *Manager {
	m := &Manager{
		active: initial,
		recent: []RecentSource{},
	}
	info := initial.Info()
	if len(info.Runs) > 0 {
		m.activeRunID = info.Runs[0].RunID
	}
	m.recordRecentLocked(info)
	return m
}

// Info returns a snapshot of the active source, runs, and recent sources.
func (m *Manager) Info() ManagerInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.infoLocked()
}

func (m *Manager) infoLocked() ManagerInfo {
	info := m.active.Info()
	activeRun := m.activeRunID
	if len(info.Runs) > 0 {
		found := false
		for _, r := range info.Runs {
			if r.RunID == activeRun {
				found = true
				break
			}
		}
		if !found {
			activeRun = info.Runs[0].RunID
		}
	} else {
		activeRun = ""
	}
	rec := make([]RecentSource, len(m.recent))
	copy(rec, m.recent)
	return ManagerInfo{
		Info:          info,
		ActiveRunID:   activeRun,
		RecentSources: rec,
	}
}

// SwitchToDemo activates the built-in embedded demo bundle.
func (m *Manager) SwitchToDemo() (ManagerInfo, error) {
	next := NewDemoSource()
	return m.swap(next), nil
}

// SwitchToPath opens a WayFoundry SQLite directory/file or JSON bundle and
// makes it the active source, closing the previous source cleanly.
func (m *Manager) SwitchToPath(dirOrDB, manifestPath string) (ManagerInfo, error) {
	next, err := OpenPath(dirOrDB, manifestPath)
	if err != nil {
		return ManagerInfo{}, err
	}
	return m.swap(next), nil
}

// SwitchToBundle activates an already-validated in-memory or local BundleSource,
// closing the previous source cleanly.
func (m *Manager) SwitchToBundle(bundle *BundleSource) ManagerInfo {
	return m.swap(bundle)
}

// SelectRun sets the active run ID for the current source.
func (m *Manager) SelectRun(runID string) (ManagerInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	runs, err := m.active.ListRuns()
	if err != nil {
		return ManagerInfo{}, err
	}
	for _, r := range runs {
		if r.RunID == runID {
			m.activeRunID = runID
			return m.infoLocked(), nil
		}
	}
	return ManagerInfo{}, fmt.Errorf("%w: run %q", ErrNotFound, runID)
}

func (m *Manager) swap(next DataSource) ManagerInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	prev := m.active
	m.active = next
	info := next.Info()
	if len(info.Runs) > 0 {
		m.activeRunID = info.Runs[0].RunID
	} else {
		m.activeRunID = ""
	}
	m.recordRecentLocked(info)
	if prev != nil {
		_ = prev.Close()
	}
	return m.infoLocked()
}

func (m *Manager) recordRecentLocked(info Info) {
	if info.Mode == "demo" || info.Path == "" {
		return
	}
	entry := RecentSource{
		Mode:         info.Mode,
		Name:         info.Name,
		Path:         info.Path,
		DBPath:       info.DBPath,
		ManifestPath: info.ManifestPath,
	}
	filtered := make([]RecentSource, 0, len(m.recent)+1)
	filtered = append(filtered, entry)
	for _, existing := range m.recent {
		if existing.Mode == entry.Mode && existing.Path == entry.Path && existing.DBPath == entry.DBPath {
			continue
		}
		filtered = append(filtered, existing)
		if len(filtered) >= maxRecentSources {
			break
		}
	}
	m.recent = filtered
}

func (m *Manager) Manifest() ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.active.Manifest()
}

func (m *Manager) ListRuns() ([]RunSummary, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.active.ListRuns()
}

func (m *Manager) Events(runID string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if runID == "" {
		runID = m.activeRunID
	}
	return m.active.Events(runID)
}

func (m *Manager) RunProjection(runID string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if runID == "" {
		runID = m.activeRunID
	}
	return m.active.RunProjection(runID)
}

func (m *Manager) Approvals(runID string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if runID == "" {
		runID = m.activeRunID
	}
	return m.active.Approvals(runID)
}

func (m *Manager) Operations(runID string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if runID == "" {
		runID = m.activeRunID
	}
	return m.active.Operations(runID)
}

func (m *Manager) ToolOutcomes(runID string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if runID == "" {
		runID = m.activeRunID
	}
	return m.active.ToolOutcomes(runID)
}

func (m *Manager) Failure() ([]byte, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.active.Failure()
}

func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active != nil {
		return m.active.Close()
	}
	return nil
}
