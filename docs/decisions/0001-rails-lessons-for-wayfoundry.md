---
title: Rails lessons translated for Wayfoundry
summary: The primary-source history behind Wayfoundry's convention-driven design, and the places where a Go workflow runtime deliberately differs.
status: explained
audience: runtime maintainers, specification reviewers, and framework designers
normative: false
requirements: ["WF-CONVENTION-001", "WF-COMPILER-001", "WF-GENERATOR-002", "WF-MANIFEST-001", "WF-INSPECT-001"]
---

# Rails lessons translated for Wayfoundry

> **Explanatory, non-normative.** This record explains design rationale; it does not create runtime requirements.
>
> This is a design-history record, not a source of runtime requirements. The governing rules live in the [runtime specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md), [application conventions](../reference/specification/APPLICATION_CONVENTIONS.md), and [manifest, events, and inspection specification](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md).

## What is this decision?

Wayfoundry adopts a Rails-like posture toward recurring workflow decisions: choose a coherent default, encode routine meaning in conventions, keep the author-facing declaration small, and make the expanded system easy to inspect. It translates those lessons into typed Go, compilation, durable identities, and explicit security boundaries rather than copying Ruby metaprogramming.

## Why learn from Rails?

Rails was extracted from Basecamp rather than designed only as an abstract framework. In the [2004 first-release account](https://signalvnoise.com/archives/000766), David Heinemeier Hansson described it as the infrastructure already used to build the product and emphasized that the core was small enough for one person to understand. The [first public announcement](https://rubytalk.org/t/ann-rails-0-5-0-the-end-of-vaporware/12744) connected a full stack, DRY, little repeated configuration, and fast feedback from the beginning.

Later first-party descriptions make the design motivation explicit:

- The [Rails Doctrine](https://rubyonrails.org/doctrine) treats programmer happiness, Convention over Configuration, an integrated “omakase” stack, and beautiful domain-oriented code as related choices.
- The [Rails philosophy guide](https://guides.rubyonrails.org/getting_started.html#rails-philosophy) explains DRY as keeping knowledge in one authoritative representation and conventions as an alternative to configuring routine details.
- The [autoloading guide](https://guides.rubyonrails.org/autoloading_and_reloading_constants.html#project-structure) shows filenames matching constants and directories acting as namespaces.
- The [generator guide](https://guides.rubyonrails.org/generators.html) shows that scaffolding, preview, and consistent placement operationalize conventions.
- The [command-line guide](https://guides.rubyonrails.org/command_line.html#inspecting-a-rails-application) and [routing guide](https://guides.rubyonrails.org/routing.html#inspecting-routes) expose the expanded application, including ordering and source locations.

The historical lesson is not “short code at any cost.” It is that one concise, authoritative declaration becomes powerful when a framework supplies well-chosen defaults and can explain exactly what it inferred.

## Who is this for?

This record helps runtime maintainers judge new features, helps specification reviewers understand why conventions are strict, and gives application authors context for the “Wayfoundry way.” It is also a guard against superficial imitation: Go and recoverable workflow execution have constraints that Rails did not share.

## When does this decision apply?

It applies when choosing application layout, DSL vocabulary, generators, defaults, compiler diagnostics, inspection surfaces, and extension points. It does not settle an individual workflow’s business behavior; those decisions remain in graph contracts and application code.

## Where is the translation visible?

| Rails lesson | Wayfoundry translation | Deliberate boundary |
| --- | --- | --- |
| Convention over Configuration | Category, graph ID, version, tool namespace, and discovery follow a canonical tree (`WF-CONVENTION-*`, `WF-NAME-*`, `WF-FILE-*`). | Durable identity changes are explicit migrations, not invisible filename refactors. |
| DRY | Go declarations are compiled once into registration data and a canonical manifest (`WF-COMPILER-*`, `WF-MANIFEST-*`). | Authors do not maintain a second topology file for visualization. |
| Omakase | The runtime presents coherent defaults for scheduling, contracts, events, effects, local persistence, and inspection. | Narrow adapters remain available where the specification defines them; configuration cannot weaken architecture rules. |
| Beautiful, readable DSLs | `flow.Chain`, `flow.Edges`, `flow.Router`, `flow.Parallel`, `flow.Loop`, and child calls form one small visual vocabulary across all categories (`WF-DSL-*`, `WF-FLOW-*`). | Connectivity remains statically discoverable; [decision 0003](0003-explicit-graphs-and-controls.md) unifies all three categories on one concise explicit-graph model. |
| Semantic directories | `app/orchestrators`, `app/tasks`, `app/contexts`, `app/tools`, and `app/core` communicate responsibility before a file is opened. | Go still uses explicit packages and generated registration; there is no magical runtime autoloading. |
| Generators | `wayfoundry` scaffolds matching graph/tool, contract, and test files (`WF-GENERATOR-*`). | Generated output is reviewable and validation remains the source of correctness. |
| Introspection | The manifest exposes the expanded topology and source locations; events expose execution history (`WF-MANIFEST-*`, `WF-INSPECT-*`). | Source parsing alone is not treated as run history or proof that an effect occurred. |
| Integrated systems | Effects, approvals, recovery, artifacts, observation, and visualization share identities and contracts. | Domain systems remain behind tools, and private graph state remains private. |
| Programmer happiness | Useful defaults, fast checks, previews, source-linked errors, and an obvious next file reduce friction. | Pleasant syntax never substitutes for authorization, validation, limits, or uncertain-outcome handling. |

## How should future changes use it?

For a proposed feature, ask:

1. Does it remove a recurring decision or merely add another option?
2. Is each fact represented once and expanded by the compiler?
3. Can a newcomer find its home from the application tree?
4. Can inspection explain the inferred result and point back to source?
5. Does the default work as part of the whole runtime?
6. Is an escape hatch explicit, narrow, and visible in the manifest?
7. Does the feature preserve contracts, capability boundaries, replay safety, and private state?

The final question is the main difference between borrowing Rails’ ergonomics and copying its implementation techniques.

## What do I write or configure?

Nothing is configured from this record. Its translation appears in the normative application tree, restricted Go DSL, generated manifest, CLI, and integrated runtime defaults. A proposed change updates those authoritative specifications first and then updates this rationale if the design lesson changes.

## What does Wayfoundry guarantee?

This record guarantees no runtime behavior. It explains why the normative documents choose conventions, static compilation, generated registration, cohesive defaults, and strong inspection. Runtime guarantees come only from cited `WF-*` requirements and a deployment’s conformance evidence.

## What can fail?

The translation fails if it copies Ruby’s runtime mechanisms instead of its design outcomes, hides inference from inspection, infers durable identity through an untracked rename, or lets brevity weaken contracts and security. It also fails if conventions accumulate without a coherent default path and become configuration by another name.

## Where is it specified?

- [Application conventions](../reference/specification/APPLICATION_CONVENTIONS.md): paths, names, compiler, generators, and generated registry.
- [Runtime specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): restricted DSL, integrated defaults, security, CLI, and conformance.
- [Manifest, events, and inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md): introspection and visualization model.

## Terms used here

| Term | Meaning |
| --- | --- |
| Convention | A documented default meaning derived from a name, path, or standard declaration. |
| DRY | Keeping one authoritative representation of a fact instead of repeating it. |
| Omakase | A curated set of defaults designed to work well together. |
| Introspection | Asking the system to explain its compiled structure or execution record. |
| Escape hatch | An explicit, exceptional override for a case the normal convention cannot express. |

## Primary sources

- David Heinemeier Hansson, [Rails: The infrastructure behind Basecamp](https://signalvnoise.com/archives/000766), 2004.
- David Heinemeier Hansson, [Rails 0.5.0: The end of vaporware](https://rubytalk.org/t/ann-rails-0-5-0-the-end-of-vaporware/12744), 2004.
- Ruby on Rails, [The story behind Rails at O’Reilly](https://rubyonrails.org/2005/3/11/the-story-behind-rails-at-oreilly), 2005.
- David Heinemeier Hansson, [The Rails Doctrine](https://rubyonrails.org/doctrine).
- Ruby on Rails Guides, [Getting Started](https://guides.rubyonrails.org/getting_started.html), [Autoloading](https://guides.rubyonrails.org/autoloading_and_reloading_constants.html), [Generators](https://guides.rubyonrails.org/generators.html), [Command Line](https://guides.rubyonrails.org/command_line.html), and [Routing](https://guides.rubyonrails.org/routing.html).
