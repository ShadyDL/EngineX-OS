#!/bin/sh
# Measure Instant Stems on a deck from the compute host, read-only on the deck.
#
#   sh tools/fork/measure-instant-stems.sh start   # before loading tracks
#   sh tools/fork/measure-instant-stems.sh stop    # after: prints the report
#   sh tools/fork/measure-instant-stems.sh         # one snapshot, no baseline
#
# The deck side only reads (cat, ls, date, journalctl) over SSH with a key. The compute
# host side reads the service log; enginex-stemsd writes one "segment:" line per request.
# Nothing here needs root or the web console code.
set -eu

DECK=${DECK:-root@192.168.2.21}
KEY=${KEY:-$HOME/.ssh/id_ed25519_sclive4}
LOG=${STEMSD_LOG:-$HOME/.enginex-stems/stemsd.log}
BASE=${BASELINE:-$HOME/.enginex-stems/measure-baseline}
mode=${1:-snapshot}

deck() { ssh -i "$KEY" -o IdentitiesOnly=yes -o BatchMode=yes -o ConnectTimeout=8 "$DECK" "$1"; }
field() { printf '%s\n' "$2" | sed -n "s/^$1=//p" | head -n 1; }
segments() { [ -f "$LOG" ] && grep -c ' segment: n=' "$LOG" || true; }

now_deck=$(deck 'date "+%Y-%m-%d %H:%M:%S"')
xr=$(deck 'cat /run/enginex/audio-xruns 2>/dev/null || true')
xruns=$(field xruns "$xr"); xruns=${xruns:-0}
errlines=$(deck 'cat /data/enginex/state/error-log.txt 2>/dev/null | wc -l')
seg=$(segments); seg=${seg:-0}

if [ "$mode" = start ]; then
  mkdir -p "$(dirname "$BASE")"
  printf 'deck_time=%s\nxruns=%s\nengine_pid=%s\nerrlines=%s\nsegments=%s\n' \
    "$now_deck" "$xruns" "$(field pid "$xr")" "$errlines" "$seg" > "$BASE"
  echo "baseline at deck time $now_deck: xruns=$xruns error-log lines=$errlines segment requests=$seg"
  exit 0
fi

since=""; b_xruns=""; b_pid=""; b_err=0; b_seg=0
if [ "$mode" = stop ] && [ -f "$BASE" ]; then
  b=$(cat "$BASE")
  since=$(field deck_time "$b"); b_xruns=$(field xruns "$b"); b_pid=$(field engine_pid "$b")
  b_err=$(field errlines "$b"); b_seg=$(field segments "$b")
fi

echo "== Instant Stems measurement"
echo "deck:          $(deck 'cat /data/enginex/bundle/version.txt 2>/dev/null; tr -d "\0" < /proc/device-tree/compatible 2>/dev/null | cut -c1-40')" | tr '\n' ' '; echo
echo "deck time:     ${since:+$since -> }$now_deck"
echo "switch:        $(deck 'cat /data/enginex/state/instant-stems.json 2>/dev/null || echo "(never set: off)"')"

echo
echo "== rings in /dev/shm (one file per deck that holds a track)"
deck 'ls -l /dev/shm/ 2>/dev/null | grep "enginex-live-stems-.*-d[0-9]*-.*\.shm" || true' |
  awk '{ n=split($NF, p, "-"); d=p[n-1]; sub(/^d/, "", d); c[d]++; s[d]=$5 }
       END { t=0; for (d = 1; d <= 4; d++) { if (c[d]) { printf "deck %d: %d file, %.1f MiB\n", d, c[d], s[d]/1048576; t+=s[d] } else printf "deck %d: none\n", d }
             printf "total: %.1f MiB of the 48 MiB budget\n", t/1048576 }'

echo
echo "== index (/dev/shm/enginex-live-stems-index, what the audio hook reads)"
deck 'cat /dev/shm/enginex-live-stems-index 2>/dev/null || true' | python3 -I -c '
import struct, sys
b = sys.stdin.buffer.read()
if len(b) < 4 * 320:
    print("no index: Instant Stems has not run since boot")
for d in range(len(b) // 320):
    e = b[d * 320:(d + 1) * 320]
    active, = struct.unpack_from("<I", e, 4)
    gen, frames = struct.unpack_from("<QQ", e, 8)
    rate, ch = struct.unpack_from("<II", e, 24)
    if not active:
        print("deck %d: not active" % (d + 1))
        continue
    secs = frames / rate if rate else 0
    print("deck %d: active, load %d, %d Hz, %d ch, track %d:%02d" % (d + 1, gen, rate, ch, secs // 60, secs % 60))
'

echo
echo "== audio xruns (/run/enginex/audio-xruns)"
echo "now:           xruns=$xruns ebadfd_recoveries=$(field ebadfd_recoveries "$xr") rate=$(field rate "$xr") engine_pid=$(field pid "$xr")"
if [ -n "$b_xruns" ]; then
  if [ "$b_pid" = "$(field pid "$xr")" ]; then
    echo "during run:    $((xruns - b_xruns)) new (was $b_xruns)"
  else
    echo "during run:    Engine restarted (pid $b_pid -> $(field pid "$xr")), the counter started again at 0"
  fi
fi

echo
echo "== memory cues per track load (journal)"
j=$(deck "journalctl -b --no-pager ${since:+--since '$since'} 2>/dev/null | grep 'EngineX memory cues' | sed 's/.*EngineX memory cues/memory cues/' | tail -n 12")
[ -n "$j" ] && echo "$j" || echo "none"

echo
echo "== waveform lines (journal): EQ on Waveform and Output Waveform, when switched on"
j=$(deck "journalctl -b --no-pager ${since:+--since '$since'} 2>/dev/null | grep -e 'EngineX band feedback' -e 'EngineX output waveform' | sed 's/.*EngineX /EngineX /' | tail -n 20")
[ -n "$j" ] && echo "$j" || echo "none"

echo
echo "== EngineX error log (/data/enginex/state/error-log.txt)"
echo "lines: $errlines${since:+ (was $b_err)}"
new=$((errlines - b_err))
if [ "$mode" = stop ] && [ "$new" -gt 0 ]; then deck "tail -n $new /data/enginex/state/error-log.txt"
elif [ "$mode" != stop ]; then deck 'tail -n 5 /data/enginex/state/error-log.txt 2>/dev/null || true'; fi

echo
echo "== segment requests on this computer ($LOG)"
if [ "$seg" = 0 ] && ! grep -q ' segment: n=' "$LOG" 2>/dev/null; then
  echo "no segment lines: the service predates the request log, or nothing was asked"
else
  tail -n +1 "$LOG" | grep ' segment: n=' | tail -n "$((seg - b_seg))" |
    awk '{ for (i = 1; i <= NF; i++) { split($i, kv, "="); v[kv[1]] = kv[2] }
           n++; st[v["status"]]++; ms += v["ms"]; if (v["ms"] > mx) mx = v["ms"]; by += v["bytes"]; from[v["from"]]++ }
         END { if (!n) { print "requests: 0"; exit }
               printf "requests: %d", n; for (s in st) printf ", status %s: %d", s, st[s]; printf "\n"
               printf "time per request: mean %d ms, max %d ms; %.1f MiB sent\n", ms / n, mx, by / 1048576
               for (f in from) printf "from %s: %d\n", f, from[f] }'
fi
