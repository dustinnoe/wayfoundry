// Exercise WayFoundry-UI's client-side readers, projection cross-checks, and
// cycle-aware layout against the bundled issue-triage fixtures.
// These checks do not execute a WayFoundry runtime or reconstruct private state.
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const assert = require("node:assert/strict");

const uiRoot = path.resolve(__dirname, "..");
const read = (rel) => JSON.parse(fs.readFileSync(path.join(uiRoot, rel), "utf8"));

const context = vm.createContext({
  URL,
  Intl,
  console,
  WAYFOUNDRY_TEST: true,
  window: { location: { href: "http://127.0.0.1:8080/" } },
});
vm.runInContext(fs.readFileSync(path.join(uiRoot, "web/viewer.js"), "utf8"), context);

const fx = "testdata/issue-triage/";
const [manifest, events, run, failure] = [
  "manifest.json",
  "events.json",
  "run-projection.json",
  "failure.json",
].map((name) => read(fx + name));

// Validate with optional failure present and absent.
context.validateFixtures(manifest, events, run, failure);
context.validateFixtures(manifest, events, run, null);

// Validate current 0.1.0-alpha optional schema fields added in v0.1.0-alpha.5 / v0.1.0-beta.1
// (per-graph digests, budgets, principal, idempotency_key, parent_node_id, item_key, retry_count).
const extendedManifest = structuredClone(manifest);
extendedManifest.graphs[0].graph_definition_digest = "sha256:" + "a".repeat(64);
extendedManifest.graphs[0].graph_configuration_digest = "sha256:" + "b".repeat(64);
const extendedRun = structuredClone(run);
extendedRun.graph_definition_digest = extendedManifest.graphs[0].graph_definition_digest;
extendedRun.graph_configuration_digest = extendedManifest.graphs[0].graph_configuration_digest;
extendedRun.principal = { principal_id: "user:ada", principal_class: "operator", authentication_method: "local", assurance: "low" };
extendedRun.idempotency_key = "idem-1";
extendedRun.budgets = { transitions_used: 5, model_calls_used: 1, tool_calls_used: 2, retries_used: 0, wall_clock_ms_used: 42 };
if (extendedRun.graph_instances.length > 1) {
  extendedRun.graph_instances[1].parent_node_id = extendedManifest.graphs[0].nodes[0].node_id;
  extendedRun.graph_instances[1].retry_count = 0;
}
if (extendedRun.node_visits.length > 0) {
  extendedRun.node_visits[0].item_key = "item-1";
  extendedRun.node_visits[0].retry_count = 1;
}
context.validateFixtures(extendedManifest, events, extendedRun, failure);
assert.equal(context.isKnownBundleJsonName("export-meta.json"), true);

for (const graph of context.manifestGraphs(manifest)) {
  const levels = context.graphLevels(graph.nodes, graph.edges);
  assert.equal(levels.size, graph.nodes.length);
  assert.ok(Math.max(...levels.values()) < graph.nodes.length);
}

// Verify cycle-aware layout handles feedback edges without looping.
const cycleNodes = [{ node_id: "a" }, { node_id: "b" }, { node_id: "c" }];
const cycleEdges = [{ from: "a", to: "b" }, { from: "b", to: "a" }, { from: "b", to: "c" }];
const cycleLevels = context.graphLevels(cycleNodes, cycleEdges);
assert.equal(cycleLevels.size, 3);
assert.ok(cycleEdges.some((e) => cycleLevels.get(e.to) <= cycleLevels.get(e.from)));

// Reject legacy recursive topology trees per WF-MANIFEST-016.
const legacy = structuredClone(manifest);
legacy.graphs[0].topology = {};
assert.throws(() => context.validateFixtures(legacy, events, run, failure), /topology/);

// Verify pan & zoom math helpers clamp bounds, fit cleanly, and preserve cursor focal point.
assert.equal(context.clampZoom(0.01), 0.2);
assert.equal(context.clampZoom(99), 4.0);
assert.equal(context.clampZoom(1.5), 1.5);

const fitLarge = context.computeFitTransform(2000, 1000, 1056, 556, 28);
assert.ok(Math.abs(fitLarge.scale - 0.5) < 1e-6, `expected 0.5 fit scale, got ${fitLarge.scale}`);
assert.ok(Math.abs(fitLarge.tx - 28) < 1e-6);
assert.ok(Math.abs(fitLarge.ty - 28) < 1e-6);

const fitSmall = context.computeFitTransform(400, 200, 1600, 900, 28);
assert.equal(fitSmall.scale, 1.25);

const zoomed = context.computeZoomAtPoint({ scale: 1, tx: 100, ty: 50 }, 2, 300, 150);
assert.equal(zoomed.scale, 2);
// Graph point under (300, 150) before zoom is ((300-100)/1, (150-50)/1) = (200, 100).
// After zoom to 2x, 200*2 + tx should still equal 300 => tx = -100; 100*2 + ty = 150 => ty = -50.
assert.equal(zoomed.tx, -100);
assert.equal(zoomed.ty, -50);

const centered = context.computeCenteredTransform(600, 400, 1000, 800, 1);
assert.deepEqual({ ...centered }, { scale: 1, tx: 200, ty: 200 });

// Verify Phase 2 governance fixtures and event detail extraction helpers.
const [approvals, operations, toolOutcomes] = [
  "approvals.json",
  "operations.json",
  "tool-outcomes.json",
].map((name) => read(fx + name));
assert.ok(Array.isArray(approvals) && approvals.length === 1);
assert.ok(Array.isArray(operations) && operations.length === 3);
assert.ok(Array.isArray(toolOutcomes) && toolOutcomes.length === 2);

const approvalEvent = events.find((e) => e.type === "approval.requested");
assert.ok(approvalEvent, "expected approval.requested event in demo fixture");
const approvalFacts = context.buildEventDetailFacts(approvalEvent);
assert.ok(approvalFacts.some(([k, v]) => k === "Binding digest" && v.startsWith("sha256:")));
assert.ok(approvalFacts.some(([k, v]) => k === "Matched rule" && v === "issue_create_human_review"));
assert.ok(context.eventSummaryTag(approvalEvent).includes("issue_create_human_review"));

const authEvent = events.find((e) => e.type === "tool.authorization_decided");
assert.ok(authEvent, "expected tool.authorization_decided event in demo fixture");
assert.ok(context.eventSummaryTag(authEvent).includes("allowed"));

// Verify drag-and-drop bundle upload classification helpers.
assert.equal(context.isArchiveFileName("issue-triage-bundle.zip"), true);
assert.equal(context.isArchiveFileName("RUN_EXPORT.TAR.GZ"), true);
assert.equal(context.isArchiveFileName("export.tgz"), true);
assert.equal(context.isArchiveFileName("manifest.json"), false);
assert.equal(context.isKnownBundleJsonName("manifest.json"), true);
assert.equal(context.isKnownBundleJsonName("sub/run-projection.json"), true);
assert.equal(context.isKnownBundleJsonName("notes.txt"), false);

const zipPlan = context.classifyBundleUploadFiles([{ name: "downloaded-run.zip" }]);
assert.equal(zipPlan.kind, "archive");
assert.equal(zipPlan.name, "downloaded-run.zip");

const folderPlan = context.classifyBundleUploadFiles(
  [
    { name: "manifest.json" },
    { name: "events.json" },
    { name: "run-projection.json" },
    { name: "approvals.json" },
    { name: "README.txt" },
  ],
  "incident-bundle",
);
assert.equal(folderPlan.kind, "files");
assert.equal(folderPlan.name, "incident-bundle");
assert.equal(folderPlan.files.length, 4);

const incompletePlan = context.classifyBundleUploadFiles([{ name: "manifest.json" }]);
assert.equal(incompletePlan.kind, "error");
assert.ok(incompletePlan.message.includes("events.json"));

const unsupportedPlan = context.classifyBundleUploadFiles([{ name: "screenshot.png" }]);
assert.equal(unsupportedPlan.kind, "error");

console.log("WayFoundry-UI viewer fixture, governance helpers, drag-and-drop helpers, cycle-layout, and pan/zoom checks passed.");
