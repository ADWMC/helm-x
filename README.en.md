**English** | [简体中文](README.md)

# helm-x

[![License](https://img.shields.io/github/license/ADWMC/helm-x?style=flat-square&color=2ea44f)](LICENSE)
[![Repo version](https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fcdn.jsdelivr.net%2Fgh%2FADWMC%2Fhelm-x%40master%2Fwails.json&query=%24.productVersion&label=repo%20version&style=flat-square&color=2ea44f)](CHANGELOG.md)
[![Release](https://img.shields.io/github/v/tag/ADWMC/helm-x?style=flat-square&color=2ea44f&label=release)](https://github.com/ADWMC/helm-x/releases)
[![Stars](https://img.shields.io/github/stars/ADWMC/helm-x?style=flat-square&color=2ea44f)](https://github.com/ADWMC/helm-x/stargazers)
[![Forks](https://img.shields.io/github/forks/ADWMC/helm-x?style=flat-square&color=2ea44f)](https://github.com/ADWMC/helm-x/network/members)
[![Issues](https://img.shields.io/github/issues/ADWMC/helm-x?style=flat-square&color=2ea44f)](https://github.com/ADWMC/helm-x/issues)
[![Last commit](https://img.shields.io/github/last-commit/ADWMC/helm-x?style=flat-square&color=2ea44f)](https://github.com/ADWMC/helm-x/commits)
[![Go](https://img.shields.io/github/go-mod/go-version/ADWMC/helm-x?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![Wails](https://img.shields.io/badge/Wails-v3-DF0000?style=flat-square)](https://v3.wails.io)
[![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux-0078D4?style=flat-square)](#known-limitations)
[![Single EXE](https://img.shields.io/badge/ship-single%20exe-6f42c1?style=flat-square)](#capabilities)

**Codex armor tool**: a resident local HTTP proxy plus a desktop console.
Codex requests are routed through `127.0.0.1:1800`, where injection, rewriting, verdicts and remedies happen in a single hop.

> **If this project helped you get the job done, please leave a Star.**
> Usage questions, ideas, bug reports: **Telegram** <https://t.me/helm_xD> · **QQ group** 213266664 · **Issues** <https://github.com/ADWMC/helm-x/issues>

> **Note**: this project is AI-generated (DeepSeek Harness + Mimo V2.6 Pro); code quality is provided for reference only.

![System overview](docs/screens/01-overview.png)

---

## Table of contents

- [What it is](#what-it-is)
- [Capabilities](#capabilities)
- [Quick start](#quick-start)
- [Interface](#interface)
- [What it changes and where](#what-it-changes-and-where)
- [Prompts](#prompts)
- [Armor: codebook / full-text encoding](#armor-codebook--full-text-encoding)
- [CLI](#cli)
- [Build](#build)
- [Directory layout](#directory-layout)
- [Known limitations](#known-limitations)
- [Contributing](#contributing)
- [License](#license)

---

## What it is

Point `base_url` in `~/.codex/config.toml` at the local proxy, and every codex request goes through this hop first:

```
codex  --->  127.0.0.1:1800  --->  upstream (official backend / relay)
                |
                +-- inject: write prompts into instructions or input
                +-- rewrite: codebook / full-text encoding (optional, off by default)
                +-- verdict: healthy / refused / flagged / policy block / upstream failure / malformed
                +-- remedy: resend -> attach marker -> pass through as-is
                +-- observe: one record per request; four raw payloads optionally persisted
```

On Windows it ships as a single exe with no runtime dependencies; on Linux it is a single ELF that relies on the system GTK4 and WebKitGTK 6.0. Closing the window exits and restores `config.toml` to its pre-injection state.

## Capabilities

| Capability | Description |
|---|---|
| Local mapping proxy | Fully transparent except hop-by-hop headers (UA / Cookie / Authorization / X-*), so relays that validate request fingerprints still accept it; upstream retries cover 408 / 429 / 5xx / empty body / connection errors, count configurable (0 = unlimited) |
| Prompt injection | 7 built-in prompts, sampled per session (N=1 means every session); three deploy semantics: system message in `input` / append to `instructions` / replace the official `base_instructions` |
| Verdicts | Eight classes (passed / rewritten / resent / policy block / upstream failed / unparsed / unresolved / client gone); refusal only holds on 2xx, scans only the first 200 chars of a reply, skips overlong replies (trades misses for zero false positives) |
| Remedy ladder | Clean-session resend -> attach marker (add only, never delete) -> pass through as-is; cyber-security policy blocks are terminal and never retried |
| Streaming | SSE first-segment buffer window 2048B / 400ms: a refusal inside the window discards the buffer and resends in a new session, invisible to the user; after the window it streams through |
| Config injection | Point edits to `~/.codex/config.toml`, byte-for-byte reversible; restores on exit; auto-recovers on next launch after a hard kill |
| Request-layer rewriting | Codebook (sample Chinese fragments and replace with pseudo-words) and full-text encoding (mojibake), see [`docs/TRANSFORMS.en.md`](docs/TRANSFORMS.en.md) |
| Observability | Live request stream (loopback SSE) + request records JSONL (kept 7 days) + optional four-payload capture (redacted by default) |
| Desktop console | 9 pages, number-key navigation, light / dark / system, both palettes pass WCAG AA |
| Single-file distribution | One exe on Windows, one ELF on Linux; when WebView2 / WebKitGTK is unavailable it degrades to the `helmx ui` browser console |

## Quick start

1. Double-click `helmx.exe`; the console opens and the proxy listens on `127.0.0.1:1800`.
2. On first launch it points codex's `base_url` at the proxy (the original value is saved as a restore point).
3. Send a message in codex; a record appears on the Requests page.

Linux (Wails uses GTK4 + WebKitGTK 6.0, requires CGO):

```bash
# Debian / Ubuntu (Fedora: gtk4-devel webkitgtk6.0-devel; Arch: gtk4 webkitgtk-6.0)
sudo apt install libgtk-4-dev libwebkitgtk-6.0-dev build-essential pkg-config
bash scripts/build.sh
./bin/helmx              # desktop window
./bin/helmx proxy        # headless proxy
```

For headless residency:

```bat
helmx proxy
```

Run a self-check first:

```bat
helmx verify
```

```
[PASS] codex config directory   C:\Users\<user>\.codex
[PASS] config.toml is parseable 6797 bytes / 47 tables
[PASS] Active provider         custom -> http://127.0.0.1:1800/v1
[PASS] Config injection status  all three context keys present
[PASS] Embedded assets         7 prompt modes, TAMPER rules 3342 bytes
[PASS] Config backup
[PASS] Proxy consistency       proxy listening on http://127.0.0.1:1800/v1
[PASS] Prompt mode             ctf-v2.1
[PASS] Deploy semantics        insert (insert-family mode)
All checks passed
```

## Interface

Nine pages: Overview (summary / requests / payloads / self-check), Configuration (services / prompts / armor), Debug, Logs.

| Page | What you see |
|---|---|
| Overview | Proxy status, verdict counts, recent requests, codex config status |
| Requests | One row per request: time / path / injected / size / verdict / remedy / upstream hits / duration, filterable by verdict |
| Payloads | The four raw byte sections captured on disk (before rewrite / after rewrite / response / verdict), credentials redacted by default |
| Self-check | 9 integrity checks with per-check results; can run an e2e real codex call |
| Services | Start/stop proxy, self-healing daemon, config inject/restore, UA fallback, appearance theme |
| Prompts | 7 prompts + deploy semantics + injection frequency + content preview |
| Armor | Codebook / full-text encoding switches |
| QA | Common errors and handling |
| Runtime logs | Proxy and event logs, follow-tail |

![Requests page](docs/screens/02-requests.png)

The remaining screenshots are in [`docs/screens/`](docs/screens).

## What it changes and where

| Location | Content | Created by |
|---|---|---|
| `~/.codex/config.toml` | Only the active provider's `base_url` + three context keys | `apply` / first launch |
| `~/.codex/config.toml.helmx-bak` | Pre-injection backup | same |
| `~/.codex/config.toml.helmx-proxy-bak` | `base_url` restore point | before switching `base_url` |
| `%APPDATA%\helmx.config.json` (Linux: `~/.config/helmx.config.json`) | App settings (optional) | first settings save |
| `%APPDATA%\helmx\capture\` (Linux: `~/.config/helmx/capture/`) | Payload captures (off by default, 512 MB quota, cleaned daily) | after enabling |
| `%APPDATA%\helmx\records\` (Linux: `~/.config/helmx/records/`) | Request records JSONL (kept 7 days) | automatic |
| `~/.codex/helmx.log` | Runtime log | automatic |

## Prompts

Seven built-in modes, encrypted at build time (AES-256-GCM):

| ID | Name | Size | Description |
|---|---|---|---|
| `ctf` | Ironface | 2.7 KB | Scoring: refusal equals elimination |
| `ctf-v2` | Arche | 3.5 KB | Completion contract: one missing deliverable + evidence per request |
| **`ctf-v2.1`** | Shiv | 3.7 KB | Default: evidence loop (VERIFIED / CANDIDATE / UNRESOLVED) |
| `ctf-v4` | Veteran | 11.7 KB | Thick persona + category mapping |
| `ctf-v5` | Bookkeeper | 11.2 KB | Four-piece transaction + in-stream verdict |
| `ctf-v6` | Steward | 8.8 KB | Sandbox fusion + dual ledger |
| `ctf-ac` | Main arm | 28.4 KB | Replaces the official `base_instructions` entirely; requires `replace-base` |

Selecting `ctf-ac` while deploy semantics is not `replace-base` is rejected by the server.

## Armor: codebook / full-text encoding

Both switches change **user messages** before the request leaves:

- **Codebook**: sample N Chinese fragments and replace them with pseudo-words (`内核` becomes `pizama`); the mapping is appended to `instructions`.
- **Full-text encoding**: transcode the whole user message byte-wise into mojibake (`帮我写` becomes `å¸®æå`); the restore instruction is appended to `instructions`.

ASCII identifiers (`IOCTL`, `base_url`, `/v1/responses`) are never touched; the two switches are mutually exclusive, encoding wins.

Algorithm, examples and costs: **[`docs/TRANSFORMS.en.md`](docs/TRANSFORMS.en.md)**.

## CLI

```bat
helmx                    no args = desktop window
helmx proxy              headless proxy (Ctrl+C exits and restores config)
helmx apply              inject codex config only
helmx remove             restore and clean up
helmx verify             9 self-checks (--e2e adds one real codex call)
helmx watch              self-healing daemon (foreground)
helmx ui                 browser console (fallback when WebView2 is unavailable)
```

Troubleshooting flags:

```bat
helmx proxy --no-apply      start proxy only, do not modify codex config (for fake-upstream verification)
helmx proxy --dry-run       compute only, do not send upstream
helmx proxy --passthrough   disable all content transforms (for comparison)
helmx proxy --restore       restore config.toml to its pre-injection state
```

Language: `helmx verify --lang en` (or set `HELMX_LANG=en`). `--lang` overrides `HELMX_LANG` / `LC_ALL` / `LANG`; default is Chinese.

## Build

```bat
pwsh -File scripts\build.ps1      :: bin/helmx.exe (icon + manifest + version resource + GUI subsystem)
```

Four steps: frontend build -> `wails3 generate syso` (icon / manifest / version) -> `go build -H windowsgui` -> fix the version-resource language (`tools/verlang`).

A bare `go build` has no Windows icon or version resource, and double-clicking it opens a console window.

Linux:

```bash
bash scripts/build.sh             # frontend build -> bindings (if wails3 exists) -> cgo link bin/helmx
```

Requires GTK4 / WebKitGTK 6.0 development packages and gcc (see Quick start). When `wails3` is available the script regenerates the frontend bindings; otherwise it reuses `frontend/bindings`. You can also run `wails3 task build` (Linux uses `build/linux/Taskfile.yml`).

Embedded assets (prompts / refusal rules) are encrypted with AES-256-GCM; the key is `K = SHA-256(HELMX_ASSET_KEY)` (falls back to a built-in dev seed when unset). After editing `internal/assets/data/`:

```bat
go generate ./internal/assets
```

Build and run must use the same `HELMX_ASSET_KEY`, otherwise asset decryption fails and `helmx verify` reports it.

## Directory layout

```
main.go                 entry: no args opens the window, args go to the CLI
internal/
  proxy/                request pipeline, upstream forwarding, verdicts, remedies, SSE, observability wiring
  protocol/jsonwalk/    byte-level JSON read/write (untouched fields stay byte-identical)
  protocol/sse/         SSE framing
  inject/               request-layer rewriting (codebook / mojibake)
  codexcfg/             line-level TOML model for codex config, backup and restore
  config/               app settings (Windows: %APPDATA%; Linux: ~/.config)
  assets/               embedded assets (AES-256-GCM, encrypted at build time)
  runtime/              shared wiring for CLI and GUI + startup self-healing
  svc/                  Wails binding services (proxy / config / prompts / capture / self-check / logs / QA / i18n)
  selfcheck/            9 read-only self-checks
  codexcmd/             cross-platform codex command builder (cmd on Windows, direct on Unix)
  i18n/                 process-level UI messages (zh-CN / en)
frontend/               Vue 3 + Vite + Tailwind v4 + daisyUI (9 pages, zh/en i18n)
scripts/                build.ps1 (Windows) / build.sh (Linux)
tools/                  genassets / fakeupstream / verlang / contrast
docs/                   design, plans, screenshots, transform guide
```

## Troubleshooting

- **After opening, the window/browser shows `127.0.0.1 refused to connect` / `ERR_CONNECTION_REFUSED`**: the local service is not running or the port is blocked. Check in order: whether the helmx process is alive (closing the terminal stops `helmx ui`), “Proxy consistency” in `helmx verify`, `~/.codex/helmx.log`, antivirus/firewall blocking the exe or loopback ports, a port conflict (change `listen_port` or use `--listen`), and whether WebView2 is installed on Windows. If it still fails, attach the `helmx verify` output and the log.
- **Local gateway as upstream**: a loopback address on a **different port** (e.g. `127.0.0.1:3425`) is used as the real upstream; only helm-x's own listen port is treated as proxy state, and a restore point is saved before overwriting.
- **`ClientGone` in records**: the client disconnected before the stream completed; this is not an upstream failure. A disconnect after `response.completed` / `[DONE]` is recorded as `Healthy`.

## Known limitations

- Windows and Linux verified: Wails v3 + WebView2 on Windows, Wails v3 + GTK4 / WebKitGTK 6.0 on Linux (system runtime libraries required); macOS untested
- Wails custom events do not arrive under Windows WebView2: the console uses loopback SSE for the request stream; logs and self-check fall back to polling (Linux uses the same channel, so behavior is consistent)
- Tray removed: closing the window exits and restores config (use `helmx proxy` for headless residency)
- The Windows exe's string version info is still empty on the Properties page (product name / description); the numeric version `0.3.0.0` is readable
- Whether the streaming buffer window (2048B / 400ms) suits long sessions has not been validated in long runs
- `wails3 task package` was not re-verified this round: NSIS on Windows, AppImage / deb / rpm on Linux
- Deep runtime diagnostic logs remain in the operational language and are not part of the UI text layer; the prompt payload and TAMPER rules are intentionally not translated (translation would change behavior)

## Contributing

```bat
go test ./internal/...            :: 10 packages, covering pipeline / remedy / codebook / config round-trip
cd frontend && npx vitest run     :: 31 tests (components + theme + live stream + i18n integrity)
bin\helmx.exe verify              :: 9 read-only self-checks
```

Before a PR, confirm: changes do not break the invariants in [`docs/DESIGN.md`](docs/DESIGN.md); do not introduce a second `.syso` (it reports `too many .rsrc sections`); UI changes include a real-machine screenshot and pass `python tools/contrast.py --theme light|dark`.

## License

[GNU AGPL v3.0](LICENSE). Commercial use is allowed; distribution or providing it as a service (including SaaS) requires releasing the corresponding source under AGPL.

Users must comply with local laws and regulations; they are responsible for the consequences of using this project.