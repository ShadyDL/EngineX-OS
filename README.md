<div align="center">

<img src="./docs/assets/hero-banner.svg" alt="EngineX OS 5.4.0.3" width="100%">

<br>

<a href="./README.md"><img src="https://img.shields.io/badge/English-00e676?style=for-the-badge" alt="English"></a>
<a href="./README.zh-CN.md"><img src="https://img.shields.io/badge/%E7%AE%80%E4%BD%93%E4%B8%AD%E6%96%87-30363d?style=for-the-badge" alt="简体中文"></a>
<a href="./README.zh-TW.md"><img src="https://img.shields.io/badge/%E7%B9%81%E9%AB%94%E4%B8%AD%E6%96%87-30363d?style=for-the-badge" alt="繁體中文"></a>

<br>

**[Features](#features)** · **[What's New](#whats-new)** · **[Download & Install](#install)** · **[Sponsor](#sponsor)**

**Website & User Guide**: <https://enginexdj.com> · **Mod Hub**: <https://enginexdj.com/#mods>

</div>

<br>

**EngineX OS 5.4.0.3** is an open-source custom system on Engine OS 5.4.0 for 16 Denon DJ, Numark, and Rane standalone units.

| Generation | Models | Install |
| :--- | :--- | :--- |
| Gen 1 (8 models) | `SC5000` · `SC5000M` · `SC6000` · `SC6000M` · `PRIME 4` · `PRIME 2` · `PRIME GO` · `Mixstream Pro` | USB stick (`*-Update.img`) |
| Gen 2 · 32-bit (6 models) | `SC LIVE 4` · `SC LIVE 2` · `PRIME 4+` · `PRIME GO+` · `Mixstream Pro+` · `Mixstream Pro Go` | Unlock once, then USB or Wi-Fi |
| Gen 2 · 64-bit (2 models) | `PRIME 4 G2` · `Rane SYSTEM ONE` | Unlock once, then USB or Wi-Fi |

---

<a id="features"></a>
<a id="gallery"></a>

## Features

<table>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/01-deck-stems-official-pads.png" width="100%" alt="4-Part Stems"><br>
<b>Real-Time 4-Part Stems</b><br>
<sub>Swipe left on any track to separate Vocals, Melody, Bass, and Drums for pad or EQ control. With a LAN Computer or Server, turn on `Instant Stems` and they start by themselves when a track is loaded.</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/03-sources-5-streaming-platforms.png" width="100%" alt="7 Streaming Services"><br>
<b>7 Streaming Services & QR Login</b><br>
<sub>Sign in with your phone to browse TIDAL, NetEase, Spotify (matched playback), Deezer, SoundCloud, Beatport, and Apple Music, plus WebDAV/NAS.</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/29-rekordbox-folder-stems.png" width="100%" alt="Rekordbox USB & Pro DJ Link"><br>
<b>Rekordbox USB & Pro DJ Link</b><br>
<sub>Plug in rekordbox 5/6/7 sticks for instant playlists, cues, and grids, or link over Ethernet with CDJ-3000 and XDJ-AZ.</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/12-4deck-shadow.png" width="100%" alt="Linked 4-Deck View"><br>
<b>Linked 4-Deck & Paired Views</b><br>
<sub>View live waveforms from a linked player on screen, with 5 saved layout presets and UI scale.</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/33-profile-playback-color-fx.png" width="100%" alt="Color FX"><br>
<b>17 Pioneer-Style Color FX & Audio Guards</b><br>
<sub>Pick from 17 Color FX styles, assign effects per Sweep FX button, and protect your master output with soft clipping and drive-removal protection.</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/08-control-center.png" width="100%" alt="Control Center"><br>
<b>Control Center & 4 Languages</b><br>
<sub>Toggle waveform styles and Smart Sync in one tap, and switch live between English, Simplified Chinese, Traditional Chinese, and Spanish.</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/14-webui-console.png" width="100%" alt="Web Console"><br>
<b>Web Console, Wi-Fi Drop & Read-Only USB</b><br>
<sub>Drop tracks over Wi-Fi, stream live, manage Stems, install Mods, or turn on Read-only media so borrowed USB drives stay untouched.</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/06-preferences-enginex-github-update.png" width="100%" alt="On-Screen Update"><br>
<b>One-Tap On-Screen Updates</b><br>
<sub>Connect to Wi-Fi and update EngineX straight from Settings → About / Update — no computer required.</sub>
</td>
</tr>
</table>

<a id="benchmarks"></a>

| Measured on SC5000 | Stock / Earlier | `EngineX OS 5.4.0.3` |
| :--- | :--- | :--- |
| **Rekordbox USB open time** | ~8 min first plug, 15–24 s re-plug | **`< 2 s` first plug**, **`0.03 s` re-plug** |
| **Free RAM (out of 2 GB)** | ~680–780 MB | **`1,042 MB` free** |
| **Wired Ethernet** | 100 Mbps | **`1 Gbps`** |

---

<a id="whats-new"></a>

## What's New in 5.4.0.3

### 5.4.0.3

- **Faster startup & safe slow-USB recording**: quicker boot and smooth stop, eject, and power-off when recording to slower USB drives.
- **Optional BeatGridX analyzer**: choose `Engine` (default) or `BeatGridX` under `Profile → Library → Analysis Engine`, plus batch `Analyze` for folders and playlists.
- **Stems Manager & on-deck actions**: manage all `.stems` files in the Web Console, or swipe left to re-analyze and right to delete Stems in the on-deck Stems list.
- **17 Color FX styles & Mixstream Reverb**: choose from 17 Pioneer-style Color FX under `Profile → Playback → Global Color FX Style`, assign per Sweep FX button, and use `Reverb` on Mixstream Pro models.
- **Read-only USB & Mac APFS**: protect borrowed sticks in Web Console (**Settings → Media / Library → Read-only media**) or per rekordbox drive with an empty `ENGINEX-RB-OFF` folder beside `PIONEER` (an on-deck setting and insert prompt are coming next); 32-bit Gen-2 decks now read Mac `APFS` drives too.
- **More controls & streaming**: `Hide Roll Triplets`, enforced `Sync Guard Tolerance`, OneDrive / Google Drive / Deezer Family support, portrait layout fit on `SYSTEM ONE`, and `LC6000` over a USB hub.

Full changelog and release assets: [GitHub Releases](https://github.com/Cd1s/EngineX-OS/releases)

---

<a id="install"></a>

## Download & Install

### 1. Desktop Installer (required once on stock Gen-2 decks)

- [Windows 10/11 x64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-windows-amd64.zip)
- [macOS Apple Silicon](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-macos-arm64.zip)
- [macOS Intel](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-macos-amd64.zip)
- [Linux x86_64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-linux-amd64.tar.gz)

Update stock Gen-2 decks to official Engine OS `5.4.0+` first, unplug USB/SD drives, and back up internal music (first-time USB unlock erases internal storage). Unzip and run `Install-EngineX.bat` / `.command` / `./install-enginex.sh`. On `PRIME 4 G2` and `SYSTEM ONE`, power off and back on when writing finishes.

### 2. First-Generation Models — Direct USB Stick (`*-Update.img`)

Copy the matching file unrenamed to the root of a FAT32/exFAT USB stick and open **Settings → About / Update → Firmware Update Mode → Options → USB/SD**:

- **Denon DJ SC5000 Prime**: [`SC5000-5.4.0.3-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC5000-5.4.0.3-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img)
- **Denon DJ SC5000M Prime**: [`SC5000M-5.4.0.3-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC5000M-5.4.0.3-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img)
- **Denon DJ SC6000 Prime**: [`SC6000-5.4.0.3-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC6000-5.4.0.3-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img)
- **Denon DJ SC6000M Prime**: [`SC6000M-5.4.0.3-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC6000M-5.4.0.3-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img)
- **Denon DJ PRIME 4**: [`PRIME4-5.4.0.3-EngineX-OS-Denon-PRIME-4-JC11-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4-5.4.0.3-EngineX-OS-Denon-PRIME-4-JC11-Update.img)
- **Denon DJ PRIME 2**: [`PRIME2-5.4.0.3-EngineX-OS-Denon-PRIME-2-JC16-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME2-5.4.0.3-EngineX-OS-Denon-PRIME-2-JC16-Update.img)
- **Denon DJ PRIME GO**: [`PRIMEGO-5.4.0.3-EngineX-OS-Denon-PRIME-GO-JP11-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIMEGO-5.4.0.3-EngineX-OS-Denon-PRIME-GO-JP11-Update.img)
- **Numark Mixstream Pro**: [`MIXSTREAMPRO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPRO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img)

### 3. Second-Generation Models — USB Stick or On-Screen Update (`*-Update.img`)

Once unlocked with `EngineX-Installer`, update from a USB stick below or tap **Settings → About / Update → Update** on the deck:

- **Denon DJ SC LIVE 4**: [`SCLIVE4-5.4.0.3-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SCLIVE4-5.4.0.3-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img)
- **Denon DJ SC LIVE 2**: [`SCLIVE2-5.4.0.3-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SCLIVE2-5.4.0.3-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img)
- **Denon DJ PRIME 4+**: [`PRIME4PLUS-5.4.0.3-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4PLUS-5.4.0.3-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img)
- **Denon DJ PRIME GO+**: [`PRIMEGOPLUS-5.4.0.3-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIMEGOPLUS-5.4.0.3-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img)
- **Numark Mixstream Pro+**: [`MIXSTREAMPROPLUS-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPROPLUS-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img)
- **Numark Mixstream Pro Go**: [`MIXSTREAMPROGO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPROGO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img)
- **Denon DJ PRIME 4 G2**: [`PRIME4G2-5.4.0.3-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4G2-5.4.0.3-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img)
- **Rane SYSTEM ONE**: [`SYSTEMONE-5.4.0.3-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SYSTEMONE-5.4.0.3-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img)

**Return to Official Engine OS**: On Gen-2 decks, click **Revert to Stock** in the `:8080` Web Console. On Gen-1 decks, run `Restore-Official-Firmware` from the installer folder. Step-by-step guides: <https://enginexdj.com>

---

<a id="sponsor"></a>

## Sponsor & Support

<table>
<tr>
<td width="33%" align="center" valign="top">
<img src="./docs/assets/sponsor-wechat.jpg" height="260" alt="WeChat Appreciation QR Code"><br>
<b>WeChat Pay</b><br>
<sub>Scan with WeChat</sub>
</td>
<td width="33%" align="center" valign="top">
<img src="./docs/assets/sponsor-binance-pay.jpg" height="260" alt="Binance Pay QR Code"><br>
<b>Binance Pay</b><br>
<sub>Binance ID: <code>565380652</code> (0 fee)</sub>
</td>
<td width="33%" align="center" valign="top">
<img src="./docs/assets/sponsor-evm-usdt.jpg" height="260" alt="USDT EVM QR Code"><br>
<b>USDT / USDC (EVM Chains)</b><br>
<sub><code>0x35e0c53dd887b37cd5db0064291f7c5a7442bc91</code></sub>
</td>
</tr>
</table>

<div align="center">
<sub>GPL-3.0-or-later · EngineX OS is an independent open-source project not affiliated with inMusic Brands, Denon DJ, Numark, or Rane. No stock firmware binaries are distributed in this repository.</sub>
</div>
