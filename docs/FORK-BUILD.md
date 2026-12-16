# Zelf bouwen uit deze fork, voor de SC Live 4

Stand: 16-12-2026, branch `memory-cues`, basis `0a60b5eb` (EngineX OS 5.4.0.3).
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
| UI pack (`packs.tar.gz`, met de memory cue-markers en de countdown) | `tools/ui-mod/build_packs.py --qrc <stock-QML>` | het bouwen zelf is licht (Python); de stock-QML eruit halen is zwaar, zie hieronder |
| stock-QML (`qrc`) | `tools/ui-mod/extract_qrc.py` uit een officiële image | zwaar: vraagt `debugfs`, `qemu-arm` en een armhf-compiler, dus de container |
| opstartscherm (`splash.png`) | `tools/splash/splash_tool.py` uit de stock-splash | niet nodig: zonder `--splash` neemt `build_packs.py` de vaste `docs/assets/boot-splash-enginex.png` (gelezen, regel 21087) |
| `fsck.hfsplus`, `lklfuse`, `apfs-fuse` (HFS+- en APFS-sticks) | gebouwd uit bronnen in de container | zwaar, en **optioneel** voor het bundel (`build()` slaat ze over als ze ontbreken; alleen `build-release.sh` eist `--require-lklfuse`) |
| `enginex-aacenc`, `enginex-avdec` (SHOUTcast-stream, extra decoders) | `tools/aacenc/build.sh`, `tools/avdec/build.sh`, armhf C | zwaar (container), optioneel |
| het bundel zelf | `tools/az01-packer/build-data-bundle.py` | licht (Python, een paar seconden volgens de opzet; niet gedraaid) |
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

### 2. De stock-QML uit de officiële image halen (zwaar, niet gedaan)

```sh
sh tools/buildhost/run.sh 'arm-linux-gnueabihf-gcc -O2 -shared -fPIC \
    -o /work/qrc_dump.so tools/ui-mod/qrc_dump.c -ldl && \
  python3 -I tools/ui-mod/extract_qrc.py --image /work/fw/SCLIVE4-5.4.0-Update.img \
    --preload /work/qrc_dump.so --out /work/qrc'
```

`extract_qrc.py` start het echte Engine-programma uit de image onder
`qemu-arm` met een preload die elke `qRegisterResourceData` afvangt. Daarvoor
is de container van `tools/buildhost/` nodig (Debian trixie arm64, armhf GCC,
`debugfs`, `qemu-user`). `run.sh` bouwt die image bij de eerste aanroep en
start hem `--privileged`. De officiële image moet eerst in het volume `/work`
gezet worden; `fetch-lab.sh` haalt hem anders van de CDN van inMusic, samen
met ongeveer 14 GB aan andere images die wij niet nodig hebben. Gebruik dus
niet `fetch-lab.sh` maar kopieer onze ene image.

Onbekend, pas te meten bij het draaien:
- hoe groot de container-image wordt (de Dockerfile installeert twee
  kruiscompilers, cmake, meson, Node, NumPy en SciPy; reken op enkele GB);
- of de QML uit de SCLIVE4-image dezelfde boom geeft als die uit de
  SC5000-image. De maker haalt de QML altijd uit `SC5000-<basis>-Update.img`
  en gebruikt die voor alle modellen (`build-release.sh`, `fetch-lab.sh` regel
  118). Die image hebben wij niet. Wijkt de boom af, dan meldt `build_packs.py`
  dat een anker niet precies één keer voorkomt, en dan halen we de SC5000-image
  op bij de CDN (`public.inmusiccdn.com`, de URL staat in `fetch-lab.sh`).

Dit is een eenmalige stap: de uitgepakte `qrc` verandert pas bij een nieuwe
Engine-versie. Bewaar hem buiten de worktree.

### 3. De UI pack bouwen (licht zodra stap 2 er is, niet gedaan)

```sh
python3 tools/ui-mod/build_packs.py --qrc <qrc> --out <uit>/packs
```

Dit is de stap waar alle aannames over de stock-QML uit de memory cue-patch
voor het eerst getoetst worden: elk anker moet precies één keer voorkomen,
anders stopt de build met het bestand en het anker erbij. `build-release.sh`
geeft ook `--release --splash <png>` mee. Beide kunnen weg: zonder `--splash`
neemt de pack het vaste plaatje uit `docs/assets/`, en zonder `--release` staat
de build-tag in de UI.

### 4. Het bundel maken (licht, niet gedaan)

```sh
python3 tools/az01-packer/build-data-bundle.py 5.4.0.3 --prefix SCLIVE4 \
  --suite <uit>/enginex-suite \
  --hook rootfs-overlay/etc/enginex/libengine-ui-hook.so \
  --edisksd-hook rootfs-overlay/etc/enginex/libedisksd-hook.so \
  --ui-packs <uit>/packs.tar.gz --out <nieuwe map>
```

De versie moet uit 3 tot 5 getallen met punten bestaan. Houd `5.4.0.3` aan
zolang we op die basis zitten, zie "Updates" hieronder voor waarom niet hoger
of lager. Uit komt de `.tar.gz`, de `…-Update.img`, een `SHA256SUMS.txt`
zonder handtekening en drie host-scripts.

Onbekend: of `build-data-bundle.py` de versie in de naam van de hook of de
suite controleert tegen iets wat wij niet hebben. De functie `build()` leest
ELF-koppen (armhf tegen arm64) en weigert een verkeerde architectuur.

### 5. De installer bouwen (licht, gemeten)

```sh
CGO_ENABLED=0 go build -trimpath -ldflags "-X main.installerVersion=fork" \
  -o <uit>/enginex-installer ./cmd/enginex-installer
```

Gebouwd op 16-12-2026 voor macOS arm64: 12,8 MB. Alleen gecompileerd, niet
gestart. `tools/az01-packer/build-installer.sh` doet hetzelfde voor vier
platforms en pakt er de Python-hulpjes en `enginex-stemsd` bij; voor eigen
gebruik op één Mac is de losse binary genoeg, mits `az01_packer.py`,
`legacy_names.py`, `host-install-userdata.py` en `host-install-fastboot.sh`
uit `tools/az01-packer/` ernaast liggen (gelezen in `build-installer.sh`;
welke daarvan de SC Live 4-route echt aanroept is onbekend).

### 6. Installeren (niet gedaan, hoort bij de eigenaar)

Eerste keer, op een speler met officiële Engine OS 5.4.0:

```sh
./enginex-installer --bundle <map>/SCLIVE4-5.4.0.3-EngineX-OS-…-Update.img
```

De installer kent drie wegen (gelezen: kop van `cmd/enginex-installer/main.go`):
SSH over het netwerk als dat openstaat, anders fastboot over USB (de speler in
Firmware Update Mode, USB-id `15e4:d012` voor JP21), en een derde voor de
64-bit modellen. Volgens de README **wist de eerste USB-ontgrendeling de
interne opslag** van de speler. Wat dat op een SC Live 4 precies raakt
(instellingen, wifi, ingelogde diensten) is onbekend en moet de eigenaar
weten voor hij begint.

Daarna kan een nieuwe build vanaf een USB-stick: het `…-Update.img` in de root
van een FAT32/exFAT-stick, en op de speler Instellingen, About / Update,
Update. (Gelezen: README sectie 3.)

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
- **De buildhost-container** (`tools/buildhost/`) is nodig voor: de stock-QML
  uitpakken, de hooks opnieuw bouwen na een wijziging in C, en de vijf
  optionele hulpjes. Hij draait `--privileged` en gebruikt het volume
  `enginex-buildhost-work`. Op Apple Silicon loopt armhf-code via `qemu-arm`;
  de README van de buildhost noemt vier dingen die daardoor anders gaan
  (directory-offsets, mount-id's, statische testbinaries, fscrypt). Geen ervan
  raakt het uitpakken van de QML voor zover uit de tekst blijkt.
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

## Nog onbekend, in volgorde van belang

1. Of de QML uit de SCLIVE4-image genoeg is voor `build_packs.py`, of dat de
   SC5000-image nodig is.
2. Of elk anker van de memory cue-patch precies één keer voorkomt in de echte
   stock-QML. Blijkt bij stap 3.
3. Wat de eerste installatie op de SC Live 4 wist.
4. Hoe groot de buildhost-container wordt en hoe lang stap 2 duurt.
5. Of de vooraf gebouwde hooks in de repo bij commit `0a60b5eb` horen. De
   buildhost-README zegt dat de container ze byte voor byte namaakt en dat
   `tests/test_rootfs_overlay.sh` dat controleert; die test is hier niet
   gedraaid.
