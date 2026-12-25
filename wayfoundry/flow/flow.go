// Package flow defines the Wayfoundry 0.1 graph authoring DSL and runtime
// handler contracts per WF-DSL-001..011, WF-FLOW-001..006, and WF-AUTHOR-001..031.
package flow

import (
	"encoding/json"
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"time"
	"unicode"

	"github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// LimitSet defines graph-level finite resource limit overrides (WF-AUTHOR-008).
// Zero means inherit from configuration/parent/default, never unlimited.
type LimitSet struct {
	WallClockMS uint64
	Transitions uint32
	ModelCalls  uint32
	ToolCalls   uint32
	Retries     uint32
	Concurrency uint16
}

// Route is the deterministic literal route key returned by a Router handler.
type Route string

// NodeContext is the closed runtime capability interface passed to graph handlers (WF-AUTHOR-011).
type NodeContext interface {
	tool.Invoker
	model.Invoker
	artifact.Invoker

	Deadline() (time.Time, bool)
	Done() <-chan struct{}
	Err() error
	Now(key string) (time.Time, error)
	RandomUint64(key string, upperExclusive uint64) (uint64, error)
	NodeContextSeal(cap.Seal)
}

// ItemContext extends NodeContext with Collection item identity (WF-AUTHOR-020..021).
type ItemContext[I any] interface {
	NodeContext
	Item() I
	Key() string
	Index() int
}

// CapabilityError is the opaque runtime error returned by model, artifact, clock, or randomness calls.
type CapabilityError struct {
	failure tool.Failure
}

// NewCapabilityError wraps a Failure into a CapabilityError.
func NewCapabilityError(_ cap.Seal, f tool.Failure) *CapabilityError {
	return &CapabilityError{failure: f}
}

func (e *CapabilityError) Error() string {
	if e == nil {
		return ""
	}
	return e.failure.Code + ": " + e.failure.Message
}

// Failure returns the underlying transport-safe failure value.
func (e *CapabilityError) Failure() tool.Failure {
	if e == nil {
		return tool.Failure{}
	}
	return e.failure
}

// Empty signals an empty terminal outcome; accepted only from a Finish handler (WF-AUTHOR-013, WF-AUTHOR-028).
func Empty() error {
	return &cap.SealedError{Kind: cap.SealedEmpty}
}

// Fail signals a structured failed outcome from a handler (WF-AUTHOR-013).
func Fail(failure tool.Failure) error {
	fd := failure.ToData()
	return &cap.SealedError{Kind: cap.SealedFail, Failure: &fd}
}

// Typed handler signatures (WF-AUTHOR-011).
type NodeHandler[S any] func(NodeContext, S) (S, error)
type InitHandler[I, S any] func(NodeContext, I) (S, error)
type RouterHandler[S any] func(NodeContext, S) (Route, error)
type JoinHandler[S any] func(NodeContext, Branches[S]) (S, error)
type Reducer[S, O any] func(NodeContext, S, O) (S, error)
type FinishHandler[S, O any] func(NodeContext, S) (O, error)

// BranchStatus represents a settled branch outcome inside a Parallel or Collection Join.
type BranchStatus string

const (
	BranchSucceeded          BranchStatus = "succeeded"
	BranchEmpty              BranchStatus = "empty"
	BranchFailed             BranchStatus = "failed"
	BranchPartiallyCompleted BranchStatus = "partially_completed"
	BranchOutcomeUnknown     BranchStatus = "outcome_unknown"
	BranchCancelled          BranchStatus = "cancelled"
)

// BranchResult exposes one settled branch's immutable outcome in declaration/selector order.
type BranchResult[S any] struct {
	ordinal  int
	key      string
	status   BranchStatus
	state    S
	hasState bool
	failure  tool.Failure
	hasFail  bool
}

func (b BranchResult[S]) Ordinal() int                  { return b.ordinal }
func (b BranchResult[S]) Key() string                   { return b.key }
func (b BranchResult[S]) Status() BranchStatus          { return b.status }
func (b BranchResult[S]) State() (S, bool)              { return b.state, b.hasState }
func (b BranchResult[S]) Failure() (tool.Failure, bool) { return b.failure, b.hasFail }

// Err returns nil for BranchSucceeded and otherwise returns a sealed error preserving status/failure.
func (b BranchResult[S]) Err() error {
	switch b.status {
	case BranchSucceeded:
		return nil
	case BranchEmpty:
		return &cap.SealedError{Kind: cap.SealedToolEmpty}
	case BranchPartiallyCompleted:
		fd := b.failure.ToData()
		return &cap.SealedError{Kind: cap.SealedToolPartial, Failure: &fd}
	case BranchOutcomeUnknown:
		fd := b.failure.ToData()
		fd.Retryable = false
		return &cap.SealedError{Kind: cap.SealedToolUnknown, Failure: &fd}
	default:
		fd := b.failure.ToData()
		return &cap.SealedError{Kind: cap.SealedFail, Failure: &fd}
	}
}

// NewSucceededBranchResult constructs a succeeded BranchResult for runtime or unit testing.
func NewSucceededBranchResult[S any](ordinal int, key string, state S) BranchResult[S] {
	return BranchResult[S]{
		ordinal:  ordinal,
		key:      key,
		status:   BranchSucceeded,
		state:    state,
		hasState: true,
	}
}

// NewFailedBranchResult constructs a non-succeeded BranchResult (failed, empty, partially_completed,
// or outcome_unknown) for runtime or unit testing.
func NewFailedBranchResult[S any](ordinal int, key string, status BranchStatus, failure tool.Failure) BranchResult[S] {
	if status == "" || status == BranchSucceeded {
		status = BranchFailed
	}
	return BranchResult[S]{
		ordinal: ordinal,
		key:     key,
		status:  status,
		failure: failure,
		hasFail: status != BranchEmpty,
	}
}

// Branches holds the base state and ordered branch results passed to a Join handler.
type Branches[S any] struct {
	base  S
	items []BranchResult[S]
}

// NewBranches constructs Branches for runtime or unit testing.
func NewBranches[S any](base S, items []BranchResult[S]) Branches[S] {
	cp := make([]BranchResult[S], len(items))
	copy(cp, items)
	return Branches[S]{base: base, items: cp}
}

func (b Branches[S]) Base() S                    { return b.base }
func (b Branches[S]) Len() int                   { return len(b.items) }
func (b Branches[S]) At(idx int) BranchResult[S] { return b.items[idx] }

// ApprovalRequest describes a durable human/workflow approval gate (WF-AUTHOR-026).
type ApprovalRequest[P any] struct {
	Summary        string
	Preview        P
	ExpiresAfterMS uint64
}

// ApprovalHandler builds a deterministic approval request from current state.
type ApprovalHandler[S, P any] func(NodeContext, S) (ApprovalRequest[P], error)

// GraphRef is a typed generated reference to a declared graph (WF-AUTHOR-051).
type GraphRef[I, O any] struct {
	id string
}

// NewGraphRef constructs a GraphRef; intended solely for package generated.
func NewGraphRef[I, O any](_ cap.Seal, id string) GraphRef[I, O] {
	return GraphRef[I, O]{id: id}
}

// GraphID returns the canonical graph definition ID.
func (r GraphRef[I, O]) GraphID() string { return r.id }

// Closed declaration interfaces (WF-AUTHOR-002).
type Argument interface {
	applyGraphArg(*graphBuilder)
}

type NodeDeclaration interface {
	nodeDeclSpec() cap.NodeExecSpec
}

type EdgeDeclaration interface {
	edgeDeclSpec() edgeDecl
}

type edgeDecl struct {
	isStart  bool
	from     any
	to       any
	outcomes []string
	routeKey string
	isDef    bool
	label    string
}

type graphBuilder struct {
	usesTools   []string
	usesModels  []string
	limits      *LimitSet
	initSpec    *cap.NodeExecSpec
	nodes       []any
	chainSteps  []any
	edges       []edgeDecl
	parallels   []parallelDecl
	collections []collectionDecl
	loops       []loopDecl
}

type argFunc func(*graphBuilder)

func (f argFunc) applyGraphArg(b *graphBuilder) { f(b) }

// Uses declares the exact tool references callable by the graph (WF-AUTHOR-007).
func Uses(refs ...tool.Reference) Argument {
	return argFunc(func(b *graphBuilder) {
		for _, r := range refs {
			if r != nil {
				b.usesTools = append(b.usesTools, r.ToolID())
			}
		}
	})
}

// Models declares the model profile names callable by the graph (WF-AUTHOR-007).
func Models(names ...string) Argument {
	return argFunc(func(b *graphBuilder) {
		b.usesModels = append(b.usesModels, names...)
	})
}

// Limits lowers one or more finite execution budgets for the graph (WF-AUTHOR-008).
func Limits(value LimitSet) Argument {
	return argFunc(func(b *graphBuilder) {
		v := value
		b.limits = &v
	})
}

// Init declares an explicit Input -> State initialization handler (WF-AUTHOR-058).
func Init[I, S any](handler InitHandler[I, S]) Argument {
	sym := funcSymbolName(handler)
	spec := cap.NodeExecSpec{
		SymbolName: sym,
		Kind:       "init",
		RunNode: func(ctx any, inputJSON []byte) ([]byte, error) {
			var in I
			if err := json.Unmarshal(inputJSON, &in); err != nil {
				return nil, fmt.Errorf("init decode input: %w", err)
			}
			nctx, _ := ctx.(NodeContext)
			st, err := handler(nctx, in)
			if err != nil {
				return nil, err
			}
			return marshalCanonical(st)
		},
	}
	return argFunc(func(b *graphBuilder) {
		b.initSpec = &spec
	})
}

// Chain declares a linear sequence of nodes from entry to Finish (WF-FLOW-001).
func Chain(steps ...any) Argument {
	return argFunc(func(b *graphBuilder) {
		b.chainSteps = append(b.chainSteps, steps...)
	})
}

// Nodes optionally lists node declarations explicitly without implying sequencing (WF-FLOW-001).
func Nodes(nodes ...any) Argument {
	return argFunc(func(b *graphBuilder) {
		b.nodes = append(b.nodes, nodes...)
	})
}

// Edges declares explicit graph connectivity (WF-FLOW-001).
func Edges(edges ...EdgeDeclaration) Argument {
	return argFunc(func(b *graphBuilder) {
		for _, e := range edges {
			if e != nil {
				b.edges = append(b.edges, e.edgeDeclSpec())
			}
		}
	})
}

type startAtDecl struct {
	node any
}

func (s startAtDecl) edgeDeclSpec() edgeDecl {
	return edgeDecl{isStart: true, to: s.node}
}

// StartAt declares the single entry node in an Edges block (WF-FLOW-001).
func StartAt(node any) EdgeDeclaration {
	return startAtDecl{node: node}
}

// EdgeBuilder configures a directed edge between two nodes.
type EdgeBuilder struct {
	decl edgeDecl
}

func (e EdgeBuilder) edgeDeclSpec() edgeDecl { return e.decl }

// Edge declares a directed edge from source to target (defaulting to outcome "succeeded").
func Edge(from, to any) EdgeBuilder {
	return EdgeBuilder{decl: edgeDecl{from: from, to: to, outcomes: []string{"succeeded"}}}
}

// OnOutcome sets the single triggering outcome for an edge.
func (e EdgeBuilder) OnOutcome(outcome string) EdgeBuilder {
	e.decl.outcomes = []string{outcome}
	return e
}

// OnOutcomes sets multiple triggering outcomes for an edge.
func (e EdgeBuilder) OnOutcomes(outcomes ...string) EdgeBuilder {
	cp := make([]string, len(outcomes))
	copy(cp, outcomes)
	e.decl.outcomes = cp
	return e
}

// Route binds this edge to a literal Router route key (WF-FLOW-003).
func (e EdgeBuilder) Route(key string) EdgeBuilder {
	e.decl.outcomes = []string{"route"}
	e.decl.routeKey = key
	return e
}

// Default marks this edge as the required fallback edge for a Router (WF-FLOW-003).
func (e EdgeBuilder) Default() EdgeBuilder {
	e.decl.outcomes = []string{"default"}
	e.decl.isDef = true
	return e
}

// Label attaches a human-readable display label (excluded from definition_digest).
func (e EdgeBuilder) Label(label string) EdgeBuilder {
	e.decl.label = label
	return e
}

type nodeDeclWrapper struct {
	spec cap.NodeExecSpec
}

func (n nodeDeclWrapper) nodeDeclSpec() cap.NodeExecSpec { return n.spec }

// Router wraps a deterministic routing handler (WF-FLOW-003).
func Router[S any](handler func(NodeContext, S) (Route, error)) NodeDeclaration {
	sym := funcSymbolName(handler)
	return nodeDeclWrapper{spec: cap.NodeExecSpec{
		SymbolName: sym,
		Kind:       "router",
		RunRouter: func(ctx any, stateJSON []byte) (string, error) {
			var st S
			if err := json.Unmarshal(stateJSON, &st); err != nil {
				return "", fmt.Errorf("router decode state: %w", err)
			}
			nctx, _ := ctx.(NodeContext)
			r, err := handler(nctx, st)
			if err != nil {
				return "", err
			}
			return string(r), nil
		},
	}}
}

// Join wraps a deterministic join handler for Parallel or Collection regions (WF-FLOW-005).
func Join[S any](handler JoinHandler[S]) NodeDeclaration {
	sym := funcSymbolName(handler)
	return nodeDeclWrapper{spec: cap.NodeExecSpec{
		SymbolName: sym,
		Kind:       "join",
		RunJoin: func(ctx any, baseJSON []byte, branches []cap.BranchExecInput) ([]byte, error) {
			var base S
			if err := json.Unmarshal(baseJSON, &base); err != nil {
				return nil, fmt.Errorf("join decode base state: %w", err)
			}
			items := make([]BranchResult[S], len(branches))
			for i, b := range branches {
				br := BranchResult[S]{
					ordinal: b.Ordinal,
					key:     b.Key,
					status:  BranchStatus(b.Status),
				}
				if b.HasState && len(b.StateJSON) > 0 {
					var bs S
					if err := json.Unmarshal(b.StateJSON, &bs); err != nil {
						return nil, fmt.Errorf("join decode branch %d state: %w", i, err)
					}
					br.state = bs
					br.hasState = true
				}
				if b.Failure != nil {
					br.failure = tool.FailureFromData(*b.Failure)
					br.hasFail = true
				}
				items[i] = br
			}
			nctx, _ := ctx.(NodeContext)
			next, err := handler(nctx, Branches[S]{base: base, items: items})
			if err != nil {
				return nil, err
			}
			return marshalCanonical(next)
		},
	}}
}

// CallBuilder configures a child graph call with an optional Reduce handler (WF-FLOW-004).
type CallBuilder[S, O any] struct {
	spec cap.NodeExecSpec
}

func (b CallBuilder[S, O]) nodeDeclSpec() cap.NodeExecSpec { return b.spec }

// Call declares a typed child graph invocation (WF-FLOW-004).
func Call[S, I, O any](mapper func(S) (I, error), child GraphRef[I, O]) CallBuilder[S, O] {
	sym := funcSymbolName(mapper)
	return CallBuilder[S, O]{
		spec: cap.NodeExecSpec{
			SymbolName:   sym,
			Kind:         "subgraph",
			ChildGraphID: child.id,
			RunCallMapper: func(stateJSON []byte) ([]byte, error) {
				var st S
				if err := json.Unmarshal(stateJSON, &st); err != nil {
					return nil, fmt.Errorf("call mapper decode state: %w", err)
				}
				in, err := mapper(st)
				if err != nil {
					return nil, err
				}
				return marshalCanonical(in)
			},
		},
	}
}

// Reduce attaches a deterministic state reducer that runs when the child graph succeeds (WF-FLOW-004).
func (b CallBuilder[S, O]) Reduce(reducer Reducer[S, O]) NodeDeclaration {
	b.spec.ReducerSymbol = funcSymbolName(reducer)
	b.spec.RunCallReducer = func(ctx any, stateJSON []byte, childOutJSON []byte) ([]byte, error) {
		var st S
		if err := json.Unmarshal(stateJSON, &st); err != nil {
			return nil, fmt.Errorf("call reducer decode state: %w", err)
		}
		var out O
		if err := json.Unmarshal(childOutJSON, &out); err != nil {
			return nil, fmt.Errorf("call reducer decode child output: %w", err)
		}
		nctx, _ := ctx.(NodeContext)
		next, err := reducer(nctx, st, out)
		if err != nil {
			return nil, err
		}
		return marshalCanonical(next)
	}
	return nodeDeclWrapper{spec: b.spec}
}

// Approve declares a durable workflow approval gate (WF-AUTHOR-026..027).
func Approve[S, P any](request ApprovalHandler[S, P]) NodeDeclaration {
	sym := funcSymbolName(request)
	return nodeDeclWrapper{spec: cap.NodeExecSpec{
		SymbolName: sym,
		Kind:       "approval",
		RunApprove: func(ctx any, stateJSON []byte) (cap.ApprovalExecRequest, error) {
			var st S
			if err := json.Unmarshal(stateJSON, &st); err != nil {
				return cap.ApprovalExecRequest{}, fmt.Errorf("approve decode state: %w", err)
			}
			nctx, _ := ctx.(NodeContext)
			req, err := request(nctx, st)
			if err != nil {
				return cap.ApprovalExecRequest{}, err
			}
			previewJSON, err := json.Marshal(req.Preview)
			if err != nil {
				return cap.ApprovalExecRequest{}, fmt.Errorf("approve encode preview: %w", err)
			}
			return cap.ApprovalExecRequest{
				Summary:        req.Summary,
				PreviewJSON:    previewJSON,
				ExpiresAfterMS: req.ExpiresAfterMS,
			}, nil
		},
	}}
}

// Finish declares a terminal handler that explicitly projects State to public Output (WF-AUTHOR-028..029).
func Finish[S, O any](handler FinishHandler[S, O]) NodeDeclaration {
	sym := funcSymbolName(handler)
	return nodeDeclWrapper{spec: cap.NodeExecSpec{
		SymbolName: sym,
		Kind:       "finish",
		RunFinish: func(ctx any, stateJSON []byte) ([]byte, error) {
			var st S
			if err := json.Unmarshal(stateJSON, &st); err != nil {
				return nil, fmt.Errorf("finish decode state: %w", err)
			}
			nctx, _ := ctx.(NodeContext)
			out, err := handler(nctx, st)
			if err != nil {
				return nil, err
			}
			return marshalCanonical(out)
		},
	}}
}

type parallelDecl struct {
	name               string
	fork               any
	branches           []any
	join               any
	branchOutcomes     []string
	independentEffects bool
}

// ParallelBuilder configures a concurrent parallel fan-out/join region (WF-FLOW-005).
type ParallelBuilder struct {
	decl parallelDecl
}

// Parallel declares a parallel region with isolated branch states and deterministic join (WF-FLOW-005).
func Parallel(name string, fork any, branches ...any) ParallelBuilder {
	return ParallelBuilder{
		decl: parallelDecl{
			name:           name,
			fork:           fork,
			branches:       branches,
			branchOutcomes: []string{"succeeded"},
		},
	}
}

// OnBranchOutcomes configures which terminal branch outcomes route to the join.
func (p ParallelBuilder) OnBranchOutcomes(outcomes ...string) ParallelBuilder {
	cp := make([]string, len(outcomes))
	copy(cp, outcomes)
	p.decl.branchOutcomes = cp
	return p
}

// IndependentEffects declares that mutating branches target pairwise-disjoint resource scopes (WF-DSL-011).
func (p ParallelBuilder) IndependentEffects() ParallelBuilder {
	p.decl.independentEffects = true
	return p
}

// Join attaches the deterministic Join handler and yields a graph Argument.
func (p ParallelBuilder) Join(join any) Argument {
	p.decl.join = join
	d := p.decl
	return argFunc(func(b *graphBuilder) {
		b.parallels = append(b.parallels, d)
	})
}

type collectionDecl struct {
	name               string
	selectFn           any
	keyFn              any
	itemFn             any
	join               any
	maxItems           uint32
	branchOutcomes     []string
	independentEffects bool
	execBuilder        func(join any) cap.CollectionExecSpec
}

// CollectionBuilder configures a bounded deterministic fan-out over a slice of items (WF-FLOW-005).
type CollectionBuilder struct {
	decl collectionDecl
}

type itemCtxAdapter[I any] struct {
	NodeContext
	item  I
	key   string
	index int
}

func (a itemCtxAdapter[I]) Item() I     { return a.item }
func (a itemCtxAdapter[I]) Key() string { return a.key }
func (a itemCtxAdapter[I]) Index() int  { return a.index }

// Collection declares a bounded collection region over items of type I from state S (WF-FLOW-005).
func Collection[S, I any](name string, selectFn any, keyFn any, itemFn any) CollectionBuilder {
	d := collectionDecl{
		name:           name,
		selectFn:       selectFn,
		keyFn:          keyFn,
		itemFn:         itemFn,
		maxItems:       256,
		branchOutcomes: []string{"succeeded"},
	}
	d.execBuilder = func(join any) cap.CollectionExecSpec {
		spec := cap.CollectionExecSpec{
			Name:               name,
			SelectorSymbol:     anySymbolName(selectFn),
			KeySymbol:          anySymbolName(keyFn),
			ItemSymbol:         anySymbolName(itemFn),
			JoinSymbol:         anySymbolName(join),
			MaxItems:           d.maxItems,
			BranchOutcomes:     append([]string(nil), d.branchOutcomes...),
			IndependentEffects: d.independentEffects,
		}
		spec.RunSelect = func(ctx any, stateJSON []byte) ([][]byte, error) {
			var st S
			if err := json.Unmarshal(stateJSON, &st); err != nil {
				return nil, fmt.Errorf("collection selector decode state: %w", err)
			}
			nctx, _ := ctx.(NodeContext)
			var items []I
			var err error
			switch fn := selectFn.(type) {
			case func(NodeContext, S) ([]I, error):
				items, err = fn(nctx, st)
			case func(S) ([]I, error):
				items, err = fn(st)
			default:
				return nil, fmt.Errorf("invalid collection selector signature %T", selectFn)
			}
			if err != nil {
				return nil, err
			}
			out := make([][]byte, len(items))
			for idx, it := range items {
				b, merr := marshalCanonical(it)
				if merr != nil {
					return nil, merr
				}
				out[idx] = b
			}
			return out, nil
		}
		spec.RunKey = func(itemJSON []byte) (string, error) {
			var it I
			if err := json.Unmarshal(itemJSON, &it); err != nil {
				return "", fmt.Errorf("collection key decode item: %w", err)
			}
			switch fn := keyFn.(type) {
			case func(I) (string, error):
				return fn(it)
			case func(I) string:
				return fn(it), nil
			default:
				return "", fmt.Errorf("invalid collection key signature %T", keyFn)
			}
		}
		spec.RunItem = func(ctx any, stateJSON []byte, itemJSON []byte, key string, index int) ([]byte, error) {
			var st S
			if err := json.Unmarshal(stateJSON, &st); err != nil {
				return nil, fmt.Errorf("collection item decode state: %w", err)
			}
			var it I
			if err := json.Unmarshal(itemJSON, &it); err != nil {
				return nil, fmt.Errorf("collection item decode item: %w", err)
			}
			nctx, _ := ctx.(NodeContext)
			ictx := itemCtxAdapter[I]{NodeContext: nctx, item: it, key: key, index: index}
			var next S
			var err error
			switch fn := itemFn.(type) {
			case func(ItemContext[I], S) (S, error):
				next, err = fn(ictx, st)
			case func(NodeContext, S, I) (S, error):
				next, err = fn(nctx, st, it)
			default:
				return nil, fmt.Errorf("invalid collection item signature %T", itemFn)
			}
			if err != nil {
				return nil, err
			}
			return marshalCanonical(next)
		}
		return spec
	}
	return CollectionBuilder{decl: d}
}

// Max sets the finite maximum number of items permitted in the collection (WF-DSL-009).
func (c CollectionBuilder) Max(n uint32) CollectionBuilder {
	c.decl.maxItems = n
	return c
}

// OnBranchOutcomes configures which terminal item outcomes route to the collection Join handler.
// When omitted, flow.Collection fails closed on any non-"succeeded" item outcome.
func (c CollectionBuilder) OnBranchOutcomes(outcomes ...string) CollectionBuilder {
	cp := make([]string, len(outcomes))
	copy(cp, outcomes)
	c.decl.branchOutcomes = cp
	return c
}

// IndependentEffects declares that mutating item executions target pairwise-disjoint scopes (WF-DSL-011).
func (c CollectionBuilder) IndependentEffects() CollectionBuilder {
	c.decl.independentEffects = true
	return c
}

// Join attaches the deterministic Join handler and yields a graph Argument.
func (c CollectionBuilder) Join(join any) Argument {
	c.decl.join = join
	d := c.decl
	// Capture the final builder options (Max, OnBranchOutcomes, IndependentEffects) on the spec.
	baseBuilder := d.execBuilder
	d.execBuilder = func(j any) cap.CollectionExecSpec {
		spec := baseBuilder(j)
		spec.MaxItems = d.maxItems
		spec.BranchOutcomes = append([]string(nil), d.branchOutcomes...)
		spec.IndependentEffects = d.independentEffects
		return spec
	}
	return argFunc(func(b *graphBuilder) {
		b.collections = append(b.collections, d)
	})
}

type loopDecl struct {
	name      string
	header    any
	maxVisits uint32
}

// LoopBuilder configures a bounded loop header (WF-FLOW-006).
type LoopBuilder struct {
	decl loopDecl
}

// Loop declares a named bounded loop region (WF-FLOW-006).
func Loop(name string) LoopBuilder {
	return LoopBuilder{decl: loopDecl{name: name}}
}

// Header names the header node intersected by every cycle in this loop.
func (l LoopBuilder) Header(node any) LoopBuilder {
	l.decl.header = node
	return l
}

// MaxVisits sets the finite visit bound in 1..256 and yields a graph Argument.
func (l LoopBuilder) MaxVisits(n uint32) Argument {
	l.decl.maxVisits = n
	d := l.decl
	return argFunc(func(b *graphBuilder) {
		b.loops = append(b.loops, d)
	})
}

// Definition is an opaque compiled graph declaration (WF-AUTHOR-002).
type Definition[I, S, O any] struct {
	spec cap.GraphExecSpec
}

// ExecSpec exposes the internal execution spec for package generated.
func (d Definition[I, S, O]) ExecSpec(cap.Seal) cap.GraphExecSpec {
	return d.spec
}

// Orchestrator declares an Orchestrator graph (WF-DSL-001).
func Orchestrator[I, S, O any](args ...Argument) Definition[I, S, O] {
	return buildGraph[I, S, O]("orchestrator", args)
}

// ContextGraph declares a Context Graph (WF-DSL-001).
func ContextGraph[I, S, O any](args ...Argument) Definition[I, S, O] {
	return buildGraph[I, S, O]("context", args)
}

// Task declares a Task graph (WF-DSL-001).
func Task[I, S, O any](args ...Argument) Definition[I, S, O] {
	return buildGraph[I, S, O]("task", args)
}

func buildGraph[I, S, O any](category string, args []Argument) Definition[I, S, O] {
	gb := &graphBuilder{}
	for _, a := range args {
		if a != nil {
			a.applyGraphArg(gb)
		}
	}
	spec := cap.GraphExecSpec{
		Category:       category,
		Nodes:          make(map[string]cap.NodeExecSpec),
		ParallelGroups: make(map[string]cap.ParallelExecSpec),
		Collections:    make(map[string]cap.CollectionExecSpec),
		Loops:          make(map[string]cap.LoopExecSpec),
		UsesTools:      gb.usesTools,
		UsesModels:     gb.usesModels,
		AutoInitFn: func(inputJSON []byte) ([]byte, error) {
			var st S
			if err := json.Unmarshal(inputJSON, &st); err != nil {
				return nil, fmt.Errorf("auto-init decode state from input: %w", err)
			}
			return marshalCanonical(st)
		},
	}

	registerAnyNode := func(raw any) string {
		if raw == nil {
			return ""
		}
		if nd, ok := raw.(NodeDeclaration); ok {
			ns := nd.nodeDeclSpec()
			nodeName := SymbolToSnake(ns.SymbolName)
			spec.Nodes[nodeName] = ns
			return nodeName
		}
		if fn, ok := raw.(func(NodeContext, S) (S, error)); ok {
			sym := funcSymbolName(fn)
			nodeName := SymbolToSnake(sym)
			if _, exists := spec.Nodes[nodeName]; !exists {
				spec.Nodes[nodeName] = cap.NodeExecSpec{
					SymbolName: sym,
					Kind:       "deterministic",
					RunNode:    wrapNodeHandler(fn),
				}
			}
			return nodeName
		}
		if fn, ok := raw.(NodeHandler[S]); ok {
			sym := funcSymbolName(fn)
			nodeName := SymbolToSnake(sym)
			if _, exists := spec.Nodes[nodeName]; !exists {
				spec.Nodes[nodeName] = cap.NodeExecSpec{
					SymbolName: sym,
					Kind:       "deterministic",
					RunNode:    wrapNodeHandler(fn),
				}
			}
			return nodeName
		}
		if fn, ok := raw.(func(NodeContext, Branches[S]) (S, error)); ok {
			nd := Join[S](fn)
			ns := nd.nodeDeclSpec()
			nodeName := SymbolToSnake(ns.SymbolName)
			spec.Nodes[nodeName] = ns
			return nodeName
		}
		if fn, ok := raw.(JoinHandler[S]); ok {
			nd := Join[S](fn)
			ns := nd.nodeDeclSpec()
			nodeName := SymbolToSnake(ns.SymbolName)
			spec.Nodes[nodeName] = ns
			return nodeName
		}
		if fn, ok := raw.(func(NodeContext, S) (O, error)); ok {
			nd := Finish[S, O](fn)
			ns := nd.nodeDeclSpec()
			nodeName := SymbolToSnake(ns.SymbolName)
			spec.Nodes[nodeName] = ns
			return nodeName
		}
		if fn, ok := raw.(func(NodeContext, S) (Route, error)); ok {
			nd := Router[S](fn)
			ns := nd.nodeDeclSpec()
			nodeName := SymbolToSnake(ns.SymbolName)
			spec.Nodes[nodeName] = ns
			return nodeName
		}
		// Fallback for symbol name reference only (e.g. Call mapper reused in Edge(Gather, ...))
		sym := anySymbolName(raw)
		return SymbolToSnake(sym)
	}

	if gb.initSpec != nil {
		nodeName := SymbolToSnake(gb.initSpec.SymbolName)
		spec.Nodes[nodeName] = *gb.initSpec
		spec.InitFn = gb.initSpec.RunNode
	}

	for _, n := range gb.nodes {
		registerAnyNode(n)
	}
	for _, s := range gb.chainSteps {
		registerAnyNode(s)
	}
	for _, e := range gb.edges {
		if e.from != nil {
			registerAnyNode(e.from)
		}
		if e.to != nil {
			registerAnyNode(e.to)
		}
	}
	for _, p := range gb.parallels {
		forkName := registerAnyNode(p.fork)
		joinName := registerAnyNode(p.join)
		branchNames := make([]string, 0, len(p.branches))
		for _, br := range p.branches {
			branchNames = append(branchNames, registerAnyNode(br))
		}
		spec.ParallelGroups[p.name] = cap.ParallelExecSpec{
			Name:               p.name,
			ForkSymbol:         forkName,
			BranchSymbols:      branchNames,
			JoinSymbol:         joinName,
			BranchOutcomes:     p.branchOutcomes,
			IndependentEffects: p.independentEffects,
		}
	}
	for _, c := range gb.collections {
		joinName := registerAnyNode(c.join)
		cs := c.execBuilder(c.join)
		cs.MaxItems = c.maxItems
		cs.IndependentEffects = c.independentEffects
		cs.SelectorSymbol = SymbolToSnake(cs.SelectorSymbol)
		cs.KeySymbol = SymbolToSnake(cs.KeySymbol)
		cs.ItemSymbol = SymbolToSnake(cs.ItemSymbol)
		cs.JoinSymbol = joinName
		spec.Collections[c.name] = cs
	}
	for _, l := range gb.loops {
		headerName := registerAnyNode(l.header)
		spec.Loops[l.name] = cap.LoopExecSpec{
			Name:         l.name,
			HeaderSymbol: headerName,
			MaxVisits:    l.maxVisits,
		}
	}

	return Definition[I, S, O]{spec: spec}
}

func wrapNodeHandler[S any](fn func(NodeContext, S) (S, error)) func(any, []byte) ([]byte, error) {
	return func(ctx any, stateJSON []byte) ([]byte, error) {
		var st S
		if err := json.Unmarshal(stateJSON, &st); err != nil {
			return nil, fmt.Errorf("node decode state: %w", err)
		}
		nctx, _ := ctx.(NodeContext)
		next, err := fn(nctx, st)
		if err != nil {
			return nil, err
		}
		return marshalCanonical(next)
	}
}

var jsonMarshalerType = reflect.TypeOf((*json.Marshaler)(nil)).Elem()

// marshalCanonical encodes Go values to JSON while canonically converting Go nil
// slices and maps on required (non-omitempty) struct fields into empty [] / {}
// per WF-FILE-010 (APPLICATION_CONVENTIONS.md §3).
func marshalCanonical(v any) ([]byte, error) {
	if v == nil {
		return json.Marshal(nil)
	}
	rv := reflect.ValueOf(v)
	norm := normalizeCanonicalValue(rv, false)
	return json.Marshal(norm.Interface())
}

func normalizeCanonicalValue(rv reflect.Value, omitEmpty bool) reflect.Value {
	if !rv.IsValid() {
		return rv
	}
	t := rv.Type()
	// Leave custom json.Marshaler types (time.Time, Option[T], URI, UUID, Decimal) untouched.
	if t.Implements(jsonMarshalerType) || (t.Kind() != reflect.Pointer && reflect.PointerTo(t).Implements(jsonMarshalerType)) {
		return rv
	}
	switch t.Kind() {
	case reflect.Pointer:
		if rv.IsNil() {
			return rv
		}
		elem := normalizeCanonicalValue(rv.Elem(), false)
		cp := reflect.New(t.Elem())
		cp.Elem().Set(elem)
		return cp
	case reflect.Slice:
		if rv.IsNil() {
			if omitEmpty {
				return rv
			}
			return reflect.MakeSlice(t, 0, 0)
		}
		cp := reflect.MakeSlice(t, rv.Len(), rv.Len())
		for i := 0; i < rv.Len(); i++ {
			cp.Index(i).Set(normalizeCanonicalValue(rv.Index(i), false))
		}
		return cp
	case reflect.Map:
		if rv.IsNil() {
			if omitEmpty {
				return rv
			}
			return reflect.MakeMap(t)
		}
		cp := reflect.MakeMapWithSize(t, rv.Len())
		iter := rv.MapRange()
		for iter.Next() {
			cp.SetMapIndex(iter.Key(), normalizeCanonicalValue(iter.Value(), false))
		}
		return cp
	case reflect.Struct:
		cp := reflect.New(t).Elem()
		cp.Set(rv)
		for i := 0; i < t.NumField(); i++ {
			sf := t.Field(i)
			if !sf.IsExported() {
				continue
			}
			tag := sf.Tag.Get("json")
			if tag == "-" {
				continue
			}
			isOmit := strings.Contains(tag, ",omitempty")
			fv := normalizeCanonicalValue(rv.Field(i), isOmit)
			cp.Field(i).Set(fv)
		}
		return cp
	default:
		return rv
	}
}

func anySymbolName(v any) string {
	if v == nil {
		return ""
	}
	if nd, ok := v.(NodeDeclaration); ok {
		return nd.nodeDeclSpec().SymbolName
	}
	return funcSymbolName(v)
}

func funcSymbolName(fn any) string {
	if fn == nil {
		return ""
	}
	rv := reflect.ValueOf(fn)
	if rv.Kind() != reflect.Func {
		return ""
	}
	full := runtime.FuncForPC(rv.Pointer()).Name()
	// Trim package path: e.g. github.com/acme/app/tasks/foo/v1.LoadIssue -> LoadIssue
	if idx := strings.LastIndex(full, "/"); idx >= 0 {
		full = full[idx+1:]
	}
	if idx := strings.LastIndex(full, "."); idx >= 0 {
		full = full[idx+1:]
	}
	// Strip generic instantiation brackets if present (e.g. Func[...]).
	if idx := strings.Index(full, "["); idx >= 0 {
		full = full[:idx]
	}
	return full
}

// SymbolToSnake converts an exported UpperCamelCase Go symbol to canonical lower_snake_case (WF-NAME-007).
func SymbolToSnake(sym string) string {
	if sym == "" {
		return ""
	}
	runes := []rune(sym)
	var b strings.Builder
	for i, r := range runes {
		if unicode.IsUpper(r) {
			if i > 0 {
				prev := runes[i-1]
				nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
				if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextLower) {
					b.WriteByte('_')
				}
			}
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
