# Zelf bouwen uit deze fork, voor de SC Live 4

Stand: 28-12-2026, branch `main`, basis upstream `1dd78f60b` (EngineX OS 5.4.0.5-r10).
Doel: een installeerbaar geheel voor de Denon SC Live 4 (JP21, tweede generatie,
32-bit armhf) uit eigen broncode, zonder de release-bestanden van de maker.

Bij elke bewering staat hoe ze is vastgesteld: **gemeten** (gedraaid op de
laptop), **gelezen** (uit de code of de documentatie van de repo) of
**onbekend**.

## Wat een SC Live 4 krijgt

De SC Live 4 krijgt geen firmware-image. Zijn systeempartitie blijft de
officiële van Denon; EngineX staat erbovenop in `/data/enginex`. (Gelezen:
`tools/az01-packer/build-data-bundle.py`, docstring en `README_INSTALL`.)

Het installeerbare bestand heet
`SCLIVE4-<versie>-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img` en is ondanks de
naam geen AZ0x-firmware: het is een `.tar.gz` met een kop van 128 bytes ervoor
(magic `ENGINEX_DATA_BUNDLE_IMG_V1`, de SHA-256 van de tarball, het prefix en
de versie). (Gelezen: `build_gen2_img()` in dezelfde file.)

De officiële `SCLIVE4-5.4.0-Update.img` van Denon is dus **geen invoer voor
het bundel zelf**. Hij is alleen nodig voor twee dingen: de QML van Engine
eruit halen voor de UI pack, en de speler vooraf op officiële 5.4.0 zetten.
Onze kopie in `~/Development/Ik/dj-stick/firmware/engine/` heeft SHA-256
`d125ea57…c394d`, gelijk aan de waarde in `tools/buildhost/firmware.sha256`
(gemeten met `shasum -a 256`).

## De onderdelen

| onderdeel | waar het vandaan komt | licht of zwaar |
| --- | --- | --- |
| `enginex-suite` (alle Go-helpers in één binary, met het memory cue-endpoint) | `go build ./cmd/enginex-suite` voor linux/arm v7 | licht, op de laptop (gemeten) |
| `libengine-ui-hook.so` (de hook in C die in Engine geladen wordt) | staat al gebouwd in de repo: `rootfs-overlay/etc/enginex/libengine-ui-hook.so` | licht zolang we de C niet wijzigen; anders zwaar (armhf GCC 14.2 uit de buildhost-container) |
| `libedisksd-hook.so` (de mount-hook: rekordbox-sticks omzetten) | staat al gebouwd in de repo: `rootfs-overlay/etc/enginex/libedisksd-hook.so` | idem |
| UI pack (`packs.tar.gz`, met de memory cue-markers en de countdown) | `tools/ui-mod/build_packs.py --qrc <stock-QML>` | licht (Python, seconden; gemeten) |
| stock-QML (`qrc`) | `tools/ui-mod/extract_qrc.py --tree` uit de officiële image | middel: een container van 899 MB met `debugfs`, `qemu-arm` en een armhf-compiler; een minuut werk (gemeten) |
| opstartscherm (`splash.png`) | `tools/splash/splash_tool.py` uit de stock-splash | niet nodig: zonder `--splash` neemt `build_packs.py` de vaste `docs/assets/boot-splash-enginex.png` (gelezen, regel 21087) |
| `fsck.hfsplus`, `lklfuse`, `apfs-fuse` (HFS+- en APFS-sticks) | gebouwd uit bronnen in de container | zwaar, en **optioneel** voor het bundel (`build()` slaat ze over als ze ontbreken; alleen `build-release.sh` eist `--require-lklfuse`) |
| `enginex-avdec` (decoder voor alles wat geen 16-bit WAV is; realtime stems leest er MP3, FLAC, AIFF en AAC mee) | `tools/avdec/build.sh`, armhf C | licht in de container die er al staat (gemeten, zie stap 4b); voor `build-data-bundle.py` optioneel, voor realtime stems nodig |
| `enginex-aacenc` (SHOUTcast-stream) | `tools/aacenc/build.sh`, armhf C | zwaar (container), optioneel, niet gebouwd |
| het bundel zelf | `tools/az01-packer/build-data-bundle.py` | licht (Python, seconden; gemeten) |
| de installer voor de Mac | `go build ./cmd/enginex-installer` | licht (gemeten) |

Onze sticks zijn exFAT/FAT met een Pioneer- en een Engine-export. De drie
HFS+/APFS-hulpjes en de twee stream-hulpjes hebben we voor memory cues niet
nodig. Een bundel zonder die vijf is de lichte route.

## De bouwroute

### 1. Go-helper kruisbouwen (licht, gemeten)

```sh
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath \
  -ldflags="-s -w" -o <uit>/enginex-suite ./cmd/enginex-suite
```

Dit zijn de vlaggen uit `tools/az01-packer/build-release.sh` regel 42, zonder
`-X …webui.ReleaseBuild=1`. Uitkomst op 16-12-2026 met Go 1.27.5 op macOS
arm64: `ELF 32-bit LSB executable, ARM, EABI5, statically linked`, 32,1 MB, en
de route `v1/enginex/memory-cues` staat in de binary. Duur: ruim een minuut de
eerste keer.

`ReleaseBuild=1` verbergt de build-tag in de UI. Voor een eigen build is
weglaten beter: dan zie je op de speler welke commit er draait. (Gelezen:
`pkg/webui/ui_settings.go`, `currentBuildTag()`.)

### 2. De stock-QML uit de officiële image halen (gemeten, 16-12-2026)

Niet de hele buildhost-container, maar een uittreksel ervan: dezelfde
`debian:trixie` met alleen `gcc-arm-linux-gnueabihf`, `libc6:armhf`,
`libc6-dev:armhf`, `e2fsprogs`, `util-linux`, `qemu-user`, `zstd` en `python3`.
Die image is 899 MB in plaats van enkele GB.

```dockerfile
FROM --platform=linux/arm64 debian:trixie
ENV DEBIAN_FRONTEND=noninteractive
RUN dpkg --add-architecture armhf \
    && apt-get update && apt-get install -y --no-install-recommends \
        ca-certificates xz-utils zstd file python3 \
        gcc-arm-linux-gnueabihf libc6:armhf libc6-dev:armhf \
        e2fsprogs util-linux qemu-user \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /src
```

`extract_qrc.py --image` werkt niet op de SCLIVE4-image: het roept
`az01_packer.py unpack` aan en die weigert een image van de tweede generatie
("AZ0x is a signed container"). De weg eromheen staat al in de repo, in
`rootfs_of()` van `tools/buildhost/fetch-lab.sh`: de kop lezen met
`az0x_packer.parse_header`, het record `rootfs` eruit knippen en uitpakken, en
dan `extract_qrc.py --tree` gebruiken. Het script dat hier draaide:

```sh
# in de container; /src = de worktree (alleen-lezen), /fw = de map met de image (alleen-lezen), /work = out/fork
set -eu
arm-linux-gnueabihf-gcc -O2 -shared -fPIC -o /tmp/qrc_dump.so tools/ui-mod/qrc_dump.c -ldl
python3 -I - /src /fw/SCLIVE4-5.4.0-Update.img /tmp/rootfs.ext2 <<'PY'
import gzip, importlib.util, lzma, sys
from pathlib import Path
repo, image, out = map(Path, sys.argv[1:])
b = image.read_bytes()
spec = importlib.util.spec_from_file_location('az0x', repo/'tools/az01-packer/az0x_packer.py')
az0x = importlib.util.module_from_spec(spec); spec.loader.exec_module(az0x)
r = next(r for r in az0x.parse_header(b)['records'] if r['name'] == 'rootfs')
payload = b[r['offset']:r['offset'] + r['size']]
out.write_bytes((lzma.decompress if payload.startswith(b'\xfd7zXZ\0') else gzip.decompress)(payload))
PY
mkdir /tmp/tree
debugfs -R 'rdump / /tmp/tree' /tmp/rootfs.ext2 >/dev/null 2>&1
rm /tmp/rootfs.ext2
chmod -R a+rX /tmp/tree
python3 -I tools/ui-mod/extract_qrc.py --tree /tmp/tree --preload /tmp/qrc_dump.so --out /work/qrc
```

gestart met:

```sh
docker run --rm --tmpfs /tmp:exec,size=5g -e TMPDIR=/tmp \
  -v "$PWD":/src:ro -v "$PWD/out/fork":/work \
  -v ~/Development/Ik/dj-stick/firmware/engine:/fw:ro \
  -w /src enginex-fork-qrc sh /work/extract.sh
```

Niet privileged: `debugfs rdump` leest het bestandssysteem zonder het te
mounten. `/tmp` is een tmpfs omdat een 32-bit programma onder `qemu-arm` op
overlayfs vastloopt op directory-offsets (README van de buildhost).

Uitkomst: het record `rootfs` is 447,7 MB, uitgepakt een ext2 van 805,7 MB en
een boom van 1,2 GB (in het geheugen van de container, niet op schijf). Engine
is `ELF 32-bit ARM`. Eruit kwamen 2687 bestanden, waarvan 1621 QML, samen 20 MB
in `out/fork/qrc`. Duur: ongeveer een minuut.

**Afwijking van de maker:** hij haalt de QML uit `SC5000-5.4.0-Update.img`
(eerste generatie) en gebruikt die voor alle zestien modellen. Wij haalden hem
uit de SCLIVE4-image. Stap 3 laat zien dat dat voor de pack geen verschil
maakt: alle ankers passen. Of de twee bomen byte voor byte gelijk zijn is niet
gemeten, want de SC5000-image hebben we niet.

### 3. De UI pack bouwen (gemeten, 16-12-2026)

```sh
python3 tools/ui-mod/build_packs.py --qrc out/fork/qrc --out out/fork/packs
```

Geslaagd zonder één melding: elk anker van elke patch, ook die van de memory
cue-markers en de countdown, komt precies één keer voor in de echte stock-QML
van de SC Live 4. Uit kwamen vier talen (`en` 511 bestanden, de andere drie
518) en `out/fork/packs.tar.gz` van 3,05 MB. Duur: enkele seconden.

`build-release.sh` geeft ook `--release --splash <png>` mee. Beide zijn
weggelaten: zonder `--splash` neemt de pack het vaste plaatje uit
`docs/assets/`, en zonder `--release` staat de build-tag in de UI.

Nagelezen in de gebouwde pack:
- De markers staan in
  `Skins/Embedded/Views/Common/WaveformOverview/WaveformOverview.qml`, vóór de
  looprechthoek. Alles waar het blok naar verwijst bestaat in dat bestand:
  `trackLength` (regel 25), `scSampleRate` (regel 29, uit een bestaande
  EngineX-patch) en `availableHeight` (regel 62). De x-formule is dezelfde als
  die van de stock hot cue-marker. Accolades in balans.
- De decks gebruiken `WaveformOverviewWithNeedleLock`, en dat is een
  `WaveformOverview { … }` met een eigen aanraakvlak voor Needle Lock. Dat
  vlak heeft geen `z` en de markers hebben `z: 3`, dus een tik op een marker
  komt bij de marker aan.
- De 23 verwijzingen naar `scMemoryCue…` en de twee constanten staan in
  `Skins/Embedded/EmbeddedMain.qml`.
- De countdown-capsule zit in zes bestanden onder
  `Skins/EngineOS/UI/CompositeControls/`: `SplitMain`, `SplitMini`,
  `GroupedMain` en `GroupedMini` van `DeckTrackData`, en
  `DeckPerformanceDataContent` en `PortraitDeckPerformanceDataContent`.

**Welke variant JP21 krijgt** staat niet in de pack. De QML noemt nergens een
model: `DeckTrackData.qml` en `DeckPerformanceData.qml` kiezen tijdens het
draaien tussen grouped, split en portrait, op de weergave-instelling en de
stand van het scherm. De capsule zit in elke liggende variant, dus welke de SC
Live 4 ook kiest, hij is er. Alleen in `PortraitDeckTrackDataContent` zit hij
niet, en de SC Live 4 heeft een liggend scherm. Waar hij op het scherm precies
staat, blijkt op de speler.

### 4. Het bundel maken (gemeten, 16-12-2026)

```sh
python3 tools/az01-packer/build-data-bundle.py 5.4.0.3 --prefix SCLIVE4 \
  --suite out/fork/enginex-suite \
  --hook rootfs-overlay/etc/enginex/libengine-ui-hook.so \
  --edisksd-hook rootfs-overlay/etc/enginex/libedisksd-hook.so \
  --ui-packs out/fork/packs.tar.gz --out out/fork/bundle
```

De suite is voor het bundel gebouwd met de vlaggen van stap 1 plus
`-X '…/pkg/webui.BuildTag=fork <commit>'`, zodat de speler laat zien welke
commit er draait.

Uitkomst, 27 bestanden in het bundel:

| bestand | bytes | SHA-256 |
| --- | --- | --- |
| `SCLIVE4-5.4.0.3-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img` | 15.909.439 | `08414c3495574564022e23817f33887fdf9b97096b0d159d70c9b15cd835b2ac` |
| `SCLIVE4-5.4.0.3-EngineX-OS-Data-Bundle.tar.gz` | 15.909.311 | `54416de081d5137d929840387a011f727ed8e424b1059d3bb9c0fa7d763c0daf` |

Deze hashes horen bij de build van commit `ccda8266`; een nieuwe build geeft
andere. De `.img` is de `.tar.gz` met de kop van 128 bytes ervoor: de kop noemt
`54416de0…` en dat is de SHA-256 van de rest van het bestand (nagerekend).

In het bundel zitten de suite met de route `v1/enginex/memory-cues`, de twee
hooks, en `ui-packs.tar` met de markers in `WaveformOverview.qml` (nagekeken
door ze uit het bundel te lezen). Er zitten geen `fsck.hfsplus`, `lklfuse`,
`apfs-fuse`, `enginex-aacenc` en `enginex-avdec` in. Dat betekent: geen HFS+-
en APFS-sticks, geen SHOUTcast-stream en geen extra decoders. Het officiële
bundel van de maker heeft die wel.

**Tweede build, met `enginex-avdec` (gemeten, 16-12-2026).** Zelfde commando
met de suite van commit `9b046137`, een opnieuw gebouwde pack en
`--avdec out/fork/enginex-avdec` (stap 4b), naar een eigen map zodat het eerste
bundel blijft staan:

```sh
python3 tools/az01-packer/build-data-bundle.py 5.4.0.3 --prefix SCLIVE4 \
  --suite out/fork/enginex-suite \
  --hook rootfs-overlay/etc/enginex/libengine-ui-hook.so \
  --edisksd-hook rootfs-overlay/etc/enginex/libedisksd-hook.so \
  --ui-packs out/fork/packs-9b046137.tar.gz --avdec out/fork/enginex-avdec \
  --out out/fork/bundle/fork-9b046137
```

Uitkomst in `out/fork/bundle/fork-9b046137/`, 28 bestanden in het bundel:

| bestand | bytes | SHA-256 |
| --- | --- | --- |
| `SCLIVE4-5.4.0.3-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img` | 15.922.899 | `1e8e9b13780a46da76e9a69555dbec5ea08eaeadc1e58f9c30050e2652d73b60` |
| `SCLIVE4-5.4.0.3-EngineX-OS-Data-Bundle.tar.gz` | 15.922.771 | `75bdfa663452dd9453802b952d668e1f0166648c10c16e1be3aa1abac5d590a6` |

De bestandsnaam is gelijk aan die van het eerste bundel, want de speler en de
installer lezen het model en de versie uit de naam. De map en de build-tag
`fork 9b046137` onderscheiden ze. Nagekeken door het bundel uit te pakken:

- de kop noemt `75bdfa66…` en dat is de SHA-256 van de rest van het bestand;
- `bin/enginex-avdec` zit erin, 21.948 bytes, byte voor byte het bestand uit
  stap 4b;
- de suite draagt `fork 9b046137` en de route `v1/enginex/memory-cues`;
- de UI pack in dit bundel is gelijk aan die in het eerste, op één regel per
  taal na: `scPackBuildTag` in `EmbeddedMain.qml`. De markers
  (`Deck_WaveformOverview_MemoryCueMarker`), de 23 verwijzingen naar
  `scMemoryCue`, `scCueCountBars`, `scCueBeatBars` en de capsule
  `EngineX_CueCountdown` staan er dus ongewijzigd in. De pack bouwde opnieuw
  zonder één ankermelding;
- de installer accepteert beide bestanden als SCLIVE4 (dezelfde wegwerptest
  als hieronder).

Nog steeds niet erin: `fsck.hfsplus`, `lklfuse`, `apfs-fuse`, `enginex-aacenc`.

**De installer accepteert het als eigen build.** Gemeten zonder speler en
zonder netwerk: een wegwerptest riep `obtainBundle()` uit
`cmd/enginex-installer/main.go` aan op beide bestanden (via `go test -overlay`,
dus zonder iets aan de repo toe te voegen). Die functie doet wat de installer
doet vóór hij een speler aanraakt: de naam tegen het model leggen,
`verifyLocal()`, en het bundel openen en het model eruit lezen. Uitkomst:
geaccepteerd als SCLIVE4, met de waarschuwing "no signed SHA256SUMS.txt next to
… so it cannot be verified; using it as you chose", en geweigerd voor SCLIVE2.

### 4b. `enginex-avdec` bouwen en meten (gemeten, 16-12-2026)

Het eerste bundel had geen `enginex-avdec`. Daardoor las realtime stems alleen
16-bit WAV (`internal/stems/live_reader.go`). Het hulpje heeft zelf geen codec:
het laadt op de speler de FFmpeg 4.4.3-bibliotheken uit de stock-firmware
(`libavformat.so.58`, `libavcodec.so.58`, `libavutil.so.56`,
`libswresample.so.3`). Voor het bouwen zijn alleen de headers nodig.

`tools/avdec/build.sh` haalt daarvoor `ffmpeg-4.4.3.tar.xz` van `ffmpeg.org` en
legt de SHA-256 ernaast. Het bestand is vooraf op de laptop gehaald en
nagerekend: 9.566.020 bytes, `6c5b6c19…7006e`, gelijk aan de waarde in het
script. De container heeft geen `curl`; het script vindt het bestand in
`FFMPEG_HEADERS_CACHE` en rekent het zelf nog een keer na.

```sh
mkdir -p out/fork/cache && curl -fsSL -o out/fork/cache/ffmpeg-4.4.3.tar.xz \
  https://ffmpeg.org/releases/ffmpeg-4.4.3.tar.xz
shasum -a 256 out/fork/cache/ffmpeg-4.4.3.tar.xz   # moet 6c5b6c195e61…f947006e zijn
docker run --rm --tmpfs /tmp:exec,size=5g -e HOME=/tmp \
  -v "$PWD":/src:ro -v "$PWD/out/fork":/work -w /src enginex-fork-qrc sh -c \
  'mkdir -p /tmp/cache && cp /work/cache/ffmpeg-4.4.3.tar.xz /tmp/cache/ &&
   FFMPEG_HEADERS_CACHE=/tmp/cache OUT=/work/enginex-avdec sh tools/avdec/build.sh'
```

Uitkomst: `out/fork/enginex-avdec`, 21.948 bytes, ELF 32-bit ARM. Het gaat met
`--avdec out/fork/enginex-avdec` het bundel in en landt op de speler in
`/data/enginex/bin/`, een van de plekken waar `pkg/analyzer/avdec.go` zoekt.

**Welke formaten.** Gemeten in dezelfde container: het hulpje draaide onder
`qemu-arm` tegen de bibliotheken uit de officiële SC Live 4-image
(`SCLIVE4-5.4.0-Update.img`, dezelfde route als stap 2). Per formaat een
testbestand van 12 seconden, gemaakt met ffmpeg op de laptop. `--probe` is wat
realtime stems vraagt bij het openen, `--slice` wat hij per segment vraagt.

| formaat | `--probe` | `--slice` van 4 s |
| --- | --- | --- |
| WAV 16-bit | `pcm_s16le`, 44100 Hz, 2 kanalen | goed |
| AIFF 16-bit | `pcm_s16be`, format `aiff` | goed |
| AIFF 24-bit | `pcm_s24be`, format `aiff` | goed |
| MP3 320 | `mp3` | goed |
| FLAC | `flac` | goed |
| AAC in .m4a | `aac` | goed |
| ALAC in .m4a | `alac` | goed |
| Ogg Vorbis | `vorbis`, format `ogg` | goed |
| Ogg Opus | `opus`, 48000 Hz | goed |

"Goed" is: 705.616 bytes terug, de kop van 16 bytes plus 176.400 frames stereo
16-bit, precies wat gevraagd was. Dat is de decoder met de echte bibliotheken
van de speler, maar op een geëmuleerde processor en met een sinustoon. Niet
gemeten: een echt nummer van de stick, de snelheid op de speler zelf, en of de
Spotify-bestanden in `/data/enginex/Stream` gewone Ogg-bestanden zijn.

### 5. De installer bouwen (licht, gemeten)

```sh
CGO_ENABLED=0 go build -trimpath -ldflags "-X main.installerVersion=5.4.0.3" \
  -o out/fork/installer/enginex-installer ./cmd/enginex-installer
```

Gebouwd op 16-12-2026 voor macOS arm64: 12,8 MB. Alleen gecompileerd, niet
gestart. `tools/az01-packer/build-installer.sh` doet hetzelfde voor vier
platforms en pakt er de Python-hulpjes en `enginex-stemsd` bij; voor eigen
gebruik op één Mac is de losse binary genoeg, mits `az01_packer.py`,
`legacy_names.py`, `host-install-userdata.py` en `host-install-fastboot.sh`
uit `tools/az01-packer/` ernaast liggen (gelezen in `build-installer.sh`;
welke daarvan de SC Live 4-route echt aanroept is onbekend).

### 6. Installeren (niet gedaan, hoort bij de eigenaar)

1. Zet de speler op officiële Engine OS 5.4.0 als hij dat nog niet is.
2. Haal USB-sticks en SD-kaarten uit de speler.
3. Zet wat je van de interne opslag wilt houden eerst veilig, terwijl de
   speler gewoon aanstaat. De installer zegt het zelf voor hij schrijft: "This
   flashes a brand-new … partition: ALL music, library and settings on the
   deck's internal storage are erased (USB drives and SD cards are not). The
   bootloader cannot read a backup; this tool cannot back up first."
   (`main.go` regel 1361.) Dat geldt voor de eerste installatie over USB. Wat
   er op een SC Live 4 precies onder valt (wifi, ingelogde diensten,
   voorkeuren) is niet gemeten; reken op alles wat je ooit op de speler zelf
   instelde.
4. Sluit de speler met USB aan op de Mac en start in een terminal:

   ```sh
   cd out/fork/installer
   ./enginex-installer --bundle ../bundle/SCLIVE4-5.4.0.3-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img
   ```

   Vindt de installer de speler op het netwerk maar zonder SSH, dan vraagt hij
   om op de speler Settings, About / Update, Firmware Update Mode (Reboot) te
   kiezen en wacht hij op fastboot (USB-id `15e4:d012` voor JP21).
5. Bevestig de vraag over het wissen. Zonder `--yes` schrijft hij niets voor je
   ja zegt.
6. Na de herstart: kijk in Settings, About of er EngineX OS staat en of de
   build-tag `fork ccda8266` is.
7. Latere builds gaan zonder computer en zonder wissen, vanaf een stick. Zie
   "Bijwerken vanaf een stick" hieronder.

### Bijwerken vanaf een stick (gelezen, niet op de speler gedaan)

1. Zet `SCLIVE4-5.4.0.3-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img` uit
   `out/fork/bundle/fork-9b046137/` in de root van een FAT32- of exFAT-stick,
   zonder de naam te wijzigen. Eén `…-Update.img` op de stick, niet twee.
2. Stick in de speler, netstroom aangesloten.
3. Settings, About / Update, de regel **Firmware Update Mode**, knop
   **Options**.
4. Het venster "How do you want to update?" noemt "Found 5.4.0.3 on USB/SD".
   Kies **USB/SD**. Niet PC.
5. De speler pakt uit, installeert en herstart zelf.
6. Daarna in Settings, About: build-tag `fork 9b046137`.

**Niet de online release pakken.** Op hetzelfde scherm kan een regel staan
"New release available: EngineX OS <versie>" met een eigen knop, en daarna een
venster "Update Now" met de knop Update. Dat is de release van de maker van
GitHub en die vervangt onze build. Het verschil: onze weg loopt via Firmware
Update Mode en Options en noemt "on USB/SD"; de online weg noemt "New release
available". Tik bij dat venster op Remind Later.

**Wat het wist.** Niets van de eigenaar, voor zover gelezen. De hook vangt de
update af en schrijft alleen `/data/enginex` (`tools/ui-mod/engine_ui_hook.c`,
`az01_apply_image`). `install.sh` in het bundel zet de nieuwe versie ernaast en
wisselt pas als alles staat; `state`, `Stream`, `tailscale` en
`/data/StreamingAccounts.json` blijven, en hij gooit alleen de QML-cache weg.
Wifi en de instellingen van Engine zelf staan buiten `/data/enginex` en worden
niet aangeraakt. De stems-instelling (LAN) hoort bij `state` en blijft dus.
Realtime stems moet na de herstart mogelijk opnieuw aan (de POST uit
`FORK-STEMS.md`); of die stand een herstart overleeft is niet nagegaan.

**Niet gemeten.** De versie is dezelfde als wat er draait (5.4.0.3). Het
bundel zelf weigert alleen een oudere versie (`internal/leave/leave.go`), maar
of het venster van Denon een bestand met dezelfde versie als "Found … on
USB/SD" aanbiedt, blijkt pas op de speler. Biedt hij het niet aan, dan is de
uitweg een build met versie `5.4.0.3.1` (de versieregel staat vijf delen toe);
die is niet gebouwd.

Terug naar stock: `./enginex-installer --uninstall` haalt het bundel over SSH
van de speler (gelezen in de vlaggen; niet gedraaid).

De installer kent drie wegen (kop van `cmd/enginex-installer/main.go`): SSH
over het netwerk als dat openstaat, anders fastboot over USB, en een derde
voor de 64-bit modellen. Welke hij op een stock SC Live 4 kiest blijkt bij het
draaien; de README zegt dat een stock speler van de tweede generatie één keer
over USB ontgrendeld moet worden.

### Het bundel van 16-12-2026 avond: `fork e49d0dee`, versie 5.4.0.3.99

Map `out/fork/bundle/fork-e49d0dee/`. Gebouwd met het recept van stap 1, 3, 4 en 4b.

| bestand | bytes | sha256 |
| --- | --- | --- |
| `SCLIVE4-5.4.0.3.99-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img` | 15.935.532 | `aa1669ffc07ec13dc9544e3ff5b5c11741460e645fd71141484338ebf242c1d3` |
| `SCLIVE4-5.4.0.3.99-EngineX-OS-Data-Bundle.tar.gz` | 15.935.404 | `a53c57d707af0fe74ed88d362fe5ca4f944f675ed25590b818884e54d06fe703` |

Erbij sinds `fork 9b046137`: het foutenlog, de oorzaak bij een mislukte stream, de schakelaar
Instant Stems (console en speler) en vier slots per deck. Gebleven en nagekeken in het bundel:
`enginex-avdec` (byte-gelijk), memory cues (1 marker, 23 keer `scMemoryCue`) en de countdown (7 en 3).
De pack verschilt van de vorige alleen in `EmbeddedMain.qml` en `ServicesTabContent.qml`.

**Waarom 5.4.0.3.99 en niet 5.4.0.3.1.** Gemeten met `release.Newer`: een vijfde getal is nieuwer
dan 5.4.0.3, dus het bundel zelf neemt het aan. Maar de maker hernoemt zijn releases als
`v5.4.0.3-r4`, en dat telt als 5.4.0.3.4: tegenover 5.4.0.3.1 zou de speler die online release
blijven aanbieden. Tegenover 5.4.0.3.99 niet meer (ook `-r99` niet); een echte 5.4.0.4 wel.
Een volgend eigen bundel moet 5.4.0.3.99 of hoger heten (bijvoorbeeld 5.4.0.3.100), want het
bundel weigert een oudere versie. Of het venster van Denon een vijfdelige versie toont als
"Found ... on USB/SD" is niet gemeten.

### Het bundel `fork 4cb4e1e6`, versie 5.4.0.3.100 (16-12-2026, niet geflasht)

Map `out/fork/bundle/fork-4cb4e1e6/`.

| bestand | bytes | sha256 |
| --- | --- | --- |
| `SCLIVE4-5.4.0.3.100-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img` | 15.938.486 | `ba6cbdaaaa109c73cc673dfdc504d3f7c5bcb5d0109ebbe60a3eef82cc4ef926` |
| `SCLIVE4-5.4.0.3.100-EngineX-OS-Data-Bundle.tar.gz` | 15.938.358 | `cc938144f14d7a90d0c0fdfc000395209e62136b5c71d34502e69caec38e6f29` |

5.4.0.3.100 telt als nieuwer dan 5.4.0.3.99 (gemeten met `release.Newer` en `release.Older`).
De pack verschilt van `fork e49d0dee` in vier bestanden:

- `RotateableSlipWaveform.qml`: de aftelling als blok rechtsboven op de grote waveform van het deck
  (`EngineX_WaveformCueCountdown`): kleurbalk, naam van de cue en een groot getal, hooguit 44 px
  hoog. Op een verticale waveform staat het onder het decklabel en zonder naam. De kleine capsule
  in de deckkop blijft.
- `WaveformOverview.qml`: een memory cue is een vlaggetje in de bovenste rij (paal van 2 px met een
  vlak van 8 bij 6 rechts ervan, zwart erachter). Een hot cue is een lijn met driehoek en nummer
  onderaan, dus op dezelfde positie blijven beide te zien.
- `Waveform.qml`: per memory cue de eigen marker van Engine op de scrollende waveform, in de kleur
  van de cue en met zijn naam. De vorm is die van Engine (driehoek boven en onder met label): de
  scrollende laag tekent Engine zelf en neemt alleen zijn eigen markers aan.
- `EmbeddedMain.qml`: bij elke trackload één regel in het journal:
  `EngineX memory cues deck=1 status=200 cues=8 colored=0 path=file`.

Kleur en naam komen uit de Pioneer-export (`memoryCuesOf`): de acht kleur-ID's van rekordbox of de
eigen RGB van de cue; zonder kleur tekent de speler rood (`TestMemoryCueColorsAndNames`).

Gemeten op de speler op 16-12 (alleen lezen): de packbestanden op de speler zijn byte-gelijk aan
de gebouwde, het endpoint geeft voor een `file`-pad en voor beide `net://`-vormen dezelfde cues, en
`/dev/fb0` is leeg (Engine tekent via de GPU), dus een schermafdruk kan zo niet.

### Drie bundels van 17-12-2026 (geen van drie geflasht)

| versie | tag | map onder `out/fork/bundle/` | sha256 van `Data-Bundle.tar.gz` |
| --- | --- | --- | --- |
| 5.4.0.3.101 | `fork e4777558` | `fork-e4777558` | `13859597476d4c3a9440a8cec22473604ef7d46ea27ab184b008c5168bf28ed7` |
| 5.4.0.3.102 | `fork 248a3868` | `fork-248a3868` | `ed7496aa003658867242f60ae608faee049f098e97f81b0640bf2e681b397ec0` |
| 5.4.0.3.103 | `fork f39464b9` | `fork-f39464b9` | `f67a7e5558a9edfe34c5bcc45f6136acddfa4bf7d858145842ccc0431b95bb10` |

**101, het testbundel voor de upstream-PR.** De branch `instant-stems-switch` is in
`memory-cues` gemerged (`c6ce162e`) en vervangt de eigen Instant Stems-versie. Van de
21 bestanden die de PR raakt zijn er 18 gelijk aan de PR-branch. Drie wijken af, elk
alleen door een ander onderdeel van de fork (gemeten met
`git diff instant-stems-switch e4777558 -- <bestand>`):

- `pkg/webui/index.html`, 10 regels erbij: het foutenpaneel.
- `tools/az01-packer/test_stems_console_page.py`, 28 regels erbij: de test van dat paneel.
- `tools/ui-mod/build_packs.py`: memory cues en de aftelling. Geen regel van het verschil
  noemt Instant Stems. De pack van de PR-branch en die van het bundel verschillen in vier
  QML-bestanden (`EmbeddedMain.qml`, `RotateableSlipWaveform.qml`, `Waveform.qml`,
  `WaveformOverview.qml`); `ServicesTabContent.qml` met de schakelaar is gelijk.

Buiten de PR-bestanden heeft het bundel wat de fork al had, plus één nieuwe regel in het
log van de rekenservice op de laptop (`internal/stemsd/segmentlog.go`, zit niet in de
speler-binary als gedrag: de speler vraagt, de laptop logt).

Meten na het flashen, alleen-lezen op de speler:

```sh
sh tools/fork/measure-instant-stems.sh start   # voor het laden
sh tools/fork/measure-instant-stems.sh stop    # na het laden: het verslag
```

Het script leest per deck het ringbestand in `/dev/shm`, de index die de audiohook leest
(`enginex-live-stems-index`: actief, samplerate, lengte), de xrun-teller, de journaalregels
van de memory cues en het foutenlog, en telt op de laptop de regels `segment:` in
`~/.enginex-stems/stemsd.log`. Geen root en geen consolecode nodig. `/api/stems/live/status`
vraagt de code; de index en `instant-stems.json` geven aan/uit en per deck actief zonder.

De xrun-teller (`/run/enginex/audio-xruns`): de hook telt elke keer dat ALSA op de
afspeelkant `-EPIPE` teruggeeft bij het schrijven van audio in het Engine-proces
(`alsa_writei_recover` in `tools/ui-mod/engine_ui_hook.c`), dus elke underrun van de
uitgang. De teller staat in het geheugen van Engine: een herstart van Engine (ander
`pid=` in het bestand) begint weer bij nul, en het bestand zelf staat in `/run` en is na
een reboot weg. Hij wordt alleen geschreven als de hookfunctie `dsp-guards` aan staat.
Bij elke stijging staat er ook een regel `engine-ui-hook: audio xruns=` in het journal.

**102, EQ op de waveform (snelle benadering).** Schakelaar "EQ on Waveform" in de
view-instellingen, standaard uit. De zes bandkleuren van de scrollende waveform krijgen
een alpha die de EQ-knop volgt (onder het midden, in achtsten). De laag vervaagt; hij
krimpt niet. Journaal: `EngineX band feedback raw= steps= min= max=`, één regel per
seconde zolang er iets wijzigt (`raw` is hoe vaak een knop zich meldde, `steps` hoe vaak
een kleur werd gezet, `min`/`max` het bereik van de knop).

**103, Output Waveform op de overview.** Schakelaar "Output Waveform", standaard uit. De
speler haalt per geladen nummer de drie banden uit de Engine-bibliotheek van de stick
(`GET /v1/enginex/band-peaks?path=`, alleen loopback) en tekent de overview zelf; de
hoogte per band volgt de EQ-knop. Journaal: `EngineX output waveform deck= status= bins=`
per geladen nummer en `EngineX output waveform paints= ms_avg= ms_max=` per seconde
tekenen. Bevat ook 102.

### SSH op de speler (gelezen in de officiële image en in de code, niet op de speler gedaan)

Er is al een mechanisme: de kaart "SSH access" in de webconsole (`GET/POST /api/ssh`). Het bundel
voegt daar niets aan toe.

- Wat het openzet: de stock `sshd` van Denon, poort 22 (instelbaar), gebruiker `root`, op alle
  interfaces van de speler (er staat geen `ListenAddress` in de config). `PasswordAuthentication no`
  en `PermitRootLogin prohibit-password` in `/etc/ssh/sshd_config.d/10-az0x.conf`: alleen een
  sleutel. Een wachtwoord gaat alleen aan als je er in de kaart een zet; doe dat niet.
- Zonder sleutel start `sshd` niet. Dat is waarom poort 22 nu weigert.
- Blijft na een herstart: de sleutel staat in `/data/enginex/authorized_keys`, de stand in
  `ssh-config.json`, en `boot-activate.sh` zet beide bij elke start terug, ook de poort.
- Uit: de schakelaar in dezelfde kaart, of `POST /api/ssh` met `{"enabled":false}`.

`~/.ssh/id_ed25519.pub` bestaat niet op deze laptop. De eerste `~/.ssh/id_*.pub` is
`id_ed25519_gitlab_sereni.pub`. Een eigen sleutel voor de speler is netter:
`ssh-keygen -t ed25519 -f ~/.ssh/id_ed25519_sclive4`. Plak daarna de inhoud van het `.pub`-bestand
in de kaart "SSH access" en zet de schakelaar aan. Dat is eenmalig.

### Bijwerken over wifi (gelezen, niet tegen de speler gedraaid)

Er is geen uploadroute voor een bundel in de webconsole, en `GET /api/update` haalt alleen de
release van de maker. De lichtste weg is dezelfde stap die de stick-update doet, over SSH:

```sh
ssh -i ~/.ssh/id_ed25519_sclive4 root@192.168.2.21 'set -e; d=/data/enginex; w=$(mktemp -d "$d/.ota-img.XXXXXX"); trap "rm -rf $w" 0; tar -xzf - -C "$w"; "$d/bundle/bin/enginex-suite" leave install "$w"/*; systemctl reboot' \
  < out/fork/bundle/fork-<sha>/SCLIVE4-<versie>-EngineX-OS-Data-Bundle.tar.gz
```

Het pakt het bundel uit naast de installatie en roept `leave install` aan, precies wat de hook
`az01_apply_image` na een stick-update doet; daarna herstart de speler. `leave` weigert een
oudere versie. Niet doen tijdens het draaien.

**`enginex-installer` modus A werkt niet op deze speler.** Hij neemt ons bundel wel aan
(`TestForkBundleAccepted`), maar hij vergelijkt het model uit StageLinQ met de device tree. Passief
gemeten op UDP 51337: de SC Live 4 meldt zich als `JP20`, terwijl de device tree jp21 is. De
installer stopt dan met "LAN model mismatch with device tree; nothing flashed". Dat `jp20` komt
dus van Engine zelf en niet van de fork. Niet aangepast; kan later met een uitzondering voor
jp20 tegenover jp21 in `modeA`.

### Het foutenlog

- De suite bewaart elke waarschuwing en fout (laatste 300) in het geheugen en in
  `/data/enginex/state/error-log.txt` op de speler: hooguit 256 KB plus één oudere generatie, nooit
  op de stick. Tokens, cookies, wachtwoorden, mailadressen en sleutels in URL's worden gemaskeerd
  voor het opslaan (`TestErrorLogMasksCredentials`).
- Bij een mislukte stream staat nu de echte oorzaak per geprobeerde bron:
  `spotify track=... source=deezer step=match result=failed cause="..."`.
- Zien: webconsole, kaart "Recent errors" boven "SSH access". Ververst elke 10 seconden zolang
  hij open staat en toont ook wat van voor de laatste herstart is.
- Zelfde gegevens als JSON: `GET /api/logs?recent=1&since=<seq>`, achter de inlog van de console.
  De knop "Download logs" begint nu met de fouten van eerdere starts.
- Doorsturen naar de laptop is niet gebouwd. Het kan later met een scriptje op de laptop dat die
  route elke minuut met `since` opvraagt en de regels in een bestand zet; daarvoor is de inlogcode
  van de console nodig.

## Ondertekenen zonder de sleutel van de maker

Er zijn drie controles, en geen ervan houdt een eigen build tegen.

1. **De installer** (`verifyLocal()` in `cmd/enginex-installer/signed.go`).
   Ligt er naast het bestand dat je met `--bundle` aanwijst een
   `SHA256SUMS.txt` mét `SHA256SUMS.txt.sig`, dan moet die handtekening
   kloppen met de sleutel van de maker. Ligt er geen handtekening, dan
   behandelt hij het bestand als eigen build en gaat door met een waarschuwing.
   Een `SHA256SUMS.txt` zonder handtekening wordt alleen gebruikt om een
   beschadigde kopie te herkennen. **Zet dus nooit een `.sig` van de maker
   naast een eigen bundel.**
2. **De speler bij een USB-update** (`engine_ui_hook.c` rond regel 12369).
   De hook controleert de SHA-256 uit de kop van 128 bytes. Het commentaar
   zegt het letterlijk: "integrity only, not a signature". Hij schrijft alleen
   in `/data/enginex`.
3. **De speler bij een online update** (`pkg/webui/update_verify.go`). Alleen
   hier telt de sleutel: de speler haalt `SHA256SUMS.txt` en de `.sig` bij de
   release op en weigert alles wat niet met een ingebakken sleutel
   (`internal/releasesig/keys.go`) getekend is.

`LICENSING.md` zegt hetzelfde: de release-sleutel is alleen voor officiële
online updates en is niet nodig voor een eigen image via de installer of USB.

De officiële firmware van Denon blijft buiten schot: de stock-updater van de
tweede generatie controleert de AZ0x-handtekening in software en weigert een
gewijzigde image "at the Verifying step without writing anything"
(`README_INSTALL` in `build-data-bundle.py`). Daarom is het bundel de enige
weg en is er geen eigen firmware-image voor de SC Live 4.

## Updates: waar een eigen build op moet letten

Een speler met onze build kijkt standaard nog steeds bij `Cd1s/EngineX-OS`
naar releases (`defaultGitHubRepo` in `pkg/webui/update.go`) en vertrouwt de
sleutel van de maker. Brengt de maker 5.4.0.4 uit, dan biedt de speler die
aan, en installeren vervangt onze build door de zijne, zonder memory cues.

Drie manieren om dat te voorkomen, van licht naar zwaar:
- niet op Update tikken als de speler een nieuwe versie meldt (niets bouwen);
- de instelling `github_repo` op de speler naar de fork zetten
  (`pkg/webui/ui_settings.go` regel 651 leest hem uit het instellingenbestand).
  De fork heeft geen getekende releases, dus er komt dan geen aanbod meer.
  Onbekend: of die instelling in de UI staat of alleen in het bestand;
- een eigen sleutelpaar maken, de publieke sleutel in
  `internal/releasesig/keys.go` zetten en eigen releases tekenen met
  `cmd/enginex-sign`. Alleen zinvol als we online updates uit de fork willen.

De installer weigert terug te gaan naar een oudere versie dan er op de speler
staat (`signed.go` rond regel 240). Geef een eigen build dus dezelfde of een
hogere versie dan wat er draait.

## Wat Docker of een Linux-host nodig heeft

- **De Go-tests van `pkg/webui`** bouwen niet op macOS (`unix.Renameat2`,
  `unix.Statx`, `unix.SchedGetaffinity` bestaan daar niet). Ze draaien in een
  kale `golang:1.27-alpine`-container met de modulecache van de laptop erin
  gekoppeld; dat is licht. Het commando staat in het verslag van 16-12-2026 en
  hieronder.
- **De buildhost-container** (`tools/buildhost/`) is nodig voor: de hooks
  opnieuw bouwen na een wijziging in C, de vijf optionele hulpjes, en de
  sandboxtest die een eerste opstart naspeelt. Hij draait `--privileged` en
  gebruikt het volume `enginex-buildhost-work`. Voor het uitpakken van de QML
  volstaat het uittreksel uit stap 2.
- **De volledige `build-release.sh`** bouwt alle zestien modellen en eist alle
  officiële images van één basisversie, te beginnen met de SC5000. Die route
  is voor ons niet nodig en niet haalbaar met alleen de SCLIVE4-image.

## De Go-tests draaien

```sh
docker run --rm --user 1000:1000 -e HOME=/tmp -e GOCACHE=/cache/build \
  -e GOMODCACHE=/gomod -e GOPROXY=off -e GOFLAGS="-mod=readonly -buildvcs=false" \
  -e GOTOOLCHAIN=local -e CGO_ENABLED=0 \
  -v "$PWD":/src:ro -v "$HOME/go/pkg/mod":/gomod:ro -v enginex-fork-gocache:/cache \
  -w /src golang:1.27-alpine \
  go test -count=1 ./pkg/webui/ ./pkg/enginedb/ ./pkg/rekordbox/ ./internal/testfixture/
```

Niet als root: een deel van de tests toetst onleesbare bestanden, en root
leest alles. De worktree is alleen-lezen gekoppeld.

Op macOS zelf kan wel:

```sh
gofmt -l pkg/webui pkg/enginedb pkg/rekordbox internal/testfixture
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go vet ./pkg/webui/ ./pkg/enginedb/ ./pkg/rekordbox/
python3 tools/ui-mod/test_memory_cues.py
```

## Upstream binnengehaald (28-12-2026)

`main` van de fork staat gelijk met `upstream/main` (`1dd78f60b`). Dat was een
fast-forward van 2542 commits; upstream draait nu 5.4.0.5-r10. `memory-cues`
kreeg upstream via een merge op `memory-cues-upstream`. 41 conflictblokken in
23 bestanden, zo opgelost:

- **Instant Stems (#197): de versie van upstream.** Upstream nam onze PR over
  als #488. Daarom zijn de READMEs, de site, het handboek, `internal/stems`
  en `stems_live_wiring*.go` die van upstream.
- **Onze eigen delen behouden:**
  - de segmentregel van `enginex-stemsd`
  - het foutenlog (`StartErrorLog`, `cause=` in de laadregel)
  - de instellingen `bandFeedback` en `outputWaveform`
  - de memory cues, de aftelling, EQ on Waveform en Output Waveform in `build_packs.py`
  - de framecap in `build-data-bundle.py`
- **De webconsole is die van upstream.** Upstream heeft hem opnieuw
  ontworpen. Ons paneel "Recent warnings and errors" staat nu als inklapbare
  kaart op de SSH-pagina.
- **`three_band` heet bij upstream `band_style`** en kent ook de stijl Blue.
  EQ on Waveform rekent nu met `band_style`, dus met dezelfde basiskleuren
  als upstream.

## Bundel 5.4.0.5.104, `fork c5477ab6` (28-12-2026)

Het eerste bundel na de upstream-merge, gebouwd vanaf `main`. De werkbranch
`memory-cues` is opgeheven: `main` van de fork is nu wat er op de speler
draait. Upstream staat in de remote `upstream`. Een PR naar upstream begint
vanaf `upstream/main`.

De bouw, in `out/fork-c5477ab6/`:

- de suite met de vlaggen van stap 1 plus `-X '…/pkg/webui.BuildTag=fork c5477ab6'`;
- `build_packs.py --qrc <qrc van 5.4.0> --out packs`. De pack is 16,6 MB, tegen
  3 MB voorheen; upstream heeft er meer in gestopt;
- `enginex-avdec` met `tools/avdec/build.sh` in de container. De ffmpeg-headers zijn
  op de Mac uitgepakt en via `FFMPEG_HEADERS=` meegegeven, omdat de container geen
  `xz` heeft;
- de framecap met `OUT=<map>` (`build.sh` wil een map, geen bestandsnaam);
- de hooks uit `rootfs-overlay/etc/enginex/`. Die zijn nieuwer dan de laatste
  wijziging aan `engine_ui_hook.c`, en de fork verandert niets aan de hook.

```sh
python3 tools/az01-packer/build-data-bundle.py 5.4.0.5.104 --prefix SCLIVE4 \
  --suite $W/enginex-suite --hook rootfs-overlay/etc/enginex/libengine-ui-hook.so \
  --edisksd-hook rootfs-overlay/etc/enginex/libedisksd-hook.so --avdec $W/enginex-avdec \
  --framecap $W/framecap/libenginex-framecap.so --ui-packs $W/packs.tar.gz --out $W/bundle
```

Uitkomst: 29 bestanden. `Data-Bundle.tar.gz` is 26.109.032 bytes, met sha256
`3fcd37c44aaadaf5c11289696c189aa9709be2d7b40a0382de4fae4d98c27a2c`.
`boot-activate.sh` zet de framecap zelf achter de hook.

Klaargezet op de speler zonder te installeren, in `/data/enginex/.staged-104/`.
Daar gecontroleerd: `sha256sum -c SHA256SUMS` geeft alles OK, en
`base-upgrade --check` geeft 10, dus er is geen flash van de basis nodig.

## Framecap: de beeldsnelheid van het scherm begrenzen (28-12-2026)

**Waarom.** Op de SC Live 4 gebruikt de tekenthread van Engine (`SceneGraph`)
84 tot 89% van een kern zolang er gedraaid wordt, al vanaf het opstarten. Hij
wacht bijna nooit op vsync en haalt de 59,34 Hz van het paneel ongelijkmatig.
Dat zie je als een laggy scherm. Steekproeven van zijn programmateller:

| onderdeel | aandeel |
| --- | --- |
| Mesa | 39% |
| Qt Quick | 24% |
| libc (vooral `ioctl` naar de GPU) | 23% |
| Qt Gui (RHI) | 11% |
| Engine zelf | 1,5% |
| `libengine-ui-hook.so` | 0% |

De metingen staan in het logboek van dj-stick, 27 en 28-12-2026.

**Wat.** `tools/framecap/framecap.c` wordt een eigen `libenginex-framecap.so`,
naast de hook geladen: `ENGINEX_UI_HOOK="<hook>:<framecap>"`. Dat werkt omdat
`engine-ui-guard` er `LD_PRELOAD` van maakt en de hook zichzelf met `strstr`
in `LD_PRELOAD` herkent. De bibliotheek vangt alleen `eglSwapBuffers` af. Met
een rem slaapt de tekenthread vlak voor het tonen tot het volgende beeld aan de
beurt is. De hook van de maker is niet gewijzigd.

- **Schakelaar:** `/data/enginex/framecap.conf`. `30` remt op 30 beelden per
  seconde. `0`, `off`, leeg of geen bestand betekent geen rem. Het bestand
  wordt elke seconde nagekeken, dus wisselen gaat live, zonder herstart.
- **Statistiek:** `/run/enginex/frame-stats`, elke 5 s opnieuw geschreven, ook
  zonder rem: `time= cap= frames= fps= v1= v2= v3= v4= max_ms= slept_ms=`.
  `vN` telt de beelden die ongeveer N verversingen van het paneel duurden.
- **Laden:** de regel `Environment="ENGINEX_UI_HOOK=..."` in `BOOT_ACTIVATE`
  (`build-data-bundle.py`) voegt de framecap toe als
  `bundle/lib/libenginex-framecap.so` bestaat. `build-data-bundle.py` neemt
  hem mee als hij naast `--hook` ligt, of met `--framecap`. Safe-mode laadt
  niets, dus ook geen framecap.

Bouwen en testen, in de container uit stap 2 (`enginex-armhf`, met de
Dockerfile hierboven, zonder `e2fsprogs`, `util-linux` en `zstd`):

```sh
docker run --rm -v "$PWD":/src -w /src enginex-armhf \
  sh -c 'sh tools/framecap/build.sh && sh tools/framecap/test/run.sh'
```

De test draait een nep-renderlus onder `qemu-arm`. Gemeten: zonder bestand en
met `off` of `0` rond de 150 tot 160 beelden per seconde, met `30` precies
30,4, met een lus van 50 ms per beeld 19,2 (geen extra rem), en live wisselen
werkt binnen een seconde. Het nieuwste glibc-symbool is `GLIBC_2.38`; de
speler heeft 2.39. `test_data_bundle.py` slaagt in de container (78 tests,
8 overgeslagen). Op macOS falen er 10, ook zonder deze wijziging.

**Op de speler gezet, 28-12-2026, zonder herstart:**

- `libenginex-framecap.so` in `/data/enginex/bundle/lib/`
- `framecap.conf` op `30`
- regel 802 van `/data/enginex/bundle/boot-activate.sh` vervangen door de nieuwe
  regel uit `BOOT_ACTIVATE`. Het origineel staat ernaast als
  `boot-activate.sh.voor-framecap`.

Een proef met dezelfde shell op de speler gaf:
`ENGINEX_UI_HOOK=/data/enginex/bundle/lib/libengine-ui-hook.so:/data/enginex/bundle/lib/libenginex-framecap.so`.
De bibliotheek laadt met de libc van de speler (`LD_PRELOAD=... /bin/true`).
Hij werkt pas na de volgende start van de speler, als `boot-activate.sh` de
drop-in in `/run` opnieuw schrijft. In Engine zelf is hij dus nog niet gezien.

Terug zonder herstart: `echo 0 > /data/enginex/framecap.conf`. Helemaal
eruit: `boot-activate.sh.voor-framecap` terugzetten en de `.so` weghalen.
Een nieuw bundel zonder framecap ruimt beide op, want het vervangt `bundle/`.

## Nog onbekend, in volgorde van belang

1. Of de speler het bundel bij het opstarten activeert en Engine met de pack
   start. De maker test dat in een sandbox met `test_sclive4_bootstrap.sh`
   (vraagt de privileged buildhost-container); hier niet gedraaid.
2. Wat de eerste installatie op de SC Live 4 precies wist.
3. Waar de countdown-capsule en de markers op het scherm van de SC Live 4
   staan en of ze leesbaar zijn.
4. Of de vooraf gebouwde hooks in de repo bij commit `0a60b5eb` horen. De
   buildhost-README zegt dat de container ze byte voor byte namaakt en dat
   `tests/test_rootfs_overlay.sh` dat controleert; die test is hier niet
   gedraaid.
5. Of de QML uit de SC5000-image byte voor byte gelijk is aan die uit de
   SCLIVE4-image. Voor de pack maakt het niet uit: alle ankers passen.
