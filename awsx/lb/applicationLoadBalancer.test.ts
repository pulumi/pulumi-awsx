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

import * as pulumi from "@pulumi/pulumi";
import { ApplicationLoadBalancer } from "./applicationLoadBalancer";

const targetGroupResources: pulumi.runtime.MockResourceArgs[] = [];

beforeAll(() => {
  pulumi.runtime.setMocks({
    newResource(args) {
      if (args.type === "aws:lb/targetGroup:TargetGroup") {
        targetGroupResources.push(args);
      }
      return { id: `${args.name}-id`, state: args.inputs };
    },
    call(args) {
      return args.inputs;
    },
  });
});

beforeEach(() => {
  targetGroupResources.length = 0;
});

describe("ApplicationLoadBalancer default target group", () => {
  it("uses the port of a single inline listener in `listeners`", async () => {
    new ApplicationLoadBalancer("test-lb", {
      subnetIds: ["subnet-1", "subnet-2"],
      securityGroups: ["sg-1"],
      listeners: [{ port: 8080 }],
    });

    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(targetGroupResources).toHaveLength(1);
    expect(targetGroupResources[0].inputs.port).toBe(8080);
    expect(targetGroupResources[0].inputs.protocol).toBe("HTTP");
  });
});
