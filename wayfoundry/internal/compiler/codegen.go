package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
)

const wayfoundryModPath = "github.com/dustinnoe/wayfoundry/wayfoundry"

// WriteGenerated atomically writes all generated artifacts under internal/wayfoundrygen (WF-GENERATOR-003, WF-CLI-004).
func WriteGenerated(repoRoot string, unit *CompiledUnit) error {
	absRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		return err
	}
	if resolved, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = resolved
	}
	targetDir := filepath.Join(absRoot, "internal", "wayfoundrygen")
	parentDir := filepath.Dir(targetDir)
	if err := os.MkdirAll(parentDir, 0o755); err != nil {
		return err
	}

	// Stage into sibling temp directory for atomic swap
	stageDir, err := os.MkdirTemp(parentDir, ".wayfoundrygen-stage-*")
	if err != nil {
		return err
	}
	cleanupStage := true
	defer func() {
		if cleanupStage {
			_ = os.RemoveAll(stageDir)
		}
	}()

	prefix := "internal/wayfoundrygen/"
	for relPath, content := range unit.GeneratedFiles {
		sub := strings.TrimPrefix(relPath, prefix)
		dst := filepath.Join(stageDir, filepath.FromSlash(sub))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, content, 0o644); err != nil {
			return err
		}
	}

	// Swap old -> backup, stage -> target, remove backup
	backupDir := ""
	if _, err := os.Stat(targetDir); err == nil {
		backupDir = targetDir + ".bak"
		_ = os.RemoveAll(backupDir)
		if err := os.Rename(targetDir, backupDir); err != nil {
			return fmt.Errorf("atomic swap backup failed: %w", err)
		}
	}
	if err := os.Rename(stageDir, targetDir); err != nil {
		if backupDir != "" {
			_ = os.Rename(backupDir, targetDir)
		}
		return fmt.Errorf("atomic swap commit failed: %w", err)
	}
	cleanupStage = false
	if backupDir != "" {
		_ = os.RemoveAll(backupDir)
	}
	return nil
}

// Check compiles in memory and compares committed internal/wayfoundrygen files for staleness (WF-GENERATOR-006, WF-CONFORMANCE-007).
func Check(opts CompileOptions) (*CompiledUnit, []string, error) {
	absRoot, err := filepath.Abs(opts.RepoRoot)
	if err != nil {
		return nil, nil, err
	}
	if resolved, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = resolved
	}
	// Preserve committed release build_id metadata (WF-RECOVERY-008) when caller did not explicitly pass --build-id.
	if opts.BuildID == "" {
		if raw, rerr := os.ReadFile(filepath.Join(absRoot, "internal", "wayfoundrygen", "manifest.gen.json")); rerr == nil {
			var header struct {
				BuildID string `json:"build_id"`
			}
			if json.Unmarshal(raw, &header) == nil && header.BuildID != "" {
				opts.BuildID = header.BuildID
			}
		}
	}
	unit, err := Compile(opts)
	if err != nil {
		return nil, nil, err
	}
	var stale []string
	// Verify every generated file exists and is byte-identical
	keys := make([]string, 0, len(unit.GeneratedFiles))
	for k := range unit.GeneratedFiles {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, relPath := range keys {
		expected := unit.GeneratedFiles[relPath]
		diskPath := filepath.Join(absRoot, filepath.FromSlash(relPath))
		actual, err := os.ReadFile(diskPath)
		if err != nil {
			stale = append(stale, fmt.Sprintf("missing generated file %s", relPath))
			continue
		}
		if !bytes.Equal(expected, actual) {
			stale = append(stale, fmt.Sprintf("stale generated file %s", relPath))
		}
	}
	// Also check for stray files inside internal/wayfoundrygen
	genRoot := filepath.Join(absRoot, "internal", "wayfoundrygen")
	if _, err := os.Stat(genRoot); err == nil {
		_ = filepath.WalkDir(genRoot, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			rel, _ := filepath.Rel(absRoot, path)
			relSlash := filepath.ToSlash(rel)
			if _, ok := unit.GeneratedFiles[relSlash]; !ok {
				stale = append(stale, fmt.Sprintf("unexpected extra file %s", relSlash))
			}
			return nil
		})
	}
	return unit, stale, nil
}

// BootstrapBindings writes minimal binding.gen.go packages for discovered graphs & tools
// before full compilation so first-time compilation of a new repo resolves imports cleanly.
func BootstrapBindings(repoRoot string) error {
	_, err := BootstrapBindingsWithRollback(repoRoot)
	return err
}

// BootstrapBindingsWithRollback writes minimal binding.gen.go packages so packages.Load can
// resolve imports during compile, and returns a rollback function that restores any prior files
// and removes newly created bindings/directories if compilation subsequently fails.
func BootstrapBindingsWithRollback(repoRoot string) (func(), error) {
	noop := func() {}
	absRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		return noop, err
	}
	if resolved, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = resolved
	}
	modPath, err := readGoModModulePath(filepath.Join(absRoot, "go.mod"))
	if err != nil {
		return noop, err
	}
	cfg, err := config.Load(config.LoadOptions{RepoRoot: absRoot, BaseOnly: true})
	if err != nil {
		return noop, err
	}
	c := &compilerState{absRoot: absRoot, modPath: modPath, cfg: cfg, baseCfg: cfg}
	if err := c.discover(); err != nil {
		return noop, err
	}
	type savedFile struct {
		path    string
		existed bool
		data    []byte
	}
	var saved []savedFile
	genRoot := filepath.Join(absRoot, "internal", "wayfoundrygen")
	writeTracked := func(dst string, src []byte) error {
		prev, rerr := os.ReadFile(dst)
		existed := rerr == nil
		if existed && bytes.Equal(prev, src) {
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, src, 0o644); err != nil {
			return err
		}
		saved = append(saved, savedFile{path: dst, existed: existed, data: prev})
		return nil
	}
	rollback := func() {
		for i := len(saved) - 1; i >= 0; i-- {
			sf := saved[i]
			if sf.existed {
				_ = os.WriteFile(sf.path, sf.data, 0o644)
			} else {
				_ = os.Remove(sf.path)
				dir := filepath.Dir(sf.path)
				for strings.HasPrefix(dir, genRoot) {
					entries, err := os.ReadDir(dir)
					if err != nil || len(entries) > 0 {
						break
					}
					_ = os.Remove(dir)
					if dir == genRoot {
						break
					}
					dir = filepath.Dir(dir)
				}
			}
		}
	}
	for _, dg := range c.discGraphs {
		pkgName := strings.ReplaceAll(dg.name, "_", "")
		bindingRel := fmt.Sprintf("internal/wayfoundrygen/bindings/%s/%s/v%d/binding.gen.go", dg.catDir, dg.name, dg.major)
		implImport := modPath + "/" + dg.relDir
		extraTypes, extraConsts := discoverContractExports(dg.absDir, dg.major)
		src, err := renderGraphBinding(pkgName, implImport, dg.graphID, dg.major, extraTypes, extraConsts)
		if err != nil {
			rollback()
			return noop, err
		}
		dst := filepath.Join(absRoot, filepath.FromSlash(bindingRel))
		if err := writeTracked(dst, src); err != nil {
			rollback()
			return noop, err
		}
	}
	for _, dt := range c.discTools {
		pkgName := strings.ReplaceAll(dt.name, "_", "")
		bindingRel := fmt.Sprintf("internal/wayfoundrygen/bindings/tools/%s/%s/v%d/binding.gen.go", dt.namespace, dt.name, dt.major)
		implImport := modPath + "/" + dt.relDir
		extraTypes, extraConsts := discoverContractExports(dt.absDir, dt.major)
		src, err := renderToolBinding(pkgName, implImport, dt.toolID, dt.major, extraTypes, extraConsts)
		if err != nil {
			rollback()
			return noop, err
		}
		dst := filepath.Join(absRoot, filepath.FromSlash(bindingRel))
		if err := writeTracked(dst, src); err != nil {
			rollback()
			return noop, err
		}
	}
	return rollback, nil
}

// discoverContractExports parses contract.go (AST-only) to find supporting exported types and
// exported constants that should be re-exported by binding.gen.go alongside Input and Output.
// Excludes Input, Output, State, Adapter, V<major>, and standard import aliases.
func discoverContractExports(absDir string, major int) (typesOut []string, constsOut []string) {
	contractPath := filepath.Join(absDir, "contract.go")
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, contractPath, nil, 0)
	if err != nil {
		return nil, nil
	}
	reserved := map[string]bool{
		"Input":                   true,
		"Output":                  true,
		"State":                   true,
		"Adapter":                 true,
		"flow":                    true,
		"tool":                    true,
		"generated":               true,
		"implementation":          true,
		fmt.Sprintf("V%d", major): true,
	}
	seenTypes := make(map[string]bool)
	seenConsts := make(map[string]bool)
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		switch gd.Tok {
		case token.TYPE:
			for _, sp := range gd.Specs {
				ts, ok := sp.(*ast.TypeSpec)
				if !ok || !ast.IsExported(ts.Name.Name) || reserved[ts.Name.Name] {
					continue
				}
				if ts.TypeParams != nil && len(ts.TypeParams.List) > 0 {
					continue
				}
				if !seenTypes[ts.Name.Name] {
					seenTypes[ts.Name.Name] = true
					typesOut = append(typesOut, ts.Name.Name)
				}
			}
		case token.CONST:
			for _, sp := range gd.Specs {
				vs, ok := sp.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, id := range vs.Names {
					if !ast.IsExported(id.Name) || reserved[id.Name] {
						continue
					}
					if !seenConsts[id.Name] {
						seenConsts[id.Name] = true
						constsOut = append(constsOut, id.Name)
					}
				}
			}
		}
	}
	sort.Strings(typesOut)
	sort.Strings(constsOut)
	return typesOut, constsOut
}

func renderGeneratedFiles(unit *CompiledUnit) (map[string][]byte, error) {
	files := make(map[string][]byte)

	// 1. manifest.gen.json
	manifestBytes, err := marshalPretty(unit.Manifest)
	if err != nil {
		return nil, err
	}
	files["internal/wayfoundrygen/manifest.gen.json"] = manifestBytes

	// 2. source_map.gen.json
	srcMapBytes, err := marshalPretty(unit.SourceMap)
	if err != nil {
		return nil, err
	}
	files["internal/wayfoundrygen/source_map.gen.json"] = srcMapBytes

	// 3. bindings/**/binding.gen.go
	for _, g := range unit.Graphs {
		b, err := renderGraphBinding(g.BindingPkg, g.ImportPath, g.Record.GraphID, g.Major, g.ExportedContractTypes, g.ExportedContractConsts)
		if err != nil {
			return nil, err
		}
		files[g.BindingRel+"/binding.gen.go"] = b
	}
	for _, t := range unit.Tools {
		b, err := renderToolBinding(t.BindingPkg, t.ImportPath, t.Record.ToolID, t.Major, t.ExportedContractTypes, t.ExportedContractConsts)
		if err != nil {
			return nil, err
		}
		files[t.BindingRel+"/binding.gen.go"] = b
	}

	// 4. contracts.gen.go
	contractsGo, err := renderContractsGo(unit, manifestBytes)
	if err != nil {
		return nil, err
	}
	files["internal/wayfoundrygen/contracts.gen.go"] = contractsGo

	// 5. registry.gen.go
	regGo, err := renderRegistryGo(unit)
	if err != nil {
		return nil, err
	}
	files["internal/wayfoundrygen/registry.gen.go"] = regGo

	return files, nil
}

func renderGraphBinding(pkgName, implImport, graphID string, major int, extraTypes, extraConsts []string) ([]byte, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated by Wayfoundry %s; DO NOT EDIT.\n", wayfoundry.SpecVersion)
	fmt.Fprintf(&b, "package %s\n\n", pkgName)
	fmt.Fprintf(&b, "import (\n")
	fmt.Fprintf(&b, "\t%q\n", wayfoundryModPath+"/flow")
	fmt.Fprintf(&b, "\t%q\n", wayfoundryModPath+"/generated")
	fmt.Fprintf(&b, "\timplementation %q\n", implImport)
	fmt.Fprintf(&b, ")\n\n")
	fmt.Fprintf(&b, "type Input = implementation.Input\n")
	fmt.Fprintf(&b, "type Output = implementation.Output\n")
	for _, t := range extraTypes {
		fmt.Fprintf(&b, "type %s = implementation.%s\n", t, t)
	}
	if len(extraConsts) > 0 {
		b.WriteString("\nconst (\n")
		for _, c := range extraConsts {
			fmt.Fprintf(&b, "\t%s = implementation.%s\n", c, c)
		}
		b.WriteString(")\n")
	}
	fmt.Fprintf(&b, "\nvar V%d flow.GraphRef[Input, Output] = generated.GraphReference[Input, Output](%q)\n", major, graphID)
	return format.Source([]byte(b.String()))
}

func renderToolBinding(pkgName, implImport, toolID string, major int, extraTypes, extraConsts []string) ([]byte, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated by Wayfoundry %s; DO NOT EDIT.\n", wayfoundry.SpecVersion)
	fmt.Fprintf(&b, "package %s\n\n", pkgName)
	fmt.Fprintf(&b, "import (\n")
	fmt.Fprintf(&b, "\t%q\n", wayfoundryModPath+"/generated")
	fmt.Fprintf(&b, "\t%q\n", wayfoundryModPath+"/tool")
	fmt.Fprintf(&b, "\timplementation %q\n", implImport)
	fmt.Fprintf(&b, ")\n\n")
	fmt.Fprintf(&b, "type Input = implementation.Input\n")
	fmt.Fprintf(&b, "type Output = implementation.Output\n")
	for _, t := range extraTypes {
		fmt.Fprintf(&b, "type %s = implementation.%s\n", t, t)
	}
	if len(extraConsts) > 0 {
		b.WriteString("\nconst (\n")
		for _, c := range extraConsts {
			fmt.Fprintf(&b, "\t%s = implementation.%s\n", c, c)
		}
		b.WriteString(")\n")
	}
	fmt.Fprintf(&b, "\nvar V%d tool.Ref[Input, Output] = generated.ToolReference[Input, Output](%q)\n", major, toolID)
	return format.Source([]byte(b.String()))
}

func renderContractsGo(unit *CompiledUnit, manifestBytes []byte) ([]byte, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated by Wayfoundry %s; DO NOT EDIT.\n", wayfoundry.SpecVersion)
	fmt.Fprintf(&b, "package wayfoundrygen\n\n")
	fmt.Fprintf(&b, "const (\n")
	fmt.Fprintf(&b, "\tProfileIdentity  = %q\n", wayfoundry.ProfileIdentity)
	fmt.Fprintf(&b, "\tSpecVersion      = %q\n", wayfoundry.SpecVersion)
	fmt.Fprintf(&b, "\tDefinitionDigest = %q\n", unit.Manifest.DefinitionDigest)
	fmt.Fprintf(&b, ")\n\n")
	fmt.Fprintf(&b, "var ManifestJSON = []byte(%q)\n\n", string(manifestBytes))
	fmt.Fprintf(&b, "var ContractSchemas = map[string][]byte{\n")
	keys := make([]string, 0, len(unit.ContractSchemas))
	for k := range unit.ContractSchemas {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "\t%q: []byte(%q),\n", k, string(unit.ContractSchemas[k]))
	}
	fmt.Fprintf(&b, "}\n\n")
	fmt.Fprintf(&b, "var PromptTemplates = map[string]string{\n")
	pKeys := make([]string, 0, len(unit.PromptSources))
	for k := range unit.PromptSources {
		pKeys = append(pKeys, k)
	}
	sort.Strings(pKeys)
	for _, k := range pKeys {
		fmt.Fprintf(&b, "\t%q: %q,\n", k, unit.PromptSources[k])
	}
	fmt.Fprintf(&b, "}\n")
	return format.Source([]byte(b.String()))
}

func renderRegistryGo(unit *CompiledUnit) ([]byte, error) {
	// Determine referenced model provider keys in canonical order (WF-GENERATOR-002)
	providerKeysSet := make(map[string]bool)
	for _, g := range unit.Manifest.Graphs {
		for _, mp := range g.DeclaredModels {
			if unit.Config.Models != nil {
				if prof, ok := unit.Config.Models.Profiles[mp]; ok {
					providerKeysSet[prof.Provider] = true
				}
			}
		}
	}
	providerKeys := make([]string, 0, len(providerKeysSet))
	for k := range providerKeysSet {
		providerKeys = append(providerKeys, k)
	}
	sort.Strings(providerKeys)

	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated by Wayfoundry %s; DO NOT EDIT.\n", wayfoundry.SpecVersion)
	fmt.Fprintf(&b, "package wayfoundrygen\n\n")
	fmt.Fprintf(&b, "import (\n")
	fmt.Fprintf(&b, "\t%q\n", wayfoundryModPath+"/generated")
	if len(providerKeys) > 0 {
		fmt.Fprintf(&b, "\t%q\n", wayfoundryModPath+"/model")
	}

	// Deterministic unique import aliases
	for i, g := range unit.Graphs {
		fmt.Fprintf(&b, "\tgraphbind%d %q\n", i, unit.ModulePath+"/"+g.BindingRel)
		fmt.Fprintf(&b, "\tgraphimpl%d %q\n", i, g.ImportPath)
	}
	for i, t := range unit.Tools {
		fmt.Fprintf(&b, "\ttoolbind%d %q\n", i, unit.ModulePath+"/"+t.BindingRel)
		fmt.Fprintf(&b, "\ttoolimpl%d %q\n", i, t.ImportPath)
	}
	fmt.Fprintf(&b, ")\n\n")

	// Adapters struct (WF-GENERATOR-002)
	fmt.Fprintf(&b, "type Adapters struct {\n")
	for i, t := range unit.Tools {
		if t.HasAdapter {
			fieldName := snakeToCamel(t.Namespace) + snakeToCamel(t.NameSeg)
			if t.Major > 1 {
				fieldName += fmt.Sprintf("V%d", t.Major)
			}
			fmt.Fprintf(&b, "\t%s toolimpl%d.Adapter\n", fieldName, i)
		}
	}
	fmt.Fprintf(&b, "}\n\n")

	// Providers struct (WF-GENERATOR-002)
	fmt.Fprintf(&b, "type Providers struct {\n")
	for _, pk := range providerKeys {
		fmt.Fprintf(&b, "\t%s model.Provider\n", snakeToCamel(pk))
	}
	fmt.Fprintf(&b, "}\n\n")

	// Registry constructor
	fmt.Fprintf(&b, "func Registry(adapters Adapters, providers Providers) (generated.Registry, error) {\n")
	fmt.Fprintf(&b, "\treturn generated.NewRegistry(\n")
	fmt.Fprintf(&b, "\t\tgenerated.WithManifest(ManifestJSON, DefinitionDigest),\n")
	for _, pk := range providerKeys {
		fmt.Fprintf(&b, "\t\tgenerated.BindModelProvider(%q, providers.%s),\n", pk, snakeToCamel(pk))
	}
	for i, g := range unit.Graphs {
		fmt.Fprintf(&b, "\t\tgenerated.BindGraph(graphbind%d.V%d, graphimpl%d.Graph),\n", i, g.Major, i)
	}
	for i, t := range unit.Tools {
		if t.HasAdapter {
			fieldName := snakeToCamel(t.Namespace) + snakeToCamel(t.NameSeg)
			if t.Major > 1 {
				fieldName += fmt.Sprintf("V%d", t.Major)
			}
			fmt.Fprintf(&b, "\t\tgenerated.BindToolRequired(toolbind%d.V%d, toolimpl%d.Tool, adapters.%s),\n", i, t.Major, i, fieldName)
		} else {
			fmt.Fprintf(&b, "\t\tgenerated.BindTool(toolbind%d.V%d, toolimpl%d.Tool),\n", i, t.Major, i)
		}
	}
	fmt.Fprintf(&b, "\t)\n")
	fmt.Fprintf(&b, "}\n")

	return format.Source([]byte(b.String()))
}

func snakeToCamel(s string) string {
	parts := strings.Split(s, "_")
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]) + p[1:])
	}
	return b.String()
}
