<div align="center">
  <img src="branding/banner.svg" alt="M Remote — Your PC. One tap away." width="100%" />
  <h1>M Remote</h1>
  <p><strong>Your PC. One tap away.</strong></p>
  <p>Lightweight native PC control for Windows and Android.</p>
  <p>
    <a href="https://github.com/methuuum/m-remote/releases/latest"><img src="https://img.shields.io/github/v/release/methuuum/m-remote?style=for-the-badge&amp;color=47D7FF&amp;label=Release" alt="Latest release" /></a>
    <a href="https://github.com/methuuum/m-remote/actions/workflows/build.yml"><img src="https://img.shields.io/github/actions/workflow/status/methuuum/m-remote/build.yml?style=for-the-badge&amp;label=Build" alt="Build status" /></a>
    <img src="https://img.shields.io/badge/Windows-x64-0078D4?style=for-the-badge&amp;logo=windows&amp;logoColor=white" alt="Windows x64" />
    <img src="https://img.shields.io/badge/Android-API%2023%2B-3DDC84?style=for-the-badge&amp;logo=android&amp;logoColor=white" alt="Android API 23+" />
    <img src="https://img.shields.io/badge/Native-No%20WebView-47D7FF?style=for-the-badge" alt="Native runtime" />
  </p>
  <p><a href="https://github.com/methuuum/m-remote/releases/latest"><strong>Download</strong></a> · <a href="#features">Features</a> · <a href="#quick-start">Quick start</a> · <a href="#build-from-source">Build</a> · <a href="#roadmap">Roadmap</a> · <a href="CHANGELOG.md">Changelog</a></p>
</div>

---

## Built for your devices

<img align="right" src="branding/logo.png" alt="Original M Remote icon" width="100" />

M Remote connects your Android phone to your own Windows PC over a trusted private network. Wake your computer, view its desktop, control input and playback, monitor resources and transfer files from a native interface.

Designed as part of the **M Software Collection**, M Remote combines an electric cyan identity with a compact Go-powered Windows host and a native Java Android controller. No Electron, WebView, HTML runtime or paid relay service is required for local operation.

**v0.2.0 — Advanced Native Edition** is a development preview. Windows and Android CI builds and the release job have passed; real-device functionality and security validation remain outstanding.

## Download

| Platform | Package |
| --- | --- |
| Windows x64 | [M-Remote-Host-x64.exe](https://github.com/methuuum/m-remote/releases/download/v0.2.0/M-Remote-Host-x64.exe) — portable host |
| Android API 23+ | [M-Remote-Android-Test.apk](https://github.com/methuuum/m-remote/releases/download/v0.2.0/M-Remote-Android-Test.apk) — debug-signed test APK |
| Integrity | [SHA256SUMS.txt](https://github.com/methuuum/m-remote/releases/download/v0.2.0/SHA256SUMS.txt) |

Visit the [Latest release](https://github.com/methuuum/m-remote/releases/latest) for current packages and release notes. The Windows executable is unsigned; the Android APK is intended for testing, not production distribution.

## Features

| Module | Capabilities |
| --- | --- |
| Power control | Wake-on-LAN, shutdown, restart, sleep, hibernate and lock |
| Remote desktop | JPEG frame preview, tap-to-click, multi-monitor selection, configurable width up to 3840 px |
| Wireless input | Touchpad, click, scroll, Unicode text and selected special keys |
| Media | Play/pause, next, previous, stop, mute and volume using system media keys |
| File transfer | Bidirectional transfer through a dedicated folder, up to 64 MiB per file |
| Monitoring | CPU, RAM and battery status where available |
| Clipboard | Read and send text manually |
| Device management | Multiple saved PC pairings, host status and post-wake polling |
| Desktop integration | Native Win32 window, visible tray mode, optional startup after Windows sign-in |
| Security | Pinned TLS, HMAC authentication, replay protection and local interactive consent |
| Appearance | Four selectable themes and original M Remote branding |

### Make it yours

| Theme | Style |
| --- | --- |
| Midnight Cyan | Dark navy and electric cyan |
| Classic Light | Clean, light interface |
| Miami Violet | Dark violet accents |
| Glass Blue | Cool, glass-inspired colors (not actual blur) |

The original M Remote icon is included as SVG, PNG, ICO and a Windows executable resource, with corresponding Android launcher artwork.

## Quick start

1. Download the Windows EXE and Android test APK from [Releases](https://github.com/methuuum/m-remote/releases/latest).
2. Launch the Windows host as a normal user. Connect your phone and PC to the same trusted private network. If Windows Firewall prompts, allow Private networks only. Never forward port 43821 to the internet.
3. Select the appropriate network adapter (Ethernet recommended for wake) and copy the private MR2 pairing code. Transfer it securely to your own phone; it contains a secret and certificate fingerprint. Never post it publicly. MR1 pairing codes are incompatible.
4. Install the APK, open **Settings → Pair new PC**, paste the code and refresh the connection. Re-pair if the PC's IP changes.
5. On Windows, choose **Enable interactive access** and approve the prompt before using screen, input, files, clipboard or monitoring.
6. Try Lock or Media first. Save your work before testing shutdown or restart. Power commands acknowledge acceptance, not confirmed completion.

### Wake-on-LAN

Enable PCIe / Wake-on-LAN support in BIOS/UEFI and in the Ethernet adapter settings. Disable Windows Fast Startup if needed. Keep AC power connected, preferably with wired Ethernet. Wake from complete shutdown depends on hardware and firmware support. The optional host startup runs after Windows user sign-in, not before it.

### Desktop and transfer limits

Desktop preview uses sequential JPEG frames, not a low-latency video codec. It is intended for basic desktop tasks rather than gaming or smooth video. Protected screens may be blank. Windows sign-in, lock screen and UAC secure desktop are not supported.

Files are limited to individual files of 64 MiB or less in the dedicated **M Remote / Transfers** directory under the user's application data folder. Existing files are not overwritten. ASCII-compatible filenames only; folders are not supported. Media behavior depends on the active player. CPU monitoring needs two samples, and session activity history resets when the host restarts.

## Security & privacy

- Use only on trusted private networks and devices you own or have permission to control.
- TLS certificate pinning authenticates the host; the private pairing secret authenticates commands.
- Screen, input, clipboard, monitoring and transfer access require explicit local approval and are disabled by default, when the host is paused, or when the pairing key is reset.
- All paired phones share the same access key. Reset pairing to revoke all devices; individual device permissions are not available.
- Pause or close the host to stop access. Keep pairing codes private.
- This preview has not undergone an independent security audit. Do not expose it to the public internet.

## Tech stack

<div align="center">
  <img src="https://img.shields.io/badge/Go-1.23%2B-00ADD8?style=for-the-badge&amp;logo=go&amp;logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Win32-Native-0078D4?style=for-the-badge" alt="Win32" />
  <img src="https://img.shields.io/badge/Java-17-ED8B00?style=for-the-badge&amp;logo=openjdk&amp;logoColor=white" alt="Java" />
  <img src="https://img.shields.io/badge/Android%20SDK-35-3DDC84?style=for-the-badge&amp;logo=android&amp;logoColor=white" alt="Android SDK" />
  <img src="https://img.shields.io/badge/Gradle-8.9-02303A?style=for-the-badge&amp;logo=gradle&amp;logoColor=white" alt="Gradle" />
  <img src="https://img.shields.io/badge/GitHub%20Actions-CI%2FCD-2088FF?style=for-the-badge&amp;logo=githubactions&amp;logoColor=white" alt="GitHub Actions" />
  <img src="https://img.shields.io/badge/TLS%20%2B%20HMAC-Authentication-47D7FF?style=for-the-badge" alt="TLS and HMAC" />
</div>

## Build from source

**Windows** — Go 1.23+, Windows x64; no CGo or third-party Go modules. The included .syso resource embeds the original icon.

```powershell
cd windows
go test ./...
go build -trimpath -ldflags="-s -w -H=windowsgui" -o ../M-Remote-Host-x64.exe .
```

**Android** — Java 17, Gradle 8.9, Android SDK 35, min API 23.

```bash
cd android
gradle --no-daemon :app:assembleDebug
```

The APK is generated under android/app/build/outputs/apk/debug/.

```text
M Remote/
├── windows/            Native Go / Win32 host, tests, icon resource
├── android/            Native Java controller and Android resources
├── branding/           Original logo, banner and icons
├── tools/              Icon generation
├── docs/               Publishing documentation
├── .github/workflows/  Windows + Android CI and release
├── CHANGELOG.md
└── README.md
```

## Release pipeline

The [Build M Remote workflow](https://github.com/methuuum/m-remote/actions/workflows/build.yml) tests and builds Windows, installs Android SDK 35 using the runner SDK manager, builds the Android debug APK and publishes both packages with SHA-256 checksums when release publishing is enabled or a matching version tag is pushed.

For v0.2.0, the Windows, Android and release jobs completed successfully in [build #2](https://github.com/methuuum/m-remote/actions/runs/47326893826). See the [publishing guide](docs/GitHub-Publish.md). No standalone HTML file or installer is included.

## Roadmap

- [x] Native Windows and Android foundations, Wake-on-LAN and power controls
- [x] JPEG desktop preview, input, file transfer, media and monitoring source
- [x] Pairing, authentication, local consent and selectable themes
- [x] Windows and Android CI builds and public release job
- [ ] Real-device compatibility and security testing
- [ ] Low-latency video streaming and remote audio
- [ ] Internet relay, device-ID discovery, QR pairing and USB transport
- [ ] Separate Windows remote client and virtual gamepad
- [ ] GPU, temperature and network monitoring; per-device permissions
- [ ] Scheduled power controls, Android widgets and automatic updates
- [ ] Signed distribution packages and independent security audit

Unfinished features are plans, not available capabilities.

## Version history

| Version | Edition |
| --- | --- |
| **v0.2.0** | **Advanced Native Edition** — desktop preview, input, transfer, TLS and themes |
| v0.1.0 | Native Power Control — Wake-on-LAN and basic power commands |

See [CHANGELOG.md](CHANGELOG.md) for details.

## The M Software Collection

| Project | Description |
| --- | --- |
| [M Capture](https://github.com/methuuum/m-capture) | Desktop screen recording |
| [M Player](https://github.com/methuuum/m-player) | Desktop video and audio playback |
| [M Remote](https://github.com/methuuum/m-remote) | Native Windows and Android PC control |

## Credits & licensing

Developed by **[Methum Nethmal](https://github.com/methuuum)**. No project license has been selected; public repository visibility does not grant an open-source license.

---

<div align="center">
  <img src="branding/logo.png" width="52" alt="M Remote" />
  <p><strong>M Remote · Your PC. One tap away.</strong></p>
  <p>Designed and developed by <a href="https://github.com/methuuum">Methum Nethmal</a> · M Software Collection</p>
  <p><a href="https://github.com/methuuum/m-remote/issues">Report an issue</a> · <a href="https://github.com/methuuum/m-remote/releases">Releases</a> · <a href="https://github.com/methuuum">Developer profile</a></p>
</div>
