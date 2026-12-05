# Security Policy

## Supported versions

Security fixes land on the default branch (`main`) of `github.com/praneethravuri/vulcan`. There are no long-lived release trains yet. Use a build from `main` or a tagged release when tags exist.

| Track | Supported |
| --- | --- |
| `main` | Yes |
| Older commits / forks | No |

## Reporting a vulnerability

Do not open a public issue for security reports.

Email **prav2500@gmail.com** with:

- A short description of the issue
- Steps to reproduce
- Impact (what an attacker could do)
- Your preferred contact for follow-up

You should get an acknowledgement within a few business days. If the report is accepted, we will work on a fix and credit you if you want. If it is declined, we will say why.

## Scope

In scope: the `vu` CLI, its dependencies as declared in `go.mod`, and GitHub Actions workflows in this repository.

Out of scope: social engineering, denial of service against GitHub.com, and issues that require a compromised developer machine.
