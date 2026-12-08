---
name: awsx-component-design
description: Tactical maintenance guidance for existing schema-generated awsx/** components in pulumi-awsx. Routes new awsx-next/** component design to component-abstractions and awsx-next/AGENTS.md. Use when modifying existing awsx/** args, outputs, child resource ownership, child exposure, naming, provider/options/region propagation, defaults, or registerOutputs.
---

# AWSX Component Design

Use this skill after the change is already considered in scope for AWSX. Do not
use it to decide whether AWSX should add a new abstraction.

## Route By Architecture

- **All new components belong in `awsx-next/**`:** Do not use the `awsx/**` rule
  files below for `awsx-next/**` work. Use `component-abstractions` for general
  component design and `awsx-next/AGENTS.md` for source-based plugin exports,
  schema inference, and multi-provider destination rules.
- **Existing `awsx/**` maintenance only:** Use the rule files below when
  maintaining existing schema-generated components under `awsx/**`. Existing
  `awsx/**` components preserve released generated-schema shapes, pass-through
  args, and exposed child resources for backwards compatibility even where they
  differ from `component-abstractions`.

For implementation command flow, generated-file boundaries, and source
locations, use `AGENTS.md`. For tests, use `$awsx-test-authoring`. For
compatibility review, use `$awsx-breaking-change-evaluation`. For AWS service
facts, use `$awsx-aws-service-validation`.

## Rule Index (Existing `awsx/**` Only)

- `rules/args-component-contract.md`: generated `schema.<Component>Args`
  contracts, pass-through preservation, schema-safe shapes, and duplicate knobs.
- `rules/outputs-and-exposed-children.md`: existing generated output contracts,
  exposed child resources, private helper resources, and `registerOutputs`.
- `rules/conditional-children.md`: optional child resources, skip/create/adopt
  controls, and conditional outputs.
- `rules/child-resource-ownership.md`: child parents, helper parent parameters,
  nested resources, and ordering.
- `rules/child-resource-names.md`: stable child logical names and rename risk.
- `rules/provider-options-region.md`: provider inheritance, option composition,
  aliases, top-level `region`, and regional child resources.
- `rules/defaults-owned-by-awsx.md`: sensible defaults, override paths,
  provider/service defaults, and default-created supporting resources.

## How To Use

1. Confirm whether the work is in `awsx-next/**` or existing `awsx/**`. If it is
   a new component or `awsx-next/**` work, stop using these rules and switch to
   `component-abstractions` + `awsx-next/AGENTS.md`.
2. For existing `awsx/**` maintenance, identify which part of the component
   contract is changing and read the matching rule file before designing or
   reviewing the code.
3. Validate the proposed shape against nearby `awsx/**` components, the installed
   `@pulumi/aws` resource surface, and AWS docs when the design depends on
   service behavior. Use `$awsx-aws-service-validation` when the service fact is
   not already proven.
4. Follow the rule examples unless the local component has a documented
   compatibility exception.
5. If a rule points to compatibility risk, switch to
   `$awsx-breaking-change-evaluation` before settling the design.
6. If a rule needs proof, switch to `$awsx-test-authoring` for the test shape.

## Stop Early

Stop before editing or finalizing an existing `awsx/**` design if:

- the change is actually a new component that belongs in `awsx-next/**`;
- the component shape needs a new public arg that is not schema-friendly;
- the same behavior would be configurable in more than one place;
- a child resource would be renamed, reparented, or newly exposed;
- an existing component lacks `registerOutputs` and the right output contract is
  unclear;
- provider or region propagation conflicts with existing nested schema fields;
- the design depends on an AWS service fact that is not verified from the
  installed Pulumi AWS surface or AWS documentation.
