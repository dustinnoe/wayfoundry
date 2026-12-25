"use strict";

const apiRoot = new URL("/api/v1/", window.location.href);

const state = {
  info: null,
  manifest: null,
  events: [],
  run: null,
  approvals: [],
  operations: [],
  toolOutcomes: [],
  failureExample: null,
  graphs: [],
  activeGraph: null,
  graphTrail: [],
  selectedNodeId: null,
  expandedEvents: new Set(),
  filter: "all",
  browseCurrent: "",
  browseParent: "",
  controlsBound: false,
  graphExpanded: false,
  modalInspectorOpen: false,
  graphView: {
    scale: 1,
    tx: 0,
    ty: 0,
    contentWidth: 0,
    contentHeight: 0,
    viewportWidth: 0,
    viewportHeight: 0,
    isFitted: true,
    viewportEl: null,
  },
};

const GRAPH_ZOOM_MIN = 0.2;
const GRAPH_ZOOM_MAX = 4.0;
const GRAPH_ZOOM_STEP = 1.25;
let suppressNextNodeClick = false;

const FIXTURE_VERSION = "0.1.0-alpha";
const CORE_VERSION = "1.0.0";
const CORE_COMMIT = "66aeb8342ca2aa459479de80969793dfd946c2e0";

const byId = (id) => document.getElementById(id);
const text = (value, fallback = "—") => value === undefined || value === null || value === "" ? fallback : String(value);
const shortId = (value) => {
  const raw = text(value);
  if (raw.length <= 28) return raw;
  const pieces = raw.split(/[\/#]/);
  return pieces.slice(-2).join("/");
};
const labelize = (value) => text(value).replaceAll("_", " ").replace(/\b\w/g, (letter) => letter.toUpperCase());
const isObject = (value) => value !== null && typeof value === "object" && !Array.isArray(value);

function invalid(path, message) {
  throw new Error(`Fixture validation failed: ${path} ${message}.`);
}

function requireObject(value, path) {
  if (!isObject(value)) invalid(path, "must be an object");
  return value;
}

function requireArray(value, path, nonEmpty = false) {
  if (!Array.isArray(value)) invalid(path, "must be an array");
  if (nonEmpty && value.length === 0) invalid(path, "must contain at least one item");
  return value;
}

function requireString(value, path) {
  if (typeof value !== "string" || value.length === 0) invalid(path, "must be a non-empty string");
  return value;
}

function requireInteger(value, path, minimum = 0) {
  if (!Number.isSafeInteger(value) || value < minimum) invalid(path, `must be an integer of at least ${minimum}`);
  return value;
}

function requireBoolean(value, path) {
  if (typeof value !== "boolean") invalid(path, "must be a boolean");
  return value;
}

function requireKeys(object, keys, path) {
  for (const key of keys) {
    if (!Object.hasOwn(object, key)) invalid(`${path}.${key}`, "is required");
  }
}

function allowOnlyKeys(object, keys, path) {
  const allowed = new Set(keys);
  for (const key of Object.keys(object)) {
    if (!allowed.has(key)) invalid(`${path}.${key}`, "is not part of the 0.1.0-alpha fixture contract");
  }
}

function requireStringArray(value, path, nonEmpty = false) {
  const values = requireArray(value, path, nonEmpty);
  values.forEach((item, index) => requireString(item, `${path}[${index}]`));
  if (new Set(values).size !== values.length) invalid(path, "must contain unique values");
  return values;
}

function requireTimestamp(value, path) {
  requireString(value, path);
  if (Number.isNaN(Date.parse(value))) invalid(path, "must be an ISO timestamp");
  return value;
}

function requireVersion(value, path) {
  if (value !== FIXTURE_VERSION) invalid(path, `must equal ${FIXTURE_VERSION}`);
}

function requireReference(value, known, path) {
  requireString(value, path);
  if (!known.has(value)) invalid(path, "must reference a declared identity");
}

function requireSameSet(actualValues, expectedValues, path, message) {
  const actual = new Set(actualValues);
  const expected = new Set(expectedValues);
  if (actual.size !== expected.size || [...actual].some((value) => !expected.has(value))) {
    invalid(path, message);
  }
}

function validateSource(source, path) {
  requireObject(source, path);
  const keys = ["path", "start_line", "start_column", "end_line", "end_column", "digest"];
  requireKeys(source, keys, path);
  allowOnlyKeys(source, keys, path);
  requireString(source.path, `${path}.path`);
  requireInteger(source.start_line, `${path}.start_line`, 1);
  requireInteger(source.start_column, `${path}.start_column`, 1);
  requireInteger(source.end_line, `${path}.end_line`, 1);
  requireInteger(source.end_column, `${path}.end_column`, 1);
  requireString(source.digest, `${path}.digest`);
}

function validateManifest(manifest) {
  requireObject(manifest, "manifest");
  const requiredRootKeys = [
    "schema_version", "runtime_spec_version", "core_spec_version", "core_source_commit",
    "application_id", "definition_digest", "configuration_digest", "graphs", "tools", "contracts",
  ];
  const allowedRootKeys = [...requiredRootKeys, "build_id", "targets", "requirement_refs"];
  requireKeys(manifest, requiredRootKeys, "manifest");
  allowOnlyKeys(manifest, allowedRootKeys, "manifest");
  requireVersion(manifest.schema_version, "manifest.schema_version");
  requireVersion(manifest.runtime_spec_version, "manifest.runtime_spec_version");
  if (manifest.core_spec_version !== CORE_VERSION) invalid("manifest.core_spec_version", `must equal ${CORE_VERSION}`);
  if (manifest.core_source_commit !== CORE_COMMIT) invalid("manifest.core_source_commit", "does not match the pinned core commit");
  for (const key of ["application_id", "definition_digest", "configuration_digest"]) {
    requireString(manifest[key], `manifest.${key}`);
  }
  if (manifest.build_id !== undefined) requireString(manifest.build_id, "manifest.build_id");
  const graphs = requireArray(manifest.graphs, "manifest.graphs", true);
  const tools = requireArray(manifest.tools, "manifest.tools");
  if (manifest.targets !== undefined) {
    const targets = requireArray(manifest.targets, "manifest.targets");
    for (const [idx, tgt] of targets.entries()) {
      const path = `manifest.targets[${idx}]`;
      requireObject(tgt, path);
      requireKeys(tgt, ["target_id", "source"], path);
      requireString(tgt.target_id, `${path}.target_id`);
      validateSource(tgt.source, `${path}.source`);
    }
  }
  requireArray(manifest.contracts, "manifest.contracts", true);
  if (manifest.requirement_refs !== undefined) requireStringArray(manifest.requirement_refs, "manifest.requirement_refs", true);

  const toolIds = new Set();
  for (const [index, tool] of tools.entries()) {
    const path = `manifest.tools[${index}]`;
    requireObject(tool, path);
    const required = [
      "tool_id", "major_version", "public_contract", "source",
      "input_schema", "output_schema", "effects", "resource_scopes", "approval_required", "retry_policy",
    ];
    const allowed = [...required, "description", "tool_definition_digest", "target"];
    requireKeys(tool, required, path);
    allowOnlyKeys(tool, allowed, path);
    requireString(tool.tool_id, `${path}.tool_id`);
    if (toolIds.has(tool.tool_id)) invalid(`${path}.tool_id`, "must be unique");
    toolIds.add(tool.tool_id);
    requireStringArray(tool.effects, `${path}.effects`, true);
    validateSource(tool.source, `${path}.source`);
  }

  const graphIds = new Set();
  const nodeIds = new Set();
  const edgeIds = new Set();
  const nodeToGraph = new Map();
  const edgeById = new Map();
  for (const [graphIndex, graph] of graphs.entries()) {
    const path = `manifest.graphs[${graphIndex}]`;
    requireObject(graph, path);
    const required = [
      "graph_id", "category", "major_version", "source", "input_schema", "state_schema",
      "output_schema", "entry_node", "terminal_nodes", "initialization", "nodes", "edges", "parallel_groups",
      "loops", "collections",
      "declared_graphs", "declared_tools", "declared_models", "limits", "recovery", "public_contract",
    ];
    const allowed = [...required, "description", "graph_definition_digest", "graph_configuration_digest"];
    requireKeys(graph, required, path);
    allowOnlyKeys(graph, allowed, path);
    requireString(graph.graph_id, `${path}.graph_id`);
    if (graphIds.has(graph.graph_id)) invalid(`${path}.graph_id`, "must be unique");
    graphIds.add(graph.graph_id);
    if (graph.graph_definition_digest !== undefined) requireString(graph.graph_definition_digest, `${path}.graph_definition_digest`);
    if (graph.graph_configuration_digest !== undefined) requireString(graph.graph_configuration_digest, `${path}.graph_configuration_digest`);
    if (!["orchestrator", "task", "context"].includes(graph.category)) invalid(`${path}.category`, "must be orchestrator, task, or context");
    if (graph.description !== undefined) requireString(graph.description, `${path}.description`);
    validateSource(graph.source, `${path}.source`);
    requireObject(graph.initialization, `${path}.initialization`);
    requireArray(graph.loops, `${path}.loops`);
    requireArray(graph.collections, `${path}.collections`);
    requireArray(graph.parallel_groups, `${path}.parallel_groups`);
    requireStringArray(graph.declared_graphs, `${path}.declared_graphs`);
    requireStringArray(graph.declared_tools, `${path}.declared_tools`);
    requireStringArray(graph.declared_models, `${path}.declared_models`);

    const localNodeIds = new Set();
    const nodes = requireArray(graph.nodes, `${path}.nodes`, true);
    for (const [nodeIndex, node] of nodes.entries()) {
      const nodePath = `${path}.nodes[${nodeIndex}]`;
      requireObject(node, nodePath);
      const required = ["node_id", "kind", "source"];
      const allowed = [...required, "description", "uses_graph", "uses_tool", "uses_model", "prompt_source", "model_view_schema", "model_response_schema", "reducer"];
      requireKeys(node, required, nodePath);
      allowOnlyKeys(node, allowed, nodePath);
      requireString(node.node_id, `${nodePath}.node_id`);
      if (!node.node_id.startsWith(`${graph.graph_id}#`)) invalid(`${nodePath}.node_id`, "must belong to its containing graph");
      if (nodeIds.has(node.node_id)) invalid(`${nodePath}.node_id`, "must be globally unique");
      nodeIds.add(node.node_id);
      localNodeIds.add(node.node_id);
      nodeToGraph.set(node.node_id, graph.graph_id);
      if (!["deterministic", "model", "subgraph", "tool", "artifact", "router", "join", "approval", "init", "finish"].includes(node.kind)) {
        invalid(`${nodePath}.kind`, "is not a recognized node kind");
      }
      if (node.description !== undefined) requireString(node.description, `${nodePath}.description`);
      validateSource(node.source, `${nodePath}.source`);
      if (node.kind === "subgraph") requireString(node.uses_graph, `${nodePath}.uses_graph`);
      if (node.kind === "tool") requireString(node.uses_tool, `${nodePath}.uses_tool`);
      if (node.kind === "model") requireString(node.uses_model, `${nodePath}.uses_model`);
    }

    requireReference(graph.entry_node, localNodeIds, `${path}.entry_node`);
    const terminalNodes = requireStringArray(graph.terminal_nodes, `${path}.terminal_nodes`, true);
    terminalNodes.forEach((id, index) => requireReference(id, localNodeIds, `${path}.terminal_nodes[${index}]`));
    const edges = requireArray(graph.edges, `${path}.edges`);
    for (const [edgeIndex, edge] of edges.entries()) {
      const edgePath = `${path}.edges[${edgeIndex}]`;
      requireObject(edge, edgePath);
      const required = ["edge_id", "from", "to", "on"];
      const allowed = [...required, "route_key", "label"];
      requireKeys(edge, required, edgePath);
      allowOnlyKeys(edge, allowed, edgePath);
      requireString(edge.edge_id, `${edgePath}.edge_id`);
      if (!edge.edge_id.startsWith(`${graph.graph_id}#edge/`)) invalid(`${edgePath}.edge_id`, "must belong to its containing graph");
      if (edgeIds.has(edge.edge_id)) invalid(`${edgePath}.edge_id`, "must be globally unique");
      edgeIds.add(edge.edge_id);
      edgeById.set(edge.edge_id, edge);
      requireReference(edge.from, localNodeIds, `${edgePath}.from`);
      requireReference(edge.to, localNodeIds, `${edgePath}.to`);
      requireString(edge.on, `${edgePath}.on`);
      if (edge.on === "route") requireString(edge.route_key, `${edgePath}.route_key`);
    }
  }

  for (const [graphIndex, graph] of graphs.entries()) {
    const path = `manifest.graphs[${graphIndex}]`;
    graph.declared_graphs.forEach((id, index) => requireReference(id, graphIds, `${path}.declared_graphs[${index}]`));
    graph.declared_tools.forEach((id, index) => requireReference(id, toolIds, `${path}.declared_tools[${index}]`));
    for (const [nodeIndex, node] of graph.nodes.entries()) {
      const nodePath = `${path}.nodes[${nodeIndex}]`;
      if (node.uses_graph !== undefined) {
        requireReference(node.uses_graph, graphIds, `${nodePath}.uses_graph`);
        if (!graph.declared_graphs.includes(node.uses_graph)) invalid(`${nodePath}.uses_graph`, "must also appear in declared_graphs");
      }
      if (node.uses_tool !== undefined) {
        requireReference(node.uses_tool, toolIds, `${nodePath}.uses_tool`);
        if (!graph.declared_tools.includes(node.uses_tool)) invalid(`${nodePath}.uses_tool`, "must also appear in declared_tools");
      }
      if (node.uses_model !== undefined && !graph.declared_models.includes(node.uses_model)) {
        invalid(`${nodePath}.uses_model`, "must also appear in declared_models");
      }
    }
  }

  return { graphIds, nodeIds, edgeIds, toolIds, nodeToGraph, edgeById };
}

const EVENT_TYPES = new Set([
  "run.created", "run.started", "run.status_changed", "run.completed", "graph.started", "graph.completed",
  "node.ready", "node.started", "node.value_recorded", "node.retry_scheduled", "node.completed", "edge.traversed",
  "model.started", "model.completed", "tool.authorization_decided", "approval.requested", "approval.decided",
  "effect.intent_recorded", "effect.started", "effect.completed", "effect.reconciliation_started",
  "effect.reconciliation_completed", "checkpoint.committed", "artifact.committed", "recovery.started",
  "recovery.completed", "observation.gap",
]);

function validateEvents(events, manifestIndex) {
  requireArray(events, "events", true);
  const eventIds = new Set();
  const bySequence = new Map();
  let runId = null;
  let previousSequence = 0;
  for (const [index, event] of events.entries()) {
    const path = `events[${index}]`;
    requireObject(event, path);
    const keys = [
      "schema_version", "event_id", "run_id", "sequence", "occurred_at", "type", "subject", "execution",
      "data", "causation_event_id", "correlation_id", "redaction",
    ];
    requireKeys(event, keys, path);
    allowOnlyKeys(event, keys, path);
    requireVersion(event.schema_version, `${path}.schema_version`);
    requireString(event.event_id, `${path}.event_id`);
    if (eventIds.has(event.event_id)) invalid(`${path}.event_id`, "must be unique");
    requireString(event.run_id, `${path}.run_id`);
    if (runId === null) runId = event.run_id;
    if (event.run_id !== runId) invalid(`${path}.run_id`, "must match every other event in this journal");
    requireInteger(event.sequence, `${path}.sequence`, 1);
    if (event.sequence !== index + 1) invalid(`${path}.sequence`, "must be gap-free and equal its one-based journal position");
    previousSequence = event.sequence;
    bySequence.set(event.sequence, event);
    requireTimestamp(event.occurred_at, `${path}.occurred_at`);
    if (!EVENT_TYPES.has(event.type)) invalid(`${path}.type`, "is not a 0.1.0-alpha event type");

    requireObject(event.subject, `${path}.subject`);
    requireKeys(event.subject, ["kind", "id"], `${path}.subject`);
    allowOnlyKeys(event.subject, ["kind", "id"], `${path}.subject`);
    requireString(event.subject.kind, `${path}.subject.kind`);
    requireString(event.subject.id, `${path}.subject.id`);
    if (event.subject.kind === "graph") requireReference(event.subject.id, manifestIndex.graphIds, `${path}.subject.id`);
    if (event.subject.kind === "node") requireReference(event.subject.id, manifestIndex.nodeIds, `${path}.subject.id`);
    if (event.subject.kind === "edge") requireReference(event.subject.id, manifestIndex.edgeIds, `${path}.subject.id`);
    if (event.subject.kind === "tool") requireReference(event.subject.id, manifestIndex.toolIds, `${path}.subject.id`);
    if (event.subject.kind === "run" && event.subject.id !== runId) invalid(`${path}.subject.id`, "must match the journal run_id");

    requireObject(event.execution, `${path}.execution`);
    const executionKeys = ["graph_id", "node_id", "tool_id", "graph_instance_id", "node_attempt_id", "model_call_id", "operation_id", "attempt"];
    allowOnlyKeys(event.execution, executionKeys, `${path}.execution`);
    if (event.execution.graph_id !== undefined) requireReference(event.execution.graph_id, manifestIndex.graphIds, `${path}.execution.graph_id`);
    if (event.execution.node_id !== undefined) requireReference(event.execution.node_id, manifestIndex.nodeIds, `${path}.execution.node_id`);
    if (event.execution.tool_id !== undefined && !String(event.execution.tool_id).endsWith("/tool/workflow/approve/v1")) {
      requireReference(event.execution.tool_id, manifestIndex.toolIds, `${path}.execution.tool_id`);
    }
    if (event.execution.node_id !== undefined && event.execution.graph_id !== undefined
        && manifestIndex.nodeToGraph.get(event.execution.node_id) !== event.execution.graph_id) {
      invalid(`${path}.execution.node_id`, "must belong to execution.graph_id");
    }
    for (const key of ["graph_instance_id", "node_attempt_id", "model_call_id", "operation_id"]) {
      if (event.execution[key] !== undefined) requireString(event.execution[key], `${path}.execution.${key}`);
    }
    if (event.execution.attempt !== undefined) requireInteger(event.execution.attempt, `${path}.execution.attempt`, 1);
    requireObject(event.data, `${path}.data`);
    if (event.data.failure !== undefined && event.data.failure !== null) {
      validateFailure(event.data.failure, `${path}.data.failure`);
    }

    if (event.type === "edge.traversed") {
      if (event.subject.kind !== "edge") invalid(`${path}.subject.kind`, "must be edge for edge.traversed");
      requireReference(event.data.edge_id, manifestIndex.edgeIds, `${path}.data.edge_id`);
      if (event.data.edge_id !== event.subject.id) invalid(`${path}.data.edge_id`, "must match subject.id");
      const edge = manifestIndex.edgeById.get(event.data.edge_id);
      if (event.data.from !== edge.from || event.data.to !== edge.to) invalid(`${path}.data`, "must match the manifest edge endpoints");
    }
    if (event.subject.kind === "node" && event.execution.node_id !== undefined && event.subject.id !== event.execution.node_id) {
      invalid(`${path}.subject.id`, "must match execution.node_id");
    }
    if (event.subject.kind === "graph" && event.execution.graph_id !== undefined && event.subject.id !== event.execution.graph_id) {
      invalid(`${path}.subject.id`, "must match execution.graph_id");
    }

    if (event.causation_event_id !== null) {
      requireString(event.causation_event_id, `${path}.causation_event_id`);
      if (!eventIds.has(event.causation_event_id)) invalid(`${path}.causation_event_id`, "must reference an earlier event in this ordered journal");
    }
    if (event.correlation_id !== null) requireString(event.correlation_id, `${path}.correlation_id`);
    requireObject(event.redaction, `${path}.redaction`);
    requireKeys(event.redaction, ["classification", "redacted_fields"], `${path}.redaction`);
    allowOnlyKeys(event.redaction, ["classification", "redacted_fields"], `${path}.redaction`);
    requireString(event.redaction.classification, `${path}.redaction.classification`);
    requireStringArray(event.redaction.redacted_fields, `${path}.redaction.redacted_fields`);
    eventIds.add(event.event_id);
  }
  return { runId, bySequence, lastSequence: previousSequence };
}

function validateProjection(run, manifest, manifestIndex, events, eventIndex) {
  requireObject(run, "run projection");
  const requiredRootKeys = [
    "schema_version", "projection_id", "workflow_id", "run_id", "definition_digest", "status",
    "observed_through_sequence", "created_at", "started_at", "completed_at", "attempts", "current",
    "graph_instances", "node_visits", "edge_traversals", "tool_outcome_ids", "approval_ids", "artifact_refs",
    "last_checkpoint_id", "terminal", "history_complete", "observation_gaps",
  ];
  const allowedRootKeys = [
    ...requiredRootKeys,
    "build_id",
    "graph_definition_digest",
    "graph_configuration_digest",
    "principal",
    "idempotency_key",
    "cancelled_by",
    "cancel_reason",
    "suspension_failure",
    "budgets",
    "checkpoints",
  ];
  requireKeys(run, requiredRootKeys, "run projection");
  allowOnlyKeys(run, allowedRootKeys, "run projection");
  requireVersion(run.schema_version, "run projection.schema_version");
  for (const key of ["projection_id", "workflow_id", "run_id", "definition_digest", "status"]) {
    requireString(run[key], `run projection.${key}`);
  }
  for (const key of ["build_id", "graph_definition_digest", "graph_configuration_digest", "idempotency_key", "cancel_reason"]) {
    if (run[key] !== undefined) requireString(run[key], `run projection.${key}`);
  }
  for (const key of ["principal", "cancelled_by", "budgets"]) {
    if (run[key] !== undefined && run[key] !== null) requireObject(run[key], `run projection.${key}`);
  }
  if (run.suspension_failure !== undefined && run.suspension_failure !== null) {
    validateFailure(run.suspension_failure, "run projection.suspension_failure");
  }
  if (run.checkpoints !== undefined) requireArray(run.checkpoints, "run projection.checkpoints");
  requireTimestamp(run.created_at, "run projection.created_at");
  if (run.started_at !== null) requireTimestamp(run.started_at, "run projection.started_at");
  if (run.completed_at !== null) requireTimestamp(run.completed_at, "run projection.completed_at");
  if (run.run_id !== eventIndex.runId) invalid("run projection.run_id", "must match the event journal run_id");
  if (run.definition_digest !== manifest.definition_digest) invalid("run projection.definition_digest", "must match the manifest definition_digest");
  if (run.build_id !== manifest.build_id) invalid("run projection.build_id", "must match the manifest build_id");
  requireInteger(run.observed_through_sequence, "run projection.observed_through_sequence", 1);
  if (run.observed_through_sequence !== eventIndex.lastSequence) {
    invalid("run projection.observed_through_sequence", "must match the final event sequence in this golden journal");
  }
  const attempts = requireArray(run.attempts, "run projection.attempts", true);
  const attemptIds = new Set();
  const attemptNumbers = new Set();
  for (const [index, attempt] of attempts.entries()) {
    const path = `run projection.attempts[${index}]`;
    requireObject(attempt, path);
    const keys = ["attempt_id", "number", "started_at", "ended_at", "result"];
    requireKeys(attempt, keys, path);
    allowOnlyKeys(attempt, keys, path);
    requireString(attempt.attempt_id, `${path}.attempt_id`);
    if (attemptIds.has(attempt.attempt_id)) invalid(`${path}.attempt_id`, "must be unique");
    attemptIds.add(attempt.attempt_id);
    requireInteger(attempt.number, `${path}.number`, 1);
    if (attemptNumbers.has(attempt.number)) invalid(`${path}.number`, "must be unique");
    attemptNumbers.add(attempt.number);
    requireTimestamp(attempt.started_at, `${path}.started_at`);
    if (attempt.ended_at !== null) requireTimestamp(attempt.ended_at, `${path}.ended_at`);
    requireString(attempt.result, `${path}.result`);
  }
  requireStringArray(run.tool_outcome_ids, "run projection.tool_outcome_ids");
  const approvalIds = new Set(requireStringArray(run.approval_ids, "run projection.approval_ids"));
  requireArray(run.artifact_refs, "run projection.artifact_refs");
  requireBoolean(run.history_complete, "run projection.history_complete");
  requireArray(run.observation_gaps, "run projection.observation_gaps");

  const graphInstances = requireArray(run.graph_instances, "run projection.graph_instances", true);
  const graphInstanceById = new Map();
  for (const [index, instance] of graphInstances.entries()) {
    const path = `run projection.graph_instances[${index}]`;
    requireObject(instance, path);
    const required = ["graph_instance_id", "graph_id", "parent_graph_instance_id", "status", "started_at", "completed_at"];
    const allowed = [...required, "parent_node_id", "retry_count"];
    requireKeys(instance, required, path);
    allowOnlyKeys(instance, allowed, path);
    requireString(instance.graph_instance_id, `${path}.graph_instance_id`);
    if (graphInstanceById.has(instance.graph_instance_id)) invalid(`${path}.graph_instance_id`, "must be unique");
    requireReference(instance.graph_id, manifestIndex.graphIds, `${path}.graph_id`);
    if (instance.parent_node_id !== undefined) requireReference(instance.parent_node_id, manifestIndex.nodeIds, `${path}.parent_node_id`);
    if (instance.retry_count !== undefined) requireInteger(instance.retry_count, `${path}.retry_count`, 0);
    requireString(instance.status, `${path}.status`);
    requireTimestamp(instance.started_at, `${path}.started_at`);
    if (instance.completed_at !== null) requireTimestamp(instance.completed_at, `${path}.completed_at`);
    graphInstanceById.set(instance.graph_instance_id, instance);
  }
  const rootInstances = graphInstances.filter((instance) => instance.parent_graph_instance_id === null);
  if (rootInstances.length !== 1) invalid("run projection.graph_instances", "must contain exactly one root graph instance");
  for (const [index, instance] of graphInstances.entries()) {
    if (instance.parent_graph_instance_id !== null) {
      requireString(instance.parent_graph_instance_id, `run projection.graph_instances[${index}].parent_graph_instance_id`);
      if (!graphInstanceById.has(instance.parent_graph_instance_id)) {
        invalid(`run projection.graph_instances[${index}].parent_graph_instance_id`, "must reference another graph instance");
      }
      if (instance.parent_graph_instance_id === instance.graph_instance_id) {
        invalid(`run projection.graph_instances[${index}].parent_graph_instance_id`, "must not reference itself");
      }
    }
  }

  const nodeVisits = requireArray(run.node_visits, "run projection.node_visits");
  const nodeAttemptIds = new Set();
  for (const [index, visit] of nodeVisits.entries()) {
    const path = `run projection.node_visits[${index}]`;
    requireObject(visit, path);
    const required = ["node_attempt_id", "graph_instance_id", "node_id", "attempt", "status", "started_at", "completed_at"];
    const allowed = [...required, "item_key", "retry_count"];
    requireKeys(visit, required, path);
    allowOnlyKeys(visit, allowed, path);
    requireString(visit.node_attempt_id, `${path}.node_attempt_id`);
    if (nodeAttemptIds.has(visit.node_attempt_id)) invalid(`${path}.node_attempt_id`, "must be unique");
    nodeAttemptIds.add(visit.node_attempt_id);
    requireString(visit.graph_instance_id, `${path}.graph_instance_id`);
    const instance = graphInstanceById.get(visit.graph_instance_id);
    if (!instance) invalid(`${path}.graph_instance_id`, "must reference a graph instance");
    requireReference(visit.node_id, manifestIndex.nodeIds, `${path}.node_id`);
    if (manifestIndex.nodeToGraph.get(visit.node_id) !== instance.graph_id) invalid(`${path}.node_id`, "must belong to the referenced graph instance");
    if (visit.item_key !== undefined) requireString(visit.item_key, `${path}.item_key`);
    requireInteger(visit.attempt, `${path}.attempt`, 1);
    if (visit.retry_count !== undefined) requireInteger(visit.retry_count, `${path}.retry_count`, 0);
    requireString(visit.status, `${path}.status`);
    requireTimestamp(visit.started_at, `${path}.started_at`);
    if (visit.completed_at !== null) requireTimestamp(visit.completed_at, `${path}.completed_at`);
  }

  const traversals = requireArray(run.edge_traversals, "run projection.edge_traversals");
  for (const [index, traversal] of traversals.entries()) {
    const path = `run projection.edge_traversals[${index}]`;
    requireObject(traversal, path);
    const required = ["edge_id", "on", "sequence", "traversed_at"];
    const allowed = [...required, "route_key"];
    requireKeys(traversal, required, path);
    allowOnlyKeys(traversal, allowed, path);
    requireReference(traversal.edge_id, manifestIndex.edgeIds, `${path}.edge_id`);
    requireString(traversal.on, `${path}.on`);
    if (traversal.on === "route") requireString(traversal.route_key, `${path}.route_key`);
    requireInteger(traversal.sequence, `${path}.sequence`, 1);
    requireTimestamp(traversal.traversed_at, `${path}.traversed_at`);
    const event = eventIndex.bySequence.get(traversal.sequence);
    if (!event || event.type !== "edge.traversed" || event.subject.id !== traversal.edge_id) {
      invalid(`${path}.sequence`, "must reference the matching edge.traversed event");
    }
  }

  requireObject(run.current, "run projection.current");
  const currentKeys = ["active_graph_instance_ids", "active_node_ids", "waiting_approval_ids"];
  requireKeys(run.current, currentKeys, "run projection.current");
  allowOnlyKeys(run.current, currentKeys, "run projection.current");
  const activeGraphInstanceIds = requireStringArray(run.current.active_graph_instance_ids, "run projection.current.active_graph_instance_ids");
  const activeNodeIds = requireStringArray(run.current.active_node_ids, "run projection.current.active_node_ids");
  const waitingApprovalIds = requireStringArray(run.current.waiting_approval_ids, "run projection.current.waiting_approval_ids");
  activeGraphInstanceIds.forEach((id, index) => {
    if (!graphInstanceById.has(id)) invalid(`run projection.current.active_graph_instance_ids[${index}]`, "must reference a graph instance");
  });
  activeNodeIds.forEach((id, index) => requireReference(id, manifestIndex.nodeIds, `run projection.current.active_node_ids[${index}]`));
  waitingApprovalIds.forEach((id, index) => {
    if (!approvalIds.has(id)) invalid(`run projection.current.waiting_approval_ids[${index}]`, "must reference approval_ids");
  });
  if (activeNodeIds.length > 0) {
    const activeGraphIds = new Set(activeGraphInstanceIds.map((id) => graphInstanceById.get(id).graph_id));
    activeNodeIds.forEach((id, index) => {
      if (!activeGraphIds.has(manifestIndex.nodeToGraph.get(id))) {
        invalid(`run projection.current.active_node_ids[${index}]`, "must belong to an active graph instance");
      }
    });
  }

  for (const [index, event] of events.entries()) {
    if (event.execution.graph_instance_id !== undefined && !graphInstanceById.has(event.execution.graph_instance_id)) {
      invalid(`events[${index}].execution.graph_instance_id`, "must reference the run projection");
    }
  }
  validateProjectionSemantics(run, manifest, events);
}

function validateProjectionSemantics(run, manifest, events) {
  let createdEvent = null;
  let completedEvent = null;
  let derivedRunStatus = null;
  for (const [index, event] of events.entries()) {
    const path = `events[${index}]`;
    if (event.type === "run.created") {
      if (createdEvent !== null) invalid(`${path}.type`, "duplicates run.created");
      createdEvent = event;
      requireString(event.data.status, `${path}.data.status`);
      derivedRunStatus = event.data.status;
    } else if (event.type === "run.started") {
      requireString(event.data.status, `${path}.data.status`);
      derivedRunStatus = event.data.status;
    } else if (event.type === "run.status_changed") {
      requireString(event.data.from, `${path}.data.from`);
      requireString(event.data.to, `${path}.data.to`);
      if (event.data.from !== derivedRunStatus) invalid(`${path}.data.from`, "does not match the preceding run status");
      derivedRunStatus = event.data.to;
    } else if (event.type === "run.completed") {
      if (completedEvent !== null) invalid(`${path}.type`, "duplicates run.completed");
      completedEvent = event;
      requireString(event.data.status, `${path}.data.status`);
      derivedRunStatus = event.data.status;
    }
  }
  if (createdEvent === null) invalid("events", "must contain one run.created event");
  if (createdEvent.sequence !== 1) invalid("events[0].type", "must be run.created");
  if (createdEvent.data.workflow_id !== run.workflow_id) invalid("run projection.workflow_id", "must match run.created");
  if (createdEvent.data.definition_digest !== manifest.definition_digest) {
    invalid("events[0].data.definition_digest", "must match the pinned manifest definition");
  }
  if (run.created_at !== createdEvent.occurred_at) invalid("run projection.created_at", "must match run.created");
  if (run.status !== derivedRunStatus) invalid("run projection.status", "must match the status derived from the journal");
  if (completedEvent !== null) {
    if (run.completed_at !== completedEvent.occurred_at) invalid("run projection.completed_at", "must match run.completed");
    if (!isObject(run.terminal) || run.terminal.status !== completedEvent.data.status) {
      invalid("run projection.terminal", "must match run.completed");
    }
  } else if (run.completed_at !== null || run.terminal !== null) {
    invalid("run projection", "cannot claim terminal completion without run.completed");
  }

  const attemptEvents = new Map();
  for (const event of events) {
    const number = event.execution.attempt;
    if (number === undefined) continue;
    let record = attemptEvents.get(number);
    if (!record) {
      record = { first: event, started: null, last: event, attemptId: undefined };
      attemptEvents.set(number, record);
    } else {
      record.last = event;
    }
    if (event.type === "run.started" && record.started === null) {
      record.started = event;
    }
    if (event.data.attempt_id !== undefined) {
      requireString(event.data.attempt_id, `events[${event.sequence - 1}].data.attempt_id`);
      if (record.attemptId !== undefined && record.attemptId !== event.data.attempt_id) {
        invalid(`events[${event.sequence - 1}].data.attempt_id`, "conflicts with the run attempt identity");
      }
      record.attemptId = event.data.attempt_id;
    }
  }
  const attemptNumbers = [...attemptEvents.keys()].sort((left, right) => left - right);
  if (run.attempts.length !== attemptNumbers.length) invalid("run projection.attempts", "count must match journal run attempts");
  const terminalStatuses = new Set(["succeeded", "empty", "failed", "partially_completed", "outcome_unknown", "cancelled"]);
  for (const [index, number] of attemptNumbers.entries()) {
    const path = `run projection.attempts[${index}]`;
    const projected = run.attempts[index];
    const recorded = attemptEvents.get(number);
    if (projected.number !== number) invalid(`${path}.number`, "must match journal attempt order");
    if (recorded.attemptId === undefined || projected.attempt_id !== recorded.attemptId) {
      invalid(`${path}.attempt_id`, "must match journal attempt identity");
    }
    const validStartTimes = new Set([recorded.first.occurred_at]);
    if (recorded.started !== null) validStartTimes.add(recorded.started.occurred_at);
    if (!validStartTimes.has(projected.started_at)) {
      invalid(`${path}.started_at`, "must match the attempt's start event");
    }
    const isLast = index === attemptNumbers.length - 1;
    const isTerminal = terminalStatuses.has(run.status);
    if (!isLast) {
      if (projected.result !== "suspended") invalid(`${path}.result`, "must match the journal-derived attempt result");
    } else if (isTerminal) {
      if (projected.result !== run.status) invalid(`${path}.result`, "must match the journal-derived attempt result");
    } else if (projected.result !== run.status && projected.result !== "running") {
      invalid(`${path}.result`, "must match the journal-derived attempt result");
    }
    const expectedEnd = !isLast || isTerminal ? recorded.last.occurred_at : null;
    if (projected.ended_at !== expectedEnd) invalid(`${path}.ended_at`, "must match the attempt's last event");
  }
  if (run.started_at !== run.attempts[0].started_at) invalid("run projection.started_at", "must match the first run attempt");

  const graphExecutions = new Map();
  for (const [index, event] of events.entries()) {
    if (event.type !== "graph.started" && event.type !== "graph.completed") continue;
    const path = `events[${index}]`;
    requireString(event.execution.graph_instance_id, `${path}.execution.graph_instance_id`);
    let record = graphExecutions.get(event.execution.graph_instance_id);
    if (!record) {
      record = { graphId: event.execution.graph_id, started: null, completed: null };
      graphExecutions.set(event.execution.graph_instance_id, record);
    }
    if (record.graphId !== event.execution.graph_id) invalid(`${path}.execution.graph_id`, "conflicts within one graph instance");
    if (event.type === "graph.started") {
      if (record.started !== null) invalid(`${path}.type`, "duplicates graph.started for one graph instance");
      record.started = event;
    } else {
      if (record.completed !== null) invalid(`${path}.type`, "duplicates graph.completed for one graph instance");
      record.completed = event;
    }
  }
  requireSameSet(
    run.graph_instances.map((instance) => instance.graph_instance_id),
    graphExecutions.keys(),
    "run projection.graph_instances",
    "identities and count must match graph lifecycle events",
  );
  for (const [index, instance] of run.graph_instances.entries()) {
    const path = `run projection.graph_instances[${index}]`;
    const record = graphExecutions.get(instance.graph_instance_id);
    if (record.started === null) invalid(path, "must have a graph.started event");
    if (instance.graph_id !== record.graphId) invalid(`${path}.graph_id`, "must match graph lifecycle events");
    if (instance.started_at !== record.started.occurred_at) invalid(`${path}.started_at`, "must match graph.started");
    const validOpenStatuses = new Set(["running"]);
    if (run.status === "waiting_approval" || run.status === "suspended") validOpenStatuses.add(run.status);
    if (record.completed !== null) {
      if (instance.status !== record.completed.data.status) invalid(`${path}.status`, "must match the latest graph lifecycle event");
    } else if (!validOpenStatuses.has(instance.status)) {
      invalid(`${path}.status`, "must match the latest graph lifecycle event");
    }
    const expectedCompletedAt = record.completed?.occurred_at ?? null;
    if (instance.completed_at !== expectedCompletedAt) invalid(`${path}.completed_at`, "must match graph.completed");
  }

  const nodeExecutions = new Map();
  const nodeAttemptsByNode = new Map();
  for (const [index, event] of events.entries()) {
    if (event.type !== "node.started" && event.type !== "node.completed") continue;
    const path = `events[${index}]`;
    requireString(event.execution.node_attempt_id, `${path}.execution.node_attempt_id`);
    let record = nodeExecutions.get(event.execution.node_attempt_id);
    if (!record) {
      record = {
        graphInstanceId: event.execution.graph_instance_id,
        nodeId: event.execution.node_id,
        started: null,
        completed: null,
      };
      nodeExecutions.set(event.execution.node_attempt_id, record);
    }
    if (record.graphInstanceId !== event.execution.graph_instance_id || record.nodeId !== event.execution.node_id) {
      invalid(`${path}.execution.node_attempt_id`, "conflicts with its earlier node identity");
    }
    if (event.type === "node.started") {
      if (record.started !== null) invalid(`${path}.type`, "duplicates node.started for one node attempt");
      record.started = event;
      const attempts = nodeAttemptsByNode.get(event.execution.node_id) ?? [];
      attempts.push(event.execution.node_attempt_id);
      nodeAttemptsByNode.set(event.execution.node_id, attempts);
    } else {
      if (record.completed !== null) invalid(`${path}.type`, "duplicates node.completed for one node attempt");
      record.completed = event;
    }
  }
  requireSameSet(
    run.node_visits.map((visit) => visit.node_attempt_id),
    nodeExecutions.keys(),
    "run projection.node_visits",
    "identities and count must match node lifecycle events",
  );
  for (const [index, visit] of run.node_visits.entries()) {
    const path = `run projection.node_visits[${index}]`;
    const record = nodeExecutions.get(visit.node_attempt_id);
    if (record.started === null) invalid(path, "must have a node.started event");
    if (visit.graph_instance_id !== record.graphInstanceId || visit.node_id !== record.nodeId) {
      invalid(path, "must match the node attempt's journal identity");
    }
    const attemptOrdinal = nodeAttemptsByNode.get(visit.node_id).indexOf(visit.node_attempt_id) + 1;
    if (visit.item_key === undefined && visit.attempt !== attemptOrdinal) invalid(`${path}.attempt`, "must match the node attempt count in journal order");
    if (visit.started_at !== record.started.occurred_at) invalid(`${path}.started_at`, "must match node.started");
    const validOpenStatuses = new Set(["running"]);
    if (run.status === "waiting_approval" || run.status === "suspended") validOpenStatuses.add(run.status);
    if (record.completed !== null) {
      if (visit.status !== record.completed.data.status) invalid(`${path}.status`, "must match the latest node lifecycle event");
    } else if (!validOpenStatuses.has(visit.status)) {
      invalid(`${path}.status`, "must match the latest node lifecycle event");
    }
    const expectedCompletedAt = record.completed?.occurred_at ?? null;
    if (visit.completed_at !== expectedCompletedAt) invalid(`${path}.completed_at`, "must match node.completed");
  }

  const edgeEvents = events.filter((event) => event.type === "edge.traversed");
  if (run.edge_traversals.length !== edgeEvents.length) {
    invalid("run projection.edge_traversals", "count must match edge.traversed events");
  }
  for (const [index, traversal] of run.edge_traversals.entries()) {
    const path = `run projection.edge_traversals[${index}]`;
    const event = edgeEvents[index];
    if (traversal.sequence !== event.sequence || traversal.edge_id !== event.subject.id || traversal.on !== event.data.on) {
      invalid(path, "must preserve journal traversal order, identity, and condition");
    }
    if ((traversal.route_key ?? null) !== (event.data.route_key ?? null)) invalid(`${path}.route_key`, "must match edge.traversed");
    if (traversal.traversed_at !== event.occurred_at) invalid(`${path}.traversed_at`, "must match edge.traversed");
  }
  const summarizeEdges = (items) => {
    const stats = new Map();
    for (const item of items) {
      const id = item.edge_id;
      const previous = stats.get(id);
      stats.set(id, {
        count: (previous?.count ?? 0) + 1,
        first: previous ? Math.min(previous.first, item.sequence) : item.sequence,
        last: previous ? Math.max(previous.last, item.sequence) : item.sequence,
      });
    }
    return stats;
  };
  const eventEdgeStats = summarizeEdges(edgeEvents.map((event) => ({ edge_id: event.subject.id, sequence: event.sequence })));
  const projectionEdgeStats = summarizeEdges(run.edge_traversals);
  requireSameSet(projectionEdgeStats.keys(), eventEdgeStats.keys(), "run projection.edge_traversals", "edge identities must match journal traversal statistics");
  for (const [edgeId, expected] of eventEdgeStats.entries()) {
    const actual = projectionEdgeStats.get(edgeId);
    if (actual.count !== expected.count || actual.first !== expected.first || actual.last !== expected.last) {
      invalid("run projection.edge_traversals", "counts and first/last sequences must match the journal");
    }
  }

  const approvalStates = new Map();
  for (const [index, event] of events.entries()) {
    if (event.type === "approval.requested") {
      if (approvalStates.has(event.subject.id)) invalid(`events[${index}].subject.id`, "duplicates approval.requested");
      approvalStates.set(event.subject.id, event.data.status);
    } else if (event.type === "approval.decided") {
      if (!approvalStates.has(event.subject.id)) invalid(`events[${index}].subject.id`, "has no preceding approval.requested");
      approvalStates.set(event.subject.id, event.data.status);
    }
  }
  requireSameSet(run.approval_ids, approvalStates.keys(), "run projection.approval_ids", "identities and count must match approval events");
  const waitingApprovals = [...approvalStates.entries()].filter(([, status]) => status === "pending").map(([id]) => id);
  requireSameSet(
    run.current.waiting_approval_ids,
    waitingApprovals,
    "run projection.current.waiting_approval_ids",
    "must match the latest approval state in the journal",
  );

  const activeGraphInstanceIds = [...graphExecutions.entries()]
    .filter(([, record]) => record.started !== null && record.completed === null)
    .map(([id]) => id);
  requireSameSet(
    run.current.active_graph_instance_ids,
    activeGraphInstanceIds,
    "run projection.current.active_graph_instance_ids",
    "must match unfinished graph lifecycle events",
  );
  const activeNodeIds = [...nodeExecutions.values()]
    .filter((record) => record.started !== null && record.completed === null)
    .map((record) => record.nodeId);
  requireSameSet(
    run.current.active_node_ids,
    activeNodeIds,
    "run projection.current.active_node_ids",
    "must match unfinished node lifecycle events",
  );
}

const FAILURE_KINDS = new Set([
  "validation", "authentication", "authorization", "approval_required", "not_found", "conflict", "rate_limited",
  "timeout", "cancelled", "budget_exhausted", "dependency", "permanent", "bug", "incompatible_definition",
]);

function validateFailure(failure, path = "failure", depth = 0) {
  requireObject(failure, path);
  const required = ["kind", "code", "message", "retryable"];
  const allowed = [...required, "details", "cause"];
  requireKeys(failure, required, path);
  allowOnlyKeys(failure, allowed, path);
  if (!FAILURE_KINDS.has(failure.kind)) invalid(`${path}.kind`, "is not a 0.1.0-alpha failure kind");
  requireString(failure.code, `${path}.code`);
  if (!/^[A-Z][A-Z0-9_]{2,63}$/.test(failure.code)) invalid(`${path}.code`, "must be a stable uppercase code");
  requireString(failure.message, `${path}.message`);
  requireBoolean(failure.retryable, `${path}.retryable`);
  if (failure.details !== undefined) {
    requireObject(failure.details, `${path}.details`);
    for (const [key, value] of Object.entries(failure.details)) {
      if (!/^[a-z][a-z0-9_]{0,63}$/.test(key)) invalid(`${path}.details`, "contains an invalid detail key");
      if (typeof value !== "string") invalid(`${path}.details.${key}`, "must be a safe string");
    }
  }
  if (failure.cause !== undefined) {
    if (depth >= 15) invalid(`${path}.cause`, "exceeds the maximum cause depth");
    validateFailure(failure.cause, `${path}.cause`, depth + 1);
  }
}

function validateFixtures(manifest, events, run, failure) {
  const manifestIndex = validateManifest(manifest);
  const eventIndex = validateEvents(events, manifestIndex);
  validateProjection(run, manifest, manifestIndex, events, eventIndex);
  if (failure !== null && failure !== undefined) {
    validateFailure(failure);
  }
}

async function fetchEndpoint(name, optional = false) {
  const url = new URL(name, apiRoot);
  let response;
  try {
    response = await fetch(url);
  } catch {
    throw new Error(`Fixture load failed: ${name} could not be read from the WayFoundry-UI server.`);
  }
  if (optional && response.status === 404) return null;
  if (!response.ok) throw new Error(`Fixture load failed: ${name} returned HTTP ${response.status}.`);
  try {
    return await response.json();
  } catch {
    throw new Error(`Fixture load failed: ${name} is not valid JSON.`);
  }
}

function manifestGraphs(manifest) {
  return manifest.graphs.map((graph) => ({
    raw: graph,
    id: graph.graph_id,
    name: graph.description ?? shortId(graph.graph_id),
    category: graph.category,
    nodes: [...graph.nodes],
    edges: graph.edges,
  }));
}

function nodeId(node) { return node.node_id; }
function edgeFrom(edge) { return edge.from; }
function edgeTo(edge) { return edge.to; }
function nodeTool(node) {
  return node.uses_tool
    ? state.manifest.tools.find((tool) => tool.tool_id === node.uses_tool)
    : null;
}
function nodeEffects(node) { return nodeTool(node)?.effects ?? []; }

function nodeProjectionMap(run) {
  const result = new Map();
  if (!run) return result;
  for (const visit of run.node_visits) {
    result.set(visit.node_id, visit);
  }
  return result;
}

function inferNodeStatus(id, projections, events) {
  const projected = projections.get(id);
  if (projected?.status) return projected.status;
  const related = events.filter((event) => event.execution.node_id === id || (event.subject.kind === "node" && event.subject.id === id));
  const latest = related.at(-1);
  const status = latest?.data.status ?? latest?.data.outcome_status;
  if (status) return status === "ok" ? "succeeded" : status;
  return "pending";
}

function eventFamily(event) {
  const type = event.type.toLowerCase();
  const subject = event.subject.kind.toLowerCase();
  if (type.includes("failed") || type.includes("failure") || event.data?.failure) return "failure";
  if (event.execution.tool_id || type.startsWith("effect.")) return "tool";
  for (const family of ["approval", "recovery", "tool", "graph"]) {
    if (type.includes(family) || subject === family) return family;
  }
  return "other";
}

function runStatus() { return state.run ? state.run.status : "pending"; }

function currentNodeIds() {
  return state.run ? state.run.current.active_node_ids : [];
}

function failureEvents() {
  return state.events.filter((event) => {
    const type = event.type.toLowerCase();
    const outcome = text(event.data.status ?? event.data.outcome ?? event.data.outcome_status, "").toLowerCase();
    return type.includes("failed") || type.includes("failure") || event.data?.failure || ["failed", "unknown", "outcome_unknown"].includes(outcome);
  });
}

function appendFailureFact(list, label, value) {
  const row = document.createElement("div");
  const term = document.createElement("dt");
  const description = document.createElement("dd");
  term.textContent = label;
  description.textContent = String(value);
  row.append(term, description);
  list.append(row);
}

function renderFailureDetails() {
  byId("failure-details-panel")?.remove();
  if (!state.failureExample) return;
  const records = failureEvents()
    .filter((event) => isObject(event.data.failure))
    .map((event) => ({
      title: `Recorded failure at event #${event.sequence}`,
      failure: event.data.failure,
      operationId: event.execution.operation_id,
      nodeId: event.execution.node_id,
    }));
  records.push({
    title: "Paired safe failure fixture",
    failure: state.failureExample,
    operationId: undefined,
    nodeId: undefined,
  });

  const panel = document.createElement("section");
  panel.id = "failure-details-panel";
  panel.className = "timeline-panel panel";
  panel.setAttribute("aria-labelledby", "failure-details-title");
  const eyebrow = document.createElement("p");
  eyebrow.className = "eyebrow";
  eyebrow.textContent = "What can fail";
  const heading = document.createElement("h2");
  heading.id = "failure-details-title";
  heading.textContent = "Safe failure details";
  const explanation = document.createElement("p");
  explanation.className = "detail-note";
  explanation.textContent = "The successful journal has no failure event. The paired fixture demonstrates the bounded public failure shape.";
  panel.append(eyebrow, heading, explanation);

  for (const record of records) {
    const article = document.createElement("article");
    const title = document.createElement("h3");
    title.textContent = record.title;
    const list = document.createElement("dl");
    list.className = "detail-list";
    appendFailureFact(list, "Code", record.failure.code);
    appendFailureFact(list, "Kind", labelize(record.failure.kind));
    appendFailureFact(list, "Safe message", record.failure.message);
    appendFailureFact(list, "Retryable", record.failure.retryable ? "Yes" : "No");
    if (record.operationId !== undefined) appendFailureFact(list, "Operation", record.operationId);
    if (record.nodeId !== undefined) appendFailureFact(list, "Node", record.nodeId);
    article.append(title, list);
    panel.append(article);
  }
  byId("timeline").closest(".timeline-panel").before(panel);
}

function renderLedger() {
  if (!state.run) {
    byId("ledger-visited").textContent = "0";
    byId("ledger-pending").textContent = "0";
    byId("ledger-approvals").textContent = "0";
    byId("ledger-approval-note").textContent = "no runs recorded";
    byId("ledger-attempts").textContent = "0 / 0";
    byId("ledger-failures").textContent = "0";
    byId("ledger-failure-note").textContent = "no runs recorded";
    byId("ledger-artifacts").textContent = "0";
    return;
  }
  const projections = nodeProjectionMap(state.run);
  const visited = new Set(state.run.node_visits.filter(value => value.status !== "pending").map(value => value.node_id)).size;
  const pendingIds = currentNodeIds();
  const approvalIds = state.run.approval_ids;
  const waitingApprovals = state.run.current.waiting_approval_ids;
  const runAttempts = state.run.attempts.length;
  const nodeAttempts = state.run.node_visits.length;
  const artifacts = state.run.artifact_refs;
  byId("ledger-visited").textContent = String(visited);
  byId("ledger-pending").textContent = String(pendingIds.length + waitingApprovals.length);
  byId("ledger-approvals").textContent = String(approvalIds.length);
  byId("ledger-approval-note").textContent = waitingApprovals.length ? `${waitingApprovals.length} waiting now` : "none waiting now";
  byId("ledger-attempts").textContent = `${runAttempts} / ${nodeAttempts}`;
  const recordedFailures = failureEvents().length;
  byId("ledger-failures").textContent = String(recordedFailures);
  byId("ledger-failure-note").textContent = state.failureExample
    ? `${recordedFailures} in journal · 1 separate failure fixture`
    : "recorded in this journal";
  byId("ledger-artifacts").textContent = String(artifacts.length);
}

function renderSummary() {
  const status = runStatus();
  if (!state.run) {
    byId("run-title").textContent = "No runs recorded yet";
    byId("run-description").textContent = "Displaying static graph topology from the compiled manifest. Execute a run to inspect events and overlays.";
    const statusBadge = byId("run-status");
    statusBadge.textContent = "Static manifest";
    statusBadge.className = "status-badge status-pending";
    byId("summary-graph").textContent = state.activeGraph ? state.activeGraph.name : "—";
    byId("summary-current").textContent = "No active run";
    byId("summary-events").textContent = "0";
    byId("summary-definition").textContent = `${state.manifest.definition_digest.slice(0, 18)}…`;
    renderLedger();
    renderFailureDetails();
    return;
  }
  const runId = state.run.run_id;
  byId("run-title").textContent = `Run ${shortId(runId)}`;
  byId("run-description").textContent = "A materialized view reconstructed from the immutable event journal.";
  const statusBadge = byId("run-status");
  statusBadge.textContent = labelize(status);
  statusBadge.className = `status-badge status-${status}`;
  byId("summary-graph").textContent = state.activeGraph ? state.activeGraph.name : "—";
  const projections = nodeProjectionMap(state.run);
  const current = [...projections.entries()].filter(([, value]) => ["running", "waiting_approval", "ready"].includes(value.status));
  byId("summary-current").textContent = current.length ? current.map(([id]) => shortId(id)).join(", ") : labelize(status);
  byId("summary-events").textContent = String(state.events.length);
  byId("summary-definition").textContent = `${state.manifest.definition_digest.slice(0, 18)}…`;
  renderLedger();
  renderFailureDetails();
}

function edgeTraversalStats() {
  const stats = new Map();
  const projected = state.run ? state.run.edge_traversals : [];
  const recorded = state.events
    .filter((event) => event.type === "edge.traversed")
    .map((event) => ({
      edge_id: event.subject.id,
      sequence: event.sequence,
      on: event.data.on,
      route_key: event.data.route_key,
    }));
  const traversals = recorded.length ? recorded : projected;
  for (const traversal of traversals) {
    const id = traversal.edge_id;
    const sequence = traversal.sequence;
    const previous = stats.get(id);
    stats.set(id, {
      count: (previous?.count || 0) + 1,
      first: previous ? Math.min(previous.first, sequence) : sequence,
      last: previous ? Math.max(previous.last, sequence) : sequence,
      on: traversal.on,
      routeKey: traversal.route_key,
    });
  }
  return stats;
}

function graphLevels(nodes, edges) {
  // Remove only DFS back edges for layering, then use longest paths in the
  // resulting DAG. Cross edges still order joins; all edges remain visible.
  const ids = new Set(nodes.map(nodeId));
  const outgoing = new Map([...ids].map((id) => [id, []]));
  for (const edge of edges) if (ids.has(edge.from) && ids.has(edge.to)) outgoing.get(edge.from).push(edge);
  const active = new Set(), visited = new Set(), back = new Set(), order = [];
  const visit = id => {
    if (visited.has(id)) return;
    active.add(id);
    for (const edge of outgoing.get(id)) {
      if (active.has(edge.to)) back.add(edge);
      else visit(edge.to);
    }
    active.delete(id); visited.add(id); order.push(id);
  };
  for (const id of ids) visit(id);
  const levels = new Map([...ids].map(id => [id, 0]));
  for (const id of order.reverse()) {
    for (const edge of outgoing.get(id)) if (!back.has(edge)) levels.set(edge.to, Math.max(levels.get(edge.to), levels.get(id) + 1));
  }
  return levels;
}

function clampZoom(scale) {
  if (!Number.isFinite(scale) || scale <= 0) return 1;
  return Math.min(GRAPH_ZOOM_MAX, Math.max(GRAPH_ZOOM_MIN, scale));
}

function computeFitTransform(contentWidth, contentHeight, viewportWidth, viewportHeight, padding = 28) {
  if (!(contentWidth > 0 && contentHeight > 0 && viewportWidth > 0 && viewportHeight > 0)) {
    return { scale: 1, tx: 0, ty: 0 };
  }
  const availW = Math.max(1, viewportWidth - padding * 2);
  const availH = Math.max(1, viewportHeight - padding * 2);
  const rawScale = Math.min(availW / contentWidth, availH / contentHeight);
  const scale = clampZoom(Math.min(1.25, rawScale));
  return {
    scale,
    tx: (viewportWidth - contentWidth * scale) / 2,
    ty: (viewportHeight - contentHeight * scale) / 2,
  };
}

function computeCenteredTransform(contentWidth, contentHeight, viewportWidth, viewportHeight, scale = 1) {
  const clamped = clampZoom(scale);
  if (!(contentWidth > 0 && contentHeight > 0 && viewportWidth > 0 && viewportHeight > 0)) {
    return { scale: clamped, tx: 0, ty: 0 };
  }
  return {
    scale: clamped,
    tx: (viewportWidth - contentWidth * clamped) / 2,
    ty: (viewportHeight - contentHeight * clamped) / 2,
  };
}

function computeZoomAtPoint(current, nextScale, focalX, focalY) {
  const scale = clampZoom(nextScale);
  const baseScale = current.scale > 0 ? current.scale : 1;
  const ratio = scale / baseScale;
  return {
    scale,
    tx: focalX - (focalX - current.tx) * ratio,
    ty: focalY - (focalY - current.ty) * ratio,
  };
}

function setGraphControlsEnabled(enabled) {
  for (const id of ["graph-zoom-in", "graph-zoom-out", "graph-zoom-reset", "graph-zoom-fit"]) {
    const el = byId(id);
    if (el) el.disabled = !enabled;
  }
}

function applyGraphTransform() {
  const view = state.graphView;
  if (view.viewportEl) {
    view.viewportEl.setAttribute(
      "transform",
      `translate(${view.tx.toFixed(2)} ${view.ty.toFixed(2)}) scale(${view.scale.toFixed(4)})`,
    );
  }
  const readout = byId("graph-zoom-reset");
  if (readout) {
    readout.textContent = `${Math.round(view.scale * 100)}%`;
  }
  const hasViewport = Boolean(view.viewportEl);
  const zoomInBtn = byId("graph-zoom-in");
  if (zoomInBtn) zoomInBtn.disabled = !hasViewport || view.scale >= GRAPH_ZOOM_MAX - 0.001;
  const zoomOutBtn = byId("graph-zoom-out");
  if (zoomOutBtn) zoomOutBtn.disabled = !hasViewport || view.scale <= GRAPH_ZOOM_MIN + 0.001;
}

function measureGraphCanvas() {
  const canvas = byId("graph-canvas");
  if (!canvas) return { width: 0, height: 0 };
  const rect = canvas.getBoundingClientRect();
  return { width: rect.width, height: rect.height };
}

function fitGraphToView() {
  const view = state.graphView;
  if (!view.viewportEl) return;
  const { width, height } = measureGraphCanvas();
  if (!(width > 0 && height > 0)) return;
  const next = computeFitTransform(view.contentWidth, view.contentHeight, width, height);
  view.scale = next.scale;
  view.tx = next.tx;
  view.ty = next.ty;
  view.viewportWidth = width;
  view.viewportHeight = height;
  view.isFitted = true;
  applyGraphTransform();
}

function resetGraphZoom() {
  const view = state.graphView;
  if (!view.viewportEl) return;
  const { width, height } = measureGraphCanvas();
  if (!(width > 0 && height > 0)) return;
  const next = computeCenteredTransform(view.contentWidth, view.contentHeight, width, height, 1);
  view.scale = next.scale;
  view.tx = next.tx;
  view.ty = next.ty;
  view.viewportWidth = width;
  view.viewportHeight = height;
  view.isFitted = false;
  applyGraphTransform();
}

function zoomGraphBy(factor, focalPoint = null) {
  const view = state.graphView;
  if (!view.viewportEl) return;
  const { width, height } = measureGraphCanvas();
  if (!(width > 0 && height > 0)) return;
  const fx = focalPoint ? focalPoint.x : width / 2;
  const fy = focalPoint ? focalPoint.y : height / 2;
  const next = computeZoomAtPoint(view, view.scale * factor, fx, fy);
  view.scale = next.scale;
  view.tx = next.tx;
  view.ty = next.ty;
  view.viewportWidth = width;
  view.viewportHeight = height;
  view.isFitted = false;
  applyGraphTransform();
}

function panGraphBy(dx, dy) {
  const view = state.graphView;
  if (!view.viewportEl) return;
  view.tx += dx;
  view.ty += dy;
  view.isFitted = false;
  applyGraphTransform();
}

function setModalInspectorOpen(open) {
  state.modalInspectorOpen = Boolean(open && state.graphExpanded);
  const inspector = byId("graph-modal-inspector");
  if (inspector) inspector.hidden = !state.modalInspectorOpen;
  const toggleBtn = byId("graph-inspector-toggle");
  if (toggleBtn) toggleBtn.setAttribute("aria-pressed", String(state.modalInspectorOpen));
}

function openGraphModal() {
  const modal = byId("graph-modal");
  const modalHost = byId("graph-modal-host");
  const workspaceHost = byId("graph-workspace-host");
  const content = byId("graph-content");
  if (!modal || !modalHost || !workspaceHost || !content || modal.open) return;

  workspaceHost.classList.add("is-modal-open");
  modalHost.append(content);
  state.graphExpanded = true;

  const expandBtn = byId("graph-expand-btn");
  if (expandBtn) {
    expandBtn.setAttribute("aria-expanded", "true");
    expandBtn.title = "Close expanded graph view (Esc)";
  }
  const label = byId("graph-expand-label");
  if (label) label.textContent = "Close";
  const expandIcon = byId("graph-expand-icon");
  if (expandIcon) expandIcon.hidden = true;
  const collapseIcon = byId("graph-collapse-icon");
  if (collapseIcon) collapseIcon.hidden = false;

  const inspectorToggle = byId("graph-inspector-toggle");
  if (inspectorToggle) inspectorToggle.hidden = false;
  setModalInspectorOpen(false);

  modal.showModal();
  if (typeof requestAnimationFrame === "function") {
    requestAnimationFrame(() => fitGraphToView());
  } else {
    fitGraphToView();
  }
}

function closeGraphModal() {
  const modal = byId("graph-modal");
  if (modal?.open) modal.close();
}

function restoreGraphFromModal() {
  const workspaceHost = byId("graph-workspace-host");
  const content = byId("graph-content");
  if (workspaceHost && content && content.parentElement !== workspaceHost) {
    workspaceHost.append(content);
  }
  workspaceHost?.classList.remove("is-modal-open");
  state.graphExpanded = false;

  const inspectorToggle = byId("graph-inspector-toggle");
  if (inspectorToggle) inspectorToggle.hidden = true;
  setModalInspectorOpen(false);

  const expandBtn = byId("graph-expand-btn");
  if (expandBtn) {
    expandBtn.setAttribute("aria-expanded", "false");
    expandBtn.title = "Expand graph to fill the viewport";
  }
  const label = byId("graph-expand-label");
  if (label) label.textContent = "Expand";
  const expandIcon = byId("graph-expand-icon");
  if (expandIcon) expandIcon.hidden = false;
  const collapseIcon = byId("graph-collapse-icon");
  if (collapseIcon) collapseIcon.hidden = true;

  if (typeof requestAnimationFrame === "function") {
    requestAnimationFrame(() => fitGraphToView());
  } else {
    fitGraphToView();
  }
  expandBtn?.focus();
}

function renderGraph() {
  const container = byId("graph-canvas");
  container.replaceChildren();
  state.graphView.viewportEl = null;
  if (!state.activeGraph?.nodes.length) {
    container.innerHTML = '<p class="loading-copy">This graph has no declared nodes.</p>';
    setGraphControlsEnabled(false);
    return;
  }

  const nodes = state.activeGraph.nodes;
  const edges = state.activeGraph.edges;
  const levels = graphLevels(nodes, edges);
  const columns = new Map();
  for (const node of nodes) {
    const level = levels.get(nodeId(node));
    if (!columns.has(level)) columns.set(level, []);
    columns.get(level).push(node);
  }
  const maxRows = Math.max(...[...columns.values()].map((column) => column.length));
  const maxLevel = Math.max(0, ...levels.values());
  const nodeWidth = 188;
  const nodeHeight = 76;
  const colStep = 304;
  const width = 60 + maxLevel * colStep + nodeWidth + 60;
  const needsLane = edge => levels.get(edge.to) <= levels.get(edge.from) || levels.get(edge.to) > levels.get(edge.from) + 1;
  const feedbackCount = edges.filter(needsLane).length;
  const feedbackSpace = feedbackCount * 32;
  const height = Math.max(320, maxRows * 168 + 100) + feedbackSpace;
  const positions = new Map();
  for (const [level, column] of [...columns.entries()].sort((a, b) => a[0] - b[0])) {
    const available = height - 80 - feedbackSpace;
    const gap = available / (column.length + 1);
    column.forEach((node, row) => positions.set(nodeId(node), {
      x: 60 + level * colStep,
      y: 40 + feedbackSpace + gap * (row + 1) - nodeHeight / 2,
    }));
  }

  const svgNS = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(svgNS, "svg");
  svg.setAttribute("class", "graph-svg");
  svg.setAttribute("aria-labelledby", "graph-svg-title");
  const title = document.createElementNS(svgNS, "title");
  title.setAttribute("id", "graph-svg-title");
  title.textContent = `${state.activeGraph.name} topology with recorded node statuses`;
  svg.append(title);

  const defs = document.createElementNS(svgNS, "defs");
  defs.innerHTML = [
    '<marker id="edge-arrow" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto"><path d="M0,0 L8,4 L0,8 z" fill="#9eb2c0"></path></marker>',
    '<marker id="edge-arrow-visited" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto"><path d="M0,0 L8,4 L0,8 z" fill="#0b6e75"></path></marker>',
  ].join("");
  svg.append(defs);

  const viewport = document.createElementNS(svgNS, "g");
  viewport.setAttribute("class", "graph-viewport");
  svg.append(viewport);

  const projections = nodeProjectionMap(state.run);
  const traversalStats = edgeTraversalStats();

  // Pre-compute port slots for forward edges sharing a source or target node so
  // multi-edges (e.g. succeeded + failed) and fan-in joins never overlap.
  const forwardEdges = edges.filter((e) => !needsLane(e) && positions.has(edgeFrom(e)) && positions.has(edgeTo(e)));
  const incomingByTarget = new Map();
  const outgoingBySource = new Map();
  for (const e of forwardEdges) {
    const t = edgeTo(e);
    if (!incomingByTarget.has(t)) incomingByTarget.set(t, []);
    incomingByTarget.get(t).push(e);
    const s = edgeFrom(e);
    if (!outgoingBySource.has(s)) outgoingBySource.set(s, []);
    outgoingBySource.get(s).push(e);
  }
  const sortByOtherY = (list, otherFn) => {
    list.sort((a, b) => {
      const ya = positions.get(otherFn(a)).y;
      const yb = positions.get(otherFn(b)).y;
      if (ya !== yb) return ya - yb;
      // Keep succeeded/primary edges above fallback (failed/empty/default) edges.
      const rank = (on) => (on === "succeeded" ? 0 : on === "approved" ? 1 : on === "route" ? 2 : on === "default" ? 3 : 4);
      return rank(a.on) - rank(b.on);
    });
  };
  for (const list of incomingByTarget.values()) sortByOtherY(list, edgeFrom);
  for (const list of outgoingBySource.values()) sortByOtherY(list, edgeTo);

  const portOffset = (index, total, maxSpan) => {
    if (total <= 1) return 0;
    const step = Math.min(14, (maxSpan * 2) / (total - 1));
    return -((total - 1) * step) / 2 + index * step;
  };

  // Paint untraversed edges underneath traversed edges so visited paths are never occluded.
  const edgeOrder = [...edges].sort((a, b) => {
    const ta = traversalStats.has(a.edge_id) ? 1 : 0;
    const tb = traversalStats.has(b.edge_id) ? 1 : 0;
    return ta - tb;
  });

  const edgePathsLayer = document.createElementNS(svgNS, "g");
  edgePathsLayer.setAttribute("class", "edge-paths-layer");
  const edgeLabelsLayer = document.createElementNS(svgNS, "g");
  edgeLabelsLayer.setAttribute("class", "edge-labels-layer");
  viewport.append(edgePathsLayer, edgeLabelsLayer);

  let feedbackLane = 0;
  for (const edge of edgeOrder) {
    const start = positions.get(edgeFrom(edge));
    const end = positions.get(edgeTo(edge));
    if (!start || !end) continue;
    const edgeId = edge.edge_id;
    const traversed = traversalStats.get(edgeId);
    const isFallback = ["failed", "empty"].includes(edge.on);
    const feedback = needsLane(edge);

    let x1 = start.x + nodeWidth;
    let y1 = start.y + nodeHeight / 2;
    let x2 = end.x;
    let y2 = end.y + nodeHeight / 2;
    let labelX;
    let labelY;
    let d;

    if (feedback) {
      const laneY = 26 + feedbackLane++ * 32;
      d = `M ${x1} ${y1} C ${x1 + 26} ${y1}, ${x1 + 26} ${laneY}, ${x1} ${laneY} L ${x2} ${laneY} C ${x2 - 26} ${laneY}, ${x2 - 26} ${y2}, ${x2} ${y2}`;
      labelX = (x1 + x2) / 2;
      labelY = laneY - 8;
    } else {
      const outList = outgoingBySource.get(edgeFrom(edge)) || [edge];
      const inList = incomingByTarget.get(edgeTo(edge)) || [edge];
      const siblings = forwardEdges.filter((item) => item.from === edge.from && item.to === edge.to);
      const sibIndex = siblings.indexOf(edge);
      const outDy = portOffset(outList.indexOf(edge), outList.length, 20);
      const inDy = portOffset(inList.indexOf(edge), inList.length, 22);
      y1 += outDy;
      y2 += inDy;

      const curve = Math.max(38, (x2 - x1) / 2);
      const sibBow = siblings.length > 1 ? (sibIndex - (siblings.length - 1) / 2) * 26 : 0;
      const c1x = x1 + curve;
      const c1y = y1 + sibBow;
      const c2x = x2 - curve;
      const c2y = y2 + sibBow;
      d = `M ${x1} ${y1} C ${c1x} ${c1y}, ${c2x} ${c2y}, ${x2} ${y2}`;
      // Cubic Bezier midpoint B(0.5) so every label sits directly on its own curve.
      labelX = 0.125 * x1 + 0.375 * c1x + 0.375 * c2x + 0.125 * x2;
      labelY = 0.125 * y1 + 0.375 * c1y + 0.375 * c2y + 0.125 * y2;
    }

    const path = document.createElementNS(svgNS, "path");
    path.setAttribute("d", d);
    const edgeClasses = ["graph-edge"];
    if (traversed) edgeClasses.push("visited");
    else if (isFallback) edgeClasses.push("fallback-unvisited");
    path.setAttribute("class", edgeClasses.join(" "));
    path.setAttribute("marker-end", traversed ? "url(#edge-arrow-visited)" : "url(#edge-arrow)");
    const edgeTip = document.createElementNS(svgNS, "title");
    edgeTip.textContent = `${shortId(edge.from)} → ${shortId(edge.to)} (on ${edge.on}${edge.route_key ? `:${edge.route_key}` : ""}, ${traversed ? `traversed ×${traversed.count}` : "not traversed"})`;
    path.append(edgeTip);
    edgePathsLayer.append(path);

    const condition = edge.on;
    const branchLabel = condition === "route"
      ? edge.route_key
      : ["default", "approved", "empty", "failed"].includes(condition)
        ? (!traversed && isFallback ? `if ${condition}` : condition)
        : edge.label;
    const traversalLabel = traversed
      ? `×${traversed.count} · #${traversed.first}${traversed.last === traversed.first ? "" : `–#${traversed.last}`}`
      : null;
    const labelText = [branchLabel, traversalLabel].filter(Boolean).join(" · ");
    if (labelText) {
      const labelGroup = document.createElementNS(svgNS, "g");
      labelGroup.setAttribute("class", `edge-label-group ${traversed ? "visited" : "unvisited"}`);
      labelGroup.setAttribute("transform", `translate(${labelX.toFixed(1)} ${labelY.toFixed(1)})`);
      const pillW = Math.max(36, labelText.length * 6.2 + 12);
      const pillH = 16;
      const bg = document.createElementNS(svgNS, "rect");
      bg.setAttribute("class", "edge-label-bg");
      bg.setAttribute("x", String(-pillW / 2));
      bg.setAttribute("y", String(-pillH / 2));
      bg.setAttribute("width", String(pillW));
      bg.setAttribute("height", String(pillH));
      bg.setAttribute("rx", "4");
      const label = document.createElementNS(svgNS, "text");
      label.setAttribute("x", "0");
      label.setAttribute("y", "3.5");
      label.setAttribute("text-anchor", "middle");
      label.setAttribute("class", `edge-label ${traversed ? "visited" : "unvisited"}`);
      label.textContent = labelText;
      labelGroup.append(bg, label);
      edgeLabelsLayer.append(labelGroup);
    }
  }

  for (const node of nodes) {
    const id = nodeId(node);
    const position = positions.get(id);
    const status = inferNodeStatus(id, projections, state.events);
    const group = document.createElementNS(svgNS, "g");
    group.setAttribute("class", `node-group status-${status}`);
    group.setAttribute("transform", `translate(${position.x} ${position.y})`);
    group.setAttribute("data-node-id", id);
    group.setAttribute("tabindex", "0");
    group.setAttribute("role", "button");
    group.setAttribute("aria-label", `${node.description ?? shortId(id)}, ${labelize(status)}`);
    const nodeTooltip = document.createElementNS(svgNS, "title");
    nodeTooltip.textContent = `${node.description ?? labelize(id.split("#").at(-1))} (${labelize(status)})`;
    const box = document.createElementNS(svgNS, "rect");
    box.setAttribute("class", "node-box");
    box.setAttribute("width", nodeWidth);
    box.setAttribute("height", nodeHeight);
    const nodeTitle = document.createElementNS(svgNS, "text");
    nodeTitle.setAttribute("x", "12");
    nodeTitle.setAttribute("y", "24");
    nodeTitle.setAttribute("class", "node-title");
    nodeTitle.textContent = labelize(id.split("#").at(-1)).slice(0, 23);
    const meta = document.createElementNS(svgNS, "text");
    meta.setAttribute("x", "12");
    meta.setAttribute("y", "42");
    meta.setAttribute("class", "node-meta");
    const tool = nodeTool(node);
    const effects = nodeEffects(node);
    const effectLabel = effects.map(labelize).join("+");
    meta.textContent = `${labelize(node.kind)}${effectLabel ? `/${effectLabel}` : ""} · ${labelize(status)}`;
    group.append(nodeTooltip, box, nodeTitle, meta);

    // Render compact governance / subgraph badges along the bottom strip of the node box.
    const badges = [];
    if (tool) {
      const hasDestroy = effects.includes("destroy");
      const hasWrite = effects.includes("write") || effects.includes("communicate");
      const effClass = hasDestroy ? "destroy" : hasWrite ? "write" : "read";
      badges.push({ label: effects.join("+").toUpperCase(), cls: `node-badge-${effClass}` });
      if (tool.approval_required) {
        badges.push({ label: "APPROVAL", cls: "node-badge-approval" });
      }
    } else if (node.kind === "approval") {
      badges.push({ label: "APPROVAL GATE", cls: "node-badge-approval" });
    } else if (node.kind === "subgraph" && node.uses_graph) {
      badges.push({ label: "OPEN SUBGRAPH ↗", cls: "node-badge-subgraph", drillGraphId: node.uses_graph });
    }
    let badgeX = 12;
    for (const b of badges) {
      const pillW = Math.min(nodeWidth - badgeX - 8, Math.max(44, b.label.length * 6.2 + 12));
      if (pillW < 28) break;
      const bg = document.createElementNS(svgNS, "g");
      bg.setAttribute("class", b.cls);
      bg.setAttribute("transform", `translate(${badgeX} 51)`);
      const rect = document.createElementNS(svgNS, "rect");
      rect.setAttribute("class", "node-badge-pill");
      rect.setAttribute("width", String(pillW));
      rect.setAttribute("height", "16");
      const txt = document.createElementNS(svgNS, "text");
      txt.setAttribute("class", "node-badge-text");
      txt.setAttribute("x", String(pillW / 2));
      txt.setAttribute("y", "11");
      txt.setAttribute("text-anchor", "middle");
      txt.textContent = b.label;
      bg.append(rect, txt);
      if (b.drillGraphId) {
        bg.addEventListener("click", (ev) => {
          if (suppressNextNodeClick) return;
          ev.stopPropagation();
          navigateToGraph(b.drillGraphId, true);
        });
      }
      group.append(bg);
      badgeX += pillW + 6;
    }

    const select = (fromUser = false) => {
      renderNodeDetail(node, status, projections.get(id));
      if (fromUser && state.graphExpanded) {
        setModalInspectorOpen(true);
      }
    };
    group.addEventListener("click", () => {
      if (suppressNextNodeClick) return;
      select(true);
    });
    if (node.kind === "subgraph" && node.uses_graph) {
      group.addEventListener("dblclick", (ev) => {
        ev.stopPropagation();
        navigateToGraph(node.uses_graph, true);
      });
    }
    group.addEventListener("keydown", (event) => {
      if (event.key === "Enter" || event.key === " ") {
        event.preventDefault();
        select(true);
      }
    });
    viewport.append(group);
  }
  container.append(svg);

  state.graphView.contentWidth = width;
  state.graphView.contentHeight = height;
  state.graphView.viewportEl = viewport;
  setGraphControlsEnabled(true);
  fitGraphToView();
  if (typeof requestAnimationFrame === "function") {
    requestAnimationFrame(() => {
      if (state.graphView.isFitted) fitGraphToView();
    });
  }

  const current = nodes.find((node) => ["running", "waiting_approval", "failed", "outcome_unknown"].includes(inferNodeStatus(nodeId(node), projections, state.events))) || nodes[0];
  renderNodeDetail(current, inferNodeStatus(nodeId(current), projections, state.events), projections.get(nodeId(current)));
}

function renderNodeDetail(node, status, projection) {
  const id = nodeId(node);
  state.selectedNodeId = id;
  const canvas = byId("graph-canvas");
  if (canvas) {
    for (const group of canvas.querySelectorAll(".node-group")) {
      group.classList.toggle("selected", group.getAttribute("data-node-id") === id);
    }
  }
  const titleText = node.description ?? shortId(id);
  const sourceText = `${node.source.path}:${node.source.start_line}`;
  const dependency = node.uses_graph ?? node.uses_tool ?? node.uses_model;
  const tool = nodeTool(node);
  const effects = nodeEffects(node);
  const loop = (state.activeGraph.raw.loops ?? []).find((item) => item.header === id);
  const nodeOps = state.operations.filter((op) => op.node_id === id);
  const nodeApps = state.approvals.filter((ap) => ap.requested_by?.node_id === id);

  const detailsMarkup = `
    <div><dt>Status</dt><dd>${escapeHtml(labelize(status))}</dd></div>
    <div><dt>Kind</dt><dd>${escapeHtml(labelize(node.kind))}</dd></div>
    <div><dt>Stable ID</dt><dd>${escapeHtml(id)}</dd></div>
    ${dependency ? `<div><dt>Uses</dt><dd>${escapeHtml(dependency)}</dd></div>` : ""}
    ${node.reducer ? `<div><dt>Reducer</dt><dd>${escapeHtml(node.reducer)}</dd></div>` : ""}
    ${effects.length ? `<div><dt>Effects</dt><dd>${escapeHtml(effects.map(labelize).join(", "))}</dd></div>` : ""}
    ${tool?.resource_scopes?.length ? `<div><dt>Resource scopes</dt><dd>${escapeHtml(tool.resource_scopes.join(", "))}</dd></div>` : ""}
    ${tool?.retry_policy ? `<div><dt>Retry policy</dt><dd>${escapeHtml(labelize(tool.retry_policy))}</dd></div>` : ""}
    ${tool?.target ? `<div><dt>External target</dt><dd>${escapeHtml(formatToolTargetSummary(tool.target))}</dd></div>` : ""}
    ${tool?.target?.overrides?.length ? `<div><dt>Target overrides</dt><dd>${escapeHtml(tool.target.overrides.map(labelize).join(", "))}</dd></div>` : ""}
    ${tool ? `<div><dt>Approval required</dt><dd>${tool.approval_required ? "Yes" : "No"}</dd></div>` : ""}
    ${tool?.tool_definition_digest ? `<div><dt>Tool digest</dt><dd>${escapeHtml(tool.tool_definition_digest)}</dd></div>` : ""}
    ${nodeOps.length ? `<div><dt>Recorded operations</dt><dd>${escapeHtml(nodeOps.map((op) => `${shortId(op.operation_id)} (${labelize(op.status)})`).join("; "))}</dd></div>` : ""}
    ${nodeApps.length ? `<div><dt>Recorded approvals</dt><dd>${escapeHtml(nodeApps.map((ap) => `${shortId(ap.approval_id)} (${labelize(ap.status)})`).join("; "))}</dd></div>` : ""}
    <div><dt>Source</dt><dd>${escapeHtml(sourceText)}</dd></div>
    ${loop ? `<div><dt>Loop visits</dt><dd>${escapeHtml((state.run?.node_visits ?? []).filter(visit => visit.node_id === id).length)} / ${loop.max_visits}</dd></div>` : ""}
  `;
  const attempts = projection?.attempt;
  const noteText = attempts
    ? `The recorded projection reports ${attempts} attempt${Number(attempts) === 1 ? "" : "s"} for this node.`
    : "This identity is shared by source metadata, the manifest, events, and the run projection.";

  byId("detail-title").textContent = titleText;
  byId("node-details").innerHTML = detailsMarkup;
  byId("node-note").textContent = noteText;

  const modalTitle = byId("modal-detail-title");
  if (modalTitle) modalTitle.textContent = titleText;
  const modalDetails = byId("modal-node-details");
  if (modalDetails) modalDetails.innerHTML = detailsMarkup;
  const modalNote = byId("modal-node-note");
  if (modalNote) modalNote.textContent = noteText;

  for (const actionsId of ["node-actions", "modal-node-actions"]) {
    const host = byId(actionsId);
    if (!host) continue;
    host.replaceChildren();
    if (node.kind === "subgraph" && node.uses_graph) {
      const targetGraph = state.graphs.find((g) => g.id === node.uses_graph);
      if (targetGraph) {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "btn btn-primary";
        btn.textContent = `Open subgraph: ${shortId(targetGraph.id)} →`;
        btn.addEventListener("click", () => navigateToGraph(targetGraph.id, true));
        host.append(btn);
      }
    }
  }
}

function navigateToGraph(graphId, pushTrail = false) {
  const target = state.graphs.find((g) => g.id === graphId);
  if (!target) return;
  if (pushTrail && state.activeGraph && state.activeGraph.id !== target.id) {
    state.graphTrail.push(state.activeGraph.id);
  }
  state.activeGraph = target;
  populateGraphSelect();
  renderGraphBreadcrumbs();
  renderSummary();
  renderGraph();
}

function renderGraphBreadcrumbs() {
  const nav = byId("graph-breadcrumbs");
  if (!nav) return;
  nav.replaceChildren();
  if (!state.graphTrail.length || !state.activeGraph) {
    nav.hidden = true;
    return;
  }
  nav.hidden = false;
  state.graphTrail.forEach((gid, idx) => {
    const g = state.graphs.find((item) => item.id === gid);
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "breadcrumb-btn";
    btn.textContent = g ? shortId(g.id) : shortId(gid);
    btn.addEventListener("click", () => {
      state.graphTrail = state.graphTrail.slice(0, idx);
      navigateToGraph(gid, false);
    });
    const sep = document.createElement("span");
    sep.className = "breadcrumb-sep";
    sep.textContent = "›";
    nav.append(btn, sep);
  });
  const current = document.createElement("span");
  current.className = "breadcrumb-current";
  current.textContent = shortId(state.activeGraph.id);
  nav.append(current);
}

function formatToolTargetSummary(target) {
  if (!isObject(target)) return "—";
  const parts = [];
  if (target.base_target_id) parts.push(target.base_target_id);
  if (target.consistency) {
    let c = `${labelize(target.consistency)} consistency`;
    if (target.consistency === "eventual") {
      const sub = [];
      if (target.settle_window_ms) sub.push(`${Math.round(target.settle_window_ms / 1000)}s window`);
      if (target.max_reconcile_attempts) sub.push(`max ${target.max_reconcile_attempts} probes`);
      if (sub.length) c += ` (${sub.join(", ")})`;
    }
    parts.push(c);
  }
  if (isObject(target.idempotency_keys)) {
    if (target.idempotency_keys.supported) {
      let idStr = "Idempotency keys";
      if (target.idempotency_keys.retention_ms) {
        const hrs = target.idempotency_keys.retention_ms / 3600000;
        idStr += hrs >= 1 ? ` (${hrs}h retention)` : ` (${Math.round(target.idempotency_keys.retention_ms / 1000)}s retention)`;
      }
      parts.push(idStr);
    } else {
      parts.push("No idempotency keys");
    }
  }
  if (target.reconcilable) parts.push("Reconcilable");
  if (target.unverifiable) parts.push("Unverifiable");
  return parts.join(" · ") || "—";
}

function formatPrincipal(principal) {
  if (!isObject(principal)) return "—";
  const parts = [principal.principal_id, principal.principal_class].filter(Boolean);
  const auth = [principal.authentication_method, principal.assurance].filter(Boolean).join("/");
  return auth ? `${parts.join(" · ")} (${auth})` : parts.join(" · ");
}

function formatCompactJSON(value) {
  try {
    return JSON.stringify(value, null, 2);
  } catch {
    return String(value);
  }
}

function renderGovernancePanel() {
  const approvalsEl = byId("governance-approvals");
  const opsEl = byId("governance-operations");
  const appCountEl = byId("gov-approval-count");
  const opCountEl = byId("gov-operation-count");
  if (!approvalsEl || !opsEl) return;

  const approvals = Array.isArray(state.approvals) ? state.approvals : [];
  const operations = Array.isArray(state.operations) ? state.operations : [];
  const outcomes = Array.isArray(state.toolOutcomes) ? state.toolOutcomes : [];
  if (appCountEl) appCountEl.textContent = `${approvals.length} approval${approvals.length === 1 ? "" : "s"}`;
  if (opCountEl) opCountEl.textContent = `${operations.length} operation${operations.length === 1 ? "" : "s"}`;

  approvalsEl.replaceChildren();
  if (!approvals.length) {
    approvalsEl.innerHTML = '<p class="loading-copy">No approvals recorded for this run.</p>';
  } else {
    for (const ap of approvals) {
      const card = document.createElement("article");
      card.className = "gov-card";
      const status = text(ap.status, "pending");
      const proposal = isObject(ap.proposal) ? ap.proposal : {};
      const decision = isObject(ap.decision) ? ap.decision : null;
      const previewMarkup = proposal.preview !== undefined && proposal.preview !== null
        ? `<pre class="gov-json-block">${escapeHtml(formatCompactJSON(proposal.preview))}</pre>`
        : "—";
      card.innerHTML = `
        <div class="gov-card-header">
          <div>
            <h4 class="gov-card-title">${escapeHtml(proposal.summary || proposal.tool_id || shortId(ap.approval_id))}</h4>
            <p class="gov-card-sub">${escapeHtml(ap.approval_id)}</p>
          </div>
          <span class="status-badge status-${escapeHtml(status === "approved" ? "succeeded" : status === "pending" ? "waiting_approval" : "failed")}">${escapeHtml(labelize(status))}</span>
        </div>
        <dl class="detail-list">
          ${proposal.tool_id ? `<div><dt>Tool</dt><dd>${escapeHtml(proposal.tool_id)}</dd></div>` : ""}
          ${ap.requested_by?.node_id ? `<div><dt>Requested by node</dt><dd>${escapeHtml(ap.requested_by.node_id)}</dd></div>` : ""}
          ${Array.isArray(proposal.effects) && proposal.effects.length ? `<div><dt>Effects</dt><dd>${escapeHtml(proposal.effects.map(labelize).join(", "))}</dd></div>` : ""}
          ${Array.isArray(proposal.resource_scopes) && proposal.resource_scopes.length ? `<div><dt>Resource scopes</dt><dd>${escapeHtml(proposal.resource_scopes.join(", "))}</dd></div>` : ""}
          <div><dt>Proposed preview</dt><dd>${previewMarkup}</dd></div>
          ${proposal.arguments_digest ? `<div><dt>Arguments digest</dt><dd>${escapeHtml(proposal.arguments_digest)}</dd></div>` : ""}
          ${ap.binding_digest ? `<div><dt>Binding digest</dt><dd>${escapeHtml(ap.binding_digest)}</dd></div>` : ""}
          ${proposal.tool_definition_digest ? `<div><dt>Tool definition digest</dt><dd>${escapeHtml(proposal.tool_definition_digest)}</dd></div>` : ""}
          ${ap.matched_rule_id ? `<div><dt>Matched policy rule</dt><dd>${escapeHtml(ap.matched_rule_id)}${ap.policy_digest ? ` (${escapeHtml(ap.policy_digest.slice(0, 18))}…)` : ""}</dd></div>` : ""}
          <div><dt>Requester</dt><dd>${escapeHtml(formatPrincipal(ap.requesting_principal))}</dd></div>
          ${decision ? `<div><dt>Approver / Decider</dt><dd>${escapeHtml(decision.principal ? formatPrincipal(decision.principal) : labelize(decision.source))}${decision.reason ? ` — ${escapeHtml(decision.reason)}` : ""}</dd></div>` : `<div><dt>Approver / Decider</dt><dd>Awaiting independent review</dd></div>`}
          ${ap.expires_at ? `<div><dt>Expires at</dt><dd>${escapeHtml(ap.expires_at)}</dd></div>` : ""}
        </dl>
      `;
      approvalsEl.append(card);
    }
  }

  opsEl.replaceChildren();
  const outcomeByOp = new Map();
  for (const out of outcomes) {
    if (out.operation_id) outcomeByOp.set(out.operation_id, out);
  }
  const reconcileByOp = new Map();
  for (const ev of state.events) {
    if (ev.type === "effect.reconciliation_completed" && ev.execution?.operation_id) {
      reconcileByOp.set(ev.execution.operation_id, ev.data || {});
    }
  }

  if (!operations.length) {
    opsEl.innerHTML = '<p class="loading-copy">No external tool operations recorded for this run.</p>';
  } else {
    for (const op of operations) {
      const card = document.createElement("article");
      card.className = "gov-card";
      const status = text(op.status, "pending");
      const out = outcomeByOp.get(op.operation_id);
      const rec = reconcileByOp.get(op.operation_id);
      const failure = op.failure || out?.failure || null;
      const manifestTool = (state.manifest?.tools || []).find((t) => t.tool_id === op.tool_id);
      const badgeClass = status === "succeeded" || status === "ok"
        ? "succeeded"
        : status === "waiting_approval"
          ? "waiting_approval"
          : status === "running" || status === "started" || status === "reconciling"
            ? "running"
            : "failed";
      card.innerHTML = `
        <div class="gov-card-header">
          <div>
            <h4 class="gov-card-title">${escapeHtml(op.tool_id || shortId(op.operation_id))}</h4>
            <p class="gov-card-sub">${escapeHtml(op.operation_id)}</p>
          </div>
          <span class="status-badge status-${escapeHtml(badgeClass)}">${escapeHtml(labelize(status))}</span>
        </div>
        <dl class="detail-list">
          ${op.node_id ? `<div><dt>Node</dt><dd>${escapeHtml(op.node_id)}</dd></div>` : ""}
          ${Array.isArray(op.effects) && op.effects.length ? `<div><dt>Effects</dt><dd>${escapeHtml(op.effects.map(labelize).join(", "))}</dd></div>` : ""}
          ${Array.isArray(op.scopes) && op.scopes.length ? `<div><dt>Resource scopes</dt><dd>${escapeHtml(op.scopes.join(", "))}</dd></div>` : ""}
          ${op.retry_policy ? `<div><dt>Retry policy</dt><dd>${escapeHtml(labelize(op.retry_policy))} (attempts: ${escapeHtml(text(op.attempt, "0"))})</dd></div>` : ""}
          ${manifestTool?.target ? `<div><dt>External target</dt><dd>${escapeHtml(formatToolTargetSummary(manifestTool.target))}</dd></div>` : ""}
          ${manifestTool?.target?.overrides?.length ? `<div><dt>Target overrides</dt><dd>${escapeHtml(manifestTool.target.overrides.map(labelize).join(", "))}</dd></div>` : ""}
          ${op.idempotency_key ? `<div><dt>Idempotency key</dt><dd>${escapeHtml(op.idempotency_key)}</dd></div>` : ""}
          ${op.approval_id ? `<div><dt>Approval ID</dt><dd>${escapeHtml(op.approval_id)}</dd></div>` : ""}
          ${rec ? `<div><dt>Reconciliation</dt><dd>${escapeHtml(labelize(rec.result || rec.status || "completed"))}${rec.outcome_status ? ` → ${escapeHtml(labelize(rec.outcome_status))}` : ""}</dd></div>` : ""}
          ${out ? `<div><dt>Tool outcome</dt><dd>${escapeHtml(labelize(out.status))}${out.retry ? ` · auto-retry: ${out.retry.may_retry_automatically ? "yes" : "no"}` : ""}</dd></div>` : ""}
          ${failure ? `<div><dt>Failure</dt><dd>${escapeHtml(`${failure.code} (${labelize(failure.kind)}): ${failure.message}`)}</dd></div>` : ""}
        </dl>
      `;
      opsEl.append(card);
    }
  }
}

function escapeHtml(value) {
  return text(value).replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;").replaceAll('"', "&quot;");
}

function eventLabel(event) {
  return labelize(event.type.replaceAll(".", " "));
}

function eventSummaryTag(event) {
  const data = isObject(event.data) ? event.data : {};
  if (event.type === "tool.authorization_decided") {
    return [data.decision, data.matched_rule_id].filter(Boolean).join(" · ");
  }
  if (event.type === "approval.requested" || event.type === "approval.decided") {
    return [data.status || data.decision, data.matched_rule_id || data.reason].filter(Boolean).join(" · ");
  }
  if (event.type === "effect.completed") {
    return data.status || data.outcome_status || "";
  }
  if (event.type === "effect.reconciliation_completed") {
    return [data.result || data.status, data.outcome_status].filter(Boolean).join(" → ");
  }
  if (event.type === "node.retry_scheduled") {
    return data.delay_ms !== undefined ? `retry #${data.attempt ?? "?"} · ${data.delay_ms}ms` : "";
  }
  if (event.type === "edge.traversed" && data.route_key) {
    return `route:${data.route_key}`;
  }
  if (isObject(data.failure) && data.failure.code) {
    return data.failure.code;
  }
  if (data.status) return String(data.status);
  if (data.to) return `${data.from || "?"} → ${data.to}`;
  return "";
}

function buildEventDetailFacts(event) {
  const facts = [];
  const data = isObject(event.data) ? event.data : {};
  const exec = isObject(event.execution) ? event.execution : {};
  const add = (label, val) => {
    if (val === undefined || val === null || val === "") return;
    facts.push([label, String(val)]);
  };

  add("Event type", event.type);
  add("Event ID", event.event_id);
  add("Causation event", event.causation_event_id);
  add("Graph", exec.graph_id);
  add("Node", exec.node_id);
  add("Tool", exec.tool_id);
  add("Operation ID", exec.operation_id);
  add("Node attempt", exec.node_attempt_id);

  // Governance-specific highlights from event.data
  add("Decision", data.decision);
  add("Matched rule", data.matched_rule_id);
  add("Reason", data.reason);
  if (isObject(data.principal)) add("Principal", formatPrincipal(data.principal));
  if (isObject(data.requesting_principal)) add("Requesting principal", formatPrincipal(data.requesting_principal));
  if (Array.isArray(data.effects) && data.effects.length) add("Effects", data.effects.join(", "));
  if (Array.isArray(data.resource_scopes) && data.resource_scopes.length) add("Resource scopes", data.resource_scopes.join(", "));
  add("Policy digest", data.policy_digest);
  add("Binding digest", data.binding_digest);
  add("Arguments digest", data.arguments_digest);
  add("Preview digest", data.preview_digest);
  add("Approval ID", data.approval_id);
  add("Status", data.status);
  add("Outcome status", data.outcome_status);
  add("Reconciliation result", data.result);
  add("Retry delay (ms)", data.delay_ms);
  add("Expires at", data.expires_at);
  if (isObject(data.failure)) {
    add("Failure", `${data.failure.code} (${data.failure.kind}, retryable=${data.failure.retryable}): ${data.failure.message}`);
  }
  return facts;
}

function renderTimeline() {
  const timeline = byId("timeline");
  timeline.replaceChildren();
  const visible = state.events.filter((event) => state.filter === "all" || eventFamily(event) === state.filter);
  for (const event of visible) {
    const item = document.createElement("li");
    item.className = "event event-expandable";
    const sequence = event.sequence;
    const subject = event.subject.id;
    const timestamp = event.occurred_at;
    const isExpanded = state.expandedEvents.has(sequence);
    const summaryTag = eventSummaryTag(event);

    const toggle = document.createElement("button");
    toggle.type = "button";
    toggle.className = "event-toggle";
    toggle.setAttribute("aria-expanded", String(isExpanded));
    toggle.setAttribute("data-sequence", String(sequence));
    toggle.innerHTML = `
      <span class="event-sequence">#${escapeHtml(text(sequence, "?"))}</span>
      <span class="event-rail"><i class="event-dot"></i></span>
      <span class="event-body">
        <strong>${escapeHtml(eventLabel(event))}${summaryTag ? `<span class="event-summary-pill">${escapeHtml(summaryTag)}</span>` : ""}</strong>
        <span>${escapeHtml(shortId(subject))}</span>
      </span>
      <time class="event-time" datetime="${escapeHtml(text(timestamp, ""))}">${escapeHtml(formatTime(timestamp))}</time>
      <span class="event-chevron" aria-hidden="true">${isExpanded ? "▾" : "▸"}</span>
    `;

    const detail = document.createElement("div");
    detail.className = "event-detail";
    detail.hidden = !isExpanded;

    const populateDetail = () => {
      const facts = buildEventDetailFacts(event);
      const listHtml = facts.map(([k, v]) => `<div><dt>${escapeHtml(k)}</dt><dd>${escapeHtml(v)}</dd></div>`).join("");
      const previewHtml = isObject(event.data?.preview)
        ? `<div><dt>Preview</dt><dd><pre class="gov-json-block">${escapeHtml(formatCompactJSON(event.data.preview))}</pre></dd></div>`
        : "";
      detail.innerHTML = `
        <dl class="detail-list">${listHtml}${previewHtml}</dl>
        <details class="event-raw-json">
          <summary>Raw event data (JSON)</summary>
          <pre class="gov-json-block">${escapeHtml(formatCompactJSON(event.data ?? {}))}</pre>
        </details>
      `;
    };
    if (isExpanded) populateDetail();

    toggle.addEventListener("click", () => {
      const nowOpen = detail.hidden;
      if (nowOpen) {
        state.expandedEvents.add(sequence);
        if (!detail.hasChildNodes()) populateDetail();
      } else {
        state.expandedEvents.delete(sequence);
      }
      detail.hidden = !nowOpen;
      toggle.setAttribute("aria-expanded", String(nowOpen));
      const chev = toggle.querySelector(".event-chevron");
      if (chev) chev.textContent = nowOpen ? "▾" : "▸";
    });

    item.append(toggle, detail);
    timeline.append(item);
  }
  if (!visible.length) timeline.innerHTML = '<li class="loading-copy">No events match this filter.</li>';
}

function formatTime(value) {
  if (!value) return "—";
  const parsed = new Date(value);
  if (Number.isNaN(parsed.valueOf())) return String(value);
  return new Intl.DateTimeFormat(undefined, { hour: "numeric", minute: "2-digit", second: "2-digit" }).format(parsed);
}

function populateGraphSelect() {
  const select = byId("graph-select");
  select.replaceChildren();
  state.graphs.forEach((graph, index) => {
    const option = document.createElement("option");
    option.value = String(index);
    option.textContent = `${graph.name} · ${labelize(graph.category)}`;
    select.append(option);
  });
  const activeIndex = Math.max(0, state.graphs.indexOf(state.activeGraph));
  select.value = String(activeIndex);
  select.disabled = state.graphs.length < 2;
}

function chooseInitialGraph() {
  if (!state.run) return state.graphs[0] ?? null;
  const current = new Set(currentNodeIds());
  const currentGraph = state.graphs.find((graph) => graph.nodes.some((node) => current.has(nodeId(node))));
  if (currentGraph) return currentGraph;
  const rootInstance = state.run.graph_instances.find((instance) => instance.parent_graph_instance_id === null);
  return state.graphs.find((graph) => graph.id === rootInstance?.graph_id) ?? state.graphs[0] ?? null;
}

function setSourceFeedback(message, isError = false) {
  const el = byId("source-feedback");
  if (!el) return;
  if (!message) {
    el.hidden = true;
    el.textContent = "";
    el.classList.remove("source-feedback-error");
    return;
  }
  el.hidden = false;
  el.textContent = message;
  el.classList.toggle("source-feedback-error", isError);
}

function renderSourceControls(info) {
  if (!info) return;
  const badge = byId("source-badge");
  if (badge) badge.textContent = `${info.source_name} (${info.source_mode})`;
  const exampleName = byId("example-name");
  if (exampleName) exampleName.textContent = info.source_name;

  const pathInput = byId("source-path-input");
  if (pathInput && document.activeElement !== pathInput) {
    pathInput.value = info.source_path || "";
  }

  const meta = byId("source-meta");
  if (meta) {
    if (info.source_mode === "sqlite") {
      meta.textContent = `SQLite (read-only): ${info.db_path}  ·  Manifest: ${info.manifest_path}`;
    } else if (info.source_mode === "bundle") {
      meta.textContent = info.source_path
        ? `JSON bundle: ${info.source_path}`
        : `Uploaded JSON bundle: ${info.source_name} (loaded in memory)`;
    } else {
      meta.textContent = `Embedded demo bundle (contract ${info.contract_version})`;
    }
  }

  const runSelect = byId("run-select");
  if (runSelect) {
    runSelect.replaceChildren();
    const runs = Array.isArray(info.runs) ? info.runs : [];
    if (!runs.length) {
      const opt = document.createElement("option");
      opt.value = "";
      opt.textContent = "No runs recorded";
      runSelect.append(opt);
      runSelect.disabled = true;
    } else {
      for (const run of runs) {
        const opt = document.createElement("option");
        opt.value = run.run_id;
        const graphShort = run.graph_id ? `${shortId(run.graph_id)} · ` : "";
        opt.textContent = `${shortId(run.run_id)} · ${graphShort}${labelize(run.status)} (${run.last_sequence} ev)`;
        runSelect.append(opt);
      }
      runSelect.value = info.active_run_id || runs[0].run_id;
      runSelect.disabled = runs.length < 2;
    }
  }

  const recentWrap = byId("recent-sources");
  if (recentWrap) {
    recentWrap.replaceChildren();
    const recents = Array.isArray(info.recent_sources) ? info.recent_sources : [];
    for (const item of recents) {
      const chip = document.createElement("button");
      chip.type = "button";
      chip.className = "recent-chip";
      if (item.mode === info.source_mode && item.path === info.source_path) {
        chip.classList.add("active");
      }
      chip.textContent = `${item.name} (${item.mode})`;
      chip.title = item.db_path || item.path || item.name;
      chip.addEventListener("click", () => switchSource({ mode: "directory", path: item.path }));
      recentWrap.append(chip);
    }
  }
}

async function postJSON(endpoint, body) {
  const url = new URL(endpoint, apiRoot);
  const response = await fetch(url, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  let data = null;
  try {
    data = await response.json();
  } catch {
    // ignore parse error
  }
  if (!response.ok) {
    throw new Error(data?.error || `Request failed with HTTP ${response.status}.`);
  }
  return data;
}

async function switchSource(payload) {
  setSourceFeedback("Loading source…", false);
  try {
    await postJSON("source", payload);
    setSourceFeedback("", false);
    const modal = byId("dir-modal");
    if (modal?.open) modal.close();
    await load();
  } catch (error) {
    setSourceFeedback(error instanceof Error ? error.message : "Could not load source.", true);
  }
}

async function selectRun(runId) {
  if (!runId) return;
  setSourceFeedback("Loading run…", false);
  try {
    await postJSON("run", { run_id: runId });
    setSourceFeedback("", false);
    await load();
  } catch (error) {
    setSourceFeedback(error instanceof Error ? error.message : "Could not select run.", true);
  }
}

const KNOWN_BUNDLE_FILES = new Set([
  "manifest.json",
  "events.json",
  "run-projection.json",
  "approvals.json",
  "operations.json",
  "tool-outcomes.json",
  "failure.json",
  "export-meta.json",
]);

const REQUIRED_BUNDLE_FILES = ["manifest.json", "events.json", "run-projection.json"];

function baseFileName(raw) {
  const norm = String(raw || "").trim().replaceAll("\\", "/");
  const idx = norm.lastIndexOf("/");
  return idx >= 0 ? norm.slice(idx + 1) : norm;
}

function isArchiveFileName(name) {
  const lower = baseFileName(name).toLowerCase();
  return lower.endsWith(".zip") || lower.endsWith(".tar.gz") || lower.endsWith(".tgz");
}

function isKnownBundleJsonName(name) {
  return KNOWN_BUNDLE_FILES.has(baseFileName(name));
}

function inferBundleNameFromFiles(files) {
  for (const file of files) {
    const rel = String(file?.webkitRelativePath || "").replaceAll("\\", "/").replace(/^\/+/, "");
    const parts = rel.split("/").filter(Boolean);
    if (parts.length >= 2) return parts[0];
  }
  return "dropped-bundle";
}

function classifyBundleUploadFiles(files, suggestedName = "") {
  const list = Array.isArray(files) ? files.filter(Boolean) : [];
  if (!list.length) {
    return {
      kind: "error",
      message: "No readable files were found. Drop a .zip / .tar.gz bundle archive, a bundle folder, or canonical JSON files.",
    };
  }

  const trimmedName = String(suggestedName || "").trim();
  const archives = list.filter((f) => isArchiveFileName(f.name));
  const knownJson = list.filter((f) => isKnownBundleJsonName(f.name));

  if (list.length === 1 && archives.length === 1) {
    return {
      kind: "archive",
      file: archives[0],
      name: trimmedName || baseFileName(archives[0].name),
    };
  }

  if (knownJson.length > 0) {
    const byName = new Map();
    for (const file of knownJson) {
      byName.set(baseFileName(file.name), file);
    }
    const missing = REQUIRED_BUNDLE_FILES.filter((req) => !byName.has(req));
    if (missing.length > 0) {
      return {
        kind: "error",
        message: `Incomplete bundle: missing ${missing.join(", ")}. Drop a .zip / .tar.gz archive, a bundle folder, or manifest.json + events.json + run-projection.json.`,
      };
    }
    return {
      kind: "files",
      files: [...byName.values()],
      name: trimmedName || inferBundleNameFromFiles(list),
    };
  }

  if (archives.length === 1) {
    return {
      kind: "archive",
      file: archives[0],
      name: trimmedName || baseFileName(archives[0].name),
    };
  }

  if (archives.length > 1) {
    return {
      kind: "error",
      message: "Drop one bundle archive (.zip, .tar.gz, or .tgz) at a time.",
    };
  }

  return {
    kind: "error",
    message: "Unsupported file dropped. Drop a WayFoundry run bundle (.zip, .tar.gz, .tgz), a bundle folder, or canonical JSON files (manifest.json, events.json, run-projection.json).",
  };
}

function isFileDragEvent(event) {
  const types = event?.dataTransfer?.types;
  if (!types) return false;
  return Array.from(types).includes("Files");
}

function readEntryFile(fileEntry) {
  return new Promise((resolve, reject) => {
    fileEntry.file(resolve, reject);
  });
}

function readAllDirectoryEntries(dirEntry) {
  return new Promise((resolve, reject) => {
    const reader = dirEntry.createReader();
    const collected = [];
    const readBatch = () => {
      reader.readEntries((batch) => {
        if (!batch || batch.length === 0) {
          resolve(collected);
          return;
        }
        collected.push(...batch);
        readBatch();
      }, reject);
    };
    readBatch();
  });
}

async function collectFilesFromEntries(entries, depth = 0) {
  if (depth > 3) return [];
  const results = [];
  for (const entry of entries) {
    if (!entry) continue;
    const entryName = String(entry.name || "");
    if (entryName === "__MACOSX" || entryName.startsWith("._")) continue;
    if (entry.isFile) {
      if (depth === 0 || isKnownBundleJsonName(entryName) || isArchiveFileName(entryName)) {
        try {
          results.push(await readEntryFile(entry));
        } catch {
          // Ignore unreadable individual entries; validation reports missing required files.
        }
      }
    } else if (entry.isDirectory) {
      try {
        const children = await readAllDirectoryEntries(entry);
        const nested = await collectFilesFromEntries(children, depth + 1);
        results.push(...nested);
      } catch {
        // Ignore unreadable nested directories.
      }
    }
  }
  return results;
}

async function extractDroppedBundlePayload(entries, fallbackFiles) {
  const hasDirectory = entries.some((entry) => entry?.isDirectory);
  if (hasDirectory) {
    const suggestedName = entries.length === 1 && entries[0]?.isDirectory ? entries[0].name : "";
    const files = await collectFilesFromEntries(entries, 0);
    return { files, suggestedName };
  }
  return { files: fallbackFiles, suggestedName: "" };
}

async function uploadBundleFiles(files, suggestedName = "") {
  const plan = classifyBundleUploadFiles(files, suggestedName);
  if (plan.kind === "error") {
    setSourceFeedback(plan.message, true);
    return;
  }

  const formData = new FormData();
  if (plan.name) formData.append("name", plan.name);
  if (plan.kind === "archive") {
    formData.append("bundle", plan.file, baseFileName(plan.file.name) || plan.name);
  } else {
    for (const file of plan.files) {
      formData.append("files", file, baseFileName(file.name));
    }
  }

  setSourceFeedback(`Loading bundle "${plan.name}"…`, false);
  try {
    const url = new URL("source/upload", apiRoot);
    const response = await fetch(url, { method: "POST", body: formData });
    let info = null;
    try {
      info = await response.json();
    } catch {
      // ignore parse error
    }
    if (!response.ok) {
      throw new Error(info?.error || `Bundle upload failed with HTTP ${response.status}.`);
    }
    const modal = byId("dir-modal");
    if (modal?.open) modal.close();
    await load();
    if (byId("error-panel")?.hidden) {
      const runLabel = info?.active_run_id ? ` · run ${shortId(info.active_run_id)}` : "";
      setSourceFeedback(`Loaded bundle "${info?.source_name || plan.name}"${runLabel}.`, false);
    } else {
      setSourceFeedback("", false);
    }
  } catch (error) {
    setSourceFeedback(error instanceof Error ? error.message : "Could not load dropped bundle.", true);
  }
}

function bindBundleDropInteractions() {
  const overlay = byId("drop-overlay");
  const dropHint = byId("bundle-drop-hint");
  const fileInput = byId("bundle-file-input");
  const openFilePicker = () => {
    if (!fileInput) return;
    fileInput.value = "";
    fileInput.click();
  };

  byId("upload-bundle-btn")?.addEventListener("click", openFilePicker);
  dropHint?.addEventListener("click", openFilePicker);
  dropHint?.addEventListener("keydown", (event) => {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      openFilePicker();
    }
  });
  fileInput?.addEventListener("change", () => {
    const picked = [...(fileInput.files || [])];
    fileInput.value = "";
    if (picked.length > 0) {
      uploadBundleFiles(picked);
    }
  });

  let dragDepth = 0;
  const setOverlayVisible = (visible) => {
    if (overlay) {
      overlay.hidden = !visible;
      overlay.setAttribute("aria-hidden", String(!visible));
    }
    dropHint?.classList.toggle("is-drag-over", visible);
    document.body?.classList.toggle("is-file-dragging", visible);
  };

  const clearDragState = () => {
    dragDepth = 0;
    setOverlayVisible(false);
  };

  window.addEventListener("dragenter", (event) => {
    if (!isFileDragEvent(event)) return;
    event.preventDefault();
    dragDepth += 1;
    setOverlayVisible(true);
  });

  window.addEventListener("dragover", (event) => {
    if (!isFileDragEvent(event)) return;
    event.preventDefault();
    if (event.dataTransfer) event.dataTransfer.dropEffect = "copy";
    setOverlayVisible(true);
  });

  window.addEventListener("dragleave", (event) => {
    if (dragDepth <= 0) return;
    dragDepth -= 1;
    if (dragDepth <= 0 || event.relatedTarget === null) {
      clearDragState();
    }
  });

  window.addEventListener("drop", (event) => {
    if (!isFileDragEvent(event) && dragDepth <= 0) return;
    event.preventDefault();
    clearDragState();

    // Capture entries & files synchronously before the browser clears dataTransfer.
    const entries = [...(event.dataTransfer?.items || [])]
      .map((item) => (typeof item.webkitGetAsEntry === "function" ? item.webkitGetAsEntry() : null))
      .filter(Boolean);
    const fallbackFiles = [...(event.dataTransfer?.files || [])];

    extractDroppedBundlePayload(entries, fallbackFiles)
      .then(({ files, suggestedName }) => uploadBundleFiles(files, suggestedName))
      .catch((error) => {
        setSourceFeedback(error instanceof Error ? error.message : "Could not read dropped bundle.", true);
      });
  });

  window.addEventListener("dragend", clearDragState);
  window.addEventListener("blur", clearDragState);
}

async function browseDirectory(targetPath) {
  const errEl = byId("browse-error");
  if (errEl) {
    errEl.hidden = true;
    errEl.textContent = "";
  }
  const url = new URL("fs/browse", apiRoot);
  if (targetPath) url.searchParams.set("path", targetPath);

  let data;
  try {
    const res = await fetch(url);
    data = await res.json();
    if (!res.ok) throw new Error(data?.error || `HTTP ${res.status}`);
  } catch (error) {
    if (errEl) {
      errEl.hidden = false;
      errEl.textContent = error instanceof Error ? error.message : "Unable to browse directory.";
    }
    return;
  }

  state.browseCurrent = data.current_path || "";
  state.browseParent = data.parent_path || "";
  const input = byId("browse-path-input");
  if (input) input.value = state.browseCurrent;
  const upBtn = byId("browse-up-btn");
  if (upBtn) upBtn.disabled = !state.browseParent;

  const matchBanner = byId("browse-current-match");
  if (matchBanner) {
    if (data.detected) {
      matchBanner.hidden = false;
      byId("browse-match-title").textContent =
        data.detected.kind === "sqlite"
          ? "WayFoundry SQLite database detected in this directory"
          : "Canonical JSON bundle detected in this directory";
      byId("browse-match-detail").textContent = data.detected.db_path || data.detected.manifest_path || state.browseCurrent;
    } else {
      matchBanner.hidden = true;
    }
  }

  const list = byId("browse-list");
  list.replaceChildren();
  const entries = Array.isArray(data.entries) ? data.entries : [];
  if (!entries.length) {
    const empty = document.createElement("li");
    empty.className = "loading-copy";
    empty.textContent = "No subdirectories found here.";
    list.append(empty);
    return;
  }

  for (const entry of entries) {
    const li = document.createElement("li");
    li.className = "browse-item";

    const main = document.createElement("div");
    main.className = "browse-item-main";
    const folderBtn = document.createElement("button");
    folderBtn.type = "button";
    folderBtn.className = "browse-folder-btn";
    folderBtn.textContent = entry.name;
    folderBtn.addEventListener("click", () => browseDirectory(entry.path));
    main.append(folderBtn);

    if (entry.detected) {
      const badge = document.createElement("span");
      badge.className = `detect-badge detect-${entry.detected.kind}`;
      badge.textContent = entry.detected.kind === "sqlite" ? "SQLite DB" : "JSON Bundle";
      main.append(badge);
    }

    const actions = document.createElement("div");
    actions.className = "browse-item-actions";
    if (entry.detected) {
      const loadBtn = document.createElement("button");
      loadBtn.type = "button";
      loadBtn.className = "btn btn-primary";
      loadBtn.textContent = "Load";
      loadBtn.addEventListener("click", () => switchSource({ mode: "directory", path: entry.path }));
      actions.append(loadBtn);
    }
    const openBtn = document.createElement("button");
    openBtn.type = "button";
    openBtn.className = "btn";
    openBtn.textContent = "Open";
    openBtn.addEventListener("click", () => browseDirectory(entry.path));
    actions.append(openBtn);

    li.append(main, actions);
    list.append(li);
  }
}

function bindGraphInteractions() {
  byId("graph-zoom-in")?.addEventListener("click", () => zoomGraphBy(GRAPH_ZOOM_STEP));
  byId("graph-zoom-out")?.addEventListener("click", () => zoomGraphBy(1 / GRAPH_ZOOM_STEP));
  byId("graph-zoom-reset")?.addEventListener("click", () => resetGraphZoom());
  byId("graph-zoom-fit")?.addEventListener("click", () => fitGraphToView());

  byId("graph-expand-btn")?.addEventListener("click", () => {
    if (state.graphExpanded) closeGraphModal();
    else openGraphModal();
  });
  byId("graph-inspector-toggle")?.addEventListener("click", () => {
    setModalInspectorOpen(!state.modalInspectorOpen);
  });
  byId("graph-inspector-close")?.addEventListener("click", () => {
    setModalInspectorOpen(false);
  });

  const modal = byId("graph-modal");
  if (modal) {
    let backdropPointerDown = false;
    modal.addEventListener("pointerdown", (event) => {
      backdropPointerDown = event.target === modal;
    });
    modal.addEventListener("click", (event) => {
      if (backdropPointerDown && event.target === modal) {
        closeGraphModal();
      }
      backdropPointerDown = false;
    });
    modal.addEventListener("close", () => {
      backdropPointerDown = false;
      restoreGraphFromModal();
    });
  }

  const canvas = byId("graph-canvas");
  if (!canvas) return;

  const activePointers = new Map();
  let drag = null;
  let pinch = null;

  const readPinch = () => {
    const pts = [...activePointers.values()];
    if (pts.length < 2) return null;
    const rect = canvas.getBoundingClientRect();
    const dx = pts[1].x - pts[0].x;
    const dy = pts[1].y - pts[0].y;
    return {
      distance: Math.hypot(dx, dy),
      midpointX: (pts[0].x + pts[1].x) / 2 - rect.left,
      midpointY: (pts[0].y + pts[1].y) / 2 - rect.top,
    };
  };

  canvas.addEventListener("pointerdown", (event) => {
    if (!state.graphView.viewportEl) return;
    if (event.pointerType === "mouse" && event.button !== 0) return;
    activePointers.set(event.pointerId, { x: event.clientX, y: event.clientY });
    if (activePointers.size === 1) {
      drag = {
        pointerId: event.pointerId,
        startX: event.clientX,
        startY: event.clientY,
        startTx: state.graphView.tx,
        startTy: state.graphView.ty,
        moved: false,
      };
      pinch = null;
    } else if (activePointers.size === 2) {
      drag = null;
      canvas.classList.remove("is-panning");
      const geom = readPinch();
      if (geom && geom.distance > 0) {
        pinch = {
          ...geom,
          startScale: state.graphView.scale,
          startTx: state.graphView.tx,
          startTy: state.graphView.ty,
        };
      }
    }
  });

  window.addEventListener("pointermove", (event) => {
    if (!activePointers.has(event.pointerId)) return;
    activePointers.set(event.pointerId, { x: event.clientX, y: event.clientY });
    if (activePointers.size === 2 && pinch) {
      const geom = readPinch();
      if (geom && pinch.distance > 0) {
        const nextScale = clampZoom(pinch.startScale * (geom.distance / pinch.distance));
        const ratio = nextScale / pinch.startScale;
        state.graphView.scale = nextScale;
        state.graphView.tx = geom.midpointX - (pinch.midpointX - pinch.startTx) * ratio;
        state.graphView.ty = geom.midpointY - (pinch.midpointY - pinch.startTy) * ratio;
        state.graphView.isFitted = false;
        applyGraphTransform();
      }
      return;
    }
    if (!drag || drag.pointerId !== event.pointerId) return;
    const dx = event.clientX - drag.startX;
    const dy = event.clientY - drag.startY;
    if (!drag.moved && Math.hypot(dx, dy) > 4) {
      drag.moved = true;
      canvas.classList.add("is-panning");
      try {
        canvas.setPointerCapture(event.pointerId);
      } catch {
        // Synthetic events may not have an active pointer to capture.
      }
    }
    if (drag.moved) {
      state.graphView.tx = drag.startTx + dx;
      state.graphView.ty = drag.startTy + dy;
      state.graphView.isFitted = false;
      applyGraphTransform();
    }
  });

  const endPointer = (event) => {
    if (!activePointers.has(event.pointerId)) return;
    activePointers.delete(event.pointerId);
    if (drag && drag.pointerId === event.pointerId) {
      if (drag.moved) {
        suppressNextNodeClick = true;
        setTimeout(() => { suppressNextNodeClick = false; }, 0);
        canvas.classList.remove("is-panning");
        try {
          if (canvas.hasPointerCapture?.(event.pointerId)) {
            canvas.releasePointerCapture(event.pointerId);
          }
        } catch {
          // ignore
        }
      }
      drag = null;
    }
    if (activePointers.size < 2) {
      pinch = null;
    }
  };
  window.addEventListener("pointerup", endPointer);
  window.addEventListener("pointercancel", endPointer);

  canvas.addEventListener("wheel", (event) => {
    if (!state.graphView.viewportEl) return;
    event.preventDefault();
    let dy = event.deltaY;
    if (event.deltaMode === 1) dy *= 16;
    else if (event.deltaMode === 2) dy *= 240;
    const sensitivity = event.ctrlKey ? 0.008 : 0.0018;
    const clampedDy = Math.max(-240, Math.min(240, dy));
    const factor = Math.exp(-clampedDy * sensitivity);
    const rect = canvas.getBoundingClientRect();
    zoomGraphBy(factor, { x: event.clientX - rect.left, y: event.clientY - rect.top });
  }, { passive: false });

  canvas.addEventListener("dblclick", (event) => {
    if (!state.graphView.viewportEl) return;
    if (event.target.closest?.(".node-group")) return;
    const rect = canvas.getBoundingClientRect();
    zoomGraphBy(1.45, { x: event.clientX - rect.left, y: event.clientY - rect.top });
  });

  const handleGraphKeydown = (event) => {
    if (!state.graphView.viewportEl) return;
    const tag = event.target?.tagName?.toLowerCase();
    if (tag === "input" || tag === "textarea" || tag === "select") return;
    if (event.key === "+" || event.key === "=") {
      event.preventDefault();
      zoomGraphBy(GRAPH_ZOOM_STEP);
    } else if (event.key === "-" || event.key === "_") {
      event.preventDefault();
      zoomGraphBy(1 / GRAPH_ZOOM_STEP);
    } else if (event.key === "0") {
      event.preventDefault();
      fitGraphToView();
    } else if (event.key === "1") {
      event.preventDefault();
      resetGraphZoom();
    } else if (event.target === canvas) {
      const step = 64;
      if (event.key === "ArrowLeft") { event.preventDefault(); panGraphBy(step, 0); }
      else if (event.key === "ArrowRight") { event.preventDefault(); panGraphBy(-step, 0); }
      else if (event.key === "ArrowUp") { event.preventDefault(); panGraphBy(0, step); }
      else if (event.key === "ArrowDown") { event.preventDefault(); panGraphBy(0, -step); }
    }
  };
  const graphContent = byId("graph-content");
  graphContent?.addEventListener("keydown", handleGraphKeydown);

  if (typeof ResizeObserver !== "undefined") {
    const observer = new ResizeObserver((entries) => {
      const entry = entries[0];
      if (!entry || !state.graphView.viewportEl) return;
      const newW = entry.contentRect.width;
      const newH = entry.contentRect.height;
      if (!(newW > 0 && newH > 0)) return;
      const prevW = state.graphView.viewportWidth;
      const prevH = state.graphView.viewportHeight;
      if (Math.abs(newW - prevW) <= 1 && Math.abs(newH - prevH) <= 1) return;
      if (state.graphView.isFitted) {
        fitGraphToView();
      } else if (prevW > 0 && prevH > 0) {
        state.graphView.tx += (newW - prevW) / 2;
        state.graphView.ty += (newH - prevH) / 2;
        state.graphView.viewportWidth = newW;
        state.graphView.viewportHeight = newH;
        applyGraphTransform();
      } else {
        fitGraphToView();
      }
    });
    observer.observe(canvas);
  }
}

function bindControlsOnce() {
  if (state.controlsBound) return;
  state.controlsBound = true;

  bindGraphInteractions();
  bindBundleDropInteractions();

  byId("graph-select")?.addEventListener("change", (event) => {
    state.graphTrail = [];
    state.activeGraph = state.graphs[Number(event.target.value)];
    renderGraphBreadcrumbs();
    renderSummary();
    renderGraph();
  });

  byId("event-filters")?.addEventListener("click", (event) => {
    const button = event.target.closest("button[data-filter]");
    if (!button) return;
    state.filter = button.dataset.filter;
    for (const sibling of byId("event-filters").querySelectorAll("button")) {
      const active = sibling === button;
      sibling.classList.toggle("active", active);
      sibling.setAttribute("aria-pressed", String(active));
    }
    renderTimeline();
  });

  byId("run-select")?.addEventListener("change", (event) => {
    selectRun(event.target.value);
  });

  byId("refresh-btn")?.addEventListener("click", () => load());

  const loadTypedPath = () => {
    const val = byId("source-path-input")?.value.trim();
    if (!val) {
      setSourceFeedback("Enter a directory or SQLite database path first.", true);
      return;
    }
    switchSource({ mode: "directory", path: val });
  };

  byId("load-path-btn")?.addEventListener("click", loadTypedPath);
  byId("source-path-input")?.addEventListener("keydown", (event) => {
    if (event.key === "Enter") {
      event.preventDefault();
      loadTypedPath();
    }
  });

  byId("load-demo-btn")?.addEventListener("click", () => switchSource({ mode: "demo" }));

  byId("browse-dir-btn")?.addEventListener("click", async () => {
    const modal = byId("dir-modal");
    if (!modal) return;
    if (!modal.open) modal.showModal();
    const startPath = byId("source-path-input")?.value.trim() || state.info?.source_path || "";
    await browseDirectory(startPath);
  });

  byId("dir-modal-close")?.addEventListener("click", () => byId("dir-modal")?.close());
  byId("browse-up-btn")?.addEventListener("click", () => {
    if (state.browseParent) browseDirectory(state.browseParent);
  });
  byId("browse-go-btn")?.addEventListener("click", () => {
    browseDirectory(byId("browse-path-input")?.value.trim() || "");
  });
  byId("browse-path-input")?.addEventListener("keydown", (event) => {
    if (event.key === "Enter") {
      event.preventDefault();
      browseDirectory(event.target.value.trim());
    }
  });
  byId("browse-select-current")?.addEventListener("click", () => {
    if (state.browseCurrent) switchSource({ mode: "directory", path: state.browseCurrent });
  });
}

async function load() {
  bindControlsOnce();
  byId("error-panel").hidden = true;
  try {
    const info = await fetchEndpoint("info", true);
    state.info = info;
    renderSourceControls(info);

    const hasRuns = !info || !Array.isArray(info.runs) || info.runs.length > 0;
    const manifest = await fetchEndpoint("manifest");
    if (!hasRuns) {
      validateManifest(manifest);
      state.manifest = manifest;
      state.events = [];
      state.run = null;
      state.approvals = [];
      state.operations = [];
      state.toolOutcomes = [];
      state.failureExample = null;
      state.graphTrail = [];
      state.expandedEvents = new Set();
      state.graphs = manifestGraphs(manifest);
      state.activeGraph = chooseInitialGraph();
      populateGraphSelect();
      renderGraphBreadcrumbs();
      renderSummary();
      renderGraph();
      renderGovernancePanel();
      renderTimeline();
      return;
    }

    const [events, run, approvals, operations, toolOutcomes, failureExample] = await Promise.all([
      fetchEndpoint("events"),
      fetchEndpoint("run-projection"),
      fetchEndpoint("approvals", true),
      fetchEndpoint("operations", true),
      fetchEndpoint("tool-outcomes", true),
      fetchEndpoint("failure", true),
    ]);
    validateFixtures(manifest, events, run, failureExample);
    state.manifest = manifest;
    state.events = events;
    state.run = run;
    state.approvals = Array.isArray(approvals) ? approvals : [];
    state.operations = Array.isArray(operations) ? operations : [];
    state.toolOutcomes = Array.isArray(toolOutcomes) ? toolOutcomes : [];
    state.failureExample = failureExample;
    state.graphTrail = [];
    state.expandedEvents = new Set();
    state.graphs = manifestGraphs(manifest);
    state.activeGraph = chooseInitialGraph();
    populateGraphSelect();
    renderGraphBreadcrumbs();
    renderSummary();
    renderGraph();
    renderGovernancePanel();
    renderTimeline();
  } catch (error) {
    byId("error-panel").hidden = false;
    const safeMessage = error instanceof Error && /^(Fixture validation failed|Fixture load failed):/.test(error.message)
      ? error.message
      : "The source could not be rendered safely.";
    byId("error-message").textContent = safeMessage;
    byId("run-status").textContent = "Source error";
    byId("run-status").className = "status-badge status-failed";
    state.graphView.viewportEl = null;
    setGraphControlsEnabled(false);
    byId("graph-canvas").innerHTML = '<p class="loading-copy">No graph data is available.</p>';
  }
}

if (!globalThis.WAYFOUNDRY_TEST) load();
