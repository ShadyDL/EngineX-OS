#!/bin/sh
# Test van de framecap onder qemu-arm, in de container enginex-armhf, vanuit de root van de repo.
set -eu
out=${OUT:-out/fork/framecap}
t=$(mktemp -d)
arm-linux-gnueabihf-gcc -O2 -shared -fPIC -o "$t/libEGL.so" tools/framecap/test/fake_egl.c
arm-linux-gnueabihf-gcc -O2 -o "$t/render_loop" tools/framecap/test/render_loop.c -L"$t" -lEGL -Wl,-rpath,"$t"
run() { qemu-arm -L / -E ENGINEX_FRAMECAP_CONF="$t/conf" -E ENGINEX_FRAMECAP_STATS="$t/stats" \
    -E LD_PRELOAD="$PWD/$out/libenginex-framecap.so" "$t/render_loop" "$@" 2>>"$t/log" | sed 's/fps=//'; }
fail() { echo "FOUT: $*"; cat "$t/log"; exit 1; }
between() { awk -v x="$1" -v lo="$2" -v hi="$3" 'BEGIN { exit !(x >= lo && x <= hi) }'; }

# 1. Geen bestand: geen rem. 5 ms per beeld geeft rond de 190 beelden per seconde.
rm -f "$t/conf"; f=$(run 5 2); echo "geen bestand: $f fps"; between "$f" 120 210 || fail "zonder bestand geremd"
# 2. Op 30: rond de 30, ook al kan de lus veel sneller.
echo 30 > "$t/conf"; f=$(run 5 3); echo "30: $f fps"; between "$f" 27 33 || fail "30 niet gehaald"
# 3. Een beeld dat langer duurt dan de rem wacht niet extra: 50 ms per beeld blijft rond de 20.
f=$(run 50 3); echo "30, trage lus: $f fps"; between "$f" 17 21 || fail "trage lus extra geremd"
# 4. Uit: "off" en "0" remmen niet.
echo off > "$t/conf"; f=$(run 5 2); echo "off: $f fps"; between "$f" 120 210 || fail "off remt"
echo 0 > "$t/conf"; f=$(run 5 2); echo "0: $f fps"; between "$f" 120 210 || fail "0 remt"
# 5. Live wisselen: na 2 s naar 30, binnen een seconde zichtbaar. 6 s: 2 s vrij, 4 s op 30.
echo 0 > "$t/conf"; (sleep 2; echo 30 > "$t/conf") & f=$(run 5 6); wait
echo "live van 0 naar 30: $f fps gemiddeld"; between "$f" 60 110 || fail "live wissel werkt niet"
# 6. De statistiek: een regel met cap=30 en de velden.
echo 30 > "$t/conf"; run 5 6 >/dev/null
cat "$t/stats"; grep -Eq '^time=[0-9]+ cap=30 frames=[0-9]+ fps=[0-9.]+ v1=[0-9]+ v2=[0-9]+ v3=[0-9]+ v4=[0-9]+ max_ms=[0-9.]+ slept_ms=[0-9]+$' "$t/stats" || fail "statistiek"
echo "alles goed"
rm -rf "$t"
