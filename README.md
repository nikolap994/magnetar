<div align="center">

<img src="assets/icon.png" width="96" alt="Magnetar logo">

# Magnetar

**A fast, secure, open-source BitTorrent client with a modern interface.**

Windows · macOS · Ubuntu/Debian · Docker · No ads · No telemetry

[![CI](https://github.com/nikolap994/magnetar/actions/workflows/ci.yml/badge.svg)](https://github.com/nikolap994/magnetar/actions/workflows/ci.yml)
[![CodeQL](https://github.com/nikolap994/magnetar/actions/workflows/codeql.yml/badge.svg)](https://github.com/nikolap994/magnetar/actions/workflows/codeql.yml)
[![Release](https://img.shields.io/github/v/release/nikolap994/magnetar?sort=semver)](https://github.com/nikolap994/magnetar/releases/latest)
[![Go Report Card](https://goreportcard.com/badge/github.com/nikolap994/magnetar)](https://goreportcard.com/report/github.com/nikolap994/magnetar)
[![License: MIT](https://img.shields.io/badge/license-MIT-8b5cf6.svg)](LICENSE)

<img src="docs/screenshot-list.png" alt="Magnetar desktop torrent list with categories, progress and live speeds" width="900">

</div>

---

## Features

**A real desktop client**
- Native apps: **Windows setup `.exe`**, **macOS `.dmg`** (Apple silicon and Intel), **Ubuntu/Debian `.deb`**, portable
  builds, and a **Docker image** for servers and NAS devices
- Opens in its own app window with a **tray / menu bar icon** (open, pause/resume all, turtle mode, quit)
- **Click a magnet link in any browser** → Magnetar shows what's inside and asks where to save it
- Opens `.torrent` files from your file manager; optional start at sign-in
- **Updates itself**: one click installs new releases, verified with Magnetar's signing key before anything runs; updates
  can be paused
- **Use it from your phone**: turn on phone access, scan the QR code, and manage downloads on the same Wi-Fi

**Everything you expect from a torrent client**
- Magnet links, `.torrent` files and bare info hashes - paste anywhere, drag & drop, or click in the browser
- **Pick files before downloading**: a folder tree with file type icons, sizes and free disk space before anything
  is written
- **Play while downloading**: built-in player for video and audio (the part you watch comes first), with subtitles;
  quick look for images and text
- **Cast to a TV** on your local network; the TV streams directly from Magnetar, including while the download is in
  progress
- **Share completed files with another computer on your local network** after enabling local network access; links
  are restricted to the private network, expire after 24 hours, and can be revoked
- **Download queue**: a few torrents at a time, the rest start by themselves; force start and queue order
- **RSS auto-download** with filters and a smart episode filter, a **watch folder**, and **create torrents** from your
  own files
- **Import** your torrents from qBittorrent, Transmission or uTorrent; media apps such as Sonarr and Radarr can send
  downloads through an optional compatible API
- **Choose the download folder** per torrent with a built-in folder browser, plus a default folder
- **Categories** with their own folders, **Move files to…** for existing torrents, and automatic moving of completed
  downloads
- **Picks up where it left off**: remove a torrent but keep its files, add it again later and Magnetar checks what is
  already on disk and downloads only what is missing
- **Exact speed limits**: global download/upload limits plus *alternative* (turtle) limits you can toggle
  with one click from the sidebar or tray, or on a **schedule** (e.g. weekdays 9-17)
- Pause, resume, verify, remove (with or without data), bulk actions and right-click menus
- Per-file selection and priorities (skip / normal / high), sequential download for previewing video
- Live speeds, ETA, ratio, peers, trackers and a piece map; seed ratio and seed time limits
- **Statistics**: all-time totals and a 24-hour bandwidth chart
- **Connection status** that tells you when your port is not reachable, and how to fix it
- Native notifications when downloads finish and live speeds in the tray tooltip
- DHT, PEX, local peer discovery, µTP, UPnP/NAT-PMP, web seeds, BitTorrent v2 hybrid torrents

**Built for speed**
- Powered by the battle-tested [`anacrolix/torrent`](https://github.com/anacrolix/torrent) engine
- Saturates fast connections, keeps peers connected under speed limits, verifies existing data at disk speed
- Low memory use (about 70 MiB while downloading), tuned connection limits and parallel piece hashing
- Fully static Go binary (~22 MB); no Go runtime to install

**Secure by default** - see [Security model](#security-model)
- Protocol encryption (MSE/PE) preferred, or **required** with one switch
- **VPN kill switch**: bind all traffic to your VPN connection - transfers **stop** if the VPN drops, and resume when
  it reconnects; SOCKS5 and HTTP proxies
- IP blocklists (P2P/eMule format, `.gz` supported) and anonymous mode
- Interface listens on `127.0.0.1` only, with signed sessions, CSRF and DNS-rebinding protection, a strict CSP and an
  isolated browser profile for the app window

<p align="center">
  <img src="docs/screenshot-detail.png" alt="Torrent details with per-file priorities and progress" width="49%">
  <img src="docs/screenshot-speed.png" alt="Global and alternative speed limits" width="49%">
</p>
<p align="center">
  <img src="docs/screenshot-settings.png" alt="Phone access and TV sharing settings" width="70%">
</p>

## Install

Download from the [latest release](https://github.com/nikolap994/magnetar/releases/latest).

### Windows 10 / 11
1. Run **`magnetar_<version>_windows_amd64_setup.exe`** (`arm64` for ARM PCs). No administrator rights needed -
   Magnetar installs for your account in `%LOCALAPPDATA%\Programs\Magnetar`.
2. Choose **Yes** to register Magnetar for magnet links and `.torrent` files.
3. Start Magnetar from the Start Menu or desktop. It lives in the tray (bottom-right).

> **Windows protects default apps:** Magnetar registers both handlers, but Windows requires you to confirm protected
> defaults in **Settings → Apps → Default apps → Magnetar → Set default**. If `.torrent` files still open with
> qBittorrent, select the `.torrent` file type in Default Apps and choose Magnetar. The file icon changes once Windows
> assigns that type to Magnetar.

Uninstall from **Settings → Apps → Installed apps → Magnetar**. Your downloads and settings are kept.
A portable `.zip` is also available (run `magnetar.exe register` to register the handlers; Windows may ask you to
confirm the defaults in **Settings → Apps → Default apps**).

> Windows SmartScreen may show *"Windows protected your PC"* for new releases. Click **More info → Run anyway**,
> or [verify the download](#verify-your-download) first.

The app window uses the WebView2 Runtime when available. On Windows 11 its title bar follows the system theme and uses
rounded corners and Mica where supported. If WebView2 cannot start, Magnetar falls back to an installed Edge, Chrome or
Chromium app window, then to your default browser.

### macOS 11 or newer (Apple silicon and Intel)
1. Open **`magnetar_<version>_macos_universal.dmg`** and drag **Magnetar** to **Applications**.
2. The first time, right-click Magnetar in Applications and choose **Open** (or allow it in
   **System Settings → Privacy & Security**), because it is not distributed through the App Store.
3. Magnetar lives in the menu bar. To open magnet links with it, run `/Applications/Magnetar.app/Contents/MacOS/magnetar register`
   once, or choose Magnetar when macOS asks.

For the app-window experience install Chrome, Edge or Chromium; otherwise Magnetar opens in your default browser.

### Ubuntu / Debian / Linux Mint / Pop!_OS
```sh
sudo apt install ./magnetar_<version>_amd64.deb
magnetar register     # once: make Magnetar the default for magnet links in your browser
```
Then start **Magnetar** from your applications menu. For the app-window experience install Chromium, Chrome or Edge;
otherwise Magnetar opens in your default browser. The tray icon needs a desktop with StatusNotifier support
(KDE, Cinnamon, XFCE, or GNOME with the *AppIndicator* extension).

### Other Linux (portable)
```sh
tar xzf magnetar_<version>_linux_amd64.tar.gz && cd magnetar_<version>_linux_amd64
./install.sh            # installs to ~/.local/bin and registers magnet/.torrent handling
./install.sh --service  # optional: run headless at login as a systemd user service
```

### Docker (servers and NAS)
```sh
docker run -d --name magnetar --restart unless-stopped --user "$(id -u):$(id -g)" \
  -e MAGNETAR_PASSWORD='choose-a-password' \
  -p 8899:8899 -p 51413:51413 -p 51413:51413/udp \
  -v ./magnetar-config:/config -v /path/to/downloads:/downloads \
  ghcr.io/nikolap994/magnetar:latest
```
Then open `http://<server>:8899`. A ready-made [`compose.yaml`](packaging/docker/compose.yaml) is included. To play
downloads on TVs from the container, run it with `--network host` so TVs can discover it. Settings can
also come from the environment: `MAGNETAR_PASSWORD` (first start only), `MAGNETAR_WEB_PORT`, `MAGNETAR_PEER_PORT`,
`MAGNETAR_DOWNLOAD_DIR` and `MAGNETAR_ALLOWED_HOSTS` (host names when running behind a reverse proxy). Update by pulling
the new image.

### From source
Requires Go 1.26+.
```sh
git clone https://github.com/nikolap994/magnetar.git
cd magnetar
make build      # → bin/magnetar for this machine
make release    # → dist/: Windows setup + zip, .deb, .tar.gz for amd64 and arm64, SHA256SUMS
```

### Verify your download
Every release is built in GitHub Actions from a tagged commit, signed with [Sigstore](https://www.sigstore.dev/) and
carries a [build-provenance attestation](https://docs.github.com/actions/security-guides/using-artifact-attestations),
so you can prove a file was built from this repository. Use whichever check you prefer:

```sh
# Build provenance (needs the GitHub CLI)
gh attestation verify magnetar_<version>_windows_amd64_setup.exe --repo nikolap994/magnetar

# Sigstore signature of the checksum list (needs cosign)
cosign verify-blob SHA256SUMS --bundle SHA256SUMS.sigstore.json \
  --certificate-identity-regexp '^https://github.com/nikolap994/magnetar/\.github/workflows/release\.yml@refs/tags/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com

# Your file against the checksums
sha256sum --ignore-missing -c SHA256SUMS                       # Linux
Get-FileHash .\magnetar_<version>_windows_amd64_setup.exe        # Windows: compare with SHA256SUMS
```

## Usage

```text
magnetar [flags] [magnet-link | file.torrent ...]

  magnetar passwd       set or change the web UI password
  magnetar register     open magnet links and .torrent files with Magnetar
  magnetar unregister   remove those file associations

Flags:
  --dir <path>    config/data directory (default: OS user config dir)
  --port <n>      override web UI port (default 8899)
  --no-browser    do not open the browser on start
  --headless      server/NAS mode: no window, no tray icon
  --verbose       debug logging
  --version       print version
```

Magnetar's interface is a local web app shown in its own window. On launch it signs that window in with a **one-time
link**, so no password is needed on your own computer. To use it from another device (e.g. on a home server), set a password first and then change the listen address
in **Settings → Web interface**.

### Updates

Magnetar checks GitHub Releases once a day. The main toolbar always has **Check updates**; when an update is available,
it becomes **Update** and installs directly when clicked. Before anything is installed, the list of checksums must carry
a valid signature from Magnetar's release key (compiled into the app) and the downloaded file must match it, so a
tampered download or a compromised mirror can never install foreign code. Transfers resume after the restart. Turn
automatic checks off in **Settings → About**. (Versions before 0.2.0 must be updated manually once.)

### Keyboard shortcuts

| Key | Action |
| --- | --- |
| <kbd>N</kbd> | Add torrent |
| <kbd>/</kbd> | Search |
| <kbd>↑</kbd> <kbd>↓</kbd> | Move between torrents |
| <kbd>Space</kbd> | Pause / resume |
| <kbd>Delete</kbd> | Remove |
| <kbd>Ctrl</kbd>+<kbd>A</kbd> | Select all |
| <kbd>Esc</kbd> | Clear selection / close panel |
| <kbd>Ctrl</kbd>+<kbd>V</kbd> | Paste a magnet link anywhere |

Click the **speed card** in the sidebar to change limits, or the **turtle** switch to toggle alternative limits.

### Where things are stored

| | Linux | Windows |
| --- | --- | --- |
| Settings & keys | `~/.config/magnetar/` | `%AppData%\magnetar\` |
| Session, logs, piece database | `~/.local/share/magnetar/` | `%AppData%\magnetar\` |
| Downloads (default) | `~/Downloads/Magnetar` | `%UserProfile%\Downloads\Magnetar` |

## Security model

Magnetar is designed so that running it does not widen your attack surface.

| Threat | Mitigation |
| --- | --- |
| Other websites driving the UI (CSRF) | `SameSite=Strict` cookies, mandatory custom request header, `Origin` checks |
| DNS rebinding | `Host` header allow-list (loopback by default) |
| XSS via malicious torrent names | UI renders all torrent data with `textContent`; strict CSP with no inline scripts or styles; no third-party JS |
| Clickjacking | `frame-ancestors 'none'`, `X-Frame-Options: DENY` |
| Remote access without auth | UI binds to `127.0.0.1`; Magnetar refuses to listen on a network address without a password |
| Password brute force | Argon2id hashing, rate-limited logins |
| Path traversal in torrents | File paths are confined to the download folder; symlinks out of it are rejected; "delete data" never leaves the save path or removes files shared with another torrent |
| Metadata leaks | Magnet `xs`/`as` sources (arbitrary HTTP fetches) are ignored; optional anonymous mode hides client identity |
| VPN drops | Binding to the VPN connection makes sockets fail rather than fall back to another interface |
| Browser extensions reading the UI | The app window uses an isolated WebView2 profile or a Chromium profile with extensions disabled |
| Tampered downloads of Magnetar | Reproducible builds, Sigstore signatures and build-provenance attestations |
| Malicious updates | Updates install only if `SHA256SUMS` carries a valid Ed25519 signature from the release key and the file's hash matches; HTTPS from GitHub hosts only |
| Secrets on disk | Settings, keys and session files are written atomically with `0600` permissions |

Found a vulnerability? Please follow [SECURITY.md](SECURITY.md).

## Architecture

```text
cmd/magnetar          entry point, single-instance handoff, magnet/.torrent registration
cmd/magnetar-setup    Windows installer/uninstaller (embeds magnetar.exe, no admin rights)
internal/engine       torrent lifecycle, resume/verify, persistence, speed limits, sequential mode
internal/server       hardened HTTP API, folder browser, Server-Sent Events for live updates
internal/desktop      app window, tray icon, autostart
internal/update       signed self-updater (GitHub Releases)
internal/fsutil       validation of user- and torrent-supplied paths
internal/auth         signed sessions, one-time launch tokens, Argon2id
internal/config       validated settings, atomic writes
web/static            dependency-free UI (HTML/CSS/JS), embedded in the binary
packaging/linux       .deb builder, desktop entry, AppStream metadata, icons
```

The UI talks to a small JSON API (`/api/torrents`, `/api/actions`, `/api/settings`, `/api/events`), so scripts and
other front-ends can drive Magnetar too.

## Contributing

Contributions are welcome! Read [CONTRIBUTING.md](CONTRIBUTING.md) to get started. Please only use Magnetar to share
content you have the right to share.

## License

[MIT](LICENSE) © Nikola Pavlović and contributors.
Magnetar builds on [anacrolix/torrent](https://github.com/anacrolix/torrent) (MPL-2.0).
