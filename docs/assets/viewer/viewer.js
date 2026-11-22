"use strict";

const fixtureRoot = new URL("../../examples/issue-triage/fixtures/", window.location.href);

const state = {
  manifest: null,
  events: [],
  run: null,
  failureExample: null,
  graphs: [],
  activeGraph: null,
  filter: "all",
};

const FIXTURE_VERSION = "0.1.0-draft";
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
    if (!allowed.has(key)) invalid(`${path}.${key}`, "is not part of the 0.1.0-draft fixture contract");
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
  const rootKeys = [
    "schema_version", "runtime_spec_version", "core_spec_version", "core_source_commit",
    "application_id", "definition_digest", "source_digest", "prompt_digest",
    "configuration_digest", "build_id", "graphs", "tools", "contracts", "requirement_refs",
  ];
  requireKeys(manifest, rootKeys, "manifest");
  allowOnlyKeys(manifest, rootKeys, "manifest");
  requireVersion(manifest.schema_version, "manifest.schema_version");
  requireVersion(manifest.runtime_spec_version, "manifest.runtime_spec_version");
  if (manifest.core_spec_version !== CORE_VERSION) invalid("manifest.core_spec_version", `must equal ${CORE_VERSION}`);
  if (manifest.core_source_commit !== CORE_COMMIT) invalid("manifest.core_source_commit", "does not match the pinned core commit");
  for (const key of ["application_id", "definition_digest", "source_digest", "prompt_digest", "configuration_digest", "build_id"]) {
    requireString(manifest[key], `manifest.${key}`);
  }
  const graphs = requireArray(manifest.graphs, "manifest.graphs", true);
  const tools = requireArray(manifest.tools, "manifest.tools");
  requireArray(manifest.contracts, "manifest.contracts", true);
  requireStringArray(manifest.requirement_refs, "manifest.requirement_refs", true);

  const toolIds = new Set();
  for (const [index, tool] of tools.entries()) {
    const path = `manifest.tools[${index}]`;
    requireObject(tool, path);
    const keys = [
      "tool_id", "tool_definition_digest", "major_version", "public_contract", "description", "source",
      "input_schema", "output_schema", "effects", "resource_scopes", "approval_required", "retry_policy",
    ];
    requireKeys(tool, keys, path);
    allowOnlyKeys(tool, keys, path);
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
    const keys = [
      "graph_id", "category", "major_version", "description", "source", "input_schema", "state_schema",
      "output_schema", "entry_node", "terminal_nodes", "topology", "nodes", "edges", "parallel_groups",
      "declared_graphs", "declared_tools", "declared_models", "limits", "recovery", "public_contract",
    ];
    requireKeys(graph, keys, path);
    allowOnlyKeys(graph, keys, path);
    requireString(graph.graph_id, `${path}.graph_id`);
    if (graphIds.has(graph.graph_id)) invalid(`${path}.graph_id`, "must be unique");
    graphIds.add(graph.graph_id);
    if (!["orchestrator", "task", "context"].includes(graph.category)) invalid(`${path}.category`, "must be orchestrator, task, or context");
    requireString(graph.description, `${path}.description`);
    validateSource(graph.source, `${path}.source`);
    requireObject(graph.topology, `${path}.topology`);
    requireArray(graph.parallel_groups, `${path}.parallel_groups`);
    requireStringArray(graph.declared_graphs, `${path}.declared_graphs`);
    requireStringArray(graph.declared_tools, `${path}.declared_tools`);
    requireStringArray(graph.declared_models, `${path}.declared_models`);

    const localNodeIds = new Set();
    const nodes = requireArray(graph.nodes, `${path}.nodes`, true);
    for (const [nodeIndex, node] of nodes.entries()) {
      const nodePath = `${path}.nodes[${nodeIndex}]`;
      requireObject(node, nodePath);
      const required = ["node_id", "kind", "description", "source"];
      const allowed = [...required, "uses_graph", "uses_tool", "uses_model", "prompt_source", "model_view_schema", "model_response_schema"];
      requireKeys(node, required, nodePath);
      allowOnlyKeys(node, allowed, nodePath);
      requireString(node.node_id, `${nodePath}.node_id`);
      if (!node.node_id.startsWith(`${graph.graph_id}#`)) invalid(`${nodePath}.node_id`, "must belong to its containing graph");
      if (nodeIds.has(node.node_id)) invalid(`${nodePath}.node_id`, "must be globally unique");
      nodeIds.add(node.node_id);
      localNodeIds.add(node.node_id);
      nodeToGraph.set(node.node_id, graph.graph_id);
      if (!["deterministic", "model", "subgraph", "tool", "artifact", "router", "join", "approval"].includes(node.kind)) {
        invalid(`${nodePath}.kind`, "is not a recognized node kind");
      }
      requireString(node.description, `${nodePath}.description`);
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
    if (!EVENT_TYPES.has(event.type)) invalid(`${path}.type`, "is not a 0.1.0-draft event type");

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
    if (event.execution.tool_id !== undefined) requireReference(event.execution.tool_id, manifestIndex.toolIds, `${path}.execution.tool_id`);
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
  const rootKeys = [
    "schema_version", "projection_id", "workflow_id", "run_id", "definition_digest", "build_id", "status",
    "observed_through_sequence", "created_at", "started_at", "completed_at", "attempts", "current",
    "graph_instances", "node_visits", "edge_traversals", "tool_outcome_ids", "approval_ids", "artifact_refs",
    "last_checkpoint_id", "terminal", "history_complete", "observation_gaps",
  ];
  requireKeys(run, rootKeys, "run projection");
  allowOnlyKeys(run, rootKeys, "run projection");
  requireVersion(run.schema_version, "run projection.schema_version");
  for (const key of ["projection_id", "workflow_id", "run_id", "definition_digest", "build_id", "status"]) {
    requireString(run[key], `run projection.${key}`);
  }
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
    const keys = ["graph_instance_id", "graph_id", "parent_graph_instance_id", "status", "started_at", "completed_at"];
    requireKeys(instance, keys, path);
    allowOnlyKeys(instance, keys, path);
    requireString(instance.graph_instance_id, `${path}.graph_instance_id`);
    if (graphInstanceById.has(instance.graph_instance_id)) invalid(`${path}.graph_instance_id`, "must be unique");
    requireReference(instance.graph_id, manifestIndex.graphIds, `${path}.graph_id`);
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
    const keys = ["node_attempt_id", "graph_instance_id", "node_id", "attempt", "status", "started_at", "completed_at"];
    requireKeys(visit, keys, path);
    allowOnlyKeys(visit, keys, path);
    requireString(visit.node_attempt_id, `${path}.node_attempt_id`);
    if (nodeAttemptIds.has(visit.node_attempt_id)) invalid(`${path}.node_attempt_id`, "must be unique");
    nodeAttemptIds.add(visit.node_attempt_id);
    requireString(visit.graph_instance_id, `${path}.graph_instance_id`);
    const instance = graphInstanceById.get(visit.graph_instance_id);
    if (!instance) invalid(`${path}.graph_instance_id`, "must reference a graph instance");
    requireReference(visit.node_id, manifestIndex.nodeIds, `${path}.node_id`);
    if (manifestIndex.nodeToGraph.get(visit.node_id) !== instance.graph_id) invalid(`${path}.node_id`, "must belong to the referenced graph instance");
    requireInteger(visit.attempt, `${path}.attempt`, 1);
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
      record = { first: event, last: event, attemptId: undefined };
      attemptEvents.set(number, record);
    } else {
      record.last = event;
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
    if (projected.started_at !== recorded.first.occurred_at) invalid(`${path}.started_at`, "must match the attempt's first event");
    const isLast = index === attemptNumbers.length - 1;
    const expectedResult = isLast ? run.status : "suspended";
    if (projected.result !== expectedResult) invalid(`${path}.result`, "must match the journal-derived attempt result");
    const expectedEnd = !isLast || terminalStatuses.has(run.status) ? recorded.last.occurred_at : null;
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
    const expectedStatus = record.completed?.data.status ?? "running";
    if (instance.status !== expectedStatus) invalid(`${path}.status`, "must match the latest graph lifecycle event");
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
    if (visit.attempt !== attemptOrdinal) invalid(`${path}.attempt`, "must match the node attempt count in journal order");
    if (visit.started_at !== record.started.occurred_at) invalid(`${path}.started_at`, "must match node.started");
    const expectedStatus = record.completed?.data.status ?? "running";
    if (visit.status !== expectedStatus) invalid(`${path}.status`, "must match the latest node lifecycle event");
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
  if (!FAILURE_KINDS.has(failure.kind)) invalid(`${path}.kind`, "is not a 0.1.0-draft failure kind");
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
  validateFailure(failure);
}

async function fetchFixture(name) {
  const url = new URL(name, fixtureRoot);
  let response;
  try {
    response = await fetch(url);
  } catch {
    throw new Error(`Fixture load failed: ${name} could not be read from the local documentation site.`);
  }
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
    name: graph.description,
    category: graph.category,
    topology: graph.topology,
    nodes: graph.nodes,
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

function runStatus() { return state.run.status; }

function currentNodeIds() {
  return state.run.current.active_node_ids;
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
  const projections = nodeProjectionMap(state.run);
  const visited = [...projections.values()].filter((value) => value.status !== "pending").length;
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
  const projected = state.run.edge_traversals;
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
  const ids = new Set(nodes.map(nodeId));
  const incoming = new Map([...ids].map((id) => [id, []]));
  for (const edge of edges) {
    if (ids.has(edgeFrom(edge)) && ids.has(edgeTo(edge))) incoming.get(edgeTo(edge)).push(edgeFrom(edge));
  }
  const levels = new Map();
  for (const node of nodes) {
    const id = nodeId(node);
    if (!incoming.get(id).length) levels.set(id, 0);
  }
  for (let pass = 0; pass < nodes.length; pass += 1) {
    for (const node of nodes) {
      const id = nodeId(node);
      const parents = incoming.get(id);
      if (!parents.length) continue;
      const parentLevels = parents.map((parent) => levels.get(parent)).filter((level) => level !== undefined);
      if (parentLevels.length) levels.set(id, Math.max(...parentLevels) + 1);
    }
  }
  for (const [index, node] of nodes.entries()) {
    if (!levels.has(nodeId(node))) levels.set(nodeId(node), index);
  }
  return levels;
}

function renderGraph() {
  const container = byId("graph-canvas");
  container.replaceChildren();
  if (!state.activeGraph?.nodes.length) {
    container.innerHTML = '<p class="loading-copy">This graph has no declared nodes.</p>';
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
  const width = Math.max(720, columns.size * 230 + 100);
  const height = Math.max(390, maxRows * 125 + 90);
  const nodeWidth = 168;
  const nodeHeight = 64;
  const positions = new Map();
  for (const [level, column] of [...columns.entries()].sort((a, b) => a[0] - b[0])) {
    const available = height - 80;
    const gap = available / (column.length + 1);
    column.forEach((node, row) => positions.set(nodeId(node), {
      x: 60 + level * 230,
      y: 40 + gap * (row + 1) - nodeHeight / 2,
    }));
  }

  const svgNS = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(svgNS, "svg");
  svg.setAttribute("viewBox", `0 0 ${width} ${height}`);
  svg.setAttribute("width", width);
  svg.setAttribute("height", height);
  svg.setAttribute("aria-labelledby", "graph-svg-title");
  const title = document.createElementNS(svgNS, "title");
  title.setAttribute("id", "graph-svg-title");
  title.textContent = `${state.activeGraph.name} topology with recorded node statuses`;
  svg.append(title);

  const defs = document.createElementNS(svgNS, "defs");
  defs.innerHTML = '<marker id="edge-arrow" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto"><path d="M0,0 L8,4 L0,8 z" fill="#9eb2c0"></path></marker>';
  svg.append(defs);

  const projections = nodeProjectionMap(state.run);
  const traversalStats = edgeTraversalStats();
  for (const edge of edges) {
    const start = positions.get(edgeFrom(edge));
    const end = positions.get(edgeTo(edge));
    if (!start || !end) continue;
    const path = document.createElementNS(svgNS, "path");
    const x1 = start.x + nodeWidth;
    const y1 = start.y + nodeHeight / 2;
    const x2 = end.x;
    const y2 = end.y + nodeHeight / 2;
    const curve = Math.max(35, (x2 - x1) / 2);
    path.setAttribute("d", `M ${x1} ${y1} C ${x1 + curve} ${y1}, ${x2 - curve} ${y2}, ${x2} ${y2}`);
    const edgeId = edge.edge_id;
    const traversed = traversalStats.get(edgeId);
    path.setAttribute("class", `graph-edge ${traversed ? "visited" : ""}`);
    path.setAttribute("marker-end", "url(#edge-arrow)");
    svg.append(path);
    const condition = edge.on;
    const branchLabel = condition === "route"
      ? edge.route_key
      : ["default", "approved"].includes(condition)
        ? condition
        : edge.label;
    const traversalLabel = traversed
      ? `×${traversed.count} · #${traversed.first}${traversed.last === traversed.first ? "" : `–#${traversed.last}`}`
      : null;
    const edgeLabel = [branchLabel, traversalLabel].filter(Boolean).join(" · ");
    if (edgeLabel) {
      const label = document.createElementNS(svgNS, "text");
      label.setAttribute("x", String((x1 + x2) / 2));
      label.setAttribute("y", String((y1 + y2) / 2 - 7));
      label.setAttribute("class", "edge-label");
      label.textContent = edgeLabel;
      svg.append(label);
    }
  }

  for (const node of nodes) {
    const id = nodeId(node);
    const position = positions.get(id);
    const status = inferNodeStatus(id, projections, state.events);
    const group = document.createElementNS(svgNS, "g");
    group.setAttribute("class", `node-group status-${status}`);
    group.setAttribute("transform", `translate(${position.x} ${position.y})`);
    group.setAttribute("tabindex", "0");
    group.setAttribute("role", "button");
    group.setAttribute("aria-label", `${node.description}, ${labelize(status)}`);
    const box = document.createElementNS(svgNS, "rect");
    box.setAttribute("class", "node-box");
    box.setAttribute("width", nodeWidth);
    box.setAttribute("height", nodeHeight);
    const nodeTitle = document.createElementNS(svgNS, "text");
    nodeTitle.setAttribute("x", "12");
    nodeTitle.setAttribute("y", "27");
    nodeTitle.setAttribute("class", "node-title");
    nodeTitle.textContent = node.description.slice(0, 22);
    const meta = document.createElementNS(svgNS, "text");
    meta.setAttribute("x", "12");
    meta.setAttribute("y", "47");
    meta.setAttribute("class", "node-meta");
    const effectLabel = nodeEffects(node).map(labelize).join("+");
    meta.textContent = `${labelize(node.kind)}${effectLabel ? `/${effectLabel}` : ""} · ${labelize(status)}`;
    group.append(box, nodeTitle, meta);
    const select = () => renderNodeDetail(node, status, projections.get(id));
    group.addEventListener("click", select);
    group.addEventListener("keydown", (event) => {
      if (event.key === "Enter" || event.key === " ") { event.preventDefault(); select(); }
    });
    svg.append(group);
  }
  container.append(svg);

  const current = nodes.find((node) => ["running", "waiting_approval", "failed", "outcome_unknown"].includes(inferNodeStatus(nodeId(node), projections, state.events))) || nodes[0];
  renderNodeDetail(current, inferNodeStatus(nodeId(current), projections, state.events), projections.get(nodeId(current)));
}

function renderNodeDetail(node, status, projection) {
  const id = nodeId(node);
  byId("detail-title").textContent = node.description;
  const sourceText = `${node.source.path}:${node.source.start_line}`;
  const dependency = node.uses_graph ?? node.uses_tool ?? node.uses_model;
  const effects = nodeEffects(node);
  byId("node-details").innerHTML = `
    <div><dt>Status</dt><dd>${escapeHtml(labelize(status))}</dd></div>
    <div><dt>Kind</dt><dd>${escapeHtml(labelize(node.kind))}</dd></div>
    <div><dt>Stable ID</dt><dd>${escapeHtml(id)}</dd></div>
    ${dependency ? `<div><dt>Uses</dt><dd>${escapeHtml(dependency)}</dd></div>` : ""}
    ${effects.length ? `<div><dt>Effects</dt><dd>${escapeHtml(effects.map(labelize).join(", "))}</dd></div>` : ""}
    <div><dt>Source</dt><dd>${escapeHtml(sourceText)}</dd></div>
  `;
  const attempts = projection?.attempt;
  byId("node-note").textContent = attempts
    ? `The recorded projection reports ${attempts} attempt${Number(attempts) === 1 ? "" : "s"} for this node.`
    : "This identity is shared by source metadata, the manifest, events, and the run projection.";
}

function escapeHtml(value) {
  return text(value).replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;").replaceAll('"', "&quot;");
}

function eventLabel(event) {
  return labelize(event.type.replaceAll(".", " "));
}

function renderTimeline() {
  const timeline = byId("timeline");
  timeline.replaceChildren();
  const visible = state.events.filter((event) => state.filter === "all" || eventFamily(event) === state.filter);
  for (const event of visible) {
    const item = document.createElement("li");
    item.className = "event";
    const sequence = event.sequence;
    const subject = event.subject.id;
    const timestamp = event.occurred_at;
    item.innerHTML = `
      <span class="event-sequence">#${escapeHtml(text(sequence, "?"))}</span>
      <span class="event-rail"><i class="event-dot"></i></span>
      <span class="event-body"><strong>${escapeHtml(eventLabel(event))}</strong><span>${escapeHtml(shortId(subject))}</span></span>
      <time class="event-time" datetime="${escapeHtml(text(timestamp, ""))}">${escapeHtml(formatTime(timestamp))}</time>
    `;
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
  select.addEventListener("change", () => {
    state.activeGraph = state.graphs[Number(select.value)];
    renderSummary();
    renderGraph();
  });
}

function chooseInitialGraph() {
  const current = new Set(currentNodeIds());
  const currentGraph = state.graphs.find((graph) => graph.nodes.some((node) => current.has(nodeId(node))));
  if (currentGraph) return currentGraph;
  const rootInstance = state.run.graph_instances.find((instance) => instance.parent_graph_instance_id === null);
  return state.graphs.find((graph) => graph.id === rootInstance.graph_id);
}

function bindFilters() {
  byId("event-filters").addEventListener("click", (event) => {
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
}

async function load() {
  try {
    const [manifest, events, run, failureExample] = await Promise.all([
      fetchFixture("manifest.json"),
      fetchFixture("events.json"),
      fetchFixture("run-projection.json"),
      fetchFixture("failure.json"),
    ]);
    validateFixtures(manifest, events, run, failureExample);
    state.manifest = manifest;
    state.events = events;
    state.run = run;
    state.failureExample = failureExample;
    state.graphs = manifestGraphs(manifest);
    state.activeGraph = chooseInitialGraph();
    populateGraphSelect();
    bindFilters();
    renderSummary();
    renderGraph();
    renderTimeline();
  } catch (error) {
    byId("error-panel").hidden = false;
    const safeMessage = error instanceof Error && /^(Fixture validation failed|Fixture load failed):/.test(error.message)
      ? error.message
      : "The fixture could not be rendered safely.";
    byId("error-message").textContent = safeMessage;
    byId("run-status").textContent = "Fixture error";
    byId("run-status").className = "status-badge status-failed";
    byId("graph-canvas").innerHTML = '<p class="loading-copy">No graph data is available.</p>';
  }
}

load();
