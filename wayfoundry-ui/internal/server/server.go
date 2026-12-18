// Package server provides the local HTTP inspection server for WayFoundry-UI.
package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"strings"

	"github.com/dustinnoe/wayfoundry/wayfoundry-ui/internal/source"
	"github.com/dustinnoe/wayfoundry/wayfoundry-ui/web"
)

const (
	cspHeader       = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'"
	maxUploadBytes  = 64 << 20 // 64 MiB cap for drag-and-drop bundle uploads
	maxUploadMemory = 16 << 20 // 16 MiB multipart memory buffer
)

// InfoResponse is returned by GET /api/v1/info and POST /api/v1/source.
type InfoResponse struct {
	UIVersion       string                `json:"ui_version"`
	ContractVersion string                `json:"contract_version"`
	SourceMode      string                `json:"source_mode"`
	SourceName      string                `json:"source_name"`
	SourcePath      string                `json:"source_path,omitempty"`
	DBPath          string                `json:"db_path,omitempty"`
	ManifestPath    string                `json:"manifest_path,omitempty"`
	HasFailure      bool                  `json:"has_failure"`
	ActiveRunID     string                `json:"active_run_id,omitempty"`
	Runs            []source.RunSummary   `json:"runs"`
	RecentSources   []source.RecentSource `json:"recent_sources"`
}

type switchSourceRequest struct {
	Mode     string `json:"mode"`     // "demo" | "directory" | "sqlite" | "bundle"
	Path     string `json:"path"`     // directory or .db path
	Manifest string `json:"manifest"` // optional explicit manifest path
}

type selectRunRequest struct {
	RunID string `json:"run_id"`
}

// New constructs an HTTP handler backed by a single DataSource (wrapped in a Manager).
func New(src source.DataSource, uiVersion string) http.Handler {
	return NewWithManager(source.NewManager(src), uiVersion)
}

// NewWithManager constructs an HTTP handler backed by a thread-safe SourceManager
// supporting live runtime switching between SQLite databases, bundles, and demo mode.
func NewWithManager(mgr *source.Manager, uiVersion string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		if !requireGET(w, r) {
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/api/v1/info", func(w http.ResponseWriter, r *http.Request) {
		if !requireGET(w, r) {
			return
		}
		writeJSON(w, http.StatusOK, toInfoResponse(mgr.Info(), uiVersion))
	})

	mux.HandleFunc("/api/v1/runs", func(w http.ResponseWriter, r *http.Request) {
		if !requireGET(w, r) {
			return
		}
		runs, err := mgr.ListRuns()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, runs)
	})

	mux.HandleFunc("/api/v1/manifest", func(w http.ResponseWriter, r *http.Request) {
		if !requireGET(w, r) {
			return
		}
		data, err := mgr.Manifest()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to read manifest: " + err.Error()})
			return
		}
		writeRawJSON(w, http.StatusOK, data)
	})

	mux.HandleFunc("/api/v1/events", func(w http.ResponseWriter, r *http.Request) {
		if !requireGET(w, r) {
			return
		}
		runID := strings.TrimSpace(r.URL.Query().Get("run_id"))
		data, err := mgr.Events(runID)
		if err != nil {
			writeArtifactError(w, "events", err)
			return
		}
		writeRawJSON(w, http.StatusOK, data)
	})

	mux.HandleFunc("/api/v1/run-projection", func(w http.ResponseWriter, r *http.Request) {
		if !requireGET(w, r) {
			return
		}
		runID := strings.TrimSpace(r.URL.Query().Get("run_id"))
		data, err := mgr.RunProjection(runID)
		if err != nil {
			writeArtifactError(w, "run-projection", err)
			return
		}
		writeRawJSON(w, http.StatusOK, data)
	})

	mux.HandleFunc("/api/v1/approvals", func(w http.ResponseWriter, r *http.Request) {
		if !requireGET(w, r) {
			return
		}
		runID := strings.TrimSpace(r.URL.Query().Get("run_id"))
		data, err := mgr.Approvals(runID)
		if err != nil {
			writeArtifactError(w, "approvals", err)
			return
		}
		writeRawJSON(w, http.StatusOK, data)
	})

	mux.HandleFunc("/api/v1/operations", func(w http.ResponseWriter, r *http.Request) {
		if !requireGET(w, r) {
			return
		}
		runID := strings.TrimSpace(r.URL.Query().Get("run_id"))
		data, err := mgr.Operations(runID)
		if err != nil {
			writeArtifactError(w, "operations", err)
			return
		}
		writeRawJSON(w, http.StatusOK, data)
	})

	mux.HandleFunc("/api/v1/tool-outcomes", func(w http.ResponseWriter, r *http.Request) {
		if !requireGET(w, r) {
			return
		}
		runID := strings.TrimSpace(r.URL.Query().Get("run_id"))
		data, err := mgr.ToolOutcomes(runID)
		if err != nil {
			writeArtifactError(w, "tool-outcomes", err)
			return
		}
		writeRawJSON(w, http.StatusOK, data)
	})

	mux.HandleFunc("/api/v1/failure", func(w http.ResponseWriter, r *http.Request) {
		if !requireGET(w, r) {
			return
		}
		data, ok, err := mgr.Failure()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to read failure artifact"})
			return
		}
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "no failure artifact present"})
			return
		}
		writeRawJSON(w, http.StatusOK, data)
	})

	mux.HandleFunc("/api/v1/fs/browse", func(w http.ResponseWriter, r *http.Request) {
		if !requireGET(w, r) {
			return
		}
		target := r.URL.Query().Get("path")
		if strings.TrimSpace(target) == "" {
			if activePath := mgr.Info().Path; activePath != "" {
				target = activePath
			}
		}
		result, err := source.BrowseDirectory(target)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, result)
	})

	mux.HandleFunc("/api/v1/source", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "use POST to switch active source"})
			return
		}
		var req switchSourceRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON request body"})
			return
		}

		var (
			info source.ManagerInfo
			err  error
		)
		mode := strings.ToLower(strings.TrimSpace(req.Mode))
		if mode == "demo" {
			info, err = mgr.SwitchToDemo()
		} else {
			if strings.TrimSpace(req.Path) == "" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "path is required to load a directory or SQLite database"})
				return
			}
			info, err = mgr.SwitchToPath(req.Path, req.Manifest)
		}
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, toInfoResponse(info, uiVersion))
	})

	mux.HandleFunc("/api/v1/source/upload", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "use POST to upload a run bundle"})
			return
		}
		bundleSrc, status, err := parseUploadedBundle(w, r)
		if err != nil {
			writeJSON(w, status, map[string]string{"error": err.Error()})
			return
		}
		info := mgr.SwitchToBundle(bundleSrc)
		writeJSON(w, http.StatusOK, toInfoResponse(info, uiVersion))
	})

	mux.HandleFunc("/api/v1/run", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "use POST to select a run"})
			return
		}
		var req selectRunRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON request body"})
			return
		}
		info, err := mgr.SelectRun(strings.TrimSpace(req.RunID))
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, source.ErrNotFound) {
				status = http.StatusNotFound
			}
			writeJSON(w, status, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, toInfoResponse(info, uiVersion))
	})

	fileServer := http.FileServer(http.FS(web.Assets))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !requireGET(w, r) {
			return
		}
		fileServer.ServeHTTP(w, r)
	})

	return securityMiddleware(mux)
}

func securityMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", cspHeader)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")

		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodPost:
			next.ServeHTTP(w, r)
		default:
			w.Header().Set("Allow", "GET, HEAD, POST")
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	})
}

func requireGET(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "endpoint is read-only"})
		return false
	}
	return true
}

func toInfoResponse(info source.ManagerInfo, uiVersion string) InfoResponse {
	runs := info.Runs
	if runs == nil {
		runs = []source.RunSummary{}
	}
	recent := info.RecentSources
	if recent == nil {
		recent = []source.RecentSource{}
	}
	return InfoResponse{
		UIVersion:       uiVersion,
		ContractVersion: info.ContractVersion,
		SourceMode:      info.Mode,
		SourceName:      info.Name,
		SourcePath:      info.Path,
		DBPath:          info.DBPath,
		ManifestPath:    info.ManifestPath,
		HasFailure:      info.HasFailure,
		ActiveRunID:     info.ActiveRunID,
		Runs:            runs,
		RecentSources:   recent,
	}
}

func writeArtifactError(w http.ResponseWriter, artifact string, err error) {
	if errors.Is(err, source.ErrNoRuns) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no runs recorded in database yet"})
		return
	}
	if errors.Is(err, source.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to read " + artifact + ": " + err.Error()})
}

func writeRawJSON(w http.ResponseWriter, status int, data []byte) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(payload)
}

func parseUploadedBundle(w http.ResponseWriter, r *http.Request) (*source.BundleSource, int, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	if err := r.ParseMultipartForm(maxUploadMemory); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, http.StatusRequestEntityTooLarge, fmt.Errorf("uploaded bundle exceeds the %d MiB size limit", maxUploadBytes>>20)
		}
		return nil, http.StatusBadRequest, fmt.Errorf("invalid multipart upload: %w", err)
	}
	if r.MultipartForm != nil {
		defer func() { _ = r.MultipartForm.RemoveAll() }()
	}

	var headers []*multipart.FileHeader
	if r.MultipartForm != nil {
		headers = append(headers, r.MultipartForm.File["bundle"]...)
		headers = append(headers, r.MultipartForm.File["files"]...)
	}
	if len(headers) == 0 {
		return nil, http.StatusBadRequest, errors.New("no bundle archive or JSON files were uploaded")
	}

	bundleName := strings.TrimSpace(r.FormValue("name"))

	// Single non-JSON file: treat as a .zip / .tar.gz / .tgz bundle archive.
	if len(headers) == 1 && !strings.HasSuffix(strings.ToLower(strings.TrimSpace(headers[0].Filename)), ".json") {
		fh := headers[0]
		data, err := readUploadedFile(fh)
		if err != nil {
			return nil, http.StatusBadRequest, err
		}
		name := bundleName
		if name == "" {
			name = cleanUploadBaseName(fh.Filename)
		}
		src, err := source.NewBundleSourceFromArchiveBytes(name, data)
		if err != nil {
			return nil, http.StatusBadRequest, err
		}
		return src, http.StatusOK, nil
	}

	// Multiple files (e.g. dropped bundle folder or selected JSON files).
	collected := make(map[string][]byte)
	var archiveCandidates []*multipart.FileHeader
	for _, fh := range headers {
		base := cleanUploadBaseName(fh.Filename)
		if source.IsBundleArchiveName(base) {
			archiveCandidates = append(archiveCandidates, fh)
			continue
		}
		if !source.IsKnownBundleFile(base) {
			continue
		}
		data, err := readUploadedFile(fh)
		if err != nil {
			return nil, http.StatusBadRequest, err
		}
		collected[base] = data
	}

	if len(collected) == 0 && len(archiveCandidates) == 1 {
		fh := archiveCandidates[0]
		data, err := readUploadedFile(fh)
		if err != nil {
			return nil, http.StatusBadRequest, err
		}
		name := bundleName
		if name == "" {
			name = cleanUploadBaseName(fh.Filename)
		}
		src, err := source.NewBundleSourceFromArchiveBytes(name, data)
		if err != nil {
			return nil, http.StatusBadRequest, err
		}
		return src, http.StatusOK, nil
	}

	if len(collected) == 0 {
		return nil, http.StatusBadRequest, errors.New("no canonical bundle files (manifest.json, events.json, run-projection.json) or .zip/.tar.gz archive found in upload")
	}

	if bundleName == "" {
		bundleName = "dropped-bundle"
	}
	src, err := source.NewBundleSourceFromFiles(bundleName, collected)
	if err != nil {
		return nil, http.StatusBadRequest, err
	}
	return src, http.StatusOK, nil
}

func cleanUploadBaseName(raw string) string {
	norm := strings.ReplaceAll(strings.TrimSpace(raw), "\\", "/")
	base := path.Base(norm)
	if base == "." || base == "/" {
		return ""
	}
	return base
}

func readUploadedFile(fh *multipart.FileHeader) ([]byte, error) {
	f, err := fh.Open()
	if err != nil {
		return nil, fmt.Errorf("open uploaded file %q: %w", fh.Filename, err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxUploadBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read uploaded file %q: %w", fh.Filename, err)
	}
	if int64(len(data)) > maxUploadBytes {
		return nil, fmt.Errorf("uploaded file %q exceeds size limit", fh.Filename)
	}
	return data, nil
}
