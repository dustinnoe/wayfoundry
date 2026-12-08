"""Executable specification checks for unified explicit graphs, not a Go runtime/compiler.

All three graph categories (orchestrator, task, context) share one explicit model:
nodes, edges, deterministic routers, isolated parallel/collection regions, and bounded loops.
"""
from __future__ import annotations

from collections import defaultdict
from typing import Any


def _cyclic(adjacency: dict[str, list[str]], removed: set[str]) -> bool:
    visiting, visited = set(), set()

    def visit(node: str) -> bool:
        if node in removed or node in visited:
            return False
        if node in visiting:
            return True
        visiting.add(node)
        if any(visit(child) for child in adjacency.get(node, [])):
            return True
        visiting.remove(node)
        visited.add(node)
        return False

    return any(visit(node) for node in adjacency)


def validate_graph(graph: dict[str, Any]) -> list[str]:
    errors: list[str] = []
    gid = graph["graph_id"]
    nodes = {n["node_id"]: n for n in graph["nodes"]}
    if len(nodes) != len(graph["nodes"]):
        errors.append("duplicate node identity")
    if "topology" in graph:
        errors.append("legacy recursive topology is forbidden")
    if "decider" in graph or "reducers" in graph:
        errors.append("separate decider/reducers control plane is retired; use Router and optional subgraph reducer")
    if graph["entry_node"] not in nodes:
        errors.append("entry is not a declared work node")

    initializers = [nid for nid, node in nodes.items() if node["kind"] == "init"]
    init = graph.get("initialization", {"mode": "generated"})
    expected_initializers = [init.get("node")] if init.get("mode") == "explicit" else []
    if initializers != expected_initializers:
        errors.append("initialization must have exactly its declared explicit node or no generated work node")

    terminals = set(graph["terminal_nodes"])
    if not terminals or not terminals <= set(nodes):
        errors.append("terminal is not a declared work node")
    if terminals != {nid for nid, n in nodes.items() if n["kind"] == "finish"}:
        errors.append("terminal nodes must exactly identify Finish declarations")

    if graph["category"] == "orchestrator":
        if graph.get("declared_tools"):
            errors.append("orchestrator cannot bind domain tools")
        if any(n["kind"] == "tool" for n in nodes.values()):
            errors.append("orchestrator cannot contain tool-effect nodes")
    if graph["category"] == "context":
        if any(n.get("uses_graph", "").split("/")[1:2] in (["task"], ["orchestrator"]) for n in nodes.values()):
            errors.append("context graph cannot call task or orchestrator children")

    for nid, node in nodes.items():
        if node.get("reducer") and node["kind"] != "subgraph":
            errors.append("reducer attachment belongs only to subgraph call nodes")
        if node["kind"] == "model":
            if node.get("uses_model") not in graph.get("declared_models", []):
                errors.append("undeclared model profile")
            if not all(node.get(k) for k in ("prompt_source", "model_view_schema", "model_response_schema")):
                errors.append("model node requires prompt and typed contracts")

    edges = graph["edges"]
    edge_ids: set[str] = set()
    outgoing: dict[str, list[dict[str, Any]]] = defaultdict(list)
    adjacency: dict[str, list[str]] = defaultdict(list)
    for edge in edges:
        src, dst = edge["from"], edge["to"]
        if edge["edge_id"] in edge_ids:
            errors.append("duplicate edge identity")
        edge_ids.add(edge["edge_id"])
        if src not in nodes or dst not in nodes:
            errors.append("edge endpoint is undeclared")
        if src in terminals:
            errors.append("terminal node has an outgoing edge")
        if "ingress" in edge:
            errors.append("ingress metadata is retired in unified routing")
        outgoing[src].append(edge)
        adjacency[src].append(dst)
        adjacency.setdefault(dst, [])

    forks = {g["fork_node"]: g for g in graph.get("parallel_groups", [])}
    for nid, node in nodes.items():
        continuations = outgoing[nid]
        if nid not in terminals and not continuations:
            errors.append("nonterminal work has no continuation")
        success = [e for e in continuations if e["on"] == "succeeded"]
        if len(success) > 1 and nid not in forks:
            errors.append("implicit fan-out is forbidden")
        if node["kind"] == "router":
            if sum(e["on"] == "default" for e in continuations) != 1:
                errors.append("router requires exactly one default")
            routes = [e.get("route_key") for e in continuations if e["on"] == "route"]
            if len(routes) != len(set(routes)):
                errors.append("duplicate route key")
            if any(e["on"] not in {"route", "default"} for e in continuations):
                errors.append("routers use only labeled or default exits")
        elif any(e["on"] in {"route", "default"} for e in continuations):
            errors.append("labeled routing requires a declared router")
        for outcome in {e["on"] for e in continuations} - {"route", "succeeded"}:
            if sum(e["on"] == outcome for e in continuations) > 1:
                errors.append("ambiguous outgoing outcome edges")

    for group in graph.get("parallel_groups", []):
        fork, join = group["fork_node"], group["join_node"]
        branches = group["branch_entry_nodes"]
        declared_order = [nid for nid in nodes if nid in branches]
        if branches != declared_order:
            errors.append("parallel branches must preserve node declaration order")
        if fork not in nodes or join not in nodes or not set(branches) <= set(nodes):
            errors.append("parallel group references unknown nodes")
        if set(branches) != {e["to"] for e in outgoing[fork] if e["on"] == "succeeded"}:
            errors.append("parallel fork edges disagree with declared branches")
        if nodes.get(join, {}).get("kind") != "join":
            errors.append("parallel group join must be a join node")
        for branch in branches:
            seen, pending = set(), [branch]
            while pending:
                current = pending.pop()
                if current == join or current in seen:
                    continue
                seen.add(current)
                if current in set(branches) - {branch}:
                    errors.append("parallel branch crosses another isolated branch")
                if current in terminals or not adjacency.get(current):
                    errors.append("parallel branch escapes its required join")
                pending.extend(adjacency.get(current, []))

    collection_ids = set()
    for region in graph.get("collections", []):
        if region["collection_id"] in collection_ids:
            errors.append("duplicate collection identity")
        collection_ids.add(region["collection_id"])
        selector, item, join = region["selector"], region["item"], region["join"]
        if not {selector, item, join} <= set(nodes) or nodes.get(join, {}).get("kind") != "join":
            errors.append("collection must declare selector, item and join work")
        if not 1 <= region["max_items"] <= 256:
            errors.append("collection requires a finite item bound")
        if not any(e["from"] == selector and e["to"] == item and e["on"] == "succeeded" for e in edges) or not any(
            e["from"] == item and e["to"] == join for e in edges
        ):
            errors.append("collection edges disagree with its declared region")
        if not any(e["from"] == selector and e["to"] == join and e["on"] == "empty" for e in edges):
            errors.append("empty collection must have an explicit edge to its join")

    headers: set[str] = set()
    loop_ids: set[str] = set()
    for loop in graph.get("loops", []):
        if loop["header"] not in nodes or not 1 <= loop["max_visits"] <= 256:
            errors.append("invalid bounded loop header or maximum")
        if loop["loop_id"] in loop_ids or loop["header"] in headers:
            errors.append("duplicate loop identity or header")
        loop_ids.add(loop["loop_id"])
        headers.add(loop["header"])
    if _cyclic(adjacency, headers):
        errors.append("cycle bypasses all declared loop bounds")

    reached, pending = set(), [graph["entry_node"]]
    while pending:
        current = pending.pop()
        if current in reached:
            continue
        reached.add(current)
        pending.extend(adjacency.get(current, []))
    if not set(nodes) <= reached:
        errors.append("unreachable work node")
    return [f"{gid}: {error}" for error in errors]


def validate_parallel_effects(manifest: dict[str, Any]) -> list[str]:
    """Static effect declarations only; runtime disjoint-scope proof is separate."""
    tools = {tool["tool_id"]: set(tool["effects"]) for tool in manifest["tools"]}
    graphs = {graph["graph_id"]: graph for graph in manifest["graphs"]}
    effects = {
        gid: set().union(*(tools.get(tid, set()) for tid in graph["declared_tools"]))
        for gid, graph in graphs.items()
    }
    for _ in graphs:
        for gid, graph in graphs.items():
            for child in graph["declared_graphs"]:
                effects[gid].update(effects.get(child, set()))
    errors = []
    for gid, graph in graphs.items():
        nodes = {node["node_id"]: node for node in graph["nodes"]}
        for region in graph.get("parallel_groups", []) + graph.get("collections", []):
            join = region.get("join_node", region.get("join"))
            pending = list(region.get("branch_entry_nodes", [region.get("item")]))
            seen, region_effects = set(), set()
            while pending:
                nid = pending.pop()
                if nid in seen or nid == join:
                    continue
                seen.add(nid)
                node = nodes.get(nid, {})
                region_effects.update(tools.get(node.get("uses_tool"), set()))
                region_effects.update(effects.get(node.get("uses_graph"), set()))
                pending.extend(edge["to"] for edge in graph["edges"] if edge["from"] == nid)
            if region_effects & {"write", "communicate", "destroy"} and region["effect_mode"] != "declared_independent":
                errors.append(gid + ": effectful parallel work requires IndependentEffects")
    return errors
