# schwung-whatsapp — Share with WhatsApp on the Ableton Move

A [Schwung](https://github.com/charlesvestal/schwung) tool for the Ableton
Move that sends any file on the device to your phone through WhatsApp. Browse,
pick the file, press the jog wheel — it arrives in your own *Message Yourself*
chat (or a recipient you configure), straight from the Move.

## Why

Getting a song, a bounce or a photo off the Move normally means a computer on
the same network — the Schwung Manager file browser is fine, but it is a
*pull*: open a browser, log in, find the file, download it. This tool is a
*push*: pick a file on the Move and it shows up on your phone in WhatsApp.

It runs entirely on the Move. The service embeds
[whatsmeow](https://github.com/tulir/whatsmeow), a Go implementation of
WhatsApp's linked-device (multi-device) protocol — so there is no JVM, no
companion server, no Home Assistant and no cloud account. Pair the Move once
by entering a short code in WhatsApp, and after that sharing a file is two
presses on the device.

> **Unofficial client.** This uses WhatsApp's multi-device protocol through an
> unofficial library, not an officially supported API; this project is not
> affiliated with or endorsed by WhatsApp or Meta. Using it is outside
> WhatsApp's terms of service. The common, low-risk pattern is a single linked
> device on your own account sending to yourself — but there is a non-zero
> risk of account restriction, and WhatsApp protocol changes can break it until
> the library updates. Understand this before installing.

## Controls

```
 Jog          scroll the list / change a digit
 Jog click    select, confirm, send / move to the next digit
 Back         up one folder; at UserLibrary, leave the tool
```

- **Pair (first time only)** — the tool asks for your phone number in
  international format, then shows an **8-character code**. Type it into
  WhatsApp on your phone: *Linked devices → Link with phone number*. The code
  expires after about a minute; press again for a new one. Once linked, the
  session is stored on the Move and you will not be asked again.
- **Browser** starts in **UserLibrary** (`/data/UserData/UserLibrary`), where
  your material lives. **Folders are listed first**, then all files of the
  current folder. Back goes up one folder; at UserLibrary it exits the tool.
- **Send** — picking a file asks to confirm ("Send `<name>` to yourself"), then
  shows *Sending…* and *Sent ✓* (or the error). Click dismisses back to the
  browser. Photos go as images, audio (mp3, wav, m4a, …) as audio, video as
  video, everything else as a document.
- If the background service is switched off, the tool says so — enable it on
  the module's page in Schwung Manager.

## Setup

You need:

- an Ableton Move running [Schwung](https://github.com/charlesvestal/schwung)
  **1.12.0 or newer** (module services);
- Wi-Fi with **internet access** (the Move talks to WhatsApp's servers
  directly);
- a phone with WhatsApp on the same account you want to send from.

### Install from Schwung Manager

Install **WhatsApp** from the module manager
(`http://move.local:7700`) and enable its background service. On a first
install through the manager the service is switched on and started
automatically.

### Pair

1. Open **WhatsApp** in the Tools menu.
2. Enter your phone number in international format (digits and a leading `+`).
3. The Move shows an 8-character code.
4. On your phone: **WhatsApp → Linked devices → Link with phone number**, then
   type the code.
5. The Move shows *Linked ✓* and opens the file browser.

The session is kept in `wa-session.db` inside the module folder, so the pairing
survives reboots and module updates. Uninstalling the module removes it — you
pair again after a reinstall.

### Send a file

Browse to the file (folders first, then files), pick it, confirm, done. The
default recipient is yourself — the file lands in your *Message Yourself*
chat, next to everything else you send there.

### Send to a fixed recipient instead

Create `config.json` in the module folder with the recipient's number in
international format:

```json
{ "recipient": "+491700000000" }
```

Leave it out to send to yourself.

## On the Move

```
/data/UserData/UserLibrary/…                              your files (browsable)
/data/UserData/schwung/modules/tools/whatsapp/
  module.json  ui.js  help.json  service.sh  wa-service
  wa-session.db                                           linked-device session (created on pairing)
  config.json                                             optional: fixed recipient
/data/UserData/schwung/services/whatsapp.log              the service's log
```

## How it works

- **The Move never speaks the WhatsApp protocol in the UI.** A Schwung tool UI
  runs in QuickJS and cannot run background programs, hold a long-lived
  encrypted connection, or keep state between sessions. The `wa-service`
  daemon — a module service supervised by Schwung Manager (runs as `ableton`,
  nice 10, cores 0–2) — owns the whatsmeow client and the SQLite session. The
  tool UI is just screens: it lists files with the QuickJS `os` module, asks
  the service to pair or send over loopback HTTP (`127.0.0.1:18472`), and
  shows progress from a small state file.
- **Pairing** uses WhatsApp's phone-number flow: the service asks for a link
  code for your number, which the phone accepts in *Link with phone number*.
  No QR scanner is involved; the 8-character code fits the Move's 128×64
  display.
- **Sending** uploads the file to WhatsApp (media type chosen by extension)
  and sends it to the own-JID *Message Yourself* chat, or to the configured
  recipient.
- **Safety rails**: file paths must resolve to a regular file inside
  `/data/UserData`; only one send runs at a time; the service listens on
  loopback only (nothing on the network can reach it); the session file is
  mode `0600`.
- **Low footprint by design**: the service does not hold a WhatsApp connection
  in the background. At boot it loads the stored session without connecting;
  it opens the encrypted websocket only for a pairing or a send and
  disconnects again 90 seconds after the last activity. Uploads are streamed
  through a temporary file in the module folder, so memory stays flat however
  large the file is, and `service.sh` caps the Go heap (`GOMEMLIMIT=64MiB`).
- **Only what sending needs is stored**: history sync is never downloaded
  (`ManualHistorySyncDownload`), automatic app-state sync is disabled, and
  contact names are dropped by a no-op contact store. `wa-session.db` holds
  the device keys and your own phone/LID mapping — not your address book.
  Synced rows left by an older session (contacts, message secrets, privacy
  tokens, app-state bookkeeping) are deleted and the file vacuumed on service
  start. Incoming messages are never shown.

## Notes and caveats

- Sends need internet and a correct system clock on the Move (TLS).
- Pairing occupies one of WhatsApp's linked-device slots (up to four).
- Very large files are refused with a clear message; typical bounces are
  nowhere near the limit.
- The tool only sends out — it does not read or show incoming messages.
- The service can be switched off on the module page in Schwung Manager; the
  manager keeps that switch in `/data/UserData/schwung/services.json`, so it
  stays off across reboots and module updates (and the tool then shows
  "Service off").

## Development

```bash
./scripts/test.sh                 # go test, in the build image (SKIP_DOCKER=1 for local Go)
./scripts/build.sh                # cross-build for the Move (ARM64) into dist/
./scripts/install.sh              # copy to the Move as ableton (DEVICE=…, DEVICE_USER=…)
./scripts/release.sh 0.1.0        # GitHub release with the tarball attached (needs gh)
```

The service is a static pure-Go binary (`CGO_ENABLED=0`; SQLite is compiled in
via `modernc.org/sqlite`), so the ARM64 cross-build needs no C toolchain.
`scripts/build.sh` and `scripts/test.sh` run in Docker (Go 1.27; on Windows
from Git Bash through Docker in WSL) by default; with a local Go 1.26+
toolchain, set `SKIP_DOCKER=1`.

`go test` covers the service's non-network parts: path validation (outside
`/data/UserData`, symlinks, missing files), the media-type mapping, the
busy/unlinked responses, state transitions, and the session path resolved from
`SCHWUNG_MODULE_DIR`. Linking and sending are verified against a real account
on a device.

`release.sh <version>` checks that `module.json` and `release.json` already
carry the version, runs the tests, rebuilds the tarball, verifies the tarball's
`module.json`, and publishes a GitHub release (tag `v<version>`, asset
`whatsapp-module.tar.gz`) with `gh`. Bump both version fields, commit, push to
`main`, then run it.

## Layout

```
module.json                 the Schwung module manifest (tool + service)
ui.js                       the Move UI: pair, browser, send screens
help.json                   on-device help
service.sh                  service entry: exec's wa-service
cmd/wa-service/             the daemon: whatsmeow client, HTTP on 127.0.0.1:18472
internal/store/             sqlite session store wiring
internal/sender/            path validation, media-type mapping, upload/send
scripts/                    build, test, install, release; in-docker/ runs inside Docker
```

## Licence

MIT — see [LICENSE](LICENSE). Third-party components are listed in
[THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md); whatsmeow is
MPL-2.0 and its libsignal dependency is GPL-3.0. WhatsApp is a trademark of
Meta; this project is not affiliated with or endorsed by Meta.
