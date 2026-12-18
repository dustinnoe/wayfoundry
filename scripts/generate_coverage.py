"""Render authored semantic evidence and generate requirement traceability."""

from __future__ import annotations

import argparse
import json
import os
import re
from collections import Counter
from pathlib import Path
from typing import Any


ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs"
SPEC_ROOT = DOCS / "reference" / "specification"
CONFORMANCE = DOCS / "reference" / "conformance"
EVIDENCE_ROOT = CONFORMANCE / "evidence"
EVIDENCE_CATALOG = CONFORMANCE / "REQUIREMENT_EVIDENCE.md"
EVIDENCE_CATALOG_REL = "docs/reference/conformance/REQUIREMENT_EVIDENCE.md"
DEFINITION_RE = re.compile(
    r'^- (?:<a id="(?P<anchor>wf-[a-z]+-\d{3})"></a> )?'
    r"\*\*(?P<id>WF-[A-Z]+-\d{3}):\*\*",
    re.MULTILINE,
)
LEGACY_BEGIN = "<!-- BEGIN GENERATED REQUIREMENT TRACEABILITY -->"
LEGACY_END = "<!-- END GENERATED REQUIREMENT TRACEABILITY -->"
AUTHORED_BEGIN = "<!-- BEGIN AUTHORED REQUIREMENT EVIDENCE -->"
AUTHORED_END = "<!-- END AUTHORED REQUIREMENT EVIDENCE -->"
EVIDENCE_BEGIN = "<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->"
EVIDENCE_END = "<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->"
PUBLIC_ROOTS = (DOCS / "learn", DOCS / "build", DOCS / "operate")
EVIDENCE_KINDS = {"artifact", "planned_fixture", "proposed_input_output", "command"}
DEFAULT_PUBLIC_PAGES = {
    "API": "docs/build/runtime-api.md",
    "AUTHOR": "docs/build/graph-authoring.md",
    "APPROVAL": "docs/operate/effects-and-approvals.md",
    "ARTIFACT": "docs/operate/observability-and-visualization.md",
    "CATEGORY": "docs/learn/graphs.md",
    "CLI": "docs/build/inspection.md",
    "COMPILER": "docs/build/application-layout.md",
    "CONFIG": "docs/build/configuration.md",
    "CONFORMANCE": "docs/build/conformance.md",
    "CONTRACT": "docs/build/graph-authoring.md",
    "CONVENTION": "docs/build/application-layout.md",
    "CORE": "docs/learn/what-is-wayfoundry.md",
    "DSL": "docs/build/graph-authoring.md",
    "EFFECT": "docs/operate/effects-and-approvals.md",
    "ERROR": "docs/learn/lifecycle.md",
    "EVENT": "docs/operate/observability-and-visualization.md",
    "FAULT": "docs/operate/recovery.md",
    "FILE": "docs/build/application-layout.md",
    "GENERATOR": "docs/build/application-layout.md",
    "GO": "docs/build/application-layout.md",
    "GRAPH": "docs/learn/graphs.md",
    "INSPECT": "docs/build/inspection.md",
    "LIMIT": "docs/learn/lifecycle.md",
    "MANIFEST": "docs/operate/observability-and-visualization.md",
    "MIGRATION": "docs/operate/recovery.md",
    "MODEL": "docs/build/graph-authoring.md",
    "NAME": "docs/build/application-layout.md",
    "PERSIST": "docs/operate/recovery.md",
    "PROFILE": "docs/operate/recovery.md",
    "RECOVERY": "docs/operate/recovery.md",
    "SCHEDULE": "docs/learn/lifecycle.md",
    "SECURITY": "docs/operate/effects-and-approvals.md",
    "SPEC": "docs/learn/what-is-wayfoundry.md",
    "STATE": "docs/build/graph-authoring.md",
    "TOOL": "docs/build/tool-authoring.md",
    "VISUAL": "docs/operate/observability-and-visualization.md",
}


def requirement_definitions() -> dict[str, Path]:
    found: dict[str, Path] = {}
    for path in SPEC_ROOT.glob("*.md"):
        text = path.read_text(encoding="utf-8")
        for match in DEFINITION_RE.finditer(text):
            requirement_id = match.group("id")
            if requirement_id in found:
                raise ValueError(
                    f"duplicate requirement definition {requirement_id}: "
                    f"{found[requirement_id]} and {path}"
                )
            expected_anchor = requirement_id.lower()
            if match.group("anchor") != expected_anchor:
                raise ValueError(
                    f"{path}: {requirement_id} needs exact anchor {expected_anchor}"
                )
            found[requirement_id] = path
    return found


def split_target(target: str) -> tuple[str, str]:
    path, _, fragment = target.partition("#")
    return path, fragment


def relative_link(from_page: Path, to_target: str) -> str:
    target_path, fragment = split_target(to_target)
    relative = os.path.relpath(ROOT / target_path, from_page.parent).replace(os.sep, "/")
    return f"{relative}#{fragment}" if fragment else relative


def normative_target(requirement_id: str, definitions: dict[str, Path]) -> str:
    return (
        definitions[requirement_id].relative_to(ROOT).as_posix()
        + "#"
        + requirement_id.lower()
    )


def guide_anchor_slug(page_name: str) -> str:
    return "guide-" + Path(page_name).stem.lower()


def guide_title(page_name: str) -> str:
    path = ROOT / page_name
    if path.is_file():
        text = path.read_text(encoding="utf-8")
        match = re.search(r"^#\s+(.+?)\s*$", text, re.MULTILINE)
        if match:
            return match.group(1).strip()
    return Path(page_name).stem.replace("-", " ").title()


def normalize_evidence(
    value: Any, owner: str, requirement_id: str
) -> list[dict[str, str]]:
    """Normalize compact author drafts without inventing their evidence."""

    items = value if isinstance(value, list) else [value]
    normalized: list[dict[str, str]] = []
    for index, item in enumerate(items):
        evidence_text: str | None = None
        if isinstance(item, str):
            kind = "artifact"
            target = item
            if item.startswith("proposed:"):
                evidence_text = item.removeprefix("proposed:").strip()
                kind = (
                    "proposed_input_output" if "->" in evidence_text else "command"
                )
                target = (
                    f"{EVIDENCE_CATALOG_REL}#evidence-vector-{requirement_id.lower()}-{index + 1}"
                )
            for prefix, proposed_kind in (
                ("proposed_input_output:", "proposed_input_output"),
                ("command:", "command"),
                ("artifact:", "artifact"),
                ("planned_fixture:", "planned_fixture"),
            ):
                if item.startswith(prefix):
                    kind = proposed_kind
                    target = item.removeprefix(prefix)
                    break
        elif isinstance(item, dict):
            kind = item.get("kind")
            target = item.get("target")
            evidence_text = item.get("text")
        else:
            raise ValueError(f"{owner} evidence item {index} must be a string or object")
        if kind not in EVIDENCE_KINDS:
            raise ValueError(f"{owner} evidence item {index} has invalid kind {kind!r}")
        if not isinstance(target, str) or not target:
            raise ValueError(f"{owner} evidence item {index} needs a target")
        if target.startswith("conformance/cases/"):
            target = "docs/reference/" + target
            kind = "planned_fixture"
        path_name, fragment = split_target(target)
        target_path = ROOT / path_name
        if kind == "planned_fixture":
            planned_root = (CONFORMANCE / "cases").resolve()
            try:
                target_path.resolve().relative_to(planned_root)
            except ValueError as exc:
                raise ValueError(
                    f"{owner} planned fixture must stay under "
                    f"docs/reference/conformance/cases/: {target}"
                ) from exc
        elif path_name != EVIDENCE_CATALOG_REL and not target_path.is_file():
            raise ValueError(f"{owner} evidence target does not exist: {target}")
        if kind in {"proposed_input_output", "command"} and not fragment:
            raise ValueError(
                f"{owner} proposed evidence must select an exact rendered vector: {target}"
            )
        normalized_item = {"kind": kind, "target": target}
        if evidence_text is not None:
            if not evidence_text.strip():
                raise ValueError(f"{owner} proposed evidence text cannot be empty")
            normalized_item["text"] = evidence_text.strip()
        normalized.append(normalized_item)
    if not normalized:
        raise ValueError(f"{owner} needs at least one concrete evidence target")
    return normalized


def load_authored_evidence() -> tuple[dict[str, dict[str, Any]], dict[str, str]]:
    records: dict[str, dict[str, Any]] = {}
    pages: dict[str, str] = {}
    for path in sorted(EVIDENCE_ROOT.glob("*.json")):
        document = json.loads(path.read_text(encoding="utf-8"))
        family = document.get("family")
        document_records = document.get("records", [])
        if family is None and document_records:
            first_id = document_records[0].get("id", "")
            match = re.fullmatch(r"WF-([A-Z]+)-\d{3}", first_id)
            if match:
                family = "WF-" + match.group(1)
        page_name = document.get("public_page")
        if not isinstance(family, str) or not re.fullmatch(r"WF-[A-Z]+", family):
            raise ValueError(f"{path}: invalid family")
        family_token = family.removeprefix("WF-")
        if page_name is None:
            page_name = DEFAULT_PUBLIC_PAGES.get(family_token)
        if not isinstance(page_name, str):
            raise ValueError(f"{path}: public_page is required for {family}")
        page = ROOT / page_name
        if not page.is_file() or not any(page.is_relative_to(root) for root in PUBLIC_ROOTS):
            raise ValueError(f"{path}: public_page must be an existing Learn, Build, or Operate page")
        for record in document_records:
            requirement_id = record.get("id")
            if not isinstance(requirement_id, str) or not requirement_id.startswith(family + "-"):
                raise ValueError(f"{path}: record ID {requirement_id!r} does not match {family}")
            if requirement_id in records:
                raise ValueError(f"duplicate authored evidence for {requirement_id}")
            normalized = dict(record)
            normalized["title"] = record.get("title") or f"{requirement_id} evidence"
            normalized["explanation_text"] = record.get(
                "explanation_text", record.get("explanation")
            )
            scenario = dict(record.get("scenario") or {})
            suffix = requirement_id.removeprefix("WF-")
            scenario.setdefault("id", f"WF-SCENARIO-EVIDENCE-{suffix}")
            scenario.setdefault("assertion_id", f"WF-ASSERT-{suffix}")
            normalized["scenario"] = scenario
            normalized["evidence"] = normalize_evidence(
                record.get("evidence"),
                f"{path.name} {requirement_id}",
                requirement_id,
            )
            records[requirement_id] = normalized
            pages[requirement_id] = page_name
    return records, pages


def remove_marked_block(text: str, begin: str, end: str, page: Path) -> str:
    while begin in text:
        prefix, remainder = text.split(begin, 1)
        if end not in remainder:
            raise ValueError(f"{page}: unterminated block beginning {begin}")
        _, suffix = remainder.split(end, 1)
        text = prefix.rstrip() + "\n" + suffix.lstrip("\n")
    return text


def write_or_check(path: Path, content: str, check: bool, stale: list[Path]) -> None:
    if check:
        try:
            existing = path.read_text(encoding="utf-8")
        except OSError:
            stale.append(path)
            return
        if existing.replace("\r\n", "\n") != content.replace("\r\n", "\n"):
            stale.append(path)
    else:
        path.write_text(content, encoding="utf-8")


def strip_legacy_public_evidence_blocks(check: bool, stale: list[Path]) -> None:
    """Keep public guides free of generated requirement-evidence dumps."""
    for path in DOCS.rglob("*.md"):
        if path == EVIDENCE_CATALOG:
            continue
        text = path.read_text(encoding="utf-8")
        if not any(marker in text for marker in (LEGACY_BEGIN, AUTHORED_BEGIN, EVIDENCE_BEGIN)):
            continue
        for begin, end in (
            (LEGACY_BEGIN, LEGACY_END),
            (AUTHORED_BEGIN, AUTHORED_END),
            (EVIDENCE_BEGIN, EVIDENCE_END),
        ):
            text = remove_marked_block(text, begin, end, path)
        write_or_check(path, text.rstrip() + "\n", check, stale)


def render_evidence_catalog(
    records: dict[str, dict[str, Any]],
    pages: dict[str, str],
    definitions: dict[str, Path],
    check: bool,
    stale: list[Path],
) -> None:
    """Render all authored requirement explanations and examples into one reference catalog."""
    grouped: dict[str, list[dict[str, Any]]] = {}
    for requirement_id, record in records.items():
        grouped.setdefault(pages[requirement_id], []).append(record)

    lines = [
        "---",
        "title: Requirement evidence catalog",
        "summary: Plain-language explanations, worked examples, and concrete evidence for every normative Wayfoundry requirement.",
        "status: explained",
        "audience: specification reviewers, runtime implementers, and conformance auditors",
        "normative: false",
        "---",
        "",
        "# Requirement evidence catalog",
        "",
        '!!! info "Explanatory, non-normative"',
        "",
        "    This generated reference catalog collects the plain-language explanation, worked example, "
        "and concrete evidence for every normative `WF-*` requirement, grouped by its companion guide. "
        "The linked specification text remains authoritative.",
        "",
        "Each section below corresponds to a guide under **Learn**, **Build**, or **Operate**. "
        "See [`COVERAGE_MATRIX.md`](COVERAGE_MATRIX.md) for the summary table and "
        "[`REQUIREMENT_CASES.md`](REQUIREMENT_CASES.md) for the requirement-scoped test assertions.",
        "",
        EVIDENCE_BEGIN,
        "",
    ]

    for page_name in sorted(grouped):
        page_records = sorted(grouped[page_name], key=lambda item: item["id"])
        title = guide_title(page_name)
        slug = guide_anchor_slug(page_name)
        guide_link = relative_link(EVIDENCE_CATALOG, page_name)
        lines.extend(
            [
                f'<span id="{slug}"></span>',
                f"## {title}",
                "",
                f"Companion guide: [{title}]({guide_link}) ({len(page_records)} requirements).",
                "",
            ]
        )
        for record in page_records:
            requirement_id = record["id"]
            normative = relative_link(
                EVIDENCE_CATALOG, normative_target(requirement_id, definitions)
            )
            lines.extend(
                [
                    f"### {record['title']}",
                    "",
                    f'<span id="explanation-{requirement_id.lower()}"></span>',
                    f"**Plain-language explanation.** {record['explanation_text']} "
                    f"This explains [{requirement_id}]({normative}).",
                    "",
                    f'<span id="example-{requirement_id.lower()}"></span>',
                    f"**Worked example.** {record['worked_example']}",
                    "",
                ]
            )
            evidence_links: list[str] = []
            for item in record["evidence"]:
                if "text" in item:
                    _, vector_fragment = split_target(item["target"])
                    lines.extend(
                        [
                            f'<span id="{vector_fragment}"></span>',
                            "**Proposed evidence vector.**",
                            "",
                            "```text",
                            item["text"],
                            "```",
                            "",
                        ]
                    )
                if item["kind"] == "planned_fixture":
                    evidence_links.append(
                        f"planned fixture `{item['target']}` (implementation gate)"
                    )
                else:
                    evidence_links.append(
                        f"[{item['kind'].replace('_', ' ')}]"
                        f"({relative_link(EVIDENCE_CATALOG, item['target'])})"
                    )
            lines.extend(["**Concrete evidence.** " + ", ".join(evidence_links) + ".", ""])

    lines.append(EVIDENCE_END)
    lines.append("")
    write_or_check(EVIDENCE_CATALOG, "\n".join(lines), check, stale)


def update_requirement_cases(
    records: dict[str, dict[str, Any]], check: bool, stale: list[Path]
) -> None:
    path = CONFORMANCE / "SCENARIO_CATALOG.json"
    catalog = json.loads(path.read_text(encoding="utf-8"))
    for scenario in catalog.get("scenarios", []):
        if "requirement_refs" in scenario:
            scenario["related_requirement_refs"] = scenario.pop("requirement_refs")
    catalog["requirement_cases"] = [
        {
            "id": record["scenario"]["id"],
            "assertion_id": record["scenario"]["assertion_id"],
            "requirement_id": requirement_id,
            "kind": record["scenario"]["kind"],
            "level": record["scenario"]["level"],
            "given": record["scenario"]["given"],
            "when": record["scenario"]["when"],
            "observe": record["scenario"]["observe"],
            "expect": record["scenario"]["expect"],
        }
        for requirement_id, record in sorted(records.items())
    ]
    write_or_check(path, json.dumps(catalog, indent=2) + "\n", check, stale)


def render_requirement_cases(
    records: dict[str, dict[str, Any]],
    pages: dict[str, str],
    definitions: dict[str, Path],
    check: bool,
    stale: list[Path],
) -> None:
    """Render the machine-readable requirement cases as a searchable reference."""

    page = CONFORMANCE / "REQUIREMENT_CASES.md"
    lines = [
        "---",
        "title: Requirement assertion catalog",
        "status: alpha",
        "normative: false",
        "---",
        "",
        "# Requirement assertion catalog",
        "",
        '!!! info "Explanatory, non-normative"',
        "",
        "    This page makes the requirement-scoped conformance cases searchable. "
        "The linked specification text remains authoritative.",
        "",
        "Each assertion states the setup, action, observation, and expected result "
        "for one normative requirement. The same records are available in "
        "[`SCENARIO_CATALOG.json`](SCENARIO_CATALOG.json).",
        "",
    ]
    for requirement_id, record in sorted(records.items()):
        scenario = record["scenario"]
        normative = relative_link(page, normative_target(requirement_id, definitions))
        guide = relative_link(page, pages[requirement_id])
        explanation = relative_link(
            page,
            f"{EVIDENCE_CATALOG_REL}#explanation-{requirement_id.lower()}",
        )
        example = relative_link(
            page,
            f"{EVIDENCE_CATALOG_REL}#example-{requirement_id.lower()}",
        )
        assertion_id = scenario["assertion_id"]
        lines.extend(
            [
                f'<span id="{assertion_id.lower()}"></span>',
                f"## {assertion_id}: {requirement_id}",
                "",
                f"**Requirement.** [{requirement_id}]({normative})  ",
                f"**Guide.** [{guide_title(pages[requirement_id])}]({guide})  ",
                f"**Explanation.** [Plain-language explanation]({explanation})  ",
                f"**Worked example.** [Concrete example]({example})  ",
                f"**Case.** `{scenario['id']}` · `{scenario['kind']}` · `{scenario['level']}`",
                "",
                f"**Given:** {scenario['given']}",
                "",
                f"**When:** {scenario['when']}",
                "",
                f"**Observe:** {scenario['observe']}",
                "",
                f"**Expect:** {scenario['expect']}",
                "",
            ]
        )
    write_or_check(page, "\n".join(lines), check, stale)


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument(
        "--allow-incomplete",
        action="store_true",
        help="render the authored subset while evidence families are being drafted",
    )
    parser.add_argument(
        "--check",
        action="store_true",
        help="verify generated coverage artifacts are up to date without writing",
    )
    args = parser.parse_args()
    stale: list[Path] = []
    definitions = requirement_definitions()
    authored, pages = load_authored_evidence()
    unknown = sorted(set(authored) - set(definitions))
    missing = sorted(set(definitions) - set(authored))
    if unknown:
        raise ValueError("authored evidence has unknown IDs: " + ", ".join(unknown))
    if missing and not args.allow_incomplete:
        raise ValueError(
            "authored semantic evidence is incomplete; missing: " + ", ".join(missing)
        )

    records: list[dict[str, Any]] = []
    for requirement_id, record in sorted(authored.items()):
        records.append(
            {
                "id": requirement_id,
                "normative": normative_target(requirement_id, definitions),
                "guide": pages[requirement_id],
                "explanation": f"{EVIDENCE_CATALOG_REL}#explanation-{requirement_id.lower()}",
                "example": f"{EVIDENCE_CATALOG_REL}#example-{requirement_id.lower()}",
                "evidence": record["evidence"],
                "scenario": "docs/reference/conformance/SCENARIO_CATALOG.json",
                "scenario_id": record["scenario"]["id"],
                "assertion_id": record["scenario"]["assertion_id"],
            }
        )
    output = {
        "schema_version": "0.1.0-alpha",
        "complete": not missing,
        "generated_from": [
            "docs/reference/specification/*.md",
            "docs/reference/conformance/evidence/*.json",
        ],
        "requirements": records,
    }
    write_or_check(
        CONFORMANCE / "COVERAGE_MATRIX.json",
        json.dumps(output, indent=2) + "\n",
        args.check,
        stale,
    )

    strip_legacy_public_evidence_blocks(args.check, stale)
    render_evidence_catalog(authored, pages, definitions, args.check, stale)
    update_requirement_cases(authored, args.check, stale)
    render_requirement_cases(authored, pages, definitions, args.check, stale)

    counts = Counter(record["id"].split("-")[1] for record in records)
    lines = [
        "# Requirement coverage",
        "",
        "The machine-readable form is [`COVERAGE_MATRIX.json`](COVERAGE_MATRIX.json). "
        "This generated matrix accepts only authored semantic evidence: a substantive "
        "plain-language explanation, a concrete worked example, and one "
        "requirement-scoped acceptance or failure case.",
        "",
        f"**Coverage status:** {len(records)} of {len(definitions)} requirements have "
        "authored evidence.",
        "",
        "| Requirement family | Authored requirements | Companion guide | Evidence catalog |",
        "| --- | ---: | --- | --- |",
    ]
    for family, count in sorted(counts.items()):
        family_records = [r for r in records if r["id"].split("-")[1] == family]
        page_name = pages[family_records[0]["id"]]
        guide_link = relative_link(CONFORMANCE / "COVERAGE_MATRIX.md", page_name)
        evidence_link = f"REQUIREMENT_EVIDENCE.md#{guide_anchor_slug(page_name)}"
        lines.append(
            f"| `WF-{family}` | {count} | [{guide_title(page_name)}]({guide_link}) | [Evidence]({evidence_link}) |"
        )
    lines.extend(
        [
            "",
            "## Complete matrix",
            "",
            "| Requirement | Plain-language explanation | Worked example | Scenario assertion |",
            "| --- | --- | --- | --- |",
        ]
    )
    for record in records:
        normative = relative_link(CONFORMANCE / "COVERAGE_MATRIX.md", record["normative"])
        explanation = relative_link(CONFORMANCE / "COVERAGE_MATRIX.md", record["explanation"])
        example = relative_link(CONFORMANCE / "COVERAGE_MATRIX.md", record["example"])
        lines.append(
            f"| [{record['id']}]({normative}) | [Explanation]({explanation}) | "
            f"[Example]({example}) | "
            f"[`{record['assertion_id']}`](REQUIREMENT_CASES.md#"
            f"{record['assertion_id'].lower()}) |"
        )
    lines.extend(
        [
            "",
            "Regenerate after changing requirements or authored evidence:",
            "",
            "```text",
            "python scripts/generate_coverage.py",
            "```",
            "",
        ]
    )
    write_or_check(CONFORMANCE / "COVERAGE_MATRIX.md", "\n".join(lines), args.check, stale)
    if args.check:
        if stale:
            rel_paths = ", ".join(p.relative_to(ROOT).as_posix() for p in stale)
            raise SystemExit(
                f"Generated coverage artifacts are out of date ({rel_paths}). "
                "Run `python scripts/generate_coverage.py` to regenerate."
            )
        print(f"Verified semantic coverage for {len(records)} requirements: up to date.")
        return
    status = "complete" if not missing else f"incomplete ({len(missing)} missing)"
    print(f"Generated semantic coverage for {len(records)} requirements: {status}.")


if __name__ == "__main__":
    main()
