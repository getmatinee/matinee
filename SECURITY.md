# Security policy

Matinee is fully self-hosted there is no central service, no account infrastructure and no telemetry, so the attack surface is the server you run and the clients you pair with it.

## Reporting a vulnerability

Do not open a public issue for a security problem. Report it privately:

- GitHub: the "Report a vulnerability" button on the Security tab of the affected repository under https://github.com/getmatinee
- Email: feedback@get-matinee.com, with the subject prefix `[matinee-security]`

Include what you found, how to reproduce it, and the version (`GET /api/version`). You will get an acknowledgment within 72 hours and a status update at least every two weeks until the issue is resolved. Coordinated disclosure is appreciated; we will credit you in the release notes unless you prefer otherwise.

## Supported versions

Only the latest public release receives security fixes. Older releases get no backports, so upgrade before reporting against one.

## Scope notes

- The registration flow, stream tokens, refresh tokens, device tokens, kids-mode enforcement and per-library grants are security boundaries; bypasses there are always in scope.
- Plugins run in a sandboxed JavaScript runtime and reach the server only through the scopes the administrator approved at installation. Malicious plugin *content* is the admin's responsibility, while sandbox escapes and access beyond the approved scopes are in scope.
- Denial of service through deliberately oversized media files is out of scope; the server trusts the administrator's library.
