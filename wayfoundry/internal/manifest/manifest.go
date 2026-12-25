// Package manifest defines the canonical Wayfoundry 0.1 application manifest
// matching docs/reference/schemas/graph-manifest.schema.json, semantic digest
// calculation (WF-MANIFEST-028..031), and static topology/category validation (WF-FLOW-002).
package manifest

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
)

// ApplicationManifest is the root document emitted to internal/wayfoundrygen/manifest.gen.json.
type ApplicationManifest struct {
	SchemaVersion       string           `json:"schema_version"`
	RuntimeSpecVersion  string           `json:"runtime_spec_version"`
	CoreSpecVersion     string           `json:"core_spec_version"`
	CoreSourceCommit    string           `json:"core_source_commit"`
	ApplicationID       string           `json:"application_id"`
	DefinitionDigest    string           `json:"definition_digest"`
	ConfigurationDigest string           `json:"configuration_digest"`
	BuildID             string           `json:"build_id,omitempty"`
	Graphs              []GraphRecord    `json:"graphs"`
	Tools               []ToolRecord     `json:"tools"`
	Targets             []TargetRecord   `json:"targets,omitempty"`
	Contracts           []ContractRecord `json:"contracts"`
}

// SourceLocation locates a declaration or prompt file inside the repository (WF-MANIFEST-012..015).
type SourceLocation struct {
	Path        string `json:"path"`
	StartLine   int    `json:"start_line"`
	StartColumn int    `json:"start_column"`
	EndLine     int    `json:"end_line"`
	EndColumn   int    `json:"end_column"`
	Digest      string `json:"digest"`
}

// PublicContract records major version and canonical outcome behavior (WF-AUTHOR-049).
type PublicContract struct {
	MajorVersion     int               `json:"major_version"`
	PossibleOutcomes []string          `json:"possible_outcomes"`
	OutcomeBehavior  map[string]string `json:"outcome_behavior"`
}

// GraphLimits holds fully resolved finite limits for a graph (WF-MANIFEST-019).
type GraphLimits struct {
	WallClockMS int64 `json:"wall_clock_ms"`
	Transitions int64 `json:"transitions"`
	ModelCalls  int64 `json:"model_calls"`
	ToolCalls   int64 `json:"tool_calls"`
	Retries     int64 `json:"retries"`
	Concurrency int64 `json:"concurrency"`
}

// RecoveryPolicy records checkpoint and resume policies derived from durability profile (WF-MANIFEST-020).
type RecoveryPolicy struct {
	CheckpointPolicy string `json:"checkpoint_policy"`
	ResumePolicy     string `json:"resume_policy"`
}

// FieldMapping records one generated Input -> State field copy (WF-AUTHOR-060).
type FieldMapping struct {
	InputField string `json:"input_field"`
	StateField string `json:"state_field"`
}

// InitializationRecord records either generated field mappings or an explicit Init node.
type InitializationRecord struct {
	Mode     string         `json:"mode"` // "generated" | "explicit"
	Mappings []FieldMapping `json:"mappings,omitempty"`
	Node     string         `json:"node,omitempty"`
}

// NodeRecord describes one executable work node in a graph (WF-MANIFEST-017).
type NodeRecord struct {
	NodeID              string          `json:"node_id"`
	Kind                string          `json:"kind"`
	Description         string          `json:"description,omitempty"`
	Source              SourceLocation  `json:"source"`
	UsesGraph           string          `json:"uses_graph,omitempty"`
	UsesTool            string          `json:"uses_tool,omitempty"`
	UsesModel           string          `json:"uses_model,omitempty"`
	PromptSource        *SourceLocation `json:"prompt_source,omitempty"`
	ModelViewSchema     string          `json:"model_view_schema,omitempty"`
	ModelResponseSchema string          `json:"model_response_schema,omitempty"`
	Reducer             string          `json:"reducer,omitempty"`
}

// EdgeRecord describes one authoritative directed edge in a graph.
type EdgeRecord struct {
	EdgeID   string `json:"edge_id"`
	From     string `json:"from"`
	To       string `json:"to"`
	On       string `json:"on"`
	RouteKey string `json:"route_key,omitempty"`
	Label    string `json:"label,omitempty"`
}

// ParallelGroupRecord describes a Parallel fan-out/join region (WF-MANIFEST-033).
type ParallelGroupRecord struct {
	GroupID          string   `json:"group_id"`
	ForkNode         string   `json:"fork_node"`
	BranchEntryNodes []string `json:"branch_entry_nodes"`
	JoinNode         string   `json:"join_node"`
	EffectMode       string   `json:"effect_mode"`    // "pure_or_read" | "declared_independent"
	Mode             string   `json:"mode,omitempty"` // "isolated"
}

// CollectionRecord describes a Collection fan-out/join region.
type CollectionRecord struct {
	CollectionID   string   `json:"collection_id"`
	Selector       string   `json:"selector"`
	Key            string   `json:"key"`
	Item           string   `json:"item"`
	Join           string   `json:"join"`
	MaxItems       int64    `json:"max_items"`
	EffectMode     string   `json:"effect_mode"` // "pure_or_read" | "declared_independent"
	BranchOutcomes []string `json:"branch_outcomes,omitempty"`
}

// LoopRecord describes a bounded loop header (WF-FLOW-006).
type LoopRecord struct {
	LoopID    string `json:"loop_id"`
	Header    string `json:"header"`
	MaxVisits int64  `json:"max_visits"`
}

// GraphRecord describes one compiled graph in the manifest.
type GraphRecord struct {
	GraphID                  string                `json:"graph_id"`
	GraphDefinitionDigest    string                `json:"graph_definition_digest,omitempty"`
	GraphConfigurationDigest string                `json:"graph_configuration_digest,omitempty"`
	Category                 string                `json:"category"`
	MajorVersion             int                   `json:"major_version"`
	PublicContract           PublicContract        `json:"public_contract"`
	Description              string                `json:"description,omitempty"`
	Source                   SourceLocation        `json:"source"`
	InputSchema              string                `json:"input_schema"`
	StateSchema              string                `json:"state_schema"`
	OutputSchema             string                `json:"output_schema"`
	EntryNode                string                `json:"entry_node"`
	TerminalNodes            []string              `json:"terminal_nodes"`
	Initialization           InitializationRecord  `json:"initialization"`
	Nodes                    []NodeRecord          `json:"nodes"`
	Edges                    []EdgeRecord          `json:"edges"`
	ParallelGroups           []ParallelGroupRecord `json:"parallel_groups"`
	Collections              []CollectionRecord    `json:"collections"`
	Loops                    []LoopRecord          `json:"loops"`
	DeclaredGraphs           []string              `json:"declared_graphs"`
	DeclaredTools            []string              `json:"declared_tools"`
	DeclaredModels           []string              `json:"declared_models"`
	Limits                   GraphLimits           `json:"limits"`
	Recovery                 RecoveryPolicy        `json:"recovery"`
}

// IdempotencyCapability describes an external target's write-side deduplication capability.
type IdempotencyCapability struct {
	Supported   bool  `json:"supported"`
	RetentionMS int64 `json:"retention_ms,omitempty"`
}

// TargetRecord describes one reusable external-system target declared under app/targets/<name>/target.go.
type TargetRecord struct {
	TargetID             string                 `json:"target_id"`
	Description          string                 `json:"description,omitempty"`
	Source               SourceLocation         `json:"source"`
	Consistency          string                 `json:"consistency,omitempty"`
	SettleWindowMS       int64                  `json:"settle_window_ms,omitempty"`
	MaxReconcileAttempts uint32                 `json:"max_reconcile_attempts,omitempty"`
	IdempotencyKeys      *IdempotencyCapability `json:"idempotency_keys,omitempty"`
	Unverifiable         bool                   `json:"unverifiable,omitempty"`
}

// ToolTargetSpec records a tool's resolved external-system target capabilities and per-tool overrides.
type ToolTargetSpec struct {
	BaseTargetID         string                 `json:"base_target_id,omitempty"`
	Overrides            []string               `json:"overrides,omitempty"`
	Consistency          string                 `json:"consistency,omitempty"`
	SettleWindowMS       int64                  `json:"settle_window_ms,omitempty"`
	MaxReconcileAttempts uint32                 `json:"max_reconcile_attempts,omitempty"`
	IdempotencyKeys      *IdempotencyCapability `json:"idempotency_keys,omitempty"`
	Reconcilable         bool                   `json:"reconcilable,omitempty"`
	Unverifiable         bool                   `json:"unverifiable,omitempty"`
}

// ToolRecord describes one compiled tool in the manifest.
type ToolRecord struct {
	ToolID               string          `json:"tool_id"`
	ToolDefinitionDigest string          `json:"tool_definition_digest,omitempty"`
	MajorVersion         int             `json:"major_version"`
	PublicContract       PublicContract  `json:"public_contract"`
	Description          string          `json:"description,omitempty"`
	Source               SourceLocation  `json:"source"`
	InputSchema          string          `json:"input_schema"`
	OutputSchema         string          `json:"output_schema"`
	Effects              []string        `json:"effects"`
	ResourceScopes       []string        `json:"resource_scopes"`
	ApprovalRequired     bool            `json:"approval_required"`
	RetryPolicy          string          `json:"retry_policy"`
	Target               *ToolTargetSpec `json:"target,omitempty"`
}

// ContractRecord describes one compiled JSON Schema 2020-12 contract.
type ContractRecord struct {
	ContractID string `json:"contract_id"`
	Kind       string `json:"kind"`
	SchemaRef  string `json:"schema_ref"`
	Version    string `json:"version"`
	Digest     string `json:"digest"`
}

// Canonical outcome behavior tables (WF-AUTHOR-006, WF-AUTHOR-033, WF-MANIFEST-036..038).
var GraphOutcomeBehavior = map[string]string{
	"succeeded":           "The graph returned contract-valid Output through flow.Finish.",
	"empty":               "The graph completed with no qualifying domain result and no ordinary failure.",
	"failed":              "The graph ended with a structured failure and did not report success.",
	"partially_completed": "The graph preserved known completed work together with an unmet promised result.",
	"outcome_unknown":     "The graph could not prove whether a reachable external effect completed.",
}

var ToolOutcomeBehavior = map[string]string{
	"ok":      "The tool returned contract-valid Output and confirmed completion.",
	"empty":   "The tool found no qualifying result and did not fail.",
	"partial": "The tool returned partial Output together with a structured failure.",
	"failed":  "The tool returned a structured failure and no Output.",
	"unknown": "The runtime could not prove whether the external effect completed; the tool returned no ordinary success.",
}

// GraphOutcomeOrder is the canonical ordering for graph possible_outcomes (WF-MANIFEST-036).
var GraphOutcomeOrder = []string{"succeeded", "empty", "failed", "partially_completed", "outcome_unknown"}

// ToolOutcomeOrder is the canonical ordering for tool possible_outcomes (WF-MANIFEST-038).
var ToolOutcomeOrder = []string{"ok", "empty", "partial", "failed", "unknown"}

// BuildGraphPublicContract constructs a canonical PublicContract for a graph.
func BuildGraphPublicContract(major int, outcomes map[string]bool) PublicContract {
	var ordered []string
	behavior := make(map[string]string)
	for _, o := range GraphOutcomeOrder {
		if outcomes[o] {
			ordered = append(ordered, o)
			behavior[o] = GraphOutcomeBehavior[o]
		}
	}
	return PublicContract{
		MajorVersion:     major,
		PossibleOutcomes: ordered,
		OutcomeBehavior:  behavior,
	}
}

// BuildToolPublicContract constructs a canonical PublicContract for a tool.
func BuildToolPublicContract(major int, effects []string) PublicContract {
	outcomes := map[string]bool{
		"ok":      true,
		"empty":   true,
		"partial": true,
		"failed":  true,
	}
	for _, e := range effects {
		if e == "write" || e == "communicate" || e == "destroy" {
			outcomes["unknown"] = true
		}
	}
	var ordered []string
	behavior := make(map[string]string)
	for _, o := range ToolOutcomeOrder {
		if outcomes[o] {
			ordered = append(ordered, o)
			behavior[o] = ToolOutcomeBehavior[o]
		}
	}
	return PublicContract{
		MajorVersion:     major,
		PossibleOutcomes: ordered,
		OutcomeBehavior:  behavior,
	}
}

// Canonicalize sorts top-level and set-like arrays per WF-MANIFEST-005 and WF-MANIFEST-009.
func (m *ApplicationManifest) Canonicalize() {
	sort.Slice(m.Graphs, func(i, j int) bool { return m.Graphs[i].GraphID < m.Graphs[j].GraphID })
	sort.Slice(m.Tools, func(i, j int) bool { return m.Tools[i].ToolID < m.Tools[j].ToolID })
	sort.Slice(m.Targets, func(i, j int) bool { return m.Targets[i].TargetID < m.Targets[j].TargetID })
	sort.Slice(m.Contracts, func(i, j int) bool { return m.Contracts[i].ContractID < m.Contracts[j].ContractID })
	for i := range m.Tools {
		if m.Tools[i].Target != nil && len(m.Tools[i].Target.Overrides) > 0 {
			sort.Strings(m.Tools[i].Target.Overrides)
		}
	}
	for i := range m.Graphs {
		g := &m.Graphs[i]
		sort.Strings(g.TerminalNodes)
		sort.Strings(g.DeclaredGraphs)
		sort.Strings(g.DeclaredTools)
		sort.Strings(g.DeclaredModels)
		if g.Initialization.Mode == "generated" {
			sort.Slice(g.Initialization.Mappings, func(a, b int) bool {
				return g.Initialization.Mappings[a].InputField < g.Initialization.Mappings[b].InputField
			})
		}
		if g.Edges == nil {
			g.Edges = []EdgeRecord{}
		}
		if g.ParallelGroups == nil {
			g.ParallelGroups = []ParallelGroupRecord{}
		}
		if g.Collections == nil {
			g.Collections = []CollectionRecord{}
		}
		if g.Loops == nil {
			g.Loops = []LoopRecord{}
		}
		if g.DeclaredGraphs == nil {
			g.DeclaredGraphs = []string{}
		}
		if g.DeclaredTools == nil {
			g.DeclaredTools = []string{}
		}
		if g.DeclaredModels == nil {
			g.DeclaredModels = []string{}
		}
	}
	if m.Tools == nil {
		m.Tools = []ToolRecord{}
	}
}

// GraphClosure holds the canonically sorted transitive dependencies of one graph.
type GraphClosure struct {
	GraphIDs    []string
	ToolIDs     []string
	Models      []string
	Effects     []string
	ContractIDs []string
}

// TransitiveClosure computes the sorted transitive closure of graphID:
// itself, all transitively called subgraphs, all declared tools, all declared model profiles,
// all reachable tool effects, and all referenced contract IDs.
func (m *ApplicationManifest) TransitiveClosure(graphID string) (GraphClosure, error) {
	graphMap := make(map[string]GraphRecord, len(m.Graphs))
	for _, g := range m.Graphs {
		graphMap[g.GraphID] = g
	}
	toolMap := make(map[string]ToolRecord, len(m.Tools))
	for _, t := range m.Tools {
		toolMap[t.ToolID] = t
	}
	if _, ok := graphMap[graphID]; !ok {
		return GraphClosure{}, fmt.Errorf("graph %q not found in manifest", graphID)
	}

	seenGraphs := map[string]bool{graphID: true}
	queue := []string{graphID}
	seenTools := map[string]bool{}
	seenModels := map[string]bool{}
	seenContracts := map[string]bool{}
	seenEffects := map[string]bool{}

	addContract := func(cid string) {
		if cid != "" {
			seenContracts[cid] = true
		}
	}

	for len(queue) > 0 {
		curID := queue[0]
		queue = queue[1:]
		g := graphMap[curID]

		addContract(g.InputSchema)
		addContract(g.StateSchema)
		addContract(g.OutputSchema)
		for _, n := range g.Nodes {
			addContract(n.ModelViewSchema)
			addContract(n.ModelResponseSchema)
			if n.UsesGraph != "" {
				if _, ok := graphMap[n.UsesGraph]; ok && !seenGraphs[n.UsesGraph] {
					seenGraphs[n.UsesGraph] = true
					queue = append(queue, n.UsesGraph)
				}
			}
			if n.UsesTool != "" {
				seenTools[n.UsesTool] = true
			}
			if n.UsesModel != "" {
				seenModels[n.UsesModel] = true
			}
		}
		for _, cg := range g.DeclaredGraphs {
			if _, ok := graphMap[cg]; ok && !seenGraphs[cg] {
				seenGraphs[cg] = true
				queue = append(queue, cg)
			}
		}
		for _, tid := range g.DeclaredTools {
			seenTools[tid] = true
		}
		for _, mp := range g.DeclaredModels {
			seenModels[mp] = true
		}
	}

	for tid := range seenTools {
		if t, ok := toolMap[tid]; ok {
			addContract(t.InputSchema)
			addContract(t.OutputSchema)
			for _, eff := range t.Effects {
				seenEffects[eff] = true
			}
		}
	}

	toSorted := func(s map[string]bool) []string {
		out := make([]string, 0, len(s))
		for k := range s {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}

	return GraphClosure{
		GraphIDs:    toSorted(seenGraphs),
		ToolIDs:     toSorted(seenTools),
		Models:      toSorted(seenModels),
		Effects:     toSorted(seenEffects),
		ContractIDs: toSorted(seenContracts),
	}, nil
}

func projectGraphSemantic(g GraphRecord) map[string]any {
	nodesProj := make([]map[string]any, 0, len(g.Nodes))
	for _, n := range g.Nodes {
		np := map[string]any{
			"node_id": n.NodeID,
			"kind":    n.Kind,
		}
		if n.UsesGraph != "" {
			np["uses_graph"] = n.UsesGraph
		}
		if n.UsesTool != "" {
			np["uses_tool"] = n.UsesTool
		}
		if n.UsesModel != "" {
			np["uses_model"] = n.UsesModel
		}
		if n.PromptSource != nil {
			np["prompt_digest"] = n.PromptSource.Digest
			np["prompt_path"] = n.PromptSource.Path
		}
		if n.ModelViewSchema != "" {
			np["model_view_schema"] = n.ModelViewSchema
		}
		if n.ModelResponseSchema != "" {
			np["model_response_schema"] = n.ModelResponseSchema
		}
		if n.Reducer != "" {
			np["reducer"] = n.Reducer
		}
		nodesProj = append(nodesProj, np)
	}
	edgesProj := make([]map[string]any, 0, len(g.Edges))
	for _, e := range g.Edges {
		ep := map[string]any{
			"edge_id": e.EdgeID,
			"from":    e.From,
			"to":      e.To,
			"on":      e.On,
		}
		if e.RouteKey != "" {
			ep["route_key"] = e.RouteKey
		}
		edgesProj = append(edgesProj, ep)
	}
	return map[string]any{
		"graph_id":        g.GraphID,
		"category":        g.Category,
		"major_version":   g.MajorVersion,
		"public_contract": g.PublicContract,
		"input_schema":    g.InputSchema,
		"state_schema":    g.StateSchema,
		"output_schema":   g.OutputSchema,
		"entry_node":      g.EntryNode,
		"terminal_nodes":  g.TerminalNodes,
		"initialization":  g.Initialization,
		"nodes":           nodesProj,
		"edges":           edgesProj,
		"parallel_groups": g.ParallelGroups,
		"collections":     g.Collections,
		"loops":           g.Loops,
		"declared_graphs": g.DeclaredGraphs,
		"declared_tools":  g.DeclaredTools,
		"declared_models": g.DeclaredModels,
		"limits":          g.Limits,
		"recovery":        g.Recovery,
	}
}

func projectTargetSemantic(t TargetRecord) map[string]any {
	p := map[string]any{
		"target_id": t.TargetID,
	}
	if t.Consistency != "" {
		p["consistency"] = t.Consistency
	}
	if t.SettleWindowMS > 0 {
		p["settle_window_ms"] = t.SettleWindowMS
	}
	if t.MaxReconcileAttempts > 0 {
		p["max_reconcile_attempts"] = t.MaxReconcileAttempts
	}
	if t.IdempotencyKeys != nil {
		p["idempotency_keys"] = t.IdempotencyKeys
	}
	if t.Unverifiable {
		p["unverifiable"] = true
	}
	return p
}

func projectToolSemantic(t ToolRecord) map[string]any {
	p := map[string]any{
		"tool_id":           t.ToolID,
		"major_version":     t.MajorVersion,
		"public_contract":   t.PublicContract,
		"input_schema":      t.InputSchema,
		"output_schema":     t.OutputSchema,
		"effects":           t.Effects,
		"resource_scopes":   t.ResourceScopes,
		"approval_required": t.ApprovalRequired,
		"retry_policy":      t.RetryPolicy,
	}
	if t.Target != nil {
		p["target"] = t.Target
	}
	return p
}

// ComputeGraphDefinitionDigest calculates SHA-256 over the RFC 8785 semantic projection
// of graphID and its transitive dependencies (called subgraphs, used tools, and referenced contracts).
// Editing unrelated graphs, tools, or contracts does not alter this digest.
func (m *ApplicationManifest) ComputeGraphDefinitionDigest(graphID string) (string, error) {
	closure, err := m.TransitiveClosure(graphID)
	if err != nil {
		return "", err
	}
	graphMap := make(map[string]GraphRecord, len(m.Graphs))
	for _, g := range m.Graphs {
		graphMap[g.GraphID] = g
	}
	toolMap := make(map[string]ToolRecord, len(m.Tools))
	for _, t := range m.Tools {
		toolMap[t.ToolID] = t
	}
	contractMap := make(map[string]ContractRecord, len(m.Contracts))
	for _, c := range m.Contracts {
		contractMap[c.ContractID] = c
	}

	graphsProj := make([]map[string]any, 0, len(closure.GraphIDs))
	for _, gid := range closure.GraphIDs {
		graphsProj = append(graphsProj, projectGraphSemantic(graphMap[gid]))
	}
	toolsProj := make([]map[string]any, 0, len(closure.ToolIDs))
	for _, tid := range closure.ToolIDs {
		if t, ok := toolMap[tid]; ok {
			toolsProj = append(toolsProj, projectToolSemantic(t))
		}
	}
	contractsProj := make([]ContractRecord, 0, len(closure.ContractIDs))
	for _, cid := range closure.ContractIDs {
		if c, ok := contractMap[cid]; ok {
			contractsProj = append(contractsProj, c)
		}
	}

	proj := map[string]any{
		"schema_version":       m.SchemaVersion,
		"runtime_spec_version": m.RuntimeSpecVersion,
		"core_spec_version":    m.CoreSpecVersion,
		"core_source_commit":   m.CoreSourceCommit,
		"application_id":       m.ApplicationID,
		"root_graph_id":        graphID,
		"graphs":               graphsProj,
		"tools":                toolsProj,
		"contracts":            contractsProj,
	}
	digest, _, err := canon.DigestJSON(proj)
	return digest, err
}

// ComputeToolDefinitionDigest computes SHA-256 over the canonical semantic definition of toolID,
// including its input/output contract schema digests when present in the manifest.
func (m *ApplicationManifest) ComputeToolDefinitionDigest(toolID string) (string, error) {
	t, ok := m.FindTool(toolID)
	if !ok {
		return "", fmt.Errorf("tool %q not found in manifest", toolID)
	}
	contractMap := make(map[string]ContractRecord, len(m.Contracts))
	for _, c := range m.Contracts {
		contractMap[c.ContractID] = c
	}
	proj := projectToolSemantic(t)
	if c, ok := contractMap[t.InputSchema]; ok && c.Digest != "" {
		proj["input_schema_digest"] = c.Digest
	}
	if c, ok := contractMap[t.OutputSchema]; ok && c.Digest != "" {
		proj["output_schema_digest"] = c.Digest
	}
	digest, _, err := canon.DigestJSON(proj)
	return digest, err
}

// PopulateToolDefinitionDigests computes and populates ToolDefinitionDigest for every tool in the manifest.
func (m *ApplicationManifest) PopulateToolDefinitionDigests() error {
	for i := range m.Tools {
		dig, err := m.ComputeToolDefinitionDigest(m.Tools[i].ToolID)
		if err != nil {
			return err
		}
		m.Tools[i].ToolDefinitionDigest = dig
	}
	return nil
}

// ToolDefinitionDigest returns the tool's semantic digest, computing it on the fly if unset.
func (m *ApplicationManifest) ToolDefinitionDigest(toolID string) string {
	if t, ok := m.FindTool(toolID); ok && t.ToolDefinitionDigest != "" {
		return t.ToolDefinitionDigest
	}
	dig, err := m.ComputeToolDefinitionDigest(toolID)
	if err != nil {
		return ""
	}
	return dig
}

// ComputeDefinitionDigest calculates SHA-256 over the RFC 8785 semantic projection
// excluding description, label, build_id, Go source line/col ranges, and definition_digest (WF-MANIFEST-028..031).
func (m *ApplicationManifest) ComputeDefinitionDigest() (string, error) {
	// Build semantic projection without volatile/doc fields.
	graphsProj := make([]map[string]any, 0, len(m.Graphs))
	for _, g := range m.Graphs {
		graphsProj = append(graphsProj, projectGraphSemantic(g))
	}

	toolsProj := make([]map[string]any, 0, len(m.Tools))
	for _, t := range m.Tools {
		toolsProj = append(toolsProj, projectToolSemantic(t))
	}

	proj := map[string]any{
		"schema_version":       m.SchemaVersion,
		"runtime_spec_version": m.RuntimeSpecVersion,
		"core_spec_version":    m.CoreSpecVersion,
		"core_source_commit":   m.CoreSourceCommit,
		"application_id":       m.ApplicationID,
		"graphs":               graphsProj,
		"tools":                toolsProj,
		"contracts":            m.Contracts,
	}
	if len(m.Targets) > 0 {
		targetsProj := make([]map[string]any, 0, len(m.Targets))
		for _, tgt := range m.Targets {
			targetsProj = append(targetsProj, projectTargetSemantic(tgt))
		}
		proj["targets"] = targetsProj
	}
	digest, _, err := canon.DigestJSON(proj)
	return digest, err
}

// ParseAndValidate strictly decodes a manifest JSON document and validates structural,
// category, reachability, router exhaustiveness, and bounded-cycle invariants (WF-FLOW-002, WF-MANIFEST-016..020).
func ParseAndValidate(raw []byte) (*ApplicationManifest, error) {
	// Reject recursive topology trees explicitly (WF-FLOW-001, WF-MANIFEST-016).
	val, err := canon.DecodeStrict(raw)
	if err != nil {
		return nil, fmt.Errorf("manifest JSON error: %w", err)
	}
	if obj, ok := val.(map[string]any); ok {
		if gs, ok := obj["graphs"].([]any); ok {
			for _, g := range gs {
				if gobj, ok := g.(map[string]any); ok {
					if _, hasTopo := gobj["topology"]; hasTopo {
						return nil, fmt.Errorf("WF-FLOW-001: recursive topology trees are forbidden")
					}
				}
			}
		}
	}

	var m ApplicationManifest
	if err := canon.DecodeStrictInto(raw, &m); err != nil {
		return nil, fmt.Errorf("manifest schema error: %w", err)
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return &m, nil
}

// ValidationIssue describes a single static manifest, category, or topology violation
// with requirement ID, offending entity IDs, optional source location, and remediation hint.
type ValidationIssue struct {
	RequirementID string         `json:"requirement_id"`
	GraphID       string         `json:"graph_id,omitempty"`
	NodeID        string         `json:"node_id,omitempty"`
	ToolID        string         `json:"tool_id,omitempty"`
	ChildGraphID  string         `json:"child_graph_id,omitempty"`
	EdgeID        string         `json:"edge_id,omitempty"`
	LoopID        string         `json:"loop_id,omitempty"`
	Source        SourceLocation `json:"source,omitempty"`
	Message       string         `json:"message"`
	Hint          string         `json:"hint,omitempty"`
}

func (v ValidationIssue) String() string {
	if v.Hint != "" {
		return fmt.Sprintf("%s: %s (hint: %s)", v.RequirementID, v.Message, v.Hint)
	}
	return fmt.Sprintf("%s: %s", v.RequirementID, v.Message)
}

// Validate checks manifest versions, category rules, reachability, routers, parallel/collection boundaries, and bounded cycles.
// It returns a combined error if one or more validation issues exist.
func (m *ApplicationManifest) Validate() error {
	issues := m.ValidateAll()
	if len(issues) == 0 {
		return nil
	}
	var b strings.Builder
	for i, iss := range issues {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(iss.String())
	}
	return fmt.Errorf("%s", b.String())
}

// ValidateAll collects all static manifest, category, topology, router, reachability, and bounded-cycle violations
// without stopping at the first error.
func (m *ApplicationManifest) ValidateAll() []ValidationIssue {
	var issues []ValidationIssue

	if m.SchemaVersion != wayfoundry.SpecVersion {
		issues = append(issues, ValidationIssue{
			RequirementID: "WF-CONFORMANCE-005",
			Message:       fmt.Sprintf("unsupported manifest schema_version %q (expected %q)", m.SchemaVersion, wayfoundry.SpecVersion),
			Hint:          "Recompile the application with a matching WayFoundry CLI version.",
		})
	}
	if m.RuntimeSpecVersion != wayfoundry.SpecVersion {
		issues = append(issues, ValidationIssue{
			RequirementID: "WF-CONFORMANCE-005",
			Message:       fmt.Sprintf("unsupported runtime_spec_version %q (expected %q)", m.RuntimeSpecVersion, wayfoundry.SpecVersion),
			Hint:          fmt.Sprintf("Update runtime_spec_version in config/application.yaml to %q and recompile.", wayfoundry.SpecVersion),
		})
	}
	if m.CoreSpecVersion != wayfoundry.CoreSpecVersion || m.CoreSourceCommit != wayfoundry.CoreSourceCommit {
		issues = append(issues, ValidationIssue{
			RequirementID: "WF-CONFORMANCE-005",
			Message:       fmt.Sprintf("incompatible core baseline %s@%s", m.CoreSpecVersion, m.CoreSourceCommit),
			Hint:          "Recompile the manifest with the current WayFoundry toolchain.",
		})
	}
	if len(m.Graphs) == 0 {
		issues = append(issues, ValidationIssue{
			RequirementID: "WF-GRAPH-005",
			Message:       "manifest must contain at least one graph",
			Hint:          "Create at least one graph under app/orchestrators/, app/tasks/, or app/contexts/ using `wayfoundry generate graph`.",
		})
		return issues
	}

	targetMap := make(map[string]TargetRecord, len(m.Targets))
	for _, tgt := range m.Targets {
		if _, dup := targetMap[tgt.TargetID]; dup {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-GRAPH-006",
				Source:        tgt.Source,
				Message:       fmt.Sprintf("duplicate target_id %q", tgt.TargetID),
				Hint:          "Ensure each shared target has a unique directory under app/targets/.",
			})
			continue
		}
		if tgt.Consistency != "" && tgt.Consistency != "strong" && tgt.Consistency != "eventual" {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-TOOL-012",
				Source:        tgt.Source,
				Message:       fmt.Sprintf("target %s has invalid consistency %q", tgt.TargetID, tgt.Consistency),
			})
		}
		targetMap[tgt.TargetID] = tgt
	}

	toolMap := make(map[string]ToolRecord, len(m.Tools))
	for _, t := range m.Tools {
		if _, dup := toolMap[t.ToolID]; dup {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-GRAPH-006",
				ToolID:        t.ToolID,
				Source:        t.Source,
				Message:       fmt.Sprintf("duplicate tool_id %q", t.ToolID),
				Hint:          "Ensure each tool has a unique namespace/name/version directory under app/tools/.",
			})
			continue
		}
		if t.Target != nil {
			if t.Target.BaseTargetID != "" {
				if _, ok := targetMap[t.Target.BaseTargetID]; !ok {
					issues = append(issues, ValidationIssue{
						RequirementID: "WF-TOOL-012",
						ToolID:        t.ToolID,
						Source:        t.Source,
						Message:       fmt.Sprintf("tool %s references undeclared target %q", t.ToolID, t.Target.BaseTargetID),
						Hint:          "Declare the shared target under app/targets/<name>/target.go and run `wayfoundry compile`.",
					})
				}
			}
			if t.Target.Consistency != "" && t.Target.Consistency != "strong" && t.Target.Consistency != "eventual" {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-TOOL-012",
					ToolID:        t.ToolID,
					Source:        t.Source,
					Message:       fmt.Sprintf("tool %s has invalid target consistency %q", t.ToolID, t.Target.Consistency),
				})
			}
		}
		toolMap[t.ToolID] = t
	}
	graphMap := make(map[string]GraphRecord, len(m.Graphs))
	for _, g := range m.Graphs {
		if _, dup := graphMap[g.GraphID]; dup {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-GRAPH-006",
				GraphID:       g.GraphID,
				Source:        g.Source,
				Message:       fmt.Sprintf("duplicate graph_id %q", g.GraphID),
				Hint:          "Ensure each graph has a unique category/name/version directory under app/.",
			})
			continue
		}
		graphMap[g.GraphID] = g
	}

	for _, g := range m.Graphs {
		issues = append(issues, validateGraphAll(g, graphMap, toolMap)...)
	}
	return issues
}

func validateGraphAll(g GraphRecord, graphs map[string]GraphRecord, tools map[string]ToolRecord) []ValidationIssue {
	var issues []ValidationIssue

	// Category enforcement (WF-CATEGORY-001..003)
	switch g.Category {
	case "orchestrator":
		for _, tid := range g.DeclaredTools {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-CATEGORY-001",
				GraphID:       g.GraphID,
				ToolID:        tid,
				Source:        g.Source,
				Message:       fmt.Sprintf("orchestrator %s must not declare tool %s", g.GraphID, tid),
				Hint:          fmt.Sprintf("Orchestrators coordinate subgraphs and cannot bind tools directly. Remove %s from flow.Uses(...) and move the tool call into a Task (or ContextGraph if pure/read), then invoke it via flow.Call(...).", tid),
			})
		}
		for _, cg := range g.DeclaredGraphs {
			child, ok := graphs[cg]
			if !ok {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-GRAPH-006",
					GraphID:       g.GraphID,
					ChildGraphID:  cg,
					Source:        g.Source,
					Message:       fmt.Sprintf("undeclared child graph %s in %s", cg, g.GraphID),
					Hint:          fmt.Sprintf("Define %s under app/contexts/ or app/tasks/ and run `wayfoundry compile`.", cg),
				})
				continue
			}
			if child.Category != "context" && child.Category != "task" {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-CATEGORY-001",
					GraphID:       g.GraphID,
					ChildGraphID:  cg,
					Source:        g.Source,
					Message:       fmt.Sprintf("orchestrator %s cannot call %s (%s)", g.GraphID, cg, child.Category),
					Hint:          fmt.Sprintf("Orchestrators may only call context or task graphs. Refactor %s into a task or context graph instead of nesting orchestrators.", cg),
				})
			}
		}
	case "context":
		for _, cg := range g.DeclaredGraphs {
			child, ok := graphs[cg]
			if !ok {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-GRAPH-006",
					GraphID:       g.GraphID,
					ChildGraphID:  cg,
					Source:        g.Source,
					Message:       fmt.Sprintf("undeclared child graph %s in %s", cg, g.GraphID),
					Hint:          fmt.Sprintf("Define context graph %s under app/contexts/ and run `wayfoundry compile`.", cg),
				})
				continue
			}
			if child.Category != "context" {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-CATEGORY-002",
					GraphID:       g.GraphID,
					ChildGraphID:  cg,
					Source:        g.Source,
					Message:       fmt.Sprintf("context graph %s cannot call %s (%s)", g.GraphID, cg, child.Category),
					Hint:          fmt.Sprintf("ContextGraphs are read-only and may only call other context graphs. Move the call to %s (%s) into an Orchestrator.", cg, child.Category),
				})
			}
		}
		for _, tid := range g.DeclaredTools {
			t, ok := tools[tid]
			if !ok {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-GRAPH-006",
					GraphID:       g.GraphID,
					ToolID:        tid,
					Source:        g.Source,
					Message:       fmt.Sprintf("undeclared tool %s in %s", tid, g.GraphID),
					Hint:          fmt.Sprintf("Define tool %s under app/tools/ and run `wayfoundry compile`.", tid),
				})
				continue
			}
			var prohibited []string
			for _, eff := range t.Effects {
				if eff != "pure" && eff != "read" {
					prohibited = append(prohibited, eff)
				}
			}
			if len(prohibited) > 0 {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-CATEGORY-002",
					GraphID:       g.GraphID,
					ToolID:        tid,
					Source:        g.Source,
					Message:       fmt.Sprintf("context graph %s cannot bind %s effect via %s", g.GraphID, strings.Join(prohibited, "/"), tid),
					Hint:          fmt.Sprintf("ContextGraphs are read-only and may only bind pure or read tools. Move %s (effects: %v) into a Task under app/tasks/ and coordinate it from an Orchestrator.", tid, t.Effects),
				})
			}
		}
	case "task":
		for _, cg := range g.DeclaredGraphs {
			child, ok := graphs[cg]
			if !ok {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-GRAPH-006",
					GraphID:       g.GraphID,
					ChildGraphID:  cg,
					Source:        g.Source,
					Message:       fmt.Sprintf("undeclared child graph %s in %s", cg, g.GraphID),
					Hint:          fmt.Sprintf("Define context graph %s under app/contexts/ and run `wayfoundry compile`.", cg),
				})
				continue
			}
			if child.Category != "context" {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-CATEGORY-003",
					GraphID:       g.GraphID,
					ChildGraphID:  cg,
					Source:        g.Source,
					Message:       fmt.Sprintf("task %s cannot call %s (%s)", g.GraphID, cg, child.Category),
					Hint:          fmt.Sprintf("Tasks may only call context graphs. Coordinate multiple Tasks (such as %s) from an Orchestrator under app/orchestrators/.", cg),
				})
			}
		}
	default:
		issues = append(issues, ValidationIssue{
			RequirementID: "WF-GRAPH-004",
			GraphID:       g.GraphID,
			Source:        g.Source,
			Message:       fmt.Sprintf("invalid graph category %q", g.Category),
			Hint:          "Graph category must be one of orchestrator, task, or context.",
		})
	}

	nodeMap := make(map[string]NodeRecord, len(g.Nodes))
	for _, n := range g.Nodes {
		if _, dup := nodeMap[n.NodeID]; dup {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-GRAPH-006",
				GraphID:       g.GraphID,
				NodeID:        n.NodeID,
				Source:        n.Source,
				Message:       fmt.Sprintf("duplicate node_id %s", n.NodeID),
				Hint:          "Use distinct exported handler names for distinct nodes in the graph.",
			})
			continue
		}
		nodeMap[n.NodeID] = n
	}
	_, hasEntry := nodeMap[g.EntryNode]
	if !hasEntry {
		issues = append(issues, ValidationIssue{
			RequirementID: "WF-GRAPH-005",
			GraphID:       g.GraphID,
			Source:        g.Source,
			Message:       fmt.Sprintf("entry_node %s missing from nodes", g.EntryNode),
			Hint:          "Declare a valid start node via flow.Chain(...) or flow.Edges(flow.StartAt(...), ...).",
		})
	}
	if len(g.TerminalNodes) == 0 {
		issues = append(issues, ValidationIssue{
			RequirementID: "WF-GRAPH-005",
			GraphID:       g.GraphID,
			Source:        g.Source,
			Message:       fmt.Sprintf("graph %s has no terminal nodes", g.GraphID),
			Hint:          "Wrap at least one terminal handler with flow.Finish(...).",
		})
	}

	outEdges := make(map[string][]EdgeRecord)
	seenExactEdge := make(map[string]string)
	for _, e := range g.Edges {
		fromNode, fromOK := nodeMap[e.From]
		if !fromOK {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-GRAPH-006",
				GraphID:       g.GraphID,
				EdgeID:        e.EdgeID,
				Source:        g.Source,
				Message:       fmt.Sprintf("edge %s source %s not found", e.EdgeID, e.From),
				Hint:          "Ensure every edge source node is declared in flow.Nodes or flow.Edges.",
			})
			continue
		}
		if _, toOK := nodeMap[e.To]; !toOK {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-GRAPH-006",
				GraphID:       g.GraphID,
				EdgeID:        e.EdgeID,
				Source:        g.Source,
				Message:       fmt.Sprintf("edge %s target %s not found", e.EdgeID, e.To),
				Hint:          "Ensure every edge target node is declared in flow.Nodes or flow.Edges.",
			})
			continue
		}
		exactKey := e.From + "|" + e.To + "|" + e.On + "|" + e.RouteKey
		if prevEdgeID, dup := seenExactEdge[exactKey]; dup {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-FLOW-002",
				GraphID:       g.GraphID,
				NodeID:        e.From,
				EdgeID:        e.EdgeID,
				Source:        fromNode.Source,
				Message:       fmt.Sprintf("duplicate edge %s (%s -> %s on %s) already declared by %s", e.EdgeID, e.From, e.To, e.On, prevEdgeID),
				Hint:          "Remove redundant flow.Edge(...) declarations; flow.Parallel already declares fork->branch and branch->join edges automatically.",
			})
			continue
		}
		seenExactEdge[exactKey] = e.EdgeID
		if fromNode.Kind == "finish" {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-FLOW-001",
				GraphID:       g.GraphID,
				NodeID:        e.From,
				EdgeID:        e.EdgeID,
				Source:        fromNode.Source,
				Message:       fmt.Sprintf("terminal finish node %s cannot have outgoing edge %s", e.From, e.EdgeID),
				Hint:          fmt.Sprintf("Remove outgoing edge %s from terminal flow.Finish node %s.", e.EdgeID, NodeShortName(e.From)),
			})
		}
		outEdges[e.From] = append(outEdges[e.From], e)
	}

	// Validate parallel groups: unique group IDs, valid fork/join/branches, no duplicate branch handlers,
	// and strict region-boundary entry rules (WF-FLOW-002, WF-AUTHOR-018)
	parallelForks := make(map[string]string)                 // forkNode -> groupID
	parallelBranchJoin := make(map[string]string)            // branchNode -> joinNode
	parallelBranchFork := make(map[string]string)            // branchNode -> forkNode
	parallelBranchGroup := make(map[string]string)           // branchNode -> groupID
	parallelJoinBranches := make(map[string]map[string]bool) // joinNode -> set of branchNodes
	parallelJoinGroup := make(map[string]string)             // joinNode -> groupID
	seenParallelGroups := make(map[string]bool)
	for _, pg := range g.ParallelGroups {
		if seenParallelGroups[pg.GroupID] {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-FLOW-002",
				GraphID:       g.GraphID,
				Source:        g.Source,
				Message:       fmt.Sprintf("duplicate parallel group_id %q in graph %s", pg.GroupID, g.GraphID),
				Hint:          fmt.Sprintf("Give each flow.Parallel(...) in %s a unique name.", g.GraphID),
			})
		}
		seenParallelGroups[pg.GroupID] = true
		if prevGroup, dupFork := parallelForks[pg.ForkNode]; dupFork {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-FLOW-002",
				GraphID:       g.GraphID,
				NodeID:        pg.ForkNode,
				Source:        nodeMap[pg.ForkNode].Source,
				Message:       fmt.Sprintf("node %s cannot be the fork of multiple parallel groups (%s and %s)", pg.ForkNode, prevGroup, pg.GroupID),
				Hint:          "Use distinct fork nodes for distinct flow.Parallel(...) regions.",
			})
		}
		parallelForks[pg.ForkNode] = pg.GroupID
		if prevGroup, dupJoin := parallelJoinGroup[pg.JoinNode]; dupJoin {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-FLOW-002",
				GraphID:       g.GraphID,
				NodeID:        pg.JoinNode,
				Source:        nodeMap[pg.JoinNode].Source,
				Message:       fmt.Sprintf("node %s cannot be the join of multiple parallel groups (%s and %s)", pg.JoinNode, prevGroup, pg.GroupID),
				Hint:          "Use distinct join handlers for distinct flow.Parallel(...) regions.",
			})
		}
		parallelJoinGroup[pg.JoinNode] = pg.GroupID
		if pg.ForkNode == pg.JoinNode {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-FLOW-002",
				GraphID:       g.GraphID,
				NodeID:        pg.ForkNode,
				Source:        nodeMap[pg.ForkNode].Source,
				Message:       fmt.Sprintf("parallel group %s cannot use the same node %s as both fork and join", pg.GroupID, pg.ForkNode),
				Hint:          "Declare a separate join handler for flow.Parallel(...).Join(...).",
			})
		}
		if _, ok := nodeMap[pg.ForkNode]; !ok {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-AUTHOR-018",
				GraphID:       g.GraphID,
				NodeID:        pg.ForkNode,
				Source:        g.Source,
				Message:       fmt.Sprintf("parallel group %s fork node %s not found", pg.GroupID, pg.ForkNode),
			})
		}
		if _, ok := nodeMap[pg.JoinNode]; !ok {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-AUTHOR-018",
				GraphID:       g.GraphID,
				NodeID:        pg.JoinNode,
				Source:        g.Source,
				Message:       fmt.Sprintf("parallel group %s join node %s not found", pg.GroupID, pg.JoinNode),
			})
		}
		seenBranches := make(map[string]bool)
		if parallelJoinBranches[pg.JoinNode] == nil {
			parallelJoinBranches[pg.JoinNode] = make(map[string]bool, len(pg.BranchEntryNodes))
		}
		for _, bID := range pg.BranchEntryNodes {
			if _, ok := nodeMap[bID]; !ok {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-AUTHOR-018",
					GraphID:       g.GraphID,
					NodeID:        bID,
					Source:        g.Source,
					Message:       fmt.Sprintf("parallel group %s branch node %s not found", pg.GroupID, bID),
				})
				continue
			}
			if seenBranches[bID] {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-FLOW-002",
					GraphID:       g.GraphID,
					NodeID:        bID,
					Source:        nodeMap[bID].Source,
					Message:       fmt.Sprintf("parallel group %s contains duplicate branch handler %s", pg.GroupID, bID),
					Hint:          fmt.Sprintf("Use distinct branch handlers in flow.Parallel(...) instead of repeating %s.", NodeSymbolName(bID)),
				})
				continue
			}
			if prevGroup, dupBranch := parallelBranchGroup[bID]; dupBranch {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-FLOW-002",
					GraphID:       g.GraphID,
					NodeID:        bID,
					Source:        nodeMap[bID].Source,
					Message:       fmt.Sprintf("parallel branch node %s cannot belong to multiple parallel groups (%s and %s)", bID, prevGroup, pg.GroupID),
					Hint:          fmt.Sprintf("Use distinct branch handlers across parallel groups instead of reusing %s.", NodeSymbolName(bID)),
				})
				continue
			}
			seenBranches[bID] = true
			parallelBranchJoin[bID] = pg.JoinNode
			parallelBranchFork[bID] = pg.ForkNode
			parallelBranchGroup[bID] = pg.GroupID
			parallelJoinBranches[pg.JoinNode][bID] = true
		}
	}

	// Enforce parallel region entry boundaries (WF-FLOW-002): external edges must not bypass
	// a flow.Parallel fork by wiring directly into its Join node or any Branch node.
	for _, e := range g.Edges {
		if allowedBranches, isParJoin := parallelJoinBranches[e.To]; isParJoin {
			if !allowedBranches[e.From] {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-FLOW-002",
					GraphID:       g.GraphID,
					NodeID:        e.From,
					EdgeID:        e.EdgeID,
					Source:        nodeMap[e.From].Source,
					Message:       fmt.Sprintf("edge %s from %s cannot enter parallel join node %s directly (only branches of parallel group %s may enter its join)", e.EdgeID, e.From, e.To, parallelJoinGroup[e.To]),
					Hint:          fmt.Sprintf("Converge conditional or bypass paths at a node downstream of %s instead of wiring directly into the parallel join.", NodeSymbolName(e.To)),
				})
			}
		}
		if expectedFork, isParBranch := parallelBranchFork[e.To]; isParBranch {
			if e.From != expectedFork {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-FLOW-002",
					GraphID:       g.GraphID,
					NodeID:        e.From,
					EdgeID:        e.EdgeID,
					Source:        nodeMap[e.From].Source,
					Message:       fmt.Sprintf("edge %s from %s cannot enter parallel branch node %s directly (only fork node %s may enter parallel group %s)", e.EdgeID, e.From, e.To, expectedFork, parallelBranchGroup[e.To]),
					Hint:          fmt.Sprintf("Route into fork node %s or converge downstream of parallel join %s.", NodeSymbolName(expectedFork), NodeSymbolName(parallelBranchJoin[e.To])),
				})
			}
		}
	}

	// Validate routers (WF-DSL-007, WF-FLOW-003) and reject ambiguous outgoing edges on non-router / parallel-branch nodes (WF-AUTHOR-046).
	for _, n := range g.Nodes {
		if n.Kind == "router" {
			seenKeys := make(map[string]bool)
			defCount := 0
			for _, e := range outEdges[n.NodeID] {
				switch e.On {
				case "route":
					if e.RouteKey == "" {
						issues = append(issues, ValidationIssue{
							RequirementID: "WF-DSL-007",
							GraphID:       g.GraphID,
							NodeID:        n.NodeID,
							EdgeID:        e.EdgeID,
							Source:        n.Source,
							Message:       fmt.Sprintf("router %s route edge missing route_key", n.NodeID),
							Hint:          fmt.Sprintf("Specify a non-empty literal key via .Route(\"key\") on outgoing edges from router %s.", NodeShortName(n.NodeID)),
						})
					} else if seenKeys[e.RouteKey] {
						issues = append(issues, ValidationIssue{
							RequirementID: "WF-DSL-007",
							GraphID:       g.GraphID,
							NodeID:        n.NodeID,
							EdgeID:        e.EdgeID,
							Source:        n.Source,
							Message:       fmt.Sprintf("router %s duplicate route_key %q", n.NodeID, e.RouteKey),
							Hint:          fmt.Sprintf("Give each outgoing .Route(...) edge from router %s a unique route key.", NodeShortName(n.NodeID)),
						})
					} else {
						seenKeys[e.RouteKey] = true
					}
				case "default":
					defCount++
				default:
					issues = append(issues, ValidationIssue{
						RequirementID: "WF-DSL-007",
						GraphID:       g.GraphID,
						NodeID:        n.NodeID,
						EdgeID:        e.EdgeID,
						Source:        n.Source,
						Message:       fmt.Sprintf("router %s has invalid edge trigger %q", n.NodeID, e.On),
						Hint:          fmt.Sprintf("Outgoing edges from router %s must use .Route(\"key\") or .Default().", NodeShortName(n.NodeID)),
					})
				}
			}
			if defCount != 1 {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-DSL-007",
					GraphID:       g.GraphID,
					NodeID:        n.NodeID,
					Source:        n.Source,
					Message:       fmt.Sprintf("router %s must have exactly 1 default edge, got %d", n.NodeID, defCount),
					Hint:          fmt.Sprintf("Add exactly one fallback edge with flow.Edge(%s, Fallback).Default().", NodeSymbolName(n.NodeID)),
				})
			}
			continue
		}
		if joinNode, isParBranch := parallelBranchJoin[n.NodeID]; isParBranch {
			for _, e := range outEdges[n.NodeID] {
				if e.To != joinNode {
					issues = append(issues, ValidationIssue{
						RequirementID: "WF-AUTHOR-046",
						GraphID:       g.GraphID,
						NodeID:        n.NodeID,
						EdgeID:        e.EdgeID,
						Source:        n.Source,
						Message:       fmt.Sprintf("parallel branch node %s cannot declare outgoing edge %s to %s (only implicit branch->join edge to %s is executed)", n.NodeID, e.EdgeID, e.To, joinNode),
						Hint:          fmt.Sprintf("Remove explicit outgoing edges from parallel branch %s; for multi-step parallel branches, extract a child graph and invoke it with flow.Call.", NodeSymbolName(n.NodeID)),
					})
				}
			}
			continue
		}
		if parallelForks[n.NodeID] != "" {
			continue
		}
		seenTrigger := make(map[string]string)
		for _, e := range outEdges[n.NodeID] {
			if prevTarget, dup := seenTrigger[e.On]; dup {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-AUTHOR-046",
					GraphID:       g.GraphID,
					NodeID:        n.NodeID,
					EdgeID:        e.EdgeID,
					Source:        n.Source,
					Message:       fmt.Sprintf("ambiguous outgoing edges from non-router node %s on %q (targets %s and %s)", n.NodeID, e.On, prevTarget, e.To),
					Hint:          fmt.Sprintf("Use flow.Router(%s) for conditional branching, flow.Parallel(...) for fan-out, or keep a single outgoing edge per outcome.", NodeSymbolName(n.NodeID)),
				})
			} else {
				seenTrigger[e.On] = e.To
			}
		}
	}

	// Validate loop bounds and uniqueness (WF-FLOW-002, WF-FLOW-006)
	loopHeaders := make(map[string]bool)
	seenLoopIDs := make(map[string]bool)
	seenLoopHeaders := make(map[string]string)
	for _, l := range g.Loops {
		if seenLoopIDs[l.LoopID] {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-FLOW-002",
				GraphID:       g.GraphID,
				LoopID:        l.LoopID,
				Source:        g.Source,
				Message:       fmt.Sprintf("duplicate loop_id %q in graph %s", l.LoopID, g.GraphID),
				Hint:          fmt.Sprintf("Give each flow.Loop(...) in %s a unique name.", g.GraphID),
			})
		}
		seenLoopIDs[l.LoopID] = true
		if l.MaxVisits < 1 || l.MaxVisits > 256 {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-FLOW-006",
				GraphID:       g.GraphID,
				LoopID:        l.LoopID,
				Source:        g.Source,
				Message:       fmt.Sprintf("loop %s max_visits %d outside 1..256", l.LoopID, l.MaxVisits),
				Hint:          fmt.Sprintf("Set flow.Loop(%q).MaxVisits(N) to a value between 1 and 256.", l.LoopID),
			})
		}
		if hNode, ok := nodeMap[l.Header]; !ok {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-FLOW-006",
				GraphID:       g.GraphID,
				LoopID:        l.LoopID,
				NodeID:        l.Header,
				Source:        g.Source,
				Message:       fmt.Sprintf("loop %s header %s not found", l.LoopID, l.Header),
				Hint:          fmt.Sprintf("Point flow.Loop(%q).Header(...) to a node declared in graph %s.", l.LoopID, g.GraphID),
			})
		} else if hNode.Kind == "finish" {
			issues = append(issues, ValidationIssue{
				RequirementID: "WF-FLOW-006",
				GraphID:       g.GraphID,
				LoopID:        l.LoopID,
				NodeID:        l.Header,
				Source:        hNode.Source,
				Message:       fmt.Sprintf("loop %s header %s cannot be a terminal finish node", l.LoopID, l.Header),
				Hint:          fmt.Sprintf("Point flow.Loop(%q).Header(...) to a non-terminal node participating in a cycle.", l.LoopID),
			})
		} else {
			if prevLoop, dup := seenLoopHeaders[l.Header]; dup {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-FLOW-006",
					GraphID:       g.GraphID,
					LoopID:        l.LoopID,
					NodeID:        l.Header,
					Source:        g.Source,
					Message:       fmt.Sprintf("loop %q and loop %q share the same header %s", prevLoop, l.LoopID, l.Header),
					Hint:          fmt.Sprintf("Declare at most one flow.Loop per header node (%s).", NodeSymbolName(l.Header)),
				})
			}
			// Verify the declared loop header actually participates in a directed cycle.
			inCycle := false
			seen := make(map[string]bool)
			var q []string
			for _, e := range outEdges[l.Header] {
				if e.To == l.Header {
					inCycle = true
					break
				}
				if !seen[e.To] {
					seen[e.To] = true
					q = append(q, e.To)
				}
			}
			for !inCycle && len(q) > 0 {
				cur := q[0]
				q = q[1:]
				for _, e := range outEdges[cur] {
					if e.To == l.Header {
						inCycle = true
						break
					}
					if !seen[e.To] {
						seen[e.To] = true
						q = append(q, e.To)
					}
				}
			}
			if !inCycle {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-FLOW-006",
					GraphID:       g.GraphID,
					LoopID:        l.LoopID,
					NodeID:        l.Header,
					Source:        hNode.Source,
					Message:       fmt.Sprintf("loop %s header %s does not participate in any cycle", l.LoopID, l.Header),
					Hint:          fmt.Sprintf("Remove unused flow.Loop(%q) or point .Header(...) to a node that lies on a back-edge cycle.", l.LoopID),
				})
			}
			seenLoopHeaders[l.Header] = l.LoopID
			loopHeaders[l.Header] = true
		}
	}

	// Reachability from entry_node (WF-GRAPH-005, WF-GRAPH-006)
	if hasEntry {
		visited := make(map[string]bool)
		queue := []string{g.EntryNode}
		visited[g.EntryNode] = true
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, e := range outEdges[cur] {
				if !visited[e.To] {
					visited[e.To] = true
					queue = append(queue, e.To)
				}
			}
			// Include collection implicit edges (selector -> item -> join)
			for _, c := range g.Collections {
				if cur == c.Selector {
					for _, target := range []string{c.Item, c.Join} {
						if target != "" && !visited[target] {
							visited[target] = true
							queue = append(queue, target)
						}
					}
				}
				if cur == c.Item && c.Join != "" && !visited[c.Join] {
					visited[c.Join] = true
					queue = append(queue, c.Join)
				}
			}
		}
		for _, n := range g.Nodes {
			if !visited[n.NodeID] {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-GRAPH-006",
					GraphID:       g.GraphID,
					NodeID:        n.NodeID,
					Source:        n.Source,
					Message:       fmt.Sprintf("unreachable node %s in %s", n.NodeID, g.GraphID),
					Hint:          fmt.Sprintf("Connect %s from entry node %s via flow.Chain or flow.Edges, or remove the unused node.", NodeShortName(n.NodeID), NodeShortName(g.EntryNode)),
				})
			}
		}
		if len(g.TerminalNodes) > 0 {
			reachableTerminal := false
			for _, tn := range g.TerminalNodes {
				if visited[tn] {
					reachableTerminal = true
					break
				}
			}
			if !reachableTerminal {
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-GRAPH-005",
					GraphID:       g.GraphID,
					Source:        g.Source,
					Message:       fmt.Sprintf("no terminal node reachable in %s", g.GraphID),
					Hint:          fmt.Sprintf("Ensure at least one path from entry node %s reaches a flow.Finish(...) node.", NodeShortName(g.EntryNode)),
				})
			}
		}
	}

	// Cycle check after removing declared bounded loop headers (WF-FLOW-006)
	color := make(map[string]int) // 0=white, 1=gray, 2=black
	var dfs func(u string)
	dfs = func(u string) {
		color[u] = 1
		for _, e := range outEdges[u] {
			if loopHeaders[e.To] {
				// Back-edge crossing a declared bounded loop header is permitted.
				continue
			}
			if color[e.To] == 1 {
				fromNode := nodeMap[u]
				issues = append(issues, ValidationIssue{
					RequirementID: "WF-FLOW-006",
					GraphID:       g.GraphID,
					NodeID:        u,
					EdgeID:        e.EdgeID,
					Source:        fromNode.Source,
					Message:       fmt.Sprintf("unbounded cycle detected involving %s -> %s in %s", u, e.To, g.GraphID),
					Hint:          fmt.Sprintf("Declare a bounded loop with flow.Loop(\"retry_loop\").Header(%s).MaxVisits(N) or remove the cyclic edge %s -> %s.", NodeSymbolName(e.To), NodeSymbolName(u), NodeSymbolName(e.To)),
				})
				continue
			}
			if color[e.To] == 0 {
				dfs(e.To)
			}
		}
		color[u] = 2
	}
	for _, n := range g.Nodes {
		if color[n.NodeID] == 0 {
			dfs(n.NodeID)
		}
	}
	return issues
}

// FindGraph returns the GraphRecord for graphID.
func (m *ApplicationManifest) FindGraph(graphID string) (GraphRecord, bool) {
	for _, g := range m.Graphs {
		if g.GraphID == graphID {
			return g, true
		}
	}
	return GraphRecord{}, false
}

// FindTool returns the ToolRecord for toolID.
func (m *ApplicationManifest) FindTool(toolID string) (ToolRecord, bool) {
	for _, t := range m.Tools {
		if t.ToolID == toolID {
			return t, true
		}
	}
	return ToolRecord{}, false
}

// NodeShortName returns the <node_name> suffix after '#' from a canonical node_id.
func NodeShortName(nodeID string) string {
	if _, name, ok := strings.Cut(nodeID, "#"); ok {
		return name
	}
	return nodeID
}

// NodeSymbolName converts a canonical node_id's snake_case name to its UpperCamelCase Go handler symbol.
func NodeSymbolName(nodeID string) string {
	short := NodeShortName(nodeID)
	parts := strings.Split(short, "_")
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		if len(p) > 1 {
			b.WriteString(p[1:])
		}
	}
	if b.Len() == 0 {
		return short
	}
	return b.String()
}

// MarshalPretty returns deterministic indented JSON for manifest.gen.json.
func (m *ApplicationManifest) MarshalPretty() ([]byte, error) {
	m.Canonicalize()
	return json.MarshalIndent(m, "", "  ")
}
