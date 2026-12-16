#!/usr/bin/env python3
"""Output Waveform: the deck overview drawn from the track's band peaks, scaled by the channel EQ."""

from __future__ import annotations

import os
import re
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import test_shadow_loops as loops

bp = loops.bp
SOURCE = Path(bp.__file__).read_text(encoding="utf-8")
NODE = shutil.which("node")
# The stock 5.4.0 QML tree: the firmware fixture of the other pack tests, or QRC=<dir>.
QRC = Path(os.environ.get("QRC") or Path(os.environ.get("ENGINEX_LAB", "/root/build/sc5000-lab")) / "5.4.0" / "qrc")
OVERVIEW = "Skins/Embedded/Views/Common/WaveformOverview/WaveformOverview.qml"


def _main_functions() -> str:
    """The functions of OUTPUT_WAVE_MAIN as plain JavaScript."""
    funcs = []
    for m in re.finditer(r"(?m)^\tfunction \w+\([^\n]*\) \{", bp.OUTPUT_WAVE_MAIN):
        funcs.append(bp.OUTPUT_WAVE_MAIN[m.start() : bp.OUTPUT_WAVE_MAIN.index("\n\t}", m.end()) + 3])
    return "\n".join(funcs)


class OutputWaveformTest(unittest.TestCase):
    def test_layer_sits_behind_the_container_and_only_hides_the_native_view(self):
        layer = bp.OUTPUT_WAVE_OVERVIEW
        self.assertEqual(layer.count('objectName: "Deck_WaveformOverview_OutputWaveform"'), 1)
        self.assertEqual(layer.count("z: -1\n"), 2)  # the layer and the played part
        self.assertIn("anchors.fill: overview\n", layer)
        # no peaks or the switch off: not visible, reads no knob, leaves Engine's view alone
        self.assertIn("root.scOutputWave && root.scBandPeaksOf && overview.visible ? root.scBandPeaksOf(waveformOverview.deckIndex) : null\n", layer)
        self.assertIn("visible: peaks !== null\n", layer)
        for i, band in enumerate(("High", "Mid", "Low")):
            self.assertIn(f"amp{band}: peaks ? root.scBandAmp(waveformOverview.deckIndex, {i}) : 1\n", layer)
            self.assertIn(f"onAmp{band}Changed: requestPaint()\n", layer)
        self.assertIn('Binding { target: overview; property: "opacity"; value: 0; when: scBandLayer.visible; restoreMode: Binding.RestoreBindingOrValue }', layer)
        # the native view keeps its geometry (OverviewFullButterflyScaleTest) and nothing polls
        for ours in ("transform", "clip:", "bottomMargin", "Timer"):
            self.assertNotIn(ours, layer)

    def test_patch_anchor_is_the_memory_cue_patch_output(self):
        patched = loops._apply_patches(OVERVIEW, loops.STOCK_WAVEFORM_OVERVIEW_QML)
        self.assertEqual(patched.count("Canvas {"), 1)
        self.assertLess(patched.index("id: scBandLayer"), patched.index("Deck_WaveformOverview_MemoryCueMarker"))

    def test_switch_is_off_by_default(self):
        self.assertEqual(SOURCE.count("\tproperty bool scOutputWave: false\n"), 1)
        self.assertNotIn("scOutputWave: true", SOURCE)
        self.assertNotIn("scOutputWave = true", SOURCE)
        self.assertEqual(SOURCE.count("\t\t\tscOutputWave = !!v.outputWaveform\n"), 1)
        self.assertEqual(SOURCE.count('\t\t\telse if (key === "outputWaveform") scOutputWave = on\n'), 1)
        entries = bp.VIEW_ENTRIES
        row = entries.index('text: "Output Waveform"')
        self.assertEqual(entries.count('text: "Output Waveform"'), 1)
        block = entries[row : entries.index("},", row)]
        self.assertIn("checkedExternally: !!root.scOutputWave", block)
        self.assertIn('onClicked: root.scCall("outputWaveform=" + (root.scOutputWave ? 0 : 1))', block)
        rows = [l.split("\t") for l in (Path(bp.__file__).parent / "i18n.tsv").read_text(encoding="utf-8").splitlines()]
        row = [r for r in rows if r[0] == "Output Waveform"]
        self.assertEqual(len(row), 1)
        self.assertTrue(len(row[0]) == 4 and all(row[0]))

    @unittest.skipUnless(NODE, "node required for the QML function checks")
    def test_peaks_load_once_per_track_and_only_with_the_switch_on(self):
        script = r"""
const assert = require('node:assert/strict');
const calls = [], pending = [], warned = [];
console.warn = m => warned.push(String(m));
class XMLHttpRequest {
  open(method, url) { this.method = method; this.url = url }
  send() { calls.push(this.method + " " + this.url); pending.push(this) }
  finish(status, body) { this.status = status; this.responseText = body; this.readyState = 4; this.onreadystatechange() }
}
let scOutputWave = false, scBandPeaks = {}, scBandPeakRequests = {}, scOutputWavePaths = {};
const scBandPaint = {paints: 0, ms: 0, max: 0}, scBandPaintLog = {running: false, started: 0, start() { this.started++; this.running = true }};
const props = {};
function scTr(p) { return props[p] || null }
const root = { get scBandPeakRequests() { return scBandPeakRequests } };
""" + _main_functions() + r"""
const reply = JSON.stringify({version: 1, bins: 3, low: [10, 200, 0], mid: [20, 100, 250], high: [30, 50, 1], source: "engine"});

// Off: a loaded track asks nothing.
scOutputWaveTrack(1, "/media/STICK/a b.mp3");
assert.equal(calls.length, 0);
assert.equal(scBandPeaksOf(1), null);

// Switched on: the loaded track is fetched, once.
scOutputWave = true; scOutputWaveSync();
scOutputWaveTrack(1, "/media/STICK/a b.mp3");
assert.deepEqual(calls, ["GET http://127.0.0.1:8080/v1/enginex/band-peaks?path=%2Fmedia%2FSTICK%2Fa%20b.mp3"]);
pending.shift().finish(200, reply);
assert.deepEqual(scBandPeaksOf(1), {path: "/media/STICK/a b.mp3", bins: 3, top: 250, low: [10, 200, 0], mid: [20, 100, 250], high: [30, 50, 1]});
assert.deepEqual(warned, ["EngineX output waveform deck=1 status=200 bins=3"]);

// No peaks, a broken answer or a late answer for the last track: no picture.
scOutputWaveTrack(2, "/media/STICK/b.mp3");
pending.shift().finish(200, JSON.stringify({version: 1, bins: 0, low: [], mid: [], high: []}));
assert.equal(scBandPeaksOf(2), null);
scOutputWaveTrack(2, "/media/STICK/c.mp3");
pending.shift().finish(200, JSON.stringify({version: 1, bins: 3, low: [1], mid: [1, 2, 3], high: [1, 2, 3]}));
assert.equal(scBandPeaksOf(2), null);
scOutputWaveTrack(2, "/media/STICK/d.mp3");
const late = pending.shift();
scOutputWaveTrack(2, "/media/STICK/e.mp3");
late.finish(200, reply);
assert.equal(scBandPeaksOf(2), null);
pending.shift().finish(500, "");
assert.equal(scBandPeaksOf(2), null);

// A new track drops the old picture at once; unloading too.
scOutputWaveTrack(1, "/media/STICK/f.mp3");
assert.equal(scBandPeaksOf(1), null);
scOutputWaveTrack(1, "");

// Switched off: everything is dropped.
scOutputWaveTrack(1, "/media/STICK/a b.mp3");
pending.pop().finish(200, reply);
assert.notEqual(scBandPeaksOf(1), null);
scOutputWave = false; scOutputWaveSync();
assert.equal(scBandPeaksOf(1), null);

// The knob: square curve down to a kill, +6 dB at the top, 32 steps, stems mode untouched.
const level = (d, i, v) => props["/Engine/Mixer/Channel" + d + "/ChannelStrip/Level" + i] = {value: v};
assert.equal(scBandAmp(1, 2), 1);
const amps = [0, 0.25, 0.5, 0.75, 1].map(v => { level(1, 2, v); return +scBandAmp(1, 2).toFixed(3) });
assert.deepEqual(amps, [0, 0.25, 1, 1.413, 1.995]);
level(1, 2, 0.251); const a = scBandAmp(1, 2); level(1, 2, 0.26); assert.equal(scBandAmp(1, 2), a);
level(1, 0, NaN); assert.equal(scBandAmp(1, 0), 1);
level(2, 1, 0.1); props["/Engine/Mixer/Channel2/ChannelStrip/Mode"] = {index: 1};
assert.equal(scBandAmp(2, 1), 1);

// Drawing: one column per pixel, low then mid then high, mirrored or standing.
const ops = []; const ctx = { clearRect: (...a) => ops.push(["clear", ...a]), fillRect: (...a) => ops.push([ctx.fillStyle, ...a]) };
const p = {bins: 2, top: 200, low: [200, 100], mid: [100, 0], high: [50, 50]};
scBandDraw(ctx, 4, 100, p, [1, 0.5, 0], ["L", "M", "H"], true);
assert.deepEqual(ops, [["clear", 0, 0, 4, 100],
  ["L", 0, 0, 1, 100], ["L", 1, 0, 1, 100], ["L", 2, 25, 1, 50], ["L", 3, 25, 1, 50],
  ["M", 0, 37.5, 1, 25], ["M", 1, 37.5, 1, 25]]);
ops.length = 0;
scBandDraw(ctx, 2, 100, p, [2, 1, 1], ["L", "M", "H"], false);
assert.deepEqual(ops, [["clear", 0, 0, 2, 100], ["L", 0, 0, 1, 100], ["L", 1, 0, 1, 100], ["M", 0, 50, 1, 50], ["H", 0, 75, 1, 25], ["H", 1, 75, 1, 25]]);
ops.length = 0;
scBandDraw(ctx, 0, 100, p, [1, 1, 1], ["L", "M", "H"], true);
scBandDraw(ctx, 4, 100, null, [1, 1, 1], ["L", "M", "H"], true);
assert.equal(ops.filter(o => o[0] !== "clear").length, 0);

// The paint meter starts its one-second line once.
scBandPainted(3); scBandPainted(9);
assert.equal(scBandPaintLog.started, 1);
assert.equal(scBandPaintLine(scBandPaint), "EngineX output waveform paints=2 ms_avg=6.0 ms_max=9");
"""
        r = subprocess.run([NODE, "-e", script], capture_output=True, text=True)
        self.assertEqual(r.returncode, 0, r.stderr)

    @unittest.skipUnless((QRC / OVERVIEW).is_file(), f"stock QML not at {QRC}")
    def test_pack_builds_on_the_stock_overview(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp) / "packs"
            built = subprocess.run([sys.executable, bp.__file__, "--qrc", str(QRC), "--out", str(out)], capture_output=True, text=True)
            self.assertEqual(built.returncode, 0, built.stderr)
            overview = (out / "en" / OVERVIEW).read_text(encoding="utf-8")
            self.assertEqual(overview.count("id: scBandLayer"), 1)
            # the native view is still there, untouched
            self.assertEqual(overview.count('objectName: "Deck_WaveformOverview_WaveformOverviewView"'), 1)
            self.assertIn("bottomMargin: 7", overview)
            main = (out / "en" / "Skins/Embedded/EmbeddedMain.qml").read_text(encoding="utf-8")
            self.assertEqual(main.count("\tfunction scBandDraw(ctx, w, h, p, amps, colors, mirrored) {"), 1)
            self.assertEqual(main.count("root.scOutputWaveTrack(deckIdx, trackPath)"), 2)


if __name__ == "__main__":
    unittest.main()
