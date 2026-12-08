"""Refresh canonical pins of the authored issue-triage specification fixtures.

This is not a persisted-run converter. Review fixture semantics before refreshing checksums.
"""
import json
from pathlib import Path
import check_docs as check

FIXTURES = Path(__file__).resolve().parents[1] / "docs/examples/issue-triage/fixtures"


def refresh():
    documents = {p.name: json.loads(p.read_text(encoding="utf-8")) for p in FIXTURES.glob("*.json")}
    manifest = documents["manifest.json"]
    if any("topology" in g or "decider" in g or "reducers" in g for g in manifest["graphs"]):
        raise ValueError("Only unified explicit-graph 0.1 fixtures are supported")
    digest = check.fixture_canonical_digest
    manifest["definition_digest"] = digest(check.definition_digest_projection(manifest))
    approval = documents["approval-record.json"]
    approval["definition_digest"] = manifest["definition_digest"]
    binding = {
        "operation_id": approval["proposal"]["operation_id"],
        "tool_id": approval["proposal"]["tool_id"],
        "arguments_digest": approval["proposal"]["arguments_digest"],
        "effects": approval["proposal"]["effects"],
        "resource_scopes": approval["proposal"]["resource_scopes"],
        "preview_digest": approval["proposal"]["preview_digest"],
        "environment": approval["environment"],
        "expires_at": approval["expires_at"],
    }
    old_binding = approval["binding_digest"]
    binding_digest = digest(binding)

    def pins(value):
        if isinstance(value, list):
            return [pins(v) for v in value]
        if isinstance(value, dict):
            return {
                k: manifest["definition_digest"] if k == "definition_digest" else pins(v)
                for k, v in value.items()
            }
        return binding_digest if value == old_binding else value

    documents = {name: pins(value) for name, value in documents.items()}
    events_by_seq = {e["sequence"]: e for e in documents["events.json"]}
    for checkpoint in documents["checkpoints.json"]:
        checkpoint["definition_pins"] = [
            {"id": g["graph_id"], "digest": digest(check.graph_definition_projection(g))}
            for g in manifest["graphs"]
        ]
        checkpoint["last_event_id"] = events_by_seq[checkpoint["after_sequence"]]["event_id"]
        checkpoint["snapshot_digest"] = digest(
            {k: v for k, v in checkpoint.items() if k != "snapshot_digest"}
        )
    for name, value in documents.items():
        (FIXTURES / name).write_text(json.dumps(value, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")


if __name__ == "__main__":
    refresh()
