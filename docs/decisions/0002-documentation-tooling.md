---
title: Documentation tooling
status: explained
audience: documentation contributor
normative: false
requirements: []
---

# Documentation tooling

> **Explanatory, non-normative.** This decision controls the local documentation toolchain. It does not define runtime behavior.

## What did we choose?

Wayfoundry uses [Zensical](https://zensical.org/) to turn the Markdown under `docs/` into a local, searchable site. The repository keeps the familiar MkDocs layout and a root `mkdocs.yml`, so the content remains ordinary Markdown rather than becoming tool-specific application code.

The documentation dependencies are pinned in `requirements-docs.txt`. The site uses no analytics, publication job, hosted service, or remotely loaded font. It falls back to local system fonts and bundles its scripts and styles into the generated site.

## Why does it exist?

The site is a design review surface. Search, navigation, diagrams, source examples, schemas, and the run viewer put the whole proposal in one place before anyone implements the runtime.

Zensical provides a [MkDocs migration path](https://zensical.org/docs/compatibility/mkdocs/migration/), [Mermaid diagrams](https://zensical.org/docs/authoring/diagrams/), and [strict link and anchor validation](https://zensical.org/docs/setup/validation/). Its [font configuration](https://zensical.org/docs/setup/fonts/#autoloading) also permits remote font loading to be disabled. This avoids adding a new Material for MkDocs dependency while that project’s [package notice](https://pypi.org/project/mkdocs-material/) announces its May 5, 2027 end of life.

## What do I write or configure?

Write portable Markdown in `docs/`, add the page to the explicit navigation in `mkdocs.yml`, and use only the extensions already configured there. Do not add hooks, custom plugins, remote scripts, analytics, or publishing configuration in this milestone.

Preview locally:

```text
zensical serve
```

Run the release build:

```text
zensical build --clean --strict
```

## What does the toolchain guarantee?

The strict build reports broken internal links and anchors. The separate repository checker validates documentation metadata, requirement coverage, schemas, and fixtures. A successful build does not prove that a runtime requirement is correct; human or agent teach-back review remains part of validation.

## What can fail?

A page can explain the wrong behavior while still building successfully. A dependency update can also change rendering or validation. Exact pins, the plain-language standard, schema checks, fixture checks, and independent review address different parts of that risk.

## Where is it specified?

- The repository-root `mkdocs.yml` contains the local site configuration.
- The repository-root `requirements-docs.txt` pins the toolchain.
- [Documentation standard](../reference/DOCUMENTATION_STANDARD.md) defines page maturity and the implementation gate.
