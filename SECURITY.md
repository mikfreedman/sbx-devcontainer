# Security policy

## Reporting a vulnerability

Please report security issues privately through GitHub's
[private vulnerability reporting](https://github.com/mikfreedman/sbx-devcontainer/security/advisories/new)
rather than in a public issue or pull request.

Include what you found, how to reproduce it and what you think the impact is.
You will get an acknowledgement, and a fix or an explanation will follow as
soon as is practical. This is a volunteer-maintained project, so there is no
guaranteed response time.

## Scope

This project turns a `devcontainer.json` into a Docker Sandboxes Kit at build
time. Reports are especially useful when a crafted `devcontainer.json` or
local Feature can:

- read or write files outside the build context,
- produce a Kit that requests more access than the input file asks for, or
- cause the frontend to run code during the build.

Vulnerabilities in Docker, BuildKit, Docker Sandboxes or the Kit frontend
belong with those projects.

## Supported versions

Only the latest release receives fixes.
