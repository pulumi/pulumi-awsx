# AWSX AI Harness

This is intentionally small. `AGENTS.md` already owns the command list,
generated-file rules, and basic repo map. Do not duplicate those here.

Current harness files:

- `docs/ai-harness/testing.md` - how to choose and write new AWSX tests.
- `.agents/skills/triage-provider-issue/SKILL.md` - APM-managed initial issue
  assessment when ownership or the next evidence artifact is unclear.
- `.agents/skills/stage-pulumi-provider-repro/SKILL.md` - APM-managed durable
  Pulumi repro staging.
- `.agents/skills/component-abstractions/SKILL.md` - APM-managed general
  Pulumi component abstraction design guidelines for new `awsx-next/**`
  components.
- `REVIEW.md` - AWSX-specific review notes.
- `.agents/skills/awsx-component-design/SKILL.md` - tactical maintenance
  workflow for existing `awsx/**` component shape (routes new `awsx-next/**`
  components to `component-abstractions` and `awsx-next/AGENTS.md`).
- `.agents/skills/awsx-breaking-change-evaluation/SKILL.md` - compatibility
  and schema public-surface review workflow.
- `.agents/skills/awsx-test-authoring/SKILL.md` - test-selection and assertion
  guidance for `awsx/**` and `awsx-next/**` changes.
- `.agents/skills/awsx-aws-service-validation/SKILL.md` - AWS service fact,
  docs, provider-surface, and regional availability validation.
- `.claude/skills/` - symlinks to `.agents/skills/` directories for Claude
  Code.

Routing:

- Use `AGENTS.md` first for repo map, commands, generated boundaries, and
  required validation.
- Use `REVIEW.md` for the short AWSX-specific review checklist.
- Treat repo-owned `.agents/skills/awsx-*` entries as the source of truth for
  AWSX skill content. Shared provider skills are declared in `apm.yml` and
  deployed locally; do not edit the deployed copies.
- Start with `$triage-provider-issue` when ownership or the next evidence
  artifact is unclear. Use `$stage-pulumi-provider-repro` when triage selects a
  durable Pulumi repro.
- Treat prior rollout summaries, memories, or old worktree diffs for the same
  issue as historical attempts, not accepted design guidance.
- Use the `.agents/skills/awsx-*` skills for detailed tactical guidance:
  existing component shape, breaking-change evaluation, test authoring, and AWS
  service fact validation. Use `component-abstractions` and
  `awsx-next/AGENTS.md` for new `awsx-next/**` component design.
Add to this harness only when there is concrete AWSX guidance to capture. A new
doc or skill should answer a question that `AGENTS.md`, `DEVELOPMENT.md`, and
the source code do not already answer.

Known remaining gaps:

- component invariant audit for parentage, `registerOutputs`, and region
  propagation;
- where modern component snapshot/replay fixtures should live: section 3;
- final AWSX abstraction admission rules, especially the L2/L2.5/L3 boundary:
  this is intentionally not part of the current tactical skills.
