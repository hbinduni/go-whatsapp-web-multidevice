# v2.0.24 WhatsMeow and security update

WhatsMeow moves from [`b2b1e71d45e2` to `6986d8707c02`](https://github.com/tulir/whatsmeow/compare/b2b1e71d45e2...6986d8707c02). The session schema stays at version 16. No manual migration is required.

## Client changes

- `POST /group` accepts `member_share_group_history_mode`. Set `admin_share` to restrict history sharing with new members to admins. Omitting it uses [WhatsMeow’s default](https://github.com/tulir/whatsmeow/pull/1375), `all_member_share`.
- An unregistered recipient now returns HTTP 400 with `INVALID_JID`. The response omits the recipient’s phone number.
- `/user/info` returns the verified business name without certificate data. Video messages include the streaming metadata supplied by WhatsMeow.
- QR rotation removes the previous image before publishing its replacement. A cleanup failure stops rotation.

## Security

[Go 1.27.5](https://go.dev/doc/devel/release#go1.27.0) and `x/net` v0.65.0 address six findings in the previous build. They cover [media type parsing](https://pkg.go.dev/vuln/GO-2026-7037), [JSON decoding](https://pkg.go.dev/vuln/GO-2026-7038), [multipart headers](https://pkg.go.dev/vuln/GO-2026-7039), [HTTPS proxy connections](https://pkg.go.dev/vuln/GO-2026-7049), [IDNA processing](https://pkg.go.dev/vuln/GO-2026-7051) and [HTTP trailers](https://pkg.go.dev/vuln/GO-2026-7052).

The update also includes [fasthttp v1.83.0](https://github.com/valyala/fasthttp/releases/tag/v1.83.0), [the TIFF decoder fix](https://go-review.googlesource.com/c/image/+/821880) in `x/image` v0.49.0 and SQLite driver v1.14.55. Both runtime images use [Alpine 3.25.1](https://alpinelinux.org/releases/) for continued security support of community packages such as FFmpeg.

## Local verification

Govulncheck v1.11.0 found no known vulnerabilities in the updated source, modules or local binary. OSV found no matches across 68 Go dependencies. The build, vet, unit tests, race tests and workflow lint passed. The full lint report matched the existing 109 findings, and `make check-all` still stops at lint.

A synthetic SQLite session created with the previous dependencies retained its device and session data across two opens with the update. Live WhatsApp pairing, PostgreSQL and the release image still need verification.
