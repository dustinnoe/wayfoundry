// Package generated provides the closed binding primitives used by Wayfoundry's
// generated code under internal/wayfoundrygen (WF-GENERATOR-002, WF-AUTHOR-051).
package generated

import (
	"fmt"

	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// GraphReference constructs a typed flow.GraphRef for generated binding packages.
func GraphReference[I, O any](id string) flow.GraphRef[I, O] {
	return flow.NewGraphRef[I, O](cap.Seal{}, id)
}

// ToolReference constructs a typed tool.Ref for generated binding packages.
func ToolReference[I, O any](id string) tool.Ref[I, O] {
	return tool.NewRef[I, O](cap.Seal{}, id)
}

// Binding is a closed registry binding option passed to NewRegistry.
type Binding interface {
	applyBinding(*Registry) error
}

type bindingFunc func(*Registry) error

func (f bindingFunc) applyBinding(r *Registry) error { return f(r) }

// BoundTool pairs a tool execution spec with its optional wired external adapter.
type BoundTool struct {
	ToolID  string
	Spec    cap.ToolExecSpec
	Adapter any
}

// BoundGraph pairs a graph execution spec with its canonical ID.
type BoundGraph struct {
	GraphID string
	Spec    cap.GraphExecSpec
}

// Registry holds all statically compiled graphs, tools, adapters, model providers,
// and optional embedded manifest metadata (WF-GRAPH-003, WF-GENERATOR-007).
type Registry struct {
	Graphs           map[string]BoundGraph
	Tools            map[string]BoundTool
	ModelProviders   map[string]model.Provider
	ManifestJSON     []byte
	DefinitionDigest string
}

// BindGraph binds a compiled graph reference and definition into the Registry.
func BindGraph[I, S, O any](ref flow.GraphRef[I, O], def flow.Definition[I, S, O]) Binding {
	return bindingFunc(func(r *Registry) error {
		id := ref.GraphID()
		if id == "" {
			return fmt.Errorf("wayfoundry: cannot bind graph with empty ID")
		}
		if _, exists := r.Graphs[id]; exists {
			return fmt.Errorf("wayfoundry: duplicate graph binding %q", id)
		}
		r.Graphs[id] = BoundGraph{
			GraphID: id,
			Spec:    def.ExecSpec(cap.Seal{}),
		}
		return nil
	})
}

// BindTool binds a compiled tool reference, definition, and optional external adapter into the Registry.
// Non-pure tools that require an adapter must pass a non-nil adapter; pure tools pass nil or omit it.
func BindTool[I, O any](ref tool.Ref[I, O], def tool.Definition[I, O], adapter ...any) Binding {
	return bindingFunc(func(r *Registry) error {
		id := ref.ToolID()
		if id == "" {
			return fmt.Errorf("wayfoundry: cannot bind tool with empty ID")
		}
		if _, exists := r.Tools[id]; exists {
			return fmt.Errorf("wayfoundry: duplicate tool binding %q", id)
		}
		var ad any
		if len(adapter) > 0 {
			ad = adapter[0]
		}
		spec := def.ExecSpec(cap.Seal{})
		isPure := len(spec.Effects) == 1 && spec.Effects[0] == string(tool.EffectPure)
		if isPure && ad != nil {
			return fmt.Errorf("wayfoundry: pure tool %q must not bind an external adapter", id)
		}
		r.Tools[id] = BoundTool{
			ToolID:  id,
			Spec:    spec,
			Adapter: ad,
		}
		return nil
	})
}

// BindToolRequired binds a tool that declares an Adapter interface and fails immediately if adapter is nil (WF-GENERATOR-007).
func BindToolRequired[I, O any](ref tool.Ref[I, O], def tool.Definition[I, O], adapter any) Binding {
	return bindingFunc(func(r *Registry) error {
		if adapter == nil {
			return fmt.Errorf("wayfoundry: required adapter for tool %q is nil", ref.ToolID())
		}
		return BindTool(ref, def, adapter).applyBinding(r)
	})
}

// BindModelProvider binds a configured model provider key to a concrete model.Provider (WF-MODEL-002).
func BindModelProvider(providerKey string, provider model.Provider) Binding {
	return bindingFunc(func(r *Registry) error {
		if providerKey == "" {
			return fmt.Errorf("wayfoundry: cannot bind model provider with empty key")
		}
		if provider == nil {
			return fmt.Errorf("wayfoundry: required model provider %q is nil", providerKey)
		}
		if _, exists := r.ModelProviders[providerKey]; exists {
			return fmt.Errorf("wayfoundry: duplicate model provider binding %q", providerKey)
		}
		r.ModelProviders[providerKey] = provider
		return nil
	})
}

// WithManifest attaches the compiled canonical manifest JSON and embedded definition digest (WF-COMPILER-011).
func WithManifest(manifestJSON []byte, definitionDigest string) Binding {
	return bindingFunc(func(r *Registry) error {
		cp := make([]byte, len(manifestJSON))
		copy(cp, manifestJSON)
		r.ManifestJSON = cp
		r.DefinitionDigest = definitionDigest
		return nil
	})
}

// NewRegistry assembles a validated Registry from generated bindings (WF-GENERATOR-007).
func NewRegistry(bindings ...Binding) (Registry, error) {
	reg := Registry{
		Graphs:         make(map[string]BoundGraph),
		Tools:          make(map[string]BoundTool),
		ModelProviders: make(map[string]model.Provider),
	}
	for _, b := range bindings {
		if b == nil {
			return Registry{}, fmt.Errorf("wayfoundry: nil registry binding")
		}
		if err := b.applyBinding(&reg); err != nil {
			return Registry{}, err
		}
	}
	return reg, nil
}
