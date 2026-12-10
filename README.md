# sbx-devcontainer

Build a [Docker Sandboxes Kit](https://github.com/docker/sandbox-kit-spec) from
an existing `devcontainer.json`.

> **Status: early development.** The translation runs as a debug CLI
> (`sbx-devcontainer translate`), but there is no BuildKit frontend yet, so it
> cannot build a Kit image. See [docs/SUPPORT.md](docs/SUPPORT.md) for how
> each property is handled, and [PLAN.md](PLAN.md) for the design, scope and
> phases.

## Differences from the dev container spec

A Kit is not a dev container, so some fields cannot be translated exactly. The
build warns about every field it ignores. The cases below are translated, but
with different behaviour.

### `remoteEnv` is treated as `containerEnv`

In the dev container spec, `containerEnv` is set on the container and seen by
every process, while `remoteEnv` is set only on processes the dev tool starts
(terminals, tasks, lifecycle commands). A Kit has a single container
environment, so both fields are written to it.

What this means in practice:

- Literal `remoteEnv` values reach the agent and lifecycle hooks, which is what
  the field is for.
- They are also visible to every other process in the sandbox, such as
  background services. That is wider than the spec.
- If the same name appears in both fields, the `remoteEnv` value wins for all
  processes and the build emits a warning. In a real dev container,
  container-level processes would have kept the `containerEnv` value.
- Values that reference other variables are skipped with a warning. This
  includes the two most common uses of `remoteEnv`: extending `PATH` with
  `${containerEnv:PATH}`, and passing host secrets with `${localEnv:NAME}`.

If you need the strict behaviour, move the variable to `containerEnv` or remove
it from `remoteEnv`.

A `remoteEnv` value of `null`, which unsets a variable in a dev container, is
skipped with a warning: a Kit cannot unset a variable.

### Lifecycle commands run one after another, as the agent

`onCreateCommand`, `updateContentCommand` and `postCreateCommand` run once,
when the sandbox is created; `postStartCommand` runs on every boot. They run in
the order the dev container spec gives, after Feature installs, as the `agent`
user, in the sandbox's workspace (or the agent's home when there is none).

- The object form runs its commands one after another, in the order written,
  not in parallel.
- A command that never exits holds up sandbox creation, or every boot for
  `postStartCommand`. Start long-running services in the background.
- A hook sees only the variables translated from `containerEnv` and
  `remoteEnv`, plus `WORKSPACE_DIR` and the shell basics (`PATH`, `HOME`, …).
- Commands that use a dev container variable such as
  `${containerWorkspaceFolder}` are skipped with a warning, because nothing in
  a sandbox would substitute it and the shell would misread it. Environment
  values and mount targets that use one are skipped the same way.

### Mounts belong to the sandbox

A `volume` mount becomes a volume at the same path. Its `source` name is
dropped: a Kit volume belongs to one sandbox and is identified by its path, so
two sandboxes never share it. `tmpfs` mounts stay RAM-backed. Bind mounts are
skipped with a warning, because a Kit cannot name a host path, and so are mount
options such as `readonly`.

### Ports are published, not forwarded

`forwardPorts` and `appPort` both become published container ports, and the
sandbox runtime picks the host port. The host half of an `appPort` pair such as
`"8000:8010"` is dropped. `forwardPorts` entries naming another host
(`"db:5432"`) are skipped. Of `portsAttributes`, only `label` is used.

### Only local Features, installed when the sandbox is created

Features given as `./path` are copied into the Kit and their `install.sh` runs
as root when the sandbox is created, not when the image is built. Anything it
downloads therefore needs network access at create time. Other Features (OCI
references, tarballs, URLs) are skipped with a warning, and so are
`dependsOn`, `installsAfter` and `overrideFeatureInstallOrder`: Features
install in the order they are listed. In `install.sh`, `_REMOTE_USER` and
`_CONTAINER_USER` are both `agent`. A Feature's `containerEnv` value that
refers to another variable, such as `/opt/tool/bin:${PATH}`, is skipped with a
warning: a dev container expands it when building the image, and a Kit
cannot.

### `privileged` needs approval

`"privileged": true` asks for a privileged sandbox, which removes most of its
isolation. The build warns about it, and whoever creates the sandbox must
approve it.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Security issues go through
[SECURITY.md](SECURITY.md), not public issues.

## Licence

[MIT](LICENSE)

This is an independent project. It is not affiliated with or endorsed by
Docker, Inc. or the Development Containers project. Docker and Docker
Sandboxes are trademarks of Docker, Inc.
