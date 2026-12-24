// Command wayfoundry-ui runs the standalone read-only inspection server and
// embedded web interface for WayFoundry graphs and graph runs.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry-ui/internal/server"
	"github.com/dustinnoe/wayfoundry/wayfoundry-ui/internal/source"
)

// Build metadata injected at release build time via -ldflags.
var (
	Version   = "dev"
	Commit    = "none"
	BuildDate = "unknown"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) > 0 {
		switch args[0] {
		case "help", "-h", "--help":
			printHelp()
			return 0
		case "version", "--version", "-v":
			return cmdVersion()
		case "serve":
			return cmdServe(args[1:])
		default:
			if strings.HasPrefix(args[0], "-") {
				return cmdServe(args)
			}
			fmt.Fprintf(os.Stderr, "unknown command %q\n\n", args[0])
			printHelp()
			return 2
		}
	}
	return cmdServe(nil)
}

func printHelp() {
	fmt.Printf(`wayfoundry-ui (%s) — Standalone inspector for WayFoundry graphs and graph runs

Usage:
  wayfoundry-ui serve [--demo | --repo DIR | --db FILE [--manifest FILE] | --bundle DIR|ARCHIVE] [--addr HOST:PORT]
  wayfoundry-ui version
  wayfoundry-ui help

Flags for serve:
  --demo          Start with the embedded issue-triage demo bundle (default when no source flag is passed)
  --repo DIR      Start with a WayFoundry app or database directory (auto-detects SQLite runtime.db + manifest.gen.json)
  --db FILE       Start with a specific WayFoundry L2 SQLite database file (opened strictly read-only)
  --manifest FILE Optional explicit manifest.gen.json / manifest.json path when using --db or --repo
  --bundle PATH   Start with a directory or archive (.zip/.tar.gz) of canonical JSON bundle files
  --addr ADDR     TCP address to bind (default 127.0.0.1:8080)

Note: You can also switch directories, SQLite databases, and runs dynamically at runtime from the web UI.
`, Version)
}

func cmdVersion() int {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(map[string]string{
		"name":             "wayfoundry-ui",
		"version":          Version,
		"commit":           Commit,
		"build_date":       BuildDate,
		"contract_version": source.ContractVersion,
		"go_version":       runtime.Version(),
	}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func cmdServe(args []string) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:8080", "Address to listen on")
	repoDir := fs.String("repo", "", "WayFoundry application or database directory")
	dbPath := fs.String("db", "", "Path to a WayFoundry L2 SQLite database file")
	manifestPath := fs.String("manifest", "", "Optional path to manifest.gen.json or manifest.json")
	bundleDir := fs.String("bundle", "", "Directory or archive (.zip/.tar.gz) containing canonical bundle JSON files")
	demo := fs.Bool("demo", false, "Serve the embedded issue-triage demo bundle")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	selectedCount := 0
	if *demo {
		selectedCount++
	}
	if *repoDir != "" {
		selectedCount++
	}
	if *dbPath != "" {
		selectedCount++
	}
	if *bundleDir != "" {
		selectedCount++
	}
	if selectedCount > 1 {
		fmt.Fprintln(os.Stderr, "error: specify at most one of --demo, --repo, --db, or --bundle")
		return 2
	}

	var (
		src source.DataSource
		err error
	)
	switch {
	case *repoDir != "":
		src, err = source.OpenPath(*repoDir, *manifestPath)
	case *dbPath != "":
		src, err = source.OpenPath(*dbPath, *manifestPath)
	case *bundleDir != "":
		src, err = source.NewBundleSource(*bundleDir)
	default:
		src = source.NewDemoSource()
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading source: %v\n", err)
		return 2
	}

	mgr := source.NewManager(src)
	defer func() { _ = mgr.Close() }()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error listening on %s: %v\n", *addr, err)
		return 1
	}

	httpServer := &http.Server{
		Handler:           server.NewWithManager(mgr, Version),
		ReadHeaderTimeout: 5 * time.Second,
	}

	info := mgr.Info()
	fmt.Printf("WayFoundry-UI %s (contract %s)\n", Version, info.ContractVersion)
	fmt.Printf("Source: %s (%s)\n", info.Name, info.Mode)
	if info.DBPath != "" {
		fmt.Printf("SQLite DB (read-only): %s\n", info.DBPath)
	}
	fmt.Printf("Listening on http://%s\n", ln.Addr().String())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- httpServer.Serve(ln)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
		return 0
	case serveErr := <-errCh:
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			fmt.Fprintf(os.Stderr, "server error: %v\n", serveErr)
			return 1
		}
		return 0
	}
}
