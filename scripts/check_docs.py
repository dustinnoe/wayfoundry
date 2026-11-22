"""Validate Wayfoundry's design documentation and machine-readable fixtures."""

from __future__ import annotations

import json
import hashlib
import os
import re
import sys
from copy import deepcopy
from datetime import datetime
from pathlib import Path
from typing import Any

from jsonschema import Draft202012Validator, FormatChecker
from referencing import Registry, Resource
import yaml
from yaml.constructor import ConstructorError
from yaml.tokens import AliasToken, AnchorToken, TagToken


ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs"
SCHEMAS = DOCS / "reference" / "schemas"
CONFORMANCE = DOCS / "reference" / "conformance"
EVIDENCE_ROOT = CONFORMANCE / "evidence"
REQUIREMENT_RE = re.compile(r"\bWF-[A-Z]+-\d{3}\b")
REQUIREMENT_DEFINITION_RE = re.compile(
    r'^- (?:<a id="(?P<anchor>wf-[a-z]+-\d{3})"></a> )?'
    r"\*\*(?P<id>WF-[A-Z]+-\d{3}):\*\*",
    re.MULTILINE,
)
EXPLANATORY_ROOTS = ("learn", "build", "operate", "decisions", "examples")
PUBLIC_CONCEPT_ROOTS = ("learn", "build", "operate")
PUBLIC_CONCEPT_HEADINGS = (
    "What is it?",
    "Why does it exist?",
    "What do I write or configure?",
    "What does Wayfoundry guarantee?",
    "What can fail?",
    "Where is it specified?",
)
ALLOWED_STATUSES = {"draft", "explained", "validated"}
PINNED_CORE_COMMIT = "66aeb8342ca2aa459479de80969793dfd946c2e0"
SOURCE_FIXTURE = DOCS / "examples" / "issue-triage" / "source"
FIXTURES = DOCS / "examples" / "issue-triage" / "fixtures"
CONTRACT_FIXTURES = FIXTURES / "contracts"
GRAPH_OUTCOME_BEHAVIOR = {
    "succeeded": "The graph returned contract-valid Output through flow.Finish.",
    "empty": "The graph completed with no qualifying domain result and no ordinary failure.",
    "failed": "The graph ended with a structured failure and did not report success.",
    "partially_completed": "The graph preserved known completed work together with an unmet promised result.",
    "outcome_unknown": "The graph could not prove whether a reachable external effect completed.",
}
TOOL_OUTCOME_BEHAVIOR = {
    "ok": "The tool returned contract-valid Output and confirmed completion.",
    "empty": "The tool found no qualifying result and did not fail.",
    "partial": "The tool returned usable contract-valid Output together with a structured failure for incomplete work.",
    "failed": "The tool returned a structured failure and no Output.",
    "unknown": "The runtime could not prove whether the external effect completed; the tool returned no ordinary success.",
}
DEFAULT_GRAPH_LIMITS = {
    "wall_clock_ms": 900000,
    "transitions": 256,
    "model_calls": 32,
    "tool_calls": 64,
    "retries": 32,
    "concurrency": 4,
}
IJSON_SAFE_INTEGER = 9007199254740991
RESOURCE_NAME_PATTERN = (
    r"^[A-Za-z0-9][A-Za-z0-9._-]{0,126}"
    r"(?:/[A-Za-z0-9][A-Za-z0-9._-]{0,126})?$"
)
MERMAID_ASSET = DOCS / "assets" / "vendor" / "mermaid" / "mermaid-12.3.0.min.js"
MERMAID_SHA256 = "336df803d87a38b70a01e736e666c8f7601d2ce42f5e47c8fafe5d721074b9a3"
LEGACY_TRACE_BEGIN = "<!-- BEGIN GENERATED REQUIREMENT TRACEABILITY -->"
SEMANTIC_EVIDENCE_BEGIN = "<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->"
SEMANTIC_EVIDENCE_END = "<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->"
EVIDENCE_KINDS = {"artifact", "planned_fixture", "proposed_input_output", "command"}


class CheckFailure(RuntimeError):
    pass


def load_json(path: Path) -> Any:
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as exc:
        raise CheckFailure(f"{path.relative_to(ROOT)}: invalid JSON: {exc}") from exc


def fixture_canonical_digest(value: Any) -> str:
    """RFC 8785-equivalent encoding for the fixture's bounded scalar subset."""

    def reject_unsafe_integer(item: Any) -> None:
        if isinstance(item, bool) or item is None:
            return
        if isinstance(item, int):
            if not -IJSON_SAFE_INTEGER <= item <= IJSON_SAFE_INTEGER:
                raise CheckFailure(
                    f"canonical JSON integer {item} exceeds the I-JSON interoperable range"
                )
            return
        if isinstance(item, dict):
            for child in item.values():
                reject_unsafe_integer(child)
        elif isinstance(item, (list, tuple)):
            for child in item:
                reject_unsafe_integer(child)

    reject_unsafe_integer(value)
    canonical = json.dumps(
        value,
        ensure_ascii=False,
        sort_keys=True,
        separators=(",", ":"),
        allow_nan=False,
    ).encode("utf-8")
    return "sha256:" + hashlib.sha256(canonical).hexdigest()


def check_ijson_schema_bounds(errors: list[str]) -> None:
    """Require every integer-accepting schema to enforce RFC 8785-safe bounds."""

    schema_paths = sorted(SCHEMAS.glob("*.schema.json")) + sorted(
        CONTRACT_FIXTURES.glob("*.schema.json")
    )

    def visit(value: Any, location: str, owner: Path, excluded: bool = False) -> None:
        if isinstance(value, dict):
            kind = value.get("type")
            accepts_integer = kind == "integer" or (
                isinstance(kind, list) and "integer" in kind
            )
            if accepts_integer and not excluded:
                minimum = value.get("minimum")
                maximum = value.get("maximum")
                if (
                    not isinstance(minimum, int)
                    or isinstance(minimum, bool)
                    or not isinstance(maximum, int)
                    or isinstance(maximum, bool)
                    or minimum < -IJSON_SAFE_INTEGER
                    or maximum > IJSON_SAFE_INTEGER
                ):
                    errors.append(
                        f"{owner.relative_to(ROOT)} {location}: integer schema must declare "
                        "I-JSON-safe minimum and maximum bounds"
                    )
            for key, child in value.items():
                visit(child, f"{location}/{key}", owner, excluded or key == "not")
        elif isinstance(value, list):
            for index, child in enumerate(value):
                visit(child, f"{location}/{index}", owner, excluded)

    for path in schema_paths:
        schema = load_json(path)
        visit(schema, "$", path)


def normalized_file_digest(path: Path) -> str:
    """Digest a UTF-8 source file after the specified LF normalization."""
    text = path.read_bytes().decode("utf-8")
    normalized = text.replace("\r\n", "\n").replace("\r", "\n").encode("utf-8")
    return "sha256:" + hashlib.sha256(normalized).hexdigest()


def check_local_documentation_assets(errors: list[str]) -> None:
    """Pin browser assets and keep runtime asset loading local."""

    if not MERMAID_ASSET.is_file():
        errors.append(
            "missing local Mermaid asset: "
            "docs/assets/vendor/mermaid/mermaid-12.3.0.min.js"
        )
    else:
        digest = hashlib.sha256(MERMAID_ASSET.read_bytes()).hexdigest()
        if digest != MERMAID_SHA256:
            errors.append(
                "docs/assets/vendor/mermaid/mermaid-12.3.0.min.js: "
                "SHA-256 does not match the pinned asset"
            )

    mkdocs_text = (ROOT / "mkdocs.yml").read_text(encoding="utf-8")
    local_reference = "assets/vendor/mermaid/mermaid-12.3.0.min.js"
    try:
        mkdocs_config = yaml.load(mkdocs_text, Loader=yaml.BaseLoader)
    except yaml.YAMLError as exc:
        errors.append(f"mkdocs.yml: cannot inspect local asset placement: {exc}")
        mkdocs_config = {}
    if not isinstance(mkdocs_config, dict):
        mkdocs_config = {}
    extra = mkdocs_config.get("extra", {})
    polyfills = extra.get("polyfills", []) if isinstance(extra, dict) else []
    late_scripts = mkdocs_config.get("extra_javascript", [])
    if local_reference not in polyfills:
        errors.append(
            "mkdocs.yml: pinned local Mermaid asset must load from extra.polyfills "
            "before the Zensical theme bundle"
        )
    if local_reference in late_scripts:
        errors.append(
            "mkdocs.yml: Mermaid must not load from extra_javascript after the "
            "Zensical theme bundle"
        )
    if re.search(r"^\s*-\s*https?://", mkdocs_text, re.MULTILINE):
        errors.append("mkdocs.yml: remote runtime assets are forbidden")

    viewer_sources = [
        DOCS / "assets" / "viewer" / "index.html",
        DOCS / "assets" / "viewer" / "viewer.css",
        DOCS / "assets" / "viewer" / "viewer.js",
    ]
    remote_runtime_reference = re.compile(
        r"(?:src|href)\s*=\s*[\"']https?://|"
        r"(?:fetch|import)\s*\(\s*[\"']https?://|"
        r"url\(\s*[\"']?https?://",
        re.IGNORECASE,
    )
    for path in viewer_sources:
        text = path.read_text(encoding="utf-8")
        if remote_runtime_reference.search(text):
            errors.append(f"{path.relative_to(ROOT)}: remote runtime asset is forbidden")


def check_failure_chain_bounds(value: Any, owner: str, errors: list[str]) -> None:
    """Enforce the normative depth bound that recursive JSON Schema cannot express."""
    if isinstance(value, list):
        for index, item in enumerate(value):
            check_failure_chain_bounds(item, f"{owner}/{index}", errors)
        return
    if not isinstance(value, dict):
        return
    if {"kind", "code", "message", "retryable"}.issubset(value):
        depth = 1
        cursor = value.get("cause")
        while isinstance(cursor, dict):
            depth += 1
            cursor = cursor.get("cause")
        if depth > 16:
            errors.append(f"{owner}: failure cause chain exceeds 16 entries")
    for key, item in value.items():
        if key != "cause":
            check_failure_chain_bounds(item, f"{owner}/{key}", errors)


def front_matter(text: str) -> dict[str, str]:
    if not text.startswith("---\n"):
        return {}
    end = text.find("\n---\n", 4)
    if end < 0:
        return {}
    result: dict[str, str] = {}
    for raw_line in text[4:end].splitlines():
        if ":" not in raw_line or raw_line[:1].isspace():
            continue
        key, value = raw_line.split(":", 1)
        result[key.strip()] = value.strip().strip('"\'')
    return result


def explanatory_normative_keywords(text: str) -> list[tuple[int, str]]:
    """Find uppercase requirement keywords in explanatory prose.

    Fenced and indented code, block quotations, and inline code are quoted
    material rather than explanatory guarantees, so the check skips them.
    """

    findings: list[tuple[int, str]] = []
    fence: str | None = None
    for line_number, raw_line in enumerate(text.splitlines(), start=1):
        stripped = raw_line.lstrip()
        fence_match = re.match(r"^(`{3,}|~{3,})", stripped)
        if fence_match:
            marker = fence_match.group(1)
            if fence is None:
                fence = marker[0]
            elif marker[0] == fence:
                fence = None
            continue
        if fence is not None or raw_line.startswith(("    ", "\t")):
            continue
        if stripped.startswith(">"):
            continue
        prose = re.sub(r"`+[^`]*`+", "", raw_line)
        match = re.search(r"\b(?:MUST|SHOULD|MAY)(?:\s+NOT)?\b", prose)
        if match:
            findings.append((line_number, match.group(0)))
    return findings


def check_explanatory_pages(errors: list[str]) -> None:
    paths: list[Path] = [DOCS / "index.md"]
    for root_name in EXPLANATORY_ROOTS:
        root = DOCS / root_name
        if not root.exists():
            errors.append(f"missing explanatory section: docs/{root_name}")
            continue
        paths.extend(root.rglob("*.md"))
    for path in paths:
        if not path.is_file():
            errors.append(f"missing explanatory page: {path.relative_to(ROOT)}")
            continue
        text = path.read_text(encoding="utf-8")
        metadata = front_matter(text)
        rel = path.relative_to(ROOT)
        status = metadata.get("status")
        if status not in ALLOWED_STATUSES:
            errors.append(f"{rel}: status must be draft, explained, or validated")
        if not metadata.get("audience"):
            errors.append(f"{rel}: audience is required")
        if metadata.get("normative") != "false":
            errors.append(f"{rel}: explanatory pages must declare normative: false")
        if "Explanatory, non-normative" not in text:
            errors.append(f"{rel}: missing explanatory/non-normative notice")
        if status == "validated" and re.search(r"\b(?:TBD|TODO|FIXME)\b", text, re.I):
            errors.append(f"{rel}: validated page contains an unresolved placeholder")
        if any(path.is_relative_to(DOCS / root) for root in PUBLIC_CONCEPT_ROOTS):
            headings = tuple(
                match.group(1).strip()
                for match in re.finditer(r"^##\s+(.+?)\s*$", text, re.MULTILINE)
            )
            if headings != PUBLIC_CONCEPT_HEADINGS:
                errors.append(
                    f"{rel}: level-two headings must be the exact six public "
                    "concept questions in the required order"
                )
            if status != "validated":
                errors.append(
                    f"{rel}: public Learn, Build, and Operate pages must be validated"
                )

    review_path = CONFORMANCE / "TEACHBACK_REVIEW.md"
    if not review_path.is_file():
        errors.append("missing docs/reference/conformance/TEACHBACK_REVIEW.md")
    else:
        review = review_path.read_text(encoding="utf-8")
        if "Final verdict: PASS" not in review:
            errors.append("TEACHBACK_REVIEW.md: final verdict must be PASS")
        for root in PUBLIC_CONCEPT_ROOTS:
            if f"docs/{root}/**" not in review:
                errors.append(
                    f"TEACHBACK_REVIEW.md: reviewed scope must include docs/{root}/**"
                )

    for path in DOCS.rglob("*.md"):
        text = path.read_text(encoding="utf-8")
        if front_matter(text).get("normative") != "false":
            continue
        for line_number, keyword in explanatory_normative_keywords(text):
            errors.append(
                f"{path.relative_to(ROOT)}:{line_number}: explanatory prose "
                f"must not introduce the normative keyword {keyword}"
            )


def requirement_definitions() -> dict[str, list[tuple[Path, str | None]]]:
    spec_root = DOCS / "reference" / "specification"
    result: dict[str, list[tuple[Path, str | None]]] = {}
    for path in spec_root.glob("*.md"):
        text = path.read_text(encoding="utf-8")
        for match in REQUIREMENT_DEFINITION_RE.finditer(text):
            result.setdefault(match.group("id"), []).append(
                (path, match.group("anchor"))
            )
    return result


def requirement_ids() -> set[str]:
    return set(requirement_definitions())


def load_scenarios(errors: list[str]) -> tuple[dict[str, dict[str, Any]], set[str]]:
    """Validate scenarios while treating only requirement cases as coverage."""

    path = CONFORMANCE / "SCENARIO_CATALOG.json"
    if not path.exists():
        errors.append("missing docs/reference/conformance/SCENARIO_CATALOG.json")
        return {}, set()
    document = load_json(path)
    items = document.get("scenarios")
    if not isinstance(items, list):
        errors.append("SCENARIO_CATALOG.json: scenarios must be an array")
        return {}, set()

    known_requirements = requirement_ids()
    legacy_by_id: dict[str, dict[str, Any]] = {}
    for index, item in enumerate(items):
        if not isinstance(item, dict):
            errors.append(f"SCENARIO_CATALOG.json item {index}: must be an object")
            continue
        scenario_id = item.get("id")
        if not isinstance(scenario_id, str) or not scenario_id.startswith("WF-SCENARIO-"):
            errors.append(f"SCENARIO_CATALOG.json item {index}: invalid scenario id")
            continue
        if scenario_id in legacy_by_id:
            errors.append(f"SCENARIO_CATALOG.json: duplicate scenario id {scenario_id}")
        legacy_by_id[scenario_id] = item
        if "requirement_refs" in item:
            errors.append(
                f"{scenario_id}: requirement_refs is a misleading bulk coverage claim; "
                "use related_requirement_refs for context and requirement_cases for evidence"
            )
        refs = item.get("related_requirement_refs", [])
        if not isinstance(refs, list):
            errors.append(f"{scenario_id}: related_requirement_refs must be an array")
        else:
            unknown = sorted(set(refs) - known_requirements)
            if unknown:
                errors.append(
                    f"{scenario_id}: unknown related requirement refs: {', '.join(unknown)}"
                )

    cases = document.get("requirement_cases")
    if not isinstance(cases, list):
        errors.append("SCENARIO_CATALOG.json: requirement_cases must be an array")
        cases = []
    cases_by_id: dict[str, dict[str, Any]] = {}
    assertion_ids: set[str] = set()
    covered_requirements: set[str] = set()
    for index, case in enumerate(cases):
        owner = f"SCENARIO_CATALOG.json requirement case {index}"
        if not isinstance(case, dict):
            errors.append(f"{owner}: must be an object")
            continue
        scenario_id = case.get("id")
        assertion_id = case.get("assertion_id")
        requirement_id = case.get("requirement_id")
        if not isinstance(scenario_id, str) or not scenario_id.startswith(
            "WF-SCENARIO-EVIDENCE-"
        ):
            errors.append(f"{owner}: invalid requirement-scoped scenario id")
            continue
        if scenario_id in cases_by_id:
            errors.append(f"SCENARIO_CATALOG.json: duplicate requirement case {scenario_id}")
        cases_by_id[scenario_id] = case
        if not isinstance(assertion_id, str) or not assertion_id.startswith("WF-ASSERT-"):
            errors.append(f"{scenario_id}: invalid assertion_id")
        elif assertion_id in assertion_ids:
            errors.append(f"SCENARIO_CATALOG.json: duplicate assertion_id {assertion_id}")
        else:
            assertion_ids.add(assertion_id)
        if requirement_id not in known_requirements:
            errors.append(f"{scenario_id}: unknown requirement_id {requirement_id}")
        else:
            covered_requirements.add(requirement_id)
        if case.get("kind") not in {"acceptance", "failure"}:
            errors.append(f"{scenario_id}: kind must be acceptance or failure")
        if case.get("level") not in {"L1", "L2"}:
            errors.append(f"{scenario_id}: level must be L1 or L2")
        for field in ("given", "when", "observe", "expect"):
            value = case.get(field)
            if not isinstance(value, str) or len(re.findall(r"\b[\w-]+\b", value)) < 8:
                errors.append(
                    f"{scenario_id}: {field} must be a substantive requirement-scoped sentence"
                )
    uncovered = sorted(known_requirements - covered_requirements)
    if uncovered:
        errors.append(
            "SCENARIO_CATALOG.json: requirements without a requirement-scoped "
            "acceptance or failure case: " + ", ".join(uncovered)
        )

    inventory_path = CONFORMANCE / "index.md"
    if not inventory_path.exists():
        errors.append("missing docs/reference/conformance/index.md")
    else:
        inventory_ids = re.findall(
            r"^\| `(WF-SCENARIO-[^`]+)` \|",
            inventory_path.read_text(encoding="utf-8"),
            re.MULTILINE,
        )
        duplicate_inventory_ids = sorted(
            scenario_id
            for scenario_id in set(inventory_ids)
            if inventory_ids.count(scenario_id) > 1
        )
        if duplicate_inventory_ids:
            errors.append(
                "conformance scenario inventory contains duplicates: "
                + ", ".join(duplicate_inventory_ids)
            )
        missing_inventory_ids = sorted(set(legacy_by_id) - set(inventory_ids))
        extra_inventory_ids = sorted(set(inventory_ids) - set(legacy_by_id))
        if missing_inventory_ids:
            errors.append(
                "conformance scenario inventory is missing: "
                + ", ".join(missing_inventory_ids)
            )
        if extra_inventory_ids:
            errors.append(
                "conformance scenario inventory has unknown IDs: "
                + ", ".join(extra_inventory_ids)
            )
    return cases_by_id, known_requirements


def schema_registry(errors: list[str]) -> tuple[Registry, dict[str, dict[str, Any]]]:
    registry = Registry()
    schemas: dict[str, dict[str, Any]] = {}
    paths = sorted(SCHEMAS.glob("*.schema.json")) + sorted(
        CONTRACT_FIXTURES.glob("*.schema.json")
    )
    seen_ids: dict[str, Path] = {}
    for path in paths:
        schema = load_json(path)
        try:
            Draft202012Validator.check_schema(schema)
        except Exception as exc:  # jsonschema exposes several validation exceptions
            errors.append(f"{path.relative_to(ROOT)}: invalid JSON Schema: {exc}")
            continue
        schema_id = schema.get("$id")
        if not schema_id:
            errors.append(f"{path.relative_to(ROOT)}: schema has no $id")
            continue
        if schema_id in seen_ids:
            errors.append(
                f"{path.relative_to(ROOT)}: duplicate $id {schema_id} also used by "
                f"{seen_ids[schema_id].relative_to(ROOT)}"
            )
            continue
        seen_ids[schema_id] = path
        schemas[path.name] = schema
        registry = registry.with_resource(schema_id, Resource.from_contents(schema))
    if not schemas:
        errors.append("no JSON Schemas found")
    return registry, schemas


def check_fixtures(
    registry: Registry,
    schemas: dict[str, dict[str, Any]],
    errors: list[str],
) -> None:
    map_path = CONFORMANCE / "fixture-validation.json"
    if not map_path.exists():
        errors.append("missing docs/reference/conformance/fixture-validation.json")
        return
    mapping = load_json(map_path)
    for entry in mapping.get("fixtures", []):
        fixture_path = ROOT / entry["path"]
        schema_name = entry["schema"]
        mode = entry.get("mode", "document")
        if not fixture_path.is_file():
            errors.append(f"missing fixture: {entry['path']}")
            continue
        if schema_name not in schemas:
            errors.append(f"unknown schema {schema_name} for {entry['path']}")
            continue
        instance = load_json(fixture_path)
        instances = instance if mode == "array-items" else [instance]
        if mode == "array-items" and not isinstance(instance, list):
            errors.append(f"{entry['path']}: array-items mode requires a JSON array")
            continue
        validator = Draft202012Validator(
            schemas[schema_name], registry=registry, format_checker=FormatChecker()
        )
        for index, item in enumerate(instances):
            suffix = f" item {index}" if mode == "array-items" else ""
            for problem in validator.iter_errors(item):
                location = "/".join(str(part) for part in problem.absolute_path)
                errors.append(
                    f"{entry['path']}{suffix} at {location or '<root>'}: {problem.message}"
                )
            check_failure_chain_bounds(
                item,
                f"{entry['path']}{suffix}",
                errors,
            )


def check_schema_guards(
    registry: Registry,
    schemas: dict[str, dict[str, Any]],
    errors: list[str],
) -> None:
    """Prove that important status discriminators reject contradictory records."""

    def validator(name: str) -> Draft202012Validator:
        return Draft202012Validator(
            schemas[name], registry=registry, format_checker=FormatChecker()
        )

    def expect_invalid(name: str, instance: Any, label: str) -> None:
        if validator(name).is_valid(instance):
            errors.append(f"{name}: accepted forbidden case: {label}")

    tool_outcome = load_json(FIXTURES / "tool-outcome-create.json")
    failure = load_json(FIXTURES / "failure.json")
    manifest = load_json(FIXTURES / "manifest.json")
    templated_scope_manifest = deepcopy(manifest)
    templated_scope_manifest["tools"][0]["resource_scopes"] = [
        "repository:{repository}"
    ]
    if not validator("graph-manifest.schema.json").is_valid(templated_scope_manifest):
        errors.append("graph-manifest.schema.json: rejects a canonical resource scope template")
    graph_category_omitted = deepcopy(manifest)
    graph_category_omitted["contracts"][0]["contract_id"] = (
        "acme/contract/evidence-search/input/v1"
    )
    expect_invalid(
        "graph-manifest.schema.json",
        graph_category_omitted,
        "graph contract ID with its category omitted",
    )
    flattened_tool_owner = deepcopy(manifest)
    tool_contract = next(
        contract
        for contract in flattened_tool_owner["contracts"]
        if contract.get("kind") == "tool_input"
    )
    tool_contract["contract_id"] = "acme/contract/tool/issues-create/input/v1"
    expect_invalid(
        "graph-manifest.schema.json",
        flattened_tool_owner,
        "tool contract ID with namespace and name flattened",
    )
    resolved_scope_with_placeholder = deepcopy(tool_outcome)
    resolved_scope_with_placeholder["resource_scopes"] = ["issues:{repository}"]
    expect_invalid(
        "tool-outcome.schema.json",
        resolved_scope_with_placeholder,
        "resolved resource scope containing a placeholder",
    )
    resolved_scope_with_lower_hex = deepcopy(tool_outcome)
    resolved_scope_with_lower_hex["resource_scopes"] = ["issues:acme%2fwayfoundry"]
    expect_invalid(
        "tool-outcome.schema.json",
        resolved_scope_with_lower_hex,
        "resolved resource scope containing lower-case percent encoding",
    )
    resolved_scope_with_encoded_unreserved = deepcopy(tool_outcome)
    resolved_scope_with_encoded_unreserved["resource_scopes"] = ["issues:%41cme/wayfoundry"]
    expect_invalid(
        "tool-outcome.schema.json",
        resolved_scope_with_encoded_unreserved,
        "resolved resource scope percent-encoding an unreserved byte",
    )
    resolved_scope_with_encoded_separator = deepcopy(tool_outcome)
    resolved_scope_with_encoded_separator["resource_scopes"] = ["issues:acme%2Fwayfoundry"]
    expect_invalid(
        "tool-outcome.schema.json",
        resolved_scope_with_encoded_separator,
        "resolved resource scope percent-encoding a path separator",
    )
    resolved_scope_with_dot_segment = deepcopy(tool_outcome)
    resolved_scope_with_dot_segment["resource_scopes"] = ["issues:acme/../wayfoundry"]
    expect_invalid(
        "tool-outcome.schema.json",
        resolved_scope_with_dot_segment,
        "resolved resource scope containing a dot segment",
    )
    mixed_pure_effects = deepcopy(tool_outcome)
    mixed_pure_effects["effects"] = ["pure", "read"]
    expect_invalid(
        "tool-outcome.schema.json",
        mixed_pure_effects,
        "effect set that combines pure with another effect",
    )
    reversed_destroy_effects = deepcopy(tool_outcome)
    reversed_destroy_effects["effects"] = ["destroy", "write"]
    expect_invalid(
        "tool-outcome.schema.json",
        reversed_destroy_effects,
        "effect set outside canonical order",
    )
    non_string_detail = deepcopy(failure)
    non_string_detail.setdefault("details", {})["attempt"] = 1
    expect_invalid(
        "failure.schema.json",
        non_string_detail,
        "failure detail with a non-string value",
    )
    too_many_details = deepcopy(failure)
    too_many_details["details"] = {f"detail_{index}": "safe" for index in range(33)}
    expect_invalid(
        "failure.schema.json",
        too_many_details,
        "failure with more than 32 detail entries",
    )
    contradictory_ok = deepcopy(tool_outcome)
    contradictory_ok["failure"] = failure
    expect_invalid("tool-outcome.schema.json", contradictory_ok, "ok with failure")

    contradictory_empty = deepcopy(tool_outcome)
    contradictory_empty["status"] = "empty"
    expect_invalid("tool-outcome.schema.json", contradictory_empty, "empty with output")

    contradictory_failed = deepcopy(tool_outcome)
    contradictory_failed["status"] = "failed"
    contradictory_failed.pop("output", None)
    expect_invalid("tool-outcome.schema.json", contradictory_failed, "failed without failure")

    contradictory_unknown = deepcopy(tool_outcome)
    contradictory_unknown["status"] = "unknown"
    contradictory_unknown.pop("output", None)
    contradictory_unknown["failure"] = failure
    contradictory_unknown["retry"]["may_retry_automatically"] = True
    expect_invalid(
        "tool-outcome.schema.json",
        contradictory_unknown,
        "unknown with automatic retry",
    )

    unsafe_retry = deepcopy(tool_outcome)
    unsafe_retry["retry"]["policy"] = "safe_retry"
    expect_invalid("tool-outcome.schema.json", unsafe_retry, "safe_retry with write effect")

    approval = load_json(FIXTURES / "approval-record.json")
    mismatched_approval = deepcopy(approval)
    mismatched_approval["decision"]["status"] = "rejected"
    expect_invalid(
        "approval-record.schema.json",
        mismatched_approval,
        "record and decision status disagree",
    )

    events = load_json(FIXTURES / "events.json")
    offset_timestamp = deepcopy(events[0])
    offset_timestamp["occurred_at"] = "2026-11-21T09:00:00-06:00"
    expect_invalid(
        "event-envelope.schema.json",
        offset_timestamp,
        "timestamp with a non-Z offset",
    )
    trailing_zero_timestamp = deepcopy(events[0])
    trailing_zero_timestamp["occurred_at"] = "2026-11-21T15:00:00.120Z"
    expect_invalid(
        "event-envelope.schema.json",
        trailing_zero_timestamp,
        "timestamp with a trailing fractional zero",
    )
    canonical_fraction_timestamp = deepcopy(events[0])
    canonical_fraction_timestamp["occurred_at"] = "2026-11-21T15:00:00.12Z"
    if not validator("event-envelope.schema.json").is_valid(canonical_fraction_timestamp):
        errors.append("event-envelope.schema.json: rejects a canonical fractional timestamp")
    allowed = deepcopy(next(event for event in events if event.get("type") == "tool.authorization_decided"))
    allowed["data"]["matched_rule_id"] = None
    expect_invalid(
        "event-envelope.schema.json",
        allowed,
        "allowed authorization without a matched rule",
    )

    model_completed = deepcopy(next(event for event in events if event.get("type") == "model.completed"))
    model_completed["data"]["usage"]["source"] = "unavailable"
    expect_invalid(
        "event-envelope.schema.json",
        model_completed,
        "unavailable model usage with numeric values",
    )
    model_completed["data"]["usage"].update(
        input_tokens=None, output_tokens=None, cost_microunits=None
    )
    if not validator("event-envelope.schema.json").is_valid(model_completed):
        errors.append("event-envelope.schema.json: rejects explicit unavailable model usage")
    model_without_call = deepcopy(model_completed)
    model_without_call["execution"].pop("model_call_id", None)
    expect_invalid(
        "event-envelope.schema.json",
        model_without_call,
        "model completion without a durable model_call_id",
    )

    system_decision = deepcopy(next(event for event in events if event.get("type") == "approval.decided"))
    system_decision["data"].update(
        status="expired",
        source="runtime",
        resume_id=None,
        principal=None,
        policy_digest=None,
        authorization_rule_id=None,
        reason="The persisted approval deadline elapsed.",
    )
    if not validator("event-envelope.schema.json").is_valid(system_decision):
        errors.append("event-envelope.schema.json: rejects a runtime expiry without a fabricated principal")

    application = load_closed_yaml(SOURCE_FIXTURE / "config" / "application.yaml")
    l1_application = deepcopy(application)
    l1_application["durability"] = "L1"
    l1_application.pop("storage", None)
    if not validator("application-config.schema.json").is_valid(l1_application):
        errors.append(
            "application-config.schema.json: rejects L1 with the implicit in-memory storage pair"
        )
    l1_with_configured_storage = deepcopy(l1_application)
    l1_with_configured_storage["storage"] = deepcopy(application["storage"])
    expect_invalid(
        "application-config.schema.json",
        l1_with_configured_storage,
        "L1 application with a configured persistent storage pair",
    )
    l2_without_storage = deepcopy(application)
    l2_without_storage.pop("storage", None)
    if not validator("application-config.schema.json").is_valid(l2_without_storage):
        errors.append(
            "application-config.schema.json: rejects L2 with the integrated storage default"
        )
    inherited_l1_storage = merge_configuration(
        application,
        {"schema_version": "0.1.0-draft", "durability": "L1"},
    )
    expect_invalid(
        "application-config.schema.json",
        inherited_l1_storage,
        "merged L1 configuration that inherits explicit L2 storage",
    )
    legacy_storage_uri = deepcopy(application)
    legacy_storage_uri["storage"] = {
        "metadata": "postgres://user:password@db.example/runtime?sslmode=disable",
        "artifacts": "object://access:secret@objects.example/bucket?token=secret",
    }
    expect_invalid(
        "application-config.schema.json",
        legacy_storage_uri,
        "storage connection URIs with embedded credentials and query parameters",
    )
    mixed_storage_pair = deepcopy(application)
    mixed_storage_pair["storage"]["artifacts"] = {
        "kind": "object",
        "host": "objects.example",
        "port": 443,
        "bucket": "wayfoundry-runs",
        "prefix": "production/artifacts",
        "region": "us-central-1",
        "addressing_style": "virtual_hosted",
        "access_key_id_ref": "secret://production/object-access-key-id",
        "secret_access_key_ref": "secret://production/object-secret-access-key",
        "tls": {"mode": "verify_full"},
        "encryption": {"mode": "provider_managed"},
    }
    expect_invalid(
        "application-config.schema.json",
        mixed_storage_pair,
        "SQLite metadata paired with object artifacts",
    )
    production_storage = deepcopy(application)
    production_storage["storage"] = {
        "metadata": {
            "kind": "postgres",
            "host": "db.internal.example",
            "port": 5432,
            "database": "wayfoundry",
            "username": "wayfoundry_runtime",
            "password_ref": "secret://production/postgres-password",
            "tls": {
                "mode": "verify_full",
                "ca_certificate_ref": "secret://production/internal-ca",
            },
        },
        "artifacts": {
            "kind": "object",
            "host": "objects.internal.example",
            "port": 443,
            "bucket": "wayfoundry-runs",
            "prefix": "production/artifacts",
            "region": "us-central-1",
            "addressing_style": "virtual_hosted",
            "access_key_id_ref": "secret://production/object-access-key-id",
            "secret_access_key_ref": "secret://production/object-secret-access-key",
            "tls": {
                "mode": "verify_full",
                "ca_certificate_ref": "secret://production/internal-ca",
            },
            "encryption": {
                "mode": "customer_provided",
                "key_ref": "secret://production/object-encryption-key",
            },
        },
    }
    if not validator("application-config.schema.json").is_valid(production_storage):
        errors.append("application-config.schema.json: rejects the complete production storage pair")
    embedded_locator_secret = deepcopy(production_storage)
    embedded_locator_secret["storage"]["metadata"]["host"] = "user@db.example?password=secret"
    expect_invalid(
        "application-config.schema.json",
        embedded_locator_secret,
        "storage host containing URI user information and a query secret",
    )
    inline_password = deepcopy(production_storage)
    inline_password["storage"]["metadata"]["password"] = "plain-secret"
    expect_invalid(
        "application-config.schema.json",
        inline_password,
        "inline PostgreSQL password",
    )
    insecure_tls = deepcopy(production_storage)
    insecure_tls["storage"]["metadata"]["tls"]["mode"] = "disable"
    expect_invalid(
        "application-config.schema.json",
        insecure_tls,
        "disabled PostgreSQL TLS verification",
    )
    missing_customer_key = deepcopy(production_storage)
    missing_customer_key["storage"]["artifacts"]["encryption"].pop("key_ref")
    expect_invalid(
        "application-config.schema.json",
        missing_customer_key,
        "customer-provided object encryption without a key reference",
    )
    partial_storage_overlay = {
        "schema_version": "0.1.0-draft",
        "storage": {"metadata": {"kind": "sqlite", "path": "var/runtime.db"}},
    }
    expect_invalid(
        "environment-config.schema.json",
        partial_storage_overlay,
        "partial storage overlay that omits the artifact backend",
    )
    l1_storage_overlay = {
        "schema_version": "0.1.0-draft",
        "durability": "L1",
        "storage": deepcopy(application["storage"]),
    }
    expect_invalid(
        "environment-config.schema.json",
        l1_storage_overlay,
        "L1 environment overlay that also configures persistent storage",
    )
    insecure_adapter_endpoint = deepcopy(application)
    insecure_adapter_endpoint["adapters"]["search/code/v1"]["endpoint"] = (
        "http://user:secret@search.example.invalid/code?token=secret#fragment"
    )
    expect_invalid(
        "application-config.schema.json",
        insecure_adapter_endpoint,
        "tool adapter endpoint with non-TLS scheme, user information, query, and fragment",
    )
    insecure_model_endpoint = deepcopy(application)
    insecure_model_endpoint["model_providers"]["configured_provider"]["endpoint"] = (
        "https://models.example.invalid/invoke?api_key=secret"
    )
    expect_invalid(
        "application-config.schema.json",
        insecure_model_endpoint,
        "model provider endpoint carrying a query credential",
    )
    provider_overlay = {
        "schema_version": "0.1.0-draft",
        "model_providers": {
            "configured_provider": {
                "endpoint": "https://models.production.example/v1",
                "credential": "secret://production/models",
                "timeout": "20s",
            }
        },
    }
    if not validator("environment-config.schema.json").is_valid(provider_overlay):
        errors.append("environment-config.schema.json: rejects a closed model-provider overlay")
    legacy_implementation = deepcopy(application)
    legacy_implementation["model_providers"]["configured_provider"]["implementation"] = (
        "configured_provider_v1"
    )
    expect_invalid(
        "application-config.schema.json",
        legacy_implementation,
        "free-form model-provider implementation selector",
    )
    ambiguous_adapter_key = deepcopy(application)
    ambiguous_adapter_key["adapters"]["search_code"] = ambiguous_adapter_key[
        "adapters"
    ].pop("search/code/v1")
    expect_invalid(
        "application-config.schema.json",
        ambiguous_adapter_key,
        "flattened adapter key that is not the semantic tool path",
    )

    projection = load_json(FIXTURES / "run-projection.json")
    empty_with_output = deepcopy(projection)
    empty_with_output["terminal"]["status"] = "empty"
    expect_invalid(
        "run-projection.schema.json",
        empty_with_output,
        "empty terminal with output",
    )
    empty_attempt = deepcopy(projection)
    empty_attempt["attempts"][0]["result"] = "empty"
    if not validator("run-projection.schema.json").is_valid(empty_attempt):
        errors.append("run-projection.schema.json: attempt result rejects empty")
    cancelled_projection = deepcopy(projection)
    cancelled_projection["status"] = "cancelled"
    cancelled_projection["terminal"] = {"status": "cancelled"}
    if not validator("run-projection.schema.json").is_valid(cancelled_projection):
        errors.append("run-projection.schema.json: rejects a cancelled terminal without output or failure")
    cancelled_with_output = deepcopy(cancelled_projection)
    cancelled_with_output["terminal"]["output"] = projection["terminal"]["output"]
    expect_invalid(
        "run-projection.schema.json",
        cancelled_with_output,
        "cancelled terminal with output",
    )
    cancelled_with_failure = deepcopy(cancelled_projection)
    cancelled_with_failure["terminal"]["failure"] = failure
    expect_invalid(
        "run-projection.schema.json",
        cancelled_with_failure,
        "cancelled terminal with failure",
    )

    events = load_json(FIXTURES / "events.json")
    missing_payload_field = deepcopy(events[0])
    missing_payload_field["data"].pop("definition_digest", None)
    expect_invalid(
        "event-envelope.schema.json",
        missing_payload_field,
        "run.created without definition_digest",
    )
    unsafe_sequence = deepcopy(events[0])
    unsafe_sequence["sequence"] = IJSON_SAFE_INTEGER + 1
    expect_invalid(
        "event-envelope.schema.json",
        unsafe_sequence,
        "event sequence beyond the I-JSON interoperable range",
    )
    foreign_payload_field = deepcopy(events[0])
    checkpoint_event = next(
        event for event in events if event.get("type") == "checkpoint.committed"
    )
    foreign_payload_field["data"]["checkpoint_id"] = checkpoint_event["data"]["checkpoint_id"]
    expect_invalid(
        "event-envelope.schema.json",
        foreign_payload_field,
        "run.created with checkpoint payload field",
    )
    route_without_key = deepcopy(
        next(
            event
            for event in events
            if event.get("type") == "edge.traversed"
            and event.get("data", {}).get("on") == "route"
        )
    )
    route_without_key["data"].pop("route_key", None)
    expect_invalid(
        "event-envelope.schema.json",
        route_without_key,
        "route traversal without route_key",
    )
    nonroute_with_key = deepcopy(
        next(
            event
            for event in events
            if event.get("type") == "edge.traversed"
            and event.get("data", {}).get("on") != "route"
        )
    )
    nonroute_with_key["data"]["route_key"] = "create_issue"
    expect_invalid(
        "event-envelope.schema.json",
        nonroute_with_key,
        "non-route traversal with route_key",
    )

    recorded_value = deepcopy(
        next(event for event in events if event.get("type") == "node.started")
    )
    recorded_value["type"] = "node.value_recorded"
    recorded_value["data"] = {
        "key": "decision_time",
        "kind": "clock",
        "value_digest": "sha256:" + "12" * 32,
    }
    if not validator("event-envelope.schema.json").is_valid(recorded_value):
        errors.append("event-envelope.schema.json: rejects valid node.value_recorded payload")
    exposed_value = deepcopy(recorded_value)
    exposed_value["data"]["value"] = "2026-11-21T15:00:04Z"
    expect_invalid(
        "event-envelope.schema.json",
        exposed_value,
        "node.value_recorded exposes raw replay value",
    )

    nonterminal_node_completion = deepcopy(
        next(event for event in events if event.get("type") == "node.completed")
    )
    nonterminal_node_completion["data"]["status"] = "running"
    expect_invalid(
        "event-envelope.schema.json",
        nonterminal_node_completion,
        "node.completed with nonterminal status",
    )
    partial_node_without_failure = deepcopy(nonterminal_node_completion)
    partial_node_without_failure["data"]["status"] = "partially_completed"
    expect_invalid(
        "event-envelope.schema.json",
        partial_node_without_failure,
        "partially completed node without failure",
    )
    partial_node = deepcopy(partial_node_without_failure)
    partial_node["data"]["failure"] = failure
    if not validator("event-envelope.schema.json").is_valid(partial_node):
        errors.append("event-envelope.schema.json: rejects a partially completed node with failure")
    nonterminal_graph_completion = deepcopy(
        next(event for event in events if event.get("type") == "graph.completed")
    )
    nonterminal_graph_completion["data"]["status"] = "waiting_approval"
    expect_invalid(
        "event-envelope.schema.json",
        nonterminal_graph_completion,
        "graph.completed with nonterminal status",
    )
    failed_graph_without_failure = deepcopy(nonterminal_graph_completion)
    failed_graph_without_failure["data"]["status"] = "failed"
    expect_invalid(
        "event-envelope.schema.json",
        failed_graph_without_failure,
        "failed graph.completed without failure",
    )

    envelope = schemas["event-envelope.schema.json"]
    event_types = set(envelope["properties"]["type"]["enum"])
    discriminated = {
        rule["if"]["properties"]["type"]["const"]
        for rule in envelope.get("allOf", [])
        if "const" in rule.get("if", {}).get("properties", {}).get("type", {})
    }
    if event_types != discriminated:
        errors.append(
            "event-envelope.schema.json: every closed event type must have exactly one payload discriminator"
        )

    checkpoints = load_json(FIXTURES / "checkpoints.json")
    if checkpoints and checkpoints[0].get("scheduler"):
        scheduler_attempts = checkpoints[0]["scheduler"]["node_attempts"]
        succeeded_attempt = next(
            attempt for attempt in scheduler_attempts
            if attempt.get("status") == "succeeded"
        )
        ready_attempt = next(
            attempt for attempt in scheduler_attempts
            if attempt.get("status") == "ready"
        )
        missing_result = deepcopy(checkpoints[0])
        next(
            attempt for attempt in missing_result["scheduler"]["node_attempts"]
            if attempt.get("node_attempt_id") == succeeded_attempt.get("node_attempt_id")
        ).pop("result_state", None)
        expect_invalid(
            "checkpoint.schema.json",
            missing_result,
            "succeeded state-producing node attempt without result_state",
        )
        premature_result = deepcopy(checkpoints[0])
        next(
            attempt for attempt in premature_result["scheduler"]["node_attempts"]
            if attempt.get("node_attempt_id") == ready_attempt.get("node_attempt_id")
        )["result_state"] = deepcopy(succeeded_attempt["result_state"])
        expect_invalid(
            "checkpoint.schema.json",
            premature_result,
            "ready node attempt with terminal result_state",
        )


class StrictConfigLoader(yaml.SafeLoader):
    """Safe YAML loader that also rejects duplicate mapping keys."""

    def construct_mapping(self, node: yaml.MappingNode, deep: bool = False) -> dict[Any, Any]:
        result: dict[Any, Any] = {}
        for key_node, value_node in node.value:
            key = self.construct_object(key_node, deep=deep)
            if key in result:
                raise ConstructorError("while constructing a mapping", node.start_mark, f"duplicate key {key!r}", key_node.start_mark)
            result[key] = self.construct_object(value_node, deep=deep)
        return result


def load_closed_yaml(path: Path) -> Any:
    """Load the deliberately small, alias-free configuration YAML profile."""
    source = path.read_text(encoding="utf-8")
    for token in yaml.scan(source):
        if isinstance(token, (AliasToken, AnchorToken, TagToken)):
            raise ValueError("anchors, aliases, and explicit tags are forbidden")
    return yaml.load(source, Loader=StrictConfigLoader)


def merge_configuration(base: Any, overlay: Any, path: tuple[str, ...] = ()) -> Any:
    """Apply typed merging; the closed storage pair is one replace-only field."""
    if not isinstance(base, dict) or not isinstance(overlay, dict):
        return deepcopy(overlay)
    result = deepcopy(base)
    for key, value in overlay.items():
        child_path = (*path, key)
        if child_path == ("storage",):
            result[key] = deepcopy(value)
        elif path in {("adapters",), ("model_providers",)}:
            result[key] = deepcopy(value)
        else:
            result[key] = (
                merge_configuration(result[key], value, child_path)
                if key in result
                else deepcopy(value)
            )
    return result


def check_config_fixtures(
    registry: Registry,
    schemas: dict[str, dict[str, Any]],
    errors: list[str],
) -> None:
    config_dir = SOURCE_FIXTURE / "config"
    entries = [
        (config_dir / "application.yaml", "application-config.schema.json"),
        (config_dir / "models.yaml", "models-config.schema.json"),
        (config_dir / "policies.yaml", "policies-config.schema.json"),
    ]
    environment_dir = config_dir / "environments"
    if environment_dir.is_dir():
        entries.extend((path, "environment-config.schema.json") for path in sorted(environment_dir.glob("*.yaml")))
    for path, schema_name in entries:
        if not path.is_file():
            errors.append(f"missing configuration fixture: {path.relative_to(ROOT)}")
            continue
        try:
            instance = load_closed_yaml(path)
        except Exception as exc:
            errors.append(f"{path.relative_to(ROOT)}: invalid closed YAML: {exc}")
            continue
        validator = Draft202012Validator(schemas[schema_name], registry=registry, format_checker=FormatChecker())
        for problem in validator.iter_errors(instance):
            location = "/".join(str(part) for part in problem.absolute_path)
            errors.append(f"{path.relative_to(ROOT)} at {location or '<root>'}: {problem.message}")


def source_digest_projection() -> list[dict[str, str]]:
    """Return the exact application-source projection from WF-MANIFEST-030."""
    return [
        {
            "path": path.relative_to(SOURCE_FIXTURE).as_posix(),
            "content_digest": normalized_file_digest(path),
        }
        for path in sorted(
            SOURCE_FIXTURE.glob("app/**/*.go"),
            key=lambda candidate: candidate.relative_to(SOURCE_FIXTURE).as_posix(),
        )
    ]


def prompt_digest_projection() -> list[dict[str, str]]:
    """Return the exact prompt projection from WF-MANIFEST-034."""
    return [
        {
            "path": path.relative_to(SOURCE_FIXTURE).as_posix(),
            "content_digest": normalized_file_digest(path),
        }
        for path in sorted(
            SOURCE_FIXTURE.glob("app/**/prompt_*.md.tmpl"),
            key=lambda candidate: candidate.relative_to(SOURCE_FIXTURE).as_posix(),
        )
    ]


def configuration_digest_projection() -> dict[str, Any]:
    """Build the exact selected-development configuration projection."""
    config_dir = SOURCE_FIXTURE / "config"
    application = load_closed_yaml(config_dir / "application.yaml")
    environment = load_closed_yaml(config_dir / "environments" / "development.yaml")
    return {
        "application": merge_configuration(application, environment),
        "models": load_closed_yaml(config_dir / "models.yaml"),
        "policies": load_closed_yaml(config_dir / "policies.yaml"),
        "environment": environment,
    }


def check_configuration_bindings(manifest: dict[str, Any], errors: list[str]) -> None:
    """Check closed storage, model-provider, and policy joins across golden files."""
    config_dir = SOURCE_FIXTURE / "config"
    application = load_closed_yaml(config_dir / "application.yaml")
    models = load_closed_yaml(config_dir / "models.yaml")
    policies = load_closed_yaml(config_dir / "policies.yaml")

    declared_profiles = {
        profile
        for graph in manifest.get("graphs", [])
        for profile in graph.get("declared_models", [])
    }
    profiles = models.get("profiles", {})
    if declared_profiles != set(profiles):
        errors.append("configuration: model profiles must exactly match manifest declarations")
    required_providers = {
        profile.get("provider")
        for name, profile in profiles.items()
        if name in declared_profiles and isinstance(profile, dict)
    }
    configured_providers = set(application.get("model_providers", {}))
    if required_providers != configured_providers:
        errors.append("configuration: model provider keys must be exact, bound, and used")

    expected_adapter_keys: set[str] = set()
    for tool in manifest.get("tools", []):
        if tool.get("effects") == ["pure"]:
            continue
        source_path = tool.get("source", {}).get("path", "")
        parts = source_path.split("/")
        if (
            len(parts) != 6
            or parts[:2] != ["app", "tools"]
            or parts[-1] != "tool.go"
        ):
            errors.append(
                f"configuration: cannot derive adapter key from tool source {source_path!r}"
            )
            continue
        expected_adapter_keys.add("/".join(parts[2:5]))
    configured_adapter_keys = set(application.get("adapters", {}))
    if expected_adapter_keys != configured_adapter_keys:
        errors.append(
            "configuration: adapter keys must exactly match non-pure semantic tool paths"
        )

    resolved_application = configuration_digest_projection()["application"]
    expected_local_storage = {
        "metadata": {
            "kind": "sqlite",
            "path": "var/wayfoundry/development.db",
        },
        "artifacts": {
            "kind": "filesystem",
            "root": "var/wayfoundry/development-artifacts",
        },
    }
    if resolved_application.get("storage") != expected_local_storage:
        errors.append(
            "configuration: development storage overlay must replace the complete closed local pair"
        )

    replacement_probe = merge_configuration(
        {
            "limits": {"model_calls": 32, "tool_calls": 64},
            "storage": application.get("storage"),
            "adapters": {
                "search/code/v1": {
                    "endpoint": "https://search.example.invalid/code",
                    "credential": "secret://example/search",
                    "timeout": "30s",
                },
            },
            "model_providers": {
                "configured_provider": {
                    "endpoint": "https://models.example.invalid",
                    "credential": "secret://example/models",
                    "timeout": "30s",
                },
            },
        },
        {
            "limits": {"model_calls": 4},
            "adapters": {"search/code/v1": {"timeout": "5s"}},
            "model_providers": {"configured_provider": {"timeout": "5s"}},
        },
    )
    if replacement_probe.get("limits") != {"model_calls": 4, "tool_calls": 64}:
        errors.append("configuration: limits overlay must merge by named scalar")
    if replacement_probe.get("adapters", {}).get("search/code/v1") != {
        "timeout": "5s"
    }:
        errors.append("configuration: adapter overlay must remove omitted optional fields")
    if replacement_probe.get("model_providers", {}).get("configured_provider") != {
        "timeout": "5s"
    }:
        errors.append("configuration: model-provider overlay must remove omitted optional fields")

    rule_ids = [
        rule.get("rule_id")
        for rule in policies.get("authorization", {}).get("grants", [])
    ] + [
        rule.get("rule_id")
        for rule in policies.get("approval", {}).get("rules", [])
    ]
    if len(rule_ids) != len(set(rule_ids)):
        errors.append("policies.yaml: rule_id values must be globally unique")

    registry_text = (
        SOURCE_FIXTURE / "internal" / "wayfoundrygen" / "registry.gen.go"
    ).read_text(encoding="utf-8")
    for provider in sorted(item for item in required_providers if isinstance(item, str)):
        if f'generated.BindModelProvider("{provider}",' not in registry_text:
            errors.append(f"registry.gen.go: missing generated provider binding {provider}")
    for adapter_key in sorted(expected_adapter_keys):
        if f'"{adapter_key}"' not in registry_text:
            errors.append(
                f"registry.gen.go: missing canonical adapter configuration key {adapter_key}"
            )
    for expected_surface in (
        "type BindingConfig struct",
        "ResolveBindingConfig",
        "generated.ResolveBindingConfig",
        "generated.AdapterBinding[",
        "generated.ProviderBinding[",
        "BindAdapterIssuesCreate",
        "BindProviderConfiguredProvider",
        "generated.BindAdapter",
        "generated.BindProvider",
        "generated.BindConfiguration",
    ):
        if expected_surface not in registry_text:
            errors.append(
                f"registry.gen.go: missing typed binding-configuration surface {expected_surface}"
            )

    bootstrap_text = (
        SOURCE_FIXTURE / "cmd" / "issue-triage" / "main.go"
    ).read_text(encoding="utf-8")
    for required_surface in (
        "storage.Config",
        "storage.SecretResolver",
        "storage.Backends",
        "storage.Open(ctx, configured, secrets)",
        "wayfoundrygen.BindingConfig",
        "bindings.BindAdapterIssuesCreate(",
        "bindings.BindAdapterSearchCode(",
        "bindings.BindAdapterSearchDocs(",
        "bindings.BindProviderConfiguredProvider(",
        "wayfoundrygen.Registry(",
    ):
        if required_surface not in bootstrap_text:
            errors.append(
                f"cmd/issue-triage/main.go: missing bootstrap assembly surface {required_surface}"
            )
    if not re.search(r"wayfoundrygen\.Registry\(\s*bindings,", bootstrap_text):
        errors.append(
            "cmd/issue-triage/main.go: Registry must receive BindingConfig first"
        )
    model_provider_path = (
        SOURCE_FIXTURE
        / "internal"
        / "modelproviders"
        / "configured_provider"
        / "provider.go"
    )
    if not model_provider_path.is_file():
        errors.append(
            "golden source: missing conventional configured_provider model implementation"
        )


def graph_definition_projection(graph: dict[str, Any]) -> dict[str, Any]:
    """Project one graph's execution semantics, excluding display/source metadata."""
    return {
        "graph_id": graph.get("graph_id"),
        "category": graph.get("category"),
        "major_version": graph.get("major_version"),
        "public_contract": graph.get("public_contract"),
        "input_schema": graph.get("input_schema"),
        "state_schema": graph.get("state_schema"),
        "output_schema": graph.get("output_schema"),
        "topology": graph.get("topology"),
        "nodes": [
            {key: value for key, value in node.items() if key not in {"description", "source"}}
            for node in graph.get("nodes", [])
        ],
        "edges": [
            {key: value for key, value in edge.items() if key != "label"}
            for edge in graph.get("edges", [])
        ],
        "parallel_groups": graph.get("parallel_groups"),
        "declared_graphs": graph.get("declared_graphs"),
        "declared_tools": graph.get("declared_tools"),
        "declared_models": graph.get("declared_models"),
        "limits": graph.get("limits"),
        "recovery": graph.get("recovery"),
    }


def tool_definition_projection(
    tool: dict[str, Any], contract_by_id: dict[str, dict[str, Any]]
) -> dict[str, Any]:
    """Return the exact WF-MANIFEST-024 per-tool digest projection."""
    input_contract = contract_by_id.get(tool.get("input_schema"), {})
    output_contract = contract_by_id.get(tool.get("output_schema"), {})
    return {
        "tool_id": tool.get("tool_id"),
        "major_version": tool.get("major_version"),
        "public_contract": tool.get("public_contract"),
        "input_contract": {
            "contract_id": input_contract.get("contract_id"),
            "digest": input_contract.get("digest"),
        },
        "output_contract": {
            "contract_id": output_contract.get("contract_id"),
            "digest": output_contract.get("digest"),
        },
        "effects": tool.get("effects"),
        "resource_scopes": tool.get("resource_scopes"),
        "approval_required": tool.get("approval_required"),
        "retry_policy": tool.get("retry_policy"),
    }


def definition_digest_projection(manifest: dict[str, Any]) -> dict[str, Any]:
    """Return the exact semantic manifest projection from WF-MANIFEST-028/029."""
    return {
        "runtime_spec_version": manifest.get("runtime_spec_version"),
        "core_spec_version": manifest.get("core_spec_version"),
        "core_source_commit": manifest.get("core_source_commit"),
        "application_id": manifest.get("application_id"),
        "prompt_digest": manifest.get("prompt_digest"),
        "configuration_digest": manifest.get("configuration_digest"),
        "graphs": [graph_definition_projection(graph) for graph in manifest.get("graphs", [])],
        "tools": [
            {
                "tool_id": tool.get("tool_id"),
                "tool_definition_digest": tool.get("tool_definition_digest"),
                "major_version": tool.get("major_version"),
                "public_contract": tool.get("public_contract"),
                "input_schema": tool.get("input_schema"),
                "output_schema": tool.get("output_schema"),
                "effects": tool.get("effects"),
                "resource_scopes": tool.get("resource_scopes"),
                "approval_required": tool.get("approval_required"),
                "retry_policy": tool.get("retry_policy"),
            }
            for tool in manifest.get("tools", [])
        ],
        "contracts": manifest.get("contracts", []),
    }


def validate_contract_instance(
    schema: dict[str, Any],
    registry: Registry,
    instance: Any,
    label: str,
    errors: list[str],
) -> None:
    validator = Draft202012Validator(
        schema, registry=registry, format_checker=FormatChecker()
    )
    for problem in validator.iter_errors(instance):
        location = "/".join(str(part) for part in problem.absolute_path)
        errors.append(f"{label} at {location or '<root>'}: {problem.message}")


def check_contract_schemas(
    manifest: dict[str, Any],
    registry: Registry,
    schemas: dict[str, dict[str, Any]],
    checkpoints: list[dict[str, Any]],
    projection: dict[str, Any],
    errors: list[str],
) -> None:
    """Resolve, pin, and exercise all application contract schemas."""
    application_schemas = {
        schema["$id"]: schema
        for name, schema in schemas.items()
        if (CONTRACT_FIXTURES / name).is_file()
    }
    if len(application_schemas) != 17:
        errors.append(
            f"contract fixtures: expected 17 self-contained schemas, found {len(application_schemas)}"
        )

    def check_refs(value: Any, owner: str) -> None:
        if isinstance(value, dict):
            reference = value.get("$ref")
            if isinstance(reference, str) and not reference.startswith("#"):
                errors.append(
                    f"{owner}: application contract $ref must be a same-document fragment: {reference}"
                )
            for child in value.values():
                check_refs(child, owner)
        elif isinstance(value, list):
            for child in value:
                check_refs(child, owner)

    for schema_ref, schema in application_schemas.items():
        check_refs(schema, schema_ref)

    expected_repository = {
        "type": "string",
        "minLength": 1,
        "maxLength": 255,
        "pattern": RESOURCE_NAME_PATTERN,
    }
    repository_schemas = 0
    for schema_ref, schema in application_schemas.items():
        repository = schema.get("properties", {}).get("repository")
        if repository is None:
            continue
        repository_schemas += 1
        if repository != expected_repository:
            errors.append(
                f"{schema_ref}: repository must use the exact one-or-two-segment "
                "WF-FILE-010 resource_name projection"
            )
    if repository_schemas != 9:
        errors.append(
            f"contract fixtures: expected 9 resource_name repository projections, found {repository_schemas}"
        )

    expected_uri_fields = {
        "urn:wayfoundry:contract:acme:tool:issues:create:output:v1": {
            "type": "string",
            "minLength": 1,
            "maxLength": 2048,
            "format": "uri",
        },
        "urn:wayfoundry:contract:acme:task:resolve-issue:state:v1": {
            "type": "string",
            "maxLength": 2048,
            "format": "uri",
        },
        "urn:wayfoundry:contract:acme:task:resolve-issue:output:v1": {
            "type": "string",
            "minLength": 1,
            "maxLength": 2048,
            "format": "uri",
        },
    }
    for schema_ref, expected_uri in expected_uri_fields.items():
        actual_uri = application_schemas.get(schema_ref, {}).get("properties", {}).get("url")
        if actual_uri != expected_uri:
            errors.append(
                f"{schema_ref}: url must use the exact wayfoundry.URI schema projection"
            )

    create_contract = (
        SOURCE_FIXTURE / "app" / "tools" / "issues" / "create" / "v1" / "contract.go"
    ).read_text(encoding="utf-8")
    resolve_contract = (
        SOURCE_FIXTURE / "app" / "tasks" / "resolve_issue" / "v1" / "contract.go"
    ).read_text(encoding="utf-8")
    required_uri = re.compile(
        r'\bURL\s+wayfoundry\.URI\s+`json:"url" validate:"required,max=2048"`'
    )
    optional_uri = re.compile(
        r'\bURL\s+\*wayfoundry\.URI\s+`json:"url,omitempty" validate:"omitempty,max=2048"`'
    )
    if len(required_uri.findall(create_contract)) != 1:
        errors.append("issues/create contract: Output.URL must use wayfoundry.URI")
    if len(required_uri.findall(resolve_contract)) != 1:
        errors.append("resolve_issue contract: Output.URL must use wayfoundry.URI")
    if len(optional_uri.findall(resolve_contract)) != 1:
        errors.append("resolve_issue contract: State.URL must use optional *wayfoundry.URI")
    if re.search(r"\bURL\s+\*?string\b", create_contract + "\n" + resolve_contract):
        errors.append("golden contracts: semantic URL fields must not use string or *string")

    manifest_contracts = manifest.get("contracts", [])
    manifest_refs = [contract.get("schema_ref") for contract in manifest_contracts]
    if len(manifest_refs) != len(set(manifest_refs)):
        errors.append("manifest contracts: schema_ref values must be unique")
    missing = sorted(set(manifest_refs) - set(application_schemas))
    extra = sorted(set(application_schemas) - set(manifest_refs))
    if missing:
        errors.append(f"manifest contracts: unresolved schema refs: {', '.join(missing)}")
    if extra:
        errors.append(f"contract fixtures: unreferenced schemas: {', '.join(extra)}")

    def derived_contract_id(
        definition_id: str, role: str, node_name: str | None = None
    ) -> str:
        parts = definition_id.split("/")
        if len(parts) < 4 or not re.fullmatch(r"v[1-9][0-9]*", parts[-1]):
            return ""
        owner = parts[1:-1]
        if node_name is not None:
            owner.append(node_name.replace("_", "-"))
        return "/".join([parts[0], "contract", *owner, role, parts[-1]])

    expected_contract_kinds: dict[str, str] = {}
    for graph in manifest.get("graphs", []):
        graph_id = graph.get("graph_id")
        if not isinstance(graph_id, str):
            continue
        for field, role, kind in (
            ("input_schema", "input", "graph_input"),
            ("state_schema", "state", "graph_state"),
            ("output_schema", "output", "graph_output"),
        ):
            expected_id = derived_contract_id(graph_id, role)
            expected_contract_kinds[expected_id] = kind
            if graph.get(field) != expected_id:
                errors.append(
                    f"{graph_id}: {field} must preserve its complete category/name owner path"
                )
        for node in graph.get("nodes", []):
            if node.get("kind") != "model":
                continue
            node_id = node.get("node_id")
            if not isinstance(node_id, str) or "#" not in node_id:
                continue
            node_name = node_id.split("#", 1)[1]
            for field, role, kind in (
                ("model_view_schema", "view", "model_view"),
                ("model_response_schema", "response", "model_response"),
            ):
                expected_id = derived_contract_id(graph_id, role, node_name)
                expected_contract_kinds[expected_id] = kind
                if node.get(field) != expected_id:
                    errors.append(
                        f"{node_id}: {field} must preserve the complete graph owner path and node"
                    )
    for tool in manifest.get("tools", []):
        tool_id = tool.get("tool_id")
        if not isinstance(tool_id, str):
            continue
        for field, role, kind in (
            ("input_schema", "input", "tool_input"),
            ("output_schema", "output", "tool_output"),
        ):
            expected_id = derived_contract_id(tool_id, role)
            expected_contract_kinds[expected_id] = kind
            if tool.get(field) != expected_id:
                errors.append(
                    f"{tool_id}: {field} must preserve its complete tool/namespace/name owner path"
                )

    actual_contract_kinds = {
        contract.get("contract_id"): contract.get("kind")
        for contract in manifest_contracts
    }
    missing_contract_ids = sorted(
        set(expected_contract_kinds) - set(actual_contract_kinds)
    )
    extra_contract_ids = sorted(
        set(actual_contract_kinds) - set(expected_contract_kinds)
    )
    if missing_contract_ids:
        errors.append(
            "manifest contracts: missing derived full-owner IDs: "
            + ", ".join(missing_contract_ids)
        )
    if extra_contract_ids:
        errors.append(
            "manifest contracts: unexpected or flattened IDs: "
            + ", ".join(str(item) for item in extra_contract_ids)
        )
    for contract_id, expected_kind in expected_contract_kinds.items():
        if actual_contract_kinds.get(contract_id) not in (None, expected_kind):
            errors.append(
                f"{contract_id}: kind must be {expected_kind} for its derived owner and role"
            )

    for contract in manifest_contracts:
        contract_id = contract.get("contract_id")
        schema_ref = contract.get("schema_ref")
        if isinstance(contract_id, str):
            parts = contract_id.split("/")
            expected_schema_ref = (
                "urn:wayfoundry:contract:"
                + ":".join([parts[0], *parts[2:]])
                if len(parts) >= 5 and parts[1] == "contract"
                else ""
            )
            if schema_ref != expected_schema_ref:
                errors.append(
                    f"{contract_id}: schema_ref must preserve every full-owner path segment"
                )
        schema = application_schemas.get(schema_ref)
        if schema is not None and contract.get("digest") != fixture_canonical_digest(schema):
            errors.append(
                f"{contract.get('contract_id')}: digest does not match its canonical schema document"
            )

    if not checkpoints:
        return
    latest_states = {
        state["state_contract_id"]: state["value"]
        for state in checkpoints[-1].get("graph_states", [])
        if "state_contract_id" in state and "value" in state
    }
    graph_by_id = {graph["graph_id"]: graph for graph in manifest.get("graphs", [])}
    contract_by_id = {
        contract["contract_id"]: contract for contract in manifest_contracts
    }

    def schema_for_contract(contract_id: str) -> dict[str, Any] | None:
        contract = contract_by_id.get(contract_id)
        return application_schemas.get(contract.get("schema_ref")) if contract else None

    # Every persisted state is contract-valid, not merely the last snapshot.
    for checkpoint in checkpoints:
        for state in checkpoint.get("graph_states", []):
            schema = schema_for_contract(state.get("state_contract_id"))
            if schema is not None and "value" in state:
                validate_contract_instance(
                    schema,
                    registry,
                    state["value"],
                    f"{checkpoint.get('checkpoint_id')} {state.get('graph_instance_id')} state",
                    errors,
                )

    issue_graph = graph_by_id["acme/orchestrator/issue-triage/v1"]
    context_graph = graph_by_id["acme/context/evidence-search/v1"]
    task_graph = graph_by_id["acme/task/resolve-issue/v1"]
    issue_state = latest_states[issue_graph["state_schema"]]
    context_state = latest_states[context_graph["state_schema"]]
    task_state = latest_states[task_graph["state_schema"]]
    search_code = load_json(FIXTURES / "tool-outcome-search.json")
    search_docs = load_json(FIXTURES / "tool-outcome-docs.json")
    create_issue = load_json(FIXTURES / "tool-outcome-create.json")
    approval = load_json(FIXTURES / "approval-record.json")
    representatives = {
        issue_graph["input_schema"]: {
            key: issue_state[key]
            for key in ("request_id", "repository", "title", "description")
        },
        issue_graph["output_schema"]: projection["terminal"]["output"],
        context_graph["input_schema"]: {
            key: context_state[key] for key in ("repository", "problem")
        },
        context_graph["output_schema"]: {"ranked": context_state["ranked"]},
        "acme/contract/context/evidence-search/rank-evidence/view/v1": {
            "problem": context_state["problem"],
            "evidence": context_state["merged"],
        },
        "acme/contract/context/evidence-search/rank-evidence/response/v1": {
            "items": context_state["ranked"],
        },
        task_graph["input_schema"]: {
            key: task_state[key] for key in ("request_id", "repository", "title", "body")
        },
        task_graph["output_schema"]: {
            key: task_state[key] for key in ("issue_id", "url")
        },
        "acme/contract/tool/search/code/input/v1": {
            "repository": context_state["repository"],
            "query": context_state["query"],
            "limit": 16,
        },
        "acme/contract/tool/search/code/output/v1": search_code["output"],
        "acme/contract/tool/search/docs/input/v1": {
            "repository": context_state["repository"],
            "query": context_state["query"],
            "limit": 16,
        },
        "acme/contract/tool/search/docs/output/v1": search_docs["output"],
        "acme/contract/tool/issues/create/input/v1": approval["proposal"]["arguments"],
        "acme/contract/tool/issues/create/output/v1": create_issue["output"],
    }
    for contract_id, instance in representatives.items():
        schema = schema_for_contract(contract_id)
        if schema is None:
            errors.append(f"{contract_id}: representative has no resolved schema")
            continue
        validate_contract_instance(
            schema, registry, instance, f"{contract_id} representative", errors
        )


def check_coverage(errors: list[str]) -> None:
    definitions = requirement_definitions()
    known_requirements = set(definitions)
    if not known_requirements:
        errors.append("no normative requirement IDs found")
        return

    for requirement_id, locations in sorted(definitions.items()):
        if len(locations) != 1:
            rendered = ", ".join(
                str(path.relative_to(ROOT)) for path, _ in locations
            )
            errors.append(
                f"{requirement_id}: expected one normative definition, found "
                f"{len(locations)} ({rendered})"
            )
            continue
        path, anchor = locations[0]
        expected_anchor = requirement_id.lower()
        if anchor != expected_anchor:
            errors.append(
                f"{path.relative_to(ROOT)}: {requirement_id} must declare exact "
                f"anchor {expected_anchor}"
            )

    for page in DOCS.rglob("*.md"):
        if LEGACY_TRACE_BEGIN in page.read_text(encoding="utf-8"):
            errors.append(
                f"{page.relative_to(ROOT)}: legacy link-only requirement traceability "
                "cannot be used as semantic evidence"
            )

    authored: dict[str, dict[str, Any]] = {}
    authored_pages: dict[str, Path] = {}
    for evidence_path in sorted(EVIDENCE_ROOT.glob("*.json")):
        document = load_json(evidence_path)
        family = document.get("family")
        page_name = document.get("public_page")
        page = ROOT / page_name if isinstance(page_name, str) else None
        if not isinstance(family, str) or not re.fullmatch(r"WF-[A-Z]+", family):
            errors.append(f"{evidence_path.relative_to(ROOT)}: invalid family")
            continue
        if (
            page is None
            or not page.is_file()
            or not any(page.is_relative_to(DOCS / root) for root in PUBLIC_CONCEPT_ROOTS)
        ):
            errors.append(
                f"{evidence_path.relative_to(ROOT)}: public_page must be an existing "
                "Learn, Build, or Operate page"
            )
            continue
        if front_matter(page.read_text(encoding="utf-8")).get("normative") != "false":
            errors.append(f"{page.relative_to(ROOT)}: semantic evidence page must be non-normative")
        records_value = document.get("records")
        if not isinstance(records_value, list):
            errors.append(f"{evidence_path.relative_to(ROOT)}: records must be an array")
            continue
        for record in records_value:
            if not isinstance(record, dict):
                errors.append(f"{evidence_path.relative_to(ROOT)}: record must be an object")
                continue
            requirement_id = record.get("id")
            if not isinstance(requirement_id, str) or not requirement_id.startswith(
                family + "-"
            ):
                errors.append(
                    f"{evidence_path.relative_to(ROOT)}: record ID {requirement_id!r} "
                    f"does not match {family}"
                )
                continue
            if requirement_id in authored:
                errors.append(f"duplicate authored semantic evidence for {requirement_id}")
                continue
            authored[requirement_id] = record
            authored_pages[requirement_id] = page

            title = record.get("title")
            explanation_text = record.get("explanation_text")
            worked_example = record.get("worked_example")
            if not isinstance(title, str) or len(title.split()) < 2:
                errors.append(f"{requirement_id}: evidence title must be descriptive")
            for field, value, minimum in (
                ("explanation_text", explanation_text, 20),
                ("worked_example", worked_example, 20),
            ):
                if not isinstance(value, str) or len(re.findall(r"\b[\w-]+\b", value)) < minimum:
                    errors.append(
                        f"{requirement_id}: {field} must contain at least {minimum} substantive words"
                    )
                elif re.search(r"\b(?:MUST|SHOULD|MAY)\b", value):
                    errors.append(
                        f"{requirement_id}: {field} is explanatory and cannot introduce normative keywords"
                    )

            evidence_items = record.get("evidence")
            if not isinstance(evidence_items, list) or not evidence_items:
                errors.append(f"{requirement_id}: evidence must be a non-empty array")
                evidence_items = []
            for item_index, item in enumerate(evidence_items):
                if not isinstance(item, dict):
                    errors.append(
                        f"{requirement_id}: evidence item {item_index} must be normalized "
                        "to an object with kind and target"
                    )
                    continue
                kind = item.get("kind")
                target_value = item.get("target")
                if kind not in EVIDENCE_KINDS:
                    errors.append(f"{requirement_id}: invalid evidence kind {kind!r}")
                    continue
                if not isinstance(target_value, str) or not target_value:
                    errors.append(f"{requirement_id}: evidence target is required")
                    continue
                target_name, _, target_fragment = target_value.partition("#")
                target_path = ROOT / target_name
                if kind == "planned_fixture":
                    try:
                        target_path.resolve().relative_to(
                            (CONFORMANCE / "cases").resolve()
                        )
                    except ValueError:
                        errors.append(
                            f"{requirement_id}: planned fixture must stay under "
                            "docs/reference/conformance/cases/"
                        )
                        continue
                elif not target_path.is_file():
                    errors.append(f"{requirement_id}: evidence target does not exist: {target_value}")
                    continue
                if kind in {"proposed_input_output", "command"}:
                    if not target_fragment:
                        errors.append(
                            f"{requirement_id}: proposed evidence must select an exact fragment"
                        )
                        continue
                    target_text = target_path.read_text(encoding="utf-8")
                    heading_pattern = re.compile(
                        rf"^#+\s+.*$",
                        re.MULTILINE,
                    )
                    fragment_heading = None
                    for heading_match in heading_pattern.finditer(target_text):
                        heading = re.sub(r"^#+\s+", "", heading_match.group()).strip()
                        slug = re.sub(r"[^a-z0-9 -]", "", heading.lower())
                        slug = re.sub(r"[ -]+", "-", slug).strip("-")
                        if slug == target_fragment:
                            fragment_heading = heading_match
                            break
                    explicit = re.search(
                        rf'<(?:span|a) id="{re.escape(target_fragment)}"', target_text
                    )
                    start = (
                        fragment_heading.end()
                        if fragment_heading is not None
                        else explicit.end() if explicit is not None else None
                    )
                    if start is None:
                        errors.append(
                            f"{requirement_id}: proposed evidence fragment does not exist: {target_value}"
                        )
                    else:
                        following = re.search(r"^#{1,6}\s+", target_text[start:], re.MULTILINE)
                        end = start + following.start() if following else len(target_text)
                        vector = target_text[start:end]
                        if "```" not in vector or (
                            kind == "proposed_input_output" and "->" not in vector
                        ):
                            errors.append(
                                f"{requirement_id}: proposed evidence must render exact code or command text"
                            )

            scenario = record.get("scenario")
            if not isinstance(scenario, dict):
                errors.append(f"{requirement_id}: scenario must be an object")
                continue
            if scenario.get("kind") not in {"acceptance", "failure"}:
                errors.append(f"{requirement_id}: scenario kind must be acceptance or failure")
            if scenario.get("level") not in {"L1", "L2"}:
                errors.append(f"{requirement_id}: scenario level must be L1 or L2")
            for field in ("given", "when", "observe", "expect"):
                value = scenario.get(field)
                if not isinstance(value, str) or len(re.findall(r"\b[\w-]+\b", value)) < 8:
                    errors.append(
                        f"{requirement_id}: scenario {field} must contain at least eight words"
                    )

    missing_authored = sorted(known_requirements - set(authored))
    extra_authored = sorted(set(authored) - known_requirements)
    if missing_authored:
        errors.append(
            "authored semantic evidence is missing: " + ", ".join(missing_authored)
        )
    if extra_authored:
        errors.append(
            "authored semantic evidence has unknown IDs: " + ", ".join(extra_authored)
        )

    coverage_path = CONFORMANCE / "COVERAGE_MATRIX.json"
    if not coverage_path.exists():
        errors.append("missing docs/reference/conformance/COVERAGE_MATRIX.json")
        return
    coverage = load_json(coverage_path)
    if coverage.get("complete") is not True:
        errors.append("coverage matrix must declare complete: true")
    catalog_path = CONFORMANCE / "SCENARIO_CATALOG.json"
    if not catalog_path.exists():
        errors.append("missing docs/reference/conformance/SCENARIO_CATALOG.json")
        return
    catalog = load_json(catalog_path)
    scenario_cases = catalog.get("requirement_cases", [])
    cases_by_id = {
        item.get("id"): item for item in scenario_cases if isinstance(item, dict)
    }
    records = coverage.get("requirements", [])
    by_id = {record.get("id"): record for record in records}
    if len(by_id) != len(records):
        errors.append("coverage matrix contains duplicate requirement IDs")
    missing = sorted(known_requirements - set(by_id))
    extra = sorted(set(by_id) - known_requirements)
    if missing:
        errors.append(f"coverage matrix is missing: {', '.join(missing)}")
    if extra:
        errors.append(f"coverage matrix has unknown IDs: {', '.join(extra)}")
    for requirement_id, record in sorted(by_id.items()):
        definition_locations = definitions.get(requirement_id, [])
        if len(definition_locations) == 1:
            definition_path = definition_locations[0][0]
            expected_normative = (
                definition_path.relative_to(ROOT).as_posix()
                + "#"
                + requirement_id.lower()
            )
            if record.get("normative") != expected_normative:
                errors.append(
                    f"{requirement_id}: normative target must be {expected_normative}"
                )
        authored_record = authored.get(requirement_id)
        authored_page = authored_pages.get(requirement_id)
        for field in ("explanation", "example", "scenario"):
            value = record.get(field)
            if not value:
                errors.append(f"{requirement_id}: coverage field {field} is required")
                continue
            target_name, _, fragment = value.partition("#")
            target = ROOT / target_name
            if not target.is_file():
                errors.append(f"{requirement_id}: {field} target does not exist: {value}")
                continue
            if field not in {"explanation", "example"}:
                continue
            expected_fragment = f"{field}-{requirement_id.lower()}"
            if fragment != expected_fragment:
                errors.append(
                    f"{requirement_id}: {field} must use exact fragment "
                    f"{expected_fragment}"
                )
            target_text = target.read_text(encoding="utf-8")
            if f'id="{expected_fragment}"' not in target_text:
                errors.append(
                    f"{requirement_id}: {field} target is missing anchor "
                    f"{expected_fragment}"
                )
            if front_matter(target_text).get("normative") != "false":
                errors.append(
                    f"{requirement_id}: {field} target must be explanatory and "
                    "non-normative"
                )
            if field == "explanation" and not any(
                target.is_relative_to(DOCS / root)
                for root in PUBLIC_CONCEPT_ROOTS
            ):
                errors.append(
                    f"{requirement_id}: explanation target must be a public "
                    "Learn, Build, or Operate page"
                )
            if len(definition_locations) == 1:
                definition_path = definition_locations[0][0]
                relative_definition = os.path.relpath(
                    definition_path, target.parent
                ).replace(os.sep, "/")
                expected_link = (
                    f"[{requirement_id}]({relative_definition}"
                    f"#{requirement_id.lower()})"
                )
                if expected_link not in target_text:
                    errors.append(
                        f"{requirement_id}: {field} target must link the exact "
                        "normative requirement anchor"
                    )
            anchor = f'id="{expected_fragment}"'
            anchor_start = target_text.find(anchor)
            if anchor_start >= 0:
                content_start = anchor_start + len(anchor)
                following = re.search(
                    r'<span id="(?:explanation|example)-wf-[a-z]+-\d{3}"></span>|'
                    + re.escape(SEMANTIC_EVIDENCE_END),
                    target_text[content_start:],
                )
                content_end = (
                    content_start + following.start() if following else len(target_text)
                )
                block = target_text[content_start:content_end]
                authored_text = (
                    authored_record.get("explanation_text")
                    if field == "explanation" and authored_record
                    else authored_record.get("worked_example")
                    if authored_record
                    else None
                )
                if not isinstance(authored_text, str) or authored_text not in block:
                    errors.append(
                        f"{requirement_id}: rendered {field} block does not contain its authored semantic text"
                    )
                if len(re.findall(r"\b[\w-]+\b", block)) < 20:
                    errors.append(
                        f"{requirement_id}: {field} anchor is a link-only mapping, not substantive evidence"
                    )
        if authored_record and authored_page:
            expected_explanation = (
                authored_page.relative_to(ROOT).as_posix()
                + "#explanation-"
                + requirement_id.lower()
            )
            expected_example = (
                authored_page.relative_to(ROOT).as_posix()
                + "#example-"
                + requirement_id.lower()
            )
            if record.get("explanation") != expected_explanation:
                errors.append(
                    f"{requirement_id}: explanation must be rendered from its authored public page"
                )
            if record.get("example") != expected_example:
                errors.append(
                    f"{requirement_id}: example must be rendered from its authored public page"
                )
            if record.get("evidence") != authored_record.get("evidence"):
                errors.append(
                    f"{requirement_id}: generated evidence pointers differ from authored evidence"
                )

        scenario_id = record.get("scenario_id")
        assertion_id = record.get("assertion_id")
        selected_case = cases_by_id.get(scenario_id)
        if selected_case is None:
            errors.append(f"{requirement_id}: unknown requirement case {scenario_id}")
        elif selected_case.get("requirement_id") != requirement_id:
            errors.append(
                f"{requirement_id}: selected case {scenario_id} belongs to "
                f"{selected_case.get('requirement_id')}"
            )
        elif selected_case.get("assertion_id") != assertion_id:
            errors.append(
                f"{requirement_id}: selected assertion {assertion_id} does not match its case"
            )
        if authored_record:
            authored_scenario = authored_record.get("scenario", {})
            expected_case = {
                "id": authored_scenario.get("id"),
                "assertion_id": authored_scenario.get("assertion_id"),
                "requirement_id": requirement_id,
                "kind": authored_scenario.get("kind"),
                "level": authored_scenario.get("level"),
                "given": authored_scenario.get("given"),
                "when": authored_scenario.get("when"),
                "observe": authored_scenario.get("observe"),
                "expect": authored_scenario.get("expect"),
            }
            if selected_case != expected_case:
                errors.append(
                    f"{requirement_id}: generated scenario case differs from authored evidence"
                )


def check_source_location(source: Any, owner: str, errors: list[str]) -> None:
    if not isinstance(source, dict):
        errors.append(f"{owner}: source location must be an object")
        return
    rel_path = source.get("path")
    if not isinstance(rel_path, str):
        errors.append(f"{owner}: source path is required")
        return
    path = SOURCE_FIXTURE / Path(rel_path)
    try:
        path.resolve().relative_to(SOURCE_FIXTURE.resolve())
    except ValueError:
        errors.append(f"{owner}: source path escapes the fixture tree: {rel_path}")
        return
    if not path.is_file():
        errors.append(f"{owner}: source path does not exist: {rel_path}")
        return
    if source.get("digest") != normalized_file_digest(path):
        errors.append(f"{owner}: source digest does not match {rel_path}")
    line_count = len(path.read_text(encoding="utf-8").splitlines())
    start = source.get("start_line")
    end = source.get("end_line")
    if not isinstance(start, int) or not isinstance(end, int):
        errors.append(f"{owner}: source line range must contain integers")
    elif start < 1 or end < start or end > line_count:
        errors.append(
            f"{owner}: source line range {start}-{end} is outside {rel_path} (1-{line_count})"
        )


def declaration_comment(
    source: Any, symbol: str, owner: str, errors: list[str]
) -> tuple[str, str] | None:
    if not isinstance(source, dict) or not isinstance(source.get("path"), str):
        return None
    path = SOURCE_FIXTURE / source["path"]
    if not path.is_file():
        return None
    text = path.read_text(encoding="utf-8")
    pattern = re.compile(
        rf"((?://[^\n]*\n)+)var\s+{re.escape(symbol)}\s*=", re.MULTILINE
    )
    match = pattern.search(text)
    if not match:
        errors.append(f"{owner}: {symbol} declaration must have an adjacent doc comment")
        return None
    normalized = " ".join(
        line.removeprefix("//").strip() for line in match.group(1).splitlines()
    )
    semantic = re.fullmatch(rf"{re.escape(symbol)}: (.+?)\. (.+)", normalized)
    if not semantic or not semantic.group(2).endswith("."):
        errors.append(
            f"{owner}: comment must match '{symbol}: <purpose>. <semantics>.'"
        )
        return None
    return semantic.group(1), semantic.group(2)


def go_braced_declaration_span(
    text: str, declaration_offset: int
) -> tuple[int, int, int, int] | None:
    """Return the exact 1-based source span of one Go braced declaration."""

    opening = text.find("{", declaration_offset)
    if opening < 0:
        return None
    depth = 0
    state = "code"
    index = opening
    while index < len(text):
        char = text[index]
        following = text[index + 1] if index + 1 < len(text) else ""
        if state == "code":
            if char == "/" and following == "/":
                state = "line_comment"
                index += 2
                continue
            if char == "/" and following == "*":
                state = "block_comment"
                index += 2
                continue
            if char == '"':
                state = "string"
            elif char == "'":
                state = "rune"
            elif char == "`":
                state = "raw"
            elif char == "{":
                depth += 1
            elif char == "}":
                depth -= 1
                if depth == 0:
                    start_line = text.count("\n", 0, declaration_offset) + 1
                    previous_start = text.rfind("\n", 0, declaration_offset)
                    start_column = declaration_offset - previous_start
                    end_line = text.count("\n", 0, index) + 1
                    previous_end = text.rfind("\n", 0, index)
                    end_column = index - previous_end + 1
                    return start_line, start_column, end_line, end_column
        elif state in {"string", "rune"}:
            if char == "\\":
                index += 2
                continue
            if (state == "string" and char == '"') or (
                state == "rune" and char == "'"
            ):
                state = "code"
        elif state == "raw":
            if char == "`":
                state = "code"
        elif state == "line_comment":
            if char == "\n":
                state = "code"
        elif state == "block_comment" and char == "*" and following == "/":
            state = "code"
            index += 2
            continue
        index += 1
    return None


def handler_comment_description(
    source: Any, node_id: str, owner: str, errors: list[str]
) -> str | None:
    """Return the exact manifest description derived by WF-FILE-011."""

    if not isinstance(source, dict) or not isinstance(source.get("path"), str):
        return None
    path = SOURCE_FIXTURE / source["path"]
    if not path.is_file():
        return None
    suffix = node_id.rsplit("#", 1)[-1]
    if path.name != f"node_{suffix}.go":
        errors.append(f"{owner}: source filename does not match node identity")
        return None
    text = path.read_text(encoding="utf-8")
    pattern = re.compile(
        r"((?://[^\n]*\n)+)func\s+([A-Z][A-Za-z0-9_]*)\s*\(", re.MULTILINE
    )
    matches = list(pattern.finditer(text))
    if len(matches) != 1:
        errors.append(f"{owner}: node file must contain one documented exported handler")
        return None
    match = matches[0]
    symbol = match.group(2)
    declaration_offset = text.find("func", match.end(1), match.end())
    expected_span = go_braced_declaration_span(text, declaration_offset)
    actual_span = (
        source.get("start_line"),
        source.get("start_column"),
        source.get("end_line"),
        source.get("end_column"),
    )
    if expected_span is None:
        errors.append(f"{owner}: exported handler must have one complete braced declaration")
    elif actual_span != expected_span:
        errors.append(
            f"{owner}: source range {actual_span} must exactly cover exported handler {expected_span}"
        )
    normalized = " ".join(
        line.removeprefix("//").strip() for line in match.group(1).splitlines()
    )
    prefix = f"{symbol} "
    if not normalized.startswith(prefix) or not normalized.endswith("."):
        errors.append(f"{owner}: handler comment must match '<Symbol> <description>.'")
        return None
    description = normalized[len(prefix) :]
    if not description or len(description) > 240:
        errors.append(f"{owner}: handler description must contain 1..240 characters")
        return None
    return description


def check_graph_topology(
    graph: dict[str, Any],
    graph_node_ids: set[Any],
    tool_by_id: dict[Any, dict[str, Any]],
    errors: list[str],
) -> None:
    """Check the recursive authority and its derived golden projections."""

    graph_id = str(graph.get("graph_id"))
    topology = graph.get("topology")
    if not isinstance(topology, dict):
        errors.append(f"{graph_id}: topology must be a recursive object")
        return

    graph_source = graph.get("source", {})
    graph_source_path = graph_source.get("path") if isinstance(graph_source, dict) else None
    graph_directory = (
        (SOURCE_FIXTURE / graph_source_path).parent
        if isinstance(graph_source_path, str)
        else None
    )
    executable_order: list[str] = []
    executable_seen: set[str] = set()
    finish_nodes: set[str] = set()
    init_paths: list[str] = []
    parallel_specs: list[tuple[str, tuple[str, ...], str, str]] = []
    node_by_id = {node.get("node_id"): node for node in graph.get("nodes", [])}
    canonical_branch_outcomes = (
        "succeeded",
        "empty",
        "failed",
        "partially_completed",
        "outcome_unknown",
    )

    def receivable_outcomes(node_id: Any) -> list[str]:
        """Derive the closed outcomes that a par/foreach join can receive."""

        outcomes = {"succeeded", "failed"}  # Any handler may return or panic with failure.
        node = node_by_id.get(node_id, {})
        source = node.get("source", {})
        source_path = source.get("path") if isinstance(source, dict) else None
        source_text = ""
        if isinstance(source_path, str):
            path = SOURCE_FIXTURE / source_path
            if path.is_file():
                source_text = path.read_text(encoding="utf-8")

        # A tool result returned through Err preserves every unhandled non-success
        # status. Explicit status cases are closed handlers and are not propagated.
        if "result.Err()" in source_text:
            tool = tool_by_id.get(node.get("uses_tool"), {})
            mapping = {
                "empty": ("tool.StatusEmpty", "empty"),
                "partial": ("tool.StatusPartial", "partially_completed"),
                "failed": ("tool.StatusFailed", "failed"),
                "unknown": ("tool.StatusUnknown", "outcome_unknown"),
            }
            possible = tool.get("public_contract", {}).get("possible_outcomes", [])
            for tool_status in possible:
                case_name, graph_status = mapping.get(tool_status, (None, None))
                if graph_status is not None and case_name not in source_text:
                    outcomes.add(graph_status)

        # Finish-only empty does not normally reach a join, but retaining the
        # constructor scan makes an illegal future fixture disagree visibly.
        if "flow.Empty()" in source_text:
            outcomes.add("empty")
        declared_graph_outcomes = set(
            graph.get("public_contract", {}).get("possible_outcomes", [])
        )
        undeclared = outcomes - declared_graph_outcomes
        if undeclared:
            errors.append(
                f"{node_id}: branch outcomes are absent from the graph public contract: "
                + ", ".join(sorted(undeclared))
            )
        return [status for status in canonical_branch_outcomes if status in outcomes]

    def executable(value: Any, location: str) -> None:
        if not isinstance(value, str):
            errors.append(f"{graph_id} {location}: executable node ID is required")
            return
        if value not in graph_node_ids:
            errors.append(f"{graph_id} {location}: unknown executable node {value}")
        if value in executable_seen:
            errors.append(f"{graph_id} {location}: executable node is referenced twice: {value}")
            return
        executable_seen.add(value)
        executable_order.append(value)

    def topology_handler(value: Any, location: str) -> None:
        if not isinstance(value, str):
            errors.append(f"{graph_id} {location}: handler ID is required")
            return
        prefix = f"{graph_id}#"
        if not value.startswith(prefix):
            errors.append(f"{graph_id} {location}: handler must belong to the enclosing graph")
            return
        suffix = value.removeprefix(prefix)
        if not re.fullmatch(r"[a-z][a-z0-9_]*", suffix):
            errors.append(f"{graph_id} {location}: invalid handler ID {value}")
            return
        if graph_directory is not None:
            expected_path = graph_directory / f"node_{suffix}.go"
            if not expected_path.is_file():
                errors.append(
                    f"{graph_id} {location}: missing conventional source for {value}: "
                    f"{expected_path.relative_to(ROOT)}"
                )

    def entries(value: Any) -> list[str]:
        if not isinstance(value, dict):
            return []
        kind = value.get("kind")
        if kind == "init":
            return [] if value.get("mode") == "generated" else [value.get("node")]
        if kind in {"node", "approve", "finish"}:
            return [value.get("node")]
        if kind == "call":
            return [value.get("mapper")]
        if kind == "switch":
            return [value.get("router")]
        if kind == "par":
            result: list[str] = []
            for branch in value.get("branches", []):
                result.extend(item for item in entries(branch) if isinstance(item, str))
            return result
        if kind == "foreach":
            return [value.get("item"), value.get("join")]
        if kind == "repeat":
            return [item for item in entries(value.get("body")) if isinstance(item, str)]
        if kind == "seq":
            for element in value.get("elements", []):
                result = [item for item in entries(element) if isinstance(item, str)]
                if result:
                    return result
        return []

    def visit(value: Any, location: str) -> None:
        if not isinstance(value, dict):
            errors.append(f"{graph_id} {location}: topology value must be an object")
            return
        kind = value.get("kind")
        if kind == "init":
            init_paths.append(location)
            if value.get("mode") == "explicit":
                executable(value.get("node"), f"{location}.node")
            elif value.get("mode") == "generated":
                mappings = value.get("mappings", [])
                input_fields = [item.get("input_field") for item in mappings if isinstance(item, dict)]
                state_fields = [item.get("state_field") for item in mappings if isinstance(item, dict)]
                if len(input_fields) != len(set(input_fields)):
                    errors.append(f"{graph_id} {location}: generated input fields must be unique")
                if len(state_fields) != len(set(state_fields)):
                    errors.append(f"{graph_id} {location}: generated state fields must be unique")
            return
        if kind == "node":
            executable(value.get("node"), f"{location}.node")
            return
        if kind == "seq":
            for index, element in enumerate(value.get("elements", [])):
                visit(element, f"{location}.elements[{index}]")
            return
        if kind == "switch":
            executable(value.get("router"), f"{location}.router")
            cases = value.get("cases", [])
            keys = [item.get("key") for item in cases if isinstance(item, dict)]
            if len(keys) != len(set(keys)):
                errors.append(f"{graph_id} {location}: switch case keys must be unique")
            for index, case in enumerate(cases):
                if isinstance(case, dict):
                    case_entries = entries(case.get("branch"))
                    if len(case_entries) != 1:
                        errors.append(
                            f"{graph_id} {location}.cases[{index}]: branch must have exactly one entry"
                        )
                    visit(case.get("branch"), f"{location}.cases[{index}].branch")
            default_entries = entries(value.get("default"))
            if len(default_entries) != 1:
                errors.append(f"{graph_id} {location}.default: branch must have exactly one entry")
            visit(value.get("default"), f"{location}.default")
            return
        if kind == "par":
            branch_entries: list[str] = []
            for index, branch in enumerate(value.get("branches", [])):
                visit(branch, f"{location}.branches[{index}]")
                current_entries = entries(branch)
                if len(current_entries) != 1:
                    errors.append(
                        f"{graph_id} {location}.branches[{index}]: branch must have exactly one entry"
                    )
                branch_entries.extend(current_entries)
            join = value.get("join")
            executable(join, f"{location}.join")
            if isinstance(join, str):
                join_ordinal = executable_order.index(join)
                parallel_specs.append(
                    (
                        f"{graph_id}#parallel/p{join_ordinal}",
                        tuple(branch_entries),
                        join,
                        str(value.get("effect_mode")),
                    )
                )
            return
        if kind == "foreach":
            topology_handler(value.get("selector"), f"{location}.selector")
            executable(value.get("item"), f"{location}.item")
            topology_handler(value.get("key"), f"{location}.key")
            executable(value.get("join"), f"{location}.join")
            return
        if kind == "repeat":
            visit(value.get("body"), f"{location}.body")
            topology_handler(value.get("predicate"), f"{location}.predicate")
            return
        if kind == "call":
            executable(value.get("mapper"), f"{location}.mapper")
            child = value.get("child")
            if child not in graph.get("declared_graphs", []):
                errors.append(f"{graph_id} {location}: call uses undeclared child {child}")
            topology_handler(value.get("merge"), f"{location}.merge")
            return
        if kind == "approve":
            executable(value.get("node"), f"{location}.node")
            return
        if kind == "finish":
            node = value.get("node")
            executable(node, f"{location}.node")
            if isinstance(node, str):
                finish_nodes.add(node)
            return
        errors.append(f"{graph_id} {location}: unknown topology kind {kind!r}")

    # Projection returns entries, successful exits `(node, on, route_key)`,
    # edge tuples, and whether this draft defines a complete flat projection.
    def project(
        value: Any,
    ) -> tuple[list[str], list[tuple[str, str, str | None]], list[tuple[str, str, str, str | None]], bool, bool]:
        if not isinstance(value, dict):
            return [], [], [], False, False
        kind = value.get("kind")
        if kind == "init" and value.get("mode") == "generated":
            return [], [], [], True, True
        if kind == "init":
            node = value.get("node")
            return [node], [(node, "succeeded", None)], [], isinstance(node, str), False
        if kind == "node":
            node = value.get("node")
            return [node], [(node, "succeeded", None)], [], isinstance(node, str), False
        if kind == "call":
            node = value.get("mapper")
            return [node], [(node, "succeeded", None)], [], isinstance(node, str), False
        if kind == "approve":
            node = value.get("node")
            return [node], [(node, "approved", None)], [], isinstance(node, str), False
        if kind == "finish":
            node = value.get("node")
            return [node], [], [], isinstance(node, str), False
        if kind == "seq":
            sequence_entries: list[str] = []
            previous_exits: list[tuple[str, str, str | None]] = []
            projected_edges: list[tuple[str, str, str, str | None]] = []
            complete = True
            have_element = False
            for element in value.get("elements", []):
                child_entries, child_exits, child_edges, child_complete, transparent = project(element)
                complete = complete and child_complete
                if transparent:
                    projected_edges.extend(child_edges)
                    continue
                if not have_element:
                    sequence_entries = child_entries
                    have_element = True
                else:
                    for source, on, route_key in previous_exits:
                        for target in child_entries:
                            projected_edges.append((source, target, on, route_key))
                projected_edges.extend(child_edges)
                previous_exits = child_exits
            return sequence_entries, previous_exits, projected_edges, complete, not have_element
        if kind == "switch":
            router = value.get("router")
            projected_edges: list[tuple[str, str, str, str | None]] = []
            exits: list[tuple[str, str, str | None]] = []
            complete = isinstance(router, str)
            for case in value.get("cases", []):
                branch_entries, branch_exits, branch_edges, branch_complete, _ = project(case.get("branch"))
                projected_edges.extend(branch_edges)
                for target in branch_entries:
                    projected_edges.append((router, target, "route", case.get("key")))
                exits.extend(branch_exits)
                complete = complete and branch_complete and bool(branch_entries)
            default_entries, default_exits, default_edges, default_complete, _ = project(value.get("default"))
            projected_edges.extend(default_edges)
            for target in default_entries:
                projected_edges.append((router, target, "default", None))
            exits.extend(default_exits)
            complete = complete and default_complete and bool(default_entries)
            return [router], exits, projected_edges, complete, False
        if kind == "par":
            projected_edges: list[tuple[str, str, str, str | None]] = []
            all_entries: list[str] = []
            complete = True
            join = value.get("join")
            for branch in value.get("branches", []):
                branch_entries, branch_exits, branch_edges, branch_complete, _ = project(branch)
                all_entries.extend(branch_entries)
                projected_edges.extend(branch_edges)
                for source, _, _ in branch_exits:
                    for outcome in receivable_outcomes(source):
                        projected_edges.append((source, join, outcome, None))
                complete = complete and branch_complete and bool(branch_entries)
            return all_entries, [(join, "succeeded", None)], projected_edges, complete, False
        if kind == "foreach":
            item = value.get("item")
            join = value.get("join")
            complete = isinstance(item, str) and isinstance(join, str)
            item_edges = [
                (item, join, outcome, None)
                for outcome in receivable_outcomes(item)
            ]
            return [item, join], [(join, "succeeded", None)], item_edges, complete, False
        if kind == "repeat":
            body_entries, body_exits, body_edges, body_complete, transparent = project(value.get("body"))
            loop_edges = list(body_edges)
            for source, _, _ in body_exits:
                for target in body_entries:
                    loop_edges.append((source, target, "succeeded", None))
            return body_entries, body_exits, loop_edges, body_complete, transparent
        return [], [], [], False, False

    if topology.get("kind") != "seq":
        errors.append(f"{graph_id}: top-level topology must be seq")
    else:
        elements = topology.get("elements", [])
        if not elements or not isinstance(elements[0], dict) or elements[0].get("kind") != "init":
            errors.append(f"{graph_id}: first top-level topology element must be init")

    visit(topology, "topology")
    if init_paths != ["topology.elements[0]"]:
        errors.append(f"{graph_id}: topology must contain exactly one first-position init")

    flat_order = [node.get("node_id") for node in graph.get("nodes", [])]
    if executable_order != flat_order:
        errors.append(f"{graph_id}: flat node order does not match recursive topology")

    projected_entries, _, projected_edges, projection_complete, _ = project(topology)
    if len(projected_entries) != 1 or graph.get("entry_node") != projected_entries[0]:
        errors.append(f"{graph_id}: entry_node does not match the recursive topology entry")
    if set(graph.get("terminal_nodes", [])) != finish_nodes:
        errors.append(f"{graph_id}: terminal_nodes must exactly match topology finish nodes")

    actual_parallel = [
        (
            group.get("group_id"),
            tuple(group.get("branch_entry_nodes", [])),
            group.get("join_node"),
            group.get("effect_mode"),
        )
        for group in graph.get("parallel_groups", [])
    ]
    if actual_parallel != parallel_specs:
        errors.append(f"{graph_id}: parallel_groups disagree with recursive par topology")

    if projection_complete:
        actual_edges = [
            (edge.get("from"), edge.get("to"), edge.get("on"), edge.get("route_key"))
            for edge in graph.get("edges", [])
        ]
        expected_edges = projected_edges
        if actual_edges != expected_edges:
            errors.append(f"{graph_id}: flat edges disagree with recursive topology projection")
        collision_counts: dict[str, int] = {}
        expected_edge_ids: list[str] = []
        for source, target, _, _ in expected_edges:
            source_name = source.rsplit("#", 1)[-1]
            target_name = target.rsplit("#", 1)[-1]
            base = f"{source_name}_to_{target_name}"
            collision_counts[base] = collision_counts.get(base, 0) + 1
            suffix = "" if collision_counts[base] == 1 else f"_{collision_counts[base]}"
            expected_edge_ids.append(f"{graph_id}#edge/{base}{suffix}")
        actual_edge_ids = [edge.get("edge_id") for edge in graph.get("edges", [])]
        if actual_edge_ids != expected_edge_ids:
            errors.append(f"{graph_id}: edge IDs do not match WF-NAME-009 derivation")


def check_manifest_semantics(manifest: dict[str, Any], errors: list[str]) -> dict[str, set[str]]:
    if manifest.get("runtime_spec_version") != "0.1.0-draft":
        errors.append("manifest: runtime_spec_version must be 0.1.0-draft")
    if manifest.get("core_spec_version") != "1.0.0":
        errors.append("manifest: core_spec_version must be 1.0.0")
    if manifest.get("core_source_commit") != PINNED_CORE_COMMIT:
        errors.append("manifest: core_source_commit does not match the pinned architecture")

    graphs = manifest.get("graphs", [])
    tools = manifest.get("tools", [])
    graph_ids = [item.get("graph_id") for item in graphs]
    tool_ids = [item.get("tool_id") for item in tools]
    contract_ids = [item.get("contract_id") for item in manifest.get("contracts", [])]
    if graph_ids != sorted(graph_ids):
        errors.append("manifest: graphs must be in canonical graph_id order")
    if tool_ids != sorted(tool_ids):
        errors.append("manifest: tools must be in canonical tool_id order")
    if contract_ids != sorted(contract_ids):
        errors.append("manifest: contracts must be in canonical contract_id order")
    if len(set(graph_ids)) != len(graph_ids):
        errors.append("manifest: graph IDs must be unique")
    if len(set(tool_ids)) != len(tool_ids):
        errors.append("manifest: tool IDs must be unique")
    graph_id_set = {item for item in graph_ids if isinstance(item, str)}
    tool_id_set = {item for item in tool_ids if isinstance(item, str)}
    tool_by_id = {item.get("tool_id"): item for item in tools}
    contract_by_id = {
        item.get("contract_id"): item for item in manifest.get("contracts", [])
    }
    node_ids: set[str] = set()
    edge_ids: set[str] = set()

    for tool in tools:
        tool_id = str(tool.get("tool_id"))
        expected_tool_digest = fixture_canonical_digest(
            tool_definition_projection(tool, contract_by_id)
        )
        if tool.get("tool_definition_digest") != expected_tool_digest:
            errors.append(f"{tool_id}: tool_definition_digest does not match its semantic projection")
        check_source_location(tool.get("source"), tool_id, errors)
        public_contract = tool.get("public_contract", {})
        if public_contract.get("major_version") != tool.get("major_version"):
            errors.append(f"{tool_id}: public_contract major_version must match the tool record")
        possible = public_contract.get("possible_outcomes", [])
        behaviors = public_contract.get("outcome_behavior", {})
        if set(possible) != set(behaviors):
            errors.append(f"{tool_id}: possible_outcomes and outcome_behavior keys must match")
        canonical_order = [key for key in TOOL_OUTCOME_BEHAVIOR if key in possible]
        if possible != canonical_order:
            errors.append(f"{tool_id}: possible_outcomes must use canonical order")
        expected_behaviors = {key: TOOL_OUTCOME_BEHAVIOR[key] for key in possible if key in TOOL_OUTCOME_BEHAVIOR}
        if behaviors != expected_behaviors:
            errors.append(f"{tool_id}: outcome_behavior must use the fixed profile meanings")
        if "failed" not in possible:
            errors.append(f"{tool_id}: every tool must expose failed")
        if set(tool.get("effects", [])) & {"write", "communicate", "destroy"} and "unknown" not in possible:
            errors.append(f"{tool_id}: an effectful tool must expose unknown")
        parsed = declaration_comment(tool.get("source"), "Tool", tool_id, errors)
        if parsed:
            purpose, semantics = parsed
            if public_contract.get("purpose") != purpose:
                errors.append(f"{tool_id}: public purpose does not match the Tool comment")
            if public_contract.get("semantics") != semantics:
                errors.append(f"{tool_id}: public semantics do not match the Tool comment")
            if tool.get("description") != f"{purpose}.":
                errors.append(f"{tool_id}: description does not match the Tool purpose")

    for graph in graphs:
        graph_id = str(graph.get("graph_id"))
        check_source_location(graph.get("source"), graph_id, errors)
        graph_source = graph.get("source", {})
        graph_source_path = graph_source.get("path") if isinstance(graph_source, dict) else None
        if isinstance(graph_source_path, str):
            source_path = SOURCE_FIXTURE / graph_source_path
            if source_path.is_file() and "flow.Limits(" not in source_path.read_text(encoding="utf-8"):
                if graph.get("limits") != DEFAULT_GRAPH_LIMITS:
                    errors.append(f"{graph_id}: omitted flow.Limits must resolve to specification defaults")
        public_contract = graph.get("public_contract", {})
        if public_contract.get("major_version") != graph.get("major_version"):
            errors.append(f"{graph_id}: public_contract major_version must match the graph record")
        possible = public_contract.get("possible_outcomes", [])
        behaviors = public_contract.get("outcome_behavior", {})
        if set(possible) != set(behaviors):
            errors.append(f"{graph_id}: possible_outcomes and outcome_behavior keys must match")
        canonical_order = [key for key in GRAPH_OUTCOME_BEHAVIOR if key in possible]
        if possible != canonical_order:
            errors.append(f"{graph_id}: possible_outcomes must use canonical order")
        expected_behaviors = {key: GRAPH_OUTCOME_BEHAVIOR[key] for key in possible if key in GRAPH_OUTCOME_BEHAVIOR}
        if behaviors != expected_behaviors:
            errors.append(f"{graph_id}: outcome_behavior must use the fixed profile meanings")
        if not {"succeeded", "failed"} <= set(possible):
            errors.append(f"{graph_id}: a finishable graph must expose succeeded and failed")
        parsed = declaration_comment(graph.get("source"), "Graph", graph_id, errors)
        if parsed:
            purpose, semantics = parsed
            if public_contract.get("purpose") != purpose:
                errors.append(f"{graph_id}: public purpose does not match the Graph comment")
            if public_contract.get("semantics") != semantics:
                errors.append(f"{graph_id}: public semantics do not match the Graph comment")
            if graph.get("description") != f"{purpose}.":
                errors.append(f"{graph_id}: description does not match the Graph purpose")
        nodes = graph.get("nodes", [])
        graph_node_ids = {node.get("node_id") for node in nodes}
        if len(graph_node_ids) != len(nodes):
            errors.append(f"{graph_id}: node IDs must be unique")
        node_ids.update(item for item in graph_node_ids if isinstance(item, str))
        for node in nodes:
            node_id = str(node.get("node_id"))
            check_source_location(node.get("source"), node_id, errors)
            expected_description = handler_comment_description(
                node.get("source"), node_id, node_id, errors
            )
            if expected_description is not None and node.get("description") != expected_description:
                errors.append(f"{node_id}: description does not match the handler comment")
            used_tool = node.get("uses_tool")
            used_graph = node.get("uses_graph")
            used_model = node.get("uses_model")
            if used_tool and used_tool not in graph.get("declared_tools", []):
                errors.append(f"{node_id}: uses undeclared tool {used_tool}")
            if used_graph and used_graph not in graph.get("declared_graphs", []):
                errors.append(f"{node_id}: uses undeclared graph {used_graph}")
            if used_model and used_model not in graph.get("declared_models", []):
                errors.append(f"{node_id}: uses undeclared model {used_model}")
            if node.get("kind") == "model":
                check_source_location(node.get("prompt_source"), f"{node_id} prompt", errors)
                view_contract = contract_by_id.get(node.get("model_view_schema"), {})
                response_contract = contract_by_id.get(node.get("model_response_schema"), {})
                if view_contract.get("kind") != "model_view":
                    errors.append(f"{node_id}: model_view_schema must resolve to model_view")
                if response_contract.get("kind") != "model_response":
                    errors.append(f"{node_id}: model_response_schema must resolve to model_response")
            elif any(
                field in node
                for field in ("prompt_source", "model_view_schema", "model_response_schema")
            ):
                errors.append(f"{node_id}: only model nodes may carry model boundary fields")
        check_graph_topology(graph, graph_node_ids, tool_by_id, errors)
        if graph.get("entry_node") not in graph_node_ids:
            errors.append(f"{graph_id}: entry_node is not a graph node")
        for terminal in graph.get("terminal_nodes", []):
            if terminal not in graph_node_ids:
                errors.append(f"{graph_id}: unknown terminal node {terminal}")
        for edge in graph.get("edges", []):
            edge_id = edge.get("edge_id")
            if edge_id in edge_ids:
                errors.append(f"manifest: duplicate edge ID {edge_id}")
            if isinstance(edge_id, str):
                edge_ids.add(edge_id)
            if edge.get("from") not in graph_node_ids or edge.get("to") not in graph_node_ids:
                errors.append(f"{edge_id}: edge endpoints must belong to {graph_id}")
        for group in graph.get("parallel_groups", []):
            for branch in group.get("branch_entry_nodes", []):
                if branch not in graph_node_ids:
                    errors.append(f"{group.get('group_id')}: unknown branch entry {branch}")
            if group.get("join_node") not in graph_node_ids:
                errors.append(f"{group.get('group_id')}: unknown join node")

        declared_tools = set(graph.get("declared_tools", []))
        declared_graphs = set(graph.get("declared_graphs", []))
        if not declared_tools <= tool_id_set:
            errors.append(f"{graph_id}: declares an unknown tool")
        if not declared_graphs <= graph_id_set:
            errors.append(f"{graph_id}: declares an unknown graph")
        if graph.get("category") == "orchestrator" and declared_tools:
            errors.append(f"{graph_id}: orchestrators cannot declare tools")
        if graph.get("category") == "context":
            for declared_tool in declared_tools:
                effects = set(tool_by_id.get(declared_tool, {}).get("effects", []))
                if not effects <= {"pure", "read"}:
                    errors.append(f"{graph_id}: context graph declares effectful tool {declared_tool}")
            for declared_graph in declared_graphs:
                category = next(
                    (g.get("category") for g in graphs if g.get("graph_id") == declared_graph),
                    None,
                )
                if category == "task":
                    errors.append(f"{graph_id}: context graph declares task graph {declared_graph}")

    return {
        "graphs": graph_id_set,
        "nodes": node_ids,
        "tools": tool_id_set,
        "edges": edge_ids,
    }


def check_golden_semantics(
    registry: Registry,
    schemas: dict[str, dict[str, Any]],
    errors: list[str],
) -> None:
    required = {
        "manifest": FIXTURES / "manifest.json",
        "events": FIXTURES / "events.json",
        "projection": FIXTURES / "run-projection.json",
        "checkpoints": FIXTURES / "checkpoints.json",
    }
    if any(not path.is_file() for path in required.values()):
        for name, path in required.items():
            if not path.is_file():
                errors.append(f"missing golden {name}: {path.relative_to(ROOT)}")
        return

    manifest = load_json(required["manifest"])
    events = load_json(required["events"])
    projection = load_json(required["projection"])
    checkpoints = load_json(required["checkpoints"])
    check_configuration_bindings(manifest, errors)
    check_contract_schemas(
        manifest, registry, schemas, checkpoints, projection, errors
    )
    known = check_manifest_semantics(manifest, errors)
    expected_source_digest = fixture_canonical_digest(source_digest_projection())
    if manifest.get("source_digest") != expected_source_digest:
        errors.append("manifest: source_digest does not match the canonical app/**/*.go projection")
    expected_prompt_digest = fixture_canonical_digest(prompt_digest_projection())
    if manifest.get("prompt_digest") != expected_prompt_digest:
        errors.append("manifest: prompt_digest does not match the canonical prompt projection")
    try:
        resolved_configuration = configuration_digest_projection()
        expected_configuration_digest = fixture_canonical_digest(resolved_configuration)
        expected_policy_digest = fixture_canonical_digest(resolved_configuration["policies"])
    except Exception as exc:
        errors.append(f"configuration digest projection failed: {exc}")
        expected_configuration_digest = None
        expected_policy_digest = None
    if (
        expected_configuration_digest is not None
        and manifest.get("configuration_digest") != expected_configuration_digest
    ):
        errors.append("manifest: configuration_digest does not match the resolved development configuration")
    expected_definition_digest = fixture_canonical_digest(
        definition_digest_projection(manifest)
    )
    if manifest.get("definition_digest") != expected_definition_digest:
        errors.append("manifest: definition_digest does not match its semantic projection")

    approval = load_json(FIXTURES / "approval-record.json")
    if approval.get("proposal", {}).get("arguments_digest") != fixture_canonical_digest(
        approval.get("proposal", {}).get("arguments")
    ):
        errors.append("approval-record.json: arguments_digest does not match canonical arguments")
    if approval.get("proposal", {}).get("preview_digest") != fixture_canonical_digest(
        approval.get("proposal", {}).get("preview")
    ):
        errors.append("approval-record.json: preview_digest does not match canonical preview")
    approval_binding = {
        "operation_id": approval.get("proposal", {}).get("operation_id"),
        "tool_id": approval.get("proposal", {}).get("tool_id"),
        "tool_definition_digest": approval.get("proposal", {}).get("tool_definition_digest"),
        "arguments_digest": approval.get("proposal", {}).get("arguments_digest"),
        "effects": approval.get("proposal", {}).get("effects"),
        "resource_scopes": approval.get("proposal", {}).get("resource_scopes"),
        "preview_digest": approval.get("proposal", {}).get("preview_digest"),
        "requesting_principal": approval.get("requesting_principal"),
        "environment": approval.get("environment"),
        "policy_digest": approval.get("policy_digest"),
        "matched_rule_id": approval.get("matched_rule_id"),
        "definition_digest": approval.get("definition_digest"),
        "build_id": approval.get("build_id"),
        "configuration_digest": approval.get("configuration_digest"),
        "expires_at": approval.get("expires_at"),
    }
    expected_binding_digest = fixture_canonical_digest(approval_binding)
    if approval.get("binding_digest") != expected_binding_digest:
        errors.append("approval-record.json: binding_digest does not match WF-APPROVAL-001")
    if approval.get("decision", {}).get("binding_digest") != expected_binding_digest:
        errors.append("approval-record.json: decision does not repeat the binding_digest")
    if expected_policy_digest is not None and (
        approval.get("policy_digest") != expected_policy_digest
        or approval.get("decision", {}).get("policy_digest") != expected_policy_digest
    ):
        errors.append("approval-record.json: policy evidence does not match policies.yaml")
    tool_record = next(
        (tool for tool in manifest.get("tools", []) if tool.get("tool_id") == approval.get("proposal", {}).get("tool_id")),
        {},
    )
    if approval.get("proposal", {}).get("tool_definition_digest") != tool_record.get("tool_definition_digest"):
        errors.append("approval-record.json: tool digest does not match the manifest")
    if (
        approval.get("definition_digest") != manifest.get("definition_digest")
        or approval.get("configuration_digest") != manifest.get("configuration_digest")
        or approval.get("build_id") != manifest.get("build_id")
    ):
        errors.append("approval-record.json: run definition/build/configuration pins do not match the manifest")
    if not isinstance(events, list) or not events:
        errors.append("events.json must contain a non-empty event array")
        return

    sequences = [event.get("sequence") for event in events]
    if sequences != list(range(1, len(events) + 1)):
        errors.append("events.json: sequences must be ordered and gap-free from 1")
    event_ids = [event.get("event_id") for event in events]
    if len(set(event_ids)) != len(event_ids):
        errors.append("events.json: event IDs must be unique")
    run_ids = {event.get("run_id") for event in events}
    if len(run_ids) != 1:
        errors.append("events.json: every event must belong to one run")

    if events[0].get("type") != "run.created" or events[0].get("data", {}).get(
        "definition_digest"
    ) != manifest.get("definition_digest"):
        errors.append("events.json: run.created must pin the manifest definition_digest")
    nodes_by_id = {
        node.get("node_id"): node
        for graph in manifest.get("graphs", [])
        for node in graph.get("nodes", [])
    }
    contracts_by_id = {
        contract.get("contract_id"): contract
        for contract in manifest.get("contracts", [])
    }
    model_profiles = resolved_configuration.get("models", {}).get("profiles", {}) if expected_configuration_digest is not None else {}
    for event in events:
        if event.get("type") != "model.started":
            continue
        data = event.get("data", {})
        execution = event.get("execution", {})
        node = nodes_by_id.get(execution.get("node_id"), {})
        profile = model_profiles.get(data.get("profile"), {})
        view_contract = contracts_by_id.get(node.get("model_view_schema"), {})
        response_contract = contracts_by_id.get(node.get("model_response_schema"), {})
        expected_parameter_digest = fixture_canonical_digest(profile.get("parameters", {}))
        expected = {
            "provider": profile.get("provider"),
            "provider_model": profile.get("model"),
            "prompt_source": node.get("prompt_source", {}).get("path"),
            "prompt_digest": node.get("prompt_source", {}).get("digest"),
            "view_contract": node.get("model_view_schema"),
            "view_schema_digest": view_contract.get("digest"),
            "response_contract": node.get("model_response_schema"),
            "response_schema_digest": response_contract.get("digest"),
            "parameter_digest": expected_parameter_digest,
        }
        for field, value in expected.items():
            if data.get(field) != value:
                errors.append(
                    f"events.json sequence {event.get('sequence')}: model.started {field} does not match its manifest/configuration binding"
                )
        if event.get("subject", {}).get("id") != execution.get("model_call_id"):
            errors.append(
                f"events.json sequence {event.get('sequence')}: model subject must be model_call_id"
            )

    model_starts = {
        (event.get("execution", {}).get("model_call_id"), event.get("data", {}).get("provider_attempt")): event
        for event in events
        if event.get("type") == "model.started"
    }
    model_completions = {
        (event.get("execution", {}).get("model_call_id"), event.get("data", {}).get("provider_attempt")): event
        for event in events
        if event.get("type") == "model.completed"
    }
    if set(model_starts) != set(model_completions):
        errors.append("events.json: every model provider attempt must have one start and completion")
    for key, started in model_starts.items():
        completed = model_completions.get(key, {})
        for field in ("profile", "provider", "provider_model", "response_contract", "response_schema_digest"):
            if completed.get("data", {}).get(field) != started.get("data", {}).get(field):
                errors.append(f"events.json: model attempt {key} changes {field} across its pair")
        if completed.get("subject", {}).get("id") != key[0]:
            errors.append(f"events.json: model completion {key} subject does not match model_call_id")

    authorization_events = [
        event for event in events if event.get("type") == "tool.authorization_decided"
    ]
    if expected_policy_digest is not None and any(
        event.get("data", {}).get("policy_digest") != expected_policy_digest
        for event in authorization_events
    ):
        errors.append("events.json: authorization policy digests must match policies.yaml")

    operation_starts = {
        (event.get("execution", {}).get("operation_id"), event.get("data", {}).get("operation_attempt")): event
        for event in events
        if event.get("type") == "effect.started"
    }
    operation_completions = {
        (event.get("execution", {}).get("operation_id"), event.get("data", {}).get("operation_attempt")): event
        for event in events
        if event.get("type") == "effect.completed"
    }
    if set(operation_starts) != set(operation_completions):
        errors.append("events.json: effect starts/completions must pair by operation_attempt")

    approved = next((event for event in events if event.get("type") == "approval.decided" and event.get("data", {}).get("status") == "approved"), None)
    if approved is not None:
        operation_id = approved.get("execution", {}).get("operation_id")
        following_authorizations = [
            event
            for event in authorization_events
            if event.get("execution", {}).get("operation_id") == operation_id
            and event.get("sequence", 0) > approved.get("sequence", 0)
        ]
        effect_start = next(
            (event for event in events if event.get("type") == "effect.started" and event.get("execution", {}).get("operation_id") == operation_id),
            None,
        )
        if (
            len(following_authorizations) != 1
            or effect_start is None
            or not approved.get("sequence") < following_authorizations[0].get("sequence") < effect_start.get("sequence")
            or following_authorizations[0].get("data", {}).get("approval_id") != approval.get("approval_id")
        ):
            errors.append("events.json: approved operation must receive one fresh bound authorization before effect start")

    requested_event = next(
        (event for event in events if event.get("type") == "approval.requested"), {}
    )
    decided_event = next(
        (event for event in events if event.get("type") == "approval.decided"), {}
    )
    if (
        requested_event.get("data", {}).get("binding_digest") != expected_binding_digest
        or decided_event.get("data", {}).get("binding_digest") != expected_binding_digest
    ):
        errors.append("events.json: approval events must repeat the approval binding digest")

    attempt_records = projection.get("attempts", [])
    attempt_numbers = [record.get("number") for record in attempt_records]
    if attempt_numbers != list(range(1, len(attempt_records) + 1)):
        errors.append("run-projection.json: attempt numbers must be canonical and gap-free")
    attempt_by_number = {
        record.get("number"): record for record in attempt_records
    }
    event_attempts = [
        event.get("execution", {}).get("attempt")
        for event in events
        if event.get("execution", {}).get("attempt") is not None
    ]
    if event_attempts != sorted(event_attempts):
        errors.append("events.json: execution.attempt must be monotonic")
    if sorted(set(event_attempts)) != list(range(1, max(event_attempts, default=0) + 1)):
        errors.append("events.json: execution.attempt ordinals must be gap-free")
    if any("attempt" not in event.get("execution", {}) for event in events[1:]):
        errors.append("events.json: every post-creation golden event must identify its run attempt")

    first_event_by_attempt: dict[int, dict[str, Any]] = {}
    bound_attempt_ids: dict[int, str] = {}
    for event in events:
        execution_attempt = event.get("execution", {}).get("attempt")
        if isinstance(execution_attempt, int):
            first_event_by_attempt.setdefault(execution_attempt, event)
        attempt_id = event.get("data", {}).get("attempt_id")
        if isinstance(attempt_id, str) and isinstance(execution_attempt, int):
            previous = bound_attempt_ids.setdefault(execution_attempt, attempt_id)
            if previous != attempt_id:
                errors.append(
                    f"events.json: run attempt {execution_attempt} is bound to multiple attempt IDs"
                )
    for number, record in attempt_by_number.items():
        if not isinstance(number, int):
            continue
        if bound_attempt_ids.get(number) != record.get("attempt_id"):
            errors.append(
                f"events.json: run attempt {number} is not tied to projection attempt_id {record.get('attempt_id')}"
            )
        boundary = first_event_by_attempt.get(number)
        if boundary is None or boundary.get("occurred_at") != record.get("started_at"):
            errors.append(
                f"run-projection.json: attempt {number} started_at must equal its first journal event"
            )
    if first_event_by_attempt.get(1, {}).get("type") != "run.started":
        errors.append("events.json: run attempt 1 must begin with run.started")
    if first_event_by_attempt.get(2, {}).get("type") != "recovery.started":
        errors.append("events.json: resumed run attempt 2 must begin with recovery.started")

    recovery_started = [event for event in events if event.get("type") == "recovery.started"]
    recovery_completed = [event for event in events if event.get("type") == "recovery.completed"]
    if len(recovery_started) != 1 or len(recovery_completed) != 1:
        errors.append("events.json: golden restart requires one recovery.started/completed pair")
    elif (
        recovery_started[0].get("data", {}).get("recovery_id")
        != recovery_completed[0].get("data", {}).get("recovery_id")
        or recovery_completed[0].get("sequence") != recovery_started[0].get("sequence") + 1
        or recovery_started[0].get("execution", {}).get("attempt") != 2
        or recovery_completed[0].get("execution", {}).get("attempt") != 2
    ):
        errors.append("events.json: recovery pair must be adjacent, identity-matched, and owned by attempt 2")
    resume_record = load_json(FIXTURES / "resume-record.json")
    approval_decided = next(
        (event for event in events if event.get("type") == "approval.decided"), None
    )
    if approval_decided is None:
        errors.append("events.json: golden restart has no approval.decided event")
    else:
        if resume_record.get("expected_sequence") != approval_decided.get("sequence") - 1:
            errors.append(
                "resume-record.json: expected_sequence must compare-and-swap the head immediately before approval.decided"
            )
        if (
            approval_decided.get("data", {}).get("resume_id")
            != resume_record.get("resume_id")
            or resume_record.get("result", {}).get("new_attempt_id")
            != attempt_by_number.get(2, {}).get("attempt_id")
        ):
            errors.append(
                "resume-record.json: accepted command must bind approval.decided and run attempt 2"
            )

    seen_events: set[str] = set()
    traversed_events: set[tuple[str, str, str | None, int, str]] = set()
    node_starts: dict[str, dict[str, Any]] = {}
    node_completions: dict[str, dict[str, Any]] = {}
    effect_starts: set[tuple[str, int]] = set()
    effect_completions: set[tuple[str, int]] = set()
    manifest_edges = {
        edge.get("edge_id"): edge
        for graph in manifest.get("graphs", [])
        for edge in graph.get("edges", [])
    }
    for event in events:
        event_id = event.get("event_id")
        cause = event.get("causation_event_id")
        if cause is not None and cause not in seen_events:
            errors.append(f"events.json sequence {event.get('sequence')}: causation must reference an earlier event")
        if isinstance(event_id, str):
            seen_events.add(event_id)
        execution = event.get("execution", {})
        for field, group in (("graph_id", "graphs"), ("node_id", "nodes"), ("tool_id", "tools")):
            value = execution.get(field)
            if value is not None and value not in known[group]:
                errors.append(f"events.json sequence {event.get('sequence')}: unknown {field} {value}")
        if event.get("type") in {"node.started", "node.completed"}:
            node_attempt_id = execution.get("node_attempt_id")
            node_id = execution.get("node_id")
            if (
                not isinstance(node_attempt_id, str)
                or node_id != event.get("subject", {}).get("id")
            ):
                errors.append(
                    f"events.json sequence {event.get('sequence')}: node event identity is incomplete or inconsistent"
                )
            else:
                destination = (
                    node_starts if event.get("type") == "node.started" else node_completions
                )
                if node_attempt_id in destination:
                    errors.append(
                        f"events.json: duplicate {event.get('type')} for {node_attempt_id}"
                    )
                destination[node_attempt_id] = event
        if event.get("type") in {"effect.started", "effect.completed"}:
            operation_id = execution.get("operation_id")
            operation_attempt = event.get("data", {}).get("operation_attempt")
            pair = (operation_id, operation_attempt)
            if (
                not isinstance(operation_id, str)
                or not isinstance(operation_attempt, int)
                or operation_attempt < 1
                or event.get("subject", {}).get("id") != operation_id
            ):
                errors.append(
                    f"events.json sequence {event.get('sequence')}: effect attempt identity is incomplete or inconsistent"
                )
            elif event.get("type") == "effect.started":
                if pair in effect_starts:
                    errors.append(
                        f"events.json: duplicate effect.started for {operation_id} attempt {operation_attempt}"
                    )
                effect_starts.add(pair)
            else:
                if pair not in effect_starts:
                    errors.append(
                        f"events.json sequence {event.get('sequence')}: effect.completed has no matching earlier start"
                    )
                if pair in effect_completions:
                    errors.append(
                        f"events.json: duplicate effect.completed for {operation_id} attempt {operation_attempt}"
                    )
                effect_completions.add(pair)
        if event.get("type") == "edge.traversed":
            data = event.get("data", {})
            edge_id = data.get("edge_id")
            if edge_id not in known["edges"]:
                errors.append(f"events.json sequence {event.get('sequence')}: unknown edge {edge_id}")
            elif isinstance(event.get("sequence"), int):
                edge = manifest_edges[edge_id]
                for field in ("on", "from", "to"):
                    if data.get(field) != edge.get(field):
                        errors.append(
                            f"events.json sequence {event.get('sequence')}: {field} does not match {edge_id}"
                        )
                if data.get("route_key") != edge.get("route_key"):
                    errors.append(
                        f"events.json sequence {event.get('sequence')}: route_key does not match {edge_id}"
                    )
                if event.get("subject", {}).get("id") != edge_id:
                    errors.append(
                        f"events.json sequence {event.get('sequence')}: edge subject does not match data.edge_id"
                    )
                traversed_events.add(
                    (
                        edge_id,
                        data.get("on"),
                        data.get("route_key"),
                        event["sequence"],
                        event.get("occurred_at"),
                    )
                )

    if set(node_starts) != set(node_completions):
        errors.append("events.json: node.started and node.completed must cover the same attempts")
    if effect_starts != effect_completions:
        errors.append(
            "events.json: every golden effect start must have exactly one completion with the same operation attempt"
        )
    if len(node_starts) != 15:
        errors.append(f"events.json: golden run must contain 15 complete node attempts, found {len(node_starts)}")
    expected_node_visits: list[dict[str, Any]] = []
    for node_attempt_id, started in sorted(
        node_starts.items(), key=lambda item: item[1].get("sequence", 0)
    ):
        completed = node_completions.get(node_attempt_id)
        if completed is None:
            continue
        if started.get("sequence", 0) >= completed.get("sequence", 0):
            errors.append(f"events.json: {node_attempt_id} completes before it starts")
        started_execution = started.get("execution", {})
        completed_execution = completed.get("execution", {})
        for field in ("graph_id", "node_id", "graph_instance_id", "node_attempt_id"):
            if started_execution.get(field) != completed_execution.get(field):
                errors.append(
                    f"events.json: {node_attempt_id} changes {field} between start and completion"
                )
        expected_node_visits.append(
            {
                "node_attempt_id": node_attempt_id,
                "graph_instance_id": started_execution.get("graph_instance_id"),
                "node_id": started_execution.get("node_id"),
                "attempt": 1,
                "status": completed.get("data", {}).get("status"),
                "started_at": started.get("occurred_at"),
                "completed_at": completed.get("occurred_at"),
            }
        )
        child_instance = completed.get("data", {}).get("child_graph_instance_id")
        if child_instance is not None:
            child_started = next(
                (
                    event
                    for event in events
                    if event.get("type") == "graph.started"
                    and event.get("execution", {}).get("graph_instance_id") == child_instance
                ),
                None,
            )
            child_completed = next(
                (
                    event
                    for event in events
                    if event.get("type") == "graph.completed"
                    and event.get("execution", {}).get("graph_instance_id") == child_instance
                ),
                None,
            )
            if (
                child_started is None
                or child_completed is None
                or not (
                    started["sequence"]
                    < child_started["sequence"]
                    < child_completed["sequence"]
                    < completed["sequence"]
                )
            ):
                errors.append(
                    f"events.json: call node {started_execution.get('node_id')} must span its child graph"
                )
    if projection.get("node_visits") != expected_node_visits:
        errors.append("run-projection.json: node_visits must exactly project all node attempt events")

    final_event = events[-1]
    only_run_id = next(iter(run_ids))
    if projection.get("run_id") != only_run_id:
        errors.append("run-projection.json: run_id does not match events.json")
    if projection.get("observed_through_sequence") != final_event.get("sequence"):
        errors.append("run-projection.json: observed sequence does not match the journal head")
    if final_event.get("type") != "run.completed":
        errors.append("events.json: the completed golden run must end with run.completed")
    if projection.get("status") != final_event.get("data", {}).get("status"):
        errors.append("run-projection.json: status does not match run.completed")
    projected_edges = {
        (
            item.get("edge_id"),
            item.get("on"),
            item.get("route_key"),
            item.get("sequence"),
            item.get("traversed_at"),
        )
        for item in projection.get("edge_traversals", [])
    }
    if projected_edges != traversed_events:
        errors.append("run-projection.json: edge_traversals must exactly match edge.traversed events")
    if len(known["edges"]) != 17:
        errors.append(
            f"manifest: golden topology must expose 17 semantically derived possible edges, found {len(known['edges'])}"
        )
    if len(projected_edges) != 13:
        errors.append(
            f"run-projection.json: completed golden run must contain 13 traversed edges, found {len(projected_edges)}"
        )
    for item in projection.get("graph_instances", []):
        if item.get("graph_id") not in known["graphs"]:
            errors.append(f"run-projection.json: unknown graph {item.get('graph_id')}")
    for item in projection.get("node_visits", []):
        if item.get("node_id") not in known["nodes"]:
            errors.append(f"run-projection.json: unknown node {item.get('node_id')}")

    checkpoint_ids = {item.get("checkpoint_id") for item in checkpoints}
    if projection.get("last_checkpoint_id") not in checkpoint_ids:
        errors.append("run-projection.json: last_checkpoint_id is absent from checkpoints.json")
    checkpoint_events = [
        event for event in events if event.get("type") == "checkpoint.committed"
    ]
    event_checkpoint_ids = {
        event.get("data", {}).get("checkpoint_id") for event in checkpoint_events
    }
    if checkpoint_ids != event_checkpoint_ids:
        errors.append("golden fixtures: checkpoints and checkpoint.committed events must be one-to-one")
    if len(checkpoints) != 14:
        errors.append(
            f"golden fixtures: node-boundary/effect policy requires 14 checkpoints, found {len(checkpoints)}"
        )

    expected_direct_boundaries = [
        "acme/orchestrator/issue-triage/v1#receive_issue",
        "acme/context/evidence-search/v1#build_query",
        "acme/context/evidence-search/v1#search_code",
        "acme/context/evidence-search/v1#search_docs",
        "acme/context/evidence-search/v1#merge_evidence",
        "acme/context/evidence-search/v1#rank_evidence",
        "acme/orchestrator/issue-triage/v1#gather_evidence",
        "acme/orchestrator/issue-triage/v1#decide_resolution",
        "acme/task/resolve-issue/v1#validate_request",
        "acme/task/resolve-issue/v1#create_issue",
        "acme/orchestrator/issue-triage/v1#resolve_issue",
        "acme/orchestrator/issue-triage/v1#commit_summary",
    ]
    for node_id in expected_direct_boundaries:
        completed_index = next(
            (
                index
                for index, event in enumerate(events)
                if event.get("type") == "node.completed"
                and event.get("execution", {}).get("node_id") == node_id
            ),
            None,
        )
        if completed_index is None or completed_index + 1 >= len(events):
            errors.append(f"events.json: missing completed boundary for {node_id}")
            continue
        completed = events[completed_index]
        boundary = events[completed_index + 1]
        if (
            boundary.get("type") != "checkpoint.committed"
            or boundary.get("causation_event_id") != completed.get("event_id")
        ):
            errors.append(
                f"events.json: {node_id} must commit its checkpoint immediately after completion"
            )
    summary_index = next(
        (
            index
            for index, event in enumerate(events)
            if event.get("type") == "node.completed"
            and event.get("execution", {}).get("node_id")
            == "acme/orchestrator/issue-triage/v1#summarize"
        ),
        None,
    )
    if (
        summary_index is None
        or summary_index + 2 >= len(events)
        or events[summary_index + 1].get("type") != "graph.completed"
        or events[summary_index + 2].get("type") != "checkpoint.committed"
        or events[summary_index + 2].get("causation_event_id")
        != events[summary_index + 1].get("event_id")
    ):
        errors.append(
            "events.json: summarize/final must commit after the root graph completion"
        )
    waiting_checkpoint = [
        event
        for event in checkpoint_events
        if event.get("data", {}).get("run_status") == "waiting_approval"
    ]
    if len(waiting_checkpoint) != 1:
        errors.append("events.json: approval wait must have exactly one durable checkpoint")
    for graph in manifest.get("graphs", []):
        if graph.get("recovery", {}).get("checkpoint_policy") != "node_boundaries":
            errors.append(
                f"{graph.get('graph_id')}: golden L2 graph must use node_boundaries checkpoint policy"
            )
    digests = {item.get("definition_digest") for item in checkpoints}
    digests.add(projection.get("definition_digest"))
    digests.add(manifest.get("definition_digest"))
    if len(digests) != 1:
        errors.append("golden fixtures: definition digests must agree")
    for checkpoint in checkpoints:
        if checkpoint.get("prompt_digest") != manifest.get("prompt_digest"):
            errors.append(
                f"{checkpoint.get('checkpoint_id')}: prompt_digest does not match the manifest"
            )
        if checkpoint.get("configuration_digest") != manifest.get("configuration_digest"):
            errors.append(
                f"{checkpoint.get('checkpoint_id')}: configuration_digest does not match the manifest"
            )

    graph_by_id = {graph.get("graph_id"): graph for graph in manifest.get("graphs", [])}
    terminal_node_ids = {
        node_id
        for graph in manifest.get("graphs", [])
        for node_id in graph.get("terminal_nodes", [])
    }
    expected_definition_pins = [
        {
            "id": graph["graph_id"],
            "digest": fixture_canonical_digest(graph_definition_projection(graph)),
        }
        for graph in manifest.get("graphs", [])
    ]
    contract_by_id = {
        contract.get("contract_id"): contract for contract in manifest.get("contracts", [])
    }
    run_started = next(
        (event for event in events if event.get("type") == "run.started"),
        None,
    )
    for checkpoint in checkpoints:
        checkpoint_id = checkpoint.get("checkpoint_id")
        if checkpoint.get("definition_pins") != expected_definition_pins:
            errors.append(
                f"{checkpoint_id}: definition_pins do not match canonical graph projections"
            )
        after_sequence = checkpoint.get("after_sequence")
        if not isinstance(after_sequence, int) or not 1 <= after_sequence <= len(events):
            errors.append(f"{checkpoint_id}: invalid after_sequence")
            continue
        checkpoint_event = events[after_sequence - 1]
        if (
            checkpoint_event.get("type") != "checkpoint.committed"
            or checkpoint_event.get("data", {}).get("checkpoint_id") != checkpoint_id
        ):
            errors.append(f"{checkpoint_id}: after_sequence does not name its commit event")
        expected_event_head_digest = fixture_canonical_digest(events[:after_sequence])
        if checkpoint.get("event_head_digest") != expected_event_head_digest:
            errors.append(f"{checkpoint_id}: event_head_digest does not match its event prefix")

        positions = checkpoint.get("positions", [])
        position_by_instance = {
            position.get("graph_instance_id"): position for position in positions
        }
        states = checkpoint.get("graph_states", [])
        state_by_instance = {
            state.get("graph_instance_id"): state for state in states
        }
        if len(position_by_instance) != len(positions):
            errors.append(f"{checkpoint_id}: duplicate graph-instance position")
        if len(state_by_instance) != len(states):
            errors.append(f"{checkpoint_id}: duplicate graph-instance state")
        if set(position_by_instance) != set(state_by_instance):
            errors.append(f"{checkpoint_id}: positions and graph_states must be one-to-one")

        for instance_id, state in state_by_instance.items():
            position = position_by_instance.get(instance_id, {})
            graph_id = state.get("graph_id")
            if graph_id != position.get("graph_id"):
                errors.append(f"{checkpoint_id}: {instance_id} crosses graph identity")
                continue
            graph = graph_by_id.get(graph_id, {})
            contract_id = graph.get("state_schema")
            if state.get("state_contract_id") != contract_id:
                errors.append(f"{checkpoint_id}: {instance_id} has the wrong state contract")
                continue
            contract = contract_by_id.get(contract_id, {})
            if (
                contract.get("kind") != "graph_state"
                or state.get("state_contract_digest") != contract.get("digest")
            ):
                errors.append(f"{checkpoint_id}: {instance_id} state contract digest is not pinned")
            if "value" in state:
                expected_state_digest = fixture_canonical_digest(state["value"])
                if state.get("state_digest") != expected_state_digest:
                    errors.append(f"{checkpoint_id}: {instance_id} state_digest does not verify")

        scheduler = checkpoint.get("scheduler", {})
        node_attempts = scheduler.get("node_attempts", [])
        ready_work = scheduler.get("ready_work", [])
        attempt_by_id = {
            attempt.get("node_attempt_id"): attempt for attempt in node_attempts
        }
        if len(attempt_by_id) != len(node_attempts):
            errors.append(f"{checkpoint_id}: scheduler node-attempt IDs must be unique")

        def canonical_key(value: Any) -> str:
            return json.dumps(
                value, ensure_ascii=False, sort_keys=True, separators=(",", ":")
            )

        attempt_keys = [
            canonical_key(attempt.get("schedule_key")) for attempt in node_attempts
        ]
        if len(set(attempt_keys)) != len(attempt_keys):
            errors.append(f"{checkpoint_id}: scheduler schedule keys must be unique")

        resolvable_input_digests = {
            state.get("state_digest")
            for state in states
            if isinstance(state.get("state_digest"), str)
        }
        result_by_node: dict[str, dict[str, Any]] = {}
        active_from_scheduler: dict[str, set[str]] = {}
        for attempt in node_attempts:
            node_attempt_id = attempt.get("node_attempt_id")
            graph_id = attempt.get("graph_id")
            node_id = attempt.get("node_id")
            graph_instance_id = attempt.get("graph_instance_id")
            schedule_key = attempt.get("schedule_key", {})
            call_path = schedule_key.get("graph_call_path", [])
            if (
                not call_path
                or call_path[0].get("call_node_id") is not None
                or call_path[0].get("invocation_path") != []
                or call_path[-1].get("graph_id") != graph_id
                or any(frame.get("call_node_id") is None for frame in call_path[1:])
            ):
                errors.append(
                    f"{checkpoint_id}: {node_attempt_id} has an invalid structural graph call path"
                )
            if schedule_key.get("node_attempt_number") != attempt.get("attempt_number"):
                errors.append(
                    f"{checkpoint_id}: {node_attempt_id} schedule key changes its attempt number"
                )
            if graph_id not in known["graphs"] or node_id not in known["nodes"]:
                errors.append(
                    f"{checkpoint_id}: {node_attempt_id} names an unknown graph or node"
                )
            if attempt.get("status") == "succeeded" and node_id in terminal_node_ids:
                errors.append(
                    f"{checkpoint_id}: succeeded Finish attempt {node_attempt_id} "
                    "must be consumed by graph completion"
                )
            if attempt.get("status") in {"running", "waiting_approval"}:
                active_from_scheduler.setdefault(graph_instance_id, set()).add(node_id)
            result_state = attempt.get("result_state")
            if isinstance(result_state, dict):
                result_by_node[node_id] = result_state
                state_contract_id = graph_by_id.get(graph_id, {}).get("state_schema")
                contract = contract_by_id.get(state_contract_id, {})
                if (
                    result_state.get("state_contract_id") != state_contract_id
                    or result_state.get("state_contract_digest") != contract.get("digest")
                ):
                    errors.append(
                        f"{checkpoint_id}: {node_attempt_id} result state is not contract-bound"
                    )
                if "value" in result_state:
                    if result_state.get("state_digest") != fixture_canonical_digest(
                        result_state["value"]
                    ):
                        errors.append(
                            f"{checkpoint_id}: {node_attempt_id} result-state digest does not verify"
                        )
                    contract_schema = contract_by_id.get(state_contract_id, {}).get(
                        "schema_ref"
                    )
                    schema = next(
                        (
                            item
                            for item in schemas.values()
                            if item.get("$id") == contract_schema
                        ),
                        None,
                    )
                    if schema is not None:
                        validate_contract_instance(
                            schema,
                            registry,
                            result_state["value"],
                            f"{checkpoint_id} {node_attempt_id} result state",
                            errors,
                        )
                resolvable_input_digests.add(result_state.get("state_digest"))

        build_result = result_by_node.get(
            "acme/context/evidence-search/v1#build_query"
        )
        code_result = result_by_node.get(
            "acme/context/evidence-search/v1#search_code"
        )
        docs_result = result_by_node.get(
            "acme/context/evidence-search/v1#search_docs"
        )
        if build_result and code_result and docs_result:
            resolvable_input_digests.add(
                fixture_canonical_digest(
                    {
                        "base_state_digest": build_result.get("state_digest"),
                        "branch_result_state_digests": [
                            code_result.get("state_digest"),
                            docs_result.get("state_digest"),
                        ],
                    }
                )
            )

        ready_ids: set[str] = set()
        ready_keys: set[str] = set()
        for work in ready_work:
            node_attempt_id = work.get("node_attempt_id")
            ready_ids.add(node_attempt_id)
            ready_keys.add(canonical_key(work.get("schedule_key")))
            attempt = attempt_by_id.get(node_attempt_id)
            compared_fields = (
                "graph_instance_id",
                "graph_id",
                "node_id",
                "schedule_key",
                "deadline_at",
                "input_state_digest",
            )
            if (
                attempt is None
                or attempt.get("status") != "ready"
                or any(attempt.get(field) != work.get(field) for field in compared_fields)
            ):
                errors.append(
                    f"{checkpoint_id}: ready work {node_attempt_id} does not resolve to one identical ready attempt"
                )
            if work.get("input_state_digest") not in resolvable_input_digests:
                errors.append(
                    f"{checkpoint_id}: ready work {node_attempt_id} has an unresolvable input-state digest"
                )
        expected_ready_ids = {
            attempt.get("node_attempt_id")
            for attempt in node_attempts
            if attempt.get("status") == "ready"
        }
        if ready_ids != expected_ready_ids or len(ready_ids) != len(ready_work):
            errors.append(
                f"{checkpoint_id}: ready work and ready node attempts must be one-to-one"
            )
        if len(ready_keys) != len(ready_work):
            errors.append(f"{checkpoint_id}: ready-work schedule keys must be unique")
        active_from_positions = {
            instance_id: set(position.get("active_node_ids", []))
            for instance_id, position in position_by_instance.items()
            if position.get("active_node_ids")
        }
        if active_from_positions != active_from_scheduler:
            errors.append(
                f"{checkpoint_id}: active node positions must match running/waiting scheduler attempts"
            )

        prefix = events[:after_sequence]
        started_effect_pairs = {
            (
                event.get("execution", {}).get("operation_id"),
                event.get("data", {}).get("operation_attempt"),
            )
            for event in prefix
            if event.get("type") == "effect.started"
        }
        completed_effect_pairs = {
            (
                event.get("execution", {}).get("operation_id"),
                event.get("data", {}).get("operation_attempt"),
            )
            for event in prefix
            if event.get("type") == "effect.completed"
        }
        for effect in checkpoint.get("effect_journal", []):
            status = effect.get("status")
            pair = (effect.get("operation_id"), effect.get("operation_attempt"))
            if status in {"started", "completed", "reconciliation_required"}:
                if pair not in started_effect_pairs:
                    errors.append(
                        f"{checkpoint_id}: effect journal {pair[0]} attempt {pair[1]} has no retained start"
                    )
            if status == "completed" and pair not in completed_effect_pairs:
                errors.append(
                    f"{checkpoint_id}: completed effect journal {pair[0]} attempt {pair[1]} has no retained completion"
                )

        budget = checkpoint.get("budget", {})
        expected_transitions = sum(
            event.get("type") == "node.started"
            for event in events[:after_sequence]
        )
        expected_model_calls = sum(
            event.get("type") == "model.started"
            for event in events[:after_sequence]
        )
        expected_tool_calls = sum(
            event.get("type") == "effect.started"
            for event in events[:after_sequence]
        )
        expected_retries = sum(
            event.get("type") == "node.retry_scheduled"
            for event in events[:after_sequence]
        )
        expected = {
            "transitions_used": expected_transitions,
            "model_calls_used": expected_model_calls,
            "tool_calls_used": expected_tool_calls,
            "retries_used": expected_retries,
        }
        for field, value in expected.items():
            if budget.get(field) != value:
                errors.append(f"{checkpoint_id}: {field} must reconstruct to {value}")

        if run_started is not None:
            started_at = datetime.fromisoformat(
                run_started["occurred_at"].replace("Z", "+00:00")
            )
            committed_at = datetime.fromisoformat(
                checkpoint["committed_at"].replace("Z", "+00:00")
            )
            expected_wall_clock = int((committed_at - started_at).total_seconds() * 1000)
            if budget.get("wall_clock_ms_used") != expected_wall_clock:
                errors.append(
                    f"{checkpoint_id}: wall_clock_ms_used must reconstruct to {expected_wall_clock}"
                )

        checkpoint_without_digest = {
            key: value for key, value in checkpoint.items() if key != "snapshot_digest"
        }
        expected_snapshot_digest = fixture_canonical_digest(checkpoint_without_digest)
        if checkpoint.get("snapshot_digest") != expected_snapshot_digest:
            errors.append(f"{checkpoint_id}: snapshot_digest does not verify")

    for graph_path in SOURCE_FIXTURE.glob("app/**/graph.go"):
        text = graph_path.read_text(encoding="utf-8")
        if text.count("var Graph =") != 1:
            errors.append(f"{graph_path.relative_to(ROOT)}: must contain exactly one Graph declaration")
        if "flow.Describe" in text or "flow.Outcomes" in text:
            errors.append(f"{graph_path.relative_to(ROOT)}: repeats derived public-contract metadata")
    for tool_path in SOURCE_FIXTURE.glob("app/tools/**/tool.go"):
        text = tool_path.read_text(encoding="utf-8")
        if text.count("var Tool =") != 1:
            errors.append(f"{tool_path.relative_to(ROOT)}: must contain exactly one Tool declaration")
        if "tool.Describe" in text or "tool.Outcomes" in text:
            errors.append(f"{tool_path.relative_to(ROOT)}: repeats derived public-contract metadata")
    for node_path in SOURCE_FIXTURE.glob("app/**/node_*.go"):
        expected = "".join(part.capitalize() for part in node_path.stem.removeprefix("node_").split("_"))
        exported = re.findall(r"^func\s+([A-Z][A-Za-z0-9_]*)\s*\(", node_path.read_text(encoding="utf-8"), re.MULTILINE)
        if exported != [expected]:
            errors.append(
                f"{node_path.relative_to(ROOT)}: must declare exactly the {expected} handler"
            )
    definition_directories = {
        path.parent
        for declaration_name in ("graph.go", "tool.go")
        for path in SOURCE_FIXTURE.glob(f"app/**/{declaration_name}")
    }
    for definition_directory in sorted(definition_directories):
        expected_package = definition_directory.parent.name.replace("_", "")
        for go_path in sorted(definition_directory.glob("*.go")):
            match = re.search(
                r"^package\s+([a-z][a-z0-9_]*)\s*$",
                go_path.read_text(encoding="utf-8"),
                re.MULTILINE,
            )
            if match is None or match.group(1) != expected_package:
                errors.append(
                    f"{go_path.relative_to(ROOT)}: package must derive only from final "
                    f"non-version segment as {expected_package}"
                )
    for go_path in SOURCE_FIXTURE.rglob("*.go"):
        text = go_path.read_text(encoding="utf-8")
        if "wf." in text or "GraphID" in text or "ToolID" in text:
            errors.append(f"{go_path.relative_to(ROOT)}: contains obsolete or explicit identity syntax")


def main() -> int:
    errors: list[str] = []
    check_explanatory_pages(errors)
    check_local_documentation_assets(errors)
    check_ijson_schema_bounds(errors)
    registry, schemas = schema_registry(errors)
    check_fixtures(registry, schemas, errors)
    check_schema_guards(registry, schemas, errors)
    check_config_fixtures(registry, schemas, errors)
    load_scenarios(errors)
    check_coverage(errors)
    check_golden_semantics(registry, schemas, errors)
    if errors:
        print("Wayfoundry documentation checks failed:", file=sys.stderr)
        for error in errors:
            print(f"- {error}", file=sys.stderr)
        return 1
    print("Wayfoundry documentation checks passed.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
