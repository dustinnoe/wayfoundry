---
title: Documentation standard
status: explained
audience: contributor
normative: false
requirements: []
---

# Documentation standard

> **Explanatory, non-normative.** This page governs how the design is explained; it does not change runtime behavior.

Wayfoundry treats clear explanation as a design test. A behavior is not ready to implement when its author cannot explain it without hidden assumptions.

## One authority, two reading layers

Normative reference pages define requirements. Learn, Build, Operate, Decisions, and example pages explain those requirements. Explanatory pages link to requirement IDs and never create a new default or guarantee.

When an explanation exposes a missing decision, update the normative specification first. Then update the explanation and coverage record in the same change.

## Required page questions

Every public concept page uses these exact level-two headings in this exact order:

1. What is it?
2. Why does it exist?
3. What do I write or configure?
4. What does Wayfoundry guarantee?
5. What can fail?
6. Where is it specified?

Authors do not rename, combine, reorder, interpose, or add level-two headings. Optional material uses level-three subsections under the applicable required question. This fixed shape makes every explanation predictable for people, documentation checks, and machine readers.

## Page metadata

Explanatory pages declare:

- `status`: `draft`, `explained`, or `validated`.
- `audience`: the least-experienced intended reader.
- `normative: false`.
- `requirements`: governing requirement IDs, when applicable.

`validated` means an independent reviewer successfully completed a teach-back and found no unstated decision. It does not mean the runtime behavior has been implemented.

## Plain-language rules

- Define a specialized term the first time it appears.
- Prefer a concrete subject and verb over an abstract noun.
- Keep paragraphs focused on one idea.
- Show a small example before a complete example.
- Explain every diagram in surrounding text.
- State failure behavior beside normal behavior.
- Label proposed APIs and unimplemented behavior.
- Do not leave unresolved placeholders in validated pages.

Readability scores are not acceptance tests. A short sentence can still hide an undecided behavior.

## Implementation-readiness gate

Runtime implementation may begin only when:

- Every normative requirement appears in the coverage matrix.
- Every public concept has a validated explanation.
- The golden issue-triage example can be followed without inventing a decision.
- Security, effects, scheduling, recovery, and visualization each include a failure case.
- Schemas and fixtures pass the repository checks.
- The documentation site builds in strict mode without warnings.
