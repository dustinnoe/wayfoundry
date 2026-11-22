---
title: The Wayfoundry lifecycle
summary: How authored Go becomes a compiled graph, a run, a recoverable history, and an inspectable result.
status: validated
audience: workflow authors, operators, and visualization builders
normative: false
requirements: ["WF-COMPILER-001", "WF-API-003", "WF-EVENT-001", "WF-PERSIST-001", "WF-RECOVERY-001", "WF-SCHEDULE-009", "WF-STATE-005", "WF-LIMIT-001", "WF-LIMIT-004"]
---

# The Wayfoundry lifecycle

> **Explanatory, non-normative.** If this page and the specification differ, the specification wins.
>
> Wayfoundry is a proposed, unimplemented design. The detailed rules are in the [runtime specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-API-*`, `WF-SCHEDULE-*`, `WF-ERROR-*`), [application conventions](../reference/specification/APPLICATION_CONVENTIONS.md) (`WF-COMPILER-*`), [manifest and events](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md) (`WF-EVENT-*`), and [persistence and recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-PERSIST-*`, `WF-RECOVERY-*`).

## What is it?

The lifecycle is the path from source code to an explainable workflow result:

```text
author -> discover -> compile -> inspect -> start -> execute -> pause/resume -> finish
                               \                    \
                                manifest             events + checkpoints
```

Compilation answers “what workflow was defined?” Execution answers “what happened in this run?” Keeping those questions separate is what makes static diagrams, live progress, historical traces, and recovery agree.

## Why does it exist?

Reading a function is not enough to know whether its package was discovered, which defaults were inferred, or which route a particular run took. Logs alone do not describe routes that were available but unused. The lifecycle produces a canonical topology before work starts and an ordered record as work proceeds.

### Who interacts with it?

Authors work mostly in discovery, compilation, and local runs. Reviewers inspect manifests and capability bindings. Operators work with run identities, approvals, cancellation, and recovery. Visualization systems consume manifests and events. Persistence adapters support the runtime without becoming business tools.

### When do the phases occur?

- **Authoring** happens when graph, node, tool, contract, prompt, or configuration files change.
- **Discovery and compilation** happen in checks, builds, generation, and application startup.
- **Inspection** can happen before a run or against a selected historical run.
- **Execution** starts only after graph input and trusted context pass their boundaries.
- **Pause and resume** occur at a declared wait such as an approval, or after recoverable interruption.
- **Completion** records a terminal outcome; artifact retention and event retention may continue afterward.

### Where is each phase represented?

| Phase | Main representation |
| --- | --- |
| Authoring | Conventional Go and template files under `app/`; YAML (a recursive name meaning “YAML Ain't Markup Language”), the human-readable configuration format, under `config/`. |
| Compilation | Generated registration under `internal/wayfoundrygen/` and a versioned application manifest. |
| Execution | Private graph state, trusted execution context, and scheduler-owned run data. |
| Persistence | Checkpoints, approval records, operation records, and migration/version metadata. |
| Observation | Immutable execution events correlated by application, run, graph, node, and attempt identity. |
| Inspection | Command-line interface (CLI) or application programming interface (API) views built from the manifest, configuration view, and event history. |

### How does a run move through it?

```mermaid
sequenceDiagram
    autonumber
    participant Author
    participant Compiler
    participant Runtime
    participant Journal
    participant Operator
    Author->>Compiler: Compile conventional source and configuration
    Compiler-->>Author: Manifest, schemas, and generated registry
    Author->>Runtime: Start with validated input
    Runtime->>Journal: Record run and node progress
    Runtime-->>Operator: Wait for approval when policy requires it
    Operator->>Runtime: Submit an authenticated decision
    Runtime->>Journal: Recover, continue, and record the terminal result
```

*Figure: The compiler explains what may happen; the runtime and journal preserve what did happen. An operator can participate at a durable approval boundary without creating a new run.*

1. **Discover.** Conventional paths identify graph category, graph identifier (ID), version, and tool identity.
2. **Compile.** The compiler loads declarations, expands domain-specific language (DSL) constructs, validates contracts and references, and rejects invalid capability combinations.
3. **Pin.** The manifest’s definition digest and related build/configuration digests identify the exact compiled definition used to start compatible runs.
4. **Start.** The runtime validates public input, resolves trusted configuration and policy, assigns run identity, and records the start.
5. **Schedule.** Ready nodes execute according to sequence, branch, parallel, iteration, and limit rules.
6. **Guard effects.** Tool calls pass through the same validation and policy boundary whether selected by a model or called by deterministic code.
7. **Record progress.** Events describe transitions and outcomes; checkpoints preserve continuation data only where configured.
8. **Wait or recover.** An approval or interruption keeps identity and causal history intact. Resume targets the existing run rather than inventing a new one.
9. **Finish.** Output crosses its validated contract with `succeeded`, `empty`, `failed`, `partially_completed`, or `outcome_unknown` graph meaning; a run can also terminate as `cancelled` when no unresolved effect requires a stronger outcome.

### What happens by default?

Wayfoundry starts sequentially: only `flow.Par` and `flow.ForEach` create parallel work. Parallel branches receive isolated copies of the pre-fork state. Their join sees results in declared order, even when completion order differs, and must resolve overlapping changes explicitly. Fan-out keys must be unique and stable, and every repeat has a finite maximum. Parallel writes, communications, or destructive effects are rejected unless the declaration says `IndependentEffects()` and the runtime proves their normalized resource scopes do not overlap.

One run defaults to 15 minutes, 256 graph transitions, 32 model calls, 64 tool calls, 32 total retry attempts after initial attempts, concurrency 4, and 1 mebibyte (MiB) of serialized state. Each read or model call receives at most two transient retries after its first attempt, and those retries also debit the run-wide total. Mutations are not retried automatically unless the tool declares idempotency or reconciliation. Configuration can narrow these defaults but cannot widen compiled capabilities or exceed absolute ceilings.

## What do I write or configure?

Authors write the source definition and contracts; deployers select L1 (process-local) or L2 (restart-recoverable) durability, policy, models, and limits. Wayfoundry supplies L1's fixed in-memory metadata and artifact backends; only L2 deployers select a storage pair or accept the integrated SQLite and filesystem defaults. `wayfoundry compile` writes generated registry/manifest data without executing application code. The runtime, not application code, owns event envelopes, checkpoints, operation records, approval records, and run status transitions.

## What does Wayfoundry guarantee?

Each accepted run is pinned to the definition and configuration information needed to interpret it. Static topology and dynamic history use the same stable definition IDs. At each committed boundary, the runtime validates and records enough state to satisfy the deployment’s declared durability profile; L1 does not promise recovery after process loss.

## What can fail?

Compilation can reject the definition, run acceptance can reject input or unavailable durability, node/tool/model work can fail, persistence can fail, approval can be denied, and a resume can encounter an incompatible definition. A remote effect can commit without a local completion record, which invokes the tool’s idempotency, reconciliation, or unknown-outcome path.

## Where is it specified?

- [Runtime specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): graph, scheduling, API, error, limit, and profile requirements.
- [Application conventions](../reference/specification/APPLICATION_CONVENTIONS.md): compiler and generated-registry phases.
- [Manifest, events, and inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md): manifest/event lifecycle.
- [Persistence and recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md): commit, wait, resume, and recovery boundaries.

### Terms used here

| Term | Meaning |
| --- | --- |
| Discovery | Finding application components from conventional paths and declarations. |
| Compilation | Expanding and validating authored declarations into generated registration and a manifest. |
| Checkpoint | Runtime continuation data saved at a defined boundary; it is not a business artifact. |
| Resume | Continuing the intended persisted run after a wait or interruption. |
| Terminal outcome | The final public meaning of a run, including non-success outcomes. |
| Definition digest | The canonical Secure Hash Algorithm 256-bit (SHA-256) identity of compiled definition semantics, used with build and configuration pins for compatibility. |

See [Inspection](../build/inspection.md) for the static and dynamic views, and [Recovery](../operate/recovery.md) for failure windows.

<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
### Requirement evidence

The prose and examples below are rendered from the authored evidence records. The linked specification remains authoritative.

#### WF-ERROR-001 — Graphs end with one of five domain

<span id="explanation-wf-error-001"></span>
**Plain-language explanation.** Graphs end with one of five domain outcomes: success, no qualifying result, failure, partial completion, or uncertain external completion. Run cancellation describes pursuit stopping and does not claim prior effects were undone. This explains [WF-ERROR-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-001).

<span id="example-wf-error-001"></span>
**Worked example.** A cancelled run with a possibly committed issue creation ends outcome_unknown, while a search finding nothing can end empty without a failure.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/run-projection.json), planned fixture `docs/reference/conformance/cases/foundation/cancelled-effect-outcome.json` (implementation gate).

#### WF-ERROR-002 — Every failure belongs to one closed kind

<span id="explanation-wf-error-002"></span>
**Plain-language explanation.** Every failure belongs to one closed kind shared across tools, graphs, persistence, and public interfaces. Stable categories let policy and clients react without parsing messages. This explains [WF-ERROR-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-002).

<span id="example-wf-error-002"></span>
**Worked example.** An invalid input is validation, a denied grant is authorization, an exhausted counter is budget_exhausted, and a stale build is incompatible_definition.

**Concrete evidence.** [artifact](../reference/schemas/failure.schema.json), [artifact](../examples/issue-triage/fixtures/failure.json).

#### WF-ERROR-003 — A failure carries a stable kind code

<span id="explanation-wf-error-003"></span>
**Plain-language explanation.** A failure carries a stable kind, code, safe message, retryability, bounded safe details, and at most one bounded cause chain. Execution identity remains in the containing record so duplicated fields cannot disagree. This explains [WF-ERROR-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-003).

<span id="example-wf-error-003"></span>
**Worked example.** The golden failure names its safe code and retryability while the event envelope identifies the node attempt. The failure does not repeat a conflicting node ID.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/failure.json), [artifact](../reference/schemas/failure.schema.json).

#### WF-ERROR-004 — Partial completion proves both completed and unmet

<span id="explanation-wf-error-004"></span>
**Plain-language explanation.** Partial completion proves both completed and unmet promises. Unknown outcome means an external effect may or may not have happened. Neither state is ordinary success or ordinary failure. This explains [WF-ERROR-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-004).

<span id="example-wf-error-004"></span>
**Worked example.** If an artifact is committed but issue creation fails, the graph can be partially_completed. If issue creation loses acknowledgement, it becomes outcome_unknown instead.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/partial-versus-unknown.json` (implementation gate).

#### WF-ERROR-005 — Only rate limits timeouts and deliberately classified

<span id="explanation-wf-error-005"></span>
**Plain-language explanation.** Only rate limits, timeouts, and deliberately classified dependency failures start as transient. A tool or adapter can be more conservative, but broader retries require a tested policy rather than optimism. This explains [WF-ERROR-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-005).

<span id="example-wf-error-005"></span>
**Worked example.** A read timeout can enter retry policy, while validation and authorization failures cannot. An adapter may mark a specific dependency failure permanent.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/failure-retryability.json` (implementation gate).

#### WF-ERROR-006 — An unhandled panic is a runtime bug

<span id="explanation-wf-error-006"></span>
**Plain-language explanation.** An unhandled panic is a runtime bug. Corrupt persisted data is classified by who owns the broken dependency or definition, while diagnostics retain correlation without exposing unsafe content. This explains [WF-ERROR-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-006).

<span id="example-wf-error-006"></span>
**Worked example.** A panic in a node becomes bug with a safe correlation ID. A checkpoint incompatible with its pinned contract becomes incompatible_definition rather than an arbitrary internal error.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/failure.json), planned fixture `docs/reference/conformance/cases/foundation/panic-and-corrupt-state.json` (implementation gate).

#### WF-LIMIT-001 — The effective budget is always the narrowest

<span id="explanation-wf-limit-001"></span>
**Plain-language explanation.** The effective budget is always the narrowest applicable ceiling: runtime, environment, remaining parent budget, or graph declaration. Child work cannot recover capacity its parent no longer has. This explains [WF-LIMIT-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-001).

<span id="example-wf-limit-001"></span>
**Worked example.** A graph requesting 64 tool calls receives 10 when environment policy allows 20 but its parent has only 10 remaining.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/effective-limit-minimum.json` (implementation gate).

#### WF-LIMIT-002 — Budget is checked before work consumes resources

<span id="explanation-wf-limit-002"></span>
**Plain-language explanation.** Budget is checked before work consumes resources and again before its result is committed. Once exhausted, the attempt reports budget_exhausted and cannot schedule a successor. This explains [WF-LIMIT-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-002).

<span id="example-wf-limit-002"></span>
**Worked example.** A model call starts with remaining time but crosses the wall-clock limit before commit. Its result is not committed and the next node stays unscheduled.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/budget-exhausted-before-commit.json` (implementation gate).

#### WF-LIMIT-003 — Every durably accepted node attempt spends one

<span id="explanation-wf-limit-003"></span>
**Plain-language explanation.** Every durably accepted node attempt spends one transition, including retries, branches, loops, and child graphs. The shared parent counter prevents composition from hiding work. This explains [WF-LIMIT-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-003).

<span id="example-wf-limit-003"></span>
**Worked example.** A failed search attempt and its retry cost two transitions. A called Context Graph spends transitions from the orchestrator's remaining total.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../examples/issue-triage/fixtures/events.json).

#### WF-LIMIT-004 — Default retries depend on effect risk pure

<span id="explanation-wf-limit-004"></span>
**Plain-language explanation.** Default retries depend on effect risk: pure nodes do not retry, reads and models get two transient retries, and mutations require declared idempotency or reconciliation before automatic retry. This explains [WF-LIMIT-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-004).

<span id="example-wf-limit-004"></span>
**Worked example.** The transient read search can run three total attempts. Create-issue is not retried merely because its response times out unless its declared replay mechanism applies.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go).

#### WF-LIMIT-005 — Retry delay follows a fixed exponential sequence

<span id="explanation-wf-limit-005"></span>
**Plain-language explanation.** Retry delay follows a fixed exponential sequence, capped at thirty seconds, with reproducible operation-derived jitter. Recording the selected delay makes replay and inspection explain timing decisions. This explains [WF-LIMIT-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-005).

<span id="example-wf-limit-005"></span>
**Worked example.** For one operation ID, the 250-millisecond base receives the same bounded jitter on every reconstruction, and the retry event records that chosen value.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), planned fixture `docs/reference/conformance/cases/foundation/deterministic-retry-delay.json` (implementation gate).

#### WF-LIMIT-006 — Defaults belong to the runtime version and

<span id="explanation-wf-limit-006"></span>
**Plain-language explanation.** Defaults belong to the runtime version and resolve into explicit build and run pins. A run cannot rely on ambient limits, exceed profile ceilings, or resume against a configuration digest that specifies different bounds. This explains [WF-LIMIT-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-006).

<span id="example-wf-limit-006"></span>
**Worked example.** The golden manifest contains all six graph limits, while resolved state and event sizes remain pinned with the run. Removing one recorded limit blocks resume.

<span id="evidence-vector-wf-limit-006-2"></span>
**Proposed evidence vector.**

```text
accept a run with resolved size and count limits -> run record pins state, value, collection, event-size, transition, model-call, tool-call, retry, concurrency, and wall-clock limits plus configuration digest
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [proposed input output](lifecycle.md#evidence-vector-wf-limit-006-2).

#### WF-SCHEDULE-001 — With identical definition input recorded nondeterminism and

<span id="explanation-wf-schedule-001"></span>
**Plain-language explanation.** With identical definition, input, recorded nondeterminism, and external outcomes, scheduling reaches the same logical ready order and traverses the same edges. Worker timing cannot change workflow meaning. This explains [WF-SCHEDULE-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-001).

<span id="example-wf-schedule-001"></span>
**Worked example.** Randomizing completion order for code and docs searches still commits their logical results and join traversal in the same declared order.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), planned fixture `docs/reference/conformance/cases/foundation/randomized-completion-order.json` (implementation gate).

#### WF-SCHEDULE-002 — A structural schedule key locates work by

<span id="explanation-wf-schedule-002"></span>
**Plain-language explanation.** A structural schedule key locates work by graph invocation, topology position, nested iteration coordinates, and attempt number. Typed path ordering prevents concurrent child calls and loops from colliding or depending on clocks and Universally Unique Identifiers (UUIDs). This explains [WF-SCHEDULE-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-002).

<span id="example-wf-schedule-002"></span>
**Worked example.** Two child calls from different ForEach keys receive distinct invocation paths even at the same call node. Their canonical stable keys determine order before input index.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), planned fixture `docs/reference/conformance/cases/foundation/structural-schedule-key-order.json` (implementation gate).

#### WF-SCHEDULE-003 — Independent nodes may run in parallel within

<span id="explanation-wf-schedule-003"></span>
**Plain-language explanation.** Independent nodes may run in parallel within the limit, but siblings that became ready together commit in logical schedule-key order. Fast completion cannot jump ahead in committed history. This explains [WF-SCHEDULE-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-003).

<span id="example-wf-schedule-003"></span>
**Worked example.** Docs search may finish before code search, yet simultaneous sibling commits follow the declaration-derived key order before the join becomes ready.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), planned fixture `docs/reference/conformance/cases/foundation/concurrent-sibling-commit-order.json` (implementation gate).

#### WF-SCHEDULE-004 — A path advances only after its source

<span id="explanation-wf-schedule-004"></span>
**Plain-language explanation.** A path advances only after its source outcome and checkpoint commit succeed atomically. The traversal event names the exact compiled edge, connecting durable state to definition topology. This explains [WF-SCHEDULE-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-004).

<span id="example-wf-schedule-004"></span>
**Worked example.** After MergeEvidence commits its outcome checkpoint, edge.traversed records the matching manifest edge ID. A checkpoint failure produces no traversal.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/checkpoints.json).

#### WF-SCHEDULE-005 — A join waits for every branch that

<span id="explanation-wf-schedule-005"></span>
**Plain-language explanation.** A join waits for every branch that was not cancelled with its run to settle. Version 0.1 has no join-local early-exit option, so one branch cannot silently stop another. This explains [WF-SCHEDULE-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-005).

<span id="example-wf-schedule-005"></span>
**Worked example.** Evidence search waits for both code and docs branches before MergeEvidence. One empty result does not silently cancel the other branch.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/fixtures/events.json).

#### WF-SCHEDULE-006 — Cancellation cooperates with local code and only

<span id="explanation-wf-schedule-006"></span>
**Plain-language explanation.** Cancellation cooperates with local code and only attempts to stop external operations. Any external result learned afterward remains evidence and cannot be erased to make cancellation look cleaner. This explains [WF-SCHEDULE-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-006).

<span id="example-wf-schedule-006"></span>
**Worked example.** If create-issue reports success after cancellation, the operation ledger retains that completion and terminal projection reflects completed external work permanently in immutable history.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/late-effect-after-cancel.json` (implementation gate).

#### WF-SCHEDULE-007 — Each run is capped by its concurrency

<span id="explanation-wf-schedule-007"></span>
**Plain-language explanation.** Each run is capped by its concurrency budget, preventing one run from occupying extra active slots. The integrated scheduler rotates equal-priority runs so ready work receives a fair opportunity. This explains [WF-SCHEDULE-007](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-007).

<span id="example-wf-schedule-007"></span>
**Worked example.** With concurrency two, one large fan-out holds at most two active tasks while another equal-priority run receives scheduler turns and makes progress over time.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/per-run-fairness.json` (implementation gate).

#### WF-SCHEDULE-008 — Live deadline measurement uses a monotonic clock

<span id="explanation-wf-schedule-008"></span>
**Plain-language explanation.** Live deadline measurement uses a monotonic clock so wall-clock adjustments cannot add or remove runtime. Persisted deadlines also store Coordinated Universal Time (UTC) so another process can recover them. This explains [WF-SCHEDULE-008](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-008).

<span id="example-wf-schedule-008"></span>
**Worked example.** A local clock correction does not extend an active fifteen-minute run, while its checkpoint carries a UTC deadline that restart recovery can compare.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), planned fixture `docs/reference/conformance/cases/foundation/monotonic-deadline.json` (implementation gate).

#### WF-SCHEDULE-009 — Execution stays sequential unless compiled topology explicitly

<span id="explanation-wf-schedule-009"></span>
**Plain-language explanation.** Execution stays sequential unless compiled topology explicitly contains Par or ForEach fan-out. Runtime values, handlers, configuration, tools, models, and plugins cannot create hidden concurrency or rewrite graph shape. This explains [WF-SCHEDULE-009](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-009).

<span id="example-wf-schedule-009"></span>
**Worked example.** Issue triage runs sequentially except for its declared parallel searches. A model response requesting three workers cannot cause an undeclared fan-out.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/foundation/implicit-concurrency.json` (implementation gate).

<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
