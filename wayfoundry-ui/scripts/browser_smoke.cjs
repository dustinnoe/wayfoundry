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
  const child = spawn(
    browser,
    [
      "--headless=new",
      "--disable-gpu",
      "--no-first-run",
      "--remote-debugging-port=0",
      `--user-data-dir=${path.join(artifacts, "profile")}`,
    ],
    { windowsHide: true, stdio: "ignore" },
  );

  let socket;
  try {
    const active = path.join(artifacts, "profile", "DevToolsActivePort");
    for (let i = 0; i < 100 && !fs.existsSync(active); i++) await delay(100);
    const port = fs.readFileSync(active, "utf8").split("\n")[0];
    const targets = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
    socket = new WebSocket(targets.find((t) => t.type === "page").webSocketDebuggerUrl);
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
