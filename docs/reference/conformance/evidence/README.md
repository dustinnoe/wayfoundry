# Requirement evidence records

These JSON files are the authored traceability layer between the normative
specification and the explanatory documentation. They are not generated from
requirement IDs. Each family file names one `public_page`; the generator renders
the authored content into that page. A record is accepted only when it carries
all three of the following:

1. `explanation_text` written in plain language;
2. a distinct `worked_example`, backed by at least one existing target in the
   `evidence` array; and
3. one requirement-scoped scenario with `kind`, `level`, `given`, `when`,
   `observe`, and `expect` fields.

One public page can contain evidence for several requirements, but every
requirement keeps its own generated explanation anchor, example anchor, and
assertion. Listing an ID in a family index or in a scenario's
`related_requirement_refs` array is not evidence. Generation is presentation
only; it does not invent, summarize, or paraphrase authored evidence.

An evidence item uses `kind: artifact`, `planned_fixture`,
`proposed_input_output`, or `command`. Artifacts point to existing files.
Planned fixtures remain explicit implementation gates and stay under
`docs/reference/conformance/cases/`; they are not presented as existing tests.
Proposed vectors and commands point to an exact fragment that renders the input
and output or command text; a page-level link is not enough. For compact draft
input, the generator also accepts strings prefixed by `artifact:`,
`planned_fixture:`, `proposed_input_output:`, or `command:`. A `proposed:`
string is rendered into a requirement-specific code vector rather than being
mislabelled as an existing artifact.

During draft integration, `family` and `public_page` may be omitted when the
requirement family has a standard public page. A record may use `explanation`
as an alias for `explanation_text`; omitted titles and scenario/assertion IDs
derive deterministically from the exact requirement ID. The generated matrix
always uses the normalized form.

`API.json` is the complete template for one requirement family. Add other
families as separate files, then run `python scripts/generate_coverage.py`.
The generator refuses duplicate records and leaves missing requirements
visibly incomplete. `python scripts/check_docs.py` rejects incomplete or
non-substantive evidence.
