# Security policy

## Supported versions

Only the newest commit of `main` gets security fixes.

## Report a vulnerability

Do not open a public issue.

Report it in private on the
[security page](https://github.com/abgeo/maroid/security/advisories/new) of the
repository. If you cannot use GitHub, write through the
[contact page](https://www.abgeo.dev/contact/).

Give the affected commit, the steps to reproduce, and the impact.

## Response and disclosure

| Step                             | Time                               |
| -------------------------------- | ---------------------------------- |
| First answer to the report       | 7 days                             |
| Assessment of the report         | 14 days                            |
| Fix of a confirmed vulnerability | 90 days, sooner for a critical one |

The disclosure is coordinated: the advisory and the fix are published together. The
advisory names you, unless you ask otherwise. Please keep the report private until then.

## Scope

In scope:

- The hub, the deck, the gate, the libraries, and the plugins in this repository.
- The firmware in `firmware/`.
- The development setup in `docker-compose.yaml` and `.docker/`, when a default leaks
  into a deployment.

Out of scope:

- A site or an API of a service that a plugin reads. Report it to its publisher.
- A plugin that breaks because a service changed. Open a bug report.
- A third party image, such as PostgreSQL, Dex, or OpenBao. Report it upstream.
