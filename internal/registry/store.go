package registry

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ── Store ─────────────────────────────────────────────────────────────────────

// Store is the global Frank state, persisted at ~/.frank/registry.json.
type Store struct {
	Projects          map[string]*Project `json:"projects"`
	ParkedPaths       []string            `json:"parked_paths"`
	PHPVersions       []string            `json:"php_versions"`
	InstalledServices []string            `json:"installed_services"`
	FrankBinPath      string              `json:"frank_bin_path"`
	LastUpdated       time.Time           `json:"last_updated"`

	mu   sync.Mutex
	path string
}

// ── Project ───────────────────────────────────────────────────────────────────

// Project tracks a single Frank-managed project.
type Project struct {
	Name      string               `json:"name"`
	Path      string               `json:"path"`
	ActiveEnv string               `json:"active_env"`
	PHP       string               `json:"php"`
	Instances map[string]*Instance `json:"instances"`
	LinkedAt  time.Time            `json:"linked_at"`
}

// ── Instance ──────────────────────────────────────────────────────────────────

// Instance tracks a running (or previously-run) FrankenPHP process for one environment.
type Instance struct {
	Env       string    `json:"env"`
	PID       int       `json:"pid"`
	Port      int       `json:"port"`
	AdminPort int       `json:"admin_port"`
	Status    string    `json:"status"` // "running" | "stopped" | "crashed"
	StartedAt time.Time `json:"started_at"`
	StoppedAt time.Time `json:"stopped_at,omitempty"`
}

// ── Lifecycle ─────────────────────────────────────────────────────────────────

// FrankDir returns the path to the ~/.frank directory, creating it if needed.
func FrankDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".frank")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}

// Open loads (or creates) the registry store from disk.
func Open() (*Store, error) {
	dir, err := FrankDir()
	if err != nil {
		return nil, fmt.Errorf("frank dir: %w", err)
	}
	path := filepath.Join(dir, "registry.json")

	s := &Store{
		Projects:          make(map[string]*Project),
		InstalledServices: []string{},
		PHPVersions:       []string{},
		path:              path,
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil // first run — empty store is fine
	}
	if err != nil {
		return nil, fmt.Errorf("reading registry: %w", err)
	}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, fmt.Errorf("parsing registry: %w", err)
	}
	s.path = path
	return s, nil
}

// Save persists the store to disk (atomic write via temp file + rename).
func (s *Store) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.LastUpdated = time.Now()
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling registry: %w", err)
	}

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("writing registry temp: %w", err)
	}
	return os.Rename(tmp, s.path)
}

// ── Project helpers ───────────────────────────────────────────────────────────

// GetOrCreateProject returns a project by name, creating it if it doesn't exist.
func (s *Store) GetOrCreateProject(name, path string) *Project {
	s.mu.Lock()
	defer s.mu.Unlock()

	if p, ok := s.Projects[name]; ok {
		return p
	}
	p := &Project{
		Name:      name,
		Path:      path,
		ActiveEnv: "local",
		Instances: make(map[string]*Instance),
		LinkedAt:  time.Now(),
	}
	s.Projects[name] = p
	return p
}

// SetInstance upserts an Instance for a project+env.
func (s *Store) SetInstance(projectName, env string, inst *Instance) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.Projects[projectName]
	if !ok {
		return
	}
	if p.Instances == nil {
		p.Instances = make(map[string]*Instance)
	}
	p.Instances[env] = inst
}

// SetActiveEnv updates the active environment for a project.
func (s *Store) SetActiveEnv(projectName, env string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if p, ok := s.Projects[projectName]; ok {
		p.ActiveEnv = env
	}
}

// AddParkedPath appends a parked directory path (idempotent).
func (s *Store) AddParkedPath(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, p := range s.ParkedPaths {
		if p == path {
			return
		}
	}
	s.ParkedPaths = append(s.ParkedPaths, path)
}

// AddPHPVersion records an installed PHP version (idempotent).
func (s *Store) AddPHPVersion(version string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, v := range s.PHPVersions {
		if v == version {
			return
		}
	}
	s.PHPVersions = append(s.PHPVersions, version)
}

// AddService records an installed service (idempotent).
func (s *Store) AddService(svc string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, v := range s.InstalledServices {
		if v == svc {
			return
		}
	}
	s.InstalledServices = append(s.InstalledServices, svc)
}
