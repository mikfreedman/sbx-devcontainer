# Support matrix

<!-- Generated from internal/mapping by `mise run generate`. Do not edit. -->

How each top-level `devcontainer.json` property is handled. A property
that is not listed here is not in the pinned dev container schema, and is
ignored with a warning.

| Property | Status | Kit output | Notes |
|---|---|---|---|
| `$schema` | ignored silently |  | Carries no behaviour. |
| `additionalProperties` | not supported yet |  | Not a real property: the upstream schema lists it among the properties by mistake. |
| `appPort` | partly supported | `com.docker.sandbox/port@1` | A number, `"port"` or `"host:container"`; the runtime picks host ports, so the host half is dropped. Other strings warn. |
| `build` | not supported yet |  | The workload owns the image; a mixin only overlays it. |
| `capAdd` | not supported yet |  | No Kit equivalent. |
| `containerEnv` | supported | `args` | One arg per variable, defaulting to its value and exported with `env`, so the installer can override it. |
| `containerUser` | not supported yet |  | Owned by the workload and the runtime, not by a mixin. |
| `context` | not supported yet |  | Legacy build property. The workload owns the image; a mixin only overlays it. |
| `customizations` | not supported yet |  | Tool-specific settings. No Kit equivalent. |
| `dockerComposeFile` | not supported yet |  | Compose-based dev containers are not supported. |
| `dockerFile` | not supported yet |  | Legacy build property. The workload owns the image; a mixin only overlays it. |
| `features` | partly supported | `com.docker.sandbox/lifecycle@1`, `build` | Local Features (`./path`) are staged into the mixin and installed as root by an install hook. Other Features warn. |
| `forwardPorts` | partly supported | `com.docker.sandbox/port@1` | Port numbers become `port@1`. `"host:port"` entries forward another host's port and warn. |
| `hostRequirements` | not supported yet |  | A host minimum is not a workload limit, so it is not mapped to `resources@1` without a runtime spike. |
| `image` | not supported yet |  | The workload owns the image; a mixin only overlays it. |
| `init` | not supported yet |  | Owned by the workload and the runtime, not by a mixin. |
| `initializeCommand` | not supported yet |  | Runs on the host, which a Kit must never do. |
| `mounts` | partly supported | `com.docker.sandbox/volume@1` | Volume and tmpfs mounts become `volume@1`; a volume's source name is dropped. Bind mounts and other options warn. |
| `name` | supported | `displayName` | Falls back to "Dev Container". |
| `onCreateCommand` | supported | `com.docker.sandbox/lifecycle@1` | An install hook, run once at create as the agent in the workspace, after Feature installs. |
| `otherPortsAttributes` | not supported yet |  | No Kit equivalent. |
| `overrideCommand` | not supported yet |  | Owned by the workload and the runtime, not by a mixin. |
| `overrideFeatureInstallOrder` | not supported yet |  | Features will install in declaration order. |
| `portsAttributes` | partly supported | `com.docker.sandbox/port@1` | `label` names a forwarded port. Other attributes, and range or pattern keys, warn. |
| `postAttachCommand` | not supported yet |  | `lifecycle@1` has no per-attach hook. |
| `postCreateCommand` | supported | `com.docker.sandbox/lifecycle@1` | An install hook, run once at create as the agent in the workspace, after Feature installs. |
| `postStartCommand` | supported | `com.docker.sandbox/lifecycle@1` | A startup hook, run on every boot as the agent in the workspace. |
| `privileged` | supported | `com.docker.sandbox/privileged@1` | `true` requests `privileged@1`, with a warning: the host must approve it. |
| `remoteEnv` | partly supported | `args` | Merged with `containerEnv`, winning a clash; see README.md. `null` values warn. |
| `remoteUser` | not supported yet |  | Owned by the workload and the runtime, not by a mixin. |
| `runArgs` | not supported yet |  | Docker CLI arguments. No Kit equivalent. |
| `runServices` | not supported yet |  | Compose-based dev containers are not supported. |
| `secrets` | not supported yet |  | Possible later as `credential@1`; needs design. |
| `securityOpt` | not supported yet |  | No Kit equivalent. |
| `service` | not supported yet |  | Compose-based dev containers are not supported. |
| `shutdownAction` | not supported yet |  | Owned by the workload and the runtime, not by a mixin. |
| `updateContentCommand` | supported | `com.docker.sandbox/lifecycle@1` | An install hook, run once at create as the agent in the workspace, after Feature installs. |
| `updateRemoteUserUID` | not supported yet |  | Owned by the workload and the runtime, not by a mixin. |
| `userEnvProbe` | not supported yet |  | No Kit equivalent. |
| `waitFor` | not supported yet |  | Orders dev tool attachment. No Kit equivalent. |
| `workspaceFolder` | not supported yet |  | Owned by the workload and the runtime, not by a mixin. |
| `workspaceMount` | not supported yet |  | Owned by the workload and the runtime, not by a mixin. |
