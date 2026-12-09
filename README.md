# sbx-devcontainer

Build a [Docker Sandboxes Kit](https://github.com/docker/sandbox-kit-spec) from
an existing `devcontainer.json`.

> **Status: early development.** The translation runs as a debug CLI, but no
> property is translated yet: each one is reported as a warning. See
> [docs/SUPPORT.md](docs/SUPPORT.md) for how each property is handled, and
> [PLAN.md](PLAN.md) for the design, scope and phases.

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

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Security issues go through
[SECURITY.md](SECURITY.md), not public issues.

## Licence

[MIT](LICENSE)

This is an independent project. It is not affiliated with or endorsed by
Docker, Inc. or the Development Containers project. Docker and Docker
Sandboxes are trademarks of Docker, Inc.
