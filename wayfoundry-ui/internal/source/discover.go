package source

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// DetectedSource summarizes an inspection source found inside a directory.
type DetectedSource struct {
	Kind         string `json:"kind"` // "sqlite" | "bundle"
	DBPath       string `json:"db_path,omitempty"`
	ManifestPath string `json:"manifest_path,omitempty"`
}

// BrowseEntry represents one child directory shown in the runtime folder picker.
type BrowseEntry struct {
	Name     string          `json:"name"`
	Path     string          `json:"path"`
	Detected *DetectedSource `json:"detected,omitempty"`
}

// BrowseResult is returned by GET /api/v1/fs/browse.
type BrowseResult struct {
	CurrentPath string          `json:"current_path"`
	ParentPath  string          `json:"parent_path,omitempty"`
	Detected    *DetectedSource `json:"detected,omitempty"`
	Entries     []BrowseEntry   `json:"entries"`
}

// OpenPath auto-detects and opens a WayFoundry SQLite database (from an app root,
// a var/wayfoundry directory, or a direct .db file) or a canonical JSON bundle.
func OpenPath(inputPath, explicitManifest string) (DataSource, error) {
	cleaned := strings.TrimSpace(inputPath)
	if cleaned == "" {
		return nil, fmt.Errorf("path is required")
	}
	abs, err := filepath.Abs(cleaned)
	if err != nil {
		return nil, fmt.Errorf("resolve path %q: %w", inputPath, err)
	}
	st, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("stat %q: %w", inputPath, err)
	}

	// Case 1: Direct archive bundle (.zip, .tar.gz, .tgz) or SQLite file path.
	if !st.IsDir() {
		if isBundleArchivePath(abs) {
			return NewBundleSource(abs)
		}
		manifestPath := explicitManifest
		if manifestPath == "" {
			manifestPath = findManifestNear(filepath.Dir(abs))
		}
		if manifestPath == "" {
			return nil, fmt.Errorf("found database %q but could not locate manifest.gen.json or manifest.json nearby (compile the WayFoundry app or specify --manifest)", abs)
		}
		root := inferAppRoot(filepath.Dir(abs), manifestPath)
		return OpenSQLiteSource(root, abs, manifestPath)
	}

	// Case 2: Directory containing a WayFoundry SQLite store (app root or db dir).
	if dbPath := findDBInDir(abs); dbPath != "" {
		manifestPath := explicitManifest
		if manifestPath == "" {
			manifestPath = findManifestNear(abs)
		}
		if manifestPath == "" {
			return nil, fmt.Errorf("found SQLite database %q in %q, but no internal/wayfoundrygen/manifest.gen.json or manifest.json was found (run `wayfoundry compile` first)", dbPath, abs)
		}
		root := inferAppRoot(abs, manifestPath)
		return OpenSQLiteSource(root, dbPath, manifestPath)
	}

	// Case 3: Canonical JSON bundle directory.
	if isBundleDir(abs) {
		return NewBundleSource(abs)
	}

	return nil, fmt.Errorf("no WayFoundry SQLite database (var/wayfoundry/runtime.db or *.db) or canonical JSON bundle (manifest.json + events.json + run-projection.json) found in %q", abs)
}

// DetectInDir inspects dir non-recursively (plus standard var/wayfoundry/ layout)
// without opening SQLite, returning nil if no WayFoundry source is present.
func DetectInDir(dir string) *DetectedSource {
	if dbPath := findDBInDir(dir); dbPath != "" {
		if manifestPath := findManifestNear(dir); manifestPath != "" {
			return &DetectedSource{
				Kind:         "sqlite",
				DBPath:       dbPath,
				ManifestPath: manifestPath,
			}
		}
	}
	if isBundleDir(dir) {
		return &DetectedSource{
			Kind:         "bundle",
			ManifestPath: filepath.Join(dir, "manifest.json"),
		}
	}
	return nil
}

// BrowseDirectory lists subdirectories under dirPath and annotates any that
// contain a WayFoundry SQLite database or JSON inspection bundle.
func BrowseDirectory(dirPath string) (*BrowseResult, error) {
	cleaned := strings.TrimSpace(dirPath)
	if cleaned == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		cleaned = wd
	}

	// Special virtual root on Windows to switch drive letters (C:\, D:\, ...).
	if runtime.GOOS == "windows" && cleaned == "drives://" {
		return listWindowsDrives(), nil
	}

	abs, err := filepath.Abs(cleaned)
	if err != nil {
		return nil, fmt.Errorf("resolve directory: %w", err)
	}
	st, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("open directory %q: %w", dirPath, err)
	}
	if !st.IsDir() {
		abs = filepath.Dir(abs)
	}

	dirEntries, err := os.ReadDir(abs)
	if err != nil {
		return nil, fmt.Errorf("read directory %q: %w", abs, err)
	}

	entries := make([]BrowseEntry, 0, len(dirEntries))
	for _, de := range dirEntries {
		if !de.IsDir() {
			continue
		}
		name := de.Name()
		if shouldSkipDir(name) {
			continue
		}
		childPath := filepath.Join(abs, name)
		entries = append(entries, BrowseEntry{
			Name:     name,
			Path:     childPath,
			Detected: DetectInDir(childPath),
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		// Float detected WayFoundry databases/bundles to the top, then sort alphabetically.
		di := entries[i].Detected != nil
		dj := entries[j].Detected != nil
		if di != dj {
			return di
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})

	parent := filepath.Dir(abs)
	if parent == abs {
		if runtime.GOOS == "windows" {
			parent = "drives://"
		} else {
			parent = ""
		}
	}

	return &BrowseResult{
		CurrentPath: abs,
		ParentPath:  parent,
		Detected:    DetectInDir(abs),
		Entries:     entries,
	}, nil
}

func listWindowsDrives() *BrowseResult {
	entries := []BrowseEntry{}
	for c := 'A'; c <= 'Z'; c++ {
		drive := fmt.Sprintf("%c:\\", c)
		if st, err := os.Stat(drive); err == nil && st.IsDir() {
			entries = append(entries, BrowseEntry{
				Name: drive,
				Path: drive,
			})
		}
	}
	return &BrowseResult{
		CurrentPath: "drives://",
		Entries:     entries,
	}
}

func shouldSkipDir(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	switch name {
	case "node_modules", "__pycache__", "site":
		return true
	default:
		return false
	}
}

func findDBInDir(dir string) string {
	// 1. Standard WayFoundry L2 app layout: <app>/var/wayfoundry/runtime.db
	candidates := []string{
		filepath.Join(dir, "var", "wayfoundry", "runtime.db"),
		filepath.Join(dir, "runtime.db"),
	}
	for _, c := range candidates {
		if isRegularFile(c) {
			return c
		}
	}
	// 2. Any *.db / *.sqlite file inside <dir>/var/wayfoundry/ or <dir>/ directly.
	for _, searchDir := range []string{filepath.Join(dir, "var", "wayfoundry"), dir} {
		entries, err := os.ReadDir(searchDir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			lower := strings.ToLower(e.Name())
			if strings.HasSuffix(lower, ".db") || strings.HasSuffix(lower, ".sqlite") || strings.HasSuffix(lower, ".sqlite3") {
				return filepath.Join(searchDir, e.Name())
			}
		}
	}
	return ""
}

func findManifestNear(startDir string) string {
	cur := startDir
	for depth := 0; depth < 5; depth++ {
		for _, rel := range []string{
			filepath.Join("internal", "wayfoundrygen", "manifest.gen.json"),
			"manifest.gen.json",
			"manifest.json",
		} {
			candidate := filepath.Join(cur, rel)
			if isRegularFile(candidate) {
				return candidate
			}
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	return ""
}

func inferAppRoot(dir, manifestPath string) string {
	// If manifestPath ends with internal/wayfoundrygen/manifest.gen.json, return the app root above internal/.
	norm := filepath.ToSlash(manifestPath)
	suffix := "/internal/wayfoundrygen/manifest.gen.json"
	if strings.HasSuffix(norm, suffix) {
		return filepath.FromSlash(strings.TrimSuffix(norm, suffix))
	}
	return dir
}

func isBundleDir(dir string) bool {
	return isRegularFile(filepath.Join(dir, "manifest.json")) &&
		isRegularFile(filepath.Join(dir, "events.json")) &&
		isRegularFile(filepath.Join(dir, "run-projection.json"))
}

func isRegularFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
