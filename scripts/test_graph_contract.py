"""Executable specification-fixture tests for unified explicit graphs, NOT runtime conformance tests."""
import json
import unittest
from copy import deepcopy
from pathlib import Path
from jsonschema import Draft202012Validator
from referencing import Registry, Resource
from graph_contract import validate_graph, validate_parallel_effects

ROOT = Path(__file__).resolve().parents[1]
EXAMPLES = ROOT / "docs/examples"


def load(path):
    return json.loads(path.read_text(encoding="utf-8"))


def make_loop_graph():
    """Minimal synthetic 3-node bounded-loop graph for static cycle tests."""
    gid = "acme/task/retry-sample/v1"
    src = {
        "path": "app/tasks/retry_sample/v1/graph.go",
        "start_line": 1,
        "start_column": 1,
        "end_line": 10,
        "end_column": 1,
        "digest": "sha256:" + "0" * 64,
    }
    return {
        "graph_id": gid,
        "category": "task",
        "major_version": 1,
        "description": "Synthetic bounded-loop graph for cycle validation.",
        "source": src,
        "input_schema": "acme/contract/task/retry-sample/input/v1",
        "state_schema": "acme/contract/task/retry-sample/state/v1",
        "output_schema": "acme/contract/task/retry-sample/output/v1",
        "entry_node": f"{gid}#attempt",
        "terminal_nodes": [f"{gid}#done"],
        "initialization": {"mode": "generated", "mappings": []},
        "nodes": [
            {"node_id": f"{gid}#attempt", "kind": "deterministic", "description": "Run attempt", "source": src},
            {"node_id": f"{gid}#check", "kind": "router", "description": "Check attempt", "source": src},
            {"node_id": f"{gid}#done", "kind": "finish", "description": "Finish", "source": src},
        ],
        "edges": [
            {"edge_id": f"{gid}#edge/attempt_to_check", "from": f"{gid}#attempt", "to": f"{gid}#check", "on": "succeeded"},
            {"edge_id": f"{gid}#edge/check_to_attempt", "from": f"{gid}#check", "to": f"{gid}#attempt", "on": "route", "route_key": "retry"},
            {"edge_id": f"{gid}#edge/check_to_done", "from": f"{gid}#check", "to": f"{gid}#done", "on": "default"},
        ],
        "parallel_groups": [],
        "collections": [],
        "loops": [{"loop_id": "retry", "header": f"{gid}#attempt", "max_visits": 5}],
        "declared_graphs": [],
        "declared_tools": [],
        "declared_models": [],
        "limits": {
            "wall_clock_ms": 900000,
            "transitions": 256,
            "model_calls": 32,
            "tool_calls": 64,
            "retries": 32,
            "concurrency": 4,
        },
        "recovery": {"checkpoint_policy": "node_boundaries", "resume_policy": "pinned_definition"},
        "public_contract": {
            "major_version": 1,
            "possible_outcomes": ["succeeded", "failed"],
            "outcome_behavior": {
                "succeeded": "The graph returned contract-valid Output through flow.Finish.",
                "failed": "The graph ended with a structured failure and did not report success.",
            },
        },
    }


class UnifiedExplicitGraphTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.manifest = load(EXAMPLES / "issue-triage/fixtures/manifest.json")
        cls.root = next(g for g in cls.manifest["graphs"] if g["category"] == "orchestrator")
        cls.context = next(g for g in cls.manifest["graphs"] if g["category"] == "context")
        cls.schemas = {p.name: load(p) for p in (ROOT / "docs/reference/schemas").glob("*.schema.json")}
        cls.registry = Registry().with_resources(
            (s["$id"], Resource.from_contents(s)) for s in cls.schemas.values()
        )

    def assertRejects(self, graph, fragment):
        self.assertTrue(any(fragment in e for e in validate_graph(graph)), validate_graph(graph))

    def test_all_categories_validate_under_unified_model(self):
        for graph in self.manifest["graphs"] + [make_loop_graph()]:
            with self.subTest(graph=graph["graph_id"]):
                self.assertEqual([], validate_graph(graph))
                schema = {"$ref": self.schemas["graph-manifest.schema.json"]["$id"] + "#/$defs/graph"}
                Draft202012Validator(schema, registry=self.registry).validate(graph)

    def test_missing_connectivity_is_not_inferred(self):
        graph = deepcopy(self.root)
        graph["edges"] = [e for e in graph["edges"] if not e["from"].endswith("#receive_issue")]
        self.assertRejects(graph, "unreachable")

    def test_orchestrator_uses_unified_router_and_rejects_missing_default(self):
        graph = deepcopy(self.root)
        graph["edges"] = [e for e in graph["edges"] if e["on"] != "default"]
        self.assertRejects(graph, "default")

    def test_orchestrator_cannot_bind_domain_tools(self):
        graph = deepcopy(self.root)
        graph["declared_tools"] = ["acme/tool/issues/create/v1"]
        self.assertRejects(graph, "domain tools")

    def test_unbounded_and_bypass_cycles_rejected(self):
        graph = make_loop_graph()
        graph["loops"] = []
        self.assertRejects(graph, "cycle bypasses")
        graph = make_loop_graph()
        graph["edges"].append({
            "edge_id": "acme/task/retry-sample/v1#edge/check_self",
            "from": "acme/task/retry-sample/v1#check",
            "to": "acme/task/retry-sample/v1#check",
            "on": "route",
            "route_key": "self",
        })
        self.assertRejects(graph, "cycle bypasses")

    def test_optional_reducer_may_be_omitted_on_subgraph(self):
        graph = deepcopy(self.root)
        for n in graph["nodes"]:
            n.pop("reducer", None)
        self.assertEqual([], validate_graph(graph))

    def test_parallel_effect_declaration_is_preserved(self):
        self.assertEqual([], validate_parallel_effects(self.manifest))
        manifest = deepcopy(self.manifest)
        next(t for t in manifest["tools"] if t["tool_id"].endswith("/search/code/v1"))["effects"] = ["write"]
        self.assertTrue(any("IndependentEffects" in e for e in validate_parallel_effects(manifest)))
        graph = next(g for g in manifest["graphs"] if g["parallel_groups"])
        graph["parallel_groups"][0]["effect_mode"] = "declared_independent"
        self.assertEqual([], validate_parallel_effects(manifest))

    def test_nonrouter_cannot_hide_conditional_edges(self):
        graph = deepcopy(self.root)
        edge = next(e for e in graph["edges"] if e["from"].endswith("#receive_issue"))
        edge.update(on="route", route_key="hidden")
        self.assertRejects(graph, "labeled routing requires")

    def test_model_node_requires_declared_profile_and_contracts(self):
        graph = deepcopy(self.context)
        model_node = next(n for n in graph["nodes"] if n["kind"] == "model")
        model_node["uses_model"] = "undeclared_profile"
        self.assertRejects(graph, "undeclared model profile")
        graph = deepcopy(self.context)
        model_node = next(n for n in graph["nodes"] if n["kind"] == "model")
        del model_node["model_response_schema"]
        self.assertRejects(graph, "typed contracts")

    def test_legacy_topology_and_retired_decider_rejected(self):
        graph = deepcopy(self.root)
        graph["topology"] = {}
        self.assertRejects(graph, "legacy recursive topology")
        graph = deepcopy(self.root)
        graph["decider"] = {}
        self.assertRejects(graph, "retired")


if __name__ == "__main__":
    unittest.main()
