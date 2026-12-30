# Third-party components

`wa-service` is built from the Go modules listed in [go.mod](go.mod). Their
licenses are reproduced in each module's own repository; the table below
records what each one is.

| Module | Version | License | Source |
|---|---|---|---|
| go.mau.fi/whatsmeow | v0.0.0-20261222190848-64f7de68a738 | MPL-2.0 | https://github.com/tulir/whatsmeow |
| go.mau.fi/util | v0.12.0 | MPL-2.0 | https://github.com/mautrix/go-util |
| go.mau.fi/libsignal | v0.2.3 | GPL-3.0 | https://github.com/tulir/libsignal-protocol-go |
| google.golang.org/protobuf | v1.36.12 | BSD-3-Clause | https://github.com/protocolbuffers/protobuf-go |
| modernc.org/sqlite | v1.64.0 | BSD-3-Clause | https://gitlab.com/cznic/sqlite |
| modernc.org/libc | v1.80.1 | BSD-3-Clause | https://gitlab.com/cznic/libc |
| modernc.org/mathutil | v1.7.1 | BSD-3-Clause | https://gitlab.com/cznic/mathutil |
| modernc.org/memory | v1.12.1 | BSD-3-Clause | https://gitlab.com/cznic/memory |
| filippo.io/edwards25519 | v1.2.0 | BSD-3-Clause | https://github.com/FiloSottile/edwards25519 |
| github.com/beeper/argo-go | v1.1.2 | MIT | https://github.com/beeper/argo-go |
| github.com/coder/websocket | v1.8.16 | ISC | https://github.com/coder/websocket |
| github.com/dustin/go-humanize | v1.1.0 | MIT | https://github.com/dustin/go-humanize |
| github.com/elliotchance/orderedmap/v3 | v3.1.0 | MIT | https://github.com/elliotchance/orderedmap |
| github.com/google/uuid | v1.6.0 | BSD-3-Clause | https://github.com/google/uuid |
| github.com/mattn/go-colorable | v0.1.14 | MIT | https://github.com/mattn/go-colorable |
| github.com/mattn/go-isatty | v0.0.24 | MIT | https://github.com/mattn/go-isatty |
| github.com/ncruces/go-strftime | v1.1.0 | MIT | https://github.com/ncruces/go-strftime |
| github.com/petermattis/goid | v0.0.0-20261216001037-62aa10022a66 | Apache-2.0 | https://github.com/petermattis/goid |
| github.com/remyoudompheng/bigfft | v0.0.0-20230129092748-24d4a6f8daec | BSD-3-Clause | https://github.com/remyoudompheng/bigfft |
| github.com/rs/zerolog | v1.35.1 | MIT | https://github.com/rs/zerolog |
| github.com/vektah/gqlparser/v2 | v2.5.27 | MIT | https://github.com/vektah/gqlparser |
| golang.org/x/crypto | v0.62.0 | BSD-3-Clause | https://cs.opensource.google/go/x/crypto |
| golang.org/x/exp | v0.0.0-20261214193729-c46b427933ef | BSD-3-Clause | https://cs.opensource.google/go/x/exp |
| golang.org/x/net | v0.65.0 | BSD-3-Clause | https://cs.opensource.google/go/x/net |
| golang.org/x/sync | v0.25.0 | BSD-3-Clause | https://cs.opensource.google/go/x/sync |
| golang.org/x/sys | v0.51.0 | BSD-3-Clause | https://cs.opensource.google/go/x/sys |
| golang.org/x/text | v0.45.0 | BSD-3-Clause | https://cs.opensource.google/go/x/text |

The Go standard library is distributed under the Go BSD-3-Clause license.

## Note on copyleft components

- **whatsmeow** and **go.mau.fi/util** are MPL-2.0. File-level copyleft: their
  source is available at the links above, and modifications to their files
  must be published under the same license.
- **go.mau.fi/libsignal** is GPL-3.0. The compiled `wa-service` binary links it
  through whatsmeow. If you redistribute the binary, the GPL-3.0 requires that
  the corresponding source (including any modifications to that library) is
  made available under GPL-3.0 and that recipients are told so. The MIT
  license in [LICENSE](LICENSE) covers this project's own code only.
- The remaining modules are permissive (MIT, ISC, BSD-3-Clause, Apache-2.0).

WhatsApp is a trademark of Meta. This project is not affiliated with or
endorsed by Meta.
