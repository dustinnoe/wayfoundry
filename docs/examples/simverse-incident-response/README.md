---
title: Autonomous Incident Response Against Simverse
summary: Full-featured Wayfoundry flagship tutorial exercising all 3 graph categories, all 5 tool effect classes, all 3 recovery policies, Parallel/Collection branch checkpointing, bounded loops, workflow and tool approvals, chaos fault injection, multi-provider LLM overlays, and L2/L3 durability against a live Simverse cyber-range.
status: explained
audience: application authors and platform engineers
normative: false
---

# Tutorial 6: Autonomous Incident Response Against Simverse

<div class="wf-prologue" markdown="1">

This flagship tutorial runs a complete, multi-system **Autonomous Incident Response** application (`simops`) against a live [**Simverse**](https://simverse.dev) cyber-range (`scenarios/default.yaml`). It exercises **every major Wayfoundry feature in one coherent system** across five live digital twins — **GitHub**, **Jira**, **Slack**, a **Palo Alto PAN-OS** firewall (`fw01`), and a **Cisco IOS** access switch (`sw01`).

After following this tutorial, you will know:

- How all three graph categories (**Orchestrator**, **ContextGraph**, and **Task**) compose cleanly via typed generated bindings.
- How all five tool effect classes (**Pure**, **Read**, **Write**, **Communicate**, and **Destroy**) enforce least-privilege scopes, previews, fail-closed `destroy` grants (no wildcards), and `self_approval: false` human review.
- How **branch-level checkpointing** works inside `flow.Collection` and `flow.Parallel` with `IndependentEffects()`, settling approved items without re-running or re-prompting siblings.
- How all three side-effect recovery strategies (**`reconcile`**, **`idempotency_key`**, and **`never_auto_retry`**) survive real crashes and live Simverse `/_admin/faults` chaos injection without duplicate mutations.
- How to switch LLM providers (`ollama`, `openai`, `anthropic`, `gemini`), deploy on `L3` PostgreSQL multi-worker leases, and export portable bundles for the [Interactive Run Viewer](../../operate/run-viewer.md).

</div>

!!! info "Explanatory, non-normative"
    This runnable tutorial demonstrates every Wayfoundry feature working together against a live Simverse lab. Every behavior shown here is verified by automated tests in `simops_e2e_test.go` and passes `wayfoundry check --release`.

---

## 1. Feature Coverage & Architecture at a Glance

This application coordinates **5 graphs**, **5 reusable targets**, and **13 governed tools** with zero hand-written `main.go`:

| Wayfoundry Feature | Where It Is Exercised in `simops` |
| --- | --- |
| **All 3 Graph Categories** | `Orchestrator` (`incident-response`), `ContextGraph` (`investigate-incident`), `Task` (`contain-identities`, `contain-network`, `report-and-close`) |
| **All 5 Tool Effect Classes** | `Pure` (`intel/score-risk`), `Read` (5 twin inspectors), `Write` (`paloalto/block-ip`, `cisco/shutdown-port`, `jira/update-issue`), `Communicate` (`slack/post-alert`), `Destroy` (`github/revoke-token`, `github/remove-collaborator`, `slack/revoke-session`) |
| **All Flow Constructs** | `Init`, `Call`/`Reduce`, `Parallel` (read-only 5-way fan-out & 2-way `IndependentEffects()`), `Collection` (`Max(8)` + `IndependentEffects()`), `Router`, workflow `Approve` gate, bounded `Loop` (`MaxVisits(3)`), `Finish` |
| **All 3 Recovery Policies** | `reconcile` (GitHub, Slack session, Palo Alto `fw01`, Cisco `sw01`), `idempotency_key` (Jira comment/transition), `never_auto_retry` via `tool.Unverifiable()` (Slack `#secops` alert) |
| **Reusable Targets & Overrides** | `app/targets/{github,jira,slack,paloalto,cisco}/target.go` shared across tools with per-tool `VerifyWith`, `IdempotencyKey`, and `Unverifiable` overrides |
| **Multi-Stage Approvals & Policy** | Workflow gate (`approve_containment_plan`), concurrent tool approvals in `Collection` and `Parallel`, `self_approval: false`, and exact non-wildcard scopes on `destroy` (`WF-TOOL-010`) |
| **Structured LLM & Multi-Provider** | `model.Structured` + `prompt_assess_incident.md.tmpl` + environment overlays for `ollama` (default), `openai`, `anthropic`, and `gemini` |
| **Determinism & Artifacts** | `ctx.Now`, `ctx.RandomUint64`, `artifact.CommitJSON` (`evidence_dossier`, `compliance_audit_report`), and `artifact.ReadJSON` |
| **Durability & Inspection** | `L2` SQLite WAL default, `L3` PostgreSQL multi-worker overlay (`config/environments/production.yaml`), `wayfoundry export`, and `wayfoundry-ui serve --bundle` |

### Repository Layout

| File / Folder | Who Creates It? | Role |
| --- | --- | --- |
| `go.mod`, `input.json`, `input-monitor.json` | <span class="wf-badge wf-badge--author">Author</span> | Go module and incident payloads (`SEC-102` critical containment vs. `SEC-101` monitor-only). |
| `config/application.yaml`, `models.yaml`, `policies.yaml` | <span class="wf-badge wf-badge--author">Author</span> | `L2` runtime settings, `incident_analyst` model profile, and fail-closed authorization/approval policy across all 5 twins. |
| `config/environments/{development,openai,anthropic,gemini,production}.yaml` | <span class="wf-badge wf-badge--author">Author</span> | Overlays for switching LLM drivers and enabling `L3` PostgreSQL multi-worker durability. |
| `internal/simclient/client.go` | <span class="wf-badge wf-badge--author">Author</span> | Lightweight client for GitHub REST, Jira REST, Slack Web API, Palo Alto PAN-OS XML API, Cisco IOS SSH, and Simverse `/_admin`. |
| `app/targets/{github,jira,slack,paloalto,cisco}/target.go` | <span class="wf-badge wf-badge--author">Author</span> | Reusable `tool.Target` policy declarations for each twin. |
| `app/tools/...` (13 tools) | <span class="wf-badge wf-badge--author">Author</span> | Governed `Pure`, `Read`, `Write`, `Communicate`, and `Destroy` tools with previews, reconciliation, and unit tests. |
| `app/orchestrators/incident_response/v1/` | <span class="wf-badge wf-badge--author">Author</span> | Top-level **Orchestrator** coordinating investigation, routing, workflow approval, identity/network containment, and closure. |
| `app/contexts/investigate_incident/v1/` | <span class="wf-badge wf-badge--author">Author</span> | Strictly read-only **ContextGraph** fanning out across all 5 Simverse twins, scoring IOCs, invoking the LLM, and committing `evidence_dossier`. |
| `app/tasks/{contain_identities,contain_network,report_and_close}/v1/` | <span class="wf-badge wf-badge--author">Author</span> | Three **Task** graphs handling identity revocation (`Collection`), firewall/switch isolation (`Parallel` + convergence `Loop`), and Jira/Slack closure. |
| `internal/wayfoundrygen/` | <span class="wf-badge wf-badge--generated">wayfoundry compile</span> | Compiler-generated manifest, JSON schemas, registry, and typed bindings. |
| `var/wayfoundry/` | <span class="wf-badge wf-badge--runtime">Runtime (L2)</span> | Local SQLite WAL state (`runtime.db`) and content-addressed artifact store (`artifacts/`). |

---

## 2. Orchestrator Flow

Generated directly via `wayfoundry graph --format mermaid simops/orchestrator/incident-response/v1`:

```mermaid
flowchart TD
    subgraph n_simops_orchestrator_incident_response_v1["simops/orchestrator/incident-response/v1 (orchestrator)"]
        n_simops_orchestrator_incident_response_v1__init_incident["init_incident [init]"]
        n_simops_orchestrator_incident_response_v1__stamp_incident_id["stamp_incident_id [deterministic]"]
        n_simops_orchestrator_incident_response_v1__run_investigation["run_investigation [subgraph] -> simops/context/investigate-incident/v1"]
        n_simops_orchestrator_incident_response_v1__route_severity{"route_severity [router]"}
        n_simops_orchestrator_incident_response_v1__approve_containment_plan(["approve_containment_plan [approval]"])
        n_simops_orchestrator_incident_response_v1__mark_monitor_only["mark_monitor_only [deterministic]"]
        n_simops_orchestrator_incident_response_v1__run_identity_containment["run_identity_containment [subgraph] -> simops/task/contain-identities/v1"]
        n_simops_orchestrator_incident_response_v1__run_network_containment["run_network_containment [subgraph] -> simops/task/contain-network/v1"]
        n_simops_orchestrator_incident_response_v1__run_report_and_close["run_report_and_close [subgraph] -> simops/task/report-and-close/v1"]
        n_simops_orchestrator_incident_response_v1__finish_incident(("finish_incident [finish]"))
        n_simops_orchestrator_incident_response_v1__init_incident -->|"succeeded"| n_simops_orchestrator_incident_response_v1__stamp_incident_id
        n_simops_orchestrator_incident_response_v1__stamp_incident_id -->|"succeeded"| n_simops_orchestrator_incident_response_v1__run_investigation
        n_simops_orchestrator_incident_response_v1__run_investigation -->|"succeeded"| n_simops_orchestrator_incident_response_v1__route_severity
        n_simops_orchestrator_incident_response_v1__route_severity -->|"route:full_containment"| n_simops_orchestrator_incident_response_v1__approve_containment_plan
        n_simops_orchestrator_incident_response_v1__route_severity -->|"route:monitor_only"| n_simops_orchestrator_incident_response_v1__mark_monitor_only
        n_simops_orchestrator_incident_response_v1__route_severity -->|"default"| n_simops_orchestrator_incident_response_v1__mark_monitor_only
        n_simops_orchestrator_incident_response_v1__approve_containment_plan -->|"approved"| n_simops_orchestrator_incident_response_v1__run_identity_containment
        n_simops_orchestrator_incident_response_v1__run_identity_containment -->|"succeeded"| n_simops_orchestrator_incident_response_v1__run_network_containment
        n_simops_orchestrator_incident_response_v1__run_network_containment -->|"succeeded"| n_simops_orchestrator_incident_response_v1__run_report_and_close
        n_simops_orchestrator_incident_response_v1__mark_monitor_only -->|"succeeded"| n_simops_orchestrator_incident_response_v1__run_report_and_close
        n_simops_orchestrator_incident_response_v1__run_report_and_close -->|"succeeded"| n_simops_orchestrator_incident_response_v1__finish_incident
    end
```

*Figure: End-to-end orchestration of `simops/orchestrator/incident-response/v1`. Read-only multi-twin triage stays inside `investigate-incident`, high-impact containment is gated by workflow and per-tool approvals, and closure reads the committed evidence dossier before updating Jira and Slack.*

---

## 3. Prerequisites & Simverse Setup

1. **Go 1.26+** and a built Wayfoundry CLI binary (`go -C wayfoundry build -o ../wayfoundry ./cmd/wayfoundry` on Linux/macOS, or `go -C wayfoundry build -o ../wayfoundry.exe ./cmd/wayfoundry` on Windows).
2. **Simverse lab running** (on WSL, Linux, or Docker) with Split-DNS (`*.simverse`), trusted Root CA, WireGuard (`10.10.0.0/16`), and `/_admin` reachable at `http://127.0.0.1:9090`.
3. **Seeded `default-lab` scenario** containing:
   - GitHub `acme/payments-api` with collaborator `svc-ci` and active PATs `tok-ci-001`, `tok-ci-002`.
   - Jira `SEC-101` (Medium — monitor-only path) and `SEC-102` (Critical — active C2 `198.51.100.44` from `sw01 GigabitEthernet1/0/2`, leaked tokens `tok-ci-001` & `tok-ci-002`, Slack user `U00000004`).
   - Slack `#secops` with SIEM alert for `SEC-102` and user `U00000004` (`svc-ci`).
   - Palo Alto `fw01` (`https://fw01.net.simverse`) and Cisco IOS `sw01` (`10.10.0.2:22`, `admin`/`simverse`).
4. **LLM provider (for live CLI runs):** Ollama at `http://127.0.0.1:11434` (default), or set an API key and pass `--environment openai`, `--environment anthropic`, or `--environment gemini`. (The automated Go test suite uses a deterministic in-process `model.Provider` so it runs in ~4 seconds with zero API keys.)

Verify Simverse connectivity before starting:

=== "Bash"

    ```bash
    curl -s http://127.0.0.1:9090/_admin/health
    curl -s https://jira.simverse/rest/api/3/issue/SEC-102
    ```

=== "PowerShell"

    ```powershell
    curl.exe -s http://127.0.0.1:9090/_admin/health
    curl.exe -s https://jira.simverse/rest/api/3/issue/SEC-102
    ```

Take a baseline snapshot in Simverse so you can reset cleanly between runs:

=== "Bash"

    ```bash
    curl -s -X POST http://127.0.0.1:9090/_admin/snapshot \
      -H "Content-Type: application/json" \
      -d '{"name":"baseline"}'
    ```

=== "PowerShell"

    ```powershell
    '{"name":"baseline"}' | curl.exe -s -X POST http://127.0.0.1:9090/_admin/snapshot `
      -H "Content-Type: application/json" `
      --data-binary @-
    ```

---

## 4. Step 1: Compile and Run Release Checks

Compile all 5 graphs, 13 tools, prompt templates, and policies, then verify the release boundary check (`WF-CONVENTION-022`):

=== "Bash"

    ```bash
    ./wayfoundry compile --repo docs/examples/simverse-incident-response
    ./wayfoundry check --repo docs/examples/simverse-incident-response --release
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe compile --repo docs/examples/simverse-incident-response
    .\wayfoundry.exe check --repo docs/examples/simverse-incident-response --release
    ```

`wayfoundry compile` statically verifies that:

- `investigate-incident` (`ContextGraph`) uses **only** `Pure` and `Read` tools.
- Every `destroy` grant and approval rule in `config/policies.yaml` uses **exact non-wildcard scopes** (`WF-TOOL-010`).
- Every graph and tool has a matching `graph_test.go` / `tool_test.go` (`--release`).

---

## 5. Step 2: Run the Full-Containment Path (`SEC-102`)

Start an incident response run against `SEC-102` as the `operator` principal:

=== "Bash"

    ```bash
    ./wayfoundry run simops/orchestrator/incident-response/v1 \
      --repo docs/examples/simverse-incident-response \
      --input input.json \
      --wait
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe run simops/orchestrator/incident-response/v1 `
      --repo docs/examples/simverse-incident-response `
      --input input.json `
      --wait
    ```

Watch the multi-stage durable execution unfold:

1. **Deterministic stamping (`stamp_incident_id`):** Records wall-clock time via `ctx.Now` and an incident sequence ID via `ctx.RandomUint64`.
2. **5-way parallel live investigation (`investigate-incident`):** Simultaneously queries Jira (`SEC-102`), GitHub (`acme`), Slack (`#secops`), Palo Alto `fw01` (PAN-OS XML), and Cisco `sw01` (SSH `show ip interface brief`), runs `intel/score-risk`, calls the LLM (`incident_analyst`), and commits `evidence_dossier`.
3. **Workflow Approval Gate (`approve_containment_plan`):** Because severity is `critical`, `route_severity` pauses the run in `waiting_approval` with a full `ContainmentPlanPreview`.

Inspect pending approvals and approve as an independent `approver` principal:

=== "Bash"

    ```bash
    ./wayfoundry approvals list --repo docs/examples/simverse-incident-response
    ./wayfoundry approvals show <APPROVAL_ID> --repo docs/examples/simverse-incident-response

    ./wayfoundry approvals approve <APPROVAL_ID> \
      --repo docs/examples/simverse-incident-response \
      --principal bob-ic \
      --principal-class approver \
      --reason "Authorized SEC-102 containment" \
      --resume
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe approvals list --repo docs/examples/simverse-incident-response
    .\wayfoundry.exe approvals show <APPROVAL_ID> --repo docs/examples/simverse-incident-response

    .\wayfoundry.exe approvals approve <APPROVAL_ID> `
      --repo docs/examples/simverse-incident-response `
      --principal bob-ic `
      --principal-class approver `
      --reason "Authorized SEC-102 containment" `
      --resume
    ```

---

## 6. Step 3: Observe Branch-Level Checkpointing in `Collection` & `Parallel`

After approving the workflow gate, the run enters two concurrent containment phases:

1. **`contain-identities` (`flow.Collection` with `IndependentEffects()`):**
   - Pauses with **two concurrent pending `destroy` approvals** — one for `github:token/tok-ci-001` and one for `github:token/tok-ci-002`.
   - Attempting to approve as `operator` (`alice-soc`) fails closed (`APPROVAL_UNAUTHORIZED` / `SELF_APPROVAL_DENIED`).
   - Approving `tok-ci-001` with `--resume` executes and **checkpoints that item immediately**; the run remains in `waiting_approval` with only `tok-ci-002` left pending.
   - Next come sequential approvals for `github/remove-collaborator` (`acme/payments-api/svc-ci`) and `slack/revoke-session` (`U00000004`).
2. **`contain-network` (`flow.Parallel` with `IndependentEffects()` + Convergence `Loop`):**
   - Pauses with **two concurrent pending `write` approvals** — `paloalto/block-ip` (`fw01`) and `cisco/shutdown-port` (`sw01 GigabitEthernet1/0/2`).
   - Approving one branch checkpoints it while the sibling stays pending.
   - Once both complete, the bounded `Loop("verify_convergence").MaxVisits(3)` re-reads `fw01` and `sw01` until the deny rule and `administratively down` state are verified.
3. **`report-and-close`:**
   - Reads the committed `evidence_dossier` via `artifact.ReadJSON`, transitions Jira `SEC-102` to `Done` (`IdempotencyKey`), posts the closure summary to `#secops` (`Unverifiable` / `never_auto_retry`), and commits `compliance_audit_report`.

Cross-verify the live Simverse audit log:

=== "Bash"

    ```bash
    curl -s "http://127.0.0.1:9090/_admin/audit?limit=100"
    ```

=== "PowerShell"

    ```powershell
    curl.exe -s "http://127.0.0.1:9090/_admin/audit?limit=100"
    ```

---

## 7. Step 4: Run the Low-Severity Path (`SEC-101`)

Test the `monitor_only` router branch with `input-monitor.json`:

=== "Bash"

    ```bash
    ./wayfoundry run simops/orchestrator/incident-response/v1 \
      --repo docs/examples/simverse-incident-response \
      --input input-monitor.json \
      --wait
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe run simops/orchestrator/incident-response/v1 `
      --repo docs/examples/simverse-incident-response `
      --input input-monitor.json `
      --wait
    ```

Because `SEC-101` is `Medium` with no active C2 or leaked tokens, `route_severity` routes straight to `mark_monitor_only`, transitions `SEC-101` to `In Review`, posts an update to `#secops`, and completes in one shot with **zero** containment approvals while leaving GitHub, `fw01`, and `sw01` untouched.

---

## 8. Step 5: Export a Portable Run Bundle & Inspect in `wayfoundry-ui`

Export any finished or paused run into a portable archive and explore every node, branch checkpoint, approval binding, and artifact visually:

=== "Bash"

    ```bash
    ./wayfoundry export <RUN_ID> \
      --repo docs/examples/simverse-incident-response \
      --out simops-sec102-bundle.zip

    go -C wayfoundry-ui run ./cmd/wayfoundry-ui serve --bundle ../simops-sec102-bundle.zip
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe export <RUN_ID> `
      --repo docs/examples/simverse-incident-response `
      --out simops-sec102-bundle.zip

    go -C wayfoundry-ui run ./cmd/wayfoundry-ui serve --bundle ..\simops-sec102-bundle.zip
    ```

---

## 9. Step 6: Chaos Testing, Multi-Provider Overlays, and `L3` Production

### Automated Live E2E & Chaos Test Suite

`simops_e2e_test.go` automatically snapshots Simverse before each live test, rolls back on cleanup, and verifies:

1. **Offline overlay checks (`TestSimops_ConfigEnvironmentsAndRegistry`):** Loads `development`, `openai`, `anthropic`, and `gemini` environments cleanly.
2. **Full `SEC-102` containment + branch checkpointing + bundle export (`TestSimops_Live_FullContainmentSEC102_MultiStageApprovalsAndBranchCheckpointing`):** Verifies all 5 live twins, `self_approval: false`, per-item/per-branch settlement, `/_admin/audit`, and `wayfoundry export`.
3. **Low-severity `SEC-101` path (`TestSimops_Live_MonitorOnlySEC101`).**
4. **Chaos & crash recovery (`TestSimops_Live_ChaosCrashReconcileAndJira429Retry`):**
   - Injects a simulated crash (`after_adapter_before_commit`) immediately after Palo Alto `fw01` commits the block rule, reopens the `L2` SQLite store, calls `ResumeRun`, and proves via `/_admin/audit?twin=fw01` that `Reconcile` confirmed the rule with **zero duplicate PAN-OS commits**.
   - Injects live `HTTP 429` faults on Jira via `POST /_admin/faults` and verifies `jira/update-issue` retries safely with its deterministic `IdempotencyKey`.

Run the full test suite (all 18 unit test packages + live Simverse E2E & chaos suite):

=== "Bash"

    ```bash
    go -C docs/examples/simverse-incident-response test -v -count=1 ./...
    ```

=== "PowerShell"

    ```powershell
    go -C docs/examples/simverse-incident-response test -v -count=1 ./...
    ```

### Switching LLM Providers or Running `L3` Multi-Worker Mode

- **OpenAI / Anthropic / Gemini:** Export `OPENAI_API_KEY`, `ANTHROPIC_API_KEY`, or `GEMINI_API_KEY`, recompile with `--environment`, and run:

=== "Bash"

    ```bash
    ./wayfoundry compile --repo docs/examples/simverse-incident-response --environment openai
    ./wayfoundry run simops/orchestrator/incident-response/v1 \
      --repo docs/examples/simverse-incident-response \
      --environment openai \
      --input input.json --wait
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe compile --repo docs/examples/simverse-incident-response --environment openai
    .\wayfoundry.exe run simops/orchestrator/incident-response/v1 `
      --repo docs/examples/simverse-incident-response `
      --environment openai `
      --input input.json --wait
    ```

- **Distributed `L3` PostgreSQL Multi-Worker (`production`):** Export `WAYFOUNDRY_POSTGRES_DSN` and `OPENAI_API_KEY`, compile for `production`, and start stateless workers (see [Distributed Multi-Worker Execution (L3)](../../operate/distributed-l3.md)):

=== "Bash"

    ```bash
    ./wayfoundry compile --repo docs/examples/simverse-incident-response --environment production
    ./wayfoundry worker --repo docs/examples/simverse-incident-response --environment production
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe compile --repo docs/examples/simverse-incident-response --environment production
    .\wayfoundry.exe worker --repo docs/examples/simverse-incident-response --environment production
    ```

Reset Simverse to your saved snapshot whenever you want a fresh lab state:

=== "Bash"

    ```bash
    curl -s -X POST http://127.0.0.1:9090/_admin/rollback \
      -H "Content-Type: application/json" \
      -d '{"name":"baseline"}'
    ```

=== "PowerShell"

    ```powershell
    '{"name":"baseline"}' | curl.exe -s -X POST http://127.0.0.1:9090/_admin/rollback `
      -H "Content-Type: application/json" `
      --data-binary @-
    ```

---

## 10. Step 7: Single-Executable Web Console (`simops-web`)

You can also compile the entire Wayfoundry application, generated bindings, runtime engine, and an embedded mission-control web UI into **one standalone Go executable** (`simops-web` / `simops-web.exe`):

=== "Bash"

    ```bash
    ./wayfoundry compile --repo docs/examples/simverse-incident-response
    ./wayfoundry check --repo docs/examples/simverse-incident-response --release
    go -C docs/examples/simverse-incident-response build -o simops-web ./cmd/simops-web
    ./docs/examples/simverse-incident-response/simops-web --open
    ```

=== "PowerShell"

    ```powershell
    .\docs\examples\simverse-incident-response\build-web.ps1
    .\docs\examples\simverse-incident-response\simops-web.exe --open
    ```

The console opens at `http://127.0.0.1:8090` and provides:

- **Real-Time Wayfoundry Pipeline:** Live stage progress across all 5 graphs, parallel/collection branch checkpointing, and clickable JSON inspectors for `evidence_dossier` and `compliance_audit_report`.
- **Interactive Approval Inbox:** Approve or deny workflow gates and concurrent tool approvals directly in the browser, including a principal switcher (`bob-ic [approver]` vs. `alice-soc [operator]`) to demonstrate fail-closed `self_approval: false` enforcement live.
- **Live Wire & LLM Inspector:** Real-time Server-Sent Events feed of LLM prompts and structured responses, HTTP/PAN-OS XML calls (with `Idempotency-Key` headers), Cisco IOS SSH commands and CLI output, and Wayfoundry policy/router/checkpoint events.
- **Live 5-Twin Simverse Panel:** Side-by-side real-time state of GitHub, Palo Alto `fw01`, Cisco `sw01`, Slack, and Jira, plus one-click **Reset Simverse** and **Chaos: Jira 429** demo controls.

Pass `--mock-llm` if you want to run the console without Ollama or external API keys.
