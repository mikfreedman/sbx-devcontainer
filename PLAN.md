# sbx-devcontainer — implementation plan

Status as of 2026-12-10: Phases 0 to 3 are closed. Every v0.1 property in §3
translates, without BuildKit, through `sbx-devcontainer translate`. Phase 4
(the frontend and end-to-end tests) is next.

Repository: `github.com/mikfreedman/sbx-devcontainer` · Licence: MIT · Language: Go

## 1. Goal

Let a Docker Sandboxes Kit be built directly from an existing
`devcontainer.json`, so a project's dev container definition is reused rather
than restated as a Kit.

The project is a BuildKit frontend. It reads `devcontainer.json`, generates a
Kit v3 `kind: mixin` descriptor in memory, and delegates the actual build to
the stock `docker/sandbox-kit:3` frontend. It does not reimplement Kit
validation or publishing.

Two properties matter as much as the translation itself:

- **Rigour.** Every devcontainer property is explicitly classified, every
  generated descriptor is validated by the upstream Kit decoder, and the whole
  path is tested end to end through real BuildKit.
- **Upstream tracking.** When the devcontainer schema, the Kit spec, or the Kit
  frontend changes, a scheduled job bumps the pins, runs the suite, and
  releases automatically if it passes. A human is only pulled in when it fails.

## 2. Decisions

| Decision | Choice |
|---|---|
| Architecture | Delegating BuildKit frontend (generate descriptor, forward to `docker/sandbox-kit:3`) |
| Output kind | `kind: workload` built from `image` when the file names one; otherwise `kind: mixin`, overlaying whatever workload the user runs (decided 2026-12-10, see the image spike in §10) |
| Feature install | At sandbox create time, as a `lifecycle@1` install hook run as root |
| Bind mounts | Warn and skip (Kits cannot name a host path) |
| Unimplemented fields | Emit a build warning, never fail |
| Structure | Mapping table of transforms, with a schema-coverage test |
| Language | Go |
| Tool install | mise |
| Release tooling | GoReleaser |
| Linting | As many Go linters/checkers as practical, run in pre-commit hooks, Claude Code hooks, and CI |
| Agent guidance | `AGENTS.md`, modelled on counterfeiter's `CLAUDE.md` |
| Runtime tests | Real sandboxes in GitHub Actions via the released `sbx` CLI; a release gate (§6.5) |
| Upstream bumps | Merge and release with no human step when the full suite, including runtime tests, passes |
| Registries | `ghcr.io` and Docker Hub |
| Commit rules | Reference file's conventions, including DCO sign-off and no AI attribution lines |
| goss | Optional assertion format for runtime tests; not needed for v0.1 (§11) |

## 3. Initial scope

Implemented in v0.1:

| devcontainer field | Kit v3 output | Notes |
|---|---|---|
| `containerEnv` | `args.<NAME>` with `default` + `env: <NAME>` | Installer can override at create. Values using devcontainer variables (`${localEnv:…}` etc.) or containing `${{` are skipped with a warning. |
| `mounts` (`type=volume`, `tmpfs`) | `com.docker.sandbox/volume@1` | String and object forms. The named `source` is dropped (Kit volumes are per-sandbox, keyed by path) and that is warned about. Extra options warn. |
| `mounts` (`type=bind`) | none | Warn and skip. |
| `forwardPorts` (integers) | `com.docker.sandbox/port@1` | `"host:port"` strings warn and are skipped. Duplicates collapse. |
| `postCreateCommand` | `lifecycle@1` `install` hook | String, array and object forms. Runs as the agent user in `$WORKSPACE_DIR`. Hook `env` lists `WORKSPACE_DIR` plus every translated `containerEnv` name, because hooks see no environment unless declared. Object form runs entries sequentially, not in parallel (warned). |
| `features` (local, `./path`) | files in the mixin layer + `lifecycle@1` `install` hook | See §5.3. Non-local Features (OCI, tarball, HTTPS) warn and are skipped. |

Trivial mappings, also in v0.1. Each is either a one-to-one field copy or a
reuse of a transform above with no new semantics:

| devcontainer field | Kit v3 output | Notes |
|---|---|---|
| `name` | `displayName` | Falls back to "Dev Container". |
| `$schema` | none | Accepted silently; it carries no behaviour. |
| `privileged: true` | `com.docker.sandbox/privileged@1` | Config-less. It is the strongest permission request a Kit can make, so the build also prints a notice. `false` emits nothing. |
| `appPort` | `port@1` | Legacy spelling of published ports; integer, string and array forms. Merged with `forwardPorts`. |
| `portsAttributes.<port>.label` | `port@1` `name` | Only for ports that are also forwarded. Every other attribute warns. |
| `onCreateCommand` | `lifecycle@1` `install` hook | Same transform as `postCreateCommand`. |
| `updateContentCommand` | `lifecycle@1` `install` hook | Same transform. |
| `postStartCommand` | `lifecycle@1` `startup` hook | Runs on every boot in both systems. |
| `remoteEnv` | `args` + `env`, as `containerEnv` | A sandbox has one environment, so the two collapse; `remoteEnv` wins on a name clash (with a warning). Values using `${containerEnv:…}` or `${localEnv:…}` are skipped with a warning. Decided 2026-12-05; the tradeoff is documented in `README.md` and must stay there. |

Hook order follows the dev container spec: Feature installs, then
`onCreateCommand`, `updateContentCommand`, `postCreateCommand`.

Looked at and deliberately left as warnings, because they are not trivial:

- `hostRequirements` → `resources@1`: the dev container value is a minimum the
  host must offer, while `resources@1` constrains the workload. Mapping one to
  the other could cap a sandbox at its minimum. Needs a runtime spike first.
- `hostRequirements.gpu` → `gpu@1`: the Kit needs a driver name the dev
  container does not state.
- `postAttachCommand`: no per-attach hook exists in `lifecycle@1`.
- `initializeCommand`: runs on the host; a Kit must never do that.
- `secrets` → `credential@1`, and the docker-in-docker Feature → `dockerd@1`:
  plausible later, but each needs design.
- `remoteUser`, `containerUser`, `workspaceFolder`, `workspaceMount`: owned by
  the workload and runtime, not by a mixin.

`image` is next, as Phase 3b: it is where a dev container's toolchain lives,
and without it a translated `postCreateCommand` usually has nothing to run.

Everything else, including `build`, `remoteUser`, `customizations`,
`runArgs` and the compose properties, emits a warning of the form
`devcontainer property "image" is not supported yet and was ignored`.
Properties not present in the pinned schema at all get a distinct
"unknown property" warning.

Warnings are sent through BuildKit's warning channel with a source range, so
`docker buildx build` shows the offending line of `devcontainer.json`.

## 4. How a build flows

```text
docker buildx build -f .devcontainer/devcontainer.json .
        │   (frontend chosen by `// syntax=` first line, or BUILDKIT_SYNTAX build-arg)
        ▼
our frontend
  1. read devcontainer.json from the Dockerfile source (dockerui.ReadEntrypoint)
  2. parse JSONC, keeping byte offsets for warning positions
  3. walk the mapping table → descriptor model + warnings
  4. if local Features: re-read the source with the Feature dirs, build an LLB
     state holding them plus generated env/wrapper files
  5. render descriptor YAML (inline `build:` block when there is content)
  6. Solve(gateway.v0, source=docker/sandbox-kit:3@<pinned digest>) with
       inputs:  dockerfile = generated descriptor
                context    = caller's context
                sbx-devcontainer-features = state from step 4 (named context)
        ▼
stock Kit frontend validates, builds the overlay, attaches the descriptor annotation
        ▼
ordinary Kit image (OCI) — usable with `sbx run <workload> --kit <ref>`
```

Entry points to support:

- `// syntax=mikfreedman/sbx-devcontainer:0` (Docker Hub) or
  `// syntax=ghcr.io/mikfreedman/sbx-devcontainer:0` as the first line of
  `devcontainer.json` (JSONC allows the comment; BuildKit recognises `//`
  syntax directives).
- `--build-arg BUILDKIT_SYNTAX=ghcr.io/mikfreedman/sbx-devcontainer:0`, which
  needs no change to the user's file.
- A debug CLI, `sbx-devcontainer translate <devcontainer.json>`, that prints the
  generated descriptor and warnings without BuildKit. Used by golden tests and
  for bug reports.

The pinned stock frontend can be overridden with a build arg
(`SBX_DEVCONTAINER_KIT_FRONTEND`) for testing against unreleased Kit frontends.

## 5. Design

### 5.1 Package layout

```text
cmd/frontend/            BuildKit gateway entrypoint (thin)
cmd/sbx-devcontainer/    debug CLI: translate, support-matrix
internal/jsonc/          JSONC → JSON preserving offsets; key → line/column index
internal/mapping/        the table: one Rule per devcontainer property; the walk
internal/transform/      one small file per implemented transform, plus the
                         shared State, variable detection and local Features
internal/kit/            descriptor model + deterministic YAML rendering
internal/frontend/       gateway glue: read source, warn, build inputs, delegate
internal/upstream/       embedded pins + vendored devcontainer schemas
schemas/devcontainer/    vendored devContainer.base.schema.json, devContainerFeature.schema.json
upstream.lock.json       pins (see §7.1)
testdata/golden/<case>/  devcontainer.json, expected.kit.yaml, expected.warnings.txt
testdata/e2e/<case>/     full workspaces built through BuildKit
scripts/                 update-upstream, e2e, ci
docs/SUPPORT.md          generated support matrix
```

### 5.2 The mapping table

`internal/mapping` holds one `Rule` per devcontainer property:

```go
type Rule struct {
    Property string            // top-level devcontainer.json key
    Status   Status            // Implemented | Partial | Unimplemented | Inert
    Emits    []string          // Kit capability types or descriptor fields produced
    Apply    transform.Func    // nil unless Implemented/Partial
    Note     string            // one line for the support matrix
}
```

`internal/devcontainer` and `internal/feature` were planned as packages of
their own. They turned out to be a regexp and one file, and live in
`internal/transform` (decided in Phase 3).

Transforms do not write the descriptor directly. They record into a
`transform.State`, and one `Assemble` step builds the descriptor once every
property has been seen. Hook env lists, port labels, the `remoteEnv` clash
and hook order each depend on several properties, so this keeps the result
independent of property order; a test reverses the kitchen-sink case to
prove it. Warnings carry a file, since Feature metadata has its own.

An "unknown property" is simply one with no rule: the coverage test keeps the
table equal to the schema's property set, so the schema is a test-time input
and is not embedded in the binary.

The table is the single source for three things:

- runtime behaviour (which transform runs, which warning is emitted),
- `docs/SUPPORT.md`, generated from it and checked for staleness in CI,
- the schema-coverage test (§6.2).

Transforms are plain Go functions `func(ctx *transform.Context, m jsonc.Member)`;
they record into the context's `State` and its warning list. No transform DSL:
mount-string parsing, the three command forms and Feature handling need real
code.

### 5.3 Local Features

For `"features": { "./my-feature": { "version": "1.2" } }`:

1. Resolve the path relative to `devcontainer.json`; it must stay inside the
   Dockerfile source directory. Read `devcontainer-feature.json`.
2. Compute option values (user value, else declared default) and their env
   names per the Features spec (non-word characters → `_`, leading
   digits/underscores → `_`, upper-cased).
3. Stage into the mixin layer at
   `/usr/share/sbx-devcontainer/features/<id>/`: the Feature directory,
   a generated `devcontainer-features.env` (options plus `_REMOTE_USER=agent`,
   `_REMOTE_USER_HOME`, `_CONTAINER_USER`, `_CONTAINER_USER_HOME`), and a
   generated wrapper that sources the env file and runs `install.sh`.
4. Emit an install hook, `user: "0"`, running the wrapper. Feature hooks come
   before `postCreateCommand` hooks.
5. Translate the Feature's own metadata with the same transforms as the
   top-level keys: `containerEnv`, `mounts`, `privileged`, `onCreateCommand`,
   `updateContentCommand`, `postCreateCommand`, `postStartCommand`. Every other
   Feature metadata key (`capAdd`, `securityOpt`, `entrypoint`, `dependsOn`,
   `installsAfter`, …) warns.

Multiple local Features are supported in declaration order;
`overrideFeatureInstallOrder` warns.

Known limitation to document: a Feature's `install.sh` runs inside the sandbox
at create, so any downloads it makes need an install-phase network policy the
user (or a later version of this project) must supply.

### 5.4 Determinism

Descriptor rendering is deterministic (stable key order, sorted where
devcontainer order carries no meaning), so golden files are byte-comparable and
BuildKit caching is stable.

## 6. Testing strategy

Development is test-first throughout (§9): each transform starts as a failing
golden case.

### 6.1 Unit and golden tests

- `internal/jsonc`: comments, trailing commas, offsets, malformed input.
- One golden directory per behaviour: every form of every implemented field,
  every skip/warn path, and one "kitchen sink" file with all ~45 properties.
- `go test -update` rewrites expectations; CI fails on any diff.
- Fuzz targets (`go test -fuzz`) for the JSONC parser and mount-string parser,
  with a short fuzz run in CI and seeds committed.

### 6.2 Schema-coverage test (devcontainer side)

Enumerates every property under every definition in the vendored
`devContainer.base.schema.json` and asserts each has a `Rule`. Also asserts no
`Rule` names a property the schema lacks. A new upstream property therefore
fails this test in the upstream-bump job and nowhere else; at runtime it
already falls into the "unknown property" warning.

The same idea for Features: every key of `devContainerFeature.schema.json` is
classified as used, warned, or inert, in `featureKeys` in
`internal/transform/features.go`, and a test keeps the two equal.

The pinned schema lists `additionalProperties` inside `devContainerCommon`'s
`properties` (an upstream mistake). It has a rule of its own, classified as
unimplemented, so the test needs no special case.

### 6.3 Output validation (Kit side)

Every golden output and every fuzz output that renders is passed through the
upstream Go module `github.com/docker/sandbox-kit-spec/v3/spec`
(`Decode`, `ValidateDeclarations`). Bumping that module is how Kit spec changes
are tracked; no hand-maintained copy of the Kit schema.

A second test asserts every capability type named in any `Rule.Emits` is one
the pinned spec module knows.

### 6.4 End-to-end through BuildKit

`scripts/e2e.sh` builds the frontend image (GoReleaser snapshot), pushes it to
a throwaway local registry, and for each `testdata/e2e` case runs
`docker buildx build … --output type=oci` with a `docker-container` builder.
It then asserts:

- the manifest carries the `vnd.docker.sandbox.kit.descriptor` annotation and
  it equals the golden descriptor,
- the layer contains the staged Feature files with the expected modes,
- expected warnings appear in the build output,
- `kit-tck validate --layout` passes. This is upstream's artifact conformance
  check (§6.6), installed with the `docker/sandbox-kit-spec/actions/setup-tck`
  action at a pinned version.

### 6.5 Runtime tests in real sandboxes

These are what make unattended releases defensible: they are the only tests
that observe behaviour rather than structure.

`sbx` can be installed on GitHub-hosted Linux runners. The Kit spec repository
does exactly that in its `release-notes.yaml` workflow on `ubuntu-latest`:

1. `sudo chmod 666 /dev/kvm` and
   `sudo sysctl -w kernel.apparmor_restrict_unprivileged_userns=0`
2. download `DockerSandboxes-linux.tar.gz` from a `docker/sbx-releases` release
   and run its `install.sh`
3. `sbx --app-name <name> login --username … --password-stdin` with a Docker
   Hub token, then `sbx --app-name <name> policy init balanced`

Reproduced here on 2026-12-07 with `sbx` v0.55.0 (§10, Phase 0): install,
login with the repository's Docker Hub token, policy init, `create` and `exec`
all work on `ubuntu-latest`. The account needed no particular plan. Two
consequences to plan around:

- It needs Docker Hub credentials as repository secrets, so it cannot run on
  pull requests from forks. Runtime tests run on pushes to `main`, in the
  upstream-bump job, and as a release gate; fork PRs get everything else.
- There is no minimal published workload: `docker/sbx-kit-shell`, used in
  upstream examples, is not on Docker Hub. The published workloads are
  `docker/sbx-kit-claude` and `docker/sbx-kit-codex`. `sbx-kit-claude` declares
  `credential@1` as optional, so it creates without an Anthropic secret and is
  the stock workload for runtime tests, pinned by tag or digest.

The test harness drives `sbx` through the adapter verbs the upstream
conformance suite defines (`create`, `exec`, `stop`, `start`, `rm`), reusing
the sbx adapter in `docker/sandbox-kit-spec/tck/adapters/sbx` rather than
scripting `sbx` directly. For each `testdata/runtime` case it builds the Kit,
creates a sandbox from a stock workload plus the Kit, and asserts through
`exec`:

| Field | Assertion |
|---|---|
| `containerEnv`, `remoteEnv` | variable present with the expected value in an agent process |
| `mounts` | path is a mount point, writable by the agent, and its content survives `stop`/`start` |
| `forwardPorts`, `appPort` | a listener started inside is reachable on the published host port |
| `onCreateCommand` … `postCreateCommand` | marker files exist, were written once, in spec order, as the agent user, in the workspace directory, and saw the declared environment |
| `postStartCommand` | marker count increases after `stop`/`start` |
| local Feature | `install.sh` ran once as root, saw its option values and `_REMOTE_USER`, before any lifecycle command |
| `privileged` | created only when the grant is accepted; refused otherwise |

Test names mirror the upstream requirement IDs they depend on (for example
`lifecycle@1/install-once`, `lifecycle@1/hook-env-restricted`,
`volume@1/persists-across-restart`), so a failure points at the upstream
contract that moved.

### 6.6 Upstream conformance material to reuse

All of it lives in `docker/sandbox-kit-spec` (`docker/sbx-releases` holds only
the `sbx` binaries):

- **`kit-tck validate`** — artifact conformance for a built Kit. Used in §6.4.
- **`kit-tck runtime --adapter`** — runtime conformance, driven through an
  adapter executable. It judges a runtime, which this project is not, so we do
  not run the suite itself; we reuse its adapter protocol and its sbx adapter.
- **`docs/spec/conformance.md`** and the `<!-- tck: … -->` requirement IDs on
  every capability page — the vocabulary for our runtime test names.
- **`tck/sandbox/*`** — the upstream checks per capability; the model for how
  to assert each behaviour through `exec`.
- **`examples/*_test.go`** (for instance `lifecycle_hooks_test.go`) — how
  upstream tests example Kits structurally; the model for our golden tests.

### 6.7 Release gate

An unattended release requires all of: lint, unit and golden tests, the
schema-coverage test, upstream validation of every output, BuildKit e2e with
`kit-tck validate`, and the runtime suite. A skipped runtime suite (missing
credentials, `sbx` install failure) counts as a failure for release purposes.

Before unattended releases are switched on, the suite is itself tested once:
each transform is deliberately broken in turn and the run must go red
(Phase 6). That is the concrete meaning of "tests we are happy with".

## 7. Upstream tracking and automatic releases

### 7.1 Pins

`upstream.lock.json` records everything external:

| Pin | Seen on 2026-12-05 |
|---|---|
| `devcontainers/spec` commit (schemas vendored from it) | `c95ffeed1d05…` (2026-03-17) |
| `github.com/docker/sandbox-kit-spec/v3` Go module | latest tag `v3.0.0-m.14` |
| `docker/sandbox-kit:3` image digest | `sha256:fcd2684c83ae…` |
| `kit-tck` release | to pin |
| `sbx` release (runtime tests) | `v0.55.0` |

The lock file is embedded in the binary and reported in `--version`, image
labels, and release notes.

### 7.2 Bump job

`.github/workflows/upstream.yml`, scheduled daily plus manual dispatch:

1. `mise run upstream:update` refreshes the pins, re-vendors schemas,
   runs `go mod tidy`, regenerates `docs/SUPPORT.md`.
2. No diff → stop.
3. Run the full release gate (§6.7), including runtime tests.
4. **Green** → open a PR for the audit trail, merge it immediately, then call
   the release workflow for a patch release whose notes list old → new pins.
   No human step.
5. **Red** → open a PR labelled `upstream-drift` with the failing output in the
   body and leave it for a human. A failing schema-coverage test means "new
   devcontainer property to classify"; a failing validation or e2e test means
   "Kit spec or frontend changed"; a failing runtime test means "`sbx`
   behaviour changed".

Implementation notes to verify when building this:

- Events caused by `GITHUB_TOKEN` do not trigger other workflows, so the
  release must be invoked as a reusable workflow (`workflow_call`) or via a
  GitHub App token, not by pushing a tag from the bump job.
- Merging from a workflow has to be compatible with branch protection on
  `main` (auto-merge with required checks, or an App with bypass).

Renovate covers the rest: Go modules, GitHub Actions (pinned by digest) and
the tool versions in `mise.toml`. It needs the Renovate GitHub app installed
on the repository.

### 7.3 Releases

GoReleaser, driven by a `v*` tag or the reusable workflow:

- static `linux/amd64` + `linux/arm64` binaries for the frontend and the CLI
  (CLI also for macOS),
- multi-arch frontend image pushed to `ghcr.io/mikfreedman/sbx-devcontainer`
  and Docker Hub `mikfreedman/sbx-devcontainer` (needs `DOCKERHUB_USERNAME` / `DOCKERHUB_TOKEN` secrets, which
  the runtime tests' `sbx login` can share) with tags `X.Y.Z`, `X.Y`, `X` and the label
  `moby.buildkit.frontend.caps=moby.buildkit.frontend.inputs,moby.buildkit.frontend.contexts`
  (BuildKit refuses frontend inputs without it),
- checksums, SBOM, keyless cosign signatures, build provenance,
- changelog grouped by commit subject.

Versioning: semver. Upstream-only bumps are patch releases. A change in how an
existing field translates is a minor release while on `0.x`. Users pin the
major tag in their `// syntax=` line, mirroring `docker/sandbox-kit:3`.

CI runs `goreleaser check` and a `--snapshot` build on every PR so release
configuration cannot rot.

## 8. Tooling and quality gates

### 8.1 mise

`mise.toml` pins every tool and defines every task, so local runs, hooks and CI
all execute the same commands:

- Tools: Go, golangci-lint, goreleaser, lefthook, govulncheck, gofumpt,
  actionlint, zizmor, shellcheck, shfmt, hadolint, gitleaks, typos, rumdl,
  yamlfmt, editorconfig-checker, deadcode; syft and cosign from Phase 5.
- Tasks: `fmt`, `lint`, `lint-fast`, `test`, `test:race`, `test:fuzz`, `e2e`,
  `generate`, `check` (everything CI runs), `check:fast` (what hooks run),
  `upstream:update`, `release:snapshot`.

CI uses `jdx/mise-action` and calls `mise run check`; there is no second
definition of the pipeline in workflow YAML.

### 8.2 Linters and checkers

Go, via golangci-lint v2 with a broad, explicit enable list (not `default: all`,
which breaks on linter additions):

- correctness: `govet` (all analyzers), `staticcheck`, `errcheck`,
  `errorlint`, `nilerr`, `nilnil`, `bodyclose`, `exhaustive`, `gosec`,
  `contextcheck`, `copyloopvar`, `durationcheck`, `makezero`, `musttag`,
  `reassign`, `recvcheck`, `wastedassign`
- style and maintainability: `revive`, `gocritic`, `unparam`, `unconvert`,
  `ineffassign`, `unused`, `misspell`, `nakedret`, `nestif`, `gocyclo`,
  `funlen`, `dupl`, `goconst`, `predeclared`, `usestdlibvars`, `perfsprint`,
  `intrange`, `modernize`
- tests: `testifylint` (if testify is used), `paralleltest`, `tparallel`,
  `thelper`, `usetesting`
- hygiene: `nolintlint` (require explanation and specific linter),
  `depguard` (keep BuildKit imports inside `internal/frontend` and
  `cmd/frontend`), `forbidigo` (no `fmt.Print*` outside `cmd/`), `gomoddirectives`
- formatters: `gofumpt`, `gci`

Outside golangci-lint:

- `govulncheck ./...`
- `go mod tidy -diff` and `go mod verify`
- `go test -race ./...` and a coverage floor on `internal/` (start at 85%)
- `deadcode` on the two binaries
- `gitleaks` (secrets), `typos` (spelling)
- `actionlint` + `zizmor` (workflow correctness and security)
- `shellcheck` + `shfmt` (scripts), `hadolint` (Dockerfile)
- `rumdl` (Markdown), `yamlfmt` (YAML), `editorconfig-checker`; chosen over
  markdownlint-cli2 and yamllint because they install as single binaries with
  no Node or Python runtime
- `goreleaser check`
- generated-file freshness: `mise run generate` must leave a clean tree

Exact linter names should be checked against the pinned golangci-lint release
when writing `.golangci.yaml`; the set changes between versions.

### 8.3 Git hooks (lefthook)

- `pre-commit` (seconds): format staged Go files, `golangci-lint run --new-from-rev=HEAD --fast-only`,
  gitleaks on staged content, typos, and the file-type linters for whatever is staged.
- `commit-msg`: subject-line rules from `AGENTS.md`.
- `pre-push`: `mise run check:fast` (full lint + unit tests + coverage test, no e2e).

`mise run setup` installs the hooks.

### 8.4 Claude Code hooks

Project `.claude/settings.json`, checked in:

- `PostToolUse` on `Edit|Write`: format the touched file and lint its package;
  findings are returned to the agent so it fixes them in the same turn.
- `Stop`: `mise run check:fast`; a failure blocks the turn from ending with a
  red tree.

Both call mise tasks, so the agent, the git hooks and CI cannot disagree. Hook
event names and the blocking-exit convention should be confirmed against the
Claude Code hooks documentation when this is written.

### 8.5 CI

Alongside CI, `codeql.yml` runs CodeQL's extended security queries for Go and
`dependency-review.yml` blocks pull requests that add a vulnerable or
incompatibly licensed dependency.

`.github/workflows/ci.yml` on PRs and pushes to `main`: `mise run check`, then
`mise run e2e`. A separate `runtime` job (§6.5) runs on pushes to `main` and
on same-repository PRs only, because it needs secrets. Go `stable` and `oldstable`. Actions pinned by commit SHA,
least-privilege `permissions`, no `pull_request_target`.

## 9. AGENTS.md

`AGENTS.md` follows the section structure of counterfeiter's `CLAUDE.md`
(<https://github.com/maxbrunsfeld/counterfeiter/blob/main/CLAUDE.md>), rewritten
for this project. `CLAUDE.md` contains only `@AGENTS.md` so Claude Code and
other agents read the same file.

| Section | Content for this repo |
|---|---|
| What this is | One paragraph: delegating BuildKit frontend, devcontainer.json → Kit v3 mixin; module path; supported Go versions. |
| Commands | `mise run check`, and each individual task; how to run one golden case, update goldens, run one e2e case; debug env vars. |
| Architecture | The numbered build flow from §4, the mapping table as the single source of truth, where warnings come from, why validation is delegated upstream. |
| Testing conventions | Golden layout, `-update`, the schema-coverage test and what a failure means, generated `docs/SUPPORT.md` must be committed, e2e prerequisites. |
| Package layout | §5.1, with the rules: `cmd/*` stays thin; BuildKit imports only in `internal/frontend`; a new field is a new `Rule` plus one transform file. |
| Development workflow | Red → green → refactor, as in the reference: add a failing golden case first, simplest passing change, then tidy and run `mise run check`. |
| Adding support for a field | Checklist: flip the `Rule` status, write the transform, add goldens for every input form and every warn path, regenerate the support matrix. |
| Upstream bumps | How `upstream:update` works and how to triage an `upstream-drift` PR. |
| Commits and pull requests | See below. |
| Contribution constraints | Keep the frontend thin, never reimplement Kit validation, unsupported input warns rather than fails, no new build args without need. |

Commit and PR rules, adopted from the reference file:

- every commit carries a DCO sign-off (`git commit -s`);
- subject is short, lowercase and imperative, with no conventional-commit
  prefixes;
- a body only when the diff does not explain itself;
- `Fixes #n` on its own line at the end when it closes an issue;
- PR bodies describe the problem and the outcome for users, not the process;
- follow-up tweaks are squashed into the commit they belong to before pushing;
- no AI attribution or co-author lines.

The `commit-msg` hook enforces the sign-off and subject rules. GoReleaser's
changelog groups by path or label rather than by commit prefix, since there
are none.

## 10. Phases

### Phase 0 — feasibility spikes (do first; each can change the design)

Result on 2026-12-05: the first three spikes **passed** with a throwaway
frontend (BuildKit v0.35.1, `docker` driver with the containerd image store).
One `docker buildx build -f .devcontainer/devcontainer.json` produced a Kit
whose manifest carried `vnd.docker.sandbox.kit.descriptor` and whose layer held
the Feature files. Details worth keeping:

- When forwarding to `gateway.v0`, remove `cmdline` and
  `build-arg:BUILDKIT_SYNTAX` from the options, or the inner Dockerfile solve
  dispatches back to our frontend.
- `dockerui.ReadEntrypoint` with `llb.FollowPaths([file, featureDir])` syncs
  only those paths from the Dockerfile directory; sibling files are not sent.
- The named context is passed as `context:<name>=input:<name>` plus a frontend
  input of the same name.
- With this driver a locally built frontend image is usable without a
  registry, which simplifies local e2e runs.

The remaining three spikes were run on 2026-12-07 in a throwaway workflow on
a hosted runner (`sbx` v0.55.0, workload `docker/sbx-kit-claude:2.1.316`):

- **`sbx` on a hosted runner: passed.** The §6.5 recipe works unchanged.
- **`args` + `env` on a mixin: passed.** A declaration-only local mixin with
  `args.spike_var` (`env: SPIKE_VAR`) and an install hook listing `SPIKE_VAR`
  in its `env`: an agent process and the hook both saw the default, and both
  saw the value passed with `--kit-arg spike_var=…`. `containerEnv` and
  `remoteEnv` translate as §3 describes.
- **`sbx` entry point: failed; the fallback applies.** `--kit <dir>`
  accepts a local Kit directory and builds a declaration-only mixin without a
  builder. It found `env-mixin/env-mixin.yaml`; for a directory holding only
  `devcontainer.json` it failed with `spec.yaml (or spec.yml) is required`. So
  `sbx` cannot consume `devcontainer.json` directly. Whether a stub
  `spec.yaml` can dispatch to this frontend is untested, because the stock
  build path may parse the descriptor itself rather than honour `# syntax=`;
  check it in Phase 4 once the frontend image exists. Until then the
  documented flow is build, then reference the image.

The image spike was run on 2026-12-10 (`sbx` v0.56.0, hosted runner): can a
devcontainer `image` become the workload? **Passed.** A hand-written
`kind: workload` Kit whose inline `build:` is `FROM
mcr.microsoft.com/devcontainers/go:1` plus one adaptation layer:

- built with the stock frontend and passed `kit-tck validate` (19 of 19);
- ran under `sbx create <dir> .` as `agent` (uid 1000) with the workspace
  mounted, passwordless `sudo`, and the image's Go on `PATH`;
- composed with the upstream `claude-mixin` example (`claude --version` ran
  and its settings were seeded);
- ran a translated `postCreateCommand` as `agent`, both as a separate mixin
  and folded into the same workload descriptor. Hooks see the image's
  `PATH`, so image tools work in lifecycle commands.

What the adaptation layer has to do, and what was learned:

- Rename the image's uid-1000 account (`vscode`, `node`) to `agent` with home
  `/home/agent`, keeping its groups, and leave a symlink at the old home;
  create the account when there is none. `sbx@1` honours whatever user the
  image declares, but SPEC-v3 §12 lets every Kit assume `agent`, and
  `claude-mixin` and our own hooks do.
- Add passwordless `sudo`, `/home/agent/workspace`, and
  `/etc/sandbox-persistent.sh` named by `BASH_ENV`; set `USER agent` and
  `bash -l` as the launch command, replacing the image's entrypoint.
- Install the platform floor when it is missing (`bash`, `git`, `curl`,
  `sudo`, a CA store, `useradd`) with `apt-get` or `apk`. Microsoft's images
  need nothing; `debian:stable-slim`, `node:22-slim` and `alpine:3` do.
  **`kit-tck` does not catch a missing floor**: it checks only what `sbx@1`
  can see statically, so the floor needs its own test.
- Write the image as a literal `FROM`. A Kit arg with `buildArg` cannot be
  overridden by `--build-arg`.
- The workspace is mounted at its host path, not at the image's `WORKDIR`.

Limits to document: an image with no shell or no `apt-get`/`apk` cannot be
adapted (warn, and emit the mixin); RPM-based images are untested; agent
mixins ship glibc binaries, so an Alpine workload may not run them; the
workload carries no Docker engine (`dockerd@1` is a separate decision).

| Spike | Pass condition | If it fails |
|---|---|---|
| Delegation | A hand-written descriptor passed as the `dockerfile` frontend input to `docker/sandbox-kit:3` via `gateway.v0` yields an annotated Kit image. | Vendor the stock frontend's `Build` as a library, or fall back to a generator CLI. |
| Named context for Features | The inline `build:` recipe can `COPY --from=sbx-devcontainer-features`. | Embed Feature files in the generated Dockerfile via heredocs. |
| `// syntax=` on JSON | `docker buildx build -f devcontainer.json` dispatches to our frontend. | Document `BUILDKIT_SYNTAX` as the only entry point. |
| `sbx` entry point | Find out what `sbx run … --kit <dir>` accepts for a local directory and whether it can point at `devcontainer.json`. Needs a host with `sbx`. | Ship a two-line stub descriptor, or document build-then-reference. |
| `args` + `env` on a mixin | A sandbox composed with the mixin has the variable set, and an install hook listing it in `env` sees it. Needs `sbx`. | Use `ENV` in the mixin's image config instead. |
| `sbx` on a hosted runner | A throwaway workflow installs `sbx` as in §6.5, logs in, creates a sandbox from a stock workload plus a published example mixin, and runs `exec`. | Self-hosted runner with KVM, or runtime tests run manually before each release (which rules out fully unattended releases). |

### Phase 1 — repository scaffold

`git init` is done and a stub `README.md` exists (status plus the
`remoteEnv` note). Add `LICENSE` (MIT), the rest of `README.md`, `mise.toml`,
`.golangci.yaml`, `lefthook.yml`, `.claude/settings.json`, `AGENTS.md`,
`CLAUDE.md`, `.editorconfig`, `.gitignore`, `go.mod`, an empty passing test,
and `ci.yml`. Add the `DOCKERHUB_USERNAME` / `DOCKERHUB_TOKEN` secrets. Exit: `mise run check` is green locally and in CI.

### Phase 2 — core translation (no BuildKit)

`jsonc`, `kit` model and renderer, the mapping table with every property
classified, the schema-coverage test, output validation, the debug CLI, and
`docs/SUPPORT.md` generation. Exit: `translate` on a file with only
unimplemented fields prints an empty mixin and one warning per field.

Result on 2026-12-09: **closed.** Notes for later phases:

- `internal/jsonc` is written in-repo rather than taken as a dependency. It
  keeps key and value offsets, members in source order with duplicates
  visible, and numbers as `json.Number`. A fuzz target holds it to
  `encoding/json` on every plain-JSON input.
- `internal/kit` renders with `go.yaml.in/yaml/v3`. The upstream `spec`
  module is imported from tests only, so golden bytes do not move when
  upstream changes its own marshalling. Requiring that module raised the
  `go` directive to 1.26.11.
- The schemas are vendored from `devcontainers/spec` at `c95ffeed1d05…`
  into `schemas/devcontainer/`. `upstream.lock.json` is still Phase 6.
- A property set twice warns at the earlier occurrence; the last value is
  the one used, as in `JSON.parse`.
- Warnings span key to value. The CLI prints `file:line:col: warning: …`
  with byte columns, and the frontend will convert them to BuildKit ranges in
  Phase 4.
- `mise run check` now includes `lint:generated` (`docs/SUPPORT.md` is
  current) and `test:fuzz` (ten seconds per fuzz target).

### Phase 3 — transforms

One at a time, test-first: `name`, `containerEnv`, `remoteEnv`,
`forwardPorts`, `appPort`, `portsAttributes` labels, `mounts`, `privileged`,
the four lifecycle commands, then local Features and their metadata. Exit: goldens for every form and
warn path; coverage floor met.

Result on 2026-12-10: **closed.** Decisions taken while building it, which
§3 and §5.3 did not settle:

- **Strings that cannot be carried.** A Kit expands `${{ … }}` anywhere in the
  descriptor, so any user string containing `${{` would read as an
  undeclared arg reference and fail the build. One guard skips such strings
  with a warning wherever they reach the descriptor: names, env values,
  labels, mount targets and commands. The same guard skips strings that use a
  dev container variable (`${localEnv:…}`, `${containerWorkspaceFolder}`, …),
  which §3 required only for env values; in a command, the shell would
  misread one silently.
- **Lifecycle hooks.** Install hooks default to root, so every hook states
  `user: agent`. `lifecycle@1` has no working-directory field, so each command
  is wrapped as `sh -c 'cd "${WORKSPACE_DIR:-$HOME}" || exit; …'`; an array
  command is passed as positional parameters to `exec "$@"`, so no shell
  reparses it. Every hook declares the same env set: `WORKSPACE_DIR` plus
  every translated variable.
- **Environment precedence.** Feature `containerEnv`, then `containerEnv`,
  then `remoteEnv`, the later winning. Only `remoteEnv` overriding
  `containerEnv` warns, since the rest is ordinary dev container merging.
  Names the runtime owns (`WORKSPACE_DIR`, `SANDBOX_NAME`, `SANDBOX_ID`,
  `IS_SANDBOX`) and names outside the Kit arg grammar are skipped.
- **Ports.** Entries are deduplicated and sorted. `appPort` accepts a number,
  `"port"` or `"host:container"` (the host half dropped with a warning, as
  upstream's wordpress example does); anything else, including an IP or a
  protocol suffix, warns.
- **Mounts.** The docker `--mount` string is read without quoting support.
  Paths are cleaned and deduplicated; a volume/tmpfs conflict at one path
  keeps the higher-precedence mount with a warning. `/` and relative targets
  warn.
- **Feature `containerEnv`.** A dev container writes it as a Dockerfile `ENV`,
  where `${PATH}` expands (Features spec, "containerEnv is added before the
  Feature is executed as ENV commands"). A Kit arg would keep it literal, so a
  Feature value containing `$` is skipped with a warning. Top-level
  `containerEnv` stays literal, as §3 says.
- **Local Features.** A Feature's value may be an options object or a string
  standing for `version`. Its id must be one path segment and unique. The
  Feature directory plus two generated files, `devcontainer-features.env`
  (options single-quoted, so the sourcing shell reads them verbatim) and
  `sbx-devcontainer-install.sh` (the wrapper), are returned as a staging
  manifest that Phase 4 turns into the named context. The descriptor's
  `build:` block, present only when a Feature is staged, is `FROM scratch`
  plus one `COPY --from=sbx-devcontainer-features`. Missing or malformed
  metadata, a missing `install.sh`, or a path outside the directory warns.
- **Tests beyond goldens.** Exec tests run the generated hooks and the
  Feature wrapper under `sh` and check the working directory, argv and
  option values byte for byte; deliberately breaking the quoting or the
  working directory turns them red. `FuzzTranslate` checks that upstream
  decodes arg defaults and hook argv to exactly what was translated.

### Phase 3b — image as the workload

`image` gets a transform: the descriptor becomes `kind: workload` with
`sbx@1` and an inline `build:` of `FROM <image>` plus the adaptation layer
recorded under Phase 0. Local Features are copied in the same recipe. With no
`image` the output stays a mixin. Skip the image with a warning when it
contains `${{` or a devcontainer variable. Exit: goldens for both kinds, a
test that builds the layer on a Microsoft image and on plain Debian and
Alpine and checks the floor, and README "Differences" updated (user renamed
to `agent`, entrypoint replaced, no Docker engine).

### Phase 4 — frontend and e2e

Gateway glue, warnings with source ranges, delegation, Feature staging,
Dockerfile for the frontend image, `scripts/e2e.sh`, e2e in CI.
Exit: a sample repo's `devcontainer.json` builds to a Kit that passes
`kit-tck validate`.

### Phase 4b — runtime tests

The `sbx` install action, the adapter-based harness, one runtime case per row
of the table in §6.5, and the `runtime` CI job. Exit: the suite is green on
`main` and fails when a transform is deliberately broken.

### Phase 5 — release pipeline

`.goreleaser.yaml`, `release.yml` (both registries), signing and SBOM, first
tagged release `v0.1.0`, README usage section against the published image.

### Phase 6 — upstream automation

`upstream.lock.json`, `scripts/update-upstream`, `upstream.yml`,
branch protection, and two rehearsals before unattended mode is enabled: the
break-each-transform check from §6.7, and a dry run where a pin is deliberately
moved backwards to prove both the green and red paths.

### Phase 7 — later

Install-phase network policy for Features, then more fields in priority order
(`hostRequirements` → `resources@1` after its spike, OCI Features, `secrets`,
docker-in-docker → `dockerd@1`).

## 11. goss

goss has no role in schema tracking. Its possible role is as the assertion
format for the runtime tests in §6.5: generate a `goss.yaml` from the same
`devcontainer.json` and run it inside the sandbox, instead of hand-written
`exec` assertions. That would make the expected behaviour of every fixture a
reviewable file.

The cost is getting the goss binary into the sandbox, which needs either a
network-policy allowance or delivery through the workspace. v0.1 therefore
uses plain Go assertions through `exec`; revisit goss once the runtime harness
exists and the delivery question has a cheap answer.

## 12. Outstanding setup

- Private vulnerability reporting, secret scanning with push protection, and
  branch protection enabled on the repository.
- The Renovate GitHub app installed on the repository.
- OpenSSF Scorecard workflow, once releases and branch protection exist.
