---
title: Wayfoundry glossary
status: draft
audience: all readers
normative: true
requirements: []
---

# Wayfoundry glossary

This glossary defines the official words used in Wayfoundry `0.1.0-draft`. If a guide uses a word casually, the definition here is the official one. Detailed behavior rules live in the [runtime specification](specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md).

## Quick-start cheat sheet

New to Wayfoundry? Start with these ten everyday words:

| Word | Plain meaning |
| --- | --- |
| **Graph** | A flowchart of steps written in Go with clear `Input`, `State`, and `Output`. |
| **Node** | One step inside a graph (plain Go code, an AI model call, a tool call, a router, or a child graph). |
| **Edge** | An arrow connecting one step to the next. |
| **Tool** | A safe, permission-checked wrapper around an outside service (like GitHub or email). |
| **Target** | A reusable profile describing an outside system's consistency (`strong` vs. `eventual`) and idempotency-key support so tools don't repeat those facts. |
| **Effect** | A label (`pure`, `read`, `write`, `communicate`, or `destroy`) showing how risky a tool is. |
| **Manifest** | The compiled map of every graph, step, arrow, and tool in your app. |
| **Event** | One permanent log entry recording something that happened during a run. |
| **Checkpoint** | A save-game snapshot taken at a safe boundary so an L2 run can resume after a pause or crash. |
| **Approval** | A human permission slip locked to one exact risky action before it runs. |
| **L1 / L2** | Storage modes: `L1` runs in memory only; `L2` saves progress to local SQLite and disk files so runs survive restarts. |

## A

### Explicit graph

A definition with explicit nodes, edges, and regions (`Chain`, `Edges`, `Router`, `Parallel`, `Collection`, `Loop`). Cycles are allowed only when every cycle crosses a finite loop bound.

### Reducer

An optional deterministic child-call handler (`Call(mapper, child).Reduce(fn)`) that receives parent state and validated successful child output and returns the next state.

### American National Standards Institute terminal controls (ANSI controls)

Escape sequences commonly used for terminal color and formatting. Wayfoundry machine-readable command output never includes these controls; diagnostics and human decoration use separate output.

### Application programming interface (API)

The typed operations, values, and commands through which application code or another process interacts with Wayfoundry. Public APIs expose versioned contract data and stable identifiers (IDs), not runtime internals.

### Application

One conventionally structured Go repository compiled as a Wayfoundry unit. It has a configured lower-snake `application_id`, generated registry, application manifest, graphs, tools, contracts, and configuration.

### Adapter

A trusted provider implementation behind one tool package's narrow, application-owned `Adapter` interface. It owns provider clients, endpoints, and secret resolution; generated bootstrap binds it before work is accepted. It returns application data plus bounded completion certainty, never a graph route or provider object.

### Application manifest

The canonical, generated JavaScript Object Notation (JSON) document that describes every graph, node, edge, contract, tool, binding, effect, source location, and finite limit in an application. It describes possible execution and is pinned to every run. See [Manifest, events, and inspection](specification/MANIFEST_EVENTS_AND_INSPECTION.md).

### Approval

A durable, authenticated, single-use human or delegated decision bound to one exact operation, input digest, effect set, resource scopes, preview, policy, definition, and expiry. Approval is not authorization and cannot broaden it.

### Artifact

Durable bytes stored outside inline state or events, addressed and verified by content digest. Examples include large model responses, reports, provider evidence, and binary attachments.

### Artifact reference (`ArtifactRef`)

A typed, credential-free value containing `artifact_id`, an immutable positive version, Secure Hash Algorithm 256-bit (SHA-256) digest, media type, size, logical role, and sensitivity classification. It is not artifact content and contains no adapter locator, provider Uniform Resource Identifier (URI), filesystem path, bucket/key, signed Uniform Resource Locator (URL), credential, or token.

### Attempt

One bounded try to execute a node, model call, tool operation, reconciliation, or recovery action. Retrying creates a new attempt while retaining the same logical node or operation identity as appropriate.

### Authorization

A policy decision about whether an authenticated principal may perform an operation on exact normalized resource scopes in the current environment. Authorization is evaluated separately from approval and fails closed.

## B

### Binding

A manifest-declared, statically validated reference from a graph to a child graph, tool, or model profile. A runtime value cannot introduce an undeclared binding.

### Build ID

A stable build-pipeline identifier for immutable metadata describing the compiler, Go toolchain, locked modules, generated registry, schema version, and enabled runtime capabilities used to produce an executable application build. The identifier need not itself be a digest.

### Budget

A finite allowance for wall time, transitions, model calls, tool calls, retries, concurrency, collection items, cost/tokens, or value size. Child work consumes its parent's remaining budget and cannot increase it.

## C

### Carriage-return line-feed (CRLF)

The two-character `\r\n` line ending commonly found on Windows. Wayfoundry normalizes semantic text where specified so CRLF and line-feed-only source do not create different identities merely because of platform line endings.

### Certificate authority (CA)

An issuer trusted to validate a Transport Layer Security certificate chain. Production storage configuration may add validated CA certificate material without replacing or disabling the system trust pool.

### Canonical JSON

The single deterministic byte encoding of a validated JSON value used for hashing, comparison, storage, and fixtures. Wayfoundry uses Request for Comments (RFC) 8785 and limits every integer to the inclusive Internet JSON (I-JSON) interoperable range `-(2^53-1)..(2^53-1)`; an implementation rejects an out-of-range value instead of rounding it or using a different arbitrary-precision encoding.

### Command-line interface (CLI)

The proposed `wayfoundry` terminal command surface for generating, checking, compiling, running, and inspecting applications.

### Catalog

A read-only index derived from the generated manifest that lists definitions, versions, descriptions, contracts, categories, bindings, and source locations. It is not a dynamic service registry.

### Checkpoint

A validated, content-digested snapshot for the restart-recoverable `L2` durability profile. It contains active graph state, scheduler state, counters, pending operations/approvals, exact definition/configuration pins, and the event sequence it includes. It is not a process memory dump.

### Child graph

A statically bound graph called by another graph. Category rules determine which children are permitted. A child inherits and can only narrow its caller's budgets.

### Communicate effect

An effect that transmits information to an external person, audience, or system, serialized by this profile as `communicate` and equivalent to core `external-communication`. Examples include sending a message, publishing a comment, or notifying a webhook recipient. It requires approval by default and may coexist with other non-pure effects.

### Compensation

A new, explicit effect intended to mitigate or reverse a prior effect. Compensation does not erase or rewrite the original operation and has its own authorization, approval, evidence, and outcome.

### Conformance

Demonstrated satisfaction of the normative requirements and fixtures for a declared runtime version, schema set, and durability profile. Building or reading the documentation alone is not conformance.

### Convention over Configuration

The design rule that predictable names, paths, and defaults carry routine meaning so authors configure only meaningful differences. Wayfoundry enforces conventions statically and makes their expansion inspectable.

### Context graph

A graph category for gathering or transforming information without mutation. It may call context graphs and bind only `pure` or `read` tools. Its ID contains `/context/`.

### Contract

A named, versioned, generated JSON Schema and corresponding concrete Go type at a graph or tool boundary, together with declared purpose, observable semantics, possible terminal outcomes, and their behavior. Contracts reject unknown/ambiguous data and are identified by digest; graph-private state is not part of a public contract.

### Core architecture

The pinned AI-HARNESS-ARCH specification that Wayfoundry profiles: version `1.0.0`, Git commit `66aeb8342ca2aa459479de80969793dfd946c2e0`.

### Correlation ID

A safe, bounded caller-supplied value used to associate a run or event with an external request. It does not determine identity, causality, ordering, or authorization.

## D

### Data source name (DSN)

An opaque database connection string that can combine a locator, username, password, and options. Wayfoundry rejects DSNs in configuration and instead uses closed, decomposed fields with separate secret references.

### Domain Name System (DNS)

The naming system that maps a host name such as `api.example.test` to network addresses. Wayfoundry accepts validated DNS host names for configured remote endpoints and still verifies the Transport Layer Security certificate against the configured name.

### Data transfer object (DTO)

A bounded, versioned contract value meant to cross a public graph, tool, process, or language boundary. It contains data only, never runtime capabilities, clients, handlers, or persistence objects.

### Definition

A statically compiled graph, node, edge, tool, or contract. A definition has a stable path-derived ID and immutable digest for a particular semantic version.

### Definition digest

The SHA-256 digest of the canonical semantic model: topology, contracts, prompts, bindings, effects, resolved defaults, and relevant configuration/policy bindings. Source formatting and timestamps are excluded.

### Destroy effect

A mutating effect serialized by this profile as `destroy` and equivalent to core `destructive`; it deletes, irreversibly replaces, revokes, or otherwise makes a resource materially difficult to recover. It always also declares `write`, requires a bounded preview, and requires approval by default.

### Completion certainty

An adapter's statement that a failed external call is either known `not_performed` or has `outcome_unknown`. It is separate from the failure kind: a timeout can be known not performed in one provider protocol and uncertain in another.

### Deterministic scheduling

The guarantee that identical pinned definitions, input, recorded nondeterministic values, and boundary outcomes produce the same logical ready order and traversal choices. Wall-clock completion order may differ without changing commit order.

### Domain-specific language (DSL)

The closed set of `flow` declarations used to express graph topology and metadata in ordinary Go source. It is intentionally smaller than unrestricted Go so a compiler can inspect it without executing application code.

### Don't Repeat Yourself (DRY)

The practice of keeping each fact in one authoritative representation. Wayfoundry compiles authored declarations into derived manifests and views instead of requiring duplicate topology files.

### Graphviz DOT language (DOT)

A text language for directed and undirected graphs. Wayfoundry may render a canonical manifest as DOT for visualization, but DOT output is a derived view and never a second topology authority.

### Durability profile

A declared persistence guarantee. Wayfoundry 0.1 defines L1 (process-local in-memory) and L2 (single-active-runtime SQLite and local filesystem restart recovery).

## E

### Edge

A manifest-defined directed transition between nodes, selected by a typed outcome or route. An edge has a stable ID and emits `edge.traversed` when used.

### Effect

An observable interaction at a declared tool boundary. Profile wire classes are exactly `pure`, `read`, `write`, `communicate`, and `destroy`. `pure` is exclusive; every non-pure tool declares all applicable effects, and `destroy` includes `write`.

### Environment class

The declared kind of operational setting whose relevant storage, execution, and security properties match the deployment used to produce conformance evidence. Evidence does not transfer to a materially different environment class automatically.

### Event

An immutable, schema-versioned fact in one run's gap-free sequence. Events have Universally Unique Identifier version 7 (UUIDv7) identity, subject, execution identities, typed data, causation/correlation, and redaction metadata.

### Event head

The highest committed sequence for one run. It is allocated transactionally and is the cursor for projection and streaming.

### Execution identity

A runtime UUIDv7 for a run, graph instance, node attempt, operation, approval, checkpoint, artifact, event, or recovery. It is distinct from a stable definition ID.

## F

### Failure

A structured, safe explanation of unsuccessful work with a closed kind, stable code, bounded safe message, retryability, bounded string details, and an optional bounded cause. The containing outcome, event, projection, or API record carries execution identity once; the failure does not duplicate it. A failure is not an arbitrary error string or stack trace.

### Fault injection

A conformance technique that deliberately interrupts a process, store operation, acknowledgement, or other named durable boundary so recovery and uncertainty behavior can be observed rather than assumed.

### Fourth extended filesystem (ext4)

A filesystem commonly used on Linux. An L2 release may claim ext4 support only when its complete restart and fault-injection matrix passes on the exact operating-system and filesystem class represented by that claim.

### Functional core

Application domain logic that transforms explicit values without external input/output (I/O), hidden time/randomness, provider dependencies, or mutable global state. It belongs under `app/core`.

## G

### Generated registry

Compiler-owned Go code under `internal/wayfoundrygen` that explicitly connects stable definition IDs to typed constructors/handlers. The runtime uses it instead of reflection, filesystem discovery, or `init` registration.

### Graph

A statically compiled, typed, finite directed execution definition with one category, input/state/output contracts, nodes, edges, bindings, and limits.

### Graph category

Exactly one of `orchestrator`, `task`, or `context`. The category constrains child graph calls and tool effects.

### Graph ID

The stable path-derived definition ID `<application_id>/<category>/<graph-name>/v<major>`, where each lower-snake semantic source segment becomes lower kebab; for example `app/tasks/triage_issue/v1` becomes `acme/task/triage-issue/v1`.

### Graph instance

One runtime invocation of a graph inside a run, with UUIDv7 identity, state, parent call context, attempts, and outcome. A run may contain multiple instances of one graph definition.

## H

### Harness operation

The workflow-harness concept of one governed boundary action. In Wayfoundry an external tool invocation is represented by a durable operation record and one or more attempts.

### Hypertext Markup Language (HTML)

The document language used for the locally served documentation and static run viewer. Viewer code treats fixture content as data and never inserts it as executable HTML.

### Hypertext Transfer Protocol (HTTP) and Hypertext Transfer Protocol Secure (HTTPS)

HTTP is the web transfer protocol. HTTPS carries it inside authenticated Transport Layer Security. Wayfoundry 0.1 provider endpoints and remote storage use HTTPS; plain HTTP is not an accepted remote transport.

## I

### Input/output (I/O)

Communication with something outside a deterministic function, such as a network service, database, filesystem, process, clock, or random source. Wayfoundry keeps I/O behind explicit runtime capabilities.

### Internet JSON (I-JSON)

The interoperable JSON constraints defined by RFC 7493. Wayfoundry additionally uses RFC 8785 canonicalization and restricts integers to the exact range shared by common JSON implementations.

### Internet Protocol version 4 (IPv4) and version 6 (IPv6)

The two common network-address formats. Wayfoundry accepts a validated IPv4 address or Domain Name System host for configured provider endpoints; raw IPv6 endpoint literals are outside the 0.1 configuration profile.

### Idempotency key

A deterministic value accepted by an external adapter so repeating the same logical operation has the same external result rather than duplicating an effect. Its presence is a declared/tested adapter contract, not a universal guarantee.

### Identifier (ID)

A stable name or runtime identity for a definition or execution record. Definition IDs come from conventional paths; runtime IDs use UUIDv7. An ID identifies a value but does not by itself authorize access or prove content integrity.

### Inspection

Authorized projection of a pinned manifest and run events into current or historical graphs, attempts, effects, approvals, artifacts, budgets, and warnings. Inspection never executes application handlers.

## J

### JavaScript Object Notation (JSON)

The interoperable data format used for manifests, events, projections, schemas, fixtures, and public transport values. Wayfoundry applies stricter schema and canonicalization rules than generic JSON parsers do.

### Join

A node that deterministically combines settled parallel or iteration branches in manifest order. It must explicitly resolve state conflicts; Wayfoundry has no implicit last-writer-wins merge.

## L

### Line feed (LF)

The `\n` line-ending character used by Wayfoundry's normalized semantic text. Where normalization is specified, carriage-return line-feed source is converted to LF before identity or digest calculation.

### L1

The process-local durability profile. It uses only built-in in-memory metadata and artifact backends, accepts no storage configuration, preserves Wayfoundry execution semantics while the process is alive, and loses runs and artifact bytes on process exit. It cannot resume them.

### L2

The restart-recoverable, single-active-runtime durability profile. The integrated adapter uses SQLite write-ahead log (WAL) metadata and filesystem artifact storage with durable events, checkpoints, operations, approvals, and ready work.

### Limit

See **Budget**. Specifications use `limit` for a configured ceiling and `budget` for its remaining execution allowance.

## M

### Manifest

See **Application manifest**. A graph record within it may be called a graph manifest only when the surrounding text clearly means that projection, not a separate source of truth.

### Mebibyte (MiB)

A binary data-size unit equal to 1,048,576 bytes. The default serialized state limit is 1 MiB.

### Message Digest 5 (MD5)

A legacy digest required by the S3 customer-provided-key protocol. Wayfoundry uses it only for that protocol header and never treats it as a secure content or identity digest; durable content identities use SHA-256.

### Model profile

A named configuration binding for provider/model, parameters, timeout, retries, token/cost ceilings, and structured response policy. Graphs bind the profile name rather than credentials or an ambient provider model.

### Model node

A node that renders a separately stored, statically checked prompt; calls a declared model profile; and validates structured output before it influences execution.

## N

### Normalization Form C (NFC)

A Unicode normalization form that composes equivalent character sequences into one canonical representation. Wayfoundry applies NFC before resource-scope percent encoding so equal text cannot acquire multiple scope spellings.

### New Technology File System (NTFS)

A filesystem used by Windows. An L2 release may claim NTFS support only when its complete restart and fault-injection matrix passes on the exact operating-system and filesystem class represented by that claim.

### Node

A stable graph-definition step. Node kinds are deterministic, model, subgraph, tool, artifact, router, join, or approval. An artifact node reads or commits run-owned evidence but cannot mutate a shared domain resource. A node is not an attempt.

### Node attempt

One execution try of a node in one graph instance. It has a UUIDv7 ID and immutable terminal record; a retry creates another attempt.

### Node ID

`<graph_id>#<node_name>`, for example `acme/task/triage-issue/v1#classify`.

### Node context

The closed runtime capability supplied to one node attempt. It exposes cooperative cancellation, a recorded attempt time, replay-stable bounded randomness, and only the tool/model/artifact invokers permitted for that node; it is not workflow data and has no ambient configuration or secret lookup.

### Normalized resource scope

The canonical, concrete resource path produced by expanding a tool's declared scope template with validated input. Authorization and approval bind this value, not an unnormalized provider URL or display label.

## O

### Omakase defaults

An integrated, opinionated set of defaults chosen to work coherently together. Authors may narrow supported choices through declared configuration but do not assemble the runtime from unrelated defaults.

### Operation

One logical non-pure tool invocation with durable intent, stable UUIDv7 `operation_id`, bound input/effects/scopes/retry policy, zero or more attempts, and one terminal result or unknown status.

### Operation ID

The UUIDv7 identity of an operation. It remains stable across idempotent attempts, reconciliation, process restart, and late adapter responses.

### Orchestrator

A graph category that routes work, calls context/task graphs, and handles their outcomes. It cannot bind tools directly. Its ID contains `/orchestrator/`.

### Outcome

A validated result that controls graph progression. Graph outcomes are `succeeded`, `empty`, `failed`, `partially_completed`, or `outcome_unknown`; tool outcomes are separately `ok`, `empty`, `partial`, `failed`, or `unknown`.

### Outcome unknown

A graph/run result used when Wayfoundry cannot prove whether an external effect occurred or what its result was. It is not equivalent to failure and is never automatically retried.

## P

### Partial / partially completed

A tool is `partial` when it produced usable output or known effects and also a failure. A graph/run is `partially_completed` when at least one promised result/effect completed and another did not. Both preserve completed evidence.

### Policy

Versioned rules that authorize principals, tools, effects, scopes, environments, approval requirements, and limits. Configuration may narrow compiled capability, never widen it.

### Privacy-Enhanced Mail (PEM)

The text encoding used for configured certificate-authority certificates. A certificate secret reference may resolve to PEM blocks; malformed or empty certificate data fails startup.

### Principal

An authenticated user, service, or workload identity on whose behalf a run, approval decision, or operation is performed. Display names are not principal IDs.

### Projection

A reproducible materialized view made by applying canonical events in sequence to a known initial state. Current database rows are projections when event history is authoritative.

### Prompt template

A `prompt_<node>.md.tmpl` file using Wayfoundry's restricted, statically checked template language. Its normalized digest is part of the definition.

### Pure

An operation with no external observation, mutable dependency, or observable effect. A function is not pure merely because it does not write data.

## R

### Read effect

An external observation that does not change the observed system. It may still expose sensitive data, fail, vary over time, and consume budgets.

### Ready work

Durable scheduler work whose predecessors and checkpoint commit are complete and whose deterministic scheduling key is known. It is not necessarily running.

### Reconciliation

A read-only, declared procedure that asks an external system for evidence about an in-doubt operation and returns `completed`, `absent` (strongly consistent targets only), `pending` (bounded re-probe while settling), or `unknown`. It does not invent success and consumes budgets.

### Recovery

The L2 process that verifies pins and checkpoints, replays events, classifies in-doubt work, reconstructs ready work, and resumes compatible nonterminal runs after restart.

### Redaction

Removal or omission of sensitive fields before persistence or transport, accompanied by structured metadata describing which fields and why. Redaction after unsafe storage is not compliant.

### Resource scope

A normalized hierarchical identifier for the external resources a tool may observe or affect, such as `github:repository/acme/widgets/issues`. Its namespace and path-segment comparison have one specified canonical encoding.

### Request for Comments (RFC)

A numbered standards publication. Wayfoundry cites RFC 8785 for canonical JSON and RFC 3986 for URI unreserved characters.

### Resume

Continuation of a suspended, compatible L2 run from verified durable knowledge. Resume is not replay from initial input and does not reset deadlines or budgets.

### Retry

A subsequent bounded attempt after a classified retryable outcome. Database transaction retry and external-effect retry are distinct; the former must not rerun a handler or adapter.

### Route

A validated statically resolved key returned by a deterministic `flow.Router` in any graph category to select a declared outgoing edge or its required `Default` edge. Arbitrary model text is not a route.

### Run

One accepted Wayfoundry execution of a harness workflow request, with UUIDv7 identity, exact build/definition/configuration pins, finite budgets, event sequence, graph instances, process-lifetime attempts, and terminal status.

### Run ID

The UUIDv7 identity of a run. It is never reused and does not encode definition identity.

## S

### Secure Hash Algorithm 256-bit (SHA-256)

The cryptographic digest used for immutable content and semantic identities. A digest detects a byte mismatch; by itself it does not authorize access or prove who created the content.

### Server Name Indication (SNI)

The TLS extension that names the host whose certificate the client expects. Remote storage uses the configured host as SNI and verifies the certificate against that host.

### Schedule key

The structural, deterministic ordering key for a node attempt or ready-work item. It is made from graph call frames, topology position, nested parallel or loop coordinates, and the node-attempt number. UUIDs and timestamps are not ordering inputs.

### Scheduler snapshot

The closed checkpoint section that records the run deadline, continuation-relevant node attempts and unconsumed results, and exact ready work. It is verified recovery data, not a serialized goroutine or an alternative event history.

### Software development kit (SDK)

A provider's client library. Provider SDK types and direct calls stay inside trusted tool adapters and do not cross graph, tool, or contract boundaries.

### SQL and SQLite

Structured Query Language (SQL) is the language used by relational databases. SQLite is the embedded relational database selected for Wayfoundry's integrated local L2 adapter.

### Source map

Generated data connecting definition IDs to repository-relative source ranges and file digests. Visualization and diagnostics use it rather than guessing paths.

### State

The typed, schema-validated, canonical value carried between nodes of one graph instance. A committed state is logically immutable and isolated from parallel branches. Child state, checkpoints, messages, candidates, and retry data remain private to that graph instance and never cross its typed input/output boundary.

### Store owner epoch

A monotonically increasing L2 ownership generation. Worker commits include it so callbacks from a prior runtime process cannot mutate the newly owned store.

### Suspended

A nonterminal run status indicating that durable work exists but the runtime cannot currently schedule it, for example during restart recovery or because pinned code is unavailable.

## T

### Target / Target profile

A reusable, statically compiled declaration under `app/targets/<name>/target.go` (`tool.DefineTarget(...)`) describing an external system's consistency model (`strong` or `eventual` with settle window and max probes) and idempotency-key capability (including retention window). Tools reference a shared target via `tool.Target(...)` and may override individual capabilities per endpoint.

### Target ID

The stable path-derived definition ID `<application_id>/target/<name>`, where `<name>` becomes lower kebab; for example `app/targets/acme_ledger/target.go` becomes `acme/target/acme-ledger`.

### Task

A graph category for one bounded unit of work. It may call context graphs and explicitly declared tools, but in 0.1 it cannot call another task directly. Its ID contains `/task/`.

### Tool

A statically declared, typed adapter boundary classified as `pure`, `read`, `write`, `communicate`, or `destroy`, with input/output contracts, resource scopes, authorization, retry policy, and structured outcome.

### Tool ID

The stable path-derived definition ID `<application_id>/tool/<namespace>/<name>/v<major>`. Each lower-snake namespace/name source segment becomes lower kebab; for example `app/tools/github/create_issue/v1` becomes `acme/tool/github/create-issue/v1`.

### Tool outcome

The typed result of one logical tool operation. Its status is exactly `ok`, `empty`, `partial`, `failed`, or `unknown`, and it includes the evidence required by that status.

### Transport Layer Security (TLS)

The protocol that authenticates and encrypts a network connection. Wayfoundry remote storage requires TLS 1.2 or later with certificate-chain and host-name verification; disabling verification is not configurable.

### Topology ordinal

A deterministic number assigned from canonical graph declaration order. The scheduler and edge IDs use it; source completion time does not change it.

## U

### Unicode Transformation Format 8-bit (UTF-8)

The byte encoding required for Wayfoundry source text, canonical JavaScript Object Notation, prompts, schemas, and generated text artifacts.

### Uniform Resource Name (URN)

A Uniform Resource Identifier used as a stable name rather than a retrievable network location. Generated contract schemas use local URNs and resolve them without a network request.

### Coordinated Universal Time (UTC)

The time standard used by canonical Wayfoundry timestamps. Serialized timestamps end in `Z`; local offsets and non-canonical fractional trailing zeroes are rejected.

### Uniform Resource Identifier (URI)

A standardized resource identifier. Public contracts use canonical wrapper types for allowed URIs; artifact references do not expose storage-adapter locators or credentials.

### Uniform Resource Locator (URL)

A URI that locates a resource, commonly an `https` address. Wayfoundry does not accept signed storage URLs, credentials inside URLs, or arbitrary target URLs where a typed resource identity or configured endpoint is required.

### Universally Unique Identifier (UUID)

A 128-bit identifier format. Wayfoundry runtime entities use the time-ordered version 7 form rather than using random identifiers as scheduling or definition identity.

### Universally Unique Identifier version 7 (UUIDv7)

A time-ordered 128-bit identifier format used for run-time entities such as workflows, runs, attempts, events, operations, approvals, and artifacts.

### Unknown

See **Outcome unknown**. `unknown` is the tool-level status; `outcome_unknown` is the graph/run-level status.

## V

### Visualization overlay

A projection that combines static manifest topology with execution events to show where a run is, where it has been, traversed edges, attempts, effects, approvals, and outcomes at a specified sequence.

## W

### Write-ahead log (WAL)

SQLite's journal mode in which committed changes are appended to a separate log before being merged into the main database file. Wayfoundry's integrated L2 adapter requires WAL settings defined by the persistence specification.

### Wayfoundry compiler

The network-free static tool that parses conventional application source, enforces category/contracts/policy/bounds, and generates the registry, schemas, manifest, and source map without executing application handlers.

### Wayfoundry runtime

The scheduler, policy/effect boundary, persistence layer, event producer, and inspection interface that executes only a verified generated registry and pinned manifest. This specification's exact profile identity is `WAYFOUNDRY-RUNTIME 0.1.0-draft`.

### Workflow

The harness-owned logical request given to Wayfoundry. In 0.1, `StartRun` durably creates or binds one workflow and one run together; restart recovery creates further run attempts, not a new workflow or run. Outside that identity meaning, normative text uses **graph** for a definition, **run** for execution, **graph instance** for a nested invocation, and **operation** for one external effect.

### Workflow ID

The UUIDv7 identity of the harness-owned logical request. It may be used as an event correlation ID but remains distinct from the Wayfoundry `run_id`.

### Write effect

An effect that changes an external resource without necessarily communicating to an audience or destroying the resource. It requires approval by default.

## Y

### YAML (YAML Ain't Markup Language)

The human-readable data format used by Wayfoundry's conventional configuration files. Wayfoundry accepts a restricted YAML subset with typed schemas; aliases, custom tags, merge keys, duplicate keys, and implicit type coercion are rejected.
