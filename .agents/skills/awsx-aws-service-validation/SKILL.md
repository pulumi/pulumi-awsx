---
name: awsx-aws-service-validation
description: Validate AWS service facts for pulumi-awsx changes. Use when an AWSX design, implementation, test, or review depends on AWS API behavior, CloudFormation resource support, service constraints, regional availability, documented best practices, or disagreement between AWS docs and the installed @pulumi/aws or @pulumi/aws-native surface. Applies to both awsx/** maintenance and awsx-next/** components.
---

# AWSX AWS Service Validation

Use this skill when an AWSX change depends on an AWS service fact. This skill is
for evidence gathering, not for deciding whether AWSX should add a new
abstraction.

For new components in `awsx-next/**`, use `component-abstractions` and
`awsx-next/AGENTS.md` for component shape. For existing `awsx/**` component
maintenance, use `awsx-component-design`. For compatibility risk, use
`$awsx-breaking-change-evaluation`. For proof strategy, use
`$awsx-test-authoring`.

## Source Order

Use the narrowest authoritative source that can prove the claim:

1. Installed provider schema, SDK types, generated docs, and behavior for what
   the component can currently express through Pulumi. Inspect `@pulumi/aws`
   or `@pulumi/aws-native` according to the implementation's actual imports.
2. AWS documentation MCP tools or official AWS documentation for service
   behavior, API constraints, CloudFormation support, regional availability,
   examples, and best practices.
3. Existing AWSX behavior and compatibility surface as context to reconcile with
   the sources above, not as proof of an AWS service fact.
4. Live AWS acceptance evidence when docs/schema are insufficient, ambiguous, or
   contradicted by observed behavior.

AWS docs describe what the service can do. The installed provider surface
defines what AWSX can express without provider changes or escape hatches. Do not
let AWS docs override AWSX compatibility constraints or the currently installed
provider surface.

Do not use model memory as the source for AWS service behavior. Do not use
Terraform AWS provider docs as the default source for AWSX guidance; use them
only as a last-resort hint that must be verified against Pulumi or AWS sources.

## Local Provider Surface

Use local, installed Pulumi sources before reasoning from memory. Run these
commands from the repository root, selecting the package being changed:

```shell
# For existing AWSX maintenance, set component_dir=awsx instead.
component_dir=awsx-next
aws_version=$(node -p "require('./${component_dir}/package.json').dependencies['@pulumi/aws']")

# Discover resources and functions in an AWS module.
pulumi package info "aws@${aws_version}" --module s3

# Inspect one resource's inputs and outputs.
pulumi package info "aws@${aws_version}" --module s3 --resource Bucket

# Inspect one invoke/function shape.
pulumi package info "aws@${aws_version}" --module ecr --function getAuthorizationToken

# Inspect TypeScript definitions when implementation code imports @pulumi/aws.
rg -n "interface BucketArgs|class Bucket" "${component_dir}/node_modules/@pulumi/aws/s3/bucket.d.ts"

# Next's TaskDefinition uses AWS Native ECS, not aws.ecs.TaskDefinition.
native_version=$(node -p "require('./awsx-next/package.json').dependencies['@pulumi/aws-native']")
pulumi package info "aws-native@${native_version}" --module ecs --resource TaskDefinition
rg -n "interface TaskDefinitionArgs|class TaskDefinition" awsx-next/node_modules/@pulumi/aws-native/ecs/taskDefinition.d.ts
```

Install the selected package's dependencies if its SDK files are absent. Resolve
versions from the installed package or lockfile if the manifest contains a range;
do not silently inspect the latest provider instead.

For `awsx-next/**`, inspect its hand-authored public interfaces and inferred
schema, following `awsx-next/AGENTS.md`:

```shell
pulumi package get-schema ./awsx-next
```

Check each provider separately when a component combines AWS and AWS Native.
CloudFormation support is relevant to Native, but does not by itself prove that
the pinned Native provider exposes a property. Check region/account alignment
and the actual provider used by resources and invokes. Next's task `region`
input does not override AWS Native provider configuration.

For existing `awsx/**`, also inspect the generated schema and implementation
types when the claim crosses the public surface:

```shell
rg -n "awsx:ecr:Repository|RepositoryArgs" provider/cmd/pulumi-resource-awsx/schema.json awsx/schema-types.ts
```

## AWS Documentation Sources

Choose the AWS source that matches the claim:

- AWS API reference: request/response shape, service-side validation, and API
  behavior.
- CloudFormation resource docs: CloudFormation property support and update
  behavior.
- AWS user guide or developer guide: service concepts, recommended patterns, and
  valid cross-resource configurations.
- AWS regional availability data: Region-specific service, API, or
  CloudFormation resource support.

## Using AWS MCP

Use the AWS documentation MCP to verify AWS service facts. Cite the AWS
documentation URLs that support your conclusions. If the MCP is unavailable,
use official AWS documentation directly and note the limitation.

## Check

- Identify the exact AWS claim: property exists, value is valid, API behavior,
  required relationship, regional availability, IAM or service integration, or
  recommended pattern.
- For feature-level validation, first enumerate the complete AWS happy-path
  requirement set for the resource cluster in scope, then validate each
  required resource, setting, default, and relationship. Do not stop after
  proving only the property or constraint named by the issue.
- Compare the AWS claim with the installed provider's resource args, invoke
  args, return types, and generated docs when relevant.
- If AWS docs and the installed provider disagree, classify the disagreement:
  documentation drift, provider lag, AWSX schema limitation, or genuine design
  choice.
- Act on the disagreement:
  - Documentation drift: prefer the installed provider surface for AWSX code and
    cite the AWS documentation uncertainty.
  - Provider lag: do not expose the feature through AWSX unless the provider
    supports it, the change also upgrades the relevant provider, or a maintainer
    accepts an explicit escape hatch.
  - AWSX schema limitation: check `awsx-next/AGENTS.md` for Next inference, or
    `awsx-component-design` for existing AWSX schema generation. Use
    `awsx-breaking-change-evaluation` before changing public schema shape.
  - Design choice: document why AWSX intentionally differs from the raw provider
    or AWS service surface.
- If the claim affects existing users, hand off to
  `$awsx-breaking-change-evaluation`.
- If the claim can only be proven by AWS accepting or observing the behavior,
  hand off to `$awsx-test-authoring` for targeted acceptance proof.

## Examples

```text
Safe source-backed design:
- AWS docs say the API property is supported.
- The installed provider used by the component exposes the matching argument.
- Existing AWSX component shape can pass the value without changing existing
  behavior.

Needs escalation:
- AWS docs show a feature, but the installed provider used by the component does not expose it.
- AWS docs and provider schema use different names or shapes.
- The feature is region-limited and AWSX would need to encode region behavior.
- The correct behavior depends on AWS accepting a cross-resource integration.

Not enough evidence:
- "This is how ECS usually works" with no AWS docs, provider surface, local
  pattern, or live proof.
- A feature validation that proves one required property exists but does not
  enumerate the other AWS settings needed for the happy path to work.
```

## Hand Off When

After the AWS fact is known, use `component-abstractions` and
`awsx-next/AGENTS.md` for new Next components, or `awsx-component-design` for
existing AWSX maintenance. Use `$awsx-breaking-change-evaluation` when the fact
changes existing behavior or public surface. Use `$awsx-test-authoring` when the
fact requires mock, schema, provider-upgrade, or live AWS proof.
