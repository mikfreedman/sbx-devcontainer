# Contributing

Thanks for your interest in sbx-devcontainer. The project is at an early
stage: the design is in [PLAN.md](PLAN.md) and the translation code is still
being written. Issues, design feedback and pull requests are all welcome.

## Before you start

- For anything larger than a small fix, open an issue first so the approach
  can be agreed before you spend time on it.
- Check [PLAN.md](PLAN.md) to see which phase covers the area you want to work
  on and what has already been decided.
- Support for a new `devcontainer.json` field is a good first contribution
  once the mapping table exists (Phase 2 of the plan).

## Setup

The toolchain is pinned with [mise](https://mise.jdx.dev), version 2026.12.0
or newer (`mise self-update`, or upgrade through your package manager). With
mise installed:

```shell
mise install      # Go, linters and release tooling at the pinned versions
mise run setup    # install the git hooks
mise run check    # everything CI runs
```

You also need Docker with Buildx for the end-to-end tests, once they exist.

## Making a change

Development is test-first:

1. Write a test that fails for the reason you expect.
2. Make it pass with the simplest change.
3. Tidy up, then run `mise run check`.

The linter set is deliberately broad. Please fix findings rather than
suppressing them; a `//nolint` needs the specific linter and a reason. If you
think a rule is wrong for this codebase, say so in the pull request rather
than changing `.golangci.yaml` alongside an unrelated change.

[AGENTS.md](AGENTS.md) has the full conventions for layout, testing and
commands. It is written for coding agents but applies equally to people.

## Commits

- Sign off every commit with `git commit -s`. The sign-off certifies the
  [Developer Certificate of Origin](https://developercertificate.org/): that
  you wrote the change or otherwise have the right to submit it under the
  project's licence.
- Subject line: short, lowercase, imperative, 72 characters or fewer, with no
  conventional-commit prefix. For example
  `translate forwardPorts to port capabilities`.
- Add a body only when the diff does not explain itself.
- Put `Fixes #123` on its own line at the end when the commit closes an issue.
- Squash fix-up commits before asking for review.
- Do not add co-author or tool attribution lines. Whoever signs off the commit
  is responsible for it, however it was written.

The `commit-msg` hook checks the mechanical parts of these rules.

## Pull requests

- Describe the problem and what changes for users. There is no need to list
  commits or narrate how the change was made.
- Keep a pull request to one logical change.
- CI must pass. Tests that need repository secrets do not run on pull requests
  from forks; a maintainer runs them before merging.
- Changing how an existing field is translated is a behaviour change for
  users. Call it out in the description.

## Reporting bugs

Please include:

- the `devcontainer.json` that shows the problem, reduced as far as you can;
- the command you ran and its full output, including warnings;
- the versions of Docker, Buildx and the frontend image.

Remove secrets and private hostnames before posting.

## Security

Do not report vulnerabilities in public issues. See [SECURITY.md](SECURITY.md).

## Licence

By contributing you agree that your contributions are licensed under the
[MIT License](LICENSE).
