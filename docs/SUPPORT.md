# Support matrix

<!-- Generated from internal/mapping by `mise run generate`. Do not edit. -->

How each top-level `devcontainer.json` property is handled. A property
that is not listed here is not in the pinned dev container schema, and is
ignored with a warning.

| Property | Status | Notes |
|---|---|---|
| `$schema` | ignored silently | Carries no behaviour. |
| `additionalProperties` | not supported yet | Not a real property: the upstream schema lists it among the properties by mistake. |
| `appPort` | not supported yet | Planned: `port@1`, merged with `forwardPorts`. |
| `build` | not supported yet | The workload owns the image; a mixin only overlays it. |
| `capAdd` | not supported yet | No Kit equivalent. |
| `containerEnv` | not supported yet | Planned: `args` with `env`. |
| `containerUser` | not supported yet | Owned by the workload and the runtime, not by a mixin. |
| `context` | not supported yet | Legacy build property. The workload owns the image; a mixin only overlays it. |
| `customizations` | not supported yet | Tool-specific settings. No Kit equivalent. |
| `dockerComposeFile` | not supported yet | Compose-based dev containers are not supported. |
| `dockerFile` | not supported yet | Legacy build property. The workload owns the image; a mixin only overlays it. |
| `features` | not supported yet | Planned: local Features (`./path`) installed by a `lifecycle@1` install hook. Other Features will warn. |
| `forwardPorts` | not supported yet | Planned: `port@1`. |
| `hostRequirements` | not supported yet | A host minimum is not a workload limit, so it is not mapped to `resources@1` without a runtime spike. |
| `image` | not supported yet | The workload owns the image; a mixin only overlays it. |
| `init` | not supported yet | Owned by the workload and the runtime, not by a mixin. |
| `initializeCommand` | not supported yet | Runs on the host, which a Kit must never do. |
| `mounts` | not supported yet | Planned: volume and tmpfs mounts as `volume@1`. Bind mounts will warn, because a Kit cannot name a host path. |
| `name` | not supported yet | Planned: `displayName`. |
| `onCreateCommand` | not supported yet | Planned: a `lifecycle@1` install hook. |
| `otherPortsAttributes` | not supported yet | No Kit equivalent. |
| `overrideCommand` | not supported yet | Owned by the workload and the runtime, not by a mixin. |
| `overrideFeatureInstallOrder` | not supported yet | Features will install in declaration order. |
| `portsAttributes` | not supported yet | Planned: `label` as the `port@1` name. Other attributes will warn. |
| `postAttachCommand` | not supported yet | `lifecycle@1` has no per-attach hook. |
| `postCreateCommand` | not supported yet | Planned: a `lifecycle@1` install hook. |
| `postStartCommand` | not supported yet | Planned: a `lifecycle@1` startup hook. |
| `privileged` | not supported yet | Planned: `privileged@1`. |
| `remoteEnv` | not supported yet | Planned: `args` with `env`, merged with `containerEnv`. |
| `remoteUser` | not supported yet | Owned by the workload and the runtime, not by a mixin. |
| `runArgs` | not supported yet | Docker CLI arguments. No Kit equivalent. |
| `runServices` | not supported yet | Compose-based dev containers are not supported. |
| `secrets` | not supported yet | Possible later as `credential@1`; needs design. |
| `securityOpt` | not supported yet | No Kit equivalent. |
| `service` | not supported yet | Compose-based dev containers are not supported. |
| `shutdownAction` | not supported yet | Owned by the workload and the runtime, not by a mixin. |
| `updateContentCommand` | not supported yet | Planned: a `lifecycle@1` install hook. |
| `updateRemoteUserUID` | not supported yet | Owned by the workload and the runtime, not by a mixin. |
| `userEnvProbe` | not supported yet | No Kit equivalent. |
| `waitFor` | not supported yet | Orders dev tool attachment. No Kit equivalent. |
| `workspaceFolder` | not supported yet | Owned by the workload and the runtime, not by a mixin. |
| `workspaceMount` | not supported yet | Owned by the workload and the runtime, not by a mixin. |
