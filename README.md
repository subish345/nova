<div align="center">

<img src="app/src/main/res/mipmap-xxxhdpi/ic_launcher.webp" alt="Nova app icon" width="112" />

# Nova

**A violet, ash, near-black, and green Android music player — with KMP shared core, native audio DSP, a Go Listen Together server, and a web player + browser extension.**

[![Build Nova APK](https://github.com/subish345/nova/actions/workflows/android.yml/badge.svg)](https://github.com/subish345/nova/actions/workflows/android.yml)
[![Check](https://github.com/subish345/nova/actions/workflows/check.yml/badge.svg)](https://github.com/subish345/nova/actions/workflows/check.yml)
[![Web](https://github.com/subish345/nova/actions/workflows/web.yml/badge.svg)](https://github.com/subish345/nova/actions/workflows/web.yml)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-72DEA2.svg)](LICENSE)

Android 8.0+ (API 26+) · Android Auto · Web (Chromium & Firefox 128+) · Go Backend

</div>

> **Nova** is modified from [Niko Music](https://github.com/beswinjoe/nikomusic) under the GNU General Public License v3.0. All original copyright and license notices apply.

---

## Features

<table>
  <tr>
    <td width="50%" valign="top">

### Playback & Audio
- Stream, search, and browse YouTube Music with gapless playback and 0–12 s crossfade.
- Multi-source resolution with pluggable JS modules (`QuickJS`), optional Hi-Res FLAC/ALAC addons, opt-in JioSaavn, local library, SMB2/3, and WebDAV.
- **Automix** — on-device DSP beat/tempo analysis, ONNX Runtime models (downloaded on first use), and LoopMix transitions via Signalsmith Stretch.
- **Bit-perfect output** — AAudio exclusive via Oboe and a direct userspace USB Audio Class driver (`libusb`) with DoP support.
- Custom FFmpeg fallback decoder (ALAC, AC-3, E-AC-3 / Atmos, AC-4, TrueHD, DTS) and 1-bit DSD/DST playback.
- Speed control (0.5×–2.0×), skip silence, parametric EQ, loudness normalization, spatial audio, sleep timer, and Stats for Nerds.

    </td>
    <td width="50%" valign="top">

### Experience & Connectivity
- Custom **Nova** Material 3 theme (violet `#C6A4FF`, ash `#302D35`, near-black `#0D0C10`, green `#1DB954`) + frosted-glass Haze UI (with scrim fallback below Android 12).
- Word/syllable-synced lyrics from 12+ providers with on-demand translation and animated album canvas.
- Offline downloads with embedded metadata, plus opt-in background **PlaylistSync** (`syncDownloadedPlaylists` and `downloadLikedSongs`, both off by default).
- **Listen Together** party sync over WebSockets (up to 5 devices, NTP-style clock offset).
- Google/YouTube Music sign-in, Spotify library import, Discord Rich Presence, Last.fm/ListenBrainz scrobbling, Google Drive backup, and Replay stats.
- Android Auto (`MediaLibraryService`), Google Cast, home-screen widgets (2×2, 4×2, 4×1), Quick Settings tile, and 20+ locales.

    </td>
  </tr>
</table>

---

## Supported Platforms

| Component | Supported Platforms / Versions |
| --- | --- |
| **Android App** (`app/`) | Android **8.0+ (API 26+)**, `targetSdk = 36`, `compileSdk = 37` · ABIs: `arm64-v8a`, `armeabi-v7a`, `x86_64`, and universal APK |
| **Android Auto** | Supported via Media3 `MediaLibraryService` |
| **Web Player** (`web/app/`) | Modern desktop and mobile browsers |
| **Browser Extension** (`web/extension/`) | Chromium (Chrome, Edge, Brave) & **Firefox 128+** (Manifest V3) |
| **Listen Together Server** (`backend/`) | Any OS supported by **Go 1.27+** (Linux / Ubuntu 24.04 systemd + Caddy, or Render) |

> There is currently no native iOS, macOS, Windows, Linux desktop, Wear OS, or Android TV app module in this repository.

---

## Architecture & Languages

| Directory | Stack | Role |
| --- | --- | --- |
| `app/` | Kotlin, Jetpack Compose, Media3, C/C++ (NDK/CMake), XML | Android application (`com.music.nova.player` / `.dev`) |
| `shared/` | Kotlin Multiplatform (Android + JVM) | Shared models, InnerTube client, lyrics providers, Daily Discovery, recommendation & sync logic |
| `sharedUi/` | Compose Multiplatform (Android + JVM) | Shared UI components and localized resources |
| `native/` & `app/src/main/cpp/` | C / C++17 | DSP audio analyzer, mel/STFT front-ends, LoopMix, DSD/DST, Oboe exclusive & `libusb` USB DAC drivers |
| `backend/` | Go 1.27 (`gorilla/websocket`) | Stateless in-memory Listen Together HTTP/WebSocket server, live presence, optional AI recommendations |
| `web/` | TypeScript, React 19, Vite, Tailwind v4, WXT | Web player (`web/app`), MV3 extension (`web/extension`), bridge contract (`web/shared`) |

---

## Getting Started

### Android App
Prerequisites: **JDK 17**, **Android SDK** (`compileSdk = 37`, `targetSdk = 36`, `minSdk = 26`), **NDK 27**, and **CMake 3.22.1**.

```bash
# Optional: copy and configure custom endpoints/API keys (empty defaults build cleanly)
cp local.properties.example local.properties

# Run unit tests (shared KMP + Android app)
./gradlew :shared:jvmTest :sharedUi:jvmTest :app:testProdDebugUnitTest

# Build APKs (per-ABI + universal under app/build/outputs/apk/prod/debug/)
./gradlew :app:assembleProdDebug
```

> **Note on API 37:** If your SDK installs `platforms/android-37.0` without `platforms/android-37` (which AGP `8.10.1` looks for), create a symlink:
> ```bash
> ln -s "$ANDROID_HOME/platforms/android-37.0" "$ANDROID_HOME/platforms/android-37"
> ```
> **Xiaomi/MIUI devices:** Enable both **USB debugging** and **Install via USB** in Developer options before installing via `adb`.

### Listen Together Backend (`backend/`)
Prerequisites: **Go 1.27+**. See [`backend/README.md`](backend/README.md) for protocol and deployment details.

```bash
cd backend
go build ./...
go vet ./...
go test -race ./...
go run .
```

### Web Player & Extension (`web/`)
Prerequisites: **Node.js 22+** and `corepack` (`pnpm`). See [`web/README.md`](web/README.md) and [`web/app/.env.example`](web/app/.env.example).

```bash
corepack pnpm --dir web install --frozen-lockfile
corepack pnpm --dir web -r typecheck
corepack pnpm --dir web -r test
VITE_PARTY_SERVER_URL=https://party.example.com corepack pnpm --dir web/app build
corepack pnpm --dir web/extension build
```

### Native USB Stream Host Tests
```bash
g++ -std=c++17 -Iapp/src/main/cpp/bitperfect \
  app/src/main/cpp/bitperfect/tests/usb_stream_test.cpp \
  -o /tmp/usb_stream_test && /tmp/usb_stream_test
```

---

## GitHub Actions

All CI workflows live under [`.github/workflows/`](.github/workflows/):

| Workflow | Trigger | What it does |
| --- | --- | --- |
| [`android.yml`](.github/workflows/android.yml) | Push (`main`, `v*` tags), PR, manual | Runs `:app:testProdDebugUnitTest`, builds `:app:assembleProdDebug`, and uploads the **`Nova-debug`** universal APK artifact (14-day retention) |
| [`check.yml`](.github/workflows/check.yml) | Push (`main`), PR, manual | Runs `:shared:jvmTest` & `:sharedUi:jvmTest`, Go backend (`build`, `vet`, `test -race`), and native C++17 USB host tests |
| [`web.yml`](.github/workflows/web.yml) | Changes under `web/**`, manual | Runs `pnpm typecheck`, `pnpm test`, and builds the web app + Chrome/Firefox MV3 extensions |
| [`deploy-backend.yml`](.github/workflows/deploy-backend.yml) | Manual (`workflow_dispatch`) | Tests and deploys the Go backend to Oracle Cloud once `ORACLE_HOST`, `ORACLE_DEPLOY_KEY`, and `ORACLE_KNOWN_HOSTS` secrets are configured |

To grab a built APK without compiling locally, open the **Actions** tab → **Build Nova APK** → latest run → **Artifacts** → **`Nova-debug`**.

### Optional Repository Secrets & Variables
- **Secrets:** `LASTFM_API_KEY`, `LASTFM_SECRET` (optional Last.fm integration), `ORACLE_HOST`, `ORACLE_DEPLOY_KEY`, `ORACLE_KNOWN_HOSTS` (optional backend deploy).
- **Variables:** `LISTEN_TOGETHER_SERVER`, `ADDON_AUTH_SERVER`, `AUTOMIX_MODELS_BASE_URL`, `PRESENCE_ENDPOINT`, `JAM_INVITE_ORIGIN`.

---

## Documentation
- [`ADDITIONAL.md`](ADDITIONAL.md) — Index of docs and config examples
- [`backend/README.md`](backend/README.md) — Listen Together sync protocol & deployment
- [`web/README.md`](web/README.md) — Web player & extension guide
- [`docs/LYRICS_TRANSLATION.md`](docs/LYRICS_TRANSLATION.md) — Lyrics translation pipeline
- [`CONTRIBUTING.md`](CONTRIBUTING.md) · [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md)

---

## Disclaimer & License

Nova is an independent third-party audio player and is **not** affiliated with, endorsed by, or connected to Google, YouTube Music, Spotify, Discord, or any third-party service. It does not host or redistribute copyrighted media; users are responsible for complying with applicable laws and platform terms.

Licensed under the **GNU General Public License v3.0 (GPLv3)**. See [`LICENSE`](LICENSE) for details. Upstream Niko Music credit: [@beswinjoe](MAINTAINERS.md).
