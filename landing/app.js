(() => {
  "use strict";

  const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  /* =========================================================================
     1. INTERACTIVE MOUSE-REACTIVE BACKGROUND FIELD
     ========================================================================= */
  class BackgroundField {
    constructor(canvas) {
      this.canvas = canvas;
      this.ctx = canvas.getContext("2d");
      this.dpr = Math.min(window.devicePixelRatio || 1, 2);
      this.width = 0;
      this.height = 0;
      this.nodes = [];
      this.ripples = [];
      this.mouse = { x: -9999, y: -9999, active: false };
      this.rafId = null;

      this.resize();
      this.initNodes();
      this.bindEvents();
      if (!reducedMotion) {
        this.loop();
      } else {
        this.draw(0);
      }
    }

    resize() {
      this.width = window.innerWidth;
      this.height = window.innerHeight;
      this.canvas.width = Math.floor(this.width * this.dpr);
      this.canvas.height = Math.floor(this.height * this.dpr);
      this.ctx.setTransform(this.dpr, 0, 0, this.dpr, 0, 0);
    }

    initNodes() {
      const count = Math.min(72, Math.max(28, Math.floor((this.width * this.height) / 22000)));
      this.nodes = [];
      for (let i = 0; i < count; i++) {
        const x = Math.random() * this.width;
        const y = Math.random() * this.height;
        this.nodes.push({
          x,
          y,
          vx: (Math.random() - 0.5) * 0.28,
          vy: (Math.random() - 0.5) * 0.28,
          radius: 1.4 + Math.random() * 1.5,
          kind: i % 9 === 0 ? "amber" : i % 3 === 0 ? "sky" : "teal",
          phase: Math.random() * Math.PI * 2
        });
      }
    }

    bindEvents() {
      window.addEventListener("resize", () => {
        this.resize();
        this.initNodes();
        if (reducedMotion) this.draw(0);
      });

      window.addEventListener("pointermove", (e) => {
        this.mouse.x = e.clientX;
        this.mouse.y = e.clientY;
        this.mouse.active = true;
      }, { passive: true });

      window.addEventListener("pointerleave", () => {
        this.mouse.active = false;
      });

      window.addEventListener("pointerdown", (e) => {
        if (reducedMotion) return;
        // Subtle checkpoint ripple on click
        this.ripples.push({
          x: e.clientX,
          y: e.clientY,
          r: 6,
          maxR: 170,
          alpha: 0.42
        });
      }, { passive: true });

      document.addEventListener("visibilitychange", () => {
        if (document.hidden && this.rafId) {
          cancelAnimationFrame(this.rafId);
          this.rafId = null;
        } else if (!document.hidden && !reducedMotion && !this.rafId) {
          this.loop();
        }
      });
    }

    loop = (t = 0) => {
      this.update();
      this.draw(t);
      this.rafId = requestAnimationFrame(this.loop);
    };

    update() {
      const m = this.mouse;
      for (const n of this.nodes) {
        n.x += n.vx;
        n.y += n.vy;

        if (n.x < -20) n.x = this.width + 20;
        if (n.x > this.width + 20) n.x = -20;
        if (n.y < -20) n.y = this.height + 20;
        if (n.y > this.height + 20) n.y = -20;

        if (m.active) {
          const dx = m.x - n.x;
          const dy = m.y - n.y;
          const dist = Math.hypot(dx, dy);
          if (dist > 12 && dist < 210) {
            // Gentle orbital pull toward mouse field
            const force = (1 - dist / 210) * 0.018;
            n.vx += (dx / dist) * force;
            n.vy += (dy / dist) * force;
          }
        }

        // Damping back to calm drift
        const speed = Math.hypot(n.vx, n.vy);
        if (speed > 0.65) {
          n.vx *= 0.96;
          n.vy *= 0.96;
        }
      }

      for (let i = this.ripples.length - 1; i >= 0; i--) {
        const rp = this.ripples[i];
        rp.r += 3.6;
        rp.alpha *= 0.94;
        if (rp.r >= rp.maxR || rp.alpha < 0.015) {
          this.ripples.splice(i, 1);
        }
      }
    }

    draw(t) {
      const ctx = this.ctx;
      const { width, height, mouse } = this;
      ctx.clearRect(0, 0, width, height);

      // 1. Subtle interactive blueprint dot lattice illuminated near cursor
      const step = 42;
      if (mouse.active) {
        const grad = ctx.createRadialGradient(mouse.x, mouse.y, 0, mouse.x, mouse.y, 290);
        grad.addColorStop(0, "rgba(45, 212, 191, 0.11)");
        grad.addColorStop(0.45, "rgba(56, 189, 248, 0.05)");
        grad.addColorStop(1, "rgba(5, 9, 17, 0)");
        ctx.fillStyle = grad;
        ctx.fillRect(0, 0, width, height);

        const startX = Math.max(0, Math.floor((mouse.x - 240) / step) * step);
        const endX = Math.min(width, Math.ceil((mouse.x + 240) / step) * step);
        const startY = Math.max(0, Math.floor((mouse.y - 240) / step) * step);
        const endY = Math.min(height, Math.ceil((mouse.y + 240) / step) * step);

        for (let gx = startX; gx <= endX; gx += step) {
          for (let gy = startY; gy <= endY; gy += step) {
            const d = Math.hypot(gx - mouse.x, gy - mouse.y);
            if (d < 230) {
              const intensity = 1 - d / 230;
              ctx.fillStyle = `rgba(94, 234, 212, ${(intensity * 0.32).toFixed(3)})`;
              ctx.fillRect(gx - 1, gy - 1, 2, 2);
            }
          }
        }
      }

      // 2. Constellation edges between nearby nodes
      const maxLinkDist = 148;
      for (let i = 0; i < this.nodes.length; i++) {
        const a = this.nodes[i];
        for (let j = i + 1; j < this.nodes.length; j++) {
          const b = this.nodes[j];
          const d = Math.hypot(a.x - b.x, a.y - b.y);
          if (d < maxLinkDist) {
            let alpha = (1 - d / maxLinkDist) * 0.16;
            if (mouse.active) {
              const midDist = Math.hypot((a.x + b.x) * 0.5 - mouse.x, (a.y + b.y) * 0.5 - mouse.y);
              if (midDist < 220) {
                alpha += (1 - midDist / 220) * 0.24;
              }
            }
            ctx.beginPath();
            ctx.moveTo(a.x, a.y);
            ctx.lineTo(b.x, b.y);
            ctx.strokeStyle = `rgba(56, 189, 248, ${alpha.toFixed(3)})`;
            ctx.lineWidth = 1;
            ctx.stroke();
          }
        }

        // Direct cursor tether lines
        if (mouse.active) {
          const dm = Math.hypot(a.x - mouse.x, a.y - mouse.y);
          if (dm < 175) {
            const alpha = (1 - dm / 175) * 0.36;
            ctx.beginPath();
            ctx.moveTo(a.x, a.y);
            ctx.lineTo(mouse.x, mouse.y);
            ctx.strokeStyle = `rgba(45, 212, 191, ${alpha.toFixed(3)})`;
            ctx.lineWidth = 1.1;
            ctx.stroke();
          }
        }
      }

      // 3. Draw nodes
      for (const n of this.nodes) {
        const pulse = 0.72 + 0.28 * Math.sin(t * 0.002 + n.phase);
        let boost = 0;
        if (mouse.active) {
          const dm = Math.hypot(n.x - mouse.x, n.y - mouse.y);
          if (dm < 200) boost = (1 - dm / 200) * 0.6;
        }
        const color =
          n.kind === "amber"
            ? `rgba(251, 191, 36, ${Math.min(0.95, 0.35 * pulse + boost)})`
            : n.kind === "sky"
              ? `rgba(56, 189, 248, ${Math.min(0.95, 0.36 * pulse + boost)})`
              : `rgba(94, 234, 212, ${Math.min(0.95, 0.4 * pulse + boost)})`;

        ctx.beginPath();
        ctx.arc(n.x, n.y, n.radius + boost * 1.4, 0, Math.PI * 2);
        ctx.fillStyle = color;
        ctx.fill();
      }

      // 4. Click checkpoint ripples
      for (const rp of this.ripples) {
        ctx.beginPath();
        ctx.arc(rp.x, rp.y, rp.r, 0, Math.PI * 2);
        ctx.strokeStyle = `rgba(45, 212, 191, ${rp.alpha.toFixed(3)})`;
        ctx.lineWidth = 1.5;
        ctx.stroke();
      }
    }
  }

  /* =========================================================================
     2. CARD MOUSE SPOTLIGHT TRACKING
     ========================================================================= */
  function initSpotlights() {
    document.querySelectorAll(".spotlight-card").forEach((card) => {
      card.addEventListener("pointermove", (e) => {
        const rect = card.getBoundingClientRect();
        card.style.setProperty("--mx", `${e.clientX - rect.left}px`);
        card.style.setProperty("--my", `${e.clientY - rect.top}px`);
      }, { passive: true });
    });
  }

  /* =========================================================================
     3. INTERACTIVE GRAPH EXECUTION STUDIO
     ========================================================================= */
  const SCENARIOS = {
    triage: {
      id: "triage",
      name: "acme/orchestrator/issue-triage/v1",
      digest: "sha256:9f4c…e81a",
      sourceFile: "app/orchestrators/issue_triage/v1/graph.go",
      sourceLines: [
        `package issuetriage`,
        ``,
        `var Graph = flow.Orchestrator[Input, State, Output](`,
        `  flow.Init(ReceiveIssue),`,
        `  flow.Edges(`,
        `    flow.StartAt(flow.Call(GatherEvidence, evidencesearch.V1).Reduce(MergeEvidence)),`,
        `    flow.Edge(GatherEvidence, flow.Router(DecideResolution)),`,
        `    flow.Edge(DecideResolution, flow.Call(ResolveIssue, resolveissue.V1)).Route("create_issue"),`,
        `    flow.Edge(DecideResolution, SkipResolution).Default(),`,
        `    flow.Edge(ResolveIssue, CommitSummary),`,
        `    flow.Edge(SkipResolution, CommitSummary),`,
        `    flow.Edge(CommitSummary, flow.Finish(Summarize)),`,
        `  ),`,
        `)`
      ],
      lanes: [
        { x: 178, y: 22, w: 308, h: 204, label: "Context Graph · evidence-search/v1 (flow.Parallel)", cls: "lane-context" },
        { x: 496, y: 248, w: 166, h: 114, label: "Task Graph · resolve-issue/v1", cls: "lane-task" }
      ],
      nodes: [
        {
          id: "receive_issue",
          label: "receive_issue",
          sub: "Init State",
          kind: "init",
          effect: "pure",
          graph: "acme/orchestrator/issue-triage/v1",
          scope: "none (pure)",
          x: 24, y: 102, w: 130, h: 62,
          sourceLine: 4,
          durationMs: 420,
          input: { request_id: "req-1042", repository: "acme/wayfoundry", title: "Checkpoint recovery skips duplicate event check" },
          output: { issue_key: "req-1042", normalized_query: "checkpoint recovery replay write" }
        },
        {
          id: "search_code",
          label: "search/code",
          sub: "Parallel Read A",
          kind: "read",
          effect: "read",
          graph: "acme/context/evidence-search/v1",
          scope: "repository:acme/wayfoundry",
          x: 194, y: 54, w: 124, h: 58,
          sourceLine: 6,
          durationMs: 780,
          input: { query: "checkpoint recovery replay", limit: 5 },
          output: { matches: ["runtime/l2/recover.go:142", "runtime/l2/wal.go:88"], elapsed_ms: 48 }
        },
        {
          id: "search_docs",
          label: "search/docs",
          sub: "Parallel Read B",
          kind: "read",
          effect: "read",
          graph: "acme/context/evidence-search/v1",
          scope: "repository:acme/wayfoundry",
          x: 194, y: 148, w: 124, h: 58,
          sourceLine: 6,
          durationMs: 690,
          input: { query: "L2 checkpoint duplicate event", limit: 5 },
          output: { matches: ["PERSISTENCE_AND_RECOVERY.md#L210"], elapsed_ms: 39 }
        },
        {
          id: "rank_evidence",
          label: "rank_evidence",
          sub: "Ollama Structured",
          kind: "model",
          effect: "model",
          graph: "acme/context/evidence-search/v1",
          scope: "profile:evidence_ranker",
          x: 346, y: 102, w: 126, h: 62,
          sourceLine: 6,
          durationMs: 850,
          input: { template: "prompt_rank_evidence.md.tmpl", snippets: 3 },
          output: { confidence: 0.94, actionable: true, tokens: { prompt: 412, completion: 96 } }
        },
        {
          id: "decide_resolution",
          label: "decide_resolution",
          sub: "Deterministic Router",
          kind: "router",
          effect: "pure",
          graph: "acme/orchestrator/issue-triage/v1",
          scope: "none (pure)",
          x: 512, y: 102, w: 134, h: 62,
          sourceLine: 7,
          durationMs: 460,
          input: { confidence: 0.94, evidence_count: 3 },
          output: { route: "create_issue" }
        },
        {
          id: "issues_create",
          label: "issues/create",
          sub: "Human Approval Gate",
          kind: "write",
          effect: "write",
          graph: "acme/task/resolve-issue/v1",
          scope: "issues:acme/wayfoundry",
          x: 512, y: 282, w: 134, h: 64,
          sourceLine: 8,
          durationMs: 700,
          requiresApproval: true,
          input: { repo: "acme/wayfoundry", labels: ["bug", "l2-recovery"], idempotency_key: "req-1042" },
          output: { issue_number: 418, url: "issues/acme/wayfoundry#418", approved_by: "approver:alice" }
        },
        {
          id: "skip_resolution",
          label: "skip_resolution",
          sub: "No External Write",
          kind: "pure",
          effect: "pure",
          graph: "acme/orchestrator/issue-triage/v1",
          scope: "none (pure)",
          x: 678, y: 102, w: 120, h: 62,
          sourceLine: 9,
          durationMs: 450,
          input: { reason: "confidence_below_threshold" },
          output: { action: "skipped_issue_creation" }
        },
        {
          id: "commit_summary",
          label: "commit_summary",
          sub: "Artifact + Finish",
          kind: "finish",
          effect: "pure",
          graph: "acme/orchestrator/issue-triage/v1",
          scope: "artifact:confidential",
          x: 678, y: 282, w: 120, h: 64,
          sourceLine: 12,
          durationMs: 520,
          input: { format: "application/json", classification: "confidential" },
          output: { artifact_ref: "sha256:d30b…71f2", outcome: "succeeded" }
        }
      ],
      edges: [
        { id: "e1", from: "receive_issue", to: "search_code", label: "parallel" },
        { id: "e2", from: "receive_issue", to: "search_docs", label: "parallel" },
        { id: "e3", from: "search_code", to: "rank_evidence", label: "join" },
        { id: "e4", from: "search_docs", to: "rank_evidence", label: "join" },
        { id: "e5", from: "rank_evidence", to: "decide_resolution", label: "succeeded" },
        { id: "e6", from: "decide_resolution", to: "issues_create", label: "route:create_issue", branch: "create" },
        { id: "e7", from: "decide_resolution", to: "skip_resolution", label: "default", branch: "skip" },
        { id: "e8", from: "issues_create", to: "commit_summary", label: "succeeded", branch: "create" },
        { id: "e9", from: "skip_resolution", to: "commit_summary", label: "succeeded", branch: "skip" }
      ],
      defaultOptions: { route: "create" }
    },

    recovery: {
      id: "recovery",
      name: "ops/orchestrator/release-gate/v1",
      digest: "sha256:72ab…30f9",
      sourceFile: "app/orchestrators/release_gate/v1/graph.go",
      sourceLines: [
        `package releasegate`,
        ``,
        `var Graph = flow.Orchestrator[Input, State, Output](`,
        `  flow.Init(LoadRelease),`,
        `  flow.Parallel("preflight", LoadRelease, VerifyConformance, ScanSBOM).`,
        `    Join(SaveCheckpoint),`,
        `  flow.Edges(`,
        `    flow.Edge(SaveCheckpoint, flow.Call(DeployCanary, canary.V1)),`,
        `    flow.Edge(DeployCanary, flow.Finish(PublishManifest)),`,
        `  ),`,
        `)`
      ],
      lanes: [
        { x: 178, y: 54, w: 288, h: 314, label: "Checkpointed Preflight · flow.Parallel", cls: "lane-context" },
        { x: 484, y: 140, w: 162, h: 142, label: "Idempotent Task", cls: "lane-task" }
      ],
      nodes: [
        {
          id: "load_release",
          label: "load_release",
          sub: "Init Release Spec",
          kind: "init",
          effect: "pure",
          graph: "ops/orchestrator/release-gate/v1",
          scope: "none (pure)",
          x: 24, y: 180, w: 128, h: 62,
          sourceLine: 4,
          durationMs: 420,
          input: { tag: "wayfoundry/v0.1.0", commit: "15b308a" },
          output: { release_id: "rel-2026-12", owner_epoch: 1 }
        },
        {
          id: "verify_conformance",
          label: "verify_conformance",
          sub: "Conformance Suite",
          kind: "read",
          effect: "read",
          graph: "ops/context/conformance-check/v1",
          scope: "repo:wayfoundry",
          x: 194, y: 98, w: 132, h: 60,
          sourceLine: 5,
          durationMs: 740,
          input: { suite: "all", strict: true },
          output: { passed: 148, failed: 0 }
        },
        {
          id: "scan_sbom",
          label: "scan_sbom",
          sub: "Supply Chain Read",
          kind: "read",
          effect: "read",
          graph: "ops/context/sbom-scan/v1",
          scope: "artifacts:release",
          x: 194, y: 266, w: 132, h: 60,
          sourceLine: 5,
          durationMs: 650,
          input: { target: "bin/wayfoundry" },
          output: { vulnerabilities: 0, sbom_sha256: "e19c…aa02" }
        },
        {
          id: "save_checkpoint",
          label: "save_checkpoint",
          sub: "SQLite WAL Sync",
          kind: "pure",
          effect: "pure",
          graph: "ops/orchestrator/release-gate/v1",
          scope: "store:runtime.db",
          x: 348, y: 180, w: 106, h: 62,
          sourceLine: 6,
          durationMs: 520,
          input: { wal_mode: "FULL", durable: true },
          output: { checkpoint_seq: 5, committed: true }
        },
        {
          id: "deploy_canary",
          label: "deploy_canary",
          sub: "Idempotent Write",
          kind: "write",
          effect: "write",
          graph: "ops/task/canary/v1",
          scope: "cluster:canary-us",
          x: 498, y: 180, w: 134, h: 64,
          sourceLine: 8,
          durationMs: 760,
          crashTarget: true,
          input: { target: "canary-us", idempotency_key: "rel-2026-12" },
          output: { rollout: "healthy", owner_epoch: 2, idempotency_key: "rel-2026-12" }
        },
        {
          id: "publish_manifest",
          label: "publish_manifest",
          sub: "Finish & Sign",
          kind: "finish",
          effect: "pure",
          graph: "ops/orchestrator/release-gate/v1",
          scope: "artifact:release",
          x: 668, y: 180, w: 128, h: 62,
          sourceLine: 9,
          durationMs: 500,
          input: { bundle: "release-manifest.json" },
          output: { outcome: "succeeded", verified_epoch: 2 }
        }
      ],
      edges: [
        { id: "r1", from: "load_release", to: "verify_conformance", label: "parallel" },
        { id: "r2", from: "load_release", to: "scan_sbom", label: "parallel" },
        { id: "r3", from: "verify_conformance", to: "save_checkpoint", label: "join" },
        { id: "r4", from: "scan_sbom", to: "save_checkpoint", label: "join" },
        { id: "r5", from: "save_checkpoint", to: "deploy_canary", label: "checkpoint" },
        { id: "r6", from: "deploy_canary", to: "publish_manifest", label: "succeeded" }
      ],
      defaultOptions: { injectCrash: true }
    },

    hello: {
      id: "hello",
      name: "hello/task/greet/v1",
      digest: "sha256:1c84…b40d",
      sourceFile: "docs/examples/hello-world/app/tasks/greet/v1/graph.go",
      sourceLines: [
        `package greet`,
        ``,
        `// Deterministic Task Graph with zero external dependencies.`,
        `var Graph = flow.Task[Input, State, Output](`,
        `  flow.Chain(`,
        `    InitGreeting,`,
        `    FormatMessage, // uses replay-safe ctx.Now(key)`,
        `    flow.Finish(FinishGreeting),`,
        `  ),`,
        `)`
      ],
      lanes: [
        { x: 46, y: 112, w: 728, h: 214, label: "Deterministic Task Graph · hello/task/greet/v1 (fixed-clock: 2026-01-01T00:00:00Z)", cls: "lane-context" }
      ],
      nodes: [
        {
          id: "init_greeting",
          label: "init_greeting",
          sub: "Validate Input",
          kind: "init",
          effect: "pure",
          graph: "hello/task/greet/v1",
          scope: "none (pure)",
          x: 78, y: 188, w: 162, h: 66,
          sourceLine: 6,
          durationMs: 480,
          input: { name: "WayFoundry" },
          output: { subject: "WayFoundry", validated: true }
        },
        {
          id: "format_message",
          label: "format_message",
          sub: "Replay-Safe ctx.Now(key)",
          kind: "pure",
          effect: "pure",
          graph: "hello/task/greet/v1",
          scope: "clock:fixed",
          x: 326, y: 188, w: 170, h: 66,
          sourceLine: 7,
          durationMs: 620,
          input: { subject: "WayFoundry", fixed_clock: "2026-01-01T00:00:00Z" },
          output: { message: "Hello, WayFoundry! Compiled at 2026-01-01T00:00:00Z" }
        },
        {
          id: "finish_greeting",
          label: "finish_greeting",
          sub: "Byte-Identical Output",
          kind: "finish",
          effect: "pure",
          graph: "hello/task/greet/v1",
          scope: "none (pure)",
          x: 582, y: 188, w: 162, h: 66,
          sourceLine: 8,
          durationMs: 480,
          input: { message: "Hello, WayFoundry! Compiled at 2026-01-01T00:00:00Z" },
          output: { outcome: "succeeded", output_sha256: "8a01…f91c", replay_identical: true }
        }
      ],
      edges: [
        { id: "h1", from: "init_greeting", to: "format_message", label: "succeeded" },
        { id: "h2", from: "format_message", to: "finish_greeting", label: "succeeded" }
      ],
      defaultOptions: {}
    }
  };

  function highlightGo(line) {
    const escaped = line
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;");
    if (escaped.trim().startsWith("//")) {
      return `<span class="tok-cmt">${escaped}</span>`;
    }
    return escaped
      .replace(/(\/\/.*)$/, `<span class="tok-cmt">$1</span>`)
      .replace(/"([^"]*)"/g, `<span class="tok-str">"$1"</span>`)
      .replace(/\b(package|var|import|func|return|type|struct)\b/g, `<span class="tok-kw">$1</span>`)
      .replace(/\b(flow)\.(Orchestrator|ContextGraph|Task|Init|Edges|StartAt|Edge|Call|Router|Finish|Parallel|Join|Chain|Uses|Models)\b/g, `<span class="tok-fn">$1.$2</span>`)
      .replace(/\b(Input|State|Output)\b/g, `<span class="tok-type">$1</span>`);
  }

  class GraphStudio {
    constructor() {
      this.svg = document.getElementById("graph-svg");
      this.layerLanes = document.getElementById("layer-lanes");
      this.layerEdges = document.getElementById("layer-edges");
      this.layerPackets = document.getElementById("layer-packets");
      this.layerNodes = document.getElementById("layer-nodes");

      this.statusPill = document.getElementById("studio-status");
      this.statusText = document.getElementById("studio-status-text");
      this.digestEl = document.getElementById("studio-digest");
      this.clockEl = document.getElementById("studio-clock");
      this.btnRun = document.getElementById("btn-run");
      this.btnRunLabel = document.getElementById("btn-run-label");
      this.btnStep = document.getElementById("btn-step");
      this.btnReset = document.getElementById("btn-reset");
      this.optionsEl = document.getElementById("scenario-options");

      this.approvalGate = document.getElementById("approval-gate");
      this.crashGate = document.getElementById("crash-gate");
      this.btnApprove = document.getElementById("btn-approve");
      this.btnDeny = document.getElementById("btn-deny");
      this.btnRecover = document.getElementById("btn-recover");

      this.eventList = document.getElementById("event-list");
      this.eventsEmpty = document.getElementById("events-empty");
      this.eventCount = document.getElementById("event-count");
      this.nodeInspectorBody = document.getElementById("node-inspector-body");
      this.sourceFilename = document.getElementById("source-filename");
      this.sourceViewer = document.getElementById("source-viewer");

      this.scenarioId = "triage";
      this.speed = 1;
      this.options = { ...SCENARIOS.triage.defaultOptions };
      this.selectedNodeId = null;

      this.runState = "ready"; // ready | running | paused | waiting_approval | crashed | succeeded | denied
      this.nodeStates = {};
      this.nodeTimings = {};
      this.edgeStates = {};
      this.events = [];
      this.elapsedMs = 0;
      this.stageIndex = 0;
      this.didCrashOnce = false;
      this.activeTimers = [];
      this.activePackets = [];
      this.runToken = 0;

      this.bindUI();
      this.loadScenario("triage");
    }

    bindUI() {
      document.querySelectorAll(".scenario-tab").forEach((tab) => {
        tab.addEventListener("click", () => {
          const id = tab.dataset.scenario;
          document.querySelectorAll(".scenario-tab").forEach((t) => {
            t.classList.toggle("active", t === tab);
            t.setAttribute("aria-selected", t === tab ? "true" : "false");
          });
          this.loadScenario(id);
        });
      });

      document.querySelectorAll(".speed-btn").forEach((btn) => {
        btn.addEventListener("click", () => {
          this.speed = parseFloat(btn.dataset.speed) || 1;
          document.querySelectorAll(".speed-btn").forEach((b) => b.classList.toggle("active", b === btn));
        });
      });

      document.querySelectorAll(".inspector-tab").forEach((tab) => {
        tab.addEventListener("click", () => {
          const target = tab.dataset.inspectorTab;
          document.querySelectorAll(".inspector-tab").forEach((t) => {
            t.classList.toggle("active", t === tab);
            t.setAttribute("aria-selected", t === tab ? "true" : "false");
          });
          document.querySelectorAll(".inspector-panel").forEach((p) => {
            p.classList.toggle("active", p.id === `panel-${target}`);
          });
        });
      });

      this.btnRun.addEventListener("click", () => {
        if (this.runState === "running") {
          this.pause();
        } else if (this.runState === "waiting_approval" || this.runState === "crashed") {
          // Highlight the active gate
          const gate = this.runState === "waiting_approval" ? this.approvalGate : this.crashGate;
          gate.scrollIntoView({ behavior: "smooth", block: "nearest" });
        } else if (this.runState === "succeeded" || this.runState === "denied") {
          this.reset();
          this.startAutoRun();
        } else {
          this.startAutoRun();
        }
      });

      this.btnStep.addEventListener("click", () => {
        if (this.runState === "running") this.pause();
        if (this.runState === "waiting_approval" || this.runState === "crashed") return;
        if (this.runState === "succeeded" || this.runState === "denied") {
          this.reset();
        }
        this.executeNextStage(false);
      });

      this.btnReset.addEventListener("click", () => this.reset());

      this.btnApprove.addEventListener("click", () => this.handleApprovalDecision(true));
      this.btnDeny.addEventListener("click", () => this.handleApprovalDecision(false));
      this.btnRecover.addEventListener("click", () => this.handleCrashRecovery());

      const heroRunBtn = document.getElementById("hero-run-btn");
      if (heroRunBtn) {
        heroRunBtn.addEventListener("click", () => {
          document.getElementById("playground").scrollIntoView({ behavior: "smooth" });
          setTimeout(() => {
            this.reset();
            this.startAutoRun();
          }, 380);
        });
      }
    }

    getScenario() {
      return SCENARIOS[this.scenarioId];
    }

    loadScenario(id) {
      this.scenarioId = id;
      this.options = { ...SCENARIOS[id].defaultOptions };
      this.renderOptions();
      this.reset();
      this.selectNode(this.getScenario().nodes[0].id);
    }

    renderOptions() {
      this.optionsEl.innerHTML = "";
      if (this.scenarioId === "triage") {
        const wrap = document.createElement("label");
        wrap.className = "scenario-option";
        wrap.innerHTML = `
          <span>Router decision:</span>
          <select id="opt-route" aria-label="Router decision branch">
            <option value="create" ${this.options.route === "create" ? "selected" : ""}>Actionable Bug &rarr; create_issue</option>
            <option value="skip" ${this.options.route === "skip" ? "selected" : ""}>Low Signal &rarr; default (skip)</option>
          </select>
        `;
        this.optionsEl.appendChild(wrap);
        wrap.querySelector("#opt-route").addEventListener("change", (e) => {
          this.options.route = e.target.value;
          if (this.runState !== "ready") this.reset();
        });
      } else if (this.scenarioId === "recovery") {
        const wrap = document.createElement("label");
        wrap.className = "scenario-option";
        wrap.innerHTML = `
          <input type="checkbox" id="opt-crash" ${this.options.injectCrash ? "checked" : ""}>
          <span>Inject SIGKILL crash before canary write</span>
        `;
        this.optionsEl.appendChild(wrap);
        wrap.querySelector("#opt-crash").addEventListener("change", (e) => {
          this.options.injectCrash = e.target.checked;
          if (this.runState !== "ready") this.reset();
        });
      } else {
        const badge = document.createElement("span");
        badge.className = "scenario-option";
        badge.innerHTML = `<span class="mono" style="color:var(--teal-bright)">--fixed-clock 2026-01-01T00:00:00Z</span>`;
        this.optionsEl.appendChild(badge);
      }
    }

    clearTimers() {
      this.runToken++;
      this.activeTimers.forEach((id) => clearTimeout(id));
      this.activeTimers = [];
      this.activePackets.forEach((id) => cancelAnimationFrame(id));
      this.activePackets = [];
      this.layerPackets.innerHTML = "";
    }

    schedule(fn, ms) {
      const token = this.runToken;
      const id = setTimeout(() => {
        if (token !== this.runToken) return;
        fn();
      }, Math.max(80, Math.round(ms / this.speed)));
      this.activeTimers.push(id);
      return id;
    }

    reset() {
      this.clearTimers();
      const sc = this.getScenario();
      this.runState = "ready";
      this.stageIndex = 0;
      this.elapsedMs = 0;
      this.didCrashOnce = false;
      this.events = [];
      this.nodeStates = {};
      this.nodeTimings = {};
      this.edgeStates = {};

      sc.nodes.forEach((n) => {
        this.nodeStates[n.id] = "pending";
      });
      sc.edges.forEach((e) => {
        this.edgeStates[e.id] = "idle";
      });

      this.approvalGate.classList.add("hidden");
      this.crashGate.classList.add("hidden");
      this.digestEl.textContent = sc.digest;
      this.sourceFilename.textContent = sc.sourceFile;

      this.renderGraph();
      this.renderSource();
      this.renderEvents();
      this.updateStatusUI();
      if (this.selectedNodeId && sc.nodes.some((n) => n.id === this.selectedNodeId)) {
        this.renderNodeInspector(this.selectedNodeId);
      } else {
        this.selectNode(sc.nodes[0].id);
      }
    }

    setStatus(state, label) {
      this.runState = state;
      this.statusPill.dataset.state = state;
      this.statusText.textContent = label || state.replace("_", " ").toUpperCase();
      this.updateStatusUI();
    }

    updateStatusUI() {
      this.clockEl.textContent = `${(this.elapsedMs / 1000).toFixed(2)}s · seq #${String(this.events.length).padStart(2, "0")}`;
      if (this.runState === "running") {
        this.btnRunLabel.textContent = "Pause";
      } else if (this.runState === "succeeded" || this.runState === "denied") {
        this.btnRunLabel.textContent = "Run Again";
      } else if (this.runState === "paused") {
        this.btnRunLabel.textContent = "Resume";
      } else {
        this.btnRunLabel.textContent = "Run Workflow";
      }
    }

    addEvent(type, detail, tone = "normal") {
      const seq = this.events.length + 1;
      this.events.push({
        seq,
        type,
        detail,
        tone,
        ts: `+${(this.elapsedMs / 1000).toFixed(2)}s`
      });
      this.renderEvents();
      this.updateStatusUI();
    }

    renderEvents() {
      this.eventCount.textContent = String(this.events.length);
      this.eventsEmpty.style.display = this.events.length ? "none" : "block";
      this.eventList.innerHTML = "";

      for (const ev of this.events) {
        const li = document.createElement("li");
        li.className = `event-item ${ev.tone !== "normal" ? `ev-${ev.tone}` : ""}`;
        li.innerHTML = `
          <div class="event-row">
            <span><span class="event-seq">#${String(ev.seq).padStart(2, "0")}</span> <span class="event-type">${ev.type}</span></span>
            <span class="event-ts">${ev.ts}</span>
          </div>
          <div class="event-detail">${ev.detail}</div>
        `;
        this.eventList.appendChild(li);
      }

      const panel = document.getElementById("panel-events");
      if (panel.classList.contains("active")) {
        panel.scrollTop = panel.scrollHeight;
      }
    }

    selectNode(nodeId) {
      this.selectedNodeId = nodeId;
      this.layerNodes.querySelectorAll(".wf-node").forEach((el) => {
        el.classList.toggle("selected", el.dataset.nodeId === nodeId);
      });
      this.renderNodeInspector(nodeId);
      const node = this.getScenario().nodes.find((n) => n.id === nodeId);
      if (node) {
        this.highlightSourceLine(node.sourceLine, this.nodeStates[node.id] === "waiting_approval" ? "waiting" : "active");
      }
    }

    renderNodeInspector(nodeId) {
      const sc = this.getScenario();
      const node = sc.nodes.find((n) => n.id === nodeId);
      if (!node) return;
      const state = this.nodeStates[node.id] || "pending";
      const timing = this.nodeTimings[node.id] ? `${this.nodeTimings[node.id]}ms` : "—";

      const outputData =
        state === "succeeded"
          ? node.output
          : state === "waiting_approval"
            ? { status: "waiting_approval", approval_id: "apr_01JWF8K9", binding_digest: "sha256:4b8e…c219" }
            : state === "denied"
              ? { status: "denied", policy_rule: "issue_create_human_review", side_effects_executed: 0 }
              : state === "crashed"
                ? { status: "interrupted_sigkill", last_checkpoint_seq: 5, durable_store: "var/wayfoundry/runtime.db" }
                : state === "skipped"
                  ? { status: "skipped_by_router" }
                  : { status: state, note: "Run workflow to observe live output payload" };

      this.nodeInspectorBody.innerHTML = `
        <div style="display:flex;align-items:center;justify-content:space-between;gap:0.5rem;">
          <strong class="mono" style="font-size:0.95rem;color:var(--ink-0)">${node.label}</strong>
          <span class="run-status-pill" data-state="${state}" style="font-size:0.66rem;padding:0.2rem 0.55rem;">
            <span class="status-dot"></span>${state.replace("_", " ")}
          </span>
        </div>
        <div class="node-meta-grid">
          <div class="meta-box"><label>Graph</label><strong>${node.graph}</strong></div>
          <div class="meta-box"><label>Kind / Effect</label><strong>${node.kind} · ${node.effect}</strong></div>
          <div class="meta-box"><label>Scope</label><strong>${node.scope}</strong></div>
          <div class="meta-box"><label>Duration</label><strong>${timing}</strong></div>
        </div>
        <div class="inspector-code-label">Input Contract</div>
        <pre class="json-box">${JSON.stringify(node.input, null, 2)}</pre>
        <div class="inspector-code-label">Live Output / State</div>
        <pre class="json-box">${JSON.stringify(outputData, null, 2)}</pre>
      `;
    }

    renderSource() {
      const sc = this.getScenario();
      this.sourceViewer.innerHTML = sc.sourceLines
        .map((line, i) => `
          <div class="source-line" data-line="${i + 1}">
            <span class="source-ln">${i + 1}</span>
            <span class="source-code">${highlightGo(line) || " "}</span>
          </div>
        `)
        .join("");
    }

    highlightSourceLine(lineNum, mode = "active") {
      this.sourceViewer.querySelectorAll(".source-line").forEach((el) => {
        el.classList.remove("hl-active", "hl-waiting");
        if (Number(el.dataset.line) === lineNum) {
          el.classList.add(mode === "waiting" ? "hl-waiting" : "hl-active");
        }
      });
    }

    computeEdgePath(fromNode, toNode) {
      const fx = fromNode.x + fromNode.w;
      const fy = fromNode.y + fromNode.h / 2;
      const tx = toNode.x;
      const ty = toNode.y + toNode.h / 2;

      // Vertical drop edge (same column, e.g. decide_resolution -> issues_create, skip_resolution -> commit_summary)
      if (Math.abs(fromNode.x - toNode.x) < 30 && toNode.y > fromNode.y) {
        const x1 = fromNode.x + fromNode.w / 2;
        const y1 = fromNode.y + fromNode.h;
        const x2 = toNode.x + toNode.w / 2;
        const y2 = toNode.y;
        const my = (y1 + y2) / 2;
        return {
          d: `M ${x1} ${y1} C ${x1} ${my}, ${x2} ${my}, ${x2} ${y2}`,
          lx: (x1 + x2) / 2,
          ly: (y1 + y2) / 2
        };
      }

      const dx = Math.max(24, (tx - fx) * 0.52);
      return {
        d: `M ${fx} ${fy} C ${fx + dx} ${fy}, ${tx - dx} ${ty}, ${tx} ${ty}`,
        lx: (fx + tx) / 2,
        ly: (fy + ty) / 2 - (Math.abs(fy - ty) < 8 ? 11 : 0)
      };
    }

    renderGraph() {
      const sc = this.getScenario();
      const ns = "http://www.w3.org/2000/svg";
      const make = (tag, attrs = {}) => {
        const el = document.createElementNS(ns, tag);
        for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, String(v));
        return el;
      };

      this.layerLanes.innerHTML = "";
      this.layerEdges.innerHTML = "";
      this.layerNodes.innerHTML = "";

      // Lanes
      for (const lane of sc.lanes) {
        this.layerLanes.appendChild(make("rect", {
          x: lane.x, y: lane.y, width: lane.w, height: lane.h, rx: 14,
          class: `lane-box ${lane.cls || ""}`
        }));
        const lbl = make("text", {
          x: lane.x + 12, y: lane.y + 18,
          class: `lane-label ${lane.cls || ""}`
        });
        lbl.textContent = lane.label;
        this.layerLanes.appendChild(lbl);
      }

      // Edges
      const nodeMap = Object.fromEntries(sc.nodes.map((n) => [n.id, n]));
      for (const edge of sc.edges) {
        const geom = this.computeEdgePath(nodeMap[edge.from], nodeMap[edge.to]);
        const path = make("path", {
          id: `edge-path-${edge.id}`,
          d: geom.d,
          class: "wf-edge",
          "marker-end": "url(#arrow-muted)"
        });
        this.layerEdges.appendChild(path);

        if (edge.label) {
          const textW = Math.max(46, edge.label.length * 6.2 + 12);
          this.layerEdges.appendChild(make("rect", {
            x: geom.lx - textW / 2,
            y: geom.ly - 9,
            width: textW,
            height: 16,
            rx: 5,
            class: "edge-label-bg"
          }));
          const t = make("text", {
            x: geom.lx,
            y: geom.ly + 2,
            class: "edge-label-text"
          });
          t.textContent = edge.label;
          this.layerEdges.appendChild(t);
        }
      }

      // Nodes
      for (const node of sc.nodes) {
        const g = make("g", {
          class: `wf-node ${this.selectedNodeId === node.id ? "selected" : ""}`,
          "data-node-id": node.id,
          "data-state": this.nodeStates[node.id] || "pending",
          transform: `translate(${node.x}, ${node.y})`,
          tabindex: "0",
          role: "button",
          "aria-label": `${node.label} (${node.kind}, ${node.effect})`
        });

        g.appendChild(make("rect", {
          x: 0, y: 0, width: node.w, height: node.h, rx: 11,
          class: "node-pulse-ring"
        }));

        g.appendChild(make("rect", {
          x: 0, y: 0, width: node.w, height: node.h, rx: 11,
          class: "node-card"
        }));

        // Top row: effect badge + status dot
        const pillW = Math.max(36, node.kind.length * 6.5 + 12);
        g.appendChild(make("rect", {
          x: 9, y: 8, width: pillW, height: 15, rx: 4,
          class: `node-kind-pill effect-${node.effect}`
        }));
        const pillText = make("text", {
          x: 9 + pillW / 2, y: 18.5,
          "text-anchor": "middle",
          class: `node-kind-text effect-${node.effect}`
        });
        pillText.textContent = node.kind;
        g.appendChild(pillText);

        g.appendChild(make("circle", {
          cx: node.w - 13, cy: 15.5, r: 4,
          class: "node-status-dot"
        }));

        // Title
        const title = make("text", { x: 10, y: 37, class: "node-title" });
        title.textContent = node.label;
        g.appendChild(title);

        // Subtitle
        const sub = make("text", { x: 10, y: 52, class: "node-sub" });
        sub.textContent = node.sub;
        g.appendChild(sub);

        // Timing label (populated on completion)
        const timing = make("text", {
          x: node.w - 9, y: 52,
          class: "node-timing",
          id: `timing-${node.id}`
        });
        g.appendChild(timing);

        g.addEventListener("click", () => this.selectNode(node.id));
        g.addEventListener("keydown", (e) => {
          if (e.key === "Enter" || e.key === " ") {
            e.preventDefault();
            this.selectNode(node.id);
          }
        });

        this.layerNodes.appendChild(g);
      }
    }

    updateNodeVisual(nodeId, state) {
      this.nodeStates[nodeId] = state;
      const el = this.layerNodes.querySelector(`[data-node-id="${nodeId}"]`);
      if (el) el.setAttribute("data-state", state);

      const timingEl = document.getElementById(`timing-${nodeId}`);
      if (timingEl && this.nodeTimings[nodeId]) {
        timingEl.textContent = `${this.nodeTimings[nodeId]}ms`;
      }

      if (this.selectedNodeId === nodeId) {
        this.renderNodeInspector(nodeId);
      }
      const node = this.getScenario().nodes.find((n) => n.id === nodeId);
      if (node && (state === "running" || state === "waiting_approval")) {
        this.highlightSourceLine(node.sourceLine, state === "waiting_approval" ? "waiting" : "active");
      }
    }

    updateEdgeVisual(edgeId, state) {
      this.edgeStates[edgeId] = state;
      const path = document.getElementById(`edge-path-${edgeId}`);
      if (!path) return;
      path.classList.remove("edge-active", "edge-succeeded", "edge-skipped", "edge-denied");
      if (state === "active") {
        path.classList.add("edge-active");
        path.setAttribute("marker-end", "url(#arrow-active)");
      } else if (state === "succeeded") {
        path.classList.add("edge-succeeded");
        path.setAttribute("marker-end", "url(#arrow-succeeded)");
      } else if (state === "skipped") {
        path.classList.add("edge-skipped");
        path.setAttribute("marker-end", "url(#arrow-muted)");
      } else if (state === "denied") {
        path.classList.add("edge-denied");
        path.setAttribute("marker-end", "url(#arrow-denied)");
      } else {
        path.setAttribute("marker-end", "url(#arrow-muted)");
      }
    }

    animateEdgePacket(edgeId, durationMs = 460, amber = false) {
      if (reducedMotion) return;
      const path = document.getElementById(`edge-path-${edgeId}`);
      if (!path) return;
      const total = path.getTotalLength();
      const ns = "http://www.w3.org/2000/svg";
      const circle = document.createElementNS(ns, "circle");
      circle.setAttribute("r", "4.8");
      circle.setAttribute("class", `edge-packet ${amber ? "packet-amber" : ""}`);
      this.layerPackets.appendChild(circle);

      const start = performance.now();
      const dur = Math.max(140, durationMs / this.speed);
      const token = this.runToken;

      const step = (now) => {
        if (token !== this.runToken) {
          circle.remove();
          return;
        }
        const p = Math.min(1, (now - start) / dur);
        const eased = p < 0.5 ? 2 * p * p : 1 - Math.pow(-2 * p + 2, 2) / 2;
        const pt = path.getPointAtLength(eased * total);
        circle.setAttribute("cx", pt.x.toFixed(1));
        circle.setAttribute("cy", pt.y.toFixed(1));
        if (p < 1) {
          const raf = requestAnimationFrame(step);
          this.activePackets.push(raf);
        } else {
          circle.remove();
        }
      };

      const raf = requestAnimationFrame(step);
      this.activePackets.push(raf);
    }

    buildExecutionPlan() {
      if (this.scenarioId === "triage") {
        const takeCreate = this.options.route === "create";
        const plan = [
          {
            nodes: ["receive_issue"],
            inEdges: [],
            startEvent: ["run.started", "Pinned definition_digest sha256:9f4c…e81a · init receive_issue"],
            endEvent: ["node.succeeded", "receive_issue normalized incoming report req-1042"]
          },
          {
            nodes: ["search_code", "search_docs"],
            inEdges: ["e1", "e2"],
            startEvent: ["parallel.forked", "Context graph evidence-search/v1 forked search/code + search/docs in parallel"],
            endEvent: ["parallel.joined", "Both read tools succeeded and joined in declaration order"]
          },
          {
            nodes: ["rank_evidence"],
            inEdges: ["e3", "e4"],
            startEvent: ["model.invoked", "Ollama profile evidence_ranker evaluating 3 ranked snippets"],
            endEvent: ["model.completed", "Structured JSON verified · confidence=0.94 (508 tokens)"]
          },
          {
            nodes: ["decide_resolution"],
            inEdges: ["e5"],
            startEvent: ["node.entered", "Router decide_resolution evaluating ranked evidence"],
            endEvent: [
              "route.selected",
              takeCreate
                ? "Router selected route:create_issue → invoking task resolve-issue/v1"
                : "Router selected default → skipping external write (skip_resolution)"
            ],
            skipNodes: takeCreate ? ["skip_resolution"] : ["issues_create"],
            skipEdges: takeCreate ? ["e7", "e9"] : ["e6", "e8"]
          }
        ];

        if (takeCreate) {
          plan.push({
            nodes: ["issues_create"],
            inEdges: ["e6"],
            amberPacket: true,
            pauseForApproval: true,
            startEvent: ["policy.evaluated", "Policy issue_create_human_review matched write scope issues:acme/wayfoundry"],
            endEvent: ["tool.succeeded", "issues/create created issue #418 after sealed approval"]
          });
          plan.push({
            nodes: ["commit_summary"],
            inEdges: ["e8"],
            startEvent: ["artifact.staged", "Staging confidential triage summary artifact"],
            endEvent: ["run.finished", "Artifact sha256:d30b…71f2 committed · terminal outcome: succeeded", "success"]
          });
        } else {
          plan.push({
            nodes: ["skip_resolution"],
            inEdges: ["e7"],
            startEvent: ["node.entered", "skip_resolution recording no-write decision"],
            endEvent: ["node.succeeded", "Zero external side effects invoked"]
          });
          plan.push({
            nodes: ["commit_summary"],
            inEdges: ["e9"],
            startEvent: ["artifact.staged", "Staging low-signal triage summary artifact"],
            endEvent: ["run.finished", "Artifact committed · terminal outcome: succeeded", "success"]
          });
        }
        return plan;
      }

      if (this.scenarioId === "recovery") {
        return [
          {
            nodes: ["load_release"],
            inEdges: [],
            startEvent: ["run.started", "Started durable run rel-2026-12 (owner_epoch=1)"],
            endEvent: ["node.succeeded", "Loaded release spec wayfoundry/v0.1.0"]
          },
          {
            nodes: ["verify_conformance", "scan_sbom"],
            inEdges: ["r1", "r2"],
            startEvent: ["parallel.forked", "Running conformance suite + SBOM scan in parallel"],
            endEvent: ["parallel.joined", "148 conformance checks passed · 0 SBOM vulnerabilities"]
          },
          {
            nodes: ["save_checkpoint"],
            inEdges: ["r3", "r4"],
            startEvent: ["checkpoint.writing", "Syncing completed preflight state to var/wayfoundry/runtime.db (SQLite WAL)"],
            endEvent: ["checkpoint.saved", "Durable checkpoint_seq #05 committed to disk", "success"]
          },
          {
            nodes: ["deploy_canary"],
            inEdges: ["r5"],
            amberPacket: true,
            triggerCrash: Boolean(this.options.injectCrash),
            startEvent: ["node.entered", "Invoking idempotent write task deploy_canary (idempotency_key=rel-2026-12)"],
            endEvent: ["tool.succeeded", "Canary rollout healthy · idempotency_key rel-2026-12 verified"]
          },
          {
            nodes: ["publish_manifest"],
            inEdges: ["r6"],
            startEvent: ["artifact.staged", "Signing final release manifest artifact"],
            endEvent: ["run.finished", "Release gate completed cleanly after crash recovery", "success"]
          }
        ];
      }

      // Deterministic hello
      return [
        {
          nodes: ["init_greeting"],
          inEdges: [],
          startEvent: ["run.started", "Started hello/task/greet/v1 with --fixed-clock 2026-01-01T00:00:00Z"],
          endEvent: ["node.succeeded", "Validated input subject=WayFoundry"]
        },
        {
          nodes: ["format_message"],
          inEdges: ["h1"],
          startEvent: ["node.entered", "FormatMessage reading deterministic timestamp from ctx.Now(key)"],
          endEvent: ["node.succeeded", "Generated deterministic greeting payload"]
        },
        {
          nodes: ["finish_greeting"],
          inEdges: ["h2"],
          startEvent: ["node.entered", "Computing canonical output digest"],
          endEvent: ["run.finished", "Byte-identical replay verified · output_sha256=8a01…f91c", "success"]
        }
      ];
    }

    startAutoRun() {
      this.setStatus("running", "RUNNING");
      this.executeNextStage(true);
    }

    pause() {
      this.clearTimers();
      this.setStatus("paused", "PAUSED");
    }

    executeNextStage(autoContinue) {
      const plan = this.buildExecutionPlan();
      if (this.stageIndex >= plan.length) return;

      const stage = plan[this.stageIndex];
      const sc = this.getScenario();

      if (this.runState !== "running" && autoContinue) {
        this.setStatus("running", "RUNNING");
      }

      // Animate incoming edges
      stage.inEdges.forEach((eid) => {
        this.updateEdgeVisual(eid, "active");
        this.animateEdgePacket(eid, 430, Boolean(stage.amberPacket));
      });

      const edgeLead = stage.inEdges.length ? 380 : 40;

      this.schedule(() => {
        stage.inEdges.forEach((eid) => this.updateEdgeVisual(eid, "succeeded"));

        // Enter nodes
        stage.nodes.forEach((nid) => this.updateNodeVisual(nid, "running"));
        this.selectNode(stage.nodes[0]);
        this.elapsedMs += 110;
        this.addEvent(stage.startEvent[0], stage.startEvent[1], stage.startEvent[2] || "normal");

        // Handle interactive Human Approval Pause!
        if (stage.pauseForApproval) {
          this.schedule(() => {
            stage.nodes.forEach((nid) => this.updateNodeVisual(nid, "waiting_approval"));
            this.elapsedMs += 180;
            this.addEvent(
              "approval.requested",
              "Persisted durable checkpoint · waiting for action-bound human approval (binding_digest sha256:4b8e…c219)",
              "approval"
            );
            this.setStatus("waiting_approval", "WAITING APPROVAL");
            this.approvalGate.classList.remove("hidden");
            this.renderNodeInspector(stage.nodes[0]);
          }, 520);
          return;
        }

        // Handle simulated worker crash!
        if (stage.triggerCrash && !this.didCrashOnce) {
          this.schedule(() => {
            this.didCrashOnce = true;
            stage.nodes.forEach((nid) => this.updateNodeVisual(nid, "crashed"));
            this.elapsedMs += 210;
            this.addEvent(
              "runtime.crash_simulated",
              "Worker terminated with SIGKILL before deploy_canary finished · checkpoint_seq #05 intact in runtime.db",
              "crash"
            );
            this.setStatus("crashed", "CRASHED · SAVED");
            this.crashGate.classList.remove("hidden");
            this.renderNodeInspector(stage.nodes[0]);
          }, 520);
          return;
        }

        const dur = Math.max(
          ...stage.nodes.map((nid) => (sc.nodes.find((n) => n.id === nid)?.durationMs || 520))
        );

        this.schedule(() => {
          stage.nodes.forEach((nid) => {
            const nObj = sc.nodes.find((n) => n.id === nid);
            this.nodeTimings[nid] = Math.round((nObj?.durationMs || 480) * 0.12);
            this.updateNodeVisual(nid, "succeeded");
          });

          if (stage.skipNodes) {
            stage.skipNodes.forEach((nid) => this.updateNodeVisual(nid, "skipped"));
          }
          if (stage.skipEdges) {
            stage.skipEdges.forEach((eid) => this.updateEdgeVisual(eid, "skipped"));
          }

          this.elapsedMs += Math.round(dur * 0.35);
          this.addEvent(stage.endEvent[0], stage.endEvent[1], stage.endEvent[2] || "normal");
          this.stageIndex++;

          if (this.stageIndex >= plan.length) {
            this.setStatus("succeeded", "SUCCEEDED");
          } else if (autoContinue && this.runState === "running") {
            this.schedule(() => this.executeNextStage(true), 240);
          } else {
            this.setStatus("paused", "STEPPED");
          }
        }, dur);
      }, edgeLead);
    }

    handleApprovalDecision(approved) {
      if (this.runState !== "waiting_approval") return;
      this.approvalGate.classList.add("hidden");

      const plan = this.buildExecutionPlan();
      const stage = plan[this.stageIndex];
      const nodeId = stage.nodes[0];

      if (!approved) {
        this.updateNodeVisual(nodeId, "denied");
        this.updateEdgeVisual("e6", "denied");
        this.updateEdgeVisual("e8", "skipped");
        this.updateNodeVisual("commit_summary", "skipped");
        this.elapsedMs += 160;
        this.addEvent(
          "approval.denied",
          "Principal approver denied issues/create · 0 external writes performed · terminal outcome: denied",
          "denied"
        );
        this.setStatus("denied", "DENIED (SAFE)");
        this.renderNodeInspector(nodeId);
        return;
      }

      this.setStatus("running", "RESUMING");
      this.elapsedMs += 150;
      this.addEvent(
        "approval.approved",
        "Principal approver signed binding_digest sha256:4b8e…c219 · resuming from checkpoint (0 completed nodes re-run)",
        "success"
      );
      this.updateNodeVisual(nodeId, "running");

      this.schedule(() => {
        this.nodeTimings[nodeId] = 92;
        this.updateNodeVisual(nodeId, "succeeded");
        this.elapsedMs += 260;
        this.addEvent(stage.endEvent[0], stage.endEvent[1], "normal");
        this.stageIndex++;
        this.schedule(() => this.executeNextStage(true), 240);
      }, 650);
    }

    handleCrashRecovery() {
      if (this.runState !== "crashed") return;
      this.crashGate.classList.add("hidden");

      const plan = this.buildExecutionPlan();
      const stage = plan[this.stageIndex];
      const nodeId = stage.nodes[0];

      this.setStatus("running", "RECOVERING");
      this.elapsedMs += 180;
      this.addEvent(
        "checkpoint.recovered",
        "Loaded checkpoint_seq #05 · advanced owner_epoch 1 → 2 · skipping already-committed parallel preflight",
        "success"
      );
      this.updateNodeVisual(nodeId, "running");

      this.schedule(() => {
        this.nodeTimings[nodeId] = 114;
        this.updateNodeVisual(nodeId, "succeeded");
        this.elapsedMs += 280;
        this.addEvent(stage.endEvent[0], stage.endEvent[1], "normal");
        this.stageIndex++;
        this.schedule(() => this.executeNextStage(true), 240);
      }, 720);
    }
  }

  /* =========================================================================
     4. ARCHITECTURE CAPABILITY MATRIX INTERACTION
     ========================================================================= */
  const ARCH_DETAILS = {
    orchestrator: `<strong>Enforced boundary for Orchestrators:</strong> Direct tool calls are rejected by static analysis and blocked at runtime. Orchestrators call typed child bindings (<code>flow.Call(GatherEvidence, evidencesearch.V1)</code>), merge outputs via deterministic reducers, and route cleanly on explicit outcomes.`,
    context: `<strong>Enforced boundary for Context Graphs:</strong> Only <code>pure</code> and <code>read</code> tools plus declared logical model profiles (<code>flow.Models("evidence_ranker")</code>) are permitted. Declaring a <code>write</code> or <code>destroy</code> tool fails <code>wayfoundry compile</code> and is blocked by the runtime.`,
    task: `<strong>Enforced boundary for Task Graphs:</strong> Mutating tools (<code>write</code>, <code>communicate</code>, <code>destroy</code>) declare narrow resource scopes and explicit recovery strategies (<code>Idempotency</code>, <code>Reconcile</code>, or <code>NeverAutoRetry</code>), evaluated fail-closed against <code>config/policies.yaml</code> at execution time.`
  };

  function initArchitectureExplorer() {
    const cards = document.querySelectorAll(".arch-card");
    const detail = document.getElementById("arch-detail-text");
    const activate = (card) => {
      cards.forEach((c) => c.classList.toggle("active", c === card));
      detail.innerHTML = ARCH_DETAILS[card.dataset.arch] || "";
    };
    cards.forEach((card) => {
      card.addEventListener("click", () => activate(card));
      card.addEventListener("keydown", (e) => {
        if (e.key === "Enter" || e.key === " ") {
          e.preventDefault();
          activate(card);
        }
      });
    });
  }

  /* =========================================================================
     5. GO DSL <-> COMPILED MANIFEST SWITCHER
     ========================================================================= */
  const LEFT_SNIPPETS = {
    orchestrator: `<span class="tok-cmt">// app/orchestrators/issue_triage/v1/graph.go</span>
<span class="tok-kw">package</span> issuetriage

<span class="tok-kw">var</span> Graph = <span class="tok-fn">flow.Orchestrator</span>[<span class="tok-type">Input</span>, <span class="tok-type">State</span>, <span class="tok-type">Output</span>](
  <span class="tok-fn">flow.Init</span>(ReceiveIssue),
  <span class="tok-fn">flow.Edges</span>(
    <span class="tok-fn">flow.StartAt</span>(<span class="tok-fn">flow.Call</span>(GatherEvidence, evidencesearch.V1).Reduce(MergeEvidence)),
    <span class="tok-fn">flow.Edge</span>(GatherEvidence, <span class="tok-fn">flow.Router</span>(DecideResolution)),
    <span class="tok-fn">flow.Edge</span>(DecideResolution, <span class="tok-fn">flow.Call</span>(ResolveIssue, resolveissue.V1)).Route(<span class="tok-str">"create_issue"</span>),
    <span class="tok-fn">flow.Edge</span>(DecideResolution, SkipResolution).Default(),
    <span class="tok-fn">flow.Edge</span>(ResolveIssue, CommitSummary),
    <span class="tok-fn">flow.Edge</span>(CommitSummary, <span class="tok-fn">flow.Finish</span>(Summarize)),
  ),
)`,
    context: `<span class="tok-cmt">// app/contexts/evidence_search/v1/graph.go</span>
<span class="tok-kw">package</span> evidencesearch

<span class="tok-kw">var</span> Graph = <span class="tok-fn">flow.ContextGraph</span>[<span class="tok-type">Input</span>, <span class="tok-type">State</span>, <span class="tok-type">Output</span>](
  <span class="tok-fn">flow.Init</span>(InitSearch),
  <span class="tok-fn">flow.Uses</span>(searchcode.V1, searchdocs.V1),
  <span class="tok-fn">flow.Models</span>(<span class="tok-str">"evidence_ranker"</span>),
  <span class="tok-fn">flow.Edges</span>(
    <span class="tok-fn">flow.StartAt</span>(BuildQuery),
    <span class="tok-fn">flow.Edge</span>(MergeEvidence, RankEvidence),
    <span class="tok-fn">flow.Edge</span>(RankEvidence, <span class="tok-fn">flow.Finish</span>(ProjectEvidence)),
  ),
  <span class="tok-fn">flow.Parallel</span>(<span class="tok-str">"searches"</span>, BuildQuery, SearchCode, SearchDocs).
    OnBranchOutcomes(<span class="tok-str">"succeeded"</span>, <span class="tok-str">"failed"</span>).
    Join(MergeEvidence),
)`,
    tool: `<span class="tok-cmt">// app/tools/issues/create/v1/tool.go</span>
<span class="tok-kw">package</span> create

<span class="tok-cmt">// Mutating tools declare their effect class, scope, and recovery strategy.</span>
<span class="tok-kw">var</span> Tool = <span class="tok-fn">tool.Write</span>[<span class="tok-type">Input</span>, <span class="tok-type">Output</span>](
  Run,
  <span class="tok-fn">tool.Scope</span>(<span class="tok-str">"issues:{repository}"</span>),
  <span class="tok-fn">tool.Idempotency</span>(<span class="tok-kw">func</span>(in <span class="tok-type">Input</span>) <span class="tok-type">string</span> {
    <span class="tok-kw">return</span> in.Repository + <span class="tok-str">":"</span> + in.RequestID
  }),
)`,
    policy: `<span class="tok-cmt"># config/policies.yaml — fail-closed by default</span>
<span class="tok-fn">schema_version</span>: <span class="tok-str">"0.1.0-alpha"</span>
<span class="tok-fn">authorization</span>:
  <span class="tok-fn">default</span>: <span class="tok-num">deny</span>
  <span class="tok-fn">grants</span>:
    - <span class="tok-fn">rule_id</span>: invoke_issue_create
      <span class="tok-fn">principal_class</span>: operator
      <span class="tok-fn">graphs</span>: [acme/task/resolve-issue/v1]
      <span class="tok-fn">tools</span>:  [acme/tool/issues/create/v1]
      <span class="tok-fn">effects</span>: [write]
      <span class="tok-fn">scopes</span>:  [<span class="tok-str">"issues:acme/wayfoundry"</span>]
<span class="tok-fn">approval</span>:
  <span class="tok-fn">default</span>: <span class="tok-type">required</span>
  <span class="tok-fn">rules</span>:
    - <span class="tok-fn">rule_id</span>: issue_create_human_review
      <span class="tok-fn">decider_principal_classes</span>: [approver]
      <span class="tok-fn">decision</span>: authenticated_human
      <span class="tok-fn">self_approval</span>: <span class="tok-num">false</span>`
  };

  const RIGHT_SNIPPETS = {
    manifest: `<span class="tok-cmt">// internal/wayfoundrygen/manifest.gen.json (compiled)</span>
{
  <span class="tok-fn">"schema_version"</span>: <span class="tok-str">"0.1.0-alpha"</span>,
  <span class="tok-fn">"application_id"</span>: <span class="tok-str">"acme"</span>,
  <span class="tok-fn">"definition_digest"</span>: <span class="tok-str">"sha256:9f4c82b1d70a...e81a"</span>,
  <span class="tok-fn">"graphs"</span>: [
    {
      <span class="tok-fn">"id"</span>: <span class="tok-str">"acme/orchestrator/issue-triage/v1"</span>,
      <span class="tok-fn">"category"</span>: <span class="tok-str">"orchestrator"</span>,
      <span class="tok-fn">"calls"</span>: [
        <span class="tok-str">"acme/context/evidence-search/v1"</span>,
        <span class="tok-str">"acme/task/resolve-issue/v1"</span>
      ],
      <span class="tok-fn">"direct_tools"</span>: [] <span class="tok-cmt">// statically verified empty</span>
    }
  ],
  <span class="tok-fn">"policies"</span>: { <span class="tok-fn">"default"</span>: <span class="tok-str">"deny"</span>, <span class="tok-fn">"approval_rules"</span>: <span class="tok-num">1</span> }
}`,
    check: `<span class="tok-cmt">$ wayfoundry check --repo docs/examples/issue-triage --release</span>

<span class="tok-str">✓</span> Graph topology acyclic &amp; all routes reachable        <span class="tok-cmt">[3 graphs]</span>
<span class="tok-str">✓</span> Capability boundaries verified (orch/ctx/task)     <span class="tok-cmt">[0 violations]</span>
<span class="tok-str">✓</span> Prompt templates &amp; JSON schemas validated          <span class="tok-cmt">[1 template]</span>
<span class="tok-str">✓</span> Policy authorization default=deny &amp; scopes valid   <span class="tok-cmt">[3 grants]</span>
<span class="tok-str">✓</span> Mutating tools declare recovery + approval rules   <span class="tok-cmt">[issues/create]</span>
<span class="tok-str">✓</span> Generated bindings match manifest digest           <span class="tok-cmt">[sha256:9f4c…e81a]</span>

<span class="tok-type">RELEASE CHECK PASSED</span> (exit code 0)`
  };

  function initCodeCompare() {
    const leftEl = document.getElementById("code-left");
    const rightEl = document.getElementById("code-right");
    leftEl.innerHTML = LEFT_SNIPPETS.orchestrator;
    rightEl.innerHTML = RIGHT_SNIPPETS.manifest;

    document.querySelectorAll("[data-code-left]").forEach((btn) => {
      btn.addEventListener("click", () => {
        document.querySelectorAll("[data-code-left]").forEach((b) => b.classList.toggle("active", b === btn));
        leftEl.innerHTML = LEFT_SNIPPETS[btn.dataset.codeLeft] || "";
      });
    });

    document.querySelectorAll("[data-code-right]").forEach((btn) => {
      btn.addEventListener("click", () => {
        document.querySelectorAll("[data-code-right]").forEach((b) => b.classList.toggle("active", b === btn));
        rightEl.innerHTML = RIGHT_SNIPPETS[btn.dataset.codeRight] || "";
      });
    });
  }

  /* =========================================================================
     6. QUICKSTART CLI TABS + COPY TO CLIPBOARD
     ========================================================================= */
  const CLI_SNIPPETS = {
    scaffold: `# Scaffold a new convention-first application (lower_snake APP_ID + PATH)
wayfoundry new my_triage_app ./my-triage-app --module example.com/my-triage-app
wayfoundry generate graph task greet --major 1 --repo ./my-triage-app

# Resolve Go SDK module dependencies
go -C ./my-triage-app mod tidy`,
    compile: `# Statically compile graphs, tools, prompts & typed bindings
wayfoundry compile --repo ./my-triage-app

# Run strict release conformance checks before shipping
wayfoundry check --repo ./my-triage-app --release

# Render a compiled graph to Mermaid
wayfoundry graph --repo ./my-triage-app --format mermaid my_triage_app/task/greet/v1`,
    run: `# Start the Issue Triage orchestrator (pauses in waiting_approval)
wayfoundry run acme/orchestrator/issue-triage/v1 \\
  --repo docs/examples/issue-triage \\
  --input docs/examples/issue-triage/input.json --wait

# Inspect pending approval & approve as an independent approver
wayfoundry approvals list --repo docs/examples/issue-triage
wayfoundry approvals approve <APPROVAL_ID> --repo docs/examples/issue-triage \\
  --principal user:reviewer --principal-class approver --reason "Verified" --resume`,
    inspect: `# Launch the standalone run inspector (zero runtime coupling)
wayfoundry-ui serve --demo

# Or inspect a local SQLite repo or exported audit zip bundle
wayfoundry-ui serve --repo ./my-triage-app`
  };

  function showToast(msg) {
    const el = document.getElementById("copy-feedback");
    if (!el) return;
    el.textContent = msg;
    el.classList.add("show");
    clearTimeout(showToast._t);
    showToast._t = setTimeout(() => el.classList.remove("show"), 1900);
  }

  function initCLIAndCopy() {
    const cliCode = document.getElementById("cli-code");
    cliCode.textContent = CLI_SNIPPETS.scaffold;

    document.querySelectorAll("[data-cli]").forEach((tab) => {
      tab.addEventListener("click", () => {
        document.querySelectorAll("[data-cli]").forEach((t) => t.classList.toggle("active", t === tab));
        cliCode.textContent = CLI_SNIPPETS[tab.dataset.cli] || "";
      });
    });

    document.querySelectorAll("[data-copy-target]").forEach((btn) => {
      btn.addEventListener("click", async () => {
        const target = document.getElementById(btn.dataset.copyTarget);
        if (!target) return;
        const text = target.textContent.trim();
        try {
          await navigator.clipboard.writeText(text);
          showToast("Copied to clipboard");
        } catch {
          showToast("Select and copy manually");
        }
      });
    });
  }

  /* =========================================================================
     7. LIVE GITHUB RELEASES DOWNLOADS & VERSION SYNC
     ========================================================================= */
  const GITHUB_REPO = "dustinnoe/wayfoundry";
  const GITHUB_RELEASES_PAGE = `https://github.com/${GITHUB_REPO}/releases`;
  const GITHUB_RELEASES_API = `https://api.github.com/repos/${GITHUB_REPO}/releases?per_page=10`;
  const GITHUB_DOWNLOAD_PREFIX = `https://github.com/${GITHUB_REPO}/releases/download/`;
  const RELEASE_CACHE_KEY = "wayfoundry_latest_release_v1";
  const RELEASE_CACHE_TTL_MS = 5 * 60 * 1000;

  const PLATFORM_LABELS = {
    darwin_arm64: "macOS (arm64)",
    darwin_amd64: "macOS (amd64)",
    windows_amd64: "Windows (amd64)",
    windows_arm64: "Windows (arm64)",
    linux_amd64: "Linux (amd64)",
    linux_arm64: "Linux (arm64)"
  };

  function isSafeGitHubReleaseURL(url, prefix) {
    return typeof url === "string" && url.startsWith(prefix);
  }

  function formatBytes(bytes) {
    if (typeof bytes !== "number" || !Number.isFinite(bytes) || bytes <= 0) return "";
    if (bytes >= 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MiB`;
    if (bytes >= 1024) return `${Math.round(bytes / 1024)} KiB`;
    return `${bytes} B`;
  }

  async function detectPlatformKey() {
    const ua = (navigator.userAgent || "").toLowerCase();
    const plat = (navigator.platform || "").toLowerCase();
    let os = "linux";
    let arch = "amd64";

    if (ua.includes("win") || plat.includes("win")) {
      os = "windows";
    } else if (ua.includes("mac") || plat.includes("mac")) {
      os = "darwin";
    }

    if (ua.includes("arm64") || ua.includes("aarch64")) {
      arch = "arm64";
    } else if (os === "darwin") {
      // Most modern Macs are Apple Silicon; UA hints below refine this when supported.
      arch = "arm64";
    }

    if (navigator.userAgentData && typeof navigator.userAgentData.getHighEntropyValues === "function") {
      try {
        const hints = await navigator.userAgentData.getHighEntropyValues(["architecture", "platform"]);
        const hPlat = (hints.platform || "").toLowerCase();
        const hArch = (hints.architecture || "").toLowerCase();
        if (hPlat.includes("win")) os = "windows";
        else if (hPlat.includes("mac")) os = "darwin";
        else if (hPlat.includes("linux")) os = "linux";

        if (hArch === "arm") arch = "arm64";
        else if (hArch === "x86") arch = "amd64";
      } catch {
        // Ignore User-Agent Client Hints rejection and keep UA fallback.
      }
    }

    const key = `${os}_${arch}`;
    return PLATFORM_LABELS[key] ? key : "linux_amd64";
  }

  function readCachedRelease() {
    try {
      const raw = sessionStorage.getItem(RELEASE_CACHE_KEY);
      if (!raw) return null;
      const parsed = JSON.parse(raw);
      if (!parsed || typeof parsed.ts !== "number" || Date.now() - parsed.ts > RELEASE_CACHE_TTL_MS) {
        return null;
      }
      return parsed.release || null;
    } catch {
      return null;
    }
  }

  function writeCachedRelease(release) {
    try {
      sessionStorage.setItem(RELEASE_CACHE_KEY, JSON.stringify({ ts: Date.now(), release }));
    } catch {
      // Ignore private-mode storage errors.
    }
  }

  function selectLatestRelease(list) {
    if (!Array.isArray(list)) return null;
    const published = list.filter((r) => r && !r.draft && typeof r.tag_name === "string" && r.tag_name.length > 0);
    if (published.length === 0) return null;
    // Prefer the newest stable release when available; otherwise show the newest pre-release.
    return published.find((r) => !r.prerelease) || published[0];
  }

  async function fetchLatestGitHubRelease() {
    const cached = readCachedRelease();
    if (cached) return cached;

    const resp = await fetch(GITHUB_RELEASES_API, {
      headers: { Accept: "application/vnd.github+json" }
    });
    if (!resp.ok) {
      throw new Error(`GitHub API HTTP ${resp.status}`);
    }
    const data = await resp.json();
    const chosen = selectLatestRelease(data);
    if (!chosen) return null;

    const normalized = {
      tag: chosen.tag_name,
      prerelease: Boolean(chosen.prerelease),
      publishedAt: chosen.published_at || "",
      htmlUrl: isSafeGitHubReleaseURL(chosen.html_url, GITHUB_RELEASES_PAGE) ? chosen.html_url : GITHUB_RELEASES_PAGE,
      assets: Array.isArray(chosen.assets)
        ? chosen.assets
            .filter((a) => a && typeof a.name === "string" && isSafeGitHubReleaseURL(a.browser_download_url, GITHUB_DOWNLOAD_PREFIX))
            .map((a) => ({ name: a.name, url: a.browser_download_url, size: a.size }))
        : []
    };
    writeCachedRelease(normalized);
    return normalized;
  }

  function findReleaseAsset(release, component, platformKey) {
    if (!release || !Array.isArray(release.assets)) return null;
    const ext = platformKey.startsWith("windows_") ? ".zip" : ".tar.gz";
    const expected = `${component}_${release.tag}_${platformKey}${ext}`;
    return release.assets.find((a) => a.name === expected) || null;
  }

  async function initLatestReleaseDownloads() {
    const platformSelect = document.getElementById("download-platform-select");
    const heroBtn = document.getElementById("hero-download-btn");
    const heroLabel = document.getElementById("hero-download-label");
    const channelPill = document.getElementById("release-channel-pill");
    const releaseSummary = document.getElementById("release-summary");

    const wfLink = document.getElementById("dl-wf-link");
    const wfBtnLabel = document.getElementById("dl-wf-btn-label");
    const wfFilename = document.getElementById("dl-wf-filename");
    const wfSize = document.getElementById("dl-wf-size");
    const wfGo = document.getElementById("dl-wf-go");

    const uiLink = document.getElementById("dl-ui-link");
    const uiBtnLabel = document.getElementById("dl-ui-btn-label");
    const uiFilename = document.getElementById("dl-ui-filename");
    const uiSize = document.getElementById("dl-ui-size");
    const uiGo = document.getElementById("dl-ui-go");

    const checksumsLink = document.getElementById("dl-checksums-link");
    const sbomWfLink = document.getElementById("dl-sbom-wf-link");
    const sbomUiLink = document.getElementById("dl-sbom-ui-link");
    const notesLink = document.getElementById("dl-release-notes-link");

    const detected = await detectPlatformKey();
    if (platformSelect && PLATFORM_LABELS[detected]) {
      platformSelect.value = detected;
    }

    let activeRelease = null;

    function applyPlatformSelection() {
      const platformKey = (platformSelect && platformSelect.value) || detected;
      const platLabel = PLATFORM_LABELS[platformKey] || platformKey;
      if (!activeRelease) return;

      const wfAsset = findReleaseAsset(activeRelease, "wayfoundry", platformKey);
      const uiAsset = findReleaseAsset(activeRelease, "wayfoundry-ui", platformKey);

      if (heroBtn && heroLabel) {
        if (wfAsset) {
          heroBtn.href = wfAsset.url;
          heroBtn.title = `Direct GitHub download: ${wfAsset.name}`;
          heroLabel.textContent = `Download ${activeRelease.tag} (${platLabel})`;
        } else {
          heroBtn.href = activeRelease.htmlUrl;
          heroLabel.textContent = `Download ${activeRelease.tag}`;
        }
      }

      if (wfLink && wfBtnLabel && wfFilename && wfSize) {
        if (wfAsset) {
          wfLink.href = wfAsset.url;
          wfBtnLabel.textContent = `Download for ${platLabel}`;
          wfFilename.textContent = wfAsset.name;
          wfSize.textContent = formatBytes(wfAsset.size) || "GitHub Release";
        } else {
          wfLink.href = activeRelease.htmlUrl;
          wfBtnLabel.textContent = "Download on GitHub";
          wfFilename.textContent = `${activeRelease.tag} (${platLabel})`;
          wfSize.textContent = "GitHub Release";
        }
      }

      if (uiLink && uiBtnLabel && uiFilename && uiSize) {
        if (uiAsset) {
          uiLink.href = uiAsset.url;
          uiBtnLabel.textContent = `Download for ${platLabel}`;
          uiFilename.textContent = uiAsset.name;
          uiSize.textContent = formatBytes(uiAsset.size) || "GitHub Release";
        } else {
          uiLink.href = activeRelease.htmlUrl;
          uiBtnLabel.textContent = "Download on GitHub";
          uiFilename.textContent = `${activeRelease.tag} (${platLabel})`;
          uiSize.textContent = "GitHub Release";
        }
      }
    }

    if (platformSelect) {
      platformSelect.addEventListener("change", applyPlatformSelection);
    }

    try {
      const release = await fetchLatestGitHubRelease();
      if (!release) return;
      activeRelease = release;

      // Sync every version badge on the page (header, download card, footer) with GitHub's latest release tag.
      document.querySelectorAll("[data-latest-release-version]").forEach((el) => {
        el.textContent = release.tag;
      });

      if (channelPill) {
        channelPill.textContent = release.prerelease ? "Pre-release" : "Latest";
        channelPill.classList.toggle("is-stable", !release.prerelease);
        channelPill.classList.remove("hidden");
      }

      if (releaseSummary && release.publishedAt) {
        const dt = new Date(release.publishedAt);
        if (!Number.isNaN(dt.getTime())) {
          const dateStr = dt.toLocaleDateString("en-US", { year: "numeric", month: "short", day: "numeric", timeZone: "UTC" });
          releaseSummary.textContent = `Published ${dateStr} on GitHub Releases — zero-dependency binaries streamed directly from GitHub with SHA-256 checksums and SLSA provenance.`;
        }
      }

      if (wfGo) {
        wfGo.textContent = `go install github.com/${GITHUB_REPO}/wayfoundry/cmd/wayfoundry@${release.tag}`;
      }
      if (uiGo) {
        uiGo.textContent = `go install github.com/${GITHUB_REPO}/wayfoundry-ui/cmd/wayfoundry-ui@${release.tag}`;
      }

      const checksumsAsset = release.assets.find((a) => a.name === "checksums.txt");
      const sbomWfAsset = release.assets.find((a) => a.name === `wayfoundry_${release.tag}_sbom.spdx.json`);
      const sbomUiAsset = release.assets.find((a) => a.name === `wayfoundry-ui_${release.tag}_sbom.spdx.json`);

      if (checksumsLink) checksumsLink.href = checksumsAsset ? checksumsAsset.url : release.htmlUrl;
      if (sbomWfLink) sbomWfLink.href = sbomWfAsset ? sbomWfAsset.url : release.htmlUrl;
      if (sbomUiLink) sbomUiLink.href = sbomUiAsset ? sbomUiAsset.url : release.htmlUrl;
      if (notesLink) {
        notesLink.href = release.htmlUrl;
        notesLink.innerHTML = `All ${release.tag} assets &amp; release notes on GitHub &rarr;`;
      }

      applyPlatformSelection();
    } catch {
      // Graceful fallback: keep static links pointing straight to GitHub Releases.
    }
  }

  /* =========================================================================
     BOOTSTRAP
     ========================================================================= */
  document.addEventListener("DOMContentLoaded", () => {
    const canvas = document.getElementById("bg-field");
    if (canvas) new BackgroundField(canvas);
    initSpotlights();
    new GraphStudio();
    initArchitectureExplorer();
    initCodeCompare();
    initCLIAndCopy();
    initLatestReleaseDownloads();
  });
})();
