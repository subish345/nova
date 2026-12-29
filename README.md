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

[Install](#install-nova) · [Discovery](#on-device-daily-discovery) · [Listening rooms](#listen-together) · [Downloads](#lossless-audio-and-downloads) · [Build](#getting-started) · [CI](#github-actions) · [Troubleshooting](#troubleshooting)

## Install Nova

1. Open [Build Nova APK](https://github.com/subish345/nova/actions/workflows/android.yml) and select a successful run for the revision you want. Sign in to GitHub to download workflow artifacts.
2. Download **Nova-debug** under **Artifacts**, unzip it and open the universal APK on Android 8.0 or later. Only install builds from a source you trust. The artifact expires after 14 days.
3. Enter a display name. You can skip account setup. Tap the profile icon on Home to open Settings.

The CI artifact is a debug build. Android requires the same package and signing certificate for an in-place upgrade. A CI runner may use a different debug certificate from your local build. To preserve data, use the original signing key or install the separate development variant alongside the existing app.

### First steps

| Goal | Where to go |
| --- | --- |
| Browse music | Home → Search → Explore → Library → Radio is the tab order. Home shows featured releases, moods and Daily Discovery. |
| Open the player | Tap the mini player. The glass background follows the cover art. Use the controls below the timeline for lyrics, output and the queue. |
| Change the launcher icon | Settings → Miscellaneous → App icon. Choose Default to restore the round N. Android themed icons depend on launcher support. |
| Play your files | Settings → Local Music. Select your music folder and grant audio access when prompted. |
| Listen without signing in | Play a local file, open the lossless library or host a Wi-Fi room. |

## On-device Daily Discovery

Daily Discovery ranks music locally. It uses downloads, local tracks available with existing permissions, complete cached recordings and, while connected, catalog metadata already loaded by other screens. It never asks a music service or an AI provider for personalized candidates. With a small library the mix can have fewer than 24 tracks. The same controls manage automatic personalization and manual refresh. Feedback stays in the app’s private Discovery store, excluded from Android backup. Clearing it leaves downloads and listening history intact.

The browser ranks its own Home snapshot locally too. The standalone Go server retains its separate optional AI API for compatibility. The Android room library excludes the server entry point and AI integration. Streaming, explicit online actions, account sync and other services outside Discovery retain their usual network behavior.

### Personalization and privacy

- **Turn on AI Discovery** enables automatic on-device mixes. **Use local taste mix** requests a mix for the current session. Neither option requires a remote AI service.
- The planner uses recent listens, skips, liked tracks, artists and available audio analysis. A mix contains up to 24 tracks. You can refresh manually three times a day, with at least 60 seconds between refreshes.
- **More like this**, **Less like this** and **Not interested** adjust the local ranking. The saved mix and feedback survive an app restart in `daily_discovery_state.json`. The refresh limit follows the local day.
- Open the lock on the Discovery card and choose **Clear AI taste feedback & cache** to reset the mix, feedback and refresh history. This leaves downloaded music and general listening history intact.
- The browser uses its own local data. Streaming a selection, refreshing the main online Home feed, fetching lyrics and using connected services can still generate network traffic.

### Account and integrations

| Service | When to connect |
| --- | --- |
| Google / YouTube Music | Use account-backed music library, playlists and history. |
| Spotify | Import playlists. Playback availability depends on Nova’s music sources. |
| ListenBrainz / Last.fm | Opt in to sending listening events to the selected service. Last.fm also needs app credentials. |
| Google Drive | Use optional backup and sync with a connected Google account. |
| Discord | Disabled in the Android app and browser extension. The Android settings entry remains visible. |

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

## Listen Together

1. Connect the participants to the same trusted Wi-Fi network. The host phone needs a private IPv4 address.
2. Open **Settings → Listen together → Host on Wi-Fi**, set a nickname and capacity of 2–10, then create a room.
3. Share the QR code or invite link. Guests can scan it with their phone camera or open **Join by QR or link** to paste a link or import a QR screenshot. Review the host and confirm the preview.
4. The host can change capacity, remove listeners and restrict shared controls. Keep Nova running on the host. Leaving as host closes the local room and ends its invitation.

The local HTTP page hands the invite to Nova. The invite contains the fingerprint of a temporary certificate for the HTTPS and WebSocket connections. Share it only with intended listeners. Participants exchange display names, playback position, queue metadata and commands. Each listener needs their own access to the recording. A file stored only on the host is not transferred to guests.

For different networks, deploy the [Go server](backend/README.md) at a reachable HTTPS address with WebSocket support. Choose **Use your own server** and share the resulting invite. There is no default public server.

## Lossless audio and downloads

**Settings → Sources → Open Goldberg Variations** offers 31 [FLAC files](https://archive.org/details/OpenGoldbergVariations) from [Kimiko Ishizaka’s public-domain Bach recording](https://opengoldbergvariations.org/). Variations 27 and 28 share a file. Tap the title to stream, or the arrow to save it. Nova verifies the downloaded file against the archive’s size and digest before publishing it.

- Find saved tracks in **Downloads**. The SQLite database `nova-offline.db` indexes metadata and file locations. The audio stays in app storage or your selected export destination. A compatibility index supports older downloads.
- **Local Music** scans the files you already own. Cached streams can be evicted. Save a download when you need reliable offline access.
- Other providers have their own quality limits. A lossless file can still be resampled by Android, Bluetooth or the audio device. Check **Stats for Nerds** for the current stream and decoder.

## Performance modes

Open **Settings → Performance**. Choosing another profile keeps your individual preferences available when you return to System default.

| Mode | Display | Effects and AutoMix |
| --- | --- | --- |
| Light | Requests the supported rate closest to 60 Hz | Reduces motion and blur, simplifies glass and uses efficient analysis. |
| System default | Leaves refresh rate to Android | Follows Battery Saver and disabled animations, otherwise uses saved preferences. |
| High performance | Initially requests the highest supported rate. You can select a lower rate. | Enables full effects and a higher AutoMix processing budget. Disabled system animations remain respected. |

Thermal and power limits still apply. The display and battery shortcuts open Android settings for manual adjustments. Changing individual motion, blur, glass-performance or analysis preferences returns the profile to System default.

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

Clone the repository and run the following sections from its root unless indicated otherwise.

```sh
git clone https://github.com/subish345/nova.git
cd nova
```

### Android App
Prerequisites: **JDK 17**, **Android SDK** (`compileSdk = 37`, `targetSdk = 36`, `minSdk = 26`), **NDK 27**, and **CMake 3.22.1**.

```bash
# Optional: copy and configure custom endpoints/API keys (empty defaults build cleanly)
test -f local.properties || cp local.properties.example local.properties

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

### Android variants and installation

The Gradle 8.14.3 wrapper is included. Set `ANDROID_HOME` or provide `sdk.dir` in `local.properties`. The first build downloads Gradle dependencies and native libraries. Windows users can run `gradlew.bat` in place of `./gradlew`.

| Gradle task | Android package | Purpose |
| --- | --- | --- |
| `:app:assembleProdDebug` | `com.music.nova` | Universal and per-ABI debug APKs. |
| `:app:assembleDevDebug` | `com.dev.nova` | Side-by-side testing with separate app data. |
| `:app:assembleProdRelease` | `com.music.nova` | Optimized release build. Provide [signing properties](keystore.properties.example) and a matching keystore for a signed artifact. |

```sh
adb devices
# Substitute a serial from the list if several devices are attached.
adb -s emulator-5554 install -r app/build/outputs/apk/prod/debug/app-prod-universal-debug.apk
```

The default app version is 1.10 (code 42). The optional `-PandroidReleaseRun=N` sets the version to `1.10.N` and adds N to the code. Keep signing keys, passwords and machine-local configuration outside Git.

### Native decoder

The APK includes prebuilt FFmpeg JNI libraries. To rebuild the x86_64 fallback decoder after native changes, install Git, GNU Make, a host C compiler, NASM and the Android NDK. The [build script](native/ffmpeg/build.sh) pins the librempeg revision and enables the x86 assembly routines needed by the emulator.

```sh
ANDROID_NDK="$ANDROID_HOME/ndk/27.0.12077973" ABIS=x86_64 bash native/ffmpeg/build.sh
./gradlew :app:assembleProdDebug
```

Omit `ABIS` to rebuild all supported architectures. See [Rebuild the Wi-Fi host](#rebuild-the-wi-fi-host) for the separate Go library.

### Rebuild the Wi-Fi host

The Android source includes prebuilt room libraries for all three supported ABIs. To regenerate them after editing the backend, use Go 1.27, a Linux x86_64 build machine and Android NDK 28.2.13676358. Set `ANDROID_NDK_HOME` to override the NDK path. From the Nova root run the following before building the APK.

```sh
(cd backend && go test ./... && ./build-android.sh)
```

### Listen Together Backend (`backend/`)
Prerequisites: **Go 1.27+**. See [`backend/README.md`](backend/README.md) for protocol and deployment details.

```bash
(cd backend && go build ./... && go vet ./... && go test -race ./...)
(cd backend && PORT=8000 go run .)
```

Check `http://localhost:8000/healthz` from the host. The local test server uses HTTP. Use an HTTPS origin for remote Android invites. The standalone server is optional for local Wi-Fi hosting.

### Web Player & Extension (`web/`)
Prerequisites: **Node.js 22+** and `corepack` (`pnpm`). See [`web/README.md`](web/README.md) and [`web/app/.env.example`](web/app/.env.example).

```bash
corepack pnpm --dir web install --frozen-lockfile
corepack pnpm --dir web typecheck
corepack pnpm --dir web test
VITE_PARTY_SERVER_URL=https://party.example.com corepack pnpm --dir web build
```

The example URL is a build placeholder. Supply your real HTTPS endpoint for a working remote room. Run `corepack pnpm --dir web/app dev` to start the site locally. Load `web/extension/.output/chrome-mv3` as an unpacked Chromium extension, or select `web/extension/.output/firefox-mv3/manifest.json` in Firefox’s temporary add-on loader. See the [web setup guide](web/README.md) for origins, extension IDs and packaging.

### Native USB Stream Host Tests
```bash
g++ -std=c++17 -Iapp/src/main/cpp/bitperfect \
  app/src/main/cpp/bitperfect/tests/usb_stream_test.cpp \
  -o /tmp/usb_stream_test && /tmp/usb_stream_test
```

---

## GitHub Actions

The [workflow files](.github/workflows/) define three build and test workflows plus two maintenance workflows. A documentation-only change outside the web workspace runs Android and Check. Backend deployment requires manual dispatch.

| Workflow | Trigger | What it does |
| --- | --- | --- |
| [`android.yml`](.github/workflows/android.yml) | Push (`main`, `v*` tags), PR, manual | Runs `:app:testProdDebugUnitTest`, builds `:app:assembleProdDebug`, and uploads the **`Nova-debug`** universal APK artifact (14-day retention) |
| [`check.yml`](.github/workflows/check.yml) | Push (`main`), PR, manual | Runs `:shared:jvmTest` & `:sharedUi:jvmTest`, Go backend (`build`, `vet`, `test -race`), and native C++17 USB host tests |
| [`web.yml`](.github/workflows/web.yml) | Push to main or PR changing `web/**` or the web workflow, manual | Runs `pnpm typecheck`, `pnpm test`, and builds the web app + Chrome/Firefox MV3 extensions |
| [`deploy-backend.yml`](.github/workflows/deploy-backend.yml) | Manual (`workflow_dispatch`) | Tests and deploys the Go backend to Oracle Cloud once `ORACLE_HOST`, `ORACLE_DEPLOY_KEY`, and `ORACLE_KNOWN_HOSTS` secrets are configured |
| [`close-issue.yml`](.github/workflows/close-issue.yml) | New issue comment | Closes an issue when an owner, member or collaborator comments with a leading `/close`. |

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

The default build has no default party, AI, presence, add-on verification, model or update endpoint. Only configure `NOVA_GITHUB_REPOSITORY` if you want repository-derived links. The default value of GitHub Actions’ `GITHUB_REPOSITORY` no longer selects a repository. Discord is disabled on Android and in the extension. The Discord entry remains visible with sign-in and presence inactive.

Private use does not make streaming offline. Network features still communicate with their respective providers. No credentials, hosting, signing secrets or service accounts were added. Internet-hosted Listen Together, presence, add-on verification, and Last.fm depend on separate service configuration. Android AutoMix uses the original model download mechanism. The weights are included in the source under `app/src/main/assets/`, but the APK excludes them and needs a configured model URL for full beat analysis.

The [original README](README-UPSTREAM.md) documents the upstream project and credits. Its release links refer to the original app. The [GPLv3 license](LICENSE), the [web AutoMix license](web/app/src/playback/automix/LICENSE) and the included third-party notices remain in this copy.

### Build-time configuration

Android reads [local.properties](local.properties.example) first, then environment variables. Leave optional values unset for a local build. Only variables explicitly passed by the workflow reach a CI step. Values compiled into APKs and web bundles can be read by users.

| Settings | Purpose |
| --- | --- |
| `LISTEN_TOGETHER_SERVER`, `JAM_INVITE_ORIGIN`, `JAM_INVITE_HOST` | Default remote server, public invite origin and App Links host. |
| `NOVA_GITHUB_REPOSITORY`, `PROJECT_URL`, `RELEASES_API_URL` | Optional repository in owner/repo format or individual project and update URLs. |
| `AUTOMIX_MODELS_BASE_URL`, `ADDON_AUTH_SERVER`, `PRESENCE_ENDPOINT` | Model download prefix, optional add-on verification and live presence service. |
| `WEBSITE_URL`, `COMMUNITY_URL` | Optional app links. |
| `LASTFM_API_KEY`, `LASTFM_SECRET` | Last.fm application credentials. Keep personal session tokens out of the build. |
| `VITE_PARTY_SERVER_URL`, `VITE_INVITE_ORIGIN`, `VITE_ANDROID_APP_URL`, `VITE_EXTENSION_ID_CHROMIUM` | Web build settings in [web/app/.env.local](web/app/.env.example). Only the party URL is required for a production site build. |

### Verification

The Android 15 x86_64 emulator test used a public-domain FLAC with mobile data and Wi-Fi disabled. The local mix and feedback file had the same checksum before and after force-stopping and reopening Nova. The selected track played from that mix offline.

To repeat the test, add a playable local recording, allow audio access, disconnect the network and enable Discovery. Choose **More like this**, restart the app and confirm that the selection and feedback remain. Tap the track and verify playback. The [repository tests](shared/src/jvmTest/kotlin/com/music/nova/data/DailyDiscoveryRepositoryTest.kt) also cover refresh limits, cache clearing and separate listener profiles.

The local verification of [deb72db](https://github.com/subish345/nova/commit/deb72db21e5637556a4458a9e5730ca3439733c0) recorded 1,658 Android and shared JVM tests passed, one skipped, 217 web tests passed and 54 Go tests and subtests passed. The native USB host tests passed. These checks do not exercise a physical DAC or two separate phones.

All five GitHub Actions jobs passed on that revision across the [Android APK build](https://github.com/subish345/nova/actions/runs/52474595429), [shared Kotlin, Go and native USB checks](https://github.com/subish345/nova/actions/runs/52474595446) and [web build](https://github.com/subish345/nova/actions/runs/52474595389). Use the [Actions history](https://github.com/subish345/nova/actions) for the current revision.

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| No APK under Artifacts | Open a successful Android run from the past 14 days. Download and extract the artifact, or build locally. |
| Android rejects an update | Check package ID, version code and signing certificate. Use the original key to retain data. |
| Android SDK platform 37 missing | Install the SDK and check the platform alias in the Android build instructions. |
| An offline mix is empty | Grant audio access and add a local file or finish downloading a track. Online Home shelves can still show a network warning. |
| A Wi-Fi invite fails | Ask for a fresh link, confirm the host is still in the room and check that the router allows clients to reach each other. |
| A guest sees a track but cannot play it | Confirm the guest has a usable source for that recording. Check network access and provider availability. |
| High performance shows only 60 Hz | Check the active display’s supported modes. Battery Saver and heat may further limit the rate. |
| Web production build fails on configuration | Set `VITE_PARTY_SERVER_URL` in the build environment and run the frozen-lockfile install from the web workspace. |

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
