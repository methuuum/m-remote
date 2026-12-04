<div align="center">
  <img src="branding/banner.svg" alt="M Remote — Your PC. One tap away." width="100%" />
  <h1>M Remote</h1>
  <p><strong>Your PC. One tap away.</strong></p>
  <p>
    <img src="https://img.shields.io/badge/version-0.2.0-47D7FF?style=for-the-badge" alt="Version" />
    <img src="https://img.shields.io/badge/Go-native-00ADD8?style=for-the-badge&amp;logo=go&amp;logoColor=white" alt="Go" />
    <img src="https://img.shields.io/badge/Java-Android-3DDC84?style=for-the-badge&amp;logo=android&amp;logoColor=white" alt="Android" />
    <img src="https://img.shields.io/badge/Windows-x64-0078D4?style=for-the-badge" alt="Windows" />
    <img src="https://img.shields.io/badge/HTML-0%25-47D7FF?style=for-the-badge" alt="No HTML runtime" />
  </p>
  <p><a href="../../releases/latest"><strong>Download latest release</strong></a> · <a href="#features-in-the-source">Features</a> · <a href="#quick-start">Setup</a> · <a href="#build">Build</a> · <a href="CHANGELOG.md">Changelog</a> · <a href="../../issues">Feedback</a></p>
</div>

---

## Built for your devices

M Remote is a lightweight native Windows host and Android controller for trusted private networks. Wake your PC, control its desktop, send files and manage playback without a browser runtime or a paid relay server. This is a development preview; real-device validation is still required.

<img src="branding/logo.png" alt="Original M Remote app icon" width="80" />

## The M app family

M Remote follows the premium M family identity with an electric cyan accent, native window controls, consistent app icon and selectable Midnight Cyan, Classic Light, Miami Violet and Glass Blue themes.

| App | Purpose |
|---|---|
| [M Capture](https://github.com/methuuum/m-capture) | Screen recording |
| [M Player](https://github.com/methuuum/m-player) | Video and audio playback |
| **M Remote** | PC remote control |

## Features in the source

- Wake-on-LAN (hardware dependent), shutdown, restart, sleep, hibernate, lock, host status and post-wake polling.
- Live desktop preview using sequential JPEG frames (not a low-latency video codec); tap to click, display selection, quality widths up to 3840 px.
- Wireless touchpad, clicks, scroll, Unicode text and selected special keys.
- System media keys, including volume, play/pause, next/previous (player support varies).
- CPU/RAM/battery status, text clipboard, local session activity history.
- Bidirectional file transfer through `%APPDATA%\M Remote\Transfers`, individual files up to 64 MiB, no overwrite. ASCII-compatible filenames only; folders not supported.
- Multiple saved PC pairings on Android, private pairing code, TLS certificate pinning, HMAC request authentication and replay protection. Local explicit host permission for screen, input, clipboard and files. Access is disabled by default, on pause, or on key rotation.
- Native Win32 host; visible tray mode, startup after Windows user sign-in, four selectable themes. Native Android Java UI with four themes. Glass blue is a color treatment, not real glass blur.
- Consistent M Remote icon: Windows PE resource, title bar, taskbar/tray and Android launcher; SVG/PNG/ICO assets included.

## Quick start
1. Download `M-Remote-Host-x64.exe` and `M-Remote-Android-Test.apk` from a GitHub Actions build/release. The APK is debug-signed for testing.
2. Start the Windows host as a normal user. Keep Windows and Android on a trusted private LAN. If Windows Firewall asks, allow only Private networks. Do not forward port 43821 on your router.
3. Pick the Ethernet adapter (recommended for wake); copy its **MR2** pairing code securely to your own phone. This contains the host IP, MAC, broadcast, secret and certificate pin. Never post it in public, screenshots or GitHub. Previous MR1 pairings are not compatible.
4. Install the APK, open Settings > Pair new PC, paste the code, then refresh. A new IP requires re-pairing. To enable screen, keyboard, clipboard, monitoring and transfers, click **Enable interactive access** on the PC and approve the prompt. Pause/resume or close the host to stop access. A shared key means all currently paired phones have equal access; reset pairing to revoke all. Only pair devices you own/trust.
5. Try Lock or Media first. Save open work before shutdown/restart. The host reports acceptance of power commands, not proof the action succeeded.
6. For Wake-on-LAN enable BIOS/UEFI PCIe wake, Ethernet adapter wake support and disable Fast Startup if required. Keep the PC on AC, preferably Ethernet. Some systems cannot wake from shutdown. The startup setting runs the host only after user sign-in; this preview does not control Windows sign-in, UAC secure desktop, or lock screen.

### Desktop and tools
Select Live desktop, display, and width/quality. Performance varies: JPEG polling is intended for basic desktop tasks, not smooth gaming/video. A protected screen may be blank. Tap coordinates correspond to the selected display. Text and media keys are injected into the signed-in Windows session. File transfer is intentionally confined to a dedicated directory; use Open transfer folder on Windows. No automatic clipboard sync or audio recording. PC monitoring reports CPU/RAM and battery where available; CPU needs two samples. Session history is in memory and resets when the host restarts.

## Build

```powershell
cd windows
go test ./...
go build -trimpath -ldflags="-s -w -H=windowsgui" -o ../M-Remote-Host-x64.exe .
```

Windows host: Go 1.23+, x64, no CGo and no third-party Go modules. The checked-in `.syso` embeds the Windows icon. Android: Java 17, Gradle 8.9, Android SDK 35, minimum API 23; run `gradle :app:assembleDebug` in `android`. No WebView/HTML/JavaScript or Electron. `.github/workflows/build.yml` builds both, uploads artifacts and publishes release assets on a `v*` tag. `v0.2.0` is a preview, not production-ready or signed.

## Scope and limitations

| Feature | Status |
|---|---|
| LAN power, desktop JPEG, touchpad, media, files, clipboard, basic monitoring | Source implemented; device testing required |
| Themes, logo, tray, startup after login, saved PCs | Source implemented; device testing required |
| True video streaming / remote audio / virtual gamepad | Not implemented |
| Internet relay, device-ID discovery, QR pairing, USB transport, separate Windows remote client | Not implemented |
| GPU/temperature/network stats, per-device permissions, unattended Windows service | Not implemented |
| Timed power actions, home-screen widget, automatic updater, push notification | Not implemented (post-wake status polling exists) |
| Signed installers, release APK signing, independent security audit | Not implemented |

Do not expose this preview to the public internet. TLS authenticates the host using the out-of-band fingerprint; the local pairing secret authenticates commands. Local interactive approval is for the entire paired group, not per session. File transfer and command processing require real-device security and reliability testing. The Windows x64 executable was cross-compiled on Linux; the Go portable unit tests passed. Android SDK/device and Windows runtime were unavailable here. No APK build or actual remote session is claimed.


## Release pipeline

Run **Actions → Build M Remote → Run workflow** on `main` to build both platforms. Enable **Publish v0.2.0 to Releases** for the initial public release. The workflow also supports `v*` tags. Release assets are the portable Windows EXE, debug-signed Android test APK and `SHA256SUMS.txt`. No standalone HTML asset or installer is included. The release is marked Latest, but remains a development preview; do not treat it as a security-audited production build. See [publishing guide](docs/GitHub-Publish.md).

## Version history

| Version | Edition |
|---|---|
| **0.2.0** | **Advanced Native Edition — desktop preview, input, transfer, TLS, themes** |
| 0.1.0 | Native Power Control — Wake-on-LAN and basic power commands |

## Credits & licensing

Developed by **Methuuum**. No project license has been selected. Public visibility does not grant an open-source license.

---
<div align="center"><strong>M Remote · Your PC. One tap away.</strong><br/>M Software Collection</div>
