// Optional real-browser verification against the standalone WayFoundry-UI Go binary.
// Builds wayfoundry-ui, starts it in --demo mode, verifies rendering, and (when present)
// dynamically switches at runtime between WayFoundry's generated SQLite databases in
// ../docs/examples/issue-triage and ../docs/examples/llm-call via the live UI controls.
const fs = require("node:fs");
const path = require("node:path");
const os = require("node:os");
const { spawn, execFileSync } = require("node:child_process");
const assert = require("node:assert/strict");

const uiRoot = path.resolve(__dirname, "..");
const repoRoot = path.resolve(uiRoot, "..");
const browser = process.argv[2] || "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe";
const delay = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

async function startServer(artifacts) {
  const binPath = path.join(artifacts, process.platform === "win32" ? "wayfoundry-ui.exe" : "wayfoundry-ui");
  execFileSync("go", ["build", "-o", binPath, "./cmd/wayfoundry-ui"], { cwd: uiRoot, stdio: "inherit" });
  return new Promise((resolve, reject) => {
    const proc = spawn(binPath, ["serve", "--demo", "--addr", "127.0.0.1:0"], {
      cwd: uiRoot,
      windowsHide: true,
      stdio: ["ignore", "pipe", "pipe"],
    });
    let stdout = "";
    let stderr = "";
    const timer = setTimeout(() => {
      proc.kill();
      reject(new Error(`Timed out waiting for wayfoundry-ui server.\nstderr: ${stderr}`));
    }, 30000);

    proc.stdout.on("data", (chunk) => {
      stdout += chunk.toString("utf8");
      const match = stdout.match(/Listening on (http:\/\/[^\s]+)/);
      if (match) {
        clearTimeout(timer);
        resolve({ proc, url: match[1] });
      }
    });
    proc.stderr.on("data", (chunk) => {
      stderr += chunk.toString("utf8");
    });
    proc.on("exit", (code) => {
      clearTimeout(timer);
      reject(new Error(`wayfoundry-ui exited early with code ${code}.\nstderr: ${stderr}`));
    });
  });
}

async function waitForState(send, predicate, label) {
  let state;
  for (let i = 0; i < 100; i++) {
    const raw = (
      await send("Runtime.evaluate", {
        expression: `JSON.stringify({
          nodes: document.querySelectorAll(".node-group").length,
          badge: document.getElementById("source-badge")?.textContent || "",
          status: document.getElementById("run-status")?.textContent || "",
          events: document.getElementById("summary-events")?.textContent || "",
          recentCount: document.querySelectorAll(".recent-chip").length,
          error: document.getElementById("error-panel")?.hidden === false,
          errorMessage: document.getElementById("error-message")?.textContent || "",
          feedbackError: document.getElementById("source-feedback")?.classList.contains("source-feedback-error") || false,
          feedbackText: document.getElementById("source-feedback")?.textContent || ""
        })`,
        returnByValue: true,
      })
    ).result.value;
    state = raw ? JSON.parse(raw) : null;
    if (state?.error) throw new Error(`${label} error panel: ${state.errorMessage}`);
    if (state?.feedbackError) throw new Error(`${label} source feedback error: ${state.feedbackText}`);
    if (state && predicate(state)) return state;
    await delay(100);
  }
  throw new Error(`Timed out waiting for ${label}; last state=${JSON.stringify(state)}`);
}

async function main() {
  if (!fs.existsSync(browser)) throw new Error("Pass the path to a local Chromium browser.");
  const artifacts = fs.mkdtempSync(path.join(os.tmpdir(), "wayfoundry-ui-smoke-"));
  const { proc: serverProc, url } = await startServer(artifacts);
  const profileDir = path.join(artifacts, "profile");
  fs.mkdirSync(profileDir, { recursive: true });
  let browserStderr = "";
  const child = spawn(
    browser,
    [
      "--headless=new",
      "--disable-gpu",
      "--no-first-run",
      "--no-default-browser-check",
      "--disable-background-networking",
      ...(process.platform === "linux" ? ["--no-sandbox", "--disable-dev-shm-usage"] : []),
      "--remote-debugging-port=0",
      "--remote-allow-origins=*",
      `--user-data-dir=${profileDir}`,
      "about:blank",
    ],
    { windowsHide: true, stdio: ["ignore", "ignore", "pipe"] },
  );
  child.stderr.on("data", (chunk) => {
    if (browserStderr.length < 8192) browserStderr += chunk.toString("utf8");
  });

  let socket;
  try {
    const active = path.join(profileDir, "DevToolsActivePort");
    let port = "";
    for (let i = 0; i < 150 && !port; i++) {
      if (fs.existsSync(active)) {
        const rawPort = fs.readFileSync(active, "utf8").split(/\r?\n/)[0].trim();
        if (rawPort) port = rawPort;
      }
      if (!port) {
        const m = browserStderr.match(/DevTools listening on ws:\/\/(?:127\.0\.0\.1|\[::1\]|localhost):(\d+)\//);
        if (m) port = m[1];
      }
      if (!port && child.exitCode !== null) {
        throw new Error(`Browser exited early (code ${child.exitCode}) before DevTools port appeared.\nstderr:\n${browserStderr}`);
      }
      if (!port) await delay(100);
    }
    if (!port) {
      throw new Error(`Timed out waiting for DevTools port (${active}).\nstderr:\n${browserStderr}`);
    }
    let pageTarget = null;
    for (let i = 0; i < 50 && !pageTarget; i++) {
      try {
        const targets = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
        pageTarget = targets.find((t) => t.type === "page") || null;
      } catch {
        // DevTools HTTP endpoint still warming up
      }
      if (!pageTarget) await delay(100);
    }
    if (!pageTarget) {
      throw new Error(`No DevTools page target found on port ${port}.\nstderr:\n${browserStderr}`);
    }
    socket = new WebSocket(pageTarget.webSocketDebuggerUrl);
    await new Promise((resolve) => socket.addEventListener("open", resolve, { once: true }));

    let sequence = 0;
    const pending = new Map();
    const exceptions = [];
    socket.addEventListener("message", (event) => {
      const msg = JSON.parse(event.data);
      if (msg.id) {
        const p = pending.get(msg.id);
        pending.delete(msg.id);
        msg.error ? p.reject(new Error(msg.error.message)) : p.resolve(msg.result);
      }
      if (msg.method === "Runtime.exceptionThrown") exceptions.push(msg.params);
    });
    const send = (method, params = {}) =>
      new Promise((resolve, reject) => {
        const id = ++sequence;
        pending.set(id, { resolve, reject });
        socket.send(JSON.stringify({ id, method, params }));
      });

    await send("Runtime.enable");
    await send("Page.enable");
    await send("Emulation.setDeviceMetricsOverride", {
      width: 1600,
      height: 1100,
      deviceScaleFactor: 1,
      mobile: false,
    });
    await send("Page.navigate", { url });

    // 1. Verify embedded demo loads.
    const demoState = await waitForState(send, (s) => s.nodes > 0 && s.badge.includes("(demo)"), "demo");
    console.log(`1. Demo rendered: ${demoState.badge}, ${demoState.nodes} nodes, ${demoState.events} events`);

    // 1a. Verify Phase 2 governance inspector: Approvals & Effects panel, expandable timeline events,
    // subgraph drill-down + breadcrumb return, and tool node governance details (scopes/retry/approval).
    const govCheck = JSON.parse(
      (
        await send("Runtime.evaluate", {
          expression: `(() => {
            const approvalCards = document.querySelectorAll("#governance-approvals .gov-card").length;
            const opCards = document.querySelectorAll("#governance-operations .gov-card").length;
            const approvalsText = document.getElementById("governance-approvals")?.textContent || "";
            return JSON.stringify({
              approvalCards,
              opCards,
              hasBindingDigest: approvalsText.includes("sha256:decc33b4c4bd15d287d1d83fcf6ea34f7f88834304e6469d3aa065b6e2f2c812"),
            });
          })()`,
          returnByValue: true,
        })
      ).result.value,
    );
    assert.equal(govCheck.approvalCards, 1, `Expected 1 approval card, got ${JSON.stringify(govCheck)}`);
    assert.equal(govCheck.opCards, 3, `Expected 3 operation cards, got ${JSON.stringify(govCheck)}`);
    assert.equal(govCheck.hasBindingDigest, true, "Expected binding_digest in Approvals panel");

    // Click an approval event row in the timeline and confirm its structured detail drawer expands.
    const timelineCheck = JSON.parse(
      (
        await send("Runtime.evaluate", {
          expression: `(() => {
            const toggles = [...document.querySelectorAll("#timeline .event-toggle")];
            const target = toggles.find((btn) => btn.textContent.includes("Approval Requested")) || toggles[0];
            target.click();
            const detail = target.nextElementSibling;
            return JSON.stringify({
              expanded: target.getAttribute("aria-expanded"),
              detailVisible: detail ? !detail.hidden : false,
              detailText: detail?.textContent || "",
            });
          })()`,
          returnByValue: true,
        })
      ).result.value,
    );
    assert.equal(timelineCheck.expanded, "true", "Expected clicked timeline row aria-expanded=true");
    assert.equal(timelineCheck.detailVisible, true, "Expected clicked timeline detail drawer visible");
    assert.ok(timelineCheck.detailText.includes("issue_create_human_review"), "Expected matched rule in expanded timeline event");

    // Switch to Orchestrator graph, double-click the resolve_issue subgraph node to drill into the Task graph,
    // verify tool node governance details (scopes, retry policy, approval required), then return via breadcrumb.
    const drillCheck = JSON.parse(
      (
        await send("Runtime.evaluate", {
          expression: `(() => {
            const sel = document.getElementById("graph-select");
            const orchIdx = [...sel.options].findIndex((o) => o.textContent.includes("Orchestrator"));
            sel.value = String(orchIdx);
            sel.dispatchEvent(new Event("change"));
            const subNode = [...document.querySelectorAll("#graph-canvas .node-group")].find((g) => g.getAttribute("data-node-id")?.includes("resolve_issue"));
            subNode.dispatchEvent(new MouseEvent("dblclick", { bubbles: true }));
            const afterDrillGraph = document.getElementById("summary-graph")?.textContent || "";
            const breadcrumbVisible = !document.getElementById("graph-breadcrumbs")?.hidden;
            const createNode = [...document.querySelectorAll("#graph-canvas .node-group")].find((g) => g.getAttribute("data-node-id")?.includes("create_issue"));
            createNode?.dispatchEvent(new MouseEvent("click", { bubbles: true }));
            const nodeDetailsText = document.getElementById("node-details")?.textContent || "";
            document.querySelector("#graph-breadcrumbs .breadcrumb-btn")?.click();
            const afterReturnGraph = document.getElementById("summary-graph")?.textContent || "";
            return JSON.stringify({
              afterDrillGraph,
              breadcrumbVisible,
              afterReturnGraph,
              hasScopes: nodeDetailsText.includes("issues:{repository}"),
              hasRetryPolicy: nodeDetailsText.includes("Idempotency Key"),
              hasApprovalReq: nodeDetailsText.includes("Approval required"),
            });
          })()`,
          returnByValue: true,
        })
      ).result.value,
    );
    assert.equal(drillCheck.breadcrumbVisible, true, "Expected breadcrumb trail after subgraph drill-down");
    assert.ok(drillCheck.afterDrillGraph !== drillCheck.afterReturnGraph, `Expected drill-down + breadcrumb return to change graph: ${JSON.stringify(drillCheck)}`);
    assert.equal(drillCheck.hasScopes, true, `Expected resource_scopes in tool Node Detail panel: ${JSON.stringify(drillCheck)}`);
    assert.equal(drillCheck.hasRetryPolicy, true, `Expected retry_policy in tool Node Detail panel: ${JSON.stringify(drillCheck)}`);
    assert.equal(drillCheck.hasApprovalReq, true, `Expected approval_required in tool Node Detail panel: ${JSON.stringify(drillCheck)}`);
    console.log("1a. Governance panel, expandable timeline, node governance fields, and subgraph drill-down verified");

    // 1a2. Verify evidence-search multi-edge separation (no overlapping paths or colliding labels).
    const multiEdgeCheck = JSON.parse(
      (
        await send("Runtime.evaluate", {
          expression: `(() => {
            const sel = document.getElementById("graph-select");
            const ctxIdx = [...sel.options].findIndex((o) => o.textContent.includes("Context"));
            sel.value = String(ctxIdx);
            sel.dispatchEvent(new Event("change"));
            const paths = [...document.querySelectorAll("#graph-canvas .graph-edge")];
            const uniquePaths = new Set(paths.map((p) => p.getAttribute("d"))).size;
            const visitedCount = paths.filter((p) => p.classList.contains("visited")).length;
            const fallbackCount = paths.filter((p) => p.classList.contains("fallback-unvisited")).length;
            const labels = [...document.querySelectorAll("#graph-canvas .edge-label-group")];
            const boxes = labels.map((g) => g.getBoundingClientRect());
            let overlaps = 0;
            for (let i = 0; i < boxes.length; i++) {
              for (let j = i + 1; j < boxes.length; j++) {
                const a = boxes[i], b = boxes[j];
                if (a.left < b.right && a.right > b.left && a.top < b.bottom && a.bottom > b.top) overlaps++;
              }
            }
            const labelTexts = labels.map((g) => g.textContent);
            return JSON.stringify({ totalPaths: paths.length, uniquePaths, visitedCount, fallbackCount, overlaps, labelTexts });
          })()`,
          returnByValue: true,
        })
      ).result.value,
    );
    assert.equal(multiEdgeCheck.uniquePaths, multiEdgeCheck.totalPaths, `Expected all multi-edge SVG paths to be distinct: ${JSON.stringify(multiEdgeCheck)}`);
    assert.equal(multiEdgeCheck.fallbackCount, 2, `Expected 2 unvisited fallback edges on evidence-search: ${JSON.stringify(multiEdgeCheck)}`);
    assert.equal(multiEdgeCheck.overlaps, 0, `Expected 0 overlapping edge labels on evidence-search: ${JSON.stringify(multiEdgeCheck)}`);
    assert.ok(multiEdgeCheck.labelTexts.includes("if failed"), `Expected clear 'if failed' label on untraversed fallback edge: ${JSON.stringify(multiEdgeCheck)}`);
    console.log(`1a2. Multi-edge separation verified (${multiEdgeCheck.uniquePaths}/${multiEdgeCheck.totalPaths} unique paths, 0 label overlaps)`);

    // Capture screenshot of evidence-search in expanded modal for visual verification when requested.
    if (process.env.WF_CAPTURE_EVIDENCE_PNG) {
      await send("Runtime.evaluate", { expression: 'document.getElementById("graph-expand-btn").click()' });
      await delay(150);
      const evShot = await send("Page.captureScreenshot", { format: "png", captureBeyondViewport: false });
      fs.writeFileSync(process.env.WF_CAPTURE_EVIDENCE_PNG, Buffer.from(evShot.data, "base64"));
      await send("Runtime.evaluate", { expression: 'document.getElementById("graph-expand-btn").click()' });
      await delay(100);
    }

    // Return to Orchestrator graph before pan/zoom/modal checks.
    await send("Runtime.evaluate", {
      expression: `(() => {
        const sel = document.getElementById("graph-select");
        const orchIdx = [...sel.options].findIndex((o) => o.textContent.includes("Orchestrator"));
        sel.value = String(orchIdx);
        sel.dispatchEvent(new Event("change"));
      })()`,
    });
    await delay(50);

    // 1b. Verify pan, zoom, and expanded viewport modal on the graph component.
    const readGraphTransform = async () => {
      const raw = (
        await send("Runtime.evaluate", {
          expression: `(() => {
            const vp = document.querySelector("#graph-canvas .graph-viewport");
            const tf = vp ? vp.getAttribute("transform") || "" : "";
            const m = tf.match(/translate\\(([-\\d.]+)\\s+([-\\d.]+)\\)\\s+scale\\(([-\\d.]+)\\)/);
            const modal = document.getElementById("graph-modal");
            const rect = modal?.open ? modal.getBoundingClientRect() : null;
            const inspector = document.getElementById("graph-modal-inspector");
            return JSON.stringify({
              tx: m ? Number(m[1]) : null,
              ty: m ? Number(m[2]) : null,
              scale: m ? Number(m[3]) : null,
              readout: document.getElementById("graph-zoom-reset")?.textContent || "",
              modalOpen: Boolean(modal?.open),
              modalWidth: rect ? Math.round(rect.width) : 0,
              modalHeight: rect ? Math.round(rect.height) : 0,
              inspectorHidden: Boolean(inspector?.hidden),
              modalDetailTitle: document.getElementById("modal-detail-title")?.textContent || "",
              inWorkspaceHost: Boolean(document.querySelector("#graph-workspace-host #graph-content")),
            });
          })()`,
          returnByValue: true,
        })
      ).result.value;
      return JSON.parse(raw);
    };

    const initialTf = await readGraphTransform();
    assert.ok(initialTf.scale !== null && initialTf.scale > 0, `Expected initial SVG viewport transform, got ${JSON.stringify(initialTf)}`);

    // Zoom in via toolbar button
    await send("Runtime.evaluate", { expression: 'document.getElementById("graph-zoom-in").click()' });
    const zoomedIn = await readGraphTransform();
    assert.ok(zoomedIn.scale > initialTf.scale, `Expected zoom-in to increase scale (${initialTf.scale} -> ${zoomedIn.scale})`);

    // Zoom out via wheel event on canvas
    await send("Runtime.evaluate", {
      expression: `(() => {
        const c = document.getElementById("graph-canvas");
        const r = c.getBoundingClientRect();
        c.dispatchEvent(new WheelEvent("wheel", {
          deltaY: 120,
          clientX: r.left + r.width / 2,
          clientY: r.top + r.height / 2,
          bubbles: true,
          cancelable: true,
        }));
      })()`,
    });
    const afterWheel = await readGraphTransform();
    assert.ok(afterWheel.scale < zoomedIn.scale, `Expected wheel-down to decrease scale (${zoomedIn.scale} -> ${afterWheel.scale})`);

    // Pan via pointer drag on canvas
    await send("Runtime.evaluate", {
      expression: `(() => {
        const c = document.getElementById("graph-canvas");
        const r = c.getBoundingClientRect();
        const x0 = r.left + 80, y0 = r.top + 80;
        c.dispatchEvent(new PointerEvent("pointerdown", { pointerId: 1, pointerType: "mouse", button: 0, clientX: x0, clientY: y0, bubbles: true }));
        window.dispatchEvent(new PointerEvent("pointermove", { pointerId: 1, pointerType: "mouse", button: 0, clientX: x0 + 90, clientY: y0 + 45, bubbles: true }));
        window.dispatchEvent(new PointerEvent("pointerup", { pointerId: 1, pointerType: "mouse", button: 0, clientX: x0 + 90, clientY: y0 + 45, bubbles: true }));
      })()`,
    });
    const afterPan = await readGraphTransform();
    assert.ok(Math.abs((afterPan.tx - afterWheel.tx) - 90) < 2, `Expected tx pan +90, got ${afterPan.tx - afterWheel.tx}`);
    assert.ok(Math.abs((afterPan.ty - afterWheel.ty) - 45) < 2, `Expected ty pan +45, got ${afterPan.ty - afterWheel.ty}`);

    // Fit resets back cleanly
    await send("Runtime.evaluate", { expression: 'document.getElementById("graph-zoom-fit").click()' });
    await delay(50);

    // Expand graph into viewport-consuming modal
    await send("Runtime.evaluate", { expression: 'document.getElementById("graph-expand-btn").click()' });
    await delay(120);
    const expanded = await readGraphTransform();
    assert.equal(expanded.modalOpen, true, "Expected graph modal to be open");
    assert.ok(expanded.modalWidth >= 1600 * 0.85, `Expected modal width >= 85% viewport, got ${expanded.modalWidth}`);
    assert.ok(expanded.modalHeight >= 1100 * 0.80, `Expected modal height >= 80% viewport, got ${expanded.modalHeight}`);
    assert.equal(expanded.inspectorHidden, true, "Expected modal inspector collapsed by default for max canvas space");

    // Click a node inside the expanded modal to open the node inspector
    await send("Runtime.evaluate", {
      expression: 'document.querySelectorAll("#graph-canvas .node-group")[1]?.dispatchEvent(new MouseEvent("click", { bubbles: true }))',
    });
    await delay(100);
    const inspected = await readGraphTransform();
    assert.equal(inspected.inspectorHidden, false, "Expected clicking a node in modal to open node inspector");
    assert.ok(inspected.modalDetailTitle.length > 0 && inspected.modalDetailTitle !== "Choose a node");

    const modalShot = await send("Page.captureScreenshot", { format: "png", captureBeyondViewport: false });
    fs.writeFileSync(path.join(artifacts, "wayfoundry-ui-graph-modal.png"), Buffer.from(modalShot.data, "base64"));

    // Collapse modal and verify graph returns to inline panel
    await send("Runtime.evaluate", { expression: 'document.getElementById("graph-expand-btn").click()' });
    await delay(100);
    const collapsed = await readGraphTransform();
    assert.equal(collapsed.modalOpen, false, "Expected graph modal to be closed");
    assert.equal(collapsed.inWorkspaceHost, true, "Expected graph content restored to inline host");
    console.log(`1b. Graph pan/zoom & expanded modal (${expanded.modalWidth}x${expanded.modalHeight}) verified`);

    // 1c. Verify drag-and-drop bundle loading with a real zip archive built from testdata/issue-triage.
    const fixtureDir = path.join(uiRoot, "testdata", "issue-triage");
    const crcTable = new Uint32Array(256);
    for (let i = 0; i < 256; i++) {
      let c = i;
      for (let k = 0; k < 8; k++) c = (c & 1) ? (0xedb88320 ^ (c >>> 1)) : (c >>> 1);
      crcTable[i] = c >>> 0;
    }
    const crc32 = (buf) => {
      let c = 0xffffffff;
      for (const b of buf) c = crcTable[(c ^ b) & 0xff] ^ (c >>> 8);
      return (c ^ 0xffffffff) >>> 0;
    };
    const localParts = [];
    const centralParts = [];
    let offset = 0;
    for (const fname of fs.readdirSync(fixtureDir).filter((n) => n.endsWith(".json")).sort()) {
      const nameBuf = Buffer.from(fname, "utf8");
      const dataBuf = fs.readFileSync(path.join(fixtureDir, fname));
      const sum = crc32(dataBuf);
      const localHdr = Buffer.alloc(30);
      localHdr.writeUInt32LE(0x04034b50, 0);
      localHdr.writeUInt16LE(20, 4);
      localHdr.writeUInt32LE(sum, 14);
      localHdr.writeUInt32LE(dataBuf.length, 18);
      localHdr.writeUInt32LE(dataBuf.length, 22);
      localHdr.writeUInt16LE(nameBuf.length, 26);
      localParts.push(localHdr, nameBuf, dataBuf);

      const centralHdr = Buffer.alloc(46);
      centralHdr.writeUInt32LE(0x02014b50, 0);
      centralHdr.writeUInt16LE(20, 4);
      centralHdr.writeUInt16LE(20, 6);
      centralHdr.writeUInt32LE(sum, 16);
      centralHdr.writeUInt32LE(dataBuf.length, 20);
      centralHdr.writeUInt32LE(dataBuf.length, 24);
      centralHdr.writeUInt16LE(nameBuf.length, 28);
      centralHdr.writeUInt32LE(offset, 42);
      centralParts.push(centralHdr, nameBuf);
      offset += localHdr.length + nameBuf.length + dataBuf.length;
    }
    const centralSize = centralParts.reduce((n, b) => n + b.length, 0);
    const eocd = Buffer.alloc(22);
    eocd.writeUInt32LE(0x06054b50, 0);
    const entryCount = centralParts.length / 2;
    eocd.writeUInt16LE(entryCount, 8);
    eocd.writeUInt16LE(entryCount, 10);
    eocd.writeUInt32LE(centralSize, 12);
    eocd.writeUInt32LE(offset, 16);
    const dropZipBase64 = Buffer.concat([...localParts, ...centralParts, eocd]).toString("base64");
    const dragOverlayShown = (
      await send("Runtime.evaluate", {
        expression: `(() => {
          const b64 = ${JSON.stringify(dropZipBase64)};
          const raw = atob(b64);
          const bytes = new Uint8Array(raw.length);
          for (let i = 0; i < raw.length; i++) bytes[i] = raw.charCodeAt(i);
          const file = new File([bytes], "dropped-issue-triage.zip", { type: "application/zip" });
          const dt = new DataTransfer();
          dt.items.add(file);
          window.dispatchEvent(new DragEvent("dragenter", { dataTransfer: dt, bubbles: true, cancelable: true }));
          const overlayVisible = document.getElementById("drop-overlay")?.hidden === false;
          window.dispatchEvent(new DragEvent("drop", { dataTransfer: dt, bubbles: true, cancelable: true }));
          const overlayHiddenAfterDrop = document.getElementById("drop-overlay")?.hidden === true;
          return JSON.stringify({ overlayVisible, overlayHiddenAfterDrop });
        })()`,
        returnByValue: true,
      })
    ).result.value;
    const dropUi = JSON.parse(dragOverlayShown);
    assert.equal(dropUi.overlayVisible, true, "Expected drop overlay to show during dragenter");
    assert.equal(dropUi.overlayHiddenAfterDrop, true, "Expected drop overlay to hide after drop");

    const droppedState = await waitForState(
      send,
      (s) => s.nodes > 0 && s.badge.includes("dropped-issue-triage.zip") && s.badge.includes("(bundle)"),
      "drag-and-drop bundle",
    );
    console.log(`1c. Drag-and-drop bundle loaded: ${droppedState.badge}, ${droppedState.nodes} nodes, ${droppedState.events} events`);

    // 2. Dynamically switch at runtime to live SQLite databases when present in monorepo.
    const issueTriageDir = path.join(repoRoot, "docs", "examples", "issue-triage");
    const llmCallDir = path.join(repoRoot, "docs", "examples", "llm-call");

    if (fs.existsSync(path.join(issueTriageDir, "var", "wayfoundry", "runtime.db"))) {
      await send("Runtime.evaluate", {
        expression: `(() => {
          document.getElementById("source-path-input").value = ${JSON.stringify(issueTriageDir)};
          document.getElementById("load-path-btn").click();
        })()`,
      });
      const triageState = await waitForState(
        send,
        (s) => s.nodes > 0 && s.badge.includes("issue-triage") && s.badge.includes("(sqlite)"),
        "issue-triage sqlite",
      );
      console.log(`2. Switched live to SQLite: ${triageState.badge}, ${triageState.nodes} nodes, ${triageState.events} events, status=${triageState.status}`);
    }

    if (fs.existsSync(path.join(llmCallDir, "var", "wayfoundry", "runtime.db"))) {
      await send("Runtime.evaluate", {
        expression: `(() => {
          document.getElementById("source-path-input").value = ${JSON.stringify(llmCallDir)};
          document.getElementById("load-path-btn").click();
        })()`,
      });
      const llmState = await waitForState(
        send,
        (s) => s.nodes > 0 && s.badge.includes("llm-call") && s.badge.includes("(sqlite)"),
        "llm-call sqlite",
      );
      console.log(`3. Switched live to SQLite: ${llmState.badge}, ${llmState.nodes} nodes, ${llmState.events} events, status=${llmState.status}`);
      assert.ok(llmState.recentCount >= 2, "Expected recent-source chips for both SQLite databases");

      // 4. Open Directory Browser modal on docs/examples and verify SQLite detection badges.
      const examplesDir = path.join(repoRoot, "docs", "examples");
      await send("Runtime.evaluate", {
        expression: `(() => {
          document.getElementById("source-path-input").value = ${JSON.stringify(examplesDir)};
          document.getElementById("browse-dir-btn").click();
        })()`,
      });
      let detectedBadges = 0;
      for (let i = 0; i < 50; i++) {
        detectedBadges = (
          await send("Runtime.evaluate", {
            expression: 'document.querySelectorAll("#browse-list .detect-sqlite").length',
            returnByValue: true,
          })
        ).result.value;
        if (detectedBadges >= 2) break;
        await delay(100);
      }
      assert.ok(detectedBadges >= 2, `Expected >=2 detected SQLite DB badges in directory browser, got ${detectedBadges}`);
      console.log(`4. Directory browser detected ${detectedBadges} SQLite databases in docs/examples`);
      await send("Runtime.evaluate", { expression: 'document.getElementById("dir-modal-close").click()' });
    }

    const screenshot = await send("Page.captureScreenshot", { format: "png", captureBeyondViewport: false });
    fs.writeFileSync(path.join(artifacts, "wayfoundry-ui-sqlite.png"), Buffer.from(screenshot.data, "base64"));
    assert.equal(exceptions.length, 0, JSON.stringify(exceptions));
    console.log("WayFoundry-UI browser & live SQLite switching smoke test passed.");
    await send("Browser.close");
  } finally {
    socket?.close();
    child.kill();
    serverProc.kill();
  }
}

main().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
