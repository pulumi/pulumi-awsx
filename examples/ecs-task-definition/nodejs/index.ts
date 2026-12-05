import * as aws from "@pulumi/aws";
import * as pulumi from "@pulumi/pulumi";
import * as awsx from "@pulumi/awsx";

const task = new awsx.ecs.TaskDefinition("task", {
  cpuUnits: 256,
  memoryMiB: 512,
  containers: {
    app: {
      image: "public.ecr.aws/nginx/nginx:latest",
      logging: {
        cloudwatch: {
          streamPrefix: "app",
        },
      },
    },
  },
}, {
  transforms: [async (args) => {
    if (args.type === "aws-native:ecs:TaskDefinition") {
      return {
        props: {
          ...args.props,
          containerDefinitions: pulumi.output(args.props.containerDefinitions).apply((definitions: { name: string }[]) =>
            definitions.map(container =>
              container.name === "app"
                ? { ...container, environment: [{ name: "TRANSFORMED", value: "true" }] }
                : container,
            ),
          ),
        },
        opts: args.opts,
      };
    }
    return undefined;
  }],
});

export const taskDefinitionArn = task.taskDefinitionArn;
export const executionRoleArn = task.executionRoleArn;
export const logGroupName = task.logGroup.apply(group  => group?.name ?? "");
// Read the registered definition from AWS to verify the engine transform end to end.
export const containerDefinitions = aws.ecs.getTaskDefinitionOutput({
  taskDefinition: task.taskDefinitionArn,
}).containerDefinitions.apply(definitions => JSON.parse(definitions));
export const family = task.family;
export const revision = task.revision;
