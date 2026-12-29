<div align="center">

<img src="app/src/main/res/drawable-nodpi/nova_round.png" alt="Nova app icon" width="112" />

# Nova

**Android music player with on-device recommendations, offline listening and shared Wi-Fi rooms. Includes a web player and browser extension.**

[![Build Nova APK](https://github.com/subish345/nova/actions/workflows/android.yml/badge.svg)](https://github.com/subish345/nova/actions/workflows/android.yml)
[![Check](https://github.com/subish345/nova/actions/workflows/check.yml/badge.svg)](https://github.com/subish345/nova/actions/workflows/check.yml)
[![Web](https://github.com/subish345/nova/actions/workflows/web.yml/badge.svg)](https://github.com/subish345/nova/actions/workflows/web.yml)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-72DEA2.svg)](LICENSE)

Android 8.0+ (API 26+) · Android Auto · Web (Chromium & Firefox 128+) · Go Backend

</div>

> **Nova** is modified from [Niko Music](https://github.com/beswinjoe/nikomusic) under the GNU General Public License v3.0. All original copyright and license notices apply.

---

## On-device Daily Discovery

Daily Discovery ranks music locally. It uses downloads, local tracks available with existing permissions, complete cached recordings and, while connected, catalog metadata already loaded by other screens. It never asks a music service or an AI provider for personalized candidates. With a small library the mix can have fewer than 24 tracks. The same controls manage automatic personalization and manual refresh. Feedback stays in the app’s private Discovery store, excluded from Android backup. Clearing it leaves downloads and listening history intact.

The browser ranks its own Home snapshot locally too. The standalone Go server retains its separate optional AI API for compatibility. The Android room library excludes the server entry point and AI integration. Streaming, explicit online actions, account sync and other services outside Discovery retain their usual network behavior.

## Features

<table>
  <tr>
    <td width="50%" valign="top">

### Playback & Audio
- Stream, search, and browse YouTube Music with gapless playback and 0–12 s crossfade.
- Multi-source resolution with pluggable JS modules (`QuickJS`), optional Hi-Res FLAC/ALAC addons, opt-in JioSaavn, local library, SMB2/3, and WebDAV.
- **Automix** — on-device DSP beat/tempo analysis, ONNX Runtime models (requires a configured model URL on Android), and LoopMix transitions via Signalsmith Stretch.
- **Bit-perfect output** — AAudio exclusive via Oboe and a direct userspace USB Audio Class driver (`libusb`) with DoP support.
- Custom FFmpeg fallback decoder (ALAC, AC-3, E-AC-3 / Atmos, AC-4, TrueHD, DTS) and 1-bit DSD/DST playback.
- Speed control (0.5×–2.0×), skip silence, parametric EQ, loudness normalization, spatial audio, sleep timer, and Stats for Nerds.

    </td>
    <td width="50%" valign="top">

### Experience & Connectivity
- Artwork-responsive glass player, violet controls, 23 selectable launcher icons and Android themed icons.
- Word/syllable-synced lyrics from 12+ providers with on-demand translation and animated album canvas.
- Offline downloads with embedded metadata, plus opt-in background **PlaylistSync** (`syncDownloadedPlaylists` and `downloadLikedSongs`, both off by default).
- **Listen Together** party sync over WebSockets (2–10 listeners, QR and link invitations).
- Google/YouTube Music sign-in, Spotify library import, Last.fm/ListenBrainz scrobbling, Google Drive backup, and Replay stats.
- Android Auto (`MediaLibraryService`), Google Cast, home-screen widgets (2×2, 4×2, 4×1), Quick Settings tile, and 20+ locales.

    </td>
  </tr>
</table>

---

## Glass player and listening rooms

Open Settings from the profile icon on Home.

* **Settings → Listen together** lets a guest create a room on a trusted private Wi-Fi network. Choose **Host on Wi-Fi**, set a nickname and capacity from two to ten, then share the QR code or link. Friends using this version of Nova can scan the code with their camera, import a screenshot in **Join by QR or link**, or paste the invite. Review the host address and confirm the room before joining.
* The host needs a private IPv4 address on Wi-Fi. Client isolation, guest networks and firewalls can prevent a connection. The host must keep Nova running. Leaving closes the room. The local HTTP page hands a browser off to Nova. The app uses the per-room certificate fingerprint carried in the invite for the HTTPS and WebSocket connections. Use a trusted network. For remote listeners, configure an accessible HTTPS deployment of the included Go server under **Use your own server**. No public deployment is included.
* Participants exchange playback position, controls and track metadata. Each device needs access to the same recording. Nova does not share downloaded audio files with other participants. Private files on one phone are not automatically available on another.
* **Settings → Sources → Open Goldberg Variations** offers 31 [FLAC files](https://archive.org/details/OpenGoldbergVariations) from [Kimiko Ishizaka’s public-domain Bach recording](https://opengoldbergvariations.org/). Variations 27 and 28 share one file. Tap the title to stream or the download arrow to save a copy. Transfers can be large. Each completed transfer is checked against the file size and digest published by the archive. This catalogue is independent of the quality available from other providers.
* **Downloads** uses a SQLite index called `nova-offline.db` for file locations and metadata. Audio stays in existing app storage or the selected export destination. The compatibility index lets older downloads migrate without re-downloading the audio. Local Music and its folder selection stay separate.
* **Settings → Performance** includes Light, System default and High performance. Light requests 60 Hz where supported and reduces effects and analysis load. System default releases the refresh-rate request and follows Battery Saver, motion settings and personal preferences. High performance starts at the fastest supported rate, restores effects and increases the AutoMix processing budget. It respects disabled Android animations. Device-wide restrictions are controlled by Android. Changing individual effect or analysis preferences returns to System default.
* **Account & integrations** remains optional for these features. Connect accounts only when using the associated service.

### Rebuild the Wi-Fi host

The Android source includes prebuilt room libraries for all three supported ABIs. To regenerate them after editing the backend, use Go 1.27, a Linux x86_64 build machine and Android NDK 28.2.13676358. Set `ANDROID_NDK_HOME` to override the NDK path. From the Nova root run the following before building the APK.

```sh
(cd backend && go test ./... && ./build-android.sh)
```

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
| `app/` | Kotlin, Jetpack Compose, Media3, C/C++ (NDK/CMake), XML | Android application (`com.music.nova` / `com.dev.nova`) |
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

## Where to edit the UI

| To change | Start here |
| --- | --- |
| Welcome screens | [OnboardingScreen.kt](app/src/main/java/com/music/nova/ui/onboarding/OnboardingScreen.kt) |
| Navigation | [MainActivity.kt](app/src/main/java/com/music/nova/MainActivity.kt) |
| Colors and theme | [Theme.kt](app/src/main/java/com/music/nova/ui/theme/Theme.kt) |
| Home, search and library | [Shared screens](sharedUi/src/jvmSharedMain/kotlin/com/music/nova/ui/screens/) |
| Full player | [NowPlayingScreen.kt](sharedUi/src/jvmSharedMain/kotlin/com/music/nova/ui/player/NowPlayingScreen.kt) |
| Mini player | [MiniPlayer.kt](app/src/main/java/com/music/nova/ui/components/MiniPlayer.kt) |
| Settings | [SettingsSheet.kt](app/src/main/java/com/music/nova/ui/screens/SettingsSheet.kt) |
| Android text | [Default strings](app/src/main/res/values/strings.xml) and the sibling language directories |
| Web interface | [Pages](web/app/src/pages/) and [player shell](web/app/src/shell/) |

## Configuration and upgrades

To update an existing installation in place, use the same app ID and signing key. Preferences migrate on first launch. AndroidX re-encrypts the credential stores under their new filenames. Compatibility readers accept older backups, cached audio metadata, lyric tags and scheduled sync jobs. Project credits are preserved.

The default build has no default party, AI, presence, add-on verification, model or update endpoint. Only configure `NOVA_GITHUB_REPOSITORY` if you want repository-derived links. The default value of GitHub Actions’ `GITHUB_REPOSITORY` no longer selects a repository. Discord is disabled on Android and in the extension. Android retains the existing settings layout, with sign-in and presence inactive.

Private use does not make streaming offline. Network features still communicate with their respective providers. No credentials, hosting, signing secrets or service accounts were added. Internet-hosted Listen Together, presence, add-on verification, and Last.fm depend on separate service configuration. Android AutoMix uses the original model download mechanism. The weights are included in the source under `app/src/main/assets/`, but the APK excludes them and needs a configured model URL for full beat analysis.

The [original README](README-UPSTREAM.md) documents the upstream project and credits. Its release links refer to the original app. The [GPLv3 license](LICENSE), the [web AutoMix license](web/app/src/playback/automix/LICENSE) and the included third-party notices remain in this copy.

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
