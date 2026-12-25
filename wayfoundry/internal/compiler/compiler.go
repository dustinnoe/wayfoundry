// Package compiler implements the Wayfoundry 0.1 closed-world static compiler,
// AST/go-types analyzer, JSON Schema generator, and atomic code generator
// per WF-COMPILER-001..013, WF-CONVENTION-001..008, WF-NAME-001..012, and WF-GENERATOR-001..018.
package compiler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/packages"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/prompt"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/schema"
)

// Diagnostic represents one canonically ordered compiler error or warning (WF-COMPILER-006, WF-FILE-015).
type Diagnostic struct {
	Path          string `json:"path"`
	ByteOffset    int    `json:"byte_offset"`
	Line          int    `json:"line"`
	Column        int    `json:"column"`
	GraphOrToolID string `json:"definition_id,omitempty"`
	RequirementID string `json:"requirement_id"`
	Severity      string `json:"severity"` // "error" | "warning"
	Message       string `json:"message"`
	Hint          string `json:"hint,omitempty"`
}

func (d Diagnostic) Error() string {
	loc := d.Path
	if d.Line > 0 {
		loc = fmt.Sprintf("%s:%d:%d", d.Path, d.Line, d.Column)
	}
	var head string
	if d.GraphOrToolID != "" {
		head = fmt.Sprintf("%s [%s] (%s): %s", loc, d.RequirementID, d.GraphOrToolID, d.Message)
	} else {
		head = fmt.Sprintf("%s [%s]: %s", loc, d.RequirementID, d.Message)
	}
	if d.Hint != "" {
		return head + "\n  hint: " + d.Hint
	}
	return head
}

// CompileError aggregates sorted compiler diagnostics.
type CompileError struct {
	Diagnostics []Diagnostic
}

func (e *CompileError) Error() string {
	var b strings.Builder
	for i, d := range e.Diagnostics {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(d.Error())
	}
	return b.String()
}

// CompileOptions configures a static compilation run.
type CompileOptions struct {
	RepoRoot    string
	Environment string
	Durability  string
	BuildID     string
	Release     bool
}

// CompiledUnit holds the full in-memory result of static compilation prior to writing.
type CompiledUnit struct {
	ModulePath      string
	Config          *config.Resolved
	Manifest        *manifest.ApplicationManifest
	ContractSchemas map[string][]byte // contract_id -> canonical JSON Schema bytes
	PromptSources   map[string]string // node_id -> normalized template source
	Graphs          []CompiledGraphMeta
	Tools           []CompiledToolMeta
	Targets         []CompiledTargetMeta
	SourceMap       SourceMapDocument
	GeneratedFiles  map[string][]byte // repo-relative path -> formatted bytes
	Warnings        []Diagnostic
}

// CompiledGraphMeta holds Go import/package info for code generation.
type CompiledGraphMeta struct {
	Record                 manifest.GraphRecord
	RelDir                 string // e.g. app/tasks/triage_issue/v1
	ImportPath             string
	PkgName                string
	NameSeg                string // lower_snake e.g. triage_issue
	CatDir                 string // orchestrators | tasks | contexts
	Major                  int
	BindingRel             string // internal/wayfoundrygen/bindings/<catDir>/<name>/v<major>
	BindingPkg             string
	ExportedContractTypes  []string
	ExportedContractConsts []string
}

// CompiledToolMeta holds Go import/package info for code generation.
type CompiledToolMeta struct {
	Record                 manifest.ToolRecord
	RelDir                 string // e.g. app/tools/github/create_issue/v1
	ImportPath             string
	PkgName                string
	Namespace              string // lower_snake
	NameSeg                string // lower_snake
	Major                  int
	HasAdapter             bool
	BindingRel             string
	BindingPkg             string
	ExportedContractTypes  []string
	ExportedContractConsts []string
}

// CompiledTargetMeta holds Go import/package info for a reusable external target.
type CompiledTargetMeta struct {
	Record     manifest.TargetRecord
	RelDir     string // e.g. app/targets/stripe
	ImportPath string
	PkgName    string
	NameSeg    string // lower_snake
}

// SourceMapDocument maps canonical IDs to repo-relative source locations (WF-GENERATOR-008).
type SourceMapDocument struct {
	SchemaVersion    string                             `json:"schema_version"`
	DefinitionDigest string                             `json:"definition_digest"`
	Entries          map[string]manifest.SourceLocation `json:"entries"`
}

var (
	snakeNameRe  = regexp.MustCompile(`^[a-z][a-z0-9]*(?:_[a-z0-9]+)*$`)
	versionDirRe = regexp.MustCompile(`^v([1-9][0-9]*)$`)
	reservedSegs = map[string]bool{
		"wayfoundry": true,
		"internal":   true,
		"generated":  true,
		"system":     true,
		"default":    true,
		"unknown":    true,
		"none":       true,
	}
	forbiddenGraphImports = map[string]bool{
		"net":          true,
		"net/http":     true,
		"net/rpc":      true,
		"os":           true,
		"os/exec":      true,
		"database/sql": true,
		"reflect":      true,
		"unsafe":       true,
		"plugin":       true,
		"syscall":      true,
		"math/rand":    true,
		"math/rand/v2": true,
		"crypto/rand":  true,
	}
)

// Compile parses and validates an application repository statically without executing application code (WF-COMPILER-001..008).
func Compile(opts CompileOptions) (*CompiledUnit, error) {
	absRoot, err := filepath.Abs(opts.RepoRoot)
	if err != nil {
		return nil, err
	}
	absRoot, err = filepath.EvalSymlinks(absRoot)
	if err != nil {
		return nil, err
	}

	modPath, err := readGoModModulePath(filepath.Join(absRoot, "go.mod"))
	if err != nil {
		return nil, fmt.Errorf("WF-GO-001: read go.mod: %w", err)
	}

	// Validate the target environment config (overlay, policies, WAYFOUNDRY_* env vars).
	cfg, err := config.Load(config.LoadOptions{
		RepoRoot:     absRoot,
		Environment:  opts.Environment,
		Durability:   opts.Durability,
		IsProduction: opts.Environment == "production",
	})
	if err != nil {
		return nil, err
	}
	// Load environment-agnostic base config for manifest.gen.json & codegen (WF-MANIFEST-011)
	// so one committed internal/wayfoundrygen/ satisfies check --release across all environments.
	baseCfg, err := config.Load(config.LoadOptions{
		RepoRoot:   absRoot,
		Durability: opts.Durability,
		BaseOnly:   true,
	})
	if err != nil {
		return nil, err
	}

	c := &compilerState{
		absRoot:         absRoot,
		modPath:         modPath,
		cfg:             cfg,
		baseCfg:         baseCfg,
		opts:            opts,
		contractSchemas: make(map[string][]byte),
		promptSources:   make(map[string]string),
		sourceMap:       make(map[string]manifest.SourceLocation),
		usesToolLocs:    make(map[string]astLoc),
		callGraphLocs:   make(map[string]astLoc),
		nodeDeclLocs:    make(map[string]astLoc),
		edgeLocs:        make(map[string]astLoc),
		loopLocs:        make(map[string]astLoc),
		graphDeclLocs:   make(map[string]astLoc),
	}

	// 1. Discover semantic directories under app/
	if err := c.discover(); err != nil {
		return nil, err
	}
	if len(c.diags) > 0 {
		return nil, c.buildError()
	}

	// 2. Ensure binding stubs exist in memory or load packages cleanly.
	// When compiling from scratch before bindings exist on disk, write placeholder bindings
	// only if needed? Better: compile bindings first from contract.go/tool.go/graph.go ASTs OR
	// load tools first, generate bindings if missing, then type-check graphs!
	// Wait: if a brand new app has graph.go importing bindings/tools/.../v1 before first `wayfoundry compile`,
	// packages.Load would fail to resolve the not-yet-generated binding package unless we bootstrap bindings first!
	// Let's handle that gracefully: parse tool/graph directory structure & contract.go to check if bindings are missing;
	// if we are in Compile (writing) or Check, we can stage bindings if missing during Compile.

	// 3. Load and analyze packages via go/packages (network-free, no code execution).
	if err := c.loadAndAnalyze(); err != nil {
		return nil, err
	}
	if c.hasErrors() {
		return nil, c.buildError()
	}

	// 4. Assemble manifest, canonicalize, compute definition_digest, validate full manifest.
	m := &manifest.ApplicationManifest{
		SchemaVersion:       wayfoundry.SpecVersion,
		RuntimeSpecVersion:  wayfoundry.SpecVersion,
		CoreSpecVersion:     wayfoundry.CoreSpecVersion,
		CoreSourceCommit:    wayfoundry.CoreSourceCommit,
		ApplicationID:       baseCfg.Application.ApplicationID,
		ConfigurationDigest: baseCfg.ConfigurationDigest,
		BuildID:             opts.BuildID,
		Graphs:              make([]manifest.GraphRecord, 0, len(c.graphs)),
		Tools:               make([]manifest.ToolRecord, 0, len(c.tools)),
		Contracts:           c.contracts,
	}
	for _, g := range c.graphs {
		m.Graphs = append(m.Graphs, g.Record)
	}
	for _, t := range c.tools {
		m.Tools = append(m.Tools, t.Record)
	}
	if len(c.targets) > 0 {
		m.Targets = make([]manifest.TargetRecord, 0, len(c.targets))
		for _, tgt := range c.targets {
			m.Targets = append(m.Targets, tgt.Record)
		}
	}
	m.Canonicalize()
	if err := m.PopulateToolDefinitionDigests(); err != nil {
		return nil, err
	}

	// Derive graph public_contract possible_outcomes (WF-AUTHOR-006)
	c.deriveGraphPublicContracts(m)

	if issues := m.ValidateAll(); len(issues) > 0 {
		for _, iss := range issues {
			loc := c.resolveValidationLoc(iss)
			defID := iss.GraphID
			if defID == "" {
				defID = iss.ToolID
			}
			c.addErrWithHint(loc.path, loc.offset, loc.line, loc.col, defID, iss.RequirementID, iss.Message, iss.Hint)
		}
		return nil, c.buildError()
	}

	defDigest, err := m.ComputeDefinitionDigest()
	if err != nil {
		return nil, err
	}
	m.DefinitionDigest = defDigest
	for i := range m.Graphs {
		gid := m.Graphs[i].GraphID
		if gd, gerr := m.ComputeGraphDefinitionDigest(gid); gerr == nil {
			m.Graphs[i].GraphDefinitionDigest = gd
		}
		if closure, cerr := m.TransitiveClosure(gid); cerr == nil {
			if gc, gcerr := baseCfg.GraphConfigurationDigest(closure.GraphIDs, closure.ToolIDs, closure.Models, closure.Effects); gcerr == nil {
				m.Graphs[i].GraphConfigurationDigest = gc
			}
		}
	}

	// Verify model profiles exist in config/models.yaml when any graph declares flow.Models (WF-MODEL-002)
	for _, g := range m.Graphs {
		for _, prof := range g.DeclaredModels {
			if cfg.Models == nil {
				c.addErr(g.Source.Path, 0, g.Source.StartLine, g.Source.StartColumn, g.GraphID, "WF-MODEL-002",
					fmt.Sprintf("graph uses model profile %q but config/models.yaml is missing", prof))
				continue
			}
			if _, ok := cfg.Models.Profiles[prof]; !ok {
				c.addErr(g.Source.Path, 0, g.Source.StartLine, g.Source.StartColumn, g.GraphID, "WF-MODEL-002",
					fmt.Sprintf("model profile %q is not defined in config/models.yaml", prof))
			}
		}
	}

	if opts.Release {
		c.checkReleaseRequirements(m)
	}
	c.checkPolicyWarnings(m)

	if c.hasErrors() {
		return nil, c.buildError()
	}

	unit := &CompiledUnit{
		ModulePath:      modPath,
		Config:          cfg,
		Manifest:        m,
		ContractSchemas: c.contractSchemas,
		PromptSources:   c.promptSources,
		Graphs:          c.graphs,
		Tools:           c.tools,
		Targets:         c.targets,
		SourceMap: SourceMapDocument{
			SchemaVersion:    wayfoundry.SpecVersion,
			DefinitionDigest: defDigest,
			Entries:          c.sourceMap,
		},
		Warnings: c.warnings(),
	}

	// 5. Generate deterministic artifacts in memory (WF-GENERATOR-001..008).
	files, err := renderGeneratedFiles(unit)
	if err != nil {
		return nil, err
	}
	unit.GeneratedFiles = files
	return unit, nil
}

type discoveredGraph struct {
	category string // orchestrator | task | context
	catDir   string // orchestrators | tasks | contexts
	name     string // lower_snake
	major    int
	relDir   string
	absDir   string
	graphID  string
}

type discoveredTool struct {
	namespace string
	name      string
	major     int
	relDir    string
	absDir    string
	toolID    string
}

type discoveredTarget struct {
	name     string
	relDir   string
	absDir   string
	targetID string
}

type astLoc struct {
	path   string
	offset int
	line   int
	col    int
}

type compilerState struct {
	absRoot         string
	modPath         string
	cfg             *config.Resolved
	baseCfg         *config.Resolved
	opts            CompileOptions
	diags           []Diagnostic
	discGraphs      []discoveredGraph
	discTools       []discoveredTool
	discTargets     []discoveredTarget
	coreDirs        []string
	graphs          []CompiledGraphMeta
	tools           []CompiledToolMeta
	targets         []CompiledTargetMeta
	contracts       []manifest.ContractRecord
	contractSchemas map[string][]byte
	promptSources   map[string]string
	sourceMap       map[string]manifest.SourceLocation
	usesToolLocs    map[string]astLoc
	callGraphLocs   map[string]astLoc
	nodeDeclLocs    map[string]astLoc
	edgeLocs        map[string]astLoc
	loopLocs        map[string]astLoc
	graphDeclLocs   map[string]astLoc
}

func makeASTLoc(relPath string, fset *token.FileSet, pos token.Pos) astLoc {
	if !pos.IsValid() || fset == nil {
		return astLoc{path: filepath.ToSlash(relPath)}
	}
	p := fset.Position(pos)
	return astLoc{
		path:   filepath.ToSlash(relPath),
		offset: p.Offset,
		line:   p.Line,
		col:    p.Column,
	}
}

func (c *compilerState) resolveValidationLoc(iss manifest.ValidationIssue) astLoc {
	if iss.GraphID != "" && iss.ToolID != "" {
		if loc, ok := c.usesToolLocs[iss.GraphID+"|"+iss.ToolID]; ok && loc.path != "" {
			return loc
		}
	}
	if iss.GraphID != "" && iss.ChildGraphID != "" {
		if loc, ok := c.callGraphLocs[iss.GraphID+"|"+iss.ChildGraphID]; ok && loc.path != "" {
			return loc
		}
	}
	if iss.EdgeID != "" {
		if loc, ok := c.edgeLocs[iss.EdgeID]; ok && loc.path != "" {
			return loc
		}
	}
	if iss.GraphID != "" && iss.LoopID != "" {
		if loc, ok := c.loopLocs[iss.GraphID+"|"+iss.LoopID]; ok && loc.path != "" {
			return loc
		}
	}
	if iss.NodeID != "" {
		if loc, ok := c.nodeDeclLocs[iss.NodeID]; ok && loc.path != "" {
			return loc
		}
	}
	if iss.Source.Path != "" {
		return astLoc{
			path: filepath.ToSlash(iss.Source.Path),
			line: iss.Source.StartLine,
			col:  iss.Source.StartColumn,
		}
	}
	if iss.GraphID != "" {
		if loc, ok := c.graphDeclLocs[iss.GraphID]; ok && loc.path != "" {
			return loc
		}
	}
	return astLoc{path: "app"}
}

func (c *compilerState) addErr(relPath string, offset, line, col int, defID, reqID, msg string) {
	c.addErrWithHint(relPath, offset, line, col, defID, reqID, msg, "")
}

func (c *compilerState) addErrWithHint(relPath string, offset, line, col int, defID, reqID, msg, hint string) {
	c.diags = append(c.diags, Diagnostic{
		Path:          filepath.ToSlash(relPath),
		ByteOffset:    offset,
		Line:          line,
		Column:        col,
		GraphOrToolID: defID,
		RequirementID: reqID,
		Severity:      "error",
		Message:       msg,
		Hint:          hint,
	})
}

func (c *compilerState) addWarn(relPath string, offset, line, col int, defID, reqID, msg string) {
	sev := "warning"
	if c.opts.Release {
		sev = "error"
	}
	c.diags = append(c.diags, Diagnostic{
		Path:          filepath.ToSlash(relPath),
		ByteOffset:    offset,
		Line:          line,
		Column:        col,
		GraphOrToolID: defID,
		RequirementID: reqID,
		Severity:      sev,
		Message:       msg,
	})
}

func (c *compilerState) hasErrors() bool {
	for _, d := range c.diags {
		if d.Severity == "error" {
			return true
		}
	}
	return false
}

func (c *compilerState) warnings() []Diagnostic {
	var out []Diagnostic
	for _, d := range c.diags {
		if d.Severity == "warning" {
			out = append(out, d)
		}
	}
	return out
}

func (c *compilerState) buildError() error {
	// Canonical diagnostic order (WF-COMPILER-006): normalized path, byte offset, requirement ID, message.
	sort.Slice(c.diags, func(i, j int) bool {
		a, b := c.diags[i], c.diags[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.ByteOffset != b.ByteOffset {
			return a.ByteOffset < b.ByteOffset
		}
		if a.RequirementID != b.RequirementID {
			return a.RequirementID < b.RequirementID
		}
		return a.Message < b.Message
	})
	return &CompileError{Diagnostics: c.diags}
}

func (c *compilerState) verifyInsideRoot(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("WF-CONVENTION-008: symlink %q is forbidden in semantic definition paths", path)
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(c.absRoot, resolved)
	if err != nil || strings.HasPrefix(rel, "..") {
		return fmt.Errorf("WF-CONVENTION-008: path %q escapes repository root", path)
	}
	return nil
}

func (c *compilerState) discover() error {
	appDir := filepath.Join(c.absRoot, "app")
	if _, err := os.Stat(appDir); err != nil {
		c.addErr("app", 0, 0, 0, "", "WF-CONVENTION-001", "missing required app/ directory")
		return nil
	}

	catMap := []struct {
		dir string
		cat string
	}{
		{"orchestrators", "orchestrator"},
		{"tasks", "task"},
		{"contexts", "context"},
	}

	seenFold := make(map[string]string)

	for _, cm := range catMap {
		base := filepath.Join(appDir, cm.dir)
		entries, err := os.ReadDir(base)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			name := e.Name()
			nameDir := filepath.Join(base, name)
			if err := c.verifyInsideRoot(nameDir); err != nil {
				c.addErr(filepath.Join("app", cm.dir, name), 0, 0, 0, "", "WF-CONVENTION-008", err.Error())
				continue
			}
			if err := validateSegmentName(name); err != nil {
				c.addErr(filepath.Join("app", cm.dir, name), 0, 0, 0, "", "WF-NAME-002", err.Error())
				continue
			}
			foldKey := cm.dir + "/" + strings.ToLower(name)
			if prev, dup := seenFold[foldKey]; dup {
				c.addErr(filepath.Join("app", cm.dir, name), 0, 0, 0, "", "WF-NAME-006", fmt.Sprintf("case-folding collision with %s", prev))
				continue
			}
			seenFold[foldKey] = name

			vers, err := os.ReadDir(nameDir)
			if err != nil {
				return err
			}
			for _, ve := range vers {
				if !ve.IsDir() {
					continue
				}
				vName := ve.Name()
				vDir := filepath.Join(nameDir, vName)
				if err := c.verifyInsideRoot(vDir); err != nil {
					c.addErr(filepath.Join("app", cm.dir, name, vName), 0, 0, 0, "", "WF-CONVENTION-008", err.Error())
					continue
				}
				major, err := parseVersionDir(vName)
				if err != nil {
					c.addErr(filepath.Join("app", cm.dir, name, vName), 0, 0, 0, "", "WF-NAME-003", err.Error())
					continue
				}
				relDir := filepath.ToSlash(filepath.Join("app", cm.dir, name, vName))
				graphID := fmt.Sprintf("%s/%s/%s/v%d", c.cfg.Application.ApplicationID, cm.cat, toKebab(name), major)
				// Verify required files (WF-CONVENTION-004)
				for _, reqFile := range []string{"graph.go", "contract.go"} {
					if _, err := os.Stat(filepath.Join(vDir, reqFile)); err != nil {
						c.addErr(relDir+"/"+reqFile, 0, 0, 0, graphID, "WF-CONVENTION-004", fmt.Sprintf("missing required file %s", reqFile))
					}
				}
				c.discGraphs = append(c.discGraphs, discoveredGraph{
					category: cm.cat,
					catDir:   cm.dir,
					name:     name,
					major:    major,
					relDir:   relDir,
					absDir:   vDir,
					graphID:  graphID,
				})
			}
		}
	}

	// Discover tools: app/tools/<namespace>/<name>/v<major>
	toolsBase := filepath.Join(appDir, "tools")
	if nsEntries, err := os.ReadDir(toolsBase); err == nil {
		for _, nse := range nsEntries {
			if !nse.IsDir() {
				continue
			}
			ns := nse.Name()
			nsDir := filepath.Join(toolsBase, ns)
			if err := c.verifyInsideRoot(nsDir); err != nil {
				c.addErr(filepath.Join("app/tools", ns), 0, 0, 0, "", "WF-CONVENTION-008", err.Error())
				continue
			}
			if err := validateSegmentName(ns); err != nil {
				c.addErr(filepath.Join("app/tools", ns), 0, 0, 0, "", "WF-NAME-002", err.Error())
				continue
			}
			tEntries, err := os.ReadDir(nsDir)
			if err != nil {
				return err
			}
			for _, te := range tEntries {
				if !te.IsDir() {
					continue
				}
				tName := te.Name()
				tDir := filepath.Join(nsDir, tName)
				if err := c.verifyInsideRoot(tDir); err != nil {
					c.addErr(filepath.Join("app/tools", ns, tName), 0, 0, 0, "", "WF-CONVENTION-008", err.Error())
					continue
				}
				if err := validateSegmentName(tName); err != nil {
					c.addErr(filepath.Join("app/tools", ns, tName), 0, 0, 0, "", "WF-NAME-002", err.Error())
					continue
				}
				vers, err := os.ReadDir(tDir)
				if err != nil {
					return err
				}
				for _, ve := range vers {
					if !ve.IsDir() {
						continue
					}
					vName := ve.Name()
					vDir := filepath.Join(tDir, vName)
					if err := c.verifyInsideRoot(vDir); err != nil {
						c.addErr(filepath.Join("app/tools", ns, tName, vName), 0, 0, 0, "", "WF-CONVENTION-008", err.Error())
						continue
					}
					major, err := parseVersionDir(vName)
					if err != nil {
						c.addErr(filepath.Join("app/tools", ns, tName, vName), 0, 0, 0, "", "WF-NAME-003", err.Error())
						continue
					}
					relDir := filepath.ToSlash(filepath.Join("app", "tools", ns, tName, vName))
					toolID := fmt.Sprintf("%s/tool/%s/%s/v%d", c.cfg.Application.ApplicationID, toKebab(ns), toKebab(tName), major)
					for _, reqFile := range []string{"tool.go", "contract.go"} {
						if _, err := os.Stat(filepath.Join(vDir, reqFile)); err != nil {
							c.addErr(relDir+"/"+reqFile, 0, 0, 0, toolID, "WF-CONVENTION-005", fmt.Sprintf("missing required file %s", reqFile))
						}
					}
					c.discTools = append(c.discTools, discoveredTool{
						namespace: ns,
						name:      tName,
						major:     major,
						relDir:    relDir,
						absDir:    vDir,
						toolID:    toolID,
					})
				}
			}
		}
	}

	// Discover shared external targets: app/targets/<name>/target.go
	targetsBase := filepath.Join(appDir, "targets")
	if tEntries, err := os.ReadDir(targetsBase); err == nil {
		for _, te := range tEntries {
			if !te.IsDir() {
				continue
			}
			tName := te.Name()
			tDir := filepath.Join(targetsBase, tName)
			if err := c.verifyInsideRoot(tDir); err != nil {
				c.addErr(filepath.Join("app/targets", tName), 0, 0, 0, "", "WF-CONVENTION-008", err.Error())
				continue
			}
			if err := validateSegmentName(tName); err != nil {
				c.addErr(filepath.Join("app/targets", tName), 0, 0, 0, "", "WF-NAME-002", err.Error())
				continue
			}
			foldKey := "targets/" + strings.ToLower(tName)
			if prev, dup := seenFold[foldKey]; dup {
				c.addErr(filepath.Join("app/targets", tName), 0, 0, 0, "", "WF-NAME-006", fmt.Sprintf("case-folding collision with %s", prev))
				continue
			}
			seenFold[foldKey] = tName
			relDir := filepath.ToSlash(filepath.Join("app", "targets", tName))
			targetID := fmt.Sprintf("%s/target/%s", c.cfg.Application.ApplicationID, toKebab(tName))
			if _, err := os.Stat(filepath.Join(tDir, "target.go")); err != nil {
				c.addErr(relDir+"/target.go", 0, 0, 0, targetID, "WF-CONVENTION-001", "missing required file target.go")
			}
			c.discTargets = append(c.discTargets, discoveredTarget{
				name:     tName,
				relDir:   relDir,
				absDir:   tDir,
				targetID: targetID,
			})
		}
	}

	// Discover app/core/* packages for import boundary checks (WF-CONVENTION-006)
	coreBase := filepath.Join(appDir, "core")
	if entries, err := os.ReadDir(coreBase); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				c.coreDirs = append(c.coreDirs, filepath.ToSlash(filepath.Join("app", "core", e.Name())))
			}
		}
	}

	sort.Slice(c.discGraphs, func(i, j int) bool { return c.discGraphs[i].graphID < c.discGraphs[j].graphID })
	sort.Slice(c.discTools, func(i, j int) bool { return c.discTools[i].toolID < c.discTools[j].toolID })
	sort.Slice(c.discTargets, func(i, j int) bool { return c.discTargets[i].targetID < c.discTargets[j].targetID })
	return nil
}

func (c *compilerState) loadAndAnalyze() error {
	patterns := make([]string, 0, len(c.discTargets)+len(c.discGraphs)+len(c.discTools)+len(c.coreDirs))
	for _, tgt := range c.discTargets {
		patterns = append(patterns, "./"+tgt.relDir)
	}
	for _, t := range c.discTools {
		patterns = append(patterns, "./"+t.relDir)
	}
	for _, g := range c.discGraphs {
		patterns = append(patterns, "./"+g.relDir)
	}
	for _, cd := range c.coreDirs {
		patterns = append(patterns, "./"+cd)
	}
	if len(patterns) == 0 {
		c.addErr("app", 0, 0, 0, "", "WF-GRAPH-005", "no graphs discovered under app/")
		return nil
	}

	fset := token.NewFileSet()
	pkgCfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedImports | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedSyntax,
		Dir:  c.absRoot,
		Fset: fset,
		Env:  append(os.Environ(), "GOPROXY=off", "PWD="+c.absRoot),
	}
	pkgs, err := packages.Load(pkgCfg, patterns...)
	if err != nil {
		return fmt.Errorf("WF-COMPILER-001: load packages: %w", err)
	}

	byImport := make(map[string]*packages.Package, len(pkgs))
	seenTypeErr := make(map[string]bool)
	for _, p := range pkgs {
		byImport[p.PkgPath] = p
		for _, pe := range p.Errors {
			if pe.Kind == packages.TypeError {
				for _, sig := range normalizeGoCompilerErrLines(pe.Error()) {
					seenTypeErr[sig] = true
				}
			}
		}
		seenImportCycle := false
		for _, pe := range p.Errors {
			if strings.Contains(pe.Error(), "import cycle not allowed") {
				seenImportCycle = true
				break
			}
		}
		seenPrinted := make(map[string]bool)
		for _, pe := range p.Errors {
			msg := pe.Error()
			if seenImportCycle && strings.Contains(msg, "invalid type") && strings.Contains(msg, "flow.GraphRef") {
				continue
			}
			sigs := normalizeGoCompilerErrLines(msg)
			if pe.Kind != packages.TypeError && len(sigs) > 0 {
				allCovered := true
				for _, sig := range sigs {
					if !seenTypeErr[sig] {
						allCovered = false
						break
					}
				}
				if allCovered {
					continue
				}
			}
			key := strings.Join(sigs, "\n")
			if key == "" {
				key = strings.TrimSpace(msg)
			}
			if seenPrinted[key] {
				continue
			}
			seenPrinted[key] = true
			if strings.Contains(msg, "import cycle not allowed") && strings.Contains(msg, "/internal/wayfoundrygen/bindings/") {
				c.addErrWithHint(p.PkgPath, 0, 0, 0, "", "WF-FLOW-006",
					fmt.Sprintf("recursive graph-to-graph call detected via import cycle: %s", strings.TrimSpace(msg)),
					"Graph call hierarchies must be acyclic (self-recursion and mutual recursion via flow.Call are forbidden). Use a bounded flow.Loop(...).Header(...).MaxVisits(N) inside a graph instead.")
				continue
			}
			hint := ""
			if strings.Contains(msg, `invalid package name: ""`) ||
				strings.Contains(msg, "missing go.sum entry") ||
				strings.Contains(msg, "no required module provides package") {
				hint = `Run "go mod tidy" inside the application repository to populate go.sum before running "wayfoundry compile".`
			}
			c.addErrWithHint(p.PkgPath, 0, 0, 0, "", "WF-COMPILER-002", msg, hint)
		}
	}
	if c.hasErrors() {
		return nil
	}

	// Check app/core boundary violations (WF-CONVENTION-006)
	for _, cd := range c.coreDirs {
		imp := c.modPath + "/" + cd
		if pkg, ok := byImport[imp]; ok {
			c.analyzeCorePackage(pkg, cd)
		}
	}

	// Analyze shared external targets before tools
	targetMetaByImport := make(map[string]CompiledTargetMeta, len(c.discTargets))
	for _, dt := range c.discTargets {
		imp := c.modPath + "/" + dt.relDir
		pkg, ok := byImport[imp]
		if !ok {
			c.addErr(dt.relDir, 0, 0, 0, dt.targetID, "WF-COMPILER-002", "failed to load target package")
			continue
		}
		meta := c.analyzeTarget(pkg, fset, dt)
		c.targets = append(c.targets, meta)
		targetMetaByImport[imp] = meta
	}

	// Analyze tools
	toolMetaByImport := make(map[string]CompiledToolMeta)
	for _, dt := range c.discTools {
		imp := c.modPath + "/" + dt.relDir
		pkg, ok := byImport[imp]
		if !ok {
			c.addErr(dt.relDir, 0, 0, 0, dt.toolID, "WF-COMPILER-002", "failed to load tool package")
			continue
		}
		meta := c.analyzeTool(pkg, fset, dt, targetMetaByImport)
		c.tools = append(c.tools, meta)
		toolMetaByImport[c.modPath+"/"+meta.BindingRel] = meta
	}

	// Build map of graph binding import paths -> graphID
	graphIDByBindingImport := make(map[string]string)
	for _, dg := range c.discGraphs {
		bindingRel := fmt.Sprintf("internal/wayfoundrygen/bindings/%s/%s/v%d", dg.catDir, dg.name, dg.major)
		graphIDByBindingImport[c.modPath+"/"+bindingRel] = dg.graphID
	}

	// Analyze graphs
	for _, dg := range c.discGraphs {
		imp := c.modPath + "/" + dg.relDir
		pkg, ok := byImport[imp]
		if !ok {
			c.addErr(dg.relDir, 0, 0, 0, dg.graphID, "WF-COMPILER-002", "failed to load graph package")
			continue
		}
		meta := c.analyzeGraph(pkg, fset, dg, toolMetaByImport, graphIDByBindingImport)
		c.graphs = append(c.graphs, meta)
	}

	return nil
}

func (c *compilerState) analyzeCorePackage(pkg *packages.Package, relDir string) {
	for i, file := range pkg.Syntax {
		relFile := c.toRelPath(pkg.CompiledGoFiles[i])
		for _, imp := range file.Imports {
			path := strings.Trim(imp.Path.Value, `"`)
			if imp.Name != nil && imp.Name.Name == "_" {
				c.addErr(relFile, 0, 0, 0, "", "WF-COMPILER-004", "blank imports are forbidden in app/core")
			}
			if forbiddenGraphImports[path] || strings.Contains(path, "/flow") || strings.Contains(path, "/tool") ||
				strings.Contains(path, "/model") || strings.Contains(path, "/artifact") || strings.Contains(path, "/wayfoundrygen") ||
				strings.Contains(path, "/app/orchestrators/") || strings.Contains(path, "/app/tasks/") || strings.Contains(path, "/app/contexts/") ||
				strings.Contains(path, "/app/targets/") {
				c.addErr(relFile, 0, 0, 0, "", "WF-CONVENTION-006", fmt.Sprintf("forbidden import %q in app/core", path))
			}
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "init" {
				c.addErr(relFile, 0, 0, 0, "", "WF-CONVENTION-006", "init() is forbidden in app/core")
			}
			if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.VAR {
				c.addErr(relFile, 0, 0, 0, "", "WF-CONVENTION-006", "mutable package-level var is forbidden in app/core")
			}
		}
		c.checkForbiddenTimeCalls(file, pkg.TypesInfo, pkg.Fset, relFile, "")
	}
}

func (c *compilerState) analyzeTarget(pkg *packages.Package, fset *token.FileSet, dt discoveredTarget) CompiledTargetMeta {
	meta := CompiledTargetMeta{
		RelDir:     dt.relDir,
		ImportPath: pkg.PkgPath,
		PkgName:    pkg.Name,
		NameSeg:    dt.name,
	}

	var targetFile *ast.File
	var targetRelPath string
	for i, file := range pkg.Syntax {
		relFile := c.toRelPath(pkg.CompiledGoFiles[i])
		if filepath.Base(pkg.CompiledGoFiles[i]) == "target.go" {
			targetFile = file
			targetRelPath = relFile
		}
		for _, imp := range file.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if imp.Name != nil && imp.Name.Name == "_" {
				c.addErr(relFile, 0, 0, 0, dt.targetID, "WF-COMPILER-004", "blank import is forbidden in target package")
			}
			if strings.Contains(p, "/app/orchestrators/") || strings.Contains(p, "/app/tasks/") || strings.Contains(p, "/app/contexts/") ||
				strings.Contains(p, "/app/tools/") || strings.Contains(p, "/app/targets/") || strings.Contains(p, "/wayfoundrygen") {
				c.addErr(relFile, 0, 0, 0, dt.targetID, "WF-COMPILER-013", fmt.Sprintf("target package cannot import %q", p))
			}
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "init" {
				c.addErr(relFile, 0, 0, 0, dt.targetID, "WF-COMPILER-004", "init() is forbidden in target package")
			}
			if filepath.Base(pkg.CompiledGoFiles[i]) != "target.go" {
				if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.VAR {
					c.addErr(relFile, 0, fset.Position(gd.Pos()).Line, 1, dt.targetID, "WF-COMPILER-004", "mutable package-level var is forbidden in target package")
				}
			}
		}
	}
	if targetFile == nil {
		c.addErr(dt.relDir+"/target.go", 0, 0, 0, dt.targetID, "WF-CONVENTION-001", "missing target.go")
		return meta
	}

	var targetSpec *ast.ValueSpec
	var targetDoc string
	var targetDeclNode ast.Node
	targetVarCount := 0
	for _, decl := range targetFile.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, sp := range gd.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, id := range vs.Names {
				if id.Name == "Target" {
					targetVarCount++
					targetSpec = vs
					targetDeclNode = gd
					if vs.Doc != nil {
						targetDoc = strings.TrimSpace(vs.Doc.Text())
					} else if gd.Doc != nil {
						targetDoc = strings.TrimSpace(gd.Doc.Text())
					}
				} else {
					c.addErr(targetRelPath, 0, fset.Position(id.Pos()).Line, fset.Position(id.Pos()).Column, dt.targetID, "WF-COMPILER-004",
						fmt.Sprintf("unexpected package-level var %q in target.go", id.Name))
				}
			}
		}
	}
	if targetVarCount != 1 || targetSpec == nil || len(targetSpec.Values) != 1 {
		c.addErr(targetRelPath, 0, 0, 0, dt.targetID, "WF-CONVENTION-001", "target.go must declare exactly one var Target = tool.DefineTarget(...)")
		return meta
	}

	call, ok := targetSpec.Values[0].(*ast.CallExpr)
	if !ok || extractCallName(call.Fun) != "DefineTarget" {
		c.addErr(targetRelPath, 0, fset.Position(targetSpec.Pos()).Line, 1, dt.targetID, "WF-TOOL-012",
			"var Target must be initialized by tool.DefineTarget(...)")
		return meta
	}

	parsed := c.parseTargetProfileOptions(call.Args, pkg.TypesInfo, fset, targetRelPath, dt.targetID, false)

	srcLoc := c.makeSourceLocation(targetRelPath, fset, targetDeclNode)
	c.sourceMap[dt.targetID] = srcLoc

	rec := manifest.TargetRecord{
		TargetID:             dt.targetID,
		Description:          truncateString(targetDoc, 512),
		Source:               srcLoc,
		Consistency:          parsed.consistency,
		SettleWindowMS:       parsed.settleWindowMS,
		MaxReconcileAttempts: parsed.maxProbes,
		Unverifiable:         parsed.unverifiable,
	}
	if parsed.hasIdemSupport {
		rec.IdempotencyKeys = &manifest.IdempotencyCapability{
			Supported:   parsed.idemSupported,
			RetentionMS: parsed.idemRetentionMS,
		}
	}
	meta.Record = rec
	return meta
}

type parsedTargetOpts struct {
	baseTarget        *CompiledTargetMeta
	hasConsistency    bool
	consistency       string
	settleWindowMS    int64
	maxProbes         uint32
	hasIdemSupport    bool
	idemSupported     bool
	hasIdemRetention  bool
	idemRetentionMS   int64
	unverifiable      bool
	hasIdemKeyFn      bool
	hasVerifyWith     bool
	verifyHandlerName string
	verifyHandlerPos  token.Pos
}

func (c *compilerState) parseTargetProfileOptions(
	args []ast.Expr,
	info *types.Info,
	fset *token.FileSet,
	relPath string,
	defID string,
	allowToolBindings bool,
) parsedTargetOpts {
	var res parsedTargetOpts
	for _, arg := range args {
		optCall, ok := arg.(*ast.CallExpr)
		if !ok {
			c.addErr(relPath, 0, fset.Position(arg.Pos()).Line, fset.Position(arg.Pos()).Column, defID, "WF-TOOL-012",
				"target option must be a direct tool target option call")
			continue
		}
		name := extractCallName(optCall.Fun)
		line := fset.Position(optCall.Pos()).Line
		col := fset.Position(optCall.Pos()).Column
		switch name {
		case "StrongConsistency":
			if res.hasConsistency {
				c.addErr(relPath, 0, line, col, defID, "WF-TOOL-012", "duplicate consistency option in target declaration")
				continue
			}
			res.hasConsistency = true
			res.consistency = "strong"
		case "EventualConsistency":
			if res.hasConsistency {
				c.addErr(relPath, 0, line, col, defID, "WF-TOOL-012", "duplicate consistency option in target declaration")
				continue
			}
			if len(optCall.Args) < 1 {
				c.addErr(relPath, 0, line, col, defID, "WF-TOOL-012", "tool.EventualConsistency requires a settleWindow duration argument")
				continue
			}
			winMS, ok := evalDurationMSExpr(optCall.Args[0], info)
			if !ok || winMS < 1 || winMS > 86400000 {
				c.addErr(relPath, 0, line, col, defID, "WF-TOOL-012", "tool.EventualConsistency settleWindow must be a constant duration between 1ms and 24h")
				continue
			}
			var probes uint32 = 3
			seenProbes := false
			for _, sub := range optCall.Args[1:] {
				subCall, ok := sub.(*ast.CallExpr)
				if !ok || extractCallName(subCall.Fun) != "MaxProbes" || len(subCall.Args) != 1 {
					c.addErr(relPath, 0, fset.Position(sub.Pos()).Line, 1, defID, "WF-TOOL-012", "EventualConsistency only accepts tool.MaxProbes(n)")
					continue
				}
				if seenProbes {
					c.addErr(relPath, 0, fset.Position(sub.Pos()).Line, 1, defID, "WF-TOOL-012", "duplicate tool.MaxProbes option")
					continue
				}
				seenProbes = true
				n, ok := evalUint32Expr(subCall.Args[0], info)
				if !ok || n < 1 || n > 64 {
					c.addErr(relPath, 0, fset.Position(sub.Pos()).Line, 1, defID, "WF-TOOL-012", "tool.MaxProbes must be a constant integer in 1..64")
					continue
				}
				probes = n
			}
			res.hasConsistency = true
			res.consistency = "eventual"
			res.settleWindowMS = winMS
			res.maxProbes = probes
		case "SupportsIdempotencyKeys":
			if res.hasIdemSupport {
				c.addErr(relPath, 0, line, col, defID, "WF-TOOL-012", "duplicate idempotency capability option in target declaration")
				continue
			}
			res.hasIdemSupport = true
			res.idemSupported = true
			for _, sub := range optCall.Args {
				subCall, ok := sub.(*ast.CallExpr)
				if !ok || extractCallName(subCall.Fun) != "Retention" || len(subCall.Args) != 1 {
					c.addErr(relPath, 0, fset.Position(sub.Pos()).Line, 1, defID, "WF-TOOL-012", "SupportsIdempotencyKeys only accepts tool.Retention(duration)")
					continue
				}
				if res.hasIdemRetention {
					c.addErr(relPath, 0, fset.Position(sub.Pos()).Line, 1, defID, "WF-TOOL-012", "duplicate tool.Retention option")
					continue
				}
				retMS, ok := evalDurationMSExpr(subCall.Args[0], info)
				if !ok || retMS < 1 || retMS > 31536000000 {
					c.addErr(relPath, 0, fset.Position(sub.Pos()).Line, 1, defID, "WF-TOOL-012", "tool.Retention must be a positive constant duration (<= 365d)")
					continue
				}
				res.hasIdemRetention = true
				res.idemRetentionMS = retMS
			}
		case "NoIdempotencyKeys":
			if res.hasIdemSupport {
				c.addErr(relPath, 0, line, col, defID, "WF-TOOL-012", "duplicate idempotency capability option in target declaration")
				continue
			}
			res.hasIdemSupport = true
			res.idemSupported = false
		case "Unverifiable":
			if res.unverifiable {
				c.addErr(relPath, 0, line, col, defID, "WF-TOOL-012", "duplicate tool.Unverifiable option")
				continue
			}
			res.unverifiable = true
		case "IdempotencyKey":
			if !allowToolBindings {
				c.addErr(relPath, 0, line, col, defID, "WF-TOOL-012", "tool.IdempotencyKey is a per-tool binding and cannot be used in DefineTarget")
				continue
			}
			if res.hasIdemKeyFn {
				c.addErr(relPath, 0, line, col, defID, "WF-TOOL-012", "duplicate tool.IdempotencyKey option")
				continue
			}
			res.hasIdemKeyFn = true
			for _, sub := range optCall.Args[1:] {
				subCall, ok := sub.(*ast.CallExpr)
				if !ok || extractCallName(subCall.Fun) != "Retention" || len(subCall.Args) != 1 {
					c.addErr(relPath, 0, fset.Position(sub.Pos()).Line, 1, defID, "WF-TOOL-012", "IdempotencyKey only accepts tool.Retention(duration)")
					continue
				}
				if res.hasIdemRetention {
					c.addErr(relPath, 0, fset.Position(sub.Pos()).Line, 1, defID, "WF-TOOL-012", "duplicate tool.Retention option")
					continue
				}
				retMS, ok := evalDurationMSExpr(subCall.Args[0], info)
				if !ok || retMS < 1 || retMS > 31536000000 {
					c.addErr(relPath, 0, fset.Position(sub.Pos()).Line, 1, defID, "WF-TOOL-012", "tool.Retention must be a positive constant duration (<= 365d)")
					continue
				}
				res.hasIdemRetention = true
				res.idemRetentionMS = retMS
			}
		case "VerifyWith":
			if !allowToolBindings {
				c.addErr(relPath, 0, line, col, defID, "WF-TOOL-012", "tool.VerifyWith is a per-tool binding and cannot be used in DefineTarget")
				continue
			}
			if res.hasVerifyWith {
				c.addErr(relPath, 0, line, col, defID, "WF-TOOL-012", "duplicate tool.VerifyWith option")
				continue
			}
			if len(optCall.Args) != 1 {
				c.addErr(relPath, 0, line, col, defID, "WF-TOOL-012", "tool.VerifyWith requires 1 Reconcile handler argument")
				continue
			}
			res.hasVerifyWith = true
			res.verifyHandlerName = identName(optCall.Args[0])
			res.verifyHandlerPos = optCall.Args[0].Pos()
		default:
			c.addErr(relPath, 0, line, col, defID, "WF-TOOL-012", fmt.Sprintf("unknown target option %q", name))
		}
	}

	if res.unverifiable && (res.idemSupported || res.hasIdemKeyFn || res.hasVerifyWith) {
		c.addErr(relPath, 0, 0, 0, defID, "WF-TOOL-012", "tool.Unverifiable cannot be combined with idempotency keys or VerifyWith")
	}
	return res
}

func (c *compilerState) analyzeTool(pkg *packages.Package, fset *token.FileSet, dt discoveredTool, targetMetaByImport map[string]CompiledTargetMeta) CompiledToolMeta {
	bindingRel := fmt.Sprintf("internal/wayfoundrygen/bindings/tools/%s/%s/v%d", dt.namespace, dt.name, dt.major)
	extraToolTypes, extraToolConsts := discoverContractExports(dt.absDir, dt.major)
	meta := CompiledToolMeta{
		RelDir:                 dt.relDir,
		ImportPath:             pkg.PkgPath,
		PkgName:                pkg.Name,
		Namespace:              dt.namespace,
		NameSeg:                dt.name,
		Major:                  dt.major,
		BindingRel:             bindingRel,
		BindingPkg:             pkg.Name,
		ExportedContractTypes:  extraToolTypes,
		ExportedContractConsts: extraToolConsts,
	}

	// Check package-level restrictions (WF-COMPILER-004, WF-COMPILER-013)
	for i, file := range pkg.Syntax {
		relFile := c.toRelPath(pkg.CompiledGoFiles[i])
		base := filepath.Base(pkg.CompiledGoFiles[i])
		for _, imp := range file.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if imp.Name != nil && imp.Name.Name == "_" {
				c.addErr(relFile, 0, 0, 0, dt.toolID, "WF-COMPILER-004", "blank import is forbidden in tool package")
			}
			if strings.Contains(p, "/app/orchestrators/") || strings.Contains(p, "/app/tasks/") || strings.Contains(p, "/app/contexts/") || strings.Contains(p, "/wayfoundrygen") {
				c.addErr(relFile, 0, 0, 0, dt.toolID, "WF-COMPILER-013", fmt.Sprintf("tool package cannot import %q", p))
			}
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "init" {
				c.addErr(relFile, 0, 0, 0, dt.toolID, "WF-COMPILER-004", "init() is forbidden in tool package")
			}
			if base != "tool.go" {
				if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.VAR {
					c.addErr(relFile, 0, fset.Position(gd.Pos()).Line, 1, dt.toolID, "WF-COMPILER-004", "mutable package-level var is forbidden in tool package")
				}
			}
		}
	}

	// Check for exported Adapter interface
	if obj := pkg.Types.Scope().Lookup("Adapter"); obj != nil {
		if _, isIface := obj.Type().Underlying().(*types.Interface); isIface {
			meta.HasAdapter = true
		}
	}

	// Generate Input and Output contracts
	enumMap := schema.CollectPackageStringEnums(pkg.Types)
	enumLookup := func(n *types.Named) []string { return enumMap[n] }

	inContractID := fmt.Sprintf("%s/contract/tool/%s/%s/input/v%d", c.cfg.Application.ApplicationID, toKebab(dt.namespace), toKebab(dt.name), dt.major)
	outContractID := fmt.Sprintf("%s/contract/tool/%s/%s/output/v%d", c.cfg.Application.ApplicationID, toKebab(dt.namespace), toKebab(dt.name), dt.major)

	var inFields map[string]schema.FieldInfo
	if inObj := pkg.Types.Scope().Lookup("Input"); inObj != nil {
		gc, err := schema.GenerateFromType(inObj.Type(), contractURN(inContractID), dt.toolID+" Input", enumLookup)
		if err != nil {
			c.addErr(dt.relDir+"/contract.go", 0, 0, 0, dt.toolID, "WF-CONTRACT-002", err.Error())
		} else {
			inFields = gc.Fields
			c.recordContract(inContractID, "tool_input", gc)
		}
	} else {
		c.addErr(dt.relDir+"/contract.go", 0, 0, 0, dt.toolID, "WF-FILE-026", "missing exported Input struct")
	}

	if outObj := pkg.Types.Scope().Lookup("Output"); outObj != nil {
		gc, err := schema.GenerateFromType(outObj.Type(), contractURN(outContractID), dt.toolID+" Output", enumLookup)
		if err != nil {
			c.addErr(dt.relDir+"/contract.go", 0, 0, 0, dt.toolID, "WF-CONTRACT-002", err.Error())
		} else {
			c.recordContract(outContractID, "tool_output", gc)
		}
	} else {
		c.addErr(dt.relDir+"/contract.go", 0, 0, 0, dt.toolID, "WF-FILE-026", "missing exported Output struct")
	}

	// Find var Tool = tool.<Effect>[Input, Output](...) in tool.go
	var toolFile *ast.File
	var toolRelPath string
	for i, f := range pkg.Syntax {
		if filepath.Base(pkg.CompiledGoFiles[i]) == "tool.go" {
			toolFile = f
			toolRelPath = c.toRelPath(pkg.CompiledGoFiles[i])
			break
		}
	}
	if toolFile == nil {
		c.addErr(dt.relDir+"/tool.go", 0, 0, 0, dt.toolID, "WF-FILE-020", "missing tool.go")
		return meta
	}

	toolConsts := extractFileStringConsts(toolFile, pkg.TypesInfo)
	var toolSpec *ast.ValueSpec
	var toolDoc string
	var toolDeclNode ast.Node
	toolVarCount := 0
	for _, decl := range toolFile.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, sp := range gd.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, id := range vs.Names {
				if id.Name == "Tool" {
					toolVarCount++
					toolSpec = vs
					toolDeclNode = gd
					if vs.Doc != nil {
						toolDoc = strings.TrimSpace(vs.Doc.Text())
					} else if gd.Doc != nil {
						toolDoc = strings.TrimSpace(gd.Doc.Text())
					}
				} else {
					c.addErr(toolRelPath, 0, fset.Position(id.Pos()).Line, fset.Position(id.Pos()).Column, dt.toolID, "WF-COMPILER-004",
						fmt.Sprintf("unexpected package-level var %q in tool.go", id.Name))
				}
			}
		}
	}
	if toolVarCount != 1 || toolSpec == nil || len(toolSpec.Values) != 1 {
		c.addErr(toolRelPath, 0, 0, 0, dt.toolID, "WF-FILE-020", "tool.go must declare exactly one var Tool")
		return meta
	}

	call, ok := toolSpec.Values[0].(*ast.CallExpr)
	if !ok {
		c.addErr(toolRelPath, 0, 0, 0, dt.toolID, "WF-FILE-020", "var Tool must be initialized by a tool constructor call")
		return meta
	}

	ctorName := extractCallName(call.Fun)
	baseEffect := ""
	switch ctorName {
	case "Pure":
		baseEffect = "pure"
	case "Read":
		baseEffect = "read"
	case "Write":
		baseEffect = "write"
	case "Communicate":
		baseEffect = "communicate"
	case "Destroy":
		baseEffect = "destroy"
	default:
		c.addErr(toolRelPath, 0, fset.Position(call.Pos()).Line, fset.Position(call.Pos()).Column, dt.toolID, "WF-TOOL-001",
			fmt.Sprintf("invalid tool constructor %q", ctorName))
		return meta
	}

	effectSet := map[string]bool{baseEffect: true}
	if baseEffect == "destroy" {
		effectSet["write"] = true
	}

	var scopes []string
	var retryPolicy string
	var resolvedTarget *manifest.ToolTargetSpec
	hasPreview := false
	hasAlso := false
	hasRetryOpt := false
	hasTargetOpt := false
	toolImports := fileImportsMap(pkg, toolRelPath)

	// Inspect tool options (args[1:])
	for _, arg := range call.Args[1:] {
		optCall, ok := arg.(*ast.CallExpr)
		if !ok {
			c.addErr(toolRelPath, 0, fset.Position(arg.Pos()).Line, fset.Position(arg.Pos()).Column, dt.toolID, "WF-AUTHOR-032",
				"tool option must be a direct tool option constructor call")
			continue
		}
		optName := extractCallName(optCall.Fun)
		switch optName {
		case "Scope":
			if len(optCall.Args) != 1 {
				c.addErr(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-AUTHOR-035", "tool.Scope requires 1 string argument")
				continue
			}
			s, ok := evalStringExpr(optCall.Args[0], toolConsts)
			if !ok {
				c.addErr(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-FILE-021", "tool.Scope requires a literal or same-file constant string")
				continue
			}
			placeholders, err := canon.ValidateScopeTemplate(s)
			if err != nil {
				c.addErr(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-AUTHOR-035", err.Error())
				continue
			}
			// Verify placeholders name required scalar Input fields (WF-AUTHOR-035, WF-FILE-028).
			// Skip when Input contract generation already failed so we don't emit spurious cascading errors.
			if inFields != nil {
				for _, ph := range placeholders {
					fi, exists := inFields[ph]
					if !exists || !fi.Required {
						c.addErr(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-FILE-028",
							fmt.Sprintf("scope placeholder {%s} must name a required scalar Input field", ph))
					}
				}
			}
			scopes = append(scopes, s)
		case "Also":
			if hasAlso {
				c.addErr(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-AUTHOR-032", "duplicate tool.Also option")
			}
			hasAlso = true
			if baseEffect == "pure" {
				c.addErr(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-TOOL-013", "pure tool cannot combine with other effects")
			}
			for _, ea := range optCall.Args {
				effVal := evalEffectConst(ea, pkg.TypesInfo)
				if effVal == "" || effVal == "pure" {
					c.addErr(toolRelPath, 0, fset.Position(ea.Pos()).Line, 1, dt.toolID, "WF-TOOL-013", "invalid effect in tool.Also")
					continue
				}
				effectSet[effVal] = true
				if effVal == "destroy" {
					effectSet["write"] = true
				}
			}
		case "Idempotency":
			if hasRetryOpt || hasTargetOpt || baseEffect == "pure" {
				c.addErr(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-AUTHOR-036", "invalid or duplicate retry option")
			}
			hasRetryOpt = true
			retryPolicy = "idempotency_key"
		case "Reconcile":
			if hasRetryOpt || hasTargetOpt || baseEffect == "pure" {
				c.addErr(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-AUTHOR-036", "invalid or duplicate retry option")
			}
			hasRetryOpt = true
			retryPolicy = "reconcile"
		case "NeverAutoRetry":
			if hasRetryOpt || hasTargetOpt || baseEffect == "pure" {
				c.addErr(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-AUTHOR-036", "invalid or duplicate retry option")
			}
			hasRetryOpt = true
			retryPolicy = "never_auto_retry"
		case "Target":
			if hasTargetOpt || hasRetryOpt || baseEffect == "pure" {
				c.addErr(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-TOOL-012",
					"invalid, duplicate, or conflicting tool.Target option (cannot be used on pure tools or combined with legacy Idempotency/Reconcile/NeverAutoRetry)")
				continue
			}
			hasTargetOpt = true
			tArgs := optCall.Args
			var baseMeta *CompiledTargetMeta
			if len(tArgs) > 0 {
				if _, isCall := tArgs[0].(*ast.CallExpr); !isCall {
					if tm, ok := resolveTargetProfileRef(tArgs[0], toolImports, targetMetaByImport); ok {
						cp := tm
						baseMeta = &cp
						tArgs = tArgs[1:]
					} else {
						c.addErr(toolRelPath, 0, fset.Position(tArgs[0].Pos()).Line, 1, dt.toolID, "WF-TOOL-012",
							"first non-call argument to tool.Target must reference a declared app/targets/<name>.Target")
						continue
					}
				}
			}
			local := c.parseTargetProfileOptions(tArgs, pkg.TypesInfo, fset, toolRelPath, dt.toolID, true)
			if baseEffect == "read" && (local.hasIdemKeyFn || local.hasVerifyWith) {
				c.addErr(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-AUTHOR-036",
					"read tools use safe_retry and must not declare IdempotencyKey or VerifyWith")
			}

			// Merge base TargetProfile with tool-local overrides
			spec := &manifest.ToolTargetSpec{}
			overrideSet := map[string]bool{}
			if baseMeta != nil {
				spec.BaseTargetID = baseMeta.Record.TargetID
				spec.Consistency = baseMeta.Record.Consistency
				spec.SettleWindowMS = baseMeta.Record.SettleWindowMS
				spec.MaxReconcileAttempts = baseMeta.Record.MaxReconcileAttempts
				if baseMeta.Record.IdempotencyKeys != nil {
					cp := *baseMeta.Record.IdempotencyKeys
					spec.IdempotencyKeys = &cp
				}
				spec.Unverifiable = baseMeta.Record.Unverifiable
			}
			if local.hasConsistency {
				if baseMeta != nil && baseMeta.Record.Consistency != "" {
					overrideSet["consistency"] = true
				}
				spec.Consistency = local.consistency
				spec.SettleWindowMS = local.settleWindowMS
				spec.MaxReconcileAttempts = local.maxProbes
			}
			if local.hasIdemSupport {
				if baseMeta != nil && baseMeta.Record.IdempotencyKeys != nil {
					overrideSet["idempotency_keys"] = true
				}
				spec.IdempotencyKeys = &manifest.IdempotencyCapability{
					Supported:   local.idemSupported,
					RetentionMS: local.idemRetentionMS,
				}
			}
			if local.hasIdemRetention && !local.hasIdemSupport {
				if baseMeta != nil && baseMeta.Record.IdempotencyKeys != nil && baseMeta.Record.IdempotencyKeys.RetentionMS > 0 {
					overrideSet["idempotency_keys"] = true
				}
				if spec.IdempotencyKeys == nil {
					spec.IdempotencyKeys = &manifest.IdempotencyCapability{Supported: true}
				}
				spec.IdempotencyKeys.RetentionMS = local.idemRetentionMS
			}
			if local.unverifiable {
				spec.Unverifiable = true
				spec.IdempotencyKeys = &manifest.IdempotencyCapability{Supported: false}
			}

			// Safety checks for mutating tools referencing a shared base target
			isMutating := baseEffect != "pure" && baseEffect != "read"
			if isMutating {
				if baseMeta != nil && baseMeta.Record.IdempotencyKeys != nil && baseMeta.Record.IdempotencyKeys.Supported {
					// Base target supports idempotency keys; require explicit key fn OR explicit NoIdempotencyKeys / Unverifiable!
					if !local.hasIdemKeyFn && !(local.hasIdemSupport && !local.idemSupported) && !local.unverifiable {
						c.addErrWithHint(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-TOOL-012",
							fmt.Sprintf("tool targets %s (which supports idempotency keys) without declaring tool.IdempotencyKey(...)", baseMeta.Record.TargetID),
							"Supply tool.IdempotencyKey(fn) or explicitly override this endpoint with tool.NoIdempotencyKeys() or tool.Unverifiable().")
					}
				}
				if local.hasIdemKeyFn {
					if baseMeta != nil && (baseMeta.Record.IdempotencyKeys == nil || !baseMeta.Record.IdempotencyKeys.Supported) && !(local.hasIdemSupport && local.idemSupported) {
						c.addErrWithHint(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-TOOL-012",
							fmt.Sprintf("tool declares tool.IdempotencyKey(...) on target %s which does not declare SupportsIdempotencyKeys()", baseMeta.Record.TargetID),
							"Add tool.SupportsIdempotencyKeys(...) on the target or explicitly override on this tool.")
					}
					if spec.IdempotencyKeys == nil {
						spec.IdempotencyKeys = &manifest.IdempotencyCapability{Supported: true, RetentionMS: local.idemRetentionMS}
					} else {
						spec.IdempotencyKeys.Supported = true
					}
				}
				if local.hasVerifyWith {
					spec.Reconcilable = true
					if spec.Unverifiable {
						c.addErr(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-TOOL-012",
							"cannot combine tool.VerifyWith with an Unverifiable target")
					}
					if spec.Consistency == "eventual" && local.verifyHandlerName != "" {
						if absPos, callsAbs := checkFuncCallsAbsent(pkg, local.verifyHandlerName); callsAbs {
							p := fset.Position(absPos)
							c.addErrWithHint(c.toRelPath(p.Filename), p.Offset, p.Line, p.Column, dt.toolID, "WF-AUTHOR-043",
								fmt.Sprintf("reconcile handler %s must not return tool.Absent() for an eventually consistent target", local.verifyHandlerName),
								"On eventually consistent APIs, absence in a read lookup cannot prove a write failed. Return tool.ReconcilePending(...) while settling or tool.ReconcileUnknown(...) instead.")
						}
					}
				}
			}

			for k := range overrideSet {
				spec.Overrides = append(spec.Overrides, k)
			}
			sort.Strings(spec.Overrides)
			resolvedTarget = spec

			// Derive canonical retry_policy
			if baseEffect == "read" {
				retryPolicy = "safe_retry"
			} else if spec.Unverifiable {
				retryPolicy = "never_auto_retry"
			} else if local.hasIdemKeyFn {
				retryPolicy = "idempotency_key"
			} else if local.hasVerifyWith {
				retryPolicy = "reconcile"
			} else {
				retryPolicy = "never_auto_retry"
			}
		case "Preview":
			if hasPreview {
				c.addErr(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-AUTHOR-032", "duplicate tool.Preview option")
			}
			if baseEffect == "pure" {
				c.addErr(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-AUTHOR-032", "pure tool must not declare tool.Preview")
			}
			hasPreview = true
		default:
			c.addErr(toolRelPath, 0, fset.Position(optCall.Pos()).Line, 1, dt.toolID, "WF-AUTHOR-032", fmt.Sprintf("unknown tool option %q", optName))
		}
	}

	if len(scopes) == 0 {
		c.addErr(toolRelPath, 0, fset.Position(call.Pos()).Line, 1, dt.toolID, "WF-TOOL-004", "tool must declare at least one tool.Scope")
	}
	if baseEffect == "pure" && meta.HasAdapter {
		c.addErr(toolRelPath, 0, 0, 0, dt.toolID, "WF-AUTHOR-069", "pure tool must not declare an Adapter interface")
	}
	if (effectSet["destroy"] || effectSet["communicate"]) && !hasPreview {
		c.addErr(toolRelPath, 0, fset.Position(call.Pos()).Line, 1, dt.toolID, "WF-FILE-025", "destroy and communicate tools require tool.Preview")
	}

	var canonicalEffects []string
	for _, e := range []string{"pure", "read", "write", "communicate", "destroy"} {
		if effectSet[e] {
			canonicalEffects = append(canonicalEffects, e)
		}
	}
	if retryPolicy == "" {
		if baseEffect == "pure" || baseEffect == "read" {
			retryPolicy = "safe_retry"
		} else {
			retryPolicy = "never_auto_retry"
		}
	}
	approvalReq := effectSet["write"] || effectSet["communicate"] || effectSet["destroy"]

	srcLoc := c.makeSourceLocation(toolRelPath, fset, toolDeclNode)
	c.sourceMap[dt.toolID] = srcLoc

	meta.Record = manifest.ToolRecord{
		ToolID:           dt.toolID,
		MajorVersion:     dt.major,
		PublicContract:   manifest.BuildToolPublicContract(dt.major, canonicalEffects),
		Description:      truncateString(toolDoc, 512),
		Source:           srcLoc,
		InputSchema:      inContractID,
		OutputSchema:     outContractID,
		Effects:          canonicalEffects,
		ResourceScopes:   scopes,
		ApprovalRequired: approvalReq,
		RetryPolicy:      retryPolicy,
		Target:           resolvedTarget,
	}
	return meta
}

func (c *compilerState) analyzeGraph(
	pkg *packages.Package,
	fset *token.FileSet,
	dg discoveredGraph,
	toolMetaByImport map[string]CompiledToolMeta,
	graphIDByBindingImport map[string]string,
) CompiledGraphMeta {
	bindingRel := fmt.Sprintf("internal/wayfoundrygen/bindings/%s/%s/v%d", dg.catDir, dg.name, dg.major)
	extraGraphTypes, extraGraphConsts := discoverContractExports(dg.absDir, dg.major)
	meta := CompiledGraphMeta{
		RelDir:                 dg.relDir,
		ImportPath:             pkg.PkgPath,
		PkgName:                pkg.Name,
		NameSeg:                dg.name,
		CatDir:                 dg.catDir,
		Major:                  dg.major,
		BindingRel:             bindingRel,
		BindingPkg:             pkg.Name,
		ExportedContractTypes:  extraGraphTypes,
		ExportedContractConsts: extraGraphConsts,
	}

	// Enforce import and package-level restrictions (WF-FILE-005, WF-FILE-013, WF-COMPILER-004..005)
	var graphFile *ast.File
	var graphRelPath string
	handlerFuncs := make(map[string]*ast.FuncDecl)
	handlerFiles := make(map[string]string)

	for i, file := range pkg.Syntax {
		fullPath := pkg.CompiledGoFiles[i]
		relFile := c.toRelPath(fullPath)
		base := filepath.Base(fullPath)
		if base == "graph.go" {
			graphFile = file
			graphRelPath = relFile
		}
		for _, imp := range file.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if imp.Name != nil && imp.Name.Name == "_" {
				c.addErr(relFile, 0, fset.Position(imp.Pos()).Line, 1, dg.graphID, "WF-COMPILER-004", "blank import is forbidden in graph package")
			}
			if forbiddenGraphImports[p] {
				c.addErr(relFile, 0, fset.Position(imp.Pos()).Line, 1, dg.graphID, "WF-FILE-013", fmt.Sprintf("forbidden import %q in graph package", p))
			}
			// Reject direct imports of tool/child implementation packages (WF-FILE-005)
			if strings.HasPrefix(p, c.modPath+"/app/tools/") ||
				strings.HasPrefix(p, c.modPath+"/app/orchestrators/") ||
				strings.HasPrefix(p, c.modPath+"/app/tasks/") ||
				strings.HasPrefix(p, c.modPath+"/app/contexts/") {
				c.addErr(relFile, 0, fset.Position(imp.Pos()).Line, 1, dg.graphID, "WF-FILE-005",
					fmt.Sprintf("graph package must import %q via internal/wayfoundrygen/bindings, not implementation package", p))
			}
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok {
				if fn.Name.Name == "init" {
					c.addErr(relFile, 0, fset.Position(fn.Pos()).Line, 1, dg.graphID, "WF-COMPILER-004", "init() is forbidden in graph package")
				}
				if fn.Recv == nil && ast.IsExported(fn.Name.Name) {
					handlerFuncs[fn.Name.Name] = fn
					handlerFiles[fn.Name.Name] = relFile
				}
				if base == "graph.go" {
					c.addErr(relFile, 0, fset.Position(fn.Pos()).Line, 1, dg.graphID, "WF-FILE-001", "graph.go must not contain handler implementations")
				}
			}
			if base != "graph.go" {
				if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.VAR {
					c.addErr(relFile, 0, fset.Position(gd.Pos()).Line, 1, dg.graphID, "WF-COMPILER-004", "mutable package-level var is forbidden in graph package")
				}
			}
		}
		c.checkForbiddenTimeCalls(file, pkg.TypesInfo, fset, relFile, dg.graphID)
	}

	if graphFile == nil {
		c.addErr(dg.relDir+"/graph.go", 0, 0, 0, dg.graphID, "WF-CONVENTION-004", "missing graph.go")
		return meta
	}

	// Generate Input, State, Output contracts
	enumMap := schema.CollectPackageStringEnums(pkg.Types)
	enumLookup := func(n *types.Named) []string { return enumMap[n] }

	inContractID := fmt.Sprintf("%s/contract/%s/%s/input/v%d", c.baseCfg.Application.ApplicationID, dg.category, toKebab(dg.name), dg.major)
	stContractID := fmt.Sprintf("%s/contract/%s/%s/state/v%d", c.baseCfg.Application.ApplicationID, dg.category, toKebab(dg.name), dg.major)
	outContractID := fmt.Sprintf("%s/contract/%s/%s/output/v%d", c.baseCfg.Application.ApplicationID, dg.category, toKebab(dg.name), dg.major)

	var inContract, stContract *schema.GeneratedContract
	var inErrMsg string
	contractFailed := false
	if obj := pkg.Types.Scope().Lookup("Input"); obj != nil {
		gc, err := schema.GenerateFromType(obj.Type(), contractURN(inContractID), dg.graphID+" Input", enumLookup)
		if err != nil {
			inErrMsg = err.Error()
			contractFailed = true
			pos := fset.Position(obj.Pos())
			c.addErr(c.toRelPath(pos.Filename), pos.Offset, pos.Line, pos.Column, dg.graphID, "WF-CONTRACT-002", "Input: "+err.Error())
		} else {
			inContract = gc
			c.recordContract(inContractID, "graph_input", gc)
		}
	} else {
		contractFailed = true
		c.addErr(dg.relDir+"/contract.go", 0, 0, 0, dg.graphID, "WF-FILE-006", "missing exported Input struct")
	}

	if obj := pkg.Types.Scope().Lookup("State"); obj != nil {
		gc, err := schema.GenerateFromType(obj.Type(), contractURN(stContractID), dg.graphID+" State", enumLookup)
		if err != nil {
			contractFailed = true
			if err.Error() != inErrMsg {
				pos := fset.Position(obj.Pos())
				c.addErr(c.toRelPath(pos.Filename), pos.Offset, pos.Line, pos.Column, dg.graphID, "WF-CONTRACT-002", "State: "+err.Error())
			}
		} else {
			stContract = gc
			c.recordContract(stContractID, "graph_state", gc)
		}
	} else {
		contractFailed = true
		c.addErr(dg.relDir+"/contract.go", 0, 0, 0, dg.graphID, "WF-FILE-006", "missing exported State struct")
	}

	if obj := pkg.Types.Scope().Lookup("Output"); obj != nil {
		gc, err := schema.GenerateFromType(obj.Type(), contractURN(outContractID), dg.graphID+" Output", enumLookup)
		if err != nil {
			contractFailed = true
			pos := fset.Position(obj.Pos())
			c.addErr(c.toRelPath(pos.Filename), pos.Offset, pos.Line, pos.Column, dg.graphID, "WF-CONTRACT-002", "Output: "+err.Error())
		} else {
			c.recordContract(outContractID, "graph_output", gc)
		}
	} else {
		contractFailed = true
		c.addErr(dg.relDir+"/contract.go", 0, 0, 0, dg.graphID, "WF-FILE-006", "missing exported Output struct")
	}

	// Parse var Graph = flow.<Category>[Input, State, Output](...)
	graphConsts := extractFileStringConsts(graphFile, pkg.TypesInfo)
	graphIntConsts := extractFileIntConsts(graphFile, pkg.TypesInfo)
	var graphSpec *ast.ValueSpec
	var graphDoc string
	var graphDeclNode ast.Node
	graphVarCount := 0
	for _, decl := range graphFile.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, sp := range gd.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, id := range vs.Names {
				if id.Name == "Graph" {
					graphVarCount++
					graphSpec = vs
					graphDeclNode = gd
					if vs.Doc != nil {
						graphDoc = strings.TrimSpace(vs.Doc.Text())
					} else if gd.Doc != nil {
						graphDoc = strings.TrimSpace(gd.Doc.Text())
					}
				} else {
					c.addErr(graphRelPath, 0, fset.Position(id.Pos()).Line, 1, dg.graphID, "WF-FILE-001",
						fmt.Sprintf("unexpected package-level var %q in graph.go", id.Name))
				}
			}
		}
	}
	if graphVarCount != 1 || graphSpec == nil || len(graphSpec.Values) != 1 {
		c.addErr(graphRelPath, 0, 0, 0, dg.graphID, "WF-DSL-002", "graph.go must declare exactly one var Graph")
		return meta
	}

	call, ok := graphSpec.Values[0].(*ast.CallExpr)
	if !ok {
		c.addErr(graphRelPath, 0, 0, 0, dg.graphID, "WF-DSL-001", "var Graph must be initialized by flow.Orchestrator/Task/ContextGraph")
		return meta
	}
	c.graphDeclLocs[dg.graphID] = makeASTLoc(graphRelPath, fset, call.Pos())

	ctorName := extractCallName(call.Fun)
	expectedCtor := map[string]string{
		"orchestrator": "Orchestrator",
		"task":         "Task",
		"context":      "ContextGraph",
	}[dg.category]
	if ctorName != expectedCtor {
		c.addErr(graphRelPath, 0, fset.Position(call.Pos()).Line, 1, dg.graphID, "WF-FILE-002",
			fmt.Sprintf("constructor flow.%s does not match directory category %s (expected flow.%s)", ctorName, dg.category, expectedCtor))
	}

	// Build import alias -> full package path map for graph.go
	graphImports := make(map[string]string)
	for _, imp := range graphFile.Imports {
		p := strings.Trim(imp.Path.Value, `"`)
		alias := filepath.Base(p)
		if imp.Name != nil {
			alias = imp.Name.Name
		} else if pObj := pkg.Imports[p]; pObj != nil {
			alias = pObj.Name
		}
		graphImports[alias] = p
	}

	// Evaluate constructor arguments statically (WF-DSL-003..011)
	seenBlocks := make(map[string]bool)
	var declaredTools []string
	var declaredModels []string
	declaredGraphsSet := make(map[string]bool)
	limits := manifest.GraphLimits{
		WallClockMS: c.baseCfg.Limits.WallClockMS,
		Transitions: c.baseCfg.Limits.Transitions,
		ModelCalls:  c.baseCfg.Limits.ModelCalls,
		ToolCalls:   c.baseCfg.Limits.ToolCalls,
		Retries:     c.baseCfg.Limits.Retries,
		Concurrency: c.baseCfg.Limits.Concurrency,
	}

	var initSymbol string
	var entrySymbol string
	var nodeOrder []string
	nodeKindMap := make(map[string]string)
	nodeUsesGraph := make(map[string]string)
	nodeReducer := make(map[string]string)
	collectionSelectorSyms := make(map[string]bool)
	collectionItemSyms := make(map[string]bool)
	seenLoopIDs := make(map[string]bool)
	seenLoopHeaders := make(map[string]string)

	type rawEdge struct {
		from     string
		to       string
		outcomes []string
		routeKey string
		label    string
		pos      token.Pos
	}
	var rawEdges []rawEdge
	var parallelGroups []manifest.ParallelGroupRecord
	var collections []manifest.CollectionRecord
	var loops []manifest.LoopRecord

	recordNodeDeclLoc := func(sym string, pos token.Pos) {
		if sym == "" || !pos.IsValid() {
			return
		}
		nid := dg.graphID + "#" + flow.SymbolToSnake(sym)
		if _, exists := c.nodeDeclLocs[nid]; !exists {
			c.nodeDeclLocs[nid] = makeASTLoc(graphRelPath, fset, pos)
		}
	}

	addNode := func(sym, kind string) {
		if sym == "" {
			return
		}
		if _, exists := nodeKindMap[sym]; !exists {
			nodeOrder = append(nodeOrder, sym)
			nodeKindMap[sym] = kind
		} else if kind != "" && nodeKindMap[sym] == "deterministic" && kind != "deterministic" {
			nodeKindMap[sym] = kind
		} else if kind != "" && nodeKindMap[sym] != "" && nodeKindMap[sym] != kind && nodeKindMap[sym] != "deterministic" && kind != "deterministic" {
			// Same symbol used as incompatible node kinds (WF-FILE-014)
			c.addErr(graphRelPath, 0, 0, 0, dg.graphID, "WF-FILE-014",
				fmt.Sprintf("handler symbol %s used as conflicting node kinds %s and %s", sym, nodeKindMap[sym], kind))
		}
	}

	// Parse a node expression (Identifier, flow.Finish(X), flow.Router(X), flow.Join(X), flow.Approve(X), flow.Call(M, child.V1)[.Reduce(R)])
	parseNodeExpr := func(expr ast.Expr) string {
		switch e := expr.(type) {
		case *ast.Ident:
			addNode(e.Name, "deterministic")
			recordNodeDeclLoc(e.Name, e.Pos())
			return e.Name
		case *ast.CallExpr:
			name := extractCallName(e.Fun)
			switch name {
			case "Finish":
				if len(e.Args) == 1 {
					if id, ok := e.Args[0].(*ast.Ident); ok {
						addNode(id.Name, "finish")
						recordNodeDeclLoc(id.Name, e.Pos())
						return id.Name
					}
				}
			case "Router":
				if len(e.Args) == 1 {
					if id, ok := e.Args[0].(*ast.Ident); ok {
						addNode(id.Name, "router")
						recordNodeDeclLoc(id.Name, e.Pos())
						return id.Name
					}
				}
			case "Join":
				if len(e.Args) == 1 {
					if id, ok := e.Args[0].(*ast.Ident); ok {
						addNode(id.Name, "join")
						recordNodeDeclLoc(id.Name, e.Pos())
						return id.Name
					}
				}
			case "Approve":
				if len(e.Args) == 1 {
					if id, ok := e.Args[0].(*ast.Ident); ok {
						addNode(id.Name, "approval")
						recordNodeDeclLoc(id.Name, e.Pos())
						return id.Name
					}
				}
			case "Call":
				if len(e.Args) == 2 {
					mapperID, ok1 := e.Args[0].(*ast.Ident)
					childID := resolveGraphRef(e.Args[1], graphImports, graphIDByBindingImport)
					if ok1 && childID != "" {
						addNode(mapperID.Name, "subgraph")
						recordNodeDeclLoc(mapperID.Name, e.Pos())
						nodeUsesGraph[mapperID.Name] = childID
						declaredGraphsSet[childID] = true
						c.callGraphLocs[dg.graphID+"|"+childID] = makeASTLoc(graphRelPath, fset, e.Pos())
						return mapperID.Name
					}
				}
			case "Reduce":
				// flow.Call(Mapper, child.V1).Reduce(Reducer)
				if sel, ok := e.Fun.(*ast.SelectorExpr); ok {
					if innerCall, ok := sel.X.(*ast.CallExpr); ok && extractCallName(innerCall.Fun) == "Call" && len(innerCall.Args) == 2 {
						mapperID, ok1 := innerCall.Args[0].(*ast.Ident)
						childID := resolveGraphRef(innerCall.Args[1], graphImports, graphIDByBindingImport)
						if ok1 && childID != "" {
							addNode(mapperID.Name, "subgraph")
							recordNodeDeclLoc(mapperID.Name, innerCall.Pos())
							nodeUsesGraph[mapperID.Name] = childID
							declaredGraphsSet[childID] = true
							c.callGraphLocs[dg.graphID+"|"+childID] = makeASTLoc(graphRelPath, fset, innerCall.Pos())
							if len(e.Args) == 1 {
								if redID, ok := e.Args[0].(*ast.Ident); ok {
									nodeReducer[mapperID.Name] = flow.SymbolToSnake(redID.Name)
								}
							}
							return mapperID.Name
						}
					}
				}
			}
		}
		c.addErr(graphRelPath, 0, fset.Position(expr.Pos()).Line, 1, dg.graphID, "WF-DSL-005",
			"unsupported node declaration expression")
		return ""
	}

	for _, arg := range call.Args {
		// Unwrap chained method calls on Parallel/Collection/Loop
		chain := flattenMethodChain(arg)
		if len(chain) == 0 {
			c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-DSL-005", "invalid graph constructor argument")
			continue
		}
		rootName := extractCallName(chain[0].Fun)
		switch rootName {
		case "Uses":
			if seenBlocks["Uses"] {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-DSL-004", "duplicate flow.Uses block")
			}
			seenBlocks["Uses"] = true
			seenTools := make(map[string]bool)
			for _, ta := range chain[0].Args {
				tid := resolveToolRef(ta, graphImports, toolMetaByImport)
				if tid == "" {
					c.addErr(graphRelPath, 0, fset.Position(ta.Pos()).Line, 1, dg.graphID, "WF-AUTHOR-007", "flow.Uses requires generated tool.Ref values")
					continue
				}
				if seenTools[tid] {
					c.addErr(graphRelPath, 0, fset.Position(ta.Pos()).Line, 1, dg.graphID, "WF-AUTHOR-007", fmt.Sprintf("duplicate tool %s in flow.Uses", tid))
					continue
				}
				seenTools[tid] = true
				c.usesToolLocs[dg.graphID+"|"+tid] = makeASTLoc(graphRelPath, fset, ta.Pos())
				declaredTools = append(declaredTools, tid)
			}

		case "Models":
			if seenBlocks["Models"] {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-DSL-004", "duplicate flow.Models block")
			}
			seenBlocks["Models"] = true
			seenM := make(map[string]bool)
			for _, ma := range chain[0].Args {
				s, ok := evalStringExpr(ma, graphConsts)
				if !ok || s == "" {
					c.addErr(graphRelPath, 0, fset.Position(ma.Pos()).Line, 1, dg.graphID, "WF-AUTHOR-007", "flow.Models requires nonempty literal profile names")
					continue
				}
				if seenM[s] {
					c.addErr(graphRelPath, 0, fset.Position(ma.Pos()).Line, 1, dg.graphID, "WF-AUTHOR-007", fmt.Sprintf("duplicate model profile %q", s))
					continue
				}
				seenM[s] = true
				declaredModels = append(declaredModels, s)
			}

		case "Limits":
			if seenBlocks["Limits"] {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-DSL-004", "duplicate flow.Limits block")
			}
			seenBlocks["Limits"] = true
			if len(chain[0].Args) == 1 {
				c.applyLimitSetExpr(chain[0].Args[0], graphIntConsts, &limits, graphRelPath, fset, dg.graphID)
			}

		case "Init":
			if seenBlocks["Init"] {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-AUTHOR-058", "duplicate flow.Init block")
			}
			seenBlocks["Init"] = true
			if len(chain[0].Args) == 1 {
				if id, ok := chain[0].Args[0].(*ast.Ident); ok {
					initSymbol = id.Name
					addNode(id.Name, "init")
				}
			}

		case "Nodes":
			if seenBlocks["Nodes"] {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-DSL-004", "duplicate flow.Nodes block")
			}
			seenBlocks["Nodes"] = true
			for _, na := range chain[0].Args {
				parseNodeExpr(na)
			}

		case "Chain":
			if seenBlocks["Chain"] || seenBlocks["Edges"] {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-DSL-004", "duplicate or combined Chain/Edges block")
			}
			seenBlocks["Chain"] = true
			var prev string
			for idx, step := range chain[0].Args {
				sym := parseNodeExpr(step)
				if idx == 0 {
					entrySymbol = sym
				}
				if prev != "" && sym != "" {
					rawEdges = append(rawEdges, rawEdge{from: prev, to: sym, outcomes: []string{"succeeded"}, pos: step.Pos()})
				}
				prev = sym
			}

		case "Edges":
			if seenBlocks["Chain"] || seenBlocks["Edges"] {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-DSL-004", "duplicate or combined Chain/Edges block")
			}
			seenBlocks["Edges"] = true
			startCount := 0
			for _, ea := range chain[0].Args {
				eChain := flattenMethodChain(ea)
				if len(eChain) == 0 {
					continue
				}
				eRoot := extractCallName(eChain[0].Fun)
				switch eRoot {
				case "StartAt":
					startCount++
					if len(eChain[0].Args) == 1 {
						entrySymbol = parseNodeExpr(eChain[0].Args[0])
					}
				case "Edge":
					if len(eChain[0].Args) != 2 {
						continue
					}
					fromSym := parseNodeExpr(eChain[0].Args[0])
					toSym := parseNodeExpr(eChain[0].Args[1])
					re := rawEdge{from: fromSym, to: toSym, outcomes: []string{"succeeded"}, pos: ea.Pos()}
					for _, mod := range eChain[1:] {
						mName := extractCallName(mod.Fun)
						switch mName {
						case "OnOutcome":
							if len(mod.Args) == 1 {
								if s, ok := evalStringExpr(mod.Args[0], graphConsts); ok {
									re.outcomes = []string{s}
								}
							}
						case "OnOutcomes":
							var outs []string
							for _, oa := range mod.Args {
								if s, ok := evalStringExpr(oa, graphConsts); ok {
									outs = append(outs, s)
								}
							}
							if len(outs) > 0 {
								re.outcomes = outs
							}
						case "Route":
							if len(mod.Args) == 1 {
								if s, ok := evalStringExpr(mod.Args[0], graphConsts); ok {
									re.outcomes = []string{"route"}
									re.routeKey = s
								}
							}
						case "Default":
							re.outcomes = []string{"default"}
						case "Label":
							if len(mod.Args) == 1 {
								if s, ok := evalStringExpr(mod.Args[0], graphConsts); ok {
									re.label = s
								}
							}
						}
					}
					rawEdges = append(rawEdges, re)
				default:
					c.addErr(graphRelPath, 0, fset.Position(ea.Pos()).Line, 1, dg.graphID, "WF-DSL-005", fmt.Sprintf("unknown edge declaration %q", eRoot))
				}
			}
			if startCount != 1 {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-FLOW-001",
					fmt.Sprintf("flow.Edges must contain exactly one flow.StartAt, got %d", startCount))
			}

		case "Parallel":
			if len(chain[0].Args) < 4 {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-AUTHOR-018", "flow.Parallel requires name, fork, and at least 2 branches")
				continue
			}
			pName, ok := evalStringExpr(chain[0].Args[0], graphConsts)
			if !ok || !snakeNameRe.MatchString(pName) {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-NAME-002", "parallel region name must be lower_snake literal")
				continue
			}
			forkSym := parseNodeExpr(chain[0].Args[1])
			var branchSyms []string
			for _, ba := range chain[0].Args[2:] {
				branchSyms = append(branchSyms, parseNodeExpr(ba))
			}
			branchOutcomes := []string{"succeeded"}
			effectMode := "pure_or_read"
			joinSym := ""
			for _, mod := range chain[1:] {
				switch extractCallName(mod.Fun) {
				case "OnBranchOutcomes":
					branchOutcomes = nil
					for _, oa := range mod.Args {
						if s, ok := evalStringExpr(oa, graphConsts); ok {
							branchOutcomes = append(branchOutcomes, s)
						}
					}
				case "IndependentEffects":
					effectMode = "declared_independent"
				case "Join":
					if len(mod.Args) == 1 {
						if id, ok := mod.Args[0].(*ast.Ident); ok {
							joinSym = id.Name
							addNode(joinSym, "join")
						} else {
							joinSym = parseNodeExpr(mod.Args[0])
						}
					}
				}
			}
			if joinSym == "" {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-AUTHOR-018", "flow.Parallel must declare .Join(handler)")
				continue
			}
			branchIDs := make([]string, len(branchSyms))
			for idx, bs := range branchSyms {
				branchIDs[idx] = dg.graphID + "#" + flow.SymbolToSnake(bs)
				rawEdges = append(rawEdges, rawEdge{from: forkSym, to: bs, outcomes: []string{"succeeded"}})
				rawEdges = append(rawEdges, rawEdge{from: bs, to: joinSym, outcomes: branchOutcomes})
			}
			parallelGroups = append(parallelGroups, manifest.ParallelGroupRecord{
				GroupID:          dg.graphID + "#parallel/" + pName,
				ForkNode:         dg.graphID + "#" + flow.SymbolToSnake(forkSym),
				BranchEntryNodes: branchIDs,
				JoinNode:         dg.graphID + "#" + flow.SymbolToSnake(joinSym),
				EffectMode:       effectMode,
				Mode:             "isolated",
			})

		case "Collection":
			if len(chain[0].Args) != 4 {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-AUTHOR-020", "flow.Collection requires name, selectFn, keyFn, itemFn")
				continue
			}
			cName, ok := evalStringExpr(chain[0].Args[0], graphConsts)
			if !ok || !snakeNameRe.MatchString(cName) {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-NAME-002", "collection name must be lower_snake literal")
				continue
			}
			selSym := identName(chain[0].Args[1])
			keySym := identName(chain[0].Args[2])
			itemSym := identName(chain[0].Args[3])
			addNode(selSym, "deterministic")
			addNode(itemSym, "deterministic")
			collectionSelectorSyms[selSym] = true
			collectionItemSyms[itemSym] = true
			maxItems := int64(256)
			effectMode := "pure_or_read"
			joinSym := ""
			var branchOutcomes []string
			for _, mod := range chain[1:] {
				switch extractCallName(mod.Fun) {
				case "Max":
					if len(mod.Args) == 1 {
						if v, ok := evalIntExpr(mod.Args[0], graphIntConsts); ok {
							maxItems = v
						}
					}
				case "IndependentEffects":
					effectMode = "declared_independent"
				case "OnBranchOutcomes":
					branchOutcomes = nil
					for _, oa := range mod.Args {
						if ov, ok := evalStringExpr(oa, graphConsts); ok {
							switch ov {
							case "succeeded", "empty", "failed", "partially_completed", "outcome_unknown":
								branchOutcomes = append(branchOutcomes, ov)
							default:
								c.addErr(graphRelPath, 0, fset.Position(oa.Pos()).Line, 1, dg.graphID, "WF-DSL-009", fmt.Sprintf("invalid collection OnBranchOutcomes value %q", ov))
							}
						} else {
							c.addErr(graphRelPath, 0, fset.Position(oa.Pos()).Line, 1, dg.graphID, "WF-DSL-009", "OnBranchOutcomes requires string literal outcomes")
						}
					}
				case "Join":
					if len(mod.Args) == 1 {
						joinSym = identName(mod.Args[0])
						addNode(joinSym, "join")
					}
				}
			}
			if joinSym == "" || maxItems < 1 || maxItems > 256 {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-DSL-009", "flow.Collection requires valid Max (1..256) and Join")
				continue
			}
			if len(branchOutcomes) == 1 && branchOutcomes[0] == "succeeded" {
				branchOutcomes = nil // canonical default omitted from manifest
			}
			collections = append(collections, manifest.CollectionRecord{
				CollectionID:   cName,
				Selector:       dg.graphID + "#" + flow.SymbolToSnake(selSym),
				Key:            dg.graphID + "#" + flow.SymbolToSnake(keySym),
				Item:           dg.graphID + "#" + flow.SymbolToSnake(itemSym),
				Join:           dg.graphID + "#" + flow.SymbolToSnake(joinSym),
				MaxItems:       maxItems,
				EffectMode:     effectMode,
				BranchOutcomes: branchOutcomes,
			})

		case "Loop":
			if len(chain[0].Args) != 1 {
				continue
			}
			lName, ok := evalStringExpr(chain[0].Args[0], graphConsts)
			if !ok || !snakeNameRe.MatchString(lName) {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-NAME-002", "loop name must be lower_snake literal")
				continue
			}
			headerSym := ""
			var maxVisits int64
			for _, mod := range chain[1:] {
				switch extractCallName(mod.Fun) {
				case "Header":
					if len(mod.Args) == 1 {
						headerSym = identName(mod.Args[0])
					}
				case "MaxVisits":
					if len(mod.Args) == 1 {
						if v, ok := evalIntExpr(mod.Args[0], graphIntConsts); ok {
							maxVisits = v
						}
					}
				}
			}
			if headerSym == "" || maxVisits < 1 || maxVisits > 256 {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-AUTHOR-023",
					fmt.Sprintf("loop %q requires Header and MaxVisits in 1..256", lName))
				continue
			}
			headerNodeID := dg.graphID + "#" + flow.SymbolToSnake(headerSym)
			if seenLoopIDs[lName] {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-FLOW-002",
					fmt.Sprintf("duplicate flow.Loop name %q in graph %s", lName, dg.graphID))
				continue
			}
			seenLoopIDs[lName] = true
			if prevLoop, dup := seenLoopHeaders[headerNodeID]; dup {
				c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-FLOW-006",
					fmt.Sprintf("loop %q and loop %q share the same header %s", prevLoop, lName, headerSym))
				continue
			}
			seenLoopHeaders[headerNodeID] = lName
			c.loopLocs[dg.graphID+"|"+lName] = makeASTLoc(graphRelPath, fset, arg.Pos())
			loops = append(loops, manifest.LoopRecord{
				LoopID:    lName,
				Header:    headerNodeID,
				MaxVisits: maxVisits,
			})

		default:
			c.addErr(graphRelPath, 0, fset.Position(arg.Pos()).Line, 1, dg.graphID, "WF-DSL-005",
				fmt.Sprintf("unknown graph constructor argument %q", rootName))
		}
	}

	if !seenBlocks["Chain"] && !seenBlocks["Edges"] {
		c.addErr(graphRelPath, 0, 0, 0, dg.graphID, "WF-DSL-004", "graph must declare either flow.Chain or flow.Edges")
		return meta
	}

	// Handle initialization (WF-AUTHOR-058..060)
	var initRec manifest.InitializationRecord
	effectiveEntry := entrySymbol
	if initSymbol != "" {
		initRec = manifest.InitializationRecord{
			Mode: "explicit",
			Node: dg.graphID + "#" + flow.SymbolToSnake(initSymbol),
		}
		if entrySymbol != "" && entrySymbol != initSymbol {
			// Prepend edge from init -> entry
			rawEdges = append([]rawEdge{{from: initSymbol, to: entrySymbol, outcomes: []string{"succeeded"}}}, rawEdges...)
		}
		effectiveEntry = initSymbol
		// Ensure initSymbol is first in nodeOrder (WF-AUTHOR-050)
		nodeOrder = moveToFront(nodeOrder, initSymbol)
	} else if !contractFailed {
		// Prove generated initialization (WF-AUTHOR-059)
		mappings, err := proveAutoInit(inContract, stContract)
		if err != nil {
			c.addErr(graphRelPath, 0, 0, 0, dg.graphID, "WF-AUTHOR-059", err.Error())
		}
		initRec = manifest.InitializationRecord{
			Mode:     "generated",
			Mappings: mappings,
		}
	}

	// Build NodeRecords by inspecting each handler AST for tool.Call, model.Structured, artifact.Commit*
	var nodeRecords []manifest.NodeRecord
	var terminalNodes []string
	declaredToolSet := make(map[string]bool)
	for _, tid := range declaredTools {
		declaredToolSet[tid] = true
	}
	declaredModelSet := make(map[string]bool)
	for _, mp := range declaredModels {
		declaredModelSet[mp] = true
	}

	// Index all same-package functions/methods so static handler analysis traces helper calls (WF-AUTHOR-017, WF-TOOL-007, WF-DSL-011).
	pkgFuncs := make(map[*types.Func]pkgFuncEntry)
	if pkg.TypesInfo != nil {
		for _, f := range pkg.Syntax {
			fPath := fset.Position(f.Pos()).Filename
			fRel, _ := filepath.Rel(c.absRoot, fPath)
			fRel = filepath.ToSlash(fRel)
			fImp := fileImportsMap(pkg, fRel)
			for _, decl := range f.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok || fd.Name == nil {
					continue
				}
				if obj, ok := pkg.TypesInfo.Defs[fd.Name].(*types.Func); ok && obj != nil {
					pkgFuncs[obj] = pkgFuncEntry{decl: fd, imports: fImp}
				}
			}
		}
	}

	nodeTools := make(map[string][]string)
	seenNodeSnakes := make(map[string]string)
	for _, sym := range nodeOrder {
		snake := flow.SymbolToSnake(sym)
		if prev, dup := seenNodeSnakes[snake]; dup && prev != sym {
			c.addErr(graphRelPath, 0, 0, 0, dg.graphID, "WF-NAME-008",
				fmt.Sprintf("handler symbols %s and %s collide on canonical node name %q", prev, sym, snake))
			continue
		}
		seenNodeSnakes[snake] = sym
		if reservedSegs[snake] {
			c.addErr(graphRelPath, 0, 0, 0, dg.graphID, "WF-NAME-005", fmt.Sprintf("node name %q is reserved", snake))
		}

		nodeID := dg.graphID + "#" + snake
		kind := nodeKindMap[sym]
		fn := handlerFuncs[sym]
		hFile := handlerFiles[sym]
		if fn == nil {
			c.addErr(graphRelPath, 0, 0, 0, dg.graphID, "WF-AUTHOR-012", fmt.Sprintf("handler symbol %s not found in graph package", sym))
			continue
		}
		if !contractFailed {
			c.validateHandlerSignature(pkg, fset, dg.graphID, sym, kind, collectionSelectorSyms[sym], collectionItemSyms[sym], hFile, fn)
		}

		var nodeDesc string
		if fn.Doc != nil {
			nodeDesc = strings.TrimSpace(fn.Doc.Text())
		}
		srcLoc := c.makeSourceLocation(hFile, fset, fn)
		c.sourceMap[nodeID] = srcLoc

		nr := manifest.NodeRecord{
			NodeID:      nodeID,
			Kind:        kind,
			Description: truncateString(nodeDesc, 256),
			Source:      srcLoc,
			UsesGraph:   nodeUsesGraph[sym],
			Reducer:     nodeReducer[sym],
		}

		// Inspect handler body (and same-package helper functions) for tool/model/artifact/clock calls
		hImports := fileImportsMap(pkg, hFile)
		calls := inspectHandlerCalls(fn, pkg.TypesInfo, hImports, toolMetaByImport, pkgFuncs)
		if len(calls.tools) > 0 {
			nodeTools[nodeID] = calls.tools
		}

		if kind == "router" || kind == "join" || kind == "finish" || kind == "init" || kind == "approval" {
			if len(calls.tools) > 0 || len(calls.models) > 0 || calls.hasArtifact || calls.hasClockOrRand {
				c.addErr(hFile, 0, fset.Position(fn.Pos()).Line, 1, dg.graphID, "WF-AUTHOR-017",
					fmt.Sprintf("%s handler %s must be deterministic and effect-free", kind, sym))
			}
		}

		if len(calls.models) > 0 {
			if len(calls.models) > 1 || len(calls.tools) > 0 || calls.hasArtifact || calls.hasClockOrRand {
				c.addErr(hFile, 0, fset.Position(fn.Pos()).Line, 1, dg.graphID, "WF-AUTHOR-053",
					fmt.Sprintf("model node %s must contain exactly one model.Structured call and no tool/artifact/clock/random calls", sym))
			}
			mc := calls.models[0]
			if !declaredModelSet[mc.profile] {
				c.addErr(hFile, 0, fset.Position(fn.Pos()).Line, 1, dg.graphID, "WF-AUTHOR-052",
					fmt.Sprintf("model profile %q not declared in flow.Models", mc.profile))
			}
			nr.Kind = "model"
			nr.UsesModel = mc.profile
			c.analyzeModelNode(dg, pkg, &nr, snake, mc, enumLookup)
		} else if len(calls.tools) > 0 {
			nr.Kind = "tool"
			nr.UsesTool = calls.tools[0]
			for _, tid := range calls.tools {
				if !declaredToolSet[tid] {
					c.addErr(hFile, 0, fset.Position(fn.Pos()).Line, 1, dg.graphID, "WF-TOOL-007",
						fmt.Sprintf("tool %s invoked in %s is not declared in flow.Uses", tid, sym))
				}
			}
		} else if calls.hasArtifactCommit {
			nr.Kind = "artifact"
		}

		if nr.Kind == "finish" {
			terminalNodes = append(terminalNodes, nodeID)
		}
		nodeRecords = append(nodeRecords, nr)
	}

	// Flag orphan prompt_*.md.tmpl files inside the graph directory that do not correspond to any model node.
	usedPrompts := make(map[string]bool)
	for _, nr := range nodeRecords {
		if nr.PromptSource != nil && nr.PromptSource.Path != "" {
			usedPrompts[filepath.Base(nr.PromptSource.Path)] = true
		}
	}
	if dirEntries, rerr := os.ReadDir(dg.absDir); rerr == nil {
		for _, de := range dirEntries {
			if de.IsDir() {
				continue
			}
			name := de.Name()
			if strings.HasPrefix(name, "prompt_") && strings.HasSuffix(name, ".md.tmpl") && !usedPrompts[name] {
				c.addWarn(dg.relDir+"/"+name, 0, 1, 1, dg.graphID, "WF-FILE-016",
					fmt.Sprintf("orphan prompt template %q does not match any model-calling node in %s", name, dg.graphID))
			}
		}
	}

	// Enforce WF-DSL-011 statically: concurrent parallel branches / collection items invoking mutating tools
	// must declare .IndependentEffects() (including calls made via same-package helper functions).
	mutatingTools := make(map[string]bool)
	for _, tm := range toolMetaByImport {
		for _, ef := range tm.Record.Effects {
			if ef == "write" || ef == "external_call" || ef == "destructive" {
				mutatingTools[tm.Record.ToolID] = true
				break
			}
		}
	}
	for _, pg := range parallelGroups {
		if pg.EffectMode == "declared_independent" {
			continue
		}
		for _, bID := range pg.BranchEntryNodes {
			for _, tid := range nodeTools[bID] {
				if mutatingTools[tid] {
					c.addErrWithHint(graphRelPath, 0, 0, 0, dg.graphID, "WF-DSL-011",
						fmt.Sprintf("parallel group %s branch %s invokes mutating tool %s without .IndependentEffects()", pg.GroupID, bID, tid),
						"Add .IndependentEffects() to flow.Parallel(...) after confirming branches target disjoint resource scopes.")
				}
			}
		}
	}
	for _, col := range collections {
		if col.EffectMode == "declared_independent" {
			continue
		}
		for _, tid := range nodeTools[col.Item] {
			if mutatingTools[tid] {
				c.addErrWithHint(graphRelPath, 0, 0, 0, dg.graphID, "WF-DSL-011",
					fmt.Sprintf("collection %s item handler %s invokes mutating tool %s without .IndependentEffects()", col.CollectionID, col.Item, tid),
					"Add .IndependentEffects() to flow.Collection(...) after confirming items target disjoint resource scopes.")
			}
		}
	}

	// Build EdgeRecords with canonical collision suffixes in declaration order (WF-NAME-009)
	edgePairCount := make(map[string]int)
	var edgeRecords []manifest.EdgeRecord
	for _, re := range rawEdges {
		fromSnake := flow.SymbolToSnake(re.from)
		toSnake := flow.SymbolToSnake(re.to)
		for _, on := range re.outcomes {
			baseKey := fromSnake + "_to_" + toSnake
			edgePairCount[baseKey]++
			edgeSuffix := baseKey
			if edgePairCount[baseKey] > 1 {
				edgeSuffix = fmt.Sprintf("%s_%d", baseKey, edgePairCount[baseKey])
			}
			edgeID := dg.graphID + "#edge/" + edgeSuffix
			if re.pos.IsValid() {
				c.edgeLocs[edgeID] = makeASTLoc(graphRelPath, fset, re.pos)
			}
			edgeRecords = append(edgeRecords, manifest.EdgeRecord{
				EdgeID:   edgeID,
				From:     dg.graphID + "#" + fromSnake,
				To:       dg.graphID + "#" + toSnake,
				On:       on,
				RouteKey: re.routeKey,
				Label:    re.label,
			})
		}
	}

	var declaredGraphs []string
	for cg := range declaredGraphsSet {
		declaredGraphs = append(declaredGraphs, cg)
	}
	sort.Strings(declaredGraphs)
	sort.Strings(declaredTools)
	sort.Strings(declaredModels)
	sort.Strings(terminalNodes)

	recPolicy := manifest.RecoveryPolicy{CheckpointPolicy: "node_boundaries", ResumePolicy: "pinned_definition"}
	if c.baseCfg.Durability == "L1" {
		recPolicy = manifest.RecoveryPolicy{CheckpointPolicy: "none", ResumePolicy: "restart_only"}
	}

	gSrcLoc := c.makeSourceLocation(graphRelPath, fset, graphDeclNode)
	c.sourceMap[dg.graphID] = gSrcLoc

	meta.Record = manifest.GraphRecord{
		GraphID:        dg.graphID,
		Category:       dg.category,
		MajorVersion:   dg.major,
		Description:    truncateString(graphDoc, 512),
		Source:         gSrcLoc,
		InputSchema:    inContractID,
		StateSchema:    stContractID,
		OutputSchema:   outContractID,
		EntryNode:      dg.graphID + "#" + flow.SymbolToSnake(effectiveEntry),
		TerminalNodes:  terminalNodes,
		Initialization: initRec,
		Nodes:          nodeRecords,
		Edges:          edgeRecords,
		ParallelGroups: parallelGroups,
		Collections:    collections,
		Loops:          loops,
		DeclaredGraphs: declaredGraphs,
		DeclaredTools:  declaredTools,
		DeclaredModels: declaredModels,
		Limits:         limits,
		Recovery:       recPolicy,
	}
	return meta
}

type modelCallInfo struct {
	profile      string
	viewType     types.Type
	responseType types.Type
}

type handlerCallInfo struct {
	tools             []string
	models            []modelCallInfo
	hasArtifact       bool
	hasArtifactCommit bool
	hasClockOrRand    bool
}

type pkgFuncEntry struct {
	decl    *ast.FuncDecl
	imports map[string]string
}

func inspectHandlerCalls(fn *ast.FuncDecl, info *types.Info, imports map[string]string, toolMetaByImport map[string]CompiledToolMeta, pkgFuncs map[*types.Func]pkgFuncEntry) handlerCallInfo {
	var out handlerCallInfo
	visited := make(map[*ast.FuncDecl]bool)
	inspectHandlerCallsRec(fn, info, imports, toolMetaByImport, pkgFuncs, visited, &out)
	return out
}

func inspectHandlerCallsRec(fn *ast.FuncDecl, info *types.Info, imports map[string]string, toolMetaByImport map[string]CompiledToolMeta, pkgFuncs map[*types.Func]pkgFuncEntry, visited map[*ast.FuncDecl]bool, out *handlerCallInfo) {
	if fn == nil || fn.Body == nil || visited[fn] {
		return
	}
	visited[fn] = true
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		ce, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		// Trace calls to same-package helper functions/methods so effects cannot hide behind helpers.
		if info != nil && len(pkgFuncs) > 0 {
			var targetObj types.Object
			switch fun := ce.Fun.(type) {
			case *ast.Ident:
				targetObj = info.Uses[fun]
			case *ast.SelectorExpr:
				if selObj, ok := info.Selections[fun]; ok && selObj != nil {
					targetObj = selObj.Obj()
				} else {
					targetObj = info.Uses[fun.Sel]
				}
			case *ast.IndexExpr:
				if id, ok := fun.X.(*ast.Ident); ok {
					targetObj = info.Uses[id]
				}
			case *ast.IndexListExpr:
				if id, ok := fun.X.(*ast.Ident); ok {
					targetObj = info.Uses[id]
				}
			}
			if tf, ok := targetObj.(*types.Func); ok && tf != nil {
				if entry, ok := pkgFuncs[tf]; ok {
					inspectHandlerCallsRec(entry.decl, info, entry.imports, toolMetaByImport, pkgFuncs, visited, out)
				}
			}
		}
		// Detect replay-safe ctx.Now / ctx.RandomUint64 (not time.Now which is caught globally by checkForbiddenTimeCalls)
		if sel, ok := ce.Fun.(*ast.SelectorExpr); ok {
			if sel.Sel.Name == "Now" || sel.Sel.Name == "RandomUint64" {
				if isFlowNodeContextCall(info, sel) {
					out.hasClockOrRand = true
				}
			}
			if pkgID, ok := sel.X.(*ast.Ident); ok {
				pkgPath := imports[pkgID.Name]
				if strings.HasSuffix(pkgPath, "/tool") && sel.Sel.Name == "Call" && len(ce.Args) >= 2 {
					if tid := resolveToolRef(ce.Args[1], imports, toolMetaByImport); tid != "" {
						out.tools = append(out.tools, tid)
					}
				}
				if strings.HasSuffix(pkgPath, "/artifact") {
					switch sel.Sel.Name {
					case "CommitJSON", "CommitBytes":
						out.hasArtifact = true
						out.hasArtifactCommit = true
					case "ReadJSON", "ReadBytes":
						out.hasArtifact = true
					}
				}
			}
		}
		// Detect model.Structured[V, O](ctx, "profile", view)
		if idx, ok := ce.Fun.(*ast.IndexListExpr); ok {
			if sel, ok := idx.X.(*ast.SelectorExpr); ok {
				if pkgID, ok := sel.X.(*ast.Ident); ok {
					pkgPath := imports[pkgID.Name]
					if strings.HasSuffix(pkgPath, "/model") && sel.Sel.Name == "Structured" && len(idx.Indices) == 2 && len(ce.Args) >= 2 {
						prof := ""
						if bl, ok := ce.Args[1].(*ast.BasicLit); ok && bl.Kind == token.STRING {
							prof, _ = strconv.Unquote(bl.Value)
						}
						vType := info.TypeOf(idx.Indices[0])
						oType := info.TypeOf(idx.Indices[1])
						out.models = append(out.models, modelCallInfo{
							profile:      prof,
							viewType:     vType,
							responseType: oType,
						})
					}
				}
			}
		}
		return true
	})
}

func normalizeGoCompilerErr(msg string) string {
	s := strings.TrimSpace(msg)
	if strings.HasPrefix(s, "-: ") {
		s = strings.TrimPrefix(s, "-: ")
	}
	// Strip leading "# <pkg>\n" header emitted by go list/build wrapper errors.
	if strings.HasPrefix(s, "# ") {
		if idx := strings.IndexByte(s, '\n'); idx >= 0 {
			s = strings.TrimSpace(s[idx+1:])
		}
	}
	// Normalize file path prefix (relative vs absolute, Windows \ vs /) to basename:line:col: message.
	if idx := strings.Index(s, ".go:"); idx >= 0 {
		prefix := strings.ReplaceAll(s[:idx+3], `\`, "/")
		rest := s[idx+3:]
		if slash := strings.LastIndexByte(prefix, '/'); slash >= 0 {
			prefix = prefix[slash+1:]
		}
		s = prefix + rest
	}
	return s
}

func normalizeGoCompilerErrLines(msg string) []string {
	raw := strings.ReplaceAll(msg, "\r\n", "\n")
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "-: ") {
		raw = strings.TrimPrefix(raw, "-: ")
	}
	lines := strings.Split(raw, "\n")
	out := make([]string, 0, len(lines))
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" || strings.HasPrefix(ln, "# ") {
			continue
		}
		out = append(out, normalizeGoCompilerErr(ln))
	}
	return out
}

func (c *compilerState) analyzeModelNode(dg discoveredGraph, pkg *packages.Package, nr *manifest.NodeRecord, nodeSnake string, mc modelCallInfo, enumLookup func(*types.Named) []string) {
	promptRel := dg.relDir + "/prompt_" + nodeSnake + ".md.tmpl"
	promptAbs := filepath.Join(c.absRoot, filepath.FromSlash(promptRel))
	rawPrompt, err := os.ReadFile(promptAbs)
	if err != nil {
		c.addErr(promptRel, 0, 0, 0, dg.graphID, "WF-FILE-016", fmt.Sprintf("missing required prompt template %s", promptRel))
		return
	}
	tmpl, err := prompt.Parse(rawPrompt)
	if err != nil {
		var pe *prompt.ParseError
		if errors.As(err, &pe) {
			c.addErr(promptRel, 0, pe.Line, pe.Column, dg.graphID, pe.RequirementID, pe.Message)
		} else {
			c.addErr(promptRel, 0, 1, 1, dg.graphID, "WF-FILE-017", err.Error())
		}
		return
	}
	c.promptSources[nr.NodeID] = tmpl.NormalizedSource

	lines := strings.Split(tmpl.NormalizedSource, "\n")
	endLine := len(lines)
	endCol := utf8.RuneCountInString(lines[len(lines)-1]) + 1
	nr.PromptSource = &manifest.SourceLocation{
		Path:        promptRel,
		StartLine:   1,
		StartColumn: 1,
		EndLine:     endLine,
		EndColumn:   endCol,
		Digest:      tmpl.Digest,
	}

	viewID := fmt.Sprintf("%s/contract/%s/%s/%s/view/v%d", c.cfg.Application.ApplicationID, dg.category, toKebab(dg.name), toKebab(nodeSnake), dg.major)
	respID := fmt.Sprintf("%s/contract/%s/%s/%s/response/v%d", c.cfg.Application.ApplicationID, dg.category, toKebab(dg.name), toKebab(nodeSnake), dg.major)

	if mc.viewType != nil {
		gc, err := schema.GenerateFromType(mc.viewType, contractURN(viewID), nr.NodeID+" Prompt View", enumLookup)
		if err != nil {
			c.addErr(nr.Source.Path, 0, nr.Source.StartLine, 1, dg.graphID, "WF-AUTHOR-052", err.Error())
		} else {
			c.recordContract(viewID, "model_view", gc)
			nr.ModelViewSchema = viewID
			// Validate every prompt template variable against view schema (WF-FILE-018, WF-MODEL-004)
			for _, ref := range tmpl.ReferencedPaths {
				if err := verifyPromptRef(gc.Schema, ref); err != nil {
					c.addErr(promptRel, 0, ref.Line, ref.Column, dg.graphID, "WF-FILE-018", err.Error())
				}
			}
		}
	}
	if mc.responseType != nil {
		gc, err := schema.GenerateFromType(mc.responseType, contractURN(respID), nr.NodeID+" Model Response", enumLookup)
		if err != nil {
			c.addErr(nr.Source.Path, 0, nr.Source.StartLine, 1, dg.graphID, "WF-AUTHOR-055", err.Error())
		} else {
			c.recordContract(respID, "model_response", gc)
			nr.ModelResponseSchema = respID
		}
	}
}

func verifyPromptRef(viewSchema map[string]any, ref prompt.FieldRef) error {
	// Resolve root
	cur := viewSchema
	if ref.Root != "view" {
		collPath := ref.ParentScopes[ref.Root]
		var err error
		cur, err = descendSchema(cur, collPath, true)
		if err != nil {
			return err
		}
	}
	target, err := descendSchema(cur, ref.Path, false)
	if err != nil {
		return fmt.Errorf("prompt variable %s.%s: %w", ref.Root, strings.Join(ref.Path, "."), err)
	}
	switch ref.Kind {
	case "bool":
		if target["type"] != "boolean" {
			return fmt.Errorf("prompt #if %s.%s must reference a boolean field", ref.Root, strings.Join(ref.Path, "."))
		}
	case "enum":
		enumVals, ok := target["enum"].([]string)
		if !ok {
			return fmt.Errorf("prompt #if %s.%s == %q must reference a declared string enum", ref.Root, strings.Join(ref.Path, "."), ref.EnumLiteral)
		}
		found := false
		for _, v := range enumVals {
			if v == ref.EnumLiteral {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("prompt #if literal %q is not a declared enum value of %s.%s", ref.EnumLiteral, ref.Root, strings.Join(ref.Path, "."))
		}
	case "each":
		if target["type"] != "array" {
			return fmt.Errorf("prompt #each %s.%s must reference a slice/array field", ref.Root, strings.Join(ref.Path, "."))
		}
	}
	return nil
}

func descendSchema(cur map[string]any, path []string, unwrapFinalArray bool) (map[string]any, error) {
	for i, seg := range path {
		if cur["type"] == "array" {
			if items, ok := cur["items"].(map[string]any); ok {
				cur = items
			}
		}
		props, ok := cur["properties"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("field %q has no properties", seg)
		}
		next, ok := props[seg].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("field %q does not exist in prompt view struct", seg)
		}
		cur = next
		if unwrapFinalArray && i == len(path)-1 && cur["type"] == "array" {
			if items, ok := cur["items"].(map[string]any); ok {
				cur = items
			}
		}
	}
	return cur, nil
}

func (c *compilerState) recordContract(contractID, kind string, gc *schema.GeneratedContract) {
	c.contractSchemas[contractID] = gc.SchemaJSON
	c.contracts = append(c.contracts, manifest.ContractRecord{
		ContractID: contractID,
		Kind:       kind,
		SchemaRef:  contractURN(contractID),
		Version:    "1.0.0",
		Digest:     gc.Digest,
	})
}

func (c *compilerState) deriveGraphPublicContracts(m *manifest.ApplicationManifest) {
	toolEffects := make(map[string][]string, len(m.Tools))
	for _, t := range m.Tools {
		toolEffects[t.ToolID] = t.Effects
	}
	graphByID := make(map[string]*manifest.GraphRecord, len(m.Graphs))
	for i := range m.Graphs {
		graphByID[m.Graphs[i].GraphID] = &m.Graphs[i]
	}

	var canUnknown func(gid string, seen map[string]bool) bool
	canUnknown = func(gid string, seen map[string]bool) bool {
		if seen[gid] {
			return false
		}
		seen[gid] = true
		g := graphByID[gid]
		if g == nil {
			return false
		}
		for _, tid := range g.DeclaredTools {
			for _, eff := range toolEffects[tid] {
				if eff == "write" || eff == "communicate" || eff == "destroy" {
					return true
				}
			}
		}
		for _, cg := range g.DeclaredGraphs {
			if canUnknown(cg, seen) {
				return true
			}
		}
		return false
	}

	for i := range m.Graphs {
		g := &m.Graphs[i]
		outcomes := map[string]bool{
			"failed": true,
		}
		if len(g.TerminalNodes) > 0 {
			outcomes["succeeded"] = true
			outcomes["empty"] = true
		}
		if len(g.DeclaredTools) > 0 || len(g.DeclaredGraphs) > 0 {
			outcomes["partially_completed"] = true
		}
		if canUnknown(g.GraphID, map[string]bool{}) {
			outcomes["outcome_unknown"] = true
		}
		g.PublicContract = manifest.BuildGraphPublicContract(g.MajorVersion, outcomes)
	}
}

func (c *compilerState) checkReleaseRequirements(m *manifest.ApplicationManifest) {
	if !c.cfg.HasExplicitPolicies && c.cfg.Environment == "production" {
		c.addErr("config/policies.yaml", 0, 0, 0, "", "WF-CONVENTION-022", "production release requires config/policies.yaml")
	}
	var testPatterns []string
	for _, dg := range c.discGraphs {
		if _, err := os.Stat(filepath.Join(dg.absDir, "graph_test.go")); err != nil {
			c.addErr(dg.relDir+"/graph_test.go", 0, 0, 0, dg.graphID, "WF-CONVENTION-022", "release check requires graph_test.go")
		} else {
			testPatterns = append(testPatterns, "./"+dg.relDir)
		}
	}
	for _, dt := range c.discTools {
		if _, err := os.Stat(filepath.Join(dt.absDir, "tool_test.go")); err != nil {
			c.addErr(dt.relDir+"/tool_test.go", 0, 0, 0, dt.toolID, "WF-CONVENTION-022", "release check requires tool_test.go")
		} else {
			testPatterns = append(testPatterns, "./"+dt.relDir)
		}
	}
	// Type-check *_test.go files under --release so uncompilable tests fail WF-CONVENTION-022.
	if len(testPatterns) > 0 {
		tCfg := &packages.Config{
			Mode:  packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedTypes | packages.NeedTypesInfo,
			Dir:   c.absRoot,
			Tests: true,
			Env:   append(os.Environ(), "GOPROXY=off", "PWD="+c.absRoot),
		}
		if tpkgs, err := packages.Load(tCfg, testPatterns...); err != nil {
			c.addErr("app", 0, 0, 0, "", "WF-CONVENTION-022", fmt.Sprintf("failed to load test packages: %v", err))
		} else {
			seenErr := make(map[string]bool)
			for _, tp := range tpkgs {
				for _, pe := range tp.Errors {
					key := tp.PkgPath + "|" + pe.Error()
					if !seenErr[key] {
						seenErr[key] = true
						c.addErr(tp.PkgPath, 0, 0, 0, "", "WF-CONVENTION-022", "test compile error: "+pe.Error())
					}
				}
			}
		}
	}
	for _, t := range m.Tools {
		for _, sc := range t.ResourceScopes {
			if strings.Contains(sc, "todo") || strings.Contains(sc, "placeholder") {
				c.addErr(t.Source.Path, 0, t.Source.StartLine, 1, t.ToolID, "WF-CONVENTION-022",
					fmt.Sprintf("placeholder resource scope %q must be replaced before release", sc))
			}
		}
	}
}

func (c *compilerState) checkPolicyWarnings(m *manifest.ApplicationManifest) {
	if c.cfg != nil && c.cfg.Models != nil {
		for _, profName := range config.SortedKeys(c.cfg.Models.Profiles) {
			prof := c.cfg.Models.Profiles[profName]
			if _, ok := c.cfg.Application.ModelProviders[prof.Provider]; !ok {
				// Advisory warning only (not promoted to error by --release, since custom Go providers may be wired in code).
				c.diags = append(c.diags, Diagnostic{
					Path:          "config/models.yaml",
					RequirementID: "WF-MODEL-002",
					Severity:      "warning",
					Message:       fmt.Sprintf("model profile %q references provider %q which is not configured under model_providers in config/application.yaml", profName, prof.Provider),
				})
			}
		}
	}
	if c.cfg == nil || c.cfg.Policies == nil || !c.cfg.HasExplicitPolicies {
		return
	}
	graphIDs := make(map[string]bool, len(m.Graphs))
	for _, g := range m.Graphs {
		graphIDs[g.GraphID] = true
	}
	toolIDs := make(map[string]bool, len(m.Tools))
	for _, t := range m.Tools {
		toolIDs[t.ToolID] = true
	}
	for _, g := range c.cfg.Policies.Authorization.Grants {
		for _, gid := range g.Graphs {
			if !graphIDs[gid] {
				c.addWarn("config/policies.yaml", 0, 0, 0, "", "WF-SECURITY-002",
					fmt.Sprintf("authorization grant %q references unknown or decommissioned graph %q", g.RuleID, gid))
			}
		}
		for _, tid := range g.Tools {
			if !toolIDs[tid] {
				c.addWarn("config/policies.yaml", 0, 0, 0, "", "WF-SECURITY-002",
					fmt.Sprintf("authorization grant %q references unknown or decommissioned tool %q", g.RuleID, tid))
			}
		}
	}
	for _, r := range c.cfg.Policies.Approval.Rules {
		if !graphIDs[r.Graph] {
			c.addWarn("config/policies.yaml", 0, 0, 0, "", "WF-SECURITY-002",
				fmt.Sprintf("approval rule %q references unknown or decommissioned graph %q", r.RuleID, r.Graph))
		}
		if !toolIDs[r.Tool] {
			c.addWarn("config/policies.yaml", 0, 0, 0, "", "WF-SECURITY-002",
				fmt.Sprintf("approval rule %q references unknown or decommissioned tool %q", r.RuleID, r.Tool))
		}
		if r.Decision != "trusted_waiver" {
			if valMS, err := config.ParseDuration(r.Validity); err == nil && c.cfg.Limits.WallClockMS > 0 && valMS > c.cfg.Limits.WallClockMS {
				c.addWarn("config/policies.yaml", 0, 0, 0, "", "WF-RECOVERY-012",
					fmt.Sprintf("approval rule %q validity (%s) exceeds limits.wall_clock (%dms); per WF-RECOVERY-012 absolute deadlines continue during approval waits", r.RuleID, r.Validity, c.cfg.Limits.WallClockMS))
			}
		}
	}
}

func isFlowNodeContextCall(info *types.Info, sel *ast.SelectorExpr) bool {
	if info == nil {
		return true
	}
	if tv, ok := info.Types[sel.X]; ok && tv.Type != nil {
		ts := tv.Type.String()
		return strings.Contains(ts, "/flow.NodeContext") || strings.Contains(ts, "/flow.ItemContext")
	}
	return false
}

var forbiddenTimeFuncs = map[string]bool{
	"Now":       true,
	"Since":     true,
	"Until":     true,
	"Sleep":     true,
	"After":     true,
	"AfterFunc": true,
	"NewTimer":  true,
	"NewTicker": true,
	"Tick":      true,
}

func (c *compilerState) checkForbiddenTimeCalls(file *ast.File, info *types.Info, fset *token.FileSet, relFile, defID string) {
	if file == nil || info == nil {
		return
	}
	ast.Inspect(file, func(n ast.Node) bool {
		ce, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ce.Fun.(*ast.SelectorExpr)
		if !ok || !forbiddenTimeFuncs[sel.Sel.Name] {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok {
			return true
		}
		obj, ok := info.Uses[id].(*types.PkgName)
		if ok && obj.Imported() != nil && obj.Imported().Path() == "time" {
			line := 0
			if fset != nil {
				line = fset.Position(ce.Pos()).Line
			}
			c.addErrWithHint(relFile, 0, line, 1, defID, "WF-STATE-003",
				fmt.Sprintf("direct wall-clock/timer call time.%s is forbidden in deterministic workflow packages", sel.Sel.Name),
				"Use ctx.Now(key) from flow.NodeContext for replay-safe timestamps.")
		}
		return true
	})
}

func (c *compilerState) validateHandlerSignature(
	pkg *packages.Package,
	fset *token.FileSet,
	graphID, sym, kind string,
	isCollectionSelector, isCollectionItem bool,
	relFile string,
	fn *ast.FuncDecl,
) {
	obj := pkg.Types.Scope().Lookup(sym)
	fnObj, ok := obj.(*types.Func)
	if !ok {
		return
	}
	sig, ok := fnObj.Type().(*types.Signature)
	if !ok {
		return
	}
	inObj := pkg.Types.Scope().Lookup("Input")
	stObj := pkg.Types.Scope().Lookup("State")
	outObj := pkg.Types.Scope().Lookup("Output")
	if inObj == nil || stObj == nil || outObj == nil {
		return
	}
	inT := inObj.Type()
	stT := stObj.Type()
	outT := outObj.Type()

	isErr := func(t types.Type) bool {
		return t != nil && t.String() == "error"
	}
	isNodeCtx := func(t types.Type) bool {
		return t != nil && strings.HasSuffix(t.String(), "/flow.NodeContext")
	}
	isRoute := func(t types.Type) bool {
		return t != nil && strings.HasSuffix(t.String(), "/flow.Route")
	}
	isBranchesOfState := func(t types.Type) bool {
		if t == nil {
			return false
		}
		named, ok := t.(*types.Named)
		if !ok || named.Obj() == nil || named.Obj().Pkg() == nil {
			return false
		}
		if !strings.HasSuffix(named.Obj().Pkg().Path(), "/flow") || named.Obj().Name() != "Branches" {
			return false
		}
		targs := named.TypeArgs()
		return targs != nil && targs.Len() == 1 && types.Identical(targs.At(0), stT)
	}
	isApprovalReq := func(t types.Type) bool {
		if t == nil {
			return false
		}
		named, ok := t.(*types.Named)
		return ok && named.Obj() != nil && named.Obj().Pkg() != nil &&
			strings.HasSuffix(named.Obj().Pkg().Path(), "/flow") && named.Obj().Name() == "ApprovalRequest"
	}
	isItemCtx := func(t types.Type) bool {
		if t == nil {
			return false
		}
		named, ok := t.(*types.Named)
		return ok && named.Obj() != nil && named.Obj().Pkg() != nil &&
			strings.HasSuffix(named.Obj().Pkg().Path(), "/flow") && named.Obj().Name() == "ItemContext"
	}

	params := sig.Params()
	results := sig.Results()
	line := fset.Position(fn.Pos()).Line
	failSig := func(expected string) {
		c.addErr(relFile, 0, line, 1, graphID, "WF-AUTHOR-011",
			fmt.Sprintf("handler %s (%s) has invalid signature %s; expected %s", sym, kind, sig.String(), expected))
	}

	if isCollectionSelector {
		ok1 := params.Len() == 2 && isNodeCtx(params.At(0).Type()) && types.Identical(params.At(1).Type(), stT)
		ok2 := params.Len() == 1 && types.Identical(params.At(0).Type(), stT)
		resOK := results.Len() == 2 && isErr(results.At(1).Type())
		if resOK {
			_, isSlice := results.At(0).Type().Underlying().(*types.Slice)
			resOK = isSlice
		}
		if (!ok1 && !ok2) || !resOK {
			failSig("func(flow.NodeContext, State) ([]Item, error) or func(State) ([]Item, error)")
		}
		return
	}
	if isCollectionItem {
		ok1 := params.Len() == 2 && isItemCtx(params.At(0).Type()) && types.Identical(params.At(1).Type(), stT)
		ok2 := params.Len() == 3 && isNodeCtx(params.At(0).Type()) && types.Identical(params.At(1).Type(), stT)
		resOK := results.Len() == 2 && types.Identical(results.At(0).Type(), stT) && isErr(results.At(1).Type())
		if (!ok1 && !ok2) || !resOK {
			failSig("func(flow.ItemContext[Item], State) (State, error) or func(flow.NodeContext, State, Item) (State, error)")
		}
		return
	}

	switch kind {
	case "init":
		if params.Len() != 2 || !isNodeCtx(params.At(0).Type()) || !types.Identical(params.At(1).Type(), inT) ||
			results.Len() != 2 || !types.Identical(results.At(0).Type(), stT) || !isErr(results.At(1).Type()) {
			failSig("func(flow.NodeContext, Input) (State, error)")
		}
	case "finish":
		if params.Len() != 2 || !isNodeCtx(params.At(0).Type()) || !types.Identical(params.At(1).Type(), stT) ||
			results.Len() != 2 || !types.Identical(results.At(0).Type(), outT) || !isErr(results.At(1).Type()) {
			failSig("func(flow.NodeContext, State) (Output, error)")
		}
	case "router":
		if params.Len() != 2 || !isNodeCtx(params.At(0).Type()) || !types.Identical(params.At(1).Type(), stT) ||
			results.Len() != 2 || !isRoute(results.At(0).Type()) || !isErr(results.At(1).Type()) {
			failSig("func(flow.NodeContext, State) (flow.Route, error)")
		}
	case "join":
		if params.Len() != 2 || !isNodeCtx(params.At(0).Type()) || !isBranchesOfState(params.At(1).Type()) ||
			results.Len() != 2 || !types.Identical(results.At(0).Type(), stT) || !isErr(results.At(1).Type()) {
			failSig("func(flow.NodeContext, flow.Branches[State]) (State, error)")
		}
	case "approval":
		if params.Len() != 2 || !isNodeCtx(params.At(0).Type()) || !types.Identical(params.At(1).Type(), stT) ||
			results.Len() != 2 || !isApprovalReq(results.At(0).Type()) || !isErr(results.At(1).Type()) {
			failSig("func(flow.NodeContext, State) (flow.ApprovalRequest[P], error)")
		}
	case "subgraph":
		if params.Len() != 1 || !types.Identical(params.At(0).Type(), stT) ||
			results.Len() != 2 || !isErr(results.At(1).Type()) {
			failSig("func(State) (ChildInput, error)")
		}
	default:
		if params.Len() != 2 || !isNodeCtx(params.At(0).Type()) || !types.Identical(params.At(1).Type(), stT) ||
			results.Len() != 2 || !types.Identical(results.At(0).Type(), stT) || !isErr(results.At(1).Type()) {
			failSig("func(flow.NodeContext, State) (State, error)")
		}
	}
}

func (c *compilerState) applyLimitSetExpr(expr ast.Expr, intConsts map[string]int64, limits *manifest.GraphLimits, relPath string, fset *token.FileSet, graphID string) {
	cl, ok := expr.(*ast.CompositeLit)
	if !ok {
		c.addErr(relPath, 0, fset.Position(expr.Pos()).Line, 1, graphID, "WF-DSL-005", "flow.Limits requires a flow.LimitSet composite literal")
		return
	}
	for _, elt := range cl.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key := identName(kv.Key)
		val, ok := evalIntExpr(kv.Value, intConsts)
		if !ok || val < 0 {
			c.addErr(relPath, 0, fset.Position(kv.Pos()).Line, 1, graphID, "WF-AUTHOR-008", fmt.Sprintf("invalid limit value for %s", key))
			continue
		}
		if val == 0 {
			continue // zero means inherit (WF-AUTHOR-008)
		}
		checkLower := func(cur *int64, field string) {
			if val > *cur {
				c.addErr(relPath, 0, fset.Position(kv.Pos()).Line, 1, graphID, "WF-AUTHOR-008",
					fmt.Sprintf("limit %s=%d exceeds inherited ceiling %d", field, val, *cur))
				return
			}
			*cur = val
		}
		switch key {
		case "WallClockMS":
			checkLower(&limits.WallClockMS, "wall_clock_ms")
		case "Transitions":
			checkLower(&limits.Transitions, "transitions")
		case "ModelCalls":
			checkLower(&limits.ModelCalls, "model_calls")
		case "ToolCalls":
			checkLower(&limits.ToolCalls, "tool_calls")
		case "Retries":
			checkLower(&limits.Retries, "retries")
		case "Concurrency":
			checkLower(&limits.Concurrency, "concurrency")
		}
	}
}

func proveAutoInit(in, st *schema.GeneratedContract) ([]manifest.FieldMapping, error) {
	if in == nil || st == nil {
		return nil, errors.New("missing Input or State contract for auto-init proof")
	}
	var mappings []manifest.FieldMapping
	for name, inField := range in.Fields {
		stField, ok := st.Fields[name]
		if !ok {
			return nil, fmt.Errorf("cannot auto-initialize: Input field %q missing in State (add flow.Init or embed Input)", name)
		}
		if inField.SchemaHash != stField.SchemaHash {
			return nil, fmt.Errorf("cannot auto-initialize: field %q has different schema in Input vs State", name)
		}
		if !inField.Required && stField.Required {
			return nil, fmt.Errorf("cannot auto-initialize: optional Input field %q cannot initialize required State field", name)
		}
		mappings = append(mappings, manifest.FieldMapping{
			InputField: name,
			StateField: name,
		})
	}
	// Verify every extra required State field not copied from Input is zero-valid under its JSON Schema (WF-AUTHOR-059).
	stNames := make([]string, 0, len(st.Fields))
	for name := range st.Fields {
		stNames = append(stNames, name)
	}
	sort.Strings(stNames)
	for _, name := range stNames {
		if _, fromInput := in.Fields[name]; fromInput {
			continue
		}
		stField := st.Fields[name]
		if !stField.Required {
			continue
		}
		if err := schema.ValidateZeroValue(stField.Schema, "$."+name); err != nil {
			return nil, fmt.Errorf("cannot auto-initialize: required State field %q is not zero-valid (%v); make it an optional pointer (*T with omitempty) or declare flow.Init", name, err)
		}
	}
	sort.Slice(mappings, func(i, j int) bool { return mappings[i].InputField < mappings[j].InputField })
	return mappings, nil
}

func (c *compilerState) makeSourceLocation(relPath string, fset *token.FileSet, node ast.Node) manifest.SourceLocation {
	abs := filepath.Join(c.absRoot, filepath.FromSlash(relPath))
	raw, _ := os.ReadFile(abs)
	norm := canon.NormalizeLF(raw)
	digest := canon.DigestBytes(norm)
	sl, sc, el, ec := 1, 1, 1, 2
	if node != nil {
		sp := fset.Position(node.Pos())
		ep := fset.Position(node.End())
		if sp.Line > 0 {
			sl, sc = sp.Line, sp.Column
		}
		if ep.Line > 0 {
			el, ec = ep.Line, ep.Column
		}
	}
	return manifest.SourceLocation{
		Path:        relPath,
		StartLine:   sl,
		StartColumn: sc,
		EndLine:     el,
		EndColumn:   ec,
		Digest:      digest,
	}
}

func (c *compilerState) toRelPath(absPath string) string {
	rel, err := filepath.Rel(c.absRoot, absPath)
	if err != nil {
		return filepath.ToSlash(absPath)
	}
	return filepath.ToSlash(rel)
}

func validateSegmentName(s string) error {
	if !snakeNameRe.MatchString(s) {
		return fmt.Errorf("segment %q must be lower_snake_case without consecutive or trailing underscores", s)
	}
	if reservedSegs[s] {
		return fmt.Errorf("segment %q is a reserved Wayfoundry name", s)
	}
	return nil
}

func parseVersionDir(s string) (int, error) {
	m := versionDirRe.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("version directory %q must match v<major> without leading zeroes", s)
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n < 1 || n > 65535 {
		return 0, fmt.Errorf("major version %q outside 1..65535", s)
	}
	return n, nil
}

func toKebab(s string) string {
	return strings.ReplaceAll(s, "_", "-")
}

func contractURN(contractID string) string {
	// e.g. acme/contract/task/resolve-issue/input/v1 -> urn:wayfoundry:contract:acme:task:resolve-issue:input:v1
	parts := strings.Split(contractID, "/")
	var segs []string
	for i, p := range parts {
		if i == 1 && p == "contract" {
			continue
		}
		segs = append(segs, p)
	}
	return "urn:wayfoundry:contract:" + strings.Join(segs, ":")
}

func readGoModModulePath(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module ")), nil
		}
	}
	return "", errors.New("module directive not found in go.mod")
}

func extractCallName(fun ast.Expr) string {
	switch f := fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	case *ast.IndexExpr:
		return extractCallName(f.X)
	case *ast.IndexListExpr:
		return extractCallName(f.X)
	default:
		return ""
	}
}

func flattenMethodChain(expr ast.Expr) []*ast.CallExpr {
	var chain []*ast.CallExpr
	cur := expr
	for {
		ce, ok := cur.(*ast.CallExpr)
		if !ok {
			break
		}
		chain = append(chain, ce)
		if sel, ok := ce.Fun.(*ast.SelectorExpr); ok {
			if inner, ok := sel.X.(*ast.CallExpr); ok {
				cur = inner
				continue
			}
		}
		break
	}
	// reverse so root call is index 0
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	return chain
}

func identName(expr ast.Expr) string {
	if id, ok := expr.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

func extractFileStringConsts(file *ast.File, info *types.Info) map[string]string {
	out := make(map[string]string)
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, sp := range gd.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, id := range vs.Names {
				if obj, ok := info.Defs[id].(*types.Const); ok && obj.Val().Kind() == constant.String {
					out[id.Name] = constant.StringVal(obj.Val())
				}
			}
		}
	}
	return out
}

func extractFileIntConsts(file *ast.File, info *types.Info) map[string]int64 {
	out := make(map[string]int64)
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, sp := range gd.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, id := range vs.Names {
				if obj, ok := info.Defs[id].(*types.Const); ok && obj.Val().Kind() == constant.Int {
					if v, exact := constant.Int64Val(obj.Val()); exact {
						out[id.Name] = v
					}
				}
			}
		}
	}
	return out
}

func evalStringExpr(expr ast.Expr, consts map[string]string) (string, bool) {
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind == token.STRING {
			s, err := strconv.Unquote(e.Value)
			return s, err == nil
		}
	case *ast.Ident:
		v, ok := consts[e.Name]
		return v, ok
	}
	return "", false
}

func evalIntExpr(expr ast.Expr, consts map[string]int64) (int64, bool) {
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind == token.INT {
			v, err := strconv.ParseInt(e.Value, 0, 64)
			return v, err == nil
		}
	case *ast.Ident:
		v, ok := consts[e.Name]
		return v, ok
	}
	return 0, false
}

func evalEffectConst(expr ast.Expr, info *types.Info) string {
	if tv, ok := info.Types[expr]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
		return constant.StringVal(tv.Value)
	}
	if sel, ok := expr.(*ast.SelectorExpr); ok {
		switch sel.Sel.Name {
		case "EffectPure":
			return "pure"
		case "EffectRead":
			return "read"
		case "EffectWrite":
			return "write"
		case "EffectCommunicate":
			return "communicate"
		case "EffectDestroy":
			return "destroy"
		}
	}
	return ""
}

func evalDurationMSExpr(expr ast.Expr, info *types.Info) (int64, bool) {
	if info == nil {
		return 0, false
	}
	tv, ok := info.Types[expr]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.Int {
		return 0, false
	}
	ns, exact := constant.Int64Val(tv.Value)
	if !exact || ns <= 0 {
		return 0, false
	}
	ms := ns / 1_000_000
	if ms <= 0 {
		return 0, false
	}
	return ms, true
}

func evalUint32Expr(expr ast.Expr, info *types.Info) (uint32, bool) {
	if info == nil {
		return 0, false
	}
	tv, ok := info.Types[expr]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.Int {
		return 0, false
	}
	v, exact := constant.Int64Val(tv.Value)
	if !exact || v < 0 || v > int64(^uint32(0)) {
		return 0, false
	}
	return uint32(v), true
}

func resolveTargetProfileRef(expr ast.Expr, imports map[string]string, targetMetaByImport map[string]CompiledTargetMeta) (CompiledTargetMeta, bool) {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Target" {
		return CompiledTargetMeta{}, false
	}
	pkgID, ok := sel.X.(*ast.Ident)
	if !ok {
		return CompiledTargetMeta{}, false
	}
	impPath := imports[pkgID.Name]
	tm, exists := targetMetaByImport[impPath]
	return tm, exists
}

func checkFuncCallsAbsent(pkg *packages.Package, funcName string) (token.Pos, bool) {
	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name.Name != funcName || fn.Body == nil {
				continue
			}
			var foundPos token.Pos
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if foundPos.IsValid() {
					return false
				}
				ce, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if extractCallName(ce.Fun) == "Absent" {
					foundPos = ce.Pos()
					return false
				}
				return true
			})
			if foundPos.IsValid() {
				return foundPos, true
			}
		}
	}
	return token.NoPos, false
}

func resolveToolRef(expr ast.Expr, imports map[string]string, toolMetaByImport map[string]CompiledToolMeta) string {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	pkgID, ok := sel.X.(*ast.Ident)
	if !ok {
		return ""
	}
	impPath := imports[pkgID.Name]
	if tm, ok := toolMetaByImport[impPath]; ok {
		return tm.Record.ToolID
	}
	return ""
}

func resolveGraphRef(expr ast.Expr, imports map[string]string, graphIDByBindingImport map[string]string) string {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	pkgID, ok := sel.X.(*ast.Ident)
	if !ok {
		return ""
	}
	impPath := imports[pkgID.Name]
	return graphIDByBindingImport[impPath]
}

func fileImportsMap(pkg *packages.Package, relFile string) map[string]string {
	out := make(map[string]string)
	for i, f := range pkg.Syntax {
		if strings.HasSuffix(filepath.ToSlash(pkg.CompiledGoFiles[i]), relFile) {
			for _, imp := range f.Imports {
				p := strings.Trim(imp.Path.Value, `"`)
				alias := filepath.Base(p)
				if imp.Name != nil {
					alias = imp.Name.Name
				} else if pObj := pkg.Imports[p]; pObj != nil {
					alias = pObj.Name
				}
				out[alias] = p
			}
			break
		}
	}
	return out
}

func moveToFront(slice []string, item string) []string {
	out := []string{item}
	for _, s := range slice {
		if s != item {
			out = append(out, s)
		}
	}
	return out
}

func truncateString(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max]
}

// MarshalJSONPretty helper used by codegen.
func marshalPretty(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
