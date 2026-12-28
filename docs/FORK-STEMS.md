# Stems via de laptop, en realtime stems (#197)

Stand: 16-12-2026, branch `memory-cues` (sinds 28-12 `main`). De SC Live 4 draait het eigen bundel
uit `docs/FORK-BUILD.md`. Bij elke bewering staat of ze **gemeten** is (op de
laptop gedraaid), **gelezen** (uit de code) of **niet gecontroleerd**.

## Kort

- De rekenservice draait op de laptop en is snel genoeg voor realtime: een
  segment van 4 s met 1 s context per kant kost ongeveer 0,15 s (gemeten).
- Gewone stems via de laptop kan de eigenaar aanzetten op het scherm van de
  speler of in de webconsole.
- **Realtime stems heeft geen knop**, niet op de speler en niet in de
  webconsole van deze commit. Het gaat aan met één POST vanuit de ingelogde
  browser.
- **Realtime stems werkt met het eerste bundel (`fork ccda8266`) alleen voor
  16-bit WAV.** Het tweede bundel (`fork 9b046137`) heeft `enginex-avdec` en
  leest ook AIFF, MP3, FLAC, AAC, ALAC en Ogg. Het staat klaar maar is nog niet
  op de speler gezet. Zie "Het bundel met `enginex-avdec`".

## Wat er draait

Eén proces op de laptop, `enginex-stemsd`, gebouwd uit de fork voor
darwin/arm64. Het start zelf de Python-worker (`tools/stems/worker.py`), en
voor realtime een tweede exemplaar met `--segment-server`
(`internal/stems/live_backend.go` regel 349). Voor realtime is dus geen aparte
vlag of tweede service nodig: een neurale backend biedt het vanzelf aan
(`"realtime": true, "realtime_protocol": 1` in `/healthz`).

| poort | wat |
| --- | --- |
| TCP 17890, op alle interfaces | de service zelf: `/healthz`, `/v1/engine` (gewone stems), `/v1/stems/segment` (realtime) |
| UDP 17891 | antwoordt op de zoekvraag `ENGINEX_STEMS_DISCOVER_V1` van de speler |
| UDP 5353 | mDNS, dienst `_enginex-stems._tcp.local.` |

**Toegangscontrole:** er is geen wachtwoord. Zonder token laat de service
alleen aanvragers met een LAN-adres toe en weigert de rest met "LAN only"
(`Backend.ServeHTTP` in `internal/stems/stems.go`). Iedereen op hetzelfde
netwerk kan dus audio laten scheiden; meer kan er niet mee. Er draait geen
tunnel, geen Cloudflare en geen relay: `--with-tunnel` is niet gebruikt en
`start.sh` zet `ENGINEX_WITH_TUNNEL=0`.

De macOS-firewall stond uit toen dit gemeten werd. Staat hij aan, dan moet
`enginex-stemsd` inkomende verbindingen mogen aannemen.

## Starten en stoppen

```sh
sh ~/Development/Ik/EngineX-OS-memory-cues/out/fork/stems/start.sh
sh ~/Development/Ik/EngineX-OS-memory-cues/out/fork/stems/stop.sh
tail -f ~/.enginex-stems/stemsd.log
```

`start.sh` roept `tools/stems/run-home-worker.sh --engine mlx demucs` aan met
`ENGINEX_STEMSD` op de eigen binary. Het proces blijft draaien na het sluiten
van de terminal, maar niet na een herstart van de laptop, en niet terwijl de
laptop slaapt: dan valt de speler terug op zijn eigen masker.

`out/` staat in `.gitignore`. De binary opnieuw bouwen:

```sh
CGO_ENABLED=0 go build -trimpath -o out/fork/stems/enginex-stemsd ./cmd/enginex-stemsd
```

## Wat er geïnstalleerd is en waarvandaan

| wat | bron | grootte |
| --- | --- | --- |
| venv `~/.enginex-stems/venv` (Python 3.13) met `demucs-mlx` 1.6.1, `mlx` 0.32.5, `mlx-metal`, `mlx-audio-io`, `mlx-spectro`, `numpy`, `scipy`, `av`, `tqdm`, `packaging` | PyPI | 439 MB |
| modelgewichten `~/.cache/demucs-mlx/htdemucs.safetensors` | `huggingface.co/ssmall256/demucs-mlx` | 161 MB |

Samen 600 MB. Geen PyTorch: de MLX-route heeft het niet nodig. De gewichten
komen uit de Hugging Face-repo van de maker van het pakket `demucs-mlx`, niet
van Meta zelf; het pakket controleert ze na het ophalen
(`htdemucs.safetensors.verified.json`).

De venv is met Python 3.13 gemaakt en niet met de standaard `python3` van de
laptop (3.15): voor 3.15 bestaat er nog geen wheel van `mlx-audio-io`.
`run-home-worker.sh` maakt alleen een venv als er geen is, dus hij gebruikt
deze.

## Gemeten op 16-12-2026

- `/healthz`: `{"backend":"htdemucs","realtime":true,"realtime_protocol":1,"sessions":2,"busy":false,…}`.
- UDP 17891: een broadcast naar `192.168.2.255` krijgt antwoord
  `{"service":"enginex-stemsd","version":2,"port":17890,"backend":"htdemucs","hostname":"mac.home","realtime":true,"realtime_protocol":1}`.
- mDNS: het log zegt "answering mDNS for _enginex-stems._tcp.local.", maar
  `dns-sd -B` op dezelfde laptop liet niets zien. Niet bevestigd.
- Realtime-segmenten, zes achter elkaar, elk 4 s kern met 1 s context aan
  beide kanten, 44,1 kHz stereo, precies zoals de planner op de speler ze
  stuurt (`EncodeLiveSegmentRequest`, POST naar `/v1/stems/segment`):
  2,31 s, 4,23 s, daarna 0,151 s, 0,150 s, 0,153 s en 0,147 s. De eerste twee
  zijn het opwarmen van het model. Daarna rekent de laptop ruim 25 keer sneller
  dan realtime. Het antwoord bevat 3 stems en is 2,1 MB per segment; de
  aanvraag is 1,1 MB.

De proef liep over het eigen adres van de laptop. Over wifi komt de overdracht
van 1,1 MB heen en 2,1 MB terug erbij; dat is niet gemeten.

## Wat de eigenaar doet

De laptop is `192.168.2.43`, de speler `192.168.2.21`, zelfde netwerk.

### a. Gewone stems via de laptop

1. Zorg dat de service draait (`start.sh`) en de laptop wakker is.
2. Op de speler: Settings, Services, Stems Processing, kies **LAN Computer**.
   Of in de webconsole (`http://192.168.2.21:8080/`): de instelling "Stems
   processing", keuze "LAN Computer".
3. Laad een nummer en vraag stems aan zoals altijd. De wachttijd hoort van
   minuten naar seconden te gaan.
4. Controle op de laptop: in `~/.enginex-stems/stemsd.log` verschijnt per
   render een regel die met `render:` begint.

### b. Realtime stems

1. Doe eerst stap a: realtime weigert zolang Stems Processing op Official
   (Engine) of On Deck staat (`liveStemsRendererSnapshot`, antwoord
   `external_compute_required`). "Auto" kan ook, mits de speler de laptop
   gevonden heeft; "LAN Computer" is eenduidig.
2. Open de webconsole in Safari, ingelogd. Open de console van Safari
   (Ontwikkel, Toon JavaScript-console) en plak:

   ```js
   fetch('/api/stems/live/config',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({enabled:true})}).then(r=>r.json()).then(console.log)
   ```

   Goed is `{ok: true}`. `{error: "external_compute_required"}` betekent dat
   de speler de laptop niet als online realtime-rekenaar ziet;
   `console_auth_required` dat de browser niet ingelogd is.
3. Kijk naar de stand:

   ```js
   fetch('/api/stems/live/status').then(r=>r.json()).then(console.log)
   ```

   - `enabled: true`: de instelling staat aan (ze wordt bewaard in
     `instant-stems.json` en overleeft een herstart).
   - `target: "lan"`, `externalComputeOnline: true`, `backend: "htdemucs"`,
     `endpoint: "http://192.168.2.43:17890"`: de speler heeft de laptop.
   - `decks`, per deck: `active: true` zodra er een nummer geladen is,
     `segmentsDone` loopt op naar `segmentsTotal`, `progress` naar 1,
     `readyRanges` vult zich, `lastError` is leeg.
     `lastError: "segment_unavailable"` betekent dat een segment mislukte.
4. Laad een nummer en gebruik de stems-pads of de stems-EQ direct, zonder te
   wachten op een render.
5. Uitzetten: dezelfde regel als in stap 2 met `enabled:false`.

Er is geen knop voor. De test
`TestIndexHTMLContainsInstantStemsControlAndRoutes` verwacht in `index.html`
een rij `instantStemsRow`, maar die staat er niet; die test is op de basis
`0a60b5eb` al rood. Op het scherm van de speler is er ook geen schakelaar
(niets in `tools/ui-mod/build_packs.py`).

## Het bundel met `enginex-avdec`

De speler leest voor realtime stems zelf stukjes audio uit het bestand. Voor
PCM16-WAV kan hij dat zonder hulp; voor elk ander formaat roept hij
`enginex-avdec` aan, en vindt hij dat niet, dan zoekt hij `ffprobe` en
`ffmpeg`, die de speler niet heeft (`internal/stems/live_reader.go`,
`NewMultiFormatSliceOpener`). In het eerste bundel ontbrak het hulpje.

Het tweede bundel heeft het: `out/fork/bundle/fork-9b046137/`
`SCLIVE4-5.4.0.3-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img`, 15.922.899 bytes,
SHA-256 `1e8e9b13780a46da76e9a69555dbec5ea08eaeadc1e58f9c30050e2652d73b60`.
Hoe het gebouwd is staat in `FORK-BUILD.md` stap 4b en 4, hoe het op de speler
komt onder "Bijwerken vanaf een stick".

Formaten, gemeten met de bibliotheken uit de officiële SC Live 4-image onder
`qemu-arm` (probe en een slice van 4 s, zoals realtime stems ze vraagt): WAV,
AIFF 16-bit, AIFF 24-bit, MP3, FLAC, AAC in .m4a, ALAC in .m4a, Ogg Vorbis en
Ogg Opus. Alle negen goed. Gelezen en niet gemeten: dat de speler het hulpje
in `/data/enginex/bin/` vindt (`pkg/analyzer/avdec.go`).

Niet vastgesteld is of realtime stems een Spotify-nummer überhaupt aanbiedt.
De decoder leest Ogg Vorbis, maar of de bestanden in de Spotify-cache gewone
Ogg-bestanden zijn en of de speler ze aan realtime stems geeft, is niet
nagegaan.

## De schakelaar Instant Stems (bundel `fork e49d0dee`)

Staat standaard uit en blijft bewaard in `instant-stems.json` zodra hij één keer aan is gezet.

- Webconsole: de rij "Instant Stems" onder "Stems Processing". Weigert de speler omdat er geen
  rekencomputer online is, dan springt het vinkje terug en staat de reden eronder.
- Speler: Settings, Services, "Instant Stems", alleen zichtbaar als Stems Processing op Auto, LAN
  Computer of Server staat. De rij schrijft `instantStems=0|1` naar de instellingenroute.
  Weigert de speler, dan springt de rij bij de volgende keer lezen terug; een melding is er daar niet.
- De POST uit stap b hierboven is niet meer nodig.

**Hoeveel decks.** Het gedeelde geheugen is 48 MiB. Met 16 slots per deck past er één deck
in; het tweede krijgt "live shared memory budget exhausted". Sinds bundel 5.4.0.3.101 komt
de code uit de upstream-PR (#197): `stems.LiveSlotsForDecks` kiest de grootste ring waarmee
elk deck van het model er een krijgt. Een speler met vier decks (ook de SC Live 4) krijgt 4
slots per deck, een speler met twee decks 8. De prijs bij vier decks is dat er per deck drie
segmenten vooruit klaar staan (ongeveer 16 seconden) in plaats van vijftien.

**Aanvragen tellen op de laptop.** `enginex-stemsd` schrijft per realtime-aanvraag een regel
`segment: n= from= status= bytes= ms=` in `~/.enginex-stems/stemsd.log`.
`tools/fork/measure-instant-stems.sh` telt ze.

## Niet gecontroleerd

- Alles op de speler: of hij de laptop vindt, of gewone stems via het LAN
  renderen, of realtime aangaat en of je het hoort. De webconsole vraagt de
  code van de eigenaar en die is niet gebruikt.
- Realtime stems op een echt AIFF- of MP3-nummer op de speler. De decoder is
  gemeten op een geëmuleerde processor met een testtoon.
- Of gewone stems via de laptop iets missen zonder `enginex-aacenc`. De laptop codeert het resultaat zelf (PyAV is
  geïnstalleerd, `/healthz` meldt `aac2`).
- De snelheid van een segment over wifi.
- mDNS vanaf een ander apparaat.
- Geluidskwaliteit en de timing van de overgang tussen segmenten.

De hook op de speler heeft de realtime-code wel: in de meegeleverde
`libengine-ui-hook.so` staan "live stems hooks installed" en
`/dev/shm/enginex-live-stems-index`, en de binary en de bron zijn in dezelfde
commit vastgelegd (gemeten met `strings` en `git log`).
