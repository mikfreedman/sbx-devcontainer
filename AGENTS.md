# Repository guidance

This file provides guidance for working with code in this repository.

## What this is

`sbx-devcontainer` (module `github.com/mikfreedman/sbx-devcontainer`) is a
BuildKit frontend that builds a Docker Sandboxes Kit from an existing
`devcontainer.json`. It translates the file into a Kit v3 `kind: mixin`
descriptor and hands the build to the stock `docker/sandbox-kit:3` frontend.
It is not itself a Kit; its output is one.

The translation runs without BuildKit: `sbx-devcontainer translate` prints the
descriptor a build would produce. The BuildKit frontend does not exist yet.
`PLAN.md` holds the design, the scope and the phases, and records which parts
exist. Read it before starting a phase, and update it when a decision changes.

## Commands

Tools and tasks are defined in `mise.toml`. Everything is run through mise so
that local runs, git hooks, agent hooks and CI use the same commands.

```shell
mise install         # install the pinned toolchain
mise run setup       # install git hooks (lefthook)
mise run check       # everything CI runs: all linters, then tests
mise run check:fast  # Go lint and tests only; what the hooks run
mise run fmt         # format Go, shell and YAML
mise run generate    # regenerate docs/SUPPORT.md from the mapping table
mise run build       # build the CLI into dist/sbx-devcontainer
mise run install     # install the CLI into $(go env GOPATH)/bin
```

Individual steps:

```shell
mise run lint:go        # golangci-lint, full set
mise run lint-fast      # golangci-lint, fast linters only
mise run lint:mod       # go mod tidy -diff, go mod verify
mise run lint:vuln      # govulncheck
mise run lint:deadcode  # unreachable functions
mise run lint:actions   # actionlint, zizmor
mise run lint:shell     # shellcheck, shfmt
mise run lint:md        # rumdl
mise run lint:yaml      # yamlfmt
mise run lint:secrets   # gitleaks
mise run lint:typos     # typos
mise run lint:generated # docs/SUPPORT.md matches the mapping table
mise run test           # go test -race, plus the coverage floor on internal/
mise run test:fuzz      # each fuzz target for ten seconds
```

Run one package or one test:

```shell
mise exec -- go test ./internal/version/ -run TestString -v
mise exec -- go test ./internal/mapping/ -run TestGolden/empty -v
mise exec -- go test ./internal/mapping/ -run TestGolden -update  # rewrite goldens
```

Translate a file by hand, without BuildKit:

```shell
mise exec -- go run ./cmd/sbx-devcontainer translate path/to/devcontainer.json
```

## Architecture

The intended build flow is in `PLAN.md` §4. In short:

1. The frontend reads `devcontainer.json` from the build's Dockerfile source.
2. It parses JSONC, keeping byte offsets so warnings can point at a line.
3. It walks the mapping table. Each devcontainer property has exactly one
   rule: a transform, or "unimplemented, warn".
4. It renders a Kit v3 mixin descriptor and forwards the build to
   `docker/sandbox-kit:3` through `gateway.v0`.

Rules that hold throughout:

- The mapping table is the single source of truth. Runtime behaviour, the
  support matrix in the docs, and the schema-coverage test all read it.
- Kit validation and publishing belong to the upstream frontend and the
  upstream `spec` Go module. Never reimplement them here.
- Unsupported input produces a warning, not a failure.

## Testing conventions

- Tests are table-driven and use the standard library `testing` package.
- Tests run in parallel (`t.Parallel()`) unless they touch package state; say
  why in a `//nolint:paralleltest` comment when they cannot.
- Statement coverage of `internal/` must stay at or above 85%
  (`scripts/coverage.sh`).
- Golden cases live in `testdata/golden/<case>/`: `devcontainer.json`,
  `expected.kit.yaml` and `expected.warnings.txt`. Each output is also checked
  with the upstream `spec` decoder. Add a case for every input form and every
  warning path; review the diff after `-update`.
- `internal/mapping/coverage_test.go` keeps the mapping table equal to the
  property set of the vendored schema in `schemas/devcontainer/`. A failure
  after a schema bump means a new property to classify.
- `docs/SUPPORT.md` is generated; commit it with any change to the table.
- Planned and not yet present: BuildKit end-to-end tests and runtime tests in
  real sandboxes. `PLAN.md` §6 describes each; follow it when adding them.

## Package layout

Keep the layout in `PLAN.md` §5.1.

- `cmd/*` stays thin: flag handling and wiring only.
- BuildKit imports are allowed only in `internal/frontend` and `cmd/frontend`;
  `depguard` enforces this.
- Supporting a new devcontainer field means one rule in the mapping table and
  one transform file, not a new package.
- Transforms in `internal/transform` record into `State`; only
  `State.Assemble` builds the descriptor. Never make a transform depend on
  which property came first.
- Every user string that reaches the descriptor goes through
  `Context.usable`, which skips `${{`, NUL and dev container variables.

## Adding support for a field

1. Add golden cases for every input form and every warning path, and watch
   them fail.
2. Write the transform, then set the rule's `Status`, `Emits` and `Apply`.
3. Run the goldens with `-update` and read every changed line.
4. `mise run generate`, and update README.md's "Differences" section if the
   behaviour differs from a dev container.

## Development workflow: red, green, refactor

Every fix or feature follows strict test-first development:

1. **Red.** Write a test that reproduces the issue or specifies the behaviour,
   and watch it fail for the expected reason. For a transform this is a golden
   case.
2. **Green.** Write the simplest code that makes it pass. Nothing more.
3. **Refactor.** With the test passing, remove duplication in the code just
   touched, keeping the suite green. Then run `mise run check`.

Do not skip step 1, even for a one-line fix.

## Linting

The linter set is deliberately broad. Fix findings rather than suppressing
them. A `//nolint` needs the specific linter and a reason, and `nolintlint`
rejects one without. Do not relax `.golangci.yaml` to get a change through;
raise it in the pull request instead.

## Commits and pull requests

Every commit carries a DCO sign-off: always `git commit -s`.

Write commit messages and pull request descriptions in plain prose:

- Subject: short, lowercase, imperative ("translate forwardPorts to port
  capabilities"). No conventional-commit prefixes.
- Body only when the diff does not explain itself: what was wrong, and what
  changes for the user. A few sentences, not headings or file inventories.
- `Fixes #n` on its own line at the end when it closes an issue.
- Pull request body: describe the problem and the outcome for users, not the
  commit list. Do not narrate the process.
- Squash follow-up tweaks into the commit they belong to before pushing.
- No AI attribution or co-author lines.

`scripts/commit-msg.sh` enforces the mechanical parts through the `commit-msg`
hook.

## Contribution constraints

Keep the frontend thin, avoid new build arguments, avoid internal complexity,
and keep unit coverage high.
