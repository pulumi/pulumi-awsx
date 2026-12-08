---
name: awsx-test-authoring
description: Tactical AWSX test-authoring guidance for pulumi-awsx. Use when choosing or writing tests for awsx/** or awsx-next/** changes, including Jest mock and preview-unknown tests, acceptance tests, provider upgrade tests, schema/SDK proof, and assertions that prove component behavior.
---

# AWSX Test Authoring

Use this skill to choose and write proof for `awsx/**` and `awsx-next/**`
changes.

This skill is for test selection and assertion quality. For component shape
guidance, use `component-abstractions` and `awsx-next/AGENTS.md` for
`awsx-next/**`, or `$awsx-component-design` for existing `awsx/**` maintenance.
For compatibility classification, use `$awsx-breaking-change-evaluation`.

## Route By Architecture

- **`awsx-next/**`:** Fast check loop is `npm --prefix awsx-next run check`
  (with focused Jest runs under `awsx-next/tests/`), including preview-unknown
  tests and two-provider assertions. Inspect source-inferred schema directly
  with `pulumi package get-schema ./awsx-next` and regenerate merged SDKs with
  `make schema && make generate` for public surface changes.
- **Existing `awsx/**`:** Fast check loop is `make test_provider`, schema
  regeneration via `provider/pkg/schemagen/**` (`make schema && make generate`),
  and existing-state coverage under
  `provider/testdata/recorded/TestProviderUpgrade/**`.

## Rule Index

- `rules/pure-typescript-logic.md`: deterministic helpers, validators,
  allocators, and argument transformations.
- `rules/component-construction-mocks.md`: Pulumi runtime mock and
  preview-unknown tests for child resources, args passed to children,
  providers, region flow, two-provider boundaries, and outputs.
- `rules/schema-and-sdk-proof.md`: `awsx-next` source-based schema proof,
  `provider/pkg/schemagen/**` schema generation, `schema-tools` comparison, and
  generated SDK diffs.
- `rules/provider-upgrade-tests.md`: recorded provider upgrade preview coverage
  for existing programs and state.
- `rules/acceptance-tests.md`: targeted examples and AWS-observed behavior.
- `rules/assertion-quality.md`: exact assertions, weak smoke tests, and what
  counts as proof.

## How To Use

1. Identify the behavior that needs proof: pure logic, component construction,
   schema/SDK shape, existing-state upgrade, or AWS-observed behavior.
2. Read the matching rule file before adding or accepting a test.
3. Prefer the cheapest test surface that proves the behavior directly.
4. If the change is compatibility-sensitive, pair the test choice with
   `$awsx-breaking-change-evaluation`.
5. Report what the test proves and what it does not prove.

## Stop Early

Stop before settling on a test plan if:

- the proposed test only proves that TypeScript compiles or the program runs;
- component logic is being pushed into an AWS-backed example instead of a Pulumi
  runtime mock test;
- AWS-observed behavior is being asserted only through mocked child resources;
- schema changes are being judged without a generated schema or SDK diff;
- provider-upgrade evidence is being treated as refresh/update proof when it
  only checks preview/no replacements;
- a broad acceptance test is proposed for a narrow deterministic change.
