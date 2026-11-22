# Wayfoundry

Wayfoundry is a proposed convention-first Go runtime for durable, inspectable workflow graphs. This repository currently contains the runtime specification, documentation, schemas, conformance cases, and a static run viewer. It does **not** contain the runtime implementation.

Specification identity: `WAYFOUNDRY-RUNTIME 0.1.0-draft`

Target language: Go 1.27

Core architecture: [`AI-HARNESS-ARCH 1.0.0` at commit `66aeb8342ca2aa459479de80969793dfd946c2e0`](https://github.com/dustinnoe/workflow-harness-architecture/blob/66aeb8342ca2aa459479de80969793dfd946c2e0/docs/architecture/AI_HARNESS_ARCHITECTURE.md)

## Read the specification

The documentation is arranged in two layers:

- **Learn, Build, and Operate** explain the design in plain language. These pages are explanatory and non-normative.
- **Reference** contains the normative requirements, machine-readable schemas, and conformance cases.

The generated site is a review surface over the specification, not a second specification.

## Preview locally

Python 3.11 or newer is required for the documentation toolchain.

```powershell
py -3.11 -m venv .venv
.\.venv\Scripts\python -m pip install -r requirements-docs.txt
.\.venv\Scripts\zensical serve
```

Open `http://localhost:8000`.

On macOS or Linux, activate the virtual environment from `.venv/bin` and use the same `pip`, `zensical`, and Python commands.

The site uses no remote runtime assets. Mermaid 12.3.0 is pinned and vendored under `docs/assets/vendor/mermaid/`, so diagrams and the run viewer continue to work without a content-delivery network after the local server starts.

## Run the release checks

```powershell
.\.venv\Scripts\python scripts\generate_coverage.py
.\.venv\Scripts\python scripts\check_docs.py
.\.venv\Scripts\zensical build --clean --strict
```

The first command deterministically regenerates the requirement coverage matrix. The second checks page metadata, complete scenario coverage, JSON and YAML schemas, and golden fixtures. The third builds the static documentation and treats broken links or anchors as errors.

## Repository status

- Runtime implementation: not started
- Specification maturity: draft
- Claimed conformance: none
- Documentation publication: local only
- Project name: working name; complete a formal trademark check before publication
- Go module path: intentionally unset until a remote namespace exists
- License: not yet selected

The absence of a license means no permission is granted beyond rights provided by applicable law.
