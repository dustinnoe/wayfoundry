---
title: Configuration
summary: How application, model, policy, environment, and secret choices enter a Wayfoundry run without changing architectural permissions.
status: validated
audience: application authors, deployers, and operators
normative: false
requirements: ["WF-CONFIG-001", "WF-CONFIG-002", "WF-CONFIG-003", "WF-CONFIG-004", "WF-CONFIG-005", "WF-CONFIG-006", "WF-CONFIG-008", "WF-CONFIG-009", "WF-CONFIG-010", "WF-CONFIG-011", "WF-CONVENTION-007", "WF-CONVENTION-016", "WF-CONVENTION-025", "WF-CONVENTION-026", "WF-CONVENTION-027", "WF-CONVENTION-028", "WF-GENERATOR-002", "WF-GENERATOR-007", "WF-PERSIST-005", "WF-PERSIST-006", "WF-PERSIST-008", "WF-PERSIST-009", "WF-PERSIST-021", "WF-PERSIST-028", "WF-PERSIST-039", "WF-PROFILE-001", "WF-MODEL-002", "WF-SECURITY-004", "WF-AUTHOR-072", "WF-AUTHOR-073", "WF-AUTHOR-074", "WF-FILE-012"]
---

# Configuration

> **Explanatory, non-normative.** If this page and the specification differ, the specification wins.
>
> Wayfoundry is a proposed, unimplemented design. Governing rules: [runtime specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-CONFIG-*`, `WF-MODEL-*`, `WF-SECURITY-*`) and [application conventions](../reference/specification/APPLICATION_CONVENTIONS.md) (`WF-CONVENTION-*`).

## What is it?

Configuration supplies trusted deployment choices to an already defined application: runtime and storage settings, model aliases and providers, adapter locators, policy, limits, and environment-specific values. It does not redefine the graph’s category, contracts, topology, or effects.

The conventional files are:

```text
config/application.yaml
config/models.yaml
config/policies.yaml
config/environments/<environment>.yaml
```

YAML (a recursive name meaning “YAML Ain't Markup Language”) is the human-readable configuration format used by these files. It does not make configuration executable code.

Adapter records use the tool's collision-free semantic path after `app/tools/`. Model-provider records use the exact provider key referenced from `models.yaml`:

```yaml
adapters:
  search/code/v1:
    endpoint: https://search.example.invalid/code
    credential: secret://example/search
    timeout: 30s
model_providers:
  configured_provider:
    endpoint: https://models.example.invalid
    credential: secret://example/models
    timeout: 30s
```

There is no `implementation` selector. The conventional `internal/adapters/search/code/v1` and `internal/modelproviders/configured_provider` packages, together with the locked build, select code. This keeps a deployment value from silently choosing a different executable implementation.

## Why does it exist?

The same compiled application may run in local, test, and production environments with different providers or persistence backends. Keeping those choices outside graph state avoids persisting live clients and secrets, while keeping topology in Go prevents environment values or model output from becoming executable workflow definitions.

### Who supplies configuration?

Application maintainers define safe defaults and named model/policy choices. Deployers provide environment overlays and secret references. The runtime loads and validates the resolved view. Generated `ResolveBindingConfig` checks that the configured adapter keys exactly match the non-pure tools and that provider keys exactly match the used model providers. It then gives trusted bootstrap one key-specific typed factory method per binding. That method passes only the matching immutable endpoint/credential-reference/timeout record to the factory and returns an opaque receipt. Registry assembly checks each receipt against the same build and resolved configuration before accepting work. Graph nodes have no arbitrary configuration getter in 0.1; domain-varying values enter through validated graph input.

### When is it resolved?

Configuration is resolved and validated before affected components are assembled or a run starts. Precedence from highest to lowest is trusted process flags; schema-declared, allowlisted environment variables and resolved secret references; the selected environment file; `application.yaml`; then specification defaults. `--environment <name>` selects the environment first, then `WAYFOUNDRY_ENV`; local commands default to `development`, while a production service supplies one of those selectors explicitly. Model and policy files remain separate typed namespaces. Environment-variable and process-flag mappings are schema-declared `WAYFOUNDRY_` mappings rather than an ambient key-to-variable convention.

A run records the relevant configuration digest for inspection and recovery compatibility. Changing a live configuration file does not silently rewrite the meaning of an already persisted run.

### How do I choose storage?

Storage follows the durability profile. With process-local `L1`, omit `storage`. Wayfoundry selects a built-in in-memory metadata backend and a built-in in-memory artifact backend. Neither accepts a path, endpoint, or secret, and process exit loses the runs, events, approvals, checkpoints, artifact metadata, and artifact bytes they hold. Supplying or inheriting a `storage` field while the effective profile is L1 is a configuration error.

With restart-recoverable `L2`, local work uses the integrated pair. These fields say exactly where Wayfoundry keeps its SQLite database and artifact files:

```yaml
storage:
  metadata:
    kind: sqlite
    path: var/wayfoundry/runtime.db
  artifacts:
    kind: filesystem
    root: var/wayfoundry/artifacts
```

Those are also the resolved L2 values when `storage` is omitted. Defaults are applied only after the base configuration and environment overlay have merged and the complete result has validated. Both paths stay below the repository root. Wayfoundry creates missing private directories, rejects path escapes and symlink escapes, and marks the artifact root so another application cannot silently reuse it.

The integrated metadata adapter opens SQLite in write-ahead logging (WAL) mode with foreign-key checks enabled, full synchronous durability, and a busy timeout no longer than five seconds. Failure to apply or verify those settings stops startup. One short SQLite transaction owns each logical metadata commit: status and counters, event-sequence allocation, event rows, checkpoint metadata, and ready-work changes succeed together or roll back together. No user handler or network call runs inside that transaction. A successor becomes claimable only after the predecessor result, traversed edge, counters, required checkpoint, and new ready work commit atomically.

Artifact bytes use a separate staged protocol because they do not fit inside the SQLite transaction. Wayfoundry verifies and makes immutable bytes durable first, then one metadata transaction publishes the artifact record and its single event. A node can receive the reference only after that publication succeeds.

Production uses PostgreSQL metadata together with Amazon Simple Storage Service (S3)-compatible object storage. The configuration names host, port, database or bucket, prefix, region, and addressing style as separate fields. It never accepts a database connection string, signed object Uniform Resource Locator (URL), embedded password, or ambient cloud credential chain. Passwords, access keys, optional session tokens, certificate authorities, and customer-provided encryption keys appear only as `secret://` references.

Tool-adapter and model-provider endpoints follow the same fail-closed idea: they must be absolute Hypertext Transfer Protocol Secure (HTTPS) addresses. A normal path is allowed, but user information, queries, fragments, raw Internet Protocol version 6 (IPv6) literals, plain Hypertext Transfer Protocol (HTTP), and relative addresses are not. Credentials belong only in the adjacent secret-reference field. An environment overlay may replace a complete canonical adapter or model-provider record; omitted optional fields are removed rather than inherited from the base record.

Remote transport always verifies Transport Layer Security (TLS) certificates and the configured host name. Object writes explicitly request server-side encryption. An L2 runtime opens the selected metadata-store/artifact-store pair, probes it, assembles the generated registry, verifies the store, and runs recovery before it accepts work. An L1 runtime constructs only its in-memory pair, resolves no storage secret, probes no locator, and performs no restart recovery. A custom storage plugin is not part of Wayfoundry 0.1.

The process-local durability profile, `L1`, is intentionally temporary. Outside the `test` environment, starting an L1 process requires the literal `--acknowledge-l1-data-loss` flag. It has no environment-variable or YAML alias, so a deployment cannot acknowledge data loss accidentally through ambient configuration. The flag acknowledges loss; it does not enable a configured persistent store.

### Where do values belong?

| Value | Home |
| --- | --- |
| Runtime specification, durability, and limits | `application.yaml` or its environment overlay. |
| L2 storage pair | Optional `storage` in `application.yaml` or a complete replacement in its environment overlay; L1 omits it. |
| Model aliases, provider references, model parameters | `models.yaml` and trusted provider setup. |
| Effect, scope, principal, and approval policy | `policies.yaml`. |
| Development/test/production differences | `config/environments/<environment>.yaml`. |
| Credentials, tokens, private keys | An approved secret provider referenced by configuration, not normal YAML, prompts, state, or events. |
| Graph topology and tool effects | Authored Go declarations, not configuration. |
| Per-run public data | Validated graph input. |
| Trusted caller identity and deadline | Execution context established at the application boundary. |

### How should authors use it?

1. Give models semantic aliases such as `classifier` or `planner` so graph code names a role rather than hard-coding a provider model string.
2. Keep the base configuration usable for local checks, then place genuine environment differences in the named overlay.
3. Reference secrets by approved handles and let the runtime resolve them only where needed.
4. Validate the fully resolved configuration before graph/tool assembly.
5. Inspect the effective, redacted view and its canonical digest before diagnosing surprising behavior.
6. Treat policy as narrowing authority. An overlay cannot turn a Context Graph into a writer, let an Orchestrator call domain tools, or relabel a tool’s effect.
7. Assess resume compatibility when changing a value that affects interpretation, routing, a pending approval, or an external operation.

Avoid copying the same model parameters into every graph. Avoid reading environment variables directly from node or core code; direct reads are hidden dependencies and make reconstruction harder.

## What do I write or configure?

Write the application identity/profile and runtime settings in `config/application.yaml`, model profiles in `config/models.yaml`, policy in `config/policies.yaml`, and genuine environment differences in the optional environment file. Key each non-pure tool adapter by its exact `<namespace>/<name>/v<major>` path suffix and each model provider by the exact key used in `models.yaml`; do not add an implementation name. For L1, omit `storage`. For L2, omit it to use the integrated local pair or provide one complete local or production pair; an L2 storage overlay replaces both halves together. Use approved secret references and only schema-declared process-flag or environment-variable mappings. Graph declarations can narrow limits and name dependencies; they do not read ambient environment variables.

## What does Wayfoundry guarantee?

The loader uses fixed precedence, rejects unknown or ambiguous YAML, validates the merged value before applying profile-dependent defaults, redacts secret references from ordinary views, and stores a canonical configuration digest with builds/runs. L1 always receives only the in-memory pair; L2 receives only the integrated local or production pair. Generated binding factories preserve the exact configured-key-to-typed-value association, and registry assembly rejects a receipt from another key, build, or configuration. An active L2 run stays pinned to its resolved configuration for compatible resume.

## What can fail?

Unknown keys, duplicate keys, aliases, custom tags, type coercion, a flattened or unknown adapter key, an unused provider key, an `implementation` selector, plain secret material in sensitive fields, an invalid environment selection, unavailable secret/provider configuration, or policy/config schema mismatch can stop assembly or run acceptance. A missing factory result, swapped binding receipt, or receipt from another build/configuration also stops startup. Storage fails closed for any L1 storage field or override, a mixed L2 local/remote pair, malformed locator, path or symlink escape, unused storage-secret override, invalid certificate, disabled encryption, identity mismatch, failed health probe, or missing remote database/bucket. Changing an overlay to L1 while inheriting explicit base storage also fails the merged-value check. A configuration change can make a persisted run incompatible; it does not silently alter that run.

## Where is it specified?

- [Runtime specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): `WF-CONFIG-*`, `WF-MODEL-*`, `WF-SECURITY-*`, and limit defaults.
- [Application conventions](../reference/specification/APPLICATION_CONVENTIONS.md): application identity/profile fields and YAML restrictions.
- [Persistence and recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md): pinned configuration and resume compatibility.
- [Configuration schemas](../reference/schemas/index.md): the exact allowed fields and value types for every conventional YAML file.

### Terms used here

| Term | Meaning |
| --- | --- |
| Base configuration | The application-level default configuration before an environment overlay. |
| Environment overlay | The named set of deployment-specific changes layered onto the base. |
| Effective configuration | The validated, resolved view used to assemble or start the application. |
| Model alias | An application-facing name that resolves to configured provider/model behavior. |
| Secret reference | A non-secret identifier used to retrieve a credential through a trusted provider. |
| Configuration digest | The canonical Secure Hash Algorithm 256-bit (SHA-256) identity of the resolved, secret-redacted configuration stored with a build and run. |
| Binding receipt | An opaque generated value tying one typed adapter or model provider to its exact canonical configuration key, resolved configuration, and build. |

<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
### Requirement evidence

The prose and examples below are rendered from the authored evidence records. The linked specification remains authoritative.

#### WF-CONFIG-001 — Configuration resolves through one explicit priority order

<span id="explanation-wf-config-001"></span>
**Plain-language explanation.** Configuration resolves through one explicit priority order from trusted process input down to versioned defaults. Model and policy documents remain separate typed namespaces rather than colliding with application settings. This explains [WF-CONFIG-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-001).

<span id="example-wf-config-001"></span>
**Worked example.** A trusted concurrency flag overrides its allowlisted environment value, which overrides development.yaml, application.yaml, and the runtime default. policies.yaml cannot redefine that application key.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/application.yaml), [artifact](../examples/issue-triage/source/config/environments/development.yaml), planned fixture `docs/reference/conformance/cases/config/precedence/process.json` (implementation gate).

#### WF-CONFIG-002 — Environment selection prefers a valid trusted flag

<span id="explanation-wf-config-002"></span>
**Plain-language explanation.** Environment selection prefers a valid trusted flag, then the named variable, then development only for local commands. Production must choose explicitly, and only schema-declared flag and variable mappings exist. This explains [WF-CONFIG-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-002).

<span id="example-wf-config-002"></span>
**Worked example.** --environment staging beats WAYFOUNDRY_ENV=development. A production service with neither value fails startup instead of quietly using the development default or overlay.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/environments/development.yaml), planned fixture `docs/reference/conformance/cases/foundation/environment-selection.json` (implementation gate).

#### WF-CONFIG-003 — Each YAML document is parsed strictly and

<span id="explanation-wf-config-003"></span>
**Plain-language explanation.** Each YAML document is parsed strictly and validated in its own schema before merging, then the merged application validates again before defaults. Typed binding keys come from compiled paths and never select arbitrary implementation code. This explains [WF-CONFIG-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-003).

<span id="example-wf-config-003"></span>
**Worked example.** The golden adapter key search/code/v1 resolves a closed connection record. A YAML anchor, duplicate key, free-form implementation field, or wrong value type fails before assembly.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/application.yaml), [artifact](../reference/schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/config/forbidden-yaml/application.yaml` (implementation gate).

#### WF-CONFIG-004 — Sensitive configuration fields accept only opaque secret

<span id="explanation-wf-config-004"></span>
**Plain-language explanation.** Sensitive configuration fields accept only opaque secret references. Plain passwords, tokens, and keys are rejected before they can enter resolved configuration, diagnostics, or digests. This explains [WF-CONFIG-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-004).

<span id="example-wf-config-004"></span>
**Worked example.** credential: secret://providers/model is accepted during startup, while credential: sk-live-secret fails even when the external service would accept that literal value.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/models.yaml), [artifact](../reference/schemas/models-config.schema.json).

#### WF-CONFIG-005 — The fully resolved configuration is redacted canonically

<span id="explanation-wf-config-005"></span>
**Plain-language explanation.** The fully resolved configuration is redacted, canonically encoded, and hashed. Build and run records keep that digest so later execution can prove which behavior-affecting settings were selected. This explains [WF-CONFIG-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-005).

<span id="example-wf-config-005"></span>
**Worked example.** The golden manifest and run pin one configuration digest. Changing a model binding changes the digest, while resolved secret bytes never enter its projection.

<span id="evidence-vector-wf-config-005-2"></span>
**Proposed evidence vector.**

```text
accept a run from the manifest's resolved secret-redacted configuration -> build and run records contain the same canonical SHA-256 configuration digest
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [proposed input output](configuration.md#evidence-vector-wf-config-005-2).

#### WF-CONFIG-006 — An active run keeps the resolved configuration

<span id="explanation-wf-config-006"></span>
**Plain-language explanation.** An active run keeps the resolved configuration it started with. Resume uses that exact pin or reports incompatibility; editing deployment files never mutates history in place. This explains [WF-CONFIG-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-006).

<span id="example-wf-config-006"></span>
**Worked example.** Lowering concurrency in development.yaml affects new runs. A suspended run with the old configuration digest resumes only with its pinned resolved configuration.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../examples/issue-triage/source/config/environments/development.yaml).

#### WF-CONFIG-007 — Configuration can disable or tighten compiled graphs

<span id="explanation-wf-config-007"></span>
**Plain-language explanation.** Configuration can disable or tighten compiled graphs, tools, effects, scopes, models, approvals, and limits. It cannot grant a capability absent from the manifest. This explains [WF-CONFIG-007](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-007).

<span id="example-wf-config-007"></span>
**Worked example.** An environment overlay may lower issue-triage concurrency, and policy may deny create-issue. Neither can add communicate to a read-only tool or authorize an undeclared model profile.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/source/config/policies.yaml), planned fixture `docs/reference/conformance/cases/config/precedence/process.json` (implementation gate).

#### WF-CONFIG-008 — Storage choices are closed by durability L1

<span id="explanation-wf-config-008"></span>
**Plain-language explanation.** Storage choices are closed by durability. L1 has an unconfigurable in-memory pair; L2 uses its integrated local pair when omitted or one complete supported local or production pair, never cross-paired plugins. This explains [WF-CONFIG-008](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-008).

<span id="example-wf-config-008"></span>
**Worked example.** L2 without storage resolves SQLite plus filesystem under var/wayfoundry. L1 with any storage field and PostgreSQL paired with filesystem both fail.

**Concrete evidence.** [artifact](../reference/schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/foundation/storage-pair-selection.json` (implementation gate).

#### WF-CONFIG-009 — Production storage uses closed typed fields instead

<span id="explanation-wf-config-009"></span>
**Plain-language explanation.** Production storage uses closed typed fields instead of connection URIs. TLS, encryption, host, credentials, object prefix, and addressing rules remain individually validated, and object access stays below a nonempty prefix. This explains [WF-CONFIG-009](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-009).

<span id="example-wf-config-009"></span>
**Worked example.** A PostgreSQL record separates host, port, database, username, and secret reference. A signed object URL or bucket-root prefix is rejected.

**Concrete evidence.** [artifact](../reference/schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/foundation/storage-locator-fields.json` (implementation gate).

#### WF-CONFIG-010 — Startup completely resolves configuration before constructing profile-specific

<span id="explanation-wf-config-010"></span>
**Plain-language explanation.** Startup completely resolves configuration before constructing profile-specific stores and typed clients. It verifies only the checks appropriate to L1 or L2, binds every client to its exact build configuration, and exposes none of those internals to graphs. This explains [WF-CONFIG-010](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-010).

<span id="example-wf-config-010"></span>
**Worked example.** L1 builds only process-lifetime memory stores without secret or locator probes. L2 verifies its selected durable pair before assembling generated tool and model bindings.

<span id="evidence-vector-wf-config-010-3"></span>
**Proposed evidence vector.**

```text
bootstrap receives an adapter receipt pinned to build B while assembling build A -> startup returns binding_build_mismatch before accepting work
```

**Concrete evidence.** [artifact](../examples/issue-triage/source/cmd/issue-triage/main.go), [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), [proposed input output](configuration.md#evidence-vector-wf-config-010-3).

#### WF-CONFIG-011 — Adapter endpoints are absolute Hypertext Transfer Protocol

<span id="explanation-wf-config-011"></span>
**Plain-language explanation.** Adapter endpoints are absolute Hypertext Transfer Protocol Secure (HTTPS) addresses with a validated Domain Name System (DNS) or Internet Protocol version 4 (IPv4) host, optional valid port, and path. Credentials live only in the adjacent secret reference and cannot hide in Uniform Resource Locators (URLs) or ambient provider discovery. This explains [WF-CONFIG-011](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-011).

<span id="example-wf-config-011"></span>
**Worked example.** https://api.example.test/v1 plus credential: secret://issue/token is valid. HTTP, user information, query tokens, fragments, raw IPv6, whitespace, and relative paths fail.

**Concrete evidence.** [artifact](../reference/schemas/application-config.schema.json), [artifact](../reference/schemas/models-config.schema.json).

<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
