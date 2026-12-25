---
title: Documentation standard
summary: Writing style, structure, and verification rules for Wayfoundry's Rails Guides-inspired documentation.
status: explained
audience: contributor
normative: false
requirements: []
---

# Documentation Standard

<div class="wf-prologue" markdown="1">

This guide explains how Wayfoundry documentation is written, structured, and verified. Wayfoundry follows the accessible, progressive writing style of the [Ruby on Rails Guides](https://guides.rubyonrails.org/), paired with strict automated traceability back to the normative runtime specification.

After reading this guide, you will know:

- How explanatory guides relate to the authoritative specification.
- The required structure of every Wayfoundry guide (prologue, numbered chapters, callouts, and specification links).
- How to explain directories, generated files, commands, and failure modes so readers are never left guessing.
- How automated checks keep guides, schemas, fixtures, and requirement evidence in sync.

</div>

!!! info "Explanatory, non-normative"
    This page governs how Wayfoundry's documentation is written and checked. It does not change runtime behavior.

---

## 1. One Authority, Two Reading Layers

Wayfoundry keeps its documentation in two clearly separated layers:

1. **Guides and Tutorials (`Learn`, `Build`, `Operate`, `Examples`, and `Decisions`):** Warm, thorough, step-by-step explanations written in plain English. They teach concepts progressively, show runnable examples, and anticipate the questions a newcomer asks.
2. **Reference (`Specification`, `Schemas`, `Conformance`, and `Glossary`):** The strict rulebook (`WF-*` requirements), JSON Schema 2020-12 definitions, scenario assertions, and generated requirement evidence catalog.

If an explanatory guide and the normative specification ever disagree, the specification wins. Explanatory prose never introduces new defaults, guarantees, or uppercase requirement keywords (`MUST`, `SHOULD`, `MAY`). When writing a guide exposes an undocumented design decision, update the normative specification first, then update the guide and evidence records in the same change.

---

## 2. Anatomy of a Wayfoundry Guide

Inspired by the [Ruby on Rails Guides Guidelines](https://guides.rubyonrails.org/rails_guides_guidelines.html), every public guide under `docs/learn/`, `docs/build/`, and `docs/operate/` follows a predictable, reader-friendly shape:

### 2.1 Front Matter

Every explanatory page declares YAML front matter:

```yaml
---
title: Application Layout
summary: A complete tour of every directory and file in a Wayfoundry project — who creates it, whether you edit it, and whether you commit it.
status: validated
audience: application authors, code reviewers, and tooling authors
normative: false
requirements: ["WF-CONVENTION-001", "WF-COMPILER-001"]
---
```

- `status`: `draft`, `explained`, or `validated`. All public `Learn`, `Build`, and `Operate` guides are `validated` once reviewed for completeness and accuracy.
- `audience`: the least-experienced intended reader.
- `normative`: always `false` on explanatory guides.
- `requirements`: governing `WF-*` requirement IDs, when applicable.

### 2.2 Guide Prologue

Every guide opens with a `.wf-prologue` block right below the `#` page title. The prologue tells the reader in 1–2 friendly sentences what the guide covers, followed by the exact lead-in:

> **After reading this guide, you will know:**

and 3–6 concrete bullet points summarizing what the reader will be able to understand or do by the end of the page. Immediately after the prologue, include a short `!!! info "Explanatory, non-normative"` callout linking to the governing specification pages.

### 2.3 Numbered Chapters in Title Case

Organize each guide into progressive, numbered level-two chapters (`## 1. ...`, `## 2. ...`, `## 3. ...`) and optional numbered subsections (`### 2.1 ...`, `### 2.2 ...`) using Title Case:

- Capitalize major words; keep short prepositions, conjunctions, articles, and forms of "to be" lowercase unless they start the heading.
- Preserve code formatting inside headings (for example, ``### 3.1 The `app/` Directory``).
- Let the topic dictate the natural sequence of chapters: introduce the concept, walk through concrete files or commands step by step, explain what happens under the hood, cover edge cases and failure modes, and close with links to the authoritative specification and next guide.

### 2.4 Callouts (`NOTE`, `TIP`, `WARNING`)

Use Zensical admonitions to answer the reader's next question right where it arises:

- `!!! note` — Clarifies framework behavior, ownership (such as auto-generated vs hand-edited files), or defaults.
- `!!! tip` — Shares helpful shortcuts, CLI flags, or cross-references to related guides.
- `!!! warning` — Highlights pitfalls, destructive commands, security boundaries, or things that can break compatibility.

---

## 3. Leaving No Questions Unanswered

A terse summary can still confuse a reader. Every guide follows these clarity standards:

- **Explain every file and directory thoroughly:** Whenever you show a directory tree, accompany it with a clear table and per-directory breakdown stating **who creates it**, **when it is created** (scaffolding, compile/development time, or runtime), **whether you edit it by hand**, **whether to commit it to Git**, and **what goes inside**.
- **Define specialized terms at first use:** Explain terms like *manifest*, *projection*, *idempotency key*, or *owner epoch* in plain language the first time they appear.
- **Start small, then build up:** Show the smallest working snippet before showing a complete multi-file example.
- **Explain commands and their output:** When showing a CLI command, state what it reads, what files it creates or updates, and what a typical output looks like.
- **Provide linked `Bash` and `PowerShell` tabs for CLI commands:** In `docs/` pages, present shell commands using paired `=== "Bash"` (first/default) and `=== "PowerShell"` tabs so Zensical's linked tab switcher (`content.tabs.link`) updates every example together across the site. Use `\` line continuations and `./` paths in Bash, and `` ` `` line continuations and `.\` paths where appropriate in PowerShell. For inline JSON payloads in PowerShell, pipe JSON to `--input -` (for example, `'{"message": "Hello"}' | wayfoundry run ... --input -`) rather than passing unescaped single-quoted `--input-json` arguments, which Windows PowerShell 5.1 and PowerShell `<7.3` mangle before invoking native executables. In standalone GitHub-rendered `README.md` files outside `docs/`, use clearly labeled Bash and PowerShell code blocks instead of `===` tabs.
- **Pair normal behavior with failure behavior:** Explain what fails, when it is caught (compile time vs startup vs runtime), and how to fix it.
- **Explain every diagram in surrounding prose:** Diagrams reinforce text; they never replace it.
- **Keep links descriptive:** Write `See the [Application Layout](application-layout.md) guide` rather than `click here`.
- **Keep guides clean of raw evidence dumps:** Machine-rendered per-requirement evidence lives in the [Requirement Evidence Catalog](conformance/REQUIREMENT_EVIDENCE.md) under **Reference → Conformance**, keeping guides focused and easy to read while preserving 100% requirement traceability.

---

## 4. Automated Verification Gate

Every documentation change is verified with four commands before merging:

=== "Bash"

    ```bash
    .venv/bin/python scripts/generate_coverage.py
    .venv/bin/python scripts/check_docs.py
    node wayfoundry-ui/scripts/test_viewer.cjs
    .venv/bin/zensical build --clean --strict
    ```

=== "PowerShell"

    ```powershell
    .\.venv\Scripts\python scripts\generate_coverage.py
    .\.venv\Scripts\python scripts\check_docs.py
    node wayfoundry-ui\scripts\test_viewer.cjs
    .\.venv\Scripts\zensical build --clean --strict
    ```

These checks confirm that:

- Every normative `WF-*` requirement has authored plain-language evidence, a worked example, and a scenario assertion in the coverage matrix and [Requirement Evidence Catalog](conformance/REQUIREMENT_EVIDENCE.md).
- Every public guide includes valid front matter, a prologue with learning outcomes, numbered chapters, a non-normative notice, and zero uppercase normative keywords in prose.
- All JSON schemas, configuration examples, golden fixtures, and the offline run viewer pass validation.
- The Zensical documentation site builds in strict mode with zero broken links or anchors.
