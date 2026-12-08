---
title: Conformance reference
status: draft
normative: true
---

# Conformance reference

Conformance is demonstrated by executable evidence against a declared deployment profile; adopting the package or passing schema validation alone does not establish L1 or L2.

- [Scenario catalog](SCENARIO_CATALOG.json) is the machine-readable positive and negative test inventory.
- [Conformance matrix](CONFORMANCE_MATRIX.md) groups scenario anchors by requirement family and level.
- [Requirement coverage matrix](COVERAGE_MATRIX.md) links every normative requirement to its exact explanation, worked example, and scenario.
- [Requirement assertion catalog](REQUIREMENT_CASES.md) renders every requirement-scoped Given/When/Observe/Expect case for human search and review.
- [Public documentation teach-back](TEACHBACK_REVIEW.md) records the independent review required before public concept pages become validated.
- [Fixture validation registry](fixture-validation.json) maps every golden JSON fixture to its schema and validation mode.
- [Contract schemas](../schemas/index.md) define the record shapes.
- [Issue-triage golden fixtures](../../examples/issue-triage/fixtures/) form one coherent approval, recovery, effect, artifact, and terminal-run history.
- [Proposed issue-triage source](../../examples/issue-triage/source/) pairs the fixtures with the conventional application layout; it is illustrative and intentionally unimplemented.

Positive scenarios prove the supported path. Negative scenarios must fail closed with the declared stable failure code. L2 claims additionally require the specified fault injection in the actual persistence and worker topology.

## Scenario inventory

Every general catalog scenario is listed here for human discovery. Its
`related_requirement_refs` provide navigation only. The generated
`requirement_cases` array is the sole scenario-coverage authority: each case
binds one requirement to one assertion with explicit given, when, observed,
and expected behavior.

| Scenario | Level | Polarity | Purpose |
| --- | --- | --- | --- |
| `WF-SCENARIO-MANIFEST-VALID-001` | L1 | positive | Canonical application manifest is accepted |
| `WF-SCENARIO-MANIFEST-ORCHESTRATOR-TOOL-002` | L1 | negative | Orchestrator direct tool declaration fails closed |
| `WF-SCENARIO-MANIFEST-CONTEXT-WRITE-003` | L1 | negative | Context graph cannot bind a write tool |
| `WF-SCENARIO-MANIFEST-DANGLING-EDGE-004` | L1 | negative | Dangling edge endpoint is rejected |
| `WF-SCENARIO-EVENT-VALID-001` | L1 | positive | Ordered event stream rebuilds the run history |
| `WF-SCENARIO-EVENT-DUPLICATE-SEQUENCE-002` | L1 | negative | Different events cannot occupy one run sequence |
| `WF-SCENARIO-EVENT-REDACTION-MISSING-003` | L1 | negative | An envelope without redaction metadata is invalid |
| `WF-SCENARIO-EVENT-PAYLOAD-DISCRIMINATOR-004` | L1 | negative | Event type rejects a foreign or incomplete payload |
| `WF-SCENARIO-EVENT-RECORDED-VALUE-005` | L2 | negative | Recorded nondeterministic value stays out of public event data |
| `WF-SCENARIO-RUN-PROJECTION-VALID-001` | L1 | positive | Run projection exposes current and historical positions |
| `WF-SCENARIO-RUN-PROJECTION-EMPTY-002` | L1 | negative | Empty terminal projection cannot invent output |
| `WF-SCENARIO-RUN-ILLEGAL-TRANSITION-002` | L1 | negative | Terminal run cannot transition back to running |
| `WF-SCENARIO-TOOL-OUTCOME-VALID-001` | L1 | positive | Confirmed read and write outcomes are accepted |
| `WF-SCENARIO-TOOL-UNKNOWN-AUTORETRY-002` | L1 | negative | Unknown effect outcome cannot enable blind automatic retry |
| `WF-SCENARIO-TOOL-DESTRUCTIVE-WITHOUT-WRITE-003` | L1 | negative | Destroy effect must also declare write |
| `WF-SCENARIO-TOOL-OUTCOME-FIELDS-004` | L1 | negative | Tool outcome status rejects contradictory fields |
| `WF-SCENARIO-APPROVAL-VALID-001` | L2 | positive | Authenticated approval resumes the exact proposal |
| `WF-SCENARIO-APPROVAL-ARGUMENT-MUTATION-002` | L2 | negative | Changed arguments invalidate prior approval |
| `WF-SCENARIO-APPROVAL-UNAUTHENTICATED-003` | L2 | negative | Model-produced approval flag cannot resume a run |
| `WF-SCENARIO-APPROVAL-STATUS-MISMATCH-004` | L2 | negative | Approval record and decision status must agree |
| `WF-SCENARIO-RECOVERY-CHECKPOINT-VALID-001` | L2 | positive | Pinned checkpoint restores graph positions and effect journal |
| `WF-SCENARIO-RECOVERY-STALE-RESUME-002` | L2 | negative | Stale expected sequence cannot resume a newer run |
| `WF-SCENARIO-RECOVERY-DEFINITION-MISMATCH-003` | L2 | negative | Pinned-definition mismatch blocks automatic resume |
| `WF-SCENARIO-RECOVERY-DUPLICATE-RESUME-004` | L2 | negative | Duplicate resume is idempotently rejected |
| `WF-SCENARIO-RECOVERY-CHECKPOINT-STATE-BINDING-005` | L2 | negative | Checkpoint cannot omit or cross-bind a child graph state |
| `WF-SCENARIO-API-BOUNDARY-001` | L1 | negative | Public invocation rejects invalid input |
| `WF-SCENARIO-ARTIFACT-COMMIT-001` | L1 | positive | Artifact reference follows successful commit |
| `WF-SCENARIO-CATEGORY-CONTEXT-001` | L1 | negative | Context category cannot acquire mutation transitively |
| `WF-SCENARIO-CLI-INSPECT-001` | L1 | positive | CLI inspection emits stable machine-readable output |
| `WF-SCENARIO-COMPILER-DUPLICATE-001` | L1 | negative | Compiler rejects duplicate definition IDs |
| `WF-SCENARIO-CONFIG-UNKNOWN-001` | L1 | negative | Unknown configuration keys fail closed |
| `WF-SCENARIO-CONFIG-STORAGE-ASSEMBLY-001` | L2 | positive | Closed storage pairs assemble without leaking locators or secrets |
| `WF-SCENARIO-CONFIG-L1-STORAGE-002` | L1 | positive | L1 selects only the process-lifetime in-memory pair |
| `WF-SCENARIO-CONFORMANCE-CLAIM-001` | L2 | negative | Durability claim requires fault evidence |
| `WF-SCENARIO-CONTRACT-OUTPUT-001` | L1 | negative | Invalid output cannot cross a graph boundary |
| `WF-SCENARIO-CONVENTION-PATH-001` | L1 | negative | Misplaced graph declaration is rejected |
| `WF-SCENARIO-CORE-PURITY-001` | L1 | negative | Pinned core identity and compatibility trace are enforced |
| `WF-SCENARIO-DSL-COMPILE-001` | L1 | positive | Concise graph DSL compiles to the canonical manifest |
| `WF-SCENARIO-EFFECT-REAUTHORIZE-001` | L1 | negative | Effect authorization is checked immediately before execution |
| `WF-SCENARIO-ERROR-TRANSPORT-001` | L1 | positive | Structured failure is transport-safe |
| `WF-SCENARIO-FAULT-LOST-ACK-001` | L2 | positive | External commit followed by lost acknowledgement reconciles |
| `WF-SCENARIO-FILE-GENERATED-001` | L1 | negative | Generated registry drift is detected |
| `WF-SCENARIO-GENERATOR-DETERMINISTIC-001` | L1 | positive | Generator output is deterministic |
| `WF-SCENARIO-GO-VERSION-001` | L1 | negative | Unsupported Go toolchain is rejected |
| `WF-SCENARIO-GRAPH-STATE-BOUNDARY-001` | L1 | negative | Parent cannot consume child-private state |
| `WF-SCENARIO-INSPECT-HISTORY-001` | L1 | positive | Inspection reconstructs current and prior positions |
| `WF-SCENARIO-LIMIT-BUDGET-001` | L1 | negative | Delegated work cannot exceed parent budget |
| `WF-SCENARIO-MIGRATION-CHECKPOINT-001` | L2 | positive | Declared checkpoint migration preserves semantics |
| `WF-SCENARIO-MODEL-CONFIG-001` | L1 | negative | Source code cannot hard-code provider selection |
| `WF-SCENARIO-NAME-INVALID-001` | L1 | negative | Invalid definition identifier is rejected |
| `WF-SCENARIO-PERSIST-ATOMIC-001` | L2 | positive | Event append and sequence ownership are atomic |
| `WF-SCENARIO-PROFILE-DECLARATION-001` | L1 | positive | Deployment profile declares actual capabilities |
| `WF-SCENARIO-SCHEDULE-LEASE-001` | L2 | negative | 0.1 makes no distributed stale-lease claim |
| `WF-SCENARIO-SECURITY-SECRET-001` | L1 | negative | Secret cannot enter graph state or event data |
| `WF-SCENARIO-SPEC-PIN-001` | L1 | positive | Runtime pins core specification version and source commit |
| `WF-SCENARIO-STATE-REDUCER-001` | L1 | positive | Parallel state reduction is deterministic |
| `WF-SCENARIO-VISUAL-MANIFEST-001` | L1 | positive | Manifest renders graph topology without executing code |
| `WF-SCENARIO-AUTHOR-CLOSED-DSL-001` | L1 | positive | Closed authoring API compiles without executing application code |
| `WF-SCENARIO-ACCEPT-GRAPH-SHAPES` | L1 | positive | Linear, branch, parallel, fan-out, bounded loop, and child-call shapes compile canonically |
| `WF-SCENARIO-ACCEPT-RANDOMIZED-COMPLETION-DETERMINISM` | L1 | positive | Randomized branch completion order preserves deterministic joins |
| `WF-SCENARIO-ACCEPT-INVALID-CONTRACTS-AND-PERSISTED-STATE` | L2 | negative | Invalid boundary data and corrupted persisted state fail before execution |
| `WF-SCENARIO-ACCEPT-EMPTY-VERSUS-FAILED` | L1 | positive | Empty and failed remain distinct outcomes |
| `WF-SCENARIO-ACCEPT-ILLEGAL-CATEGORIES` | L1 | negative | Illegal Orchestrator and Context capabilities fail closed |
| `WF-SCENARIO-ACCEPT-UNDECLARED-BINDINGS-AND-DIRECT-SDK` | L1 | negative | Undeclared tools/models and direct provider SDK calls are rejected |
| `WF-SCENARIO-ACCEPT-APPROVAL-DECISIONS` | L2 | positive | Operation-bound approval handles approve, reject, stale, and unauthorized decisions |
| `WF-SCENARIO-ACCEPT-ARTIFACT-ORDERING` | L2 | positive | Artifact commit precedes locator-free reference publication |
| `WF-SCENARIO-ACCEPT-EFFECT-RETRY-RECONCILE-UNKNOWN` | L2 | positive | Idempotent retry, reconciliation, and unknown outcomes preserve certainty |
| `WF-SCENARIO-ACCEPT-CANCELLATION-DURING-EFFECT` | L2 | negative | Cancellation cannot erase an in-flight effect |
| `WF-SCENARIO-ACCEPT-PROCESS-DEATH-DURABLE-BOUNDARIES` | L2 | positive | Process death at every durable boundary recovers without duplicate certainty |
| `WF-SCENARIO-ACCEPT-DEFINITION-AND-CONFIG-MISMATCH` | L2 | negative | Definition and configuration mismatches block unsafe resume |
| `WF-SCENARIO-ACCEPT-OBSERVATION-PRIVACY-REDACTION-GAPS` | L2 | positive | Observation preserves privacy, redaction, and explicit capture gaps |
| `WF-SCENARIO-ACCEPT-SINGLE-PROCESS-BOUNDARY` | L2 | negative | The 0.1 profile rejects multi-active distributed-scheduler claims |
| `WF-SCENARIO-COMPAT-SECURITY-BOUNDARY` | L1 | negative | Untrusted application code is not mislabeled as sandboxed |
| `WF-SCENARIO-COMPAT-MODEL-PRIVACY-AND-UNCERTAINTY` | L1 | positive | Model calls preserve bounded privacy and outcome uncertainty |
| `WF-SCENARIO-COMPAT-DEPLOYMENT-EVIDENCE` | L2 | positive | Release claims carry actual immutable deployment evidence |
| `WF-SCENARIO-COMPAT-DEPENDENCY-DIRECTION` | L1 | negative | Tools and core cannot route or import their callers |
| `WF-SCENARIO-COMPAT-PUBLIC-CONTRACT` | L1 | positive | Manifest public contracts expose versioned semantics without private state |
| `WF-SCENARIO-COMPAT-ARTIFACT-REFERENCE` | L2 | positive | Public artifact references are immutable and locator-free |
| `WF-SCENARIO-COMPAT-EFFECT-TAXONOMY` | L1 | negative | Complete effect sets obey pure and destroy invariants |
| `WF-SCENARIO-COMPAT-API-BOUNDARY` | L1 | negative | Public APIs exclude runtime-native objects and private content |
| `WF-SCENARIO-COMPAT-CORE-PURITY` | L1 | negative | Functional Core remains deterministic and effect-free |
