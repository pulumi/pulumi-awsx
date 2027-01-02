// Copyright 2016-2026, Pulumi Corporation.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

import * as aws from "@pulumi/aws";
import * as pulumi from "@pulumi/pulumi";
import * as runtime from "@pulumi/pulumi/runtime";
import { Trail } from "./trail";

const providerRegion = "us-east-1";
const accountId = "123456789012";

function unwrap<T>(output: pulumi.Output<T>): Promise<T> {
  return new Promise((resolve) => output.apply(resolve));
}

describe("Trail region propagation", () => {
  const resources: runtime.MockResourceArgs[] = [];
  let regionLookups = 0;

  beforeAll(async () => {
    await runtime.setMocks({
      call(args) {
        switch (args.token) {
          case "aws:index/getCallerIdentity:getCallerIdentity":
            return { accountId };
          case "aws:index/getRegion:getRegion":
            regionLookups++;
            return { name: providerRegion, region: providerRegion };
          default:
            throw new Error(`Mock not implemented: ${args.token}`);
        }
      },
      newResource(args) {
        resources.push(args);
        const state: Record<string, any> = { ...args.inputs };
        if (args.type === "aws:s3/bucket:Bucket") {
          state.bucket = args.inputs.bucket ?? args.name;
          state.arn = `arn:aws:s3:::${state.bucket}`;
        } else if (args.type === "aws:cloudwatch/logGroup:LogGroup") {
          state.name = args.inputs.name ?? args.name;
          state.arn = `arn:aws:logs:${args.inputs.region ?? providerRegion}:${accountId}:log-group:${state.name}`;
        } else if (args.type === "aws:iam/role:Role") {
          state.arn = `arn:aws:iam::${accountId}:role/${args.name}`;
        }
        return {
          id: `mocked::${args.type}::${args.name}-id`,
          state,
        };
      },
    });
  });

  beforeEach(() => {
    resources.length = 0;
    regionLookups = 0;
  });

  function findResource(type: string, name?: string): runtime.MockResourceArgs {
    const resource = resources.find(
      (r) => r.type === type && (name === undefined || r.name === name),
    );
    expect(resource).toBeDefined();
    return resource!;
  }

  async function registerTrail(name: string, args: ConstructorParameters<typeof Trail>[1]) {
    const trail = new Trail(name, args);
    await unwrap((trail.trail as aws.cloudtrail.Trail).id);
    return findResource("aws:cloudtrail/trail:Trail", name);
  }

  function rolePolicy(role: runtime.MockResourceArgs): string {
    return role.inputs.inlinePolicies[0].policy;
  }

  it("propagates the Trail region to the bucket, bucket policy, log group, and Trail", async () => {
    const trail = await registerTrail("test-trail-region", {
      region: pulumi.output("us-west-2"),
      cloudWatchLogsGroup: { enable: true },
    });

    const bucket = findResource("aws:s3/bucket:Bucket", "test-trail-region");
    const policy = findResource("aws:s3/bucketPolicy:BucketPolicy", "test-trail-region");
    const logGroup = findResource("aws:cloudwatch/logGroup:LogGroup", "test-trail-region");
    const role = findResource("aws:iam/role:Role", "test-trail-region");

    expect(bucket.inputs.region).toBe("us-west-2");
    expect(policy.inputs.region).toBe("us-west-2");
    expect(logGroup.inputs.region).toBe("us-west-2");
    expect(trail.inputs.region).toBe("us-west-2");

    expect(String(trail.inputs.cloudWatchLogsGroupArn)).toContain(
      "arn:aws:logs:us-west-2:123456789012:log-group:test-trail-region",
    );
    expect(rolePolicy(role)).toContain(
      "arn:aws:logs:us-west-2:123456789012:log-group:test-trail-region:log-stream:123456789012_CloudTrail_*",
    );
    expect(regionLookups).toBe(0);
  });

  it("uses the bucket region override for the bucket policy", async () => {
    const name = "bucket-region-override";
    const trail = await registerTrail(name, {
      region: "us-west-2",
      s3Bucket: { args: { region: providerRegion } },
    });

    const bucket = findResource("aws:s3/bucket:Bucket", name);
    const policy = findResource("aws:s3/bucketPolicy:BucketPolicy", name);
    expect(bucket.inputs.region).toBe(providerRegion);
    expect(policy.inputs.region).toBe(providerRegion);
    expect(trail.inputs.region).toBe("us-west-2");
  });

  it("uses the existing log group's explicit region when identified by name", async () => {
    const trail = await registerTrail("existing-group-region", {
      region: "us-west-2",
      cloudWatchLogsGroup: {
        enable: true,
        existing: { name: "existing-log-group", region: "eu-central-1" },
      },
    });

    expect(resources.some((r) => r.type === "aws:cloudwatch/logGroup:LogGroup")).toBe(false);
    expect(String(trail.inputs.cloudWatchLogsGroupArn)).toContain(
      "arn:aws:logs:eu-central-1:123456789012:log-group:existing-log-group",
    );
    expect(regionLookups).toBe(0);
  });

  it("uses the Trail region for an existing log group identified by name without a region", async () => {
    const trail = await registerTrail("existing-group-default-region", {
      region: "us-west-2",
      cloudWatchLogsGroup: {
        enable: true,
        existing: { name: "existing-log-group" },
      },
    });

    expect(resources.some((r) => r.type === "aws:cloudwatch/logGroup:LogGroup")).toBe(false);
    expect(String(trail.inputs.cloudWatchLogsGroupArn)).toContain(
      "arn:aws:logs:us-west-2:123456789012:log-group:existing-log-group",
    );
    expect(regionLookups).toBe(0);
  });

  it("falls back to the provider region when the Trail region is omitted", async () => {
    const trail = await registerTrail("provider-region-fallback", {
      cloudWatchLogsGroup: { enable: true },
    });

    const role = findResource("aws:iam/role:Role", "provider-region-fallback");

    expect(String(trail.inputs.cloudWatchLogsGroupArn)).toContain(
      "arn:aws:logs:us-east-1:123456789012:log-group:provider-region-fallback",
    );
    expect(rolePolicy(role)).toContain(
      "arn:aws:logs:us-east-1:123456789012:log-group:provider-region-fallback:log-stream:123456789012_CloudTrail_*",
    );
    expect(regionLookups).toBeGreaterThan(0);
  });

  it("falls back to the provider region for an existing log group name when the Trail region is omitted", async () => {
    const trail = await registerTrail("existing-group-provider-region", {
      cloudWatchLogsGroup: {
        enable: true,
        existing: { name: "existing-log-group" },
      },
    });

    expect(String(trail.inputs.cloudWatchLogsGroupArn)).toContain(
      "arn:aws:logs:us-east-1:123456789012:log-group:existing-log-group",
    );
    expect(regionLookups).toBeGreaterThan(0);
  });
});
