(() => {
  "use strict";

  const state = {
    view: "graph", // "graph" | "simverse"
    info: null,
    activeRunId: "",
    runData: null,
    events: [],
    traces: [],
    pendingApprovals: [],
    simverse: null,
    crashArmed: false,
    crashedRunId: "",
    crashMessage: "",
    starting: false,
  };

  const $ = (id) => document.getElementById(id);

  function esc(str) {
    return String(str ?? "")
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function fmtJSON(v) {
    if (typeof v === "string") {
      try { return JSON.stringify(JSON.parse(v), null, 2); } catch { return v; }
    }
    try { return JSON.stringify(v, null, 2); } catch { return String(v); }
  }

  function toast(msg, kind = "info") {
    const el = document.createElement("div");
    el.className = `toast toast-${kind}`;
    el.textContent = msg;
    $("toast-area").appendChild(el);
    setTimeout(() => el.remove(), 4200);
  }

  async function api(path, opts = {}) {
    const res = await fetch(path, {
      headers: { "Content-Type": "application/json", ...(opts.headers || {}) },
      ...opts,
    });
    const text = await res.text();
    let data = {};
    try { data = text ? JSON.parse(text) : {}; } catch { data = { raw: text }; }
    if (!res.ok) {
      const err = new Error(data.error || `HTTP ${res.status}`);
      err.status = res.status;
      err.code = data.code || "";
      err.kind = data.kind || "";
      throw err;
    }
    return data;
  }

  // ---------------------------------------------------------------------------
  // View Switching (Strictly ONE view on screen at a time)
  // ---------------------------------------------------------------------------
  function switchView(view) {
    state.view = view;
    $("view-graph").classList.toggle("hidden", view !== "graph");
    $("view-simverse").classList.toggle("hidden", view !== "simverse");
    $("nav-graph").classList.toggle("active", view === "graph");
    $("nav-simverse").classList.toggle("active", view === "simverse");
    if (view === "simverse") {
      loadSimverseState();
    }
  }

  // ---------------------------------------------------------------------------
  // Topology Definition for Full Visual SVG Graph (Orchestrator + 4 Subgraphs)
  // ---------------------------------------------------------------------------
  const SUBGRAPHS = [
    {
      id: "investigate",
      label: "ContextGraph · investigate-incident",
      tag: "READ-ONLY",
      x: 280, y: 24, w: 625, h: 274,
      nodes: ["inspect_jira", "inspect_git_hub", "inspect_slack", "inspect_firewall", "inspect_switch", "join_evidence", "score_risk", "assess_incident", "commit_dossier"],
    },
    {
      id: "contain_identities",
      label: "Task · contain-identities",
      tag: "COLLECTION · DESTROY",
      x: 24, y: 344, w: 458, h: 250,
      nodes: ["tok_1", "tok_2", "remove_collaborator", "revoke_slack_session"],
    },
    {
      id: "contain_network",
      label: "Task · contain-network",
      tag: "PARALLEL · LOOP",
      x: 506, y: 344, w: 392, h: 250,
      nodes: ["block_c2_egress", "isolate_workstation", "verify_devices"],
    },
    {
      id: "report_close",
      label: "Task · report-and-close",
      tag: "WRITE · COMMUNICATE",
      x: 922, y: 344, w: 282, h: 250,
      nodes: ["load_dossier", "update_jira_ticket", "notify_sec_ops", "commit_audit_report"],
    },
  ];

  const NODES = {
    // Row 1: Orchestrator entry
    init_incident:            { x: 24,   y: 136, w: 108, h: 48, title: "Init",          sub: "orchestrator" },
    stamp_incident_id:        { x: 152,  y: 136, w: 108, h: 48, title: "Stamp ID",      sub: "ctx.Now/Rand" },

    // Subgraph 1: ContextGraph investigate-incident (5-way parallel -> join -> risk -> LLM -> dossier)
    inspect_jira:             { x: 300,  y: 54,  w: 112, h: 38, title: "Jira",          sub: "read SEC",    twin: "jira" },
    inspect_git_hub:          { x: 300,  y: 100, w: 112, h: 38, title: "GitHub",        sub: "read org",    twin: "github" },
    inspect_slack:            { x: 300,  y: 146, w: 112, h: 38, title: "Slack",         sub: "read #secops",twin: "slack" },
    inspect_firewall:         { x: 300,  y: 192, w: 112, h: 38, title: "fw01 PAN-OS",   sub: "read policy", twin: "fw01" },
    inspect_switch:           { x: 300,  y: 238, w: 112, h: 38, title: "sw01 Cisco",    sub: "ssh ifaces",  twin: "sw01" },
    join_evidence:            { x: 444,  y: 142, w: 82,  h: 44, title: "Join",          sub: "5 branches" },
    score_risk:               { x: 548,  y: 142, w: 98,  h: 44, title: "Score Risk",    sub: "pure IOCs" },
    assess_incident:          { x: 668,  y: 142, w: 102, h: 44, title: "LLM Analyst",   sub: "structured",  isLLM: true },
    commit_dossier:           { x: 792,  y: 142, w: 98,  h: 44, title: "Dossier",       sub: "artifact" },

    // Row 1 Right: Router & Workflow Gate / Monitor-Only
    route_severity:           { x: 930,  y: 136, w: 118, h: 48, title: "Route",         sub: "severity" },
    approve_containment_plan: { x: 1084, y: 80,  w: 192, h: 52, title: "Approve Plan",  sub: "workflow gate" },
    mark_monitor_only:        { x: 1084, y: 192, w: 192, h: 48, title: "Monitor Only",  sub: "skip containment" },

    // Subgraph 2: Task contain-identities
    tok_1:                    { x: 44,   y: 404, w: 124, h: 46, title: "tok-ci-001",    sub: "destroy PAT", twin: "github", aliasNode: "revoke_one_token" },
    tok_2:                    { x: 44,   y: 492, w: 124, h: 46, title: "tok-ci-002",    sub: "destroy PAT", twin: "github", aliasNode: "revoke_one_token" },
    remove_collaborator:      { x: 208,  y: 448, w: 118, h: 48, title: "Drop svc-ci",   sub: "github repo", twin: "github" },
    revoke_slack_session:     { x: 348,  y: 448, w: 118, h: 48, title: "Revoke Slack",  sub: "U00000004",   twin: "slack" },

    // Subgraph 3: Task contain-network
    block_c2_egress:          { x: 526,  y: 404, w: 136, h: 46, title: "Block C2 IP",   sub: "fw01 PAN-OS", twin: "fw01" },
    isolate_workstation:      { x: 526,  y: 492, w: 136, h: 46, title: "Shutdown Port", sub: "sw01 SSH",    twin: "sw01" },
    verify_devices:           { x: 718,  y: 448, w: 156, h: 48, title: "Verify Devices",sub: "loop ≤ 3",    twin: "fw01" },

    // Subgraph 4: Task report-and-close
    load_dossier:             { x: 940,  y: 404, w: 114, h: 44, title: "Read Dossier",  sub: "artifact" },
    update_jira_ticket:       { x: 1074, y: 404, w: 114, h: 44, title: "Update Jira",   sub: "idem-key",    twin: "jira" },
    notify_sec_ops:           { x: 940,  y: 494, w: 114, h: 44, title: "Post #secops",  sub: "communicate", twin: "slack" },
    commit_audit_report:      { x: 1074, y: 494, w: 114, h: 44, title: "Audit Report",  sub: "artifact" },

    // Finish
    finish_incident:          { x: 1226, y: 448, w: 80,  h: 48, title: "Finish",        sub: "done" },
  };

  function centerRight(id) { const n = NODES[id]; return [n.x + n.w, n.y + n.h / 2]; }
  function centerLeft(id)  { const n = NODES[id]; return [n.x, n.y + n.h / 2]; }
  function centerBottom(id){ const n = NODES[id]; return [n.x + n.w / 2, n.y + n.h]; }
  function centerTop(id)   { const n = NODES[id]; return [n.x + n.w / 2, n.y]; }

  function cubicH(a, b) {
    const dx = Math.max(24, Math.abs(b[0] - a[0]) * 0.45);
    return `M ${a[0]} ${a[1]} C ${a[0] + dx} ${a[1]}, ${b[0] - dx} ${b[1]}, ${b[0]} ${b[1]}`;
  }

  // ---------------------------------------------------------------------------
  // Derive Live Graph State From Events & Pending Approvals
  // ---------------------------------------------------------------------------
  function computeGraphState() {
    const nodeState = {};
    const nodeRetries = {};
    const nodeReconciling = {};
    const nodeFaults = {}; // key (node or tok_1/tok_2) -> { code, message, retries, reconciling, paused }
    const opToNodeKey = {}; // operation_id -> visual node key ("tok_1", "tok_2", or shortNode)
    const tokState = {}; // "tok_1" | "tok_2" -> "running" | "retrying" | "succeeded" | "failed"
    let chosenRoute = "";
    let verifyAttempts = 0;
    let currentActivity = "";
    let activeSubgraph = "";
    const artifacts = [];
    const pendingScopes = new Set();

    for (const ap of state.pendingApprovals) {
      for (const sc of (ap.proposal && ap.proposal.resource_scopes) || []) {
        pendingScopes.add(sc);
      }
    }

    function mapScopesToTokKey(scopes) {
      for (const sc of scopes || []) {
        if (sc === "github:token/tok-ci-001") return "tok_1";
        if (sc === "github:token/tok-ci-002") return "tok_2";
      }
      return "";
    }

    for (const ev of state.events) {
      const nid = ev.execution && ev.execution.node_id ? ev.execution.node_id : "";
      const shortNode = nid.includes("#") ? nid.split("#")[1] : nid;
      const gid = ev.execution && ev.execution.graph_id ? ev.execution.graph_id : "";
      const d = ev.data || {};

      // Correlate operation_id to per-token visual nodes (tok_1 / tok_2) so Collection branches light up individually.
      if (ev.type === "tool.authorization_decided" && d.operation_id) {
        const tk = mapScopesToTokKey(d.resource_scopes);
        if (tk) opToNodeKey[d.operation_id] = tk;
        else if (shortNode) opToNodeKey[d.operation_id] = shortNode;
      } else if (ev.type === "approval.requested" && d.proposal && d.proposal.operation_id) {
        const tk = mapScopesToTokKey(d.proposal.resource_scopes);
        if (tk) opToNodeKey[d.proposal.operation_id] = tk;
        else if (shortNode) opToNodeKey[d.proposal.operation_id] = shortNode;
      }

      const opKey = (d.operation_id && opToNodeKey[d.operation_id]) || shortNode;
      const isTokOp = opKey === "tok_1" || opKey === "tok_2";

      if (ev.type === "node.started" && shortNode) {
        nodeState[shortNode] = "running";
        delete nodeFaults[shortNode];
        if (shortNode === "verify_devices") verifyAttempts++;
        currentActivity = `${shortGraphName(gid)} → ${shortNode}`;
        activeSubgraph = mapSubgraph(gid);
      } else if (ev.type === "effect.started" && opKey) {
        if (isTokOp) {
          tokState[opKey] = "running";
          delete nodeFaults[opKey];
        }
      } else if (ev.type === "node.retry_scheduled" && shortNode) {
        const targetKey = opKey || shortNode;
        const attemptNum = d.attempt || ((nodeRetries[targetKey] || 0) + 1);
        nodeRetries[targetKey] = attemptNum;
        nodeRetries[shortNode] = attemptNum;
        nodeState[shortNode] = "retrying";
        if (isTokOp) tokState[opKey] = "retrying";
        const f = d.failure || {};
        nodeFaults[targetKey] = {
          node: targetKey,
          code: f.code || "RETRYING",
          message: f.message || "Transient dependency outage",
          retries: attemptNum,
          reconciling: false,
          paused: false,
        };
        currentActivity = `Retrying ${targetKey} (#${attemptNum}) — ${f.code || "outage"}: ${f.message || "retrying"}`;
        activeSubgraph = mapSubgraph(gid);
      } else if (ev.type === "effect.reconciliation_started" && opKey) {
        nodeReconciling[opKey] = true;
        if (shortNode) nodeReconciling[shortNode] = true;
        if (isTokOp) tokState[opKey] = "retrying";
        else if (shortNode) nodeState[shortNode] = "retrying";
        nodeFaults[opKey] = {
          ...(nodeFaults[opKey] || {}),
          node: opKey,
          code: (nodeFaults[opKey] && nodeFaults[opKey].code) || "RECONCILING",
          message: (nodeFaults[opKey] && nodeFaults[opKey].message) || "Verifying remote state against live Simverse twin",
          reconciling: true,
          paused: false,
        };
        currentActivity = `Reconciling ${opKey} against live Simverse state…`;
      } else if (ev.type === "effect.reconciliation_completed" && opKey) {
        nodeReconciling[opKey] = false;
        if (shortNode) nodeReconciling[shortNode] = false;
        if (d.outcome === "unknown" || d.failure) {
          const f = d.failure || {};
          if (isTokOp) tokState[opKey] = "retrying";
          else if (shortNode) nodeState[shortNode] = "retrying";
          nodeFaults[opKey] = {
            node: opKey,
            code: f.code || "RECONCILE_FAILED",
            message: f.message || "Service unreachable during reconciliation",
            retries: nodeRetries[opKey] || 0,
            reconciling: false,
            paused: true,
          };
          currentActivity = `Outage on ${opKey}: ${f.code || "RECONCILE_FAILED"} (${f.message || "unreachable"})`;
        } else {
          delete nodeFaults[opKey];
        }
      } else if (ev.type === "effect.completed" && opKey) {
        if (d.outcome_status === "ok") {
          delete nodeFaults[opKey];
          if (isTokOp) tokState[opKey] = "succeeded";
        } else if (d.outcome_status === "unknown" || d.outcome_status === "failed") {
          const f = d.failure || {};
          if (isTokOp) tokState[opKey] = "failed";
          nodeFaults[opKey] = {
            node: opKey,
            code: f.code || "EFFECT_FAILED",
            message: f.message || "External call failed",
            retries: nodeRetries[opKey] || 0,
            reconciling: false,
            paused: false,
          };
        }
      } else if (ev.type === "node.completed" && shortNode) {
        nodeState[shortNode] = d.status === "succeeded" ? "succeeded" : "failed";
        nodeReconciling[shortNode] = false;
        if (d.status === "succeeded") {
          delete nodeFaults[shortNode];
        } else if (d.failure) {
          nodeFaults[shortNode] = {
            node: shortNode,
            code: d.failure.code || "NODE_FAILED",
            message: d.failure.message || "",
            retries: nodeRetries[shortNode] || 0,
            reconciling: false,
            paused: false,
          };
        }
      } else if (ev.type === "approval.requested" && shortNode) {
        nodeState[shortNode] = "waiting";
        currentActivity = `Paused at ${shortNode} (awaiting human approval)`;
        activeSubgraph = mapSubgraph(gid);
      } else if (ev.type === "approval.decided" && shortNode) {
        if (d.status === "approved" && nodeState[shortNode] === "waiting") {
          nodeState[shortNode] = "running";
        }
      } else if (ev.type === "run.status_changed") {
        if (d.to === "running" || d.to === "queued") {
          // Clear paused outage badges on nodes that are about to resume
          for (const k of Object.keys(nodeFaults)) {
            if (nodeFaults[k].paused) nodeFaults[k].paused = false;
          }
        }
      } else if (ev.type === "edge.traversed" && d.on === "route") {
        if (String(d.from || "").endsWith("#route_severity")) {
          chosenRoute = d.route_key || "";
        }
      } else if (ev.type === "artifact.committed") {
        artifacts.push({ id: d.artifact_id, digest: d.digest, node: shortNode });
      }
    }

    // Per-item token state for Collection (shows branch checkpointing + outages directly on graph!).
    const ghTokens = (state.simverse && state.simverse.github && state.simverse.github.tokens) || [];
    const tokRevoked = (id) => ghTokens.some((t) => t.id === id && t.revoked);
    const inIdentities = nodeState.select_tokens || nodeState.revoke_one_token || nodeState.join_token_revocations;

    for (const [key, tokId] of [["tok_1", "tok-ci-001"], ["tok_2", "tok-ci-002"]]) {
      if (pendingScopes.has(`github:token/${tokId}`)) {
        nodeState[key] = "waiting";
      } else if (tokState[key]) {
        nodeState[key] = tokState[key];
      } else if (inIdentities && (tokRevoked(tokId) || nodeState.join_token_revocations === "succeeded")) {
        nodeState[key] = "succeeded";
      } else if (nodeState.revoke_one_token === "running") {
        nodeState[key] = "running";
      }
    }

    // Per-branch network state for Parallel (shows branch checkpointing directly on graph!).
    const hasFwPending = [...pendingScopes].some((s) => s.startsWith("firewall:fw01/"));
    const hasSwPending = [...pendingScopes].some((s) => s.startsWith("switch:sw01/"));
    if (hasFwPending) nodeState.block_c2_egress = "waiting";
    if (hasSwPending) nodeState.isolate_workstation = "waiting";

    const isMonitor = chosenRoute === "monitor_only";
    if (isMonitor) {
      for (const k of ["approve_containment_plan", "tok_1", "tok_2", "remove_collaborator", "revoke_slack_session", "block_c2_egress", "isolate_workstation", "verify_devices"]) {
        nodeState[k] = "skipped";
      }
    } else if (chosenRoute === "full_containment") {
      nodeState.mark_monitor_only = "skipped";
    }

    const activeOutages = Object.values(nodeFaults).filter((f) => f && (f.retries > 0 || f.reconciling || f.paused));

    return { nodeState, nodeRetries, nodeReconciling, nodeFaults, activeOutages, chosenRoute, verifyAttempts, currentActivity, activeSubgraph, artifacts, isMonitor };
  }

  function shortGraphName(gid) {
    if (!gid) return "orchestrator";
    const parts = gid.split("/");
    return parts.length >= 3 ? parts[2] : gid;
  }

  function mapSubgraph(gid) {
    if (gid.includes("investigate-incident")) return "investigate";
    if (gid.includes("contain-identities")) return "contain_identities";
    if (gid.includes("contain-network")) return "contain_network";
    if (gid.includes("report-and-close")) return "report_close";
    return "";
  }

  function subgraphStatus(sg, nodeState, isMonitor) {
    if (isMonitor && (sg.id === "contain_identities" || sg.id === "contain_network")) return "skipped";
    const sts = sg.nodes.map((id) => nodeState[id] || "pending");
    if (sts.includes("failed")) return "outage";
    if (sts.includes("retrying")) return "outage";
    if (sts.includes("waiting")) return "waiting";
    if (sts.includes("running")) return "active";
    if (sts.every((s) => s === "succeeded")) return "done";
    if (sts.some((s) => s === "succeeded")) return "active";
    return "pending";
  }

  function edgeClass(fromId, toId, nodeState, skipped = false) {
    if (skipped) return "edge-skipped";
    const a = nodeState[fromId] || "pending";
    const b = nodeState[toId] || "pending";
    if (a === "succeeded" && (b === "succeeded" || b === "waiting")) return "edge-done";
    if (a === "succeeded" && b === "running") return "edge-active";
    if (a === "running") return "edge-active";
    return "";
  }

  // ---------------------------------------------------------------------------
  // Render Interactive SVG Graph
  // ---------------------------------------------------------------------------
  function renderGraph() {
    const g = computeGraphState();
    const ns = g.nodeState;

    // Update stage header status
    const run = state.runData && state.runData.run ? state.runData.run : null;
    const st = run ? run.status : "ready";
    const pill = $("run-status-pill");
    pill.textContent = st.replace(/_/g, " ").toUpperCase();
    pill.className = "run-pill " + (
      st === "succeeded" ? "pill-succeeded" :
      st === "waiting_approval" || st === "suspended" ? "pill-waiting" :
      st === "failed" || st === "outcome_unknown" || st === "partially_completed" ? "pill-failed" :
      st === "running" || st === "queued" ? "pill-running" : "pill-idle"
    );

    const attemptSuffix = run && run.attempt_number > 1 ? ` · Attempt #${run.attempt_number}` : "";
    if (!run) {
      $("stage-activity").innerHTML = `Click <strong>▶ Run</strong> to start autonomous incident response against Simverse.`;
    } else if (st === "succeeded") {
      $("stage-activity").innerHTML = `Completed cleanly${attemptSuffix} · <strong>${esc(g.chosenRoute || "finished")}</strong> (${state.events.length} durable events)`;
    } else if (st === "suspended") {
      const f = run.failure || {};
      $("stage-activity").innerHTML = `Suspended on service outage${attemptSuffix} — <strong>${esc(f.code || "DEPENDENCY_OUTAGE")}</strong> · restore system and click <strong>Resume</strong> below`;
    } else if (st === "waiting_approval") {
      const outNote = run.failure ? ` · <strong>sibling outage: ${esc(run.failure.code)}</strong>` : "";
      $("stage-activity").innerHTML = `Paused durably — <strong>${state.pendingApprovals.length} approval${state.pendingApprovals.length === 1 ? "" : "s"} required</strong> below${outNote}`;
    } else if (st === "failed" || st === "outcome_unknown" || st === "partially_completed") {
      $("stage-activity").innerHTML = `${esc(st.replace(/_/g, " "))}: <strong>${esc(run.failure?.code || "ERROR")}</strong> — ${esc(run.failure?.message || "")}`;
    } else {
      $("stage-activity").innerHTML = `Executing${attemptSuffix}: <strong>${esc(g.currentActivity || "workflow")}</strong>…`;
    }

    // Artifacts button
    $("artifact-count").textContent = String(g.artifacts.length);
    $("btn-artifacts").classList.toggle("hidden", g.artifacts.length === 0);

    // Build SVG edges
    const edges = [];
    const addEdge = (d, cls, label, lx, ly) => {
      edges.push(`<path class="wf-edge ${cls}" d="${d}" marker-end="url(#arrow-${cls === "edge-done" ? "done" : cls === "edge-active" ? "active" : "idle"})" />`);
      if (label) {
        edges.push(`<text class="edge-label ${cls}" x="${lx}" y="${ly}">${esc(label)}</text>`);
      }
    };

    // Orchestrator -> investigate subgraph
    addEdge(cubicH(centerRight("init_incident"), centerLeft("stamp_incident_id")), edgeClass("init_incident", "stamp_incident_id", ns));
    for (const twinNode of ["inspect_jira", "inspect_git_hub", "inspect_slack", "inspect_firewall", "inspect_switch"]) {
      addEdge(cubicH(centerRight("stamp_incident_id"), centerLeft(twinNode)), edgeClass("stamp_incident_id", twinNode, ns));
      addEdge(cubicH(centerRight(twinNode), centerLeft("join_evidence")), edgeClass(twinNode, "join_evidence", ns));
    }
    addEdge(cubicH(centerRight("join_evidence"), centerLeft("score_risk")), edgeClass("join_evidence", "score_risk", ns));
    addEdge(cubicH(centerRight("score_risk"), centerLeft("assess_incident")), edgeClass("score_risk", "assess_incident", ns));
    addEdge(cubicH(centerRight("assess_incident"), centerLeft("commit_dossier")), edgeClass("assess_incident", "commit_dossier", ns));
    addEdge(cubicH(centerRight("commit_dossier"), centerLeft("route_severity")), edgeClass("commit_dossier", "route_severity", ns));

    // Router branches
    const fullCls = edgeClass("route_severity", "approve_containment_plan", ns, g.isMonitor);
    const monCls  = edgeClass("route_severity", "mark_monitor_only", ns, g.chosenRoute === "full_containment");
    addEdge(cubicH(centerRight("route_severity"), centerLeft("approve_containment_plan")), fullCls, "critical", 1044, 102);
    addEdge(cubicH(centerRight("route_severity"), centerLeft("mark_monitor_only")), monCls, "monitor", 1042, 214);

    // S-curve from Approve Plan -> Contain Identities (Collection)
    const apOut = centerRight("approve_containment_plan");
    const apToIdCls = edgeClass("approve_containment_plan", "tok_1", ns, g.isMonitor);
    const sPath = `M ${apOut[0]} ${apOut[1]} L 1296 ${apOut[1]} L 1296 314 L 12 314 L 12 468 L 40 468`;
    addEdge(sPath, apToIdCls);

    // Monitor-only bypass curve -> report-and-close
    const monOut = centerBottom("mark_monitor_only");
    const monToRepCls = edgeClass("mark_monitor_only", "load_dossier", ns, g.chosenRoute === "full_containment");
    const monPath = `M ${monOut[0]} ${monOut[1]} C ${monOut[0]} 316, 997 316, 997 400`;
    addEdge(monPath, monToRepCls);

    // Contain Identities internal edges
    addEdge(cubicH(centerRight("tok_1"), centerLeft("remove_collaborator")), edgeClass("tok_1", "remove_collaborator", ns, g.isMonitor));
    addEdge(cubicH(centerRight("tok_2"), centerLeft("remove_collaborator")), edgeClass("tok_2", "remove_collaborator", ns, g.isMonitor));
    addEdge(cubicH(centerRight("remove_collaborator"), centerLeft("revoke_slack_session")), edgeClass("remove_collaborator", "revoke_slack_session", ns, g.isMonitor));

    // Contain Identities -> Contain Network (Parallel)
    addEdge(cubicH(centerRight("revoke_slack_session"), centerLeft("block_c2_egress")), edgeClass("revoke_slack_session", "block_c2_egress", ns, g.isMonitor));
    addEdge(cubicH(centerRight("revoke_slack_session"), centerLeft("isolate_workstation")), edgeClass("revoke_slack_session", "isolate_workstation", ns, g.isMonitor));

    // Contain Network internal + Convergence Loop back-arrow
    addEdge(cubicH(centerRight("block_c2_egress"), centerLeft("verify_devices")), edgeClass("block_c2_egress", "verify_devices", ns, g.isMonitor));
    addEdge(cubicH(centerRight("isolate_workstation"), centerLeft("verify_devices")), edgeClass("isolate_workstation", "verify_devices", ns, g.isMonitor));
    const vt = centerTop("verify_devices");
    const loopCls = ns.verify_devices === "succeeded" ? "edge-done" : (ns.verify_devices === "running" ? "edge-active" : (g.isMonitor ? "edge-skipped" : ""));
    addEdge(`M ${vt[0] + 24} ${vt[1]} C ${vt[0] + 24} ${vt[1] - 40}, ${vt[0] - 24} ${vt[1] - 40}, ${vt[0] - 24} ${vt[1] - 2}`, loopCls, `loop ${g.verifyAttempts}/3`, vt[0] - 22, vt[1] - 34);

    // Contain Network -> Report & Close
    addEdge(cubicH(centerRight("verify_devices"), centerLeft("load_dossier")), edgeClass("verify_devices", "load_dossier", ns, g.isMonitor));

    // Report & Close internal
    addEdge(cubicH(centerRight("load_dossier"), centerLeft("update_jira_ticket")), edgeClass("load_dossier", "update_jira_ticket", ns));
    const uj = centerBottom("update_jira_ticket");
    const ps = centerTop("notify_sec_ops");
    addEdge(`M ${uj[0]} ${uj[1]} C ${uj[0]} ${uj[1] + 24}, ${ps[0]} ${ps[1] - 24}, ${ps[0]} ${ps[1]}`, edgeClass("update_jira_ticket", "notify_sec_ops", ns));
    addEdge(cubicH(centerRight("notify_sec_ops"), centerLeft("commit_audit_report")), edgeClass("notify_sec_ops", "commit_audit_report", ns));

    // Report & Close -> Finish
    addEdge(cubicH(centerRight("commit_audit_report"), centerLeft("finish_incident")), edgeClass("commit_audit_report", "finish_incident", ns));

    // Render Subgraph containers
    const sgHTML = SUBGRAPHS.map((sg) => {
      const s = subgraphStatus(sg, ns, g.isMonitor);
      const cls = s === "active" ? "sg-active" : s === "waiting" ? "sg-waiting" : s === "outage" ? "sg-outage" : s === "done" ? "sg-done" : s === "skipped" ? "sg-skipped" : "";
      const rightTag = s === "active" ? "● RUNNING SUBGRAPH" : s === "waiting" ? "⏸ APPROVAL GATE" : s === "outage" ? "⚠ OUTAGE / RETRY" : s === "done" ? "✓ COMPLETE" : sg.tag;
      return `
        <g class="subgraph-group">
          <rect class="sg-box ${cls}" x="${sg.x}" y="${sg.y}" width="${sg.w}" height="${sg.h}" />
          <text class="sg-label ${cls}" x="${sg.x + 14}" y="${sg.y + 20}">${esc(sg.label)}</text>
          <text class="sg-tag ${cls}" x="${sg.x + sg.w - 14}" y="${sg.y + 20}" text-anchor="end">${esc(rightTag)}</text>
        </g>
      `;
    }).join("");

    // Render Nodes
    const nodesHTML = Object.entries(NODES).map(([id, n]) => {
      const stName = ns[id] || "pending";
      const matchName = n.aliasNode || id;
      const fault = g.nodeFaults[id] || g.nodeFaults[matchName];
      let subText = n.sub;
      if (g.nodeReconciling[id] || g.nodeReconciling[matchName]) {
        subText = "reconciling…";
      } else if (stName === "retrying" && fault && fault.paused) {
        subText = "outage · paused";
      } else if (stName === "retrying" && (g.nodeRetries[id] || g.nodeRetries[matchName])) {
        subText = `retry #${g.nodeRetries[id] || g.nodeRetries[matchName]}`;
      } else if (stName === "retrying") {
        subText = "outage · retrying";
      } else if (stName === "failed" && fault) {
        subText = "outage / failed";
      } else if (id === "verify_devices" && g.verifyAttempts > 0) {
        subText = `verified (${g.verifyAttempts}/3)`;
      }
      return `
        <g class="wf-node st-${stName}" data-node-id="${esc(id)}">
          <rect class="node-rect" x="${n.x}" y="${n.y}" width="${n.w}" height="${n.h}" />
          <circle class="node-dot" cx="${n.x + 13}" cy="${n.y + n.h / 2}" r="4" />
          <text class="node-title" x="${n.x + 24}" y="${n.y + n.h / 2 - 2}">${esc(n.title)}</text>
          <text class="node-sub" x="${n.x + 24}" y="${n.y + n.h / 2 + 12}">${esc(subText)}</text>
        </g>
      `;
    }).join("");

    $("graph-container").innerHTML = `
      <svg class="graph-svg" viewBox="0 0 1320 612" xmlns="http://www.w3.org/2000/svg">
        <defs>
          <marker id="arrow-idle" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
            <path d="M 0 1.5 L 8 5 L 0 8.5 z" fill="rgba(148,163,184,0.4)" />
          </marker>
          <marker id="arrow-done" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
            <path d="M 0 1.5 L 8 5 L 0 8.5 z" fill="#10b981" />
          </marker>
          <marker id="arrow-active" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
            <path d="M 0 1.5 L 8 5 L 0 8.5 z" fill="#38bdf8" />
          </marker>
        </defs>
        ${sgHTML}
        ${edges.join("")}
        ${nodesHTML}
      </svg>
    `;

    $("graph-container").querySelectorAll(".wf-node").forEach((el) => {
      el.addEventListener("click", () => openNodeDrawer(el.dataset.nodeId));
    });
  }

  // ---------------------------------------------------------------------------
  // Prominent Approvals Hero & Terminal Banner
  // ---------------------------------------------------------------------------
  function renderApprovals() {
    const hero = $("approvals-hero");
    const list = $("approvals-cards");
    const pending = state.pendingApprovals || [];

    if (pending.length === 0) {
      hero.classList.add("hidden");
      list.innerHTML = "";
      return;
    }

    hero.classList.remove("hidden");
    $("approvals-heading").textContent = pending.length === 1
      ? "Action Requires Human Approval"
      : `${pending.length} Concurrent Actions Require Approval`;

    list.innerHTML = pending.map((ap, idx) => {
      const prop = ap.proposal || {};
      const isWf = ap.matched_rule_id === "workflow_approve_gate";
      const effects = prop.effects || [];
      const badgeCls = isWf ? "eff-workflow" : (effects.includes("destroy") ? "eff-destroy" : "eff-write");
      const badgeText = isWf ? "WORKFLOW GATE" : effects.join(" · ");

      let previewHTML = "";
      if (prop.preview && typeof prop.preview === "object") {
        const entries = Object.entries(prop.preview).filter(([, v]) => v !== "" && v !== null && v !== undefined);
        previewHTML = `<div class="preview-grid">${entries.map(([k, v]) => {
          const val = Array.isArray(v) ? v.join(", ") : (typeof v === "object" ? JSON.stringify(v) : String(v));
          return `<div class="preview-kv"><span class="preview-k">${esc(k.replace(/_/g, " "))}</span><span class="preview-v">${esc(val)}</span></div>`;
        }).join("")}</div>`;
      }

      return `
        <div class="approval-card" data-approval-id="${esc(ap.approval_id)}" data-binding="${esc(ap.binding_digest)}">
          <div class="approval-top">
            <div class="approval-summary">${pending.length > 1 ? `[${idx + 1}/${pending.length}] ` : ""}${esc(prop.summary || prop.tool_id)}</div>
            <span class="eff-badge ${badgeCls}">${esc(badgeText)}</span>
          </div>
          <div class="approval-scopes">Scope: ${esc((prop.resource_scopes || []).join(", "))} · Rule: ${esc(ap.matched_rule_id)}</div>
          ${previewHTML}
          <div class="approval-actions">
            <button class="btn btn-approve" data-act="approve">✓ Approve &amp; Resume</button>
            <button class="btn btn-deny" data-act="deny">✕ Deny</button>
          </div>
        </div>
      `;
    }).join("");

    list.querySelectorAll(".approval-card").forEach((card) => {
      const apId = card.dataset.approvalId;
      const binding = card.dataset.binding;
      card.querySelector('[data-act="approve"]').addEventListener("click", () => decideApproval(apId, binding, true, card));
      card.querySelector('[data-act="deny"]').addEventListener("click", () => decideApproval(apId, binding, false, card));
    });
  }

  function renderOutageStrip(g) {
    const strip = $("outage-strip");
    const run = state.runData && state.runData.run ? state.runData.run : null;
    if (!run || run.status === "suspended" || run.status === "succeeded" || run.status === "failed" || run.status === "outcome_unknown" || run.status === "partially_completed") {
      strip.classList.add("hidden");
      return;
    }

    // Show live strip when actively retrying/reconciling OR when waiting_approval with a sibling outage!
    const active = g.activeOutages || [];
    if (active.length === 0 && !(run.status === "waiting_approval" && run.failure)) {
      strip.classList.add("hidden");
      return;
    }

    let headline = "";
    let detail = "";
    if (active.length > 0) {
      const o = active[active.length - 1];
      const label = (NODES[o.node] && NODES[o.node].title) || o.node;
      if (o.reconciling) {
        headline = `Reconciling ${label} against live Simverse state…`;
      } else if (o.paused) {
        headline = `Service Outage on ${label} — branch durably paused for reconciliation`;
      } else {
        headline = `Service Outage Detected — retrying ${label} (attempt #${o.retries})`;
      }
      detail = `${o.code}${o.message ? " · " + o.message : ""}`;
    } else if (run.failure) {
      headline = `Sibling Branch Paused Due to Service Outage`;
      detail = `${run.failure.code || "DEPENDENCY_OUTAGE"}${run.failure.message ? " · " + run.failure.message : ""}`;
    }

    strip.classList.remove("hidden");
    strip.innerHTML = `
      <div class="outage-strip-left">
        <span class="pulse-dot amber"></span>
        <div class="outage-strip-text">
          <strong>⚠ ${esc(headline)}</strong>
          <span class="outage-strip-code mono">${esc(detail)}</span>
        </div>
      </div>
      <button id="btn-strip-simverse" class="btn btn-xs btn-ghost">Simverse Systems →</button>
    `;
    $("btn-strip-simverse").addEventListener("click", () => switchView("simverse"));
  }

  function renderTerminalBanner() {
    const banner = $("terminal-banner");
    const run = state.runData && state.runData.run ? state.runData.run : null;
    const termStatuses = ["succeeded", "failed", "outcome_unknown", "partially_completed"];
    if (!run || !termStatuses.includes(run.status)) {
      banner.classList.add("hidden");
      return;
    }
    banner.classList.remove("hidden", "succeeded", "failed", "outcome_unknown", "partially_completed");
    banner.classList.add(run.status);

    if (run.status === "succeeded") {
      const out = state.runData.output || {};
      const att = run.attempt_number > 1 ? ` · recovered in ${run.attempt_number} attempts` : "";
      banner.innerHTML = `
        <div><strong>✓ Workflow Succeeded (${esc(out.resolution_mode || "completed")}${esc(att)})</strong> — ${esc(out.incident_id || run.run_id)} · Jira ${esc(out.jira_key || "")} → <strong>${esc(out.jira_new_status || "Updated")}</strong></div>
        <button id="btn-jump-simverse" class="btn btn-xs btn-ghost">Inspect Simverse Systems →</button>
      `;
      $("btn-jump-simverse").addEventListener("click", () => switchView("simverse"));
    } else if (run.status === "outcome_unknown" || run.status === "partially_completed") {
      const f = run.failure || {};
      banner.innerHTML = `
        <div><strong>⚠ Outcome Unknown (${esc(f.code || "EFFECT_OUTCOME_UNKNOWN")})</strong> — ${esc(f.message || "Unverifiable side effect could not be confirmed; WayFoundry refused blind replay.")}</div>
        <button id="btn-jump-simverse-fail" class="btn btn-xs btn-ghost">Inspect Simverse Systems →</button>
      `;
      $("btn-jump-simverse-fail").addEventListener("click", () => switchView("simverse"));
    } else {
      const f = run.failure || {};
      banner.innerHTML = `
        <div><strong>✕ Workflow Failed (${esc(f.code || "ERROR")})</strong> — ${esc(f.message || "")}</div>
        <button id="btn-jump-simverse-fail" class="btn btn-xs btn-ghost">Inspect Simverse Systems →</button>
      `;
      $("btn-jump-simverse-fail").addEventListener("click", () => switchView("simverse"));
    }
  }

  function renderRecoveryHero() {
    const hero = $("recovery-hero");
    const run = state.runData && state.runData.run ? state.runData.run : null;
    const isCrash = !!(state.crashedRunId && state.crashedRunId === state.activeRunId);
    const isOutageSuspend = !isCrash && !!(run && run.status === "suspended");
    const show = isCrash || isOutageSuspend;

    hero.classList.toggle("hidden", !show);
    hero.classList.toggle("mode-outage", isOutageSuspend);
    $("btn-back-to-resume").classList.toggle("hidden", !show);

    if (!show) return;

    const dot = $("recovery-dot");
    const heading = $("recovery-heading");
    const detail = $("recovery-detail");
    const msg = $("recovery-message");
    const btnSim = $("btn-recovery-simverse");
    const btnResume = $("btn-recover-run");

    if (isOutageSuspend) {
      const f = run.failure || {};
      const att = run.attempt_number || 1;
      dot.className = "pulse-dot amber";
      heading.textContent = `Workflow Suspended — Service Outage Detected (Attempt #${att})`;
      if (f.code || f.message) {
        detail.textContent = `${f.code || "DEPENDENCY_OUTAGE"}${f.message ? " · " + f.message : ""}`;
        detail.classList.remove("hidden");
      } else {
        detail.classList.add("hidden");
      }
      msg.textContent = "All completed steps and sibling checkpoints are durably saved in L2 SQLite. Restore the affected system to Healthy in Simverse Systems, then click Resume — WayFoundry will replay checkpoints and Reconcile without duplicating writes.";
      btnSim.classList.remove("hidden");
      btnResume.textContent = "↻ Resume Workflow";
    } else {
      dot.className = "pulse-dot crimson";
      heading.textContent = "Simulated Process Crash — L2 Durable State Preserved";
      detail.classList.add("hidden");
      msg.textContent = state.crashMessage || "The process terminated immediately after an external mutation committed (before local SQLite commit). Click Recover to run WayFoundry's L2 startup recovery and Reconcile without duplicating writes.";
      btnSim.classList.add("hidden");
      btnResume.textContent = "↻ Recover & Resume from L2 SQLite";
    }
  }

  function renderAll() {
    const g = computeGraphState();
    renderOutageStrip(g);
    renderApprovals();
    renderRecoveryHero();
    renderTerminalBanner();
    renderGraph();
  }

  // ---------------------------------------------------------------------------
  // On-Demand Node & Artifact Inspector Drawer (Click any node in graph!)
  // ---------------------------------------------------------------------------
  function openDrawer(title, subtitle, html) {
    $("drawer-title").textContent = title;
    $("drawer-subtitle").textContent = subtitle || "";
    $("drawer-body").innerHTML = html;
    $("drawer").classList.remove("hidden");
    $("drawer-backdrop").classList.remove("hidden");
  }

  function closeDrawer() {
    $("drawer").classList.add("hidden");
    $("drawer-backdrop").classList.add("hidden");
  }

  function openNodeDrawer(nodeKey) {
    const meta = NODES[nodeKey];
    if (!meta) return;
    const matchNodeName = meta.aliasNode || nodeKey;

    // Matching WayFoundry events for this node
    const nodeEvs = state.events.filter((ev) => {
      const nid = ev.execution && ev.execution.node_id ? ev.execution.node_id : "";
      return nid.endsWith("#" + matchNodeName);
    });

    // Matching live wire/LLM traces for this node
    let nodeTraces = [];
    if (meta.isLLM) {
      nodeTraces = state.traces.filter((t) => t.kind === "llm");
    } else if (meta.twin) {
      nodeTraces = state.traces.filter((t) => {
        if (t.twin !== meta.twin) return false;
        if (nodeKey === "tok_1") return (t.request_body || "").includes("tok-ci-001") || (t.url || "").includes("tok-ci-001");
        if (nodeKey === "tok_2") return (t.request_body || "").includes("tok-ci-002") || (t.url || "").includes("tok-ci-002");
        if (nodeKey === "remove_collaborator") return t.method === "DELETE";
        if (nodeKey === "revoke_slack_session") return (t.url || "").includes("users.revoke");
        if (nodeKey === "notify_sec_ops") return (t.url || "").includes("chat.postMessage");
        if (nodeKey === "inspect_slack") return (t.url || "").includes("conversations.history");
        if (nodeKey === "block_c2_egress") return t.method === "POST";
        if (nodeKey === "inspect_firewall") return t.method === "GET";
        if (nodeKey === "isolate_workstation") return (t.command || "").includes("shutdown");
        if (nodeKey === "inspect_switch") return (t.command || "").includes("show ip interface");
        if (nodeKey === "update_jira_ticket") return t.method === "POST";
        if (nodeKey === "inspect_jira") return t.method === "GET";
        return true;
      });
    }

    const blocks = [];

    // Show LLM prompt & response cleanly
    for (const t of nodeTraces) {
      if (t.kind === "llm") {
        blocks.push(`
          <div class="inspector-card">
            <div class="code-label">LLM Model · ${esc(t.provider_model || t.driver)} (${t.duration_ms}ms)</div>
            <div class="code-label">Prompt Sent</div>
            <pre class="code-pre">${esc(t.prompt)}</pre>
            <div class="code-label">Structured JSON Response</div>
            <pre class="code-pre llm-out">${esc(t.error ? "ERROR: " + t.error : fmtJSON(t.response_json))}</pre>
          </div>
        `);
      } else if (t.kind === "ssh") {
        blocks.push(`
          <div class="inspector-card">
            <div class="code-label">Cisco IOS SSH · ${esc(t.host)} (${t.duration_ms}ms)</div>
            <pre class="code-pre terminal">$ ${esc(t.command)}\n${esc(t.output || (t.error ? "ERROR: " + t.error : "(ok)"))}</pre>
          </div>
        `);
      } else {
        blocks.push(`
          <div class="inspector-card">
            <div class="code-label">${esc((t.twin || "http").toUpperCase())} · ${esc(t.method)} → HTTP ${t.status_code || "ERR"} (${t.duration_ms}ms)</div>
            <pre class="code-pre">${esc(t.url)}</pre>
            ${t.request_body ? `<div class="code-label">Request Body</div><pre class="code-pre">${esc(fmtJSON(t.request_body))}</pre>` : ""}
            <div class="code-label">Response</div>
            <pre class="code-pre">${esc(t.error || fmtJSON(t.response_body || "(empty)"))}</pre>
          </div>
        `);
      }
    }

    // Show policy/event milestones for this node
    if (nodeEvs.length > 0) {
      blocks.push(`
        <div class="inspector-card">
          <div class="code-label">WayFoundry Events (${nodeEvs.length})</div>
          <pre class="code-pre">${esc(nodeEvs.map((e) => {
            const d = e.data || {};
            let info = "";
            if (d.decision) info = `[${d.decision} · ${d.matched_rule_id}]`;
            else if (d.outcome) info = `[${d.outcome}${d.failure ? " · " + d.failure.code + ": " + d.failure.message : ""}]`;
            else if (d.outcome_status) info = `[${d.outcome_status}${d.failure ? " · " + d.failure.code + ": " + d.failure.message : ""}]`;
            else if (d.failure) info = `[${d.attempt ? "attempt #" + d.attempt + " · " : ""}${d.failure.code}: ${d.failure.message}]`;
            else if (d.status) info = `[${d.status}]`;
            return `#${e.sequence} ${e.type} ${info}`.trim();
          }).join("\n"))}</pre>
        </div>
      `);
    }

    if (blocks.length === 0) {
      blocks.push(`<div class="empty-hint">This node has not executed in the current run yet.</div>`);
    }

    openDrawer(meta.title, `${matchNodeName} · ${meta.sub}`, blocks.join(""));
  }

  async function openArtifactsDrawer() {
    const g = computeGraphState();
    if (!state.activeRunId || g.artifacts.length === 0) return;
    const cards = [];
    for (const a of g.artifacts) {
      const label = a.node === "commit_dossier" ? "evidence_dossier.json" : (a.node === "commit_audit_report" ? "compliance_audit_report.json" : a.id);
      try {
        const res = await api(`/api/runs/${encodeURIComponent(state.activeRunId)}/artifacts/${encodeURIComponent(a.id)}`);
        cards.push(`
          <div class="inspector-card">
            <div class="code-label">📦 ${esc(label)} · ${esc((a.digest || "").slice(0, 26))}…</div>
            <pre class="code-pre llm-out">${esc(JSON.stringify(res.data, null, 2))}</pre>
          </div>
        `);
      } catch {
        // ignore unreadable artifact
      }
    }
    openDrawer("Committed Run Artifacts", `run_id=${state.activeRunId}`, cards.join("") || `<div class="empty-hint">No artifacts found.</div>`);
  }

  // ---------------------------------------------------------------------------
  // Simverse Systems View
  // ---------------------------------------------------------------------------
  async function loadSimverseState() {
    try {
      const s = await api("/api/simverse/state");
      state.simverse = s;

      const dot = $("simverse-dot");
      dot.className = "conn-dot " + (s.reachable ? "ok" : "err");
      dot.title = s.reachable ? "Simverse online (5 twins)" : "Simverse unreachable";

      renderSimverseView(s);
      renderGraph();
    } catch {
      $("simverse-dot").className = "conn-dot err";
    }
  }

  function faultModeFor(faults, twin) {
    const rule = (faults || []).find((f) => (f.twin || "").toLowerCase() === twin);
    if (!rule) return "healthy";
    if (rule.drop_packet && (!rule.probability || rule.probability >= 0.99)) return "outage";
    if (rule.latency_ms > 0 && !rule.drop_packet && !rule.http_status) return "slow";
    return "flaky";
  }

  function renderFaultBar(twin, activeMode) {
    const modes = [
      { id: "healthy", label: "Healthy" },
      { id: "flaky",   label: "Flaky" },
      { id: "slow",    label: "Slow +2.5s" },
      { id: "outage",  label: "Outage" },
    ];
    return `
      <div class="fault-bar" data-twin="${esc(twin)}">
        ${modes.map((m) => `
          <button class="fault-btn ${activeMode === m.id ? "active-" + m.id : ""}" data-twin="${esc(twin)}" data-mode="${m.id}">${m.label}</button>
        `).join("")}
      </div>
    `;
  }

  function renderSimverseView(s) {
    if (!s || !s.reachable) {
      $("simverse-subtitle").textContent = "Simverse not reachable at 127.0.0.1:9090";
      $("simverse-grid").innerHTML = `<div class="empty-hint">Start Simverse on WSL and click <strong>Refresh</strong>.</div>`;
      return;
    }

    const faults = s.faults || [];
    const faultCount = faults.length;
    $("faults-badge").textContent = String(faultCount);
    $("btn-clear-faults").classList.toggle("btn-chaos-active", faultCount > 0);

    const ghFault    = faultModeFor(faults, "github");
    const fwFault    = faultModeFor(faults, "fw01");
    const swFault    = faultModeFor(faults, "sw01");
    const slackFault = faultModeFor(faults, "slack");
    const jiraFault  = faultModeFor(faults, "jira");

    let contained = 0;

    const ghTokens = (s.github && s.github.tokens) || [];
    const ghRepos = (s.github && s.github.repos) || [];
    const payRepo = ghRepos.find((r) => r.full_name === "acme/payments-api") || ghRepos[0];
    const collabs = payRepo ? (payRepo.collaborators || []) : [];
    const svcStillInRepo = collabs.includes("svc-ci");
    const activeLeaked = ghTokens.filter((t) => (t.id === "tok-ci-001" || t.id === "tok-ci-002") && !t.revoked).length;
    const ghDone = ghFault !== "outage" && activeLeaked === 0 && !svcStillInRepo && ghTokens.length > 0;
    if (ghDone) contained++;

    const fwRules = (s.firewall && s.firewall.rules) || [];
    const fwDone = fwFault !== "outage" && fwRules.some((r) => r.name === "block-c2-198-51-100-44" && (r.action || "").toLowerCase() === "deny");
    if (fwDone) contained++;

    const swIfaces = (s.switch && s.switch.interfaces) || [];
    const port2 = swIfaces.find((i) => i.name === "GigabitEthernet1/0/2");
    const swDone = swFault !== "outage" && !!(port2 && !port2.admin_up);
    if (swDone) contained++;

    const slackUsers = (s.slack && s.slack.users) || [];
    const slackMsgs = (s.slack && s.slack.messages) || [];
    const svcSlack = slackUsers.find((u) => u.id === "U00000004");
    const slackDone = slackFault !== "outage" && !!(svcSlack && svcSlack.session_revoked);
    if (slackDone) contained++;

    const jiraIssues = (s.jira && s.jira.issues) || [];
    const sec102 = jiraIssues.find((i) => i.key === "SEC-102");
    const jiraDone = jiraFault !== "outage" && !!(sec102 && sec102.fields?.status?.name?.toLowerCase() === "done");
    if (jiraDone) contained++;

    const badge = $("simverse-badge");
    badge.textContent = faultCount > 0 ? `${contained}/5 · ${faultCount}⚡` : `${contained}/5`;
    badge.classList.toggle("complete", contained === 5 && faultCount === 0);
    badge.classList.toggle("faulted", faultCount > 0);

    $("simverse-subtitle").textContent = `${contained} of 5 contained · ${faultCount} active fault${faultCount === 1 ? "" : "s"} · synced ${new Date().toLocaleTimeString()}`;

    const faultCardCls = (m) => m === "healthy" ? "" : `fault-${m}`;
    const outageHTML = (proto) => `<div class="outage-notice"><strong>OUTAGE ACTIVE</strong> — Simverse is dropping all ${esc(proto)} packets to this twin. Watch WayFoundry retry or reconcile safely, then switch back to <strong>Healthy</strong> to self-heal.</div>`;

    $("simverse-grid").innerHTML = `
      <div class="twin-card ${faultCardCls(ghFault)}">
        <div class="twin-head">
          <div><div class="twin-name">GitHub Enterprise</div><div class="twin-host">github.simverse</div></div>
          <span class="twin-pill ${ghFault === "outage" ? "twin-threat" : (ghDone ? "twin-safe" : "twin-threat")}">${ghFault === "outage" ? "OUTAGE" : (ghDone ? "CONTAINED" : "EXPOSED")}</span>
        </div>
        ${renderFaultBar("github", ghFault)}
        ${ghFault === "outage" ? outageHTML("HTTPS") : `
        <div class="twin-rows">
          ${ghTokens.map((t) => `
            <div class="twin-row ${t.revoked ? "safe" : "danger"}">
              <span class="mono">${esc(t.id)} <span class="muted">(${esc(t.owner)})</span></span>
              <span class="twin-pill ${t.revoked ? "twin-safe" : "twin-threat"}">${t.revoked ? "REVOKED" : "ACTIVE"}</span>
            </div>
          `).join("")}
          <div class="twin-row ${svcStillInRepo ? "danger" : "safe"}">
            <span class="mono">acme/payments-api</span>
            <span class="mono" style="font-size:11.5px;">${svcStillInRepo ? "collabs: " + esc(collabs.join(", ")) : "✓ svc-ci removed"}</span>
          </div>
        </div>`}
      </div>

      <div class="twin-card ${faultCardCls(fwFault)}">
        <div class="twin-head">
          <div><div class="twin-name">Palo Alto Firewall (fw01)</div><div class="twin-host">fw01.net.simverse · PAN-OS XML</div></div>
          <span class="twin-pill ${fwFault === "outage" ? "twin-threat" : (fwDone ? "twin-safe" : "twin-threat")}">${fwFault === "outage" ? "OUTAGE" : (fwDone ? "C2 BLOCKED" : "EGRESS OPEN")}</span>
        </div>
        ${renderFaultBar("fw01", fwFault)}
        ${fwFault === "outage" ? outageHTML("HTTPS / PAN-OS XML") : `
        <div class="twin-rows">
          ${fwRules.map((r) => {
            const isBlock = r.name === "block-c2-198-51-100-44";
            return `
              <div class="twin-row ${isBlock ? "safe" : ""}">
                <span class="mono">${esc(r.name)} <span class="muted">→ ${esc(r.destination)}</span></span>
                <span class="twin-pill ${isBlock ? "twin-safe" : "twin-info"}">${esc((r.action || "").toUpperCase())}</span>
              </div>
            `;
          }).join("")}
        </div>`}
      </div>

      <div class="twin-card ${faultCardCls(swFault)}">
        <div class="twin-head">
          <div><div class="twin-name">Cisco IOS Switch (sw01)</div><div class="twin-host">10.10.0.2:22 · SSH CLI</div></div>
          <span class="twin-pill ${swFault === "outage" ? "twin-threat" : (swDone ? "twin-safe" : "twin-threat")}">${swFault === "outage" ? "OUTAGE" : (swDone ? "PORT ISOLATED" : "HOST ONLINE")}</span>
        </div>
        ${renderFaultBar("sw01", swFault)}
        ${swFault === "outage" ? outageHTML("L4 SSH (TCP/22)") : `
        <div class="twin-rows">
          ${swIfaces.map((it) => {
            const isTarget = it.name === "GigabitEthernet1/0/2";
            return `
              <div class="twin-row ${isTarget ? (it.admin_up ? "danger" : "safe") : ""}">
                <span class="mono">${esc(it.name)}</span>
                <span class="twin-pill ${!it.admin_up ? "twin-safe" : (isTarget ? "twin-threat" : "twin-info")}">${it.admin_up ? "UP / UP" : "ADMIN DOWN"}</span>
              </div>
            `;
          }).join("")}
        </div>`}
      </div>

      <div class="twin-card ${faultCardCls(slackFault)}">
        <div class="twin-head">
          <div><div class="twin-name">Slack Workspace</div><div class="twin-host">slack.simverse · #secops</div></div>
          <span class="twin-pill ${slackFault === "outage" ? "twin-threat" : (slackDone ? "twin-safe" : "twin-threat")}">${slackFault === "outage" ? "OUTAGE" : (slackDone ? "SESSION REVOKED" : "SESSION ACTIVE")}</span>
        </div>
        ${renderFaultBar("slack", slackFault)}
        ${slackFault === "outage" ? outageHTML("HTTPS") : `
        <div class="twin-rows">
          ${svcSlack ? `
            <div class="twin-row ${svcSlack.session_revoked ? "safe" : "danger"}">
              <span class="mono">${esc(svcSlack.id)} (${esc(svcSlack.name)})</span>
              <span class="twin-pill ${svcSlack.session_revoked ? "twin-safe" : "twin-threat"}">${svcSlack.session_revoked ? "REVOKED" : "ACTIVE"}</span>
            </div>
          ` : ""}
          ${slackMsgs.slice(0, 3).map((m) => {
            const cls = m.text.includes("Contained") ? "closed" : (m.text.includes("SIEM ALERT") ? "alert" : "");
            return `<div class="slack-msg ${cls}">${esc(m.text)}</div>`;
          }).join("")}
        </div>`}
      </div>

      <div class="twin-card ${faultCardCls(jiraFault)}">
        <div class="twin-head">
          <div><div class="twin-name">Jira Incident Tracker</div><div class="twin-host">jira.simverse</div></div>
          <span class="twin-pill ${jiraFault === "outage" ? "twin-threat" : (jiraDone ? "twin-safe" : "twin-info")}">${jiraFault === "outage" ? "OUTAGE" : (jiraDone ? "SEC-102 DONE" : "OPEN")}</span>
        </div>
        ${renderFaultBar("jira", jiraFault)}
        ${jiraFault === "outage" ? outageHTML("HTTPS") : `
        <div class="twin-rows">
          ${jiraIssues.map((iss) => {
            const stName = iss.fields?.status?.name || "Open";
            const isDone = stName.toLowerCase() === "done";
            const comments = iss.fields?.comments || [];
            const latest = comments.length ? comments[comments.length - 1].body : "";
            return `
              <div class="twin-row ${isDone ? "safe" : ""}" style="flex-direction:column;align-items:stretch;gap:4px;">
                <div style="display:flex;justify-content:space-between;align-items:center;">
                  <span class="mono" style="font-weight:700;">${esc(iss.key)} <span class="muted">(${esc(iss.fields?.priority?.name || "")})</span></span>
                  <span class="twin-pill ${isDone ? "twin-safe" : "twin-info"}">${esc(stName)}</span>
                </div>
                <div style="font-size:12px;color:#cbd5e1;">${esc(iss.fields?.summary || "")}</div>
                ${latest ? `<div class="mono muted" style="font-size:11px;border-top:1px solid rgba(148,163,184,0.12);padding-top:4px;">💬 ${esc(latest)}</div>` : ""}
              </div>
            `;
          }).join("")}
        </div>`}
      </div>
    `;

    $("simverse-grid").querySelectorAll(".fault-btn").forEach((btn) => {
      btn.addEventListener("click", () => setTwinFault(btn.dataset.twin, btn.dataset.mode));
    });
  }

  // ---------------------------------------------------------------------------
  // Actions: Start Run, Decide Approval, Reset Simverse, Chaos Toggle
  // ---------------------------------------------------------------------------
  async function loadInfo() {
    try {
      const info = await api("/api/info");
      state.info = info;
      state.crashArmed = !!info.crash_armed;
      state.crashedRunId = info.crashed_run_id || "";
      $("meta-llm").textContent = `LLM: ${info.llm_label}`;
      updateCrashButtonUI();
    } catch { /* ignore */ }
  }

  function updateCrashButtonUI() {
    const btn = $("btn-arm-crash");
    btn.classList.toggle("btn-crash-armed", state.crashArmed);
    btn.textContent = state.crashArmed ? "💥 Crash Armed (Next Write)" : "💥 Arm Crash Demo";
  }

  async function setTwinFault(twin, mode) {
    try {
      await api("/api/simverse/faults", {
        method: "POST",
        body: JSON.stringify({ twin, mode }),
      });
      toast(
        twin === "all"
          ? "Cleared all Simverse faults — all 5 systems healthy"
          : `${twin.toUpperCase()} set to ${mode.toUpperCase()}`,
        mode === "healthy" ? "ok" : (mode === "outage" ? "err" : "info")
      );
      await loadSimverseState();
    } catch (e) {
      toast("Fault update failed: " + e.message, "err");
    }
  }

  async function toggleArmCrash() {
    try {
      const res = await api("/api/crash/arm", {
        method: "POST",
        body: JSON.stringify({ armed: !state.crashArmed }),
      });
      state.crashArmed = !!res.armed;
      updateCrashButtonUI();
      toast(
        state.crashArmed
          ? "Crash armed: process will simulate SIGKILL right after next external mutation commits"
          : "Crash demo disarmed",
        state.crashArmed ? "err" : "ok"
      );
    } catch (e) {
      toast("Failed to toggle crash demo: " + e.message, "err");
    }
  }

  async function recoverActiveRun() {
    const runID = state.crashedRunId || state.activeRunId;
    if (!runID) return;
    const wasCrash = !!(state.crashedRunId && state.crashedRunId === runID);
    const btn = $("btn-recover-run");
    btn.disabled = true;
    try {
      await api(`/api/runs/${encodeURIComponent(runID)}/recover`, { method: "POST" });
      state.crashedRunId = "";
      if (state.runData && state.runData.run) {
        state.runData.run.status = "running";
        state.runData.run.failure = null;
      }
      renderAll();
      toast(
        wasCrash
          ? "Running L2 startup recovery & Reconcile — resuming workflow…"
          : "Resuming durable workflow from L2 SQLite checkpoints…",
        "ok"
      );
    } catch (e) {
      toast("Resume failed: " + e.message, "err");
    } finally {
      btn.disabled = false;
    }
  }

  async function loadRunDetail(runID) {
    if (!runID) return;
    try {
      const detail = await api(`/api/runs/${encodeURIComponent(runID)}`);
      state.activeRunId = runID;
      state.runData = detail;
      state.events = detail.events || [];
      state.pendingApprovals = detail.pending_approvals || [];
      if (Array.isArray(detail.traces) && detail.traces.length > 0) {
        state.traces = detail.traces;
      }
      renderAll();
    } catch { /* ignore */ }
  }

  async function startRun() {
    if (state.starting) return;
    state.starting = true;
    const btn = $("btn-start-run");
    btn.disabled = true;
    btn.textContent = "◌ Running…";
    $("policy-alert").classList.add("hidden");
    switchView("graph");

    try {
      const scenario = $("scenario-select").value;
      state.traces = [];
      state.events = [];
      state.pendingApprovals = [];
      state.runData = { run: { status: "running", run_id: "" } };
      renderAll();

      const resp = await api("/api/runs", {
        method: "POST",
        body: JSON.stringify({ scenario, principal_id: "alice-soc" }),
      });
      state.activeRunId = resp.run_id;
      state.runData = { run: { status: resp.status, run_id: resp.run_id } };
      renderAll();
    } catch (e) {
      toast("Failed to start run: " + e.message, "err");
    } finally {
      state.starting = false;
      btn.disabled = false;
      btn.textContent = "▶ Run";
    }
  }

  async function decideApproval(approvalId, bindingDigest, approve, cardEl) {
    const [principalId, principalClass] = ($("approver-select").value || "bob-ic|approver").split("|");
    const alertBox = $("policy-alert");
    alertBox.classList.add("hidden");
    cardEl.querySelectorAll("button").forEach((b) => (b.disabled = true));

    try {
      await api(`/api/approvals/${encodeURIComponent(approvalId)}/decide`, {
        method: "POST",
        body: JSON.stringify({
          approve,
          binding_digest: bindingDigest,
          principal_id: principalId,
          principal_class: principalClass,
          wait: false,
        }),
      });
      toast(`${approve ? "Approved" : "Denied"} as ${principalId} — resuming workflow`, "ok");
    } catch (e) {
      const code = e.code || "POLICY_DENIED";
      alertBox.innerHTML = `<strong>🔒 Fail-Closed Policy Enforced (${esc(code)}):</strong> ${esc(e.message)} — switch "Decide as" to <strong>bob-ic (approver)</strong>.`;
      alertBox.classList.remove("hidden");
      toast(`Policy blocked: ${code}`, "err");
      cardEl.querySelectorAll("button").forEach((b) => (b.disabled = false));
    }
  }

  async function resetSimverse() {
    try {
      const res = await api("/api/simverse/reset", { method: "POST" });
      toast(`Simverse reset to "${res.snapshot || "baseline"}" (all faults cleared)`, "ok");
      await loadSimverseState();
    } catch (e) {
      toast("Reset failed: " + e.message, "err");
    }
  }

  // ---------------------------------------------------------------------------
  // Server-Sent Events (Real-Time Node-by-Node Animation)
  // ---------------------------------------------------------------------------
  function connectSSE() {
    const es = new EventSource("/api/stream");
    es.addEventListener("trace", (e) => {
      try {
        const t = JSON.parse(e.data);
        if (!t.run_id || t.run_id === state.activeRunId || !state.activeRunId) {
          if (!state.traces.some((x) => x.id === t.id)) {
            state.traces.push(t);
          }
        }
      } catch { /* ignore */ }
    });
    es.addEventListener("wf_event", (e) => {
      try {
        const ev = JSON.parse(e.data);
        if (ev.run_id === state.activeRunId) {
          if (!state.events.some((x) => x.sequence === ev.sequence)) {
            state.events.push(ev);
            renderAll();
          }
        }
      } catch { /* ignore */ }
    });
    es.addEventListener("run_update", (e) => {
      try {
        const u = JSON.parse(e.data);
        if (u.run_id === state.activeRunId) {
          if (Array.isArray(u.pending_approvals)) {
            state.pendingApprovals = u.pending_approvals;
          }
          if (!state.runData) state.runData = { run: { run_id: u.run_id } };
          state.runData.run.status = u.status;
          if (typeof u.attempt_number === "number" && u.attempt_number > 0) {
            state.runData.run.attempt_number = u.attempt_number;
          }
          if ("failure" in u) {
            state.runData.run.failure = u.failure || null;
          }
          renderAll();
          if (
            u.status === "succeeded" ||
            u.status === "failed" ||
            u.status === "waiting_approval" ||
            u.status === "suspended" ||
            u.status === "outcome_unknown" ||
            u.status === "partially_completed"
          ) {
            loadRunDetail(u.run_id);
          }
        }
      } catch { /* ignore */ }
    });
    es.addEventListener("simverse_refresh", () => {
      loadSimverseState();
    });
    es.addEventListener("crash_state", (e) => {
      try {
        const c = JSON.parse(e.data);
        state.crashArmed = !!c.armed;
        state.crashedRunId = c.crashed_run_id || "";
        if (c.message) state.crashMessage = c.message;
        updateCrashButtonUI();
        renderRecoveryHero();
        if (c.crashed_run_id) {
          toast("💥 Simulated SIGKILL fired — durable L2 state ready for recovery", "err");
        }
      } catch { /* ignore */ }
    });
  }

  // ---------------------------------------------------------------------------
  // Boot
  // ---------------------------------------------------------------------------
  $("nav-graph").addEventListener("click", () => switchView("graph"));
  $("nav-simverse").addEventListener("click", () => switchView("simverse"));
  $("btn-start-run").addEventListener("click", startRun);
  $("btn-reset-simverse").addEventListener("click", resetSimverse);
  $("btn-reset-simverse-2").addEventListener("click", resetSimverse);
  $("btn-refresh-simverse").addEventListener("click", loadSimverseState);
  $("btn-clear-faults").addEventListener("click", () => setTwinFault("all", "healthy"));
  $("btn-arm-crash").addEventListener("click", toggleArmCrash);
  $("btn-recover-run").addEventListener("click", recoverActiveRun);
  $("btn-recovery-simverse").addEventListener("click", () => switchView("simverse"));
  $("btn-back-to-resume").addEventListener("click", () => switchView("graph"));
  $("btn-artifacts").addEventListener("click", openArtifactsDrawer);
  $("btn-close-drawer").addEventListener("click", closeDrawer);
  $("drawer-backdrop").addEventListener("click", closeDrawer);

  renderAll();
  loadInfo();
  loadSimverseState();
  connectSSE();
})();
