#!/usr/bin/env python3
"""Memory cue markers on the deck overview: the QML patch and the root functions behind it."""

from __future__ import annotations

import re
import shutil
import subprocess
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import test_shadow_loops as loops

bp = loops.bp
OVERVIEW = "Skins/Embedded/Views/Common/WaveformOverview/WaveformOverview.qml"


def _main_functions() -> str:
    """The functions of MEMORY_CUES_MAIN as plain JavaScript."""
    funcs = []
    for m in re.finditer(r"(?m)^\tfunction \w+\([^\n]*\) \{", bp.MEMORY_CUES_MAIN):
        funcs.append(bp.MEMORY_CUES_MAIN[m.start() : bp.MEMORY_CUES_MAIN.index("\n\t}", m.end()) + 3])
    return "\n".join(funcs)


class MemoryCueOverviewPatchTest(unittest.TestCase):
    def test_markers_are_a_second_repeater_beside_the_hot_cues(self):
        ov = loops._apply_patches(OVERVIEW, loops.STOCK_WAVEFORM_OVERVIEW_QML)
        self.assertEqual(ov.count('objectName: "Deck_WaveformOverview_MemoryCueMarker"'), 1)
        self.assertEqual(ov.count('objectName: "Deck_WaveformOverview_QuickCueMarker"'), 1)
        self.assertEqual(ov.count("{"), ov.count("}"))
        marker = ov.index("Deck_WaveformOverview_MemoryCueMarker")
        # In the overview's container, before the loop region and the stock hot cue Repeater.
        self.assertLess(ov.index("id: waveformOverviewContainer"), marker)
        self.assertLess(marker, ov.index('objectName: "Deck_WaveformOverview_ActiveLoop"'))
        self.assertLess(marker, ov.index("model: 8"))
        self.assertIn("root.scMemoryCuesOf(waveformOverview.deckIndex)", ov)
        self.assertIn("onClicked: root.scMemoryCueSeek(waveformOverview.deckIndex, parent.memoryCueTime)", ov)
        self.assertIn("root.scMemoryCueCanJump(waveformOverview.deckIndex)", ov)

    def test_overview_marker_is_a_flag_in_the_top_row_apart_from_a_hot_cue(self):
        ov = loops._apply_patches(OVERVIEW, loops.STOCK_WAVEFORM_OVERVIEW_QML)
        block = ov[ov.index("Deck_WaveformOverview_MemoryCueMarker") : ov.index("Deck_WaveformOverview_MemoryCueTouch")]
        # The flag hangs to the right of the cue's position, so a hot cue's line on the same sample does not cover it.
        self.assertIn("Rectangle { x: 2; y: 1; width: 8; height: 6; color: parent.markerColor }", block)
        self.assertIn("Rectangle { x: 0; width: 2; height: 10; color: parent.markerColor }", block)
        self.assertIn('property color markerColor: modelData.color ? modelData.color : "#ff3b30"', block)
        self.assertIn("z: 3", block)
        self.assertNotIn("model: 7", block)

    def test_scrolling_waveform_gets_engines_marker_per_memory_cue(self):
        wf = loops._apply_patches("Skins/Embedded/Views/Common/Waveform/Waveform.qml", loops.STOCK_WAVEFORM_QML)
        self.assertEqual(wf.count('objectName: "Deck_Waveform_MemoryCueMarker"'), 1)
        self.assertEqual(wf.count("{"), wf.count("}"))
        block = wf[wf.index("root.scMemoryCuesOf(waveformView.deckIndex)") : wf.index("property real currentLoopInPosition")]
        for line in (
            "QuickCueMarker {",
            "required property var modelData",
            "parent: waveformView",
            "samplePosition: waveformView.scSampleRate > 0 ? Math.round(modelData.timeMs * waveformView.scSampleRate / 1000) : 0",
            "exists: waveformView.scSampleRate > 0",
            'color: modelData.color ? modelData.color : "#ff3b30"',
            'name: waveformView.showCueAndLoopLabels && modelData.name ? modelData.name : ""',
        ):
            self.assertIn(line, block)
        self.assertLess(wf.index("readonly property real scSampleRate"), wf.index("Deck_Waveform_MemoryCueMarker"))

    def test_countdown_box_sits_on_the_deck_waveform(self):
        stock = (
            "Rectangle {\n    id: rotateableSlipWaveform\n    property bool showIndicator: true\n    property bool rotate: true\n"
            "    SlipWaveform {\n        id: slipWaveform\n    }\n\n    states: [\n    ]\n}\n"
        )
        out = bp.cue_count_host(stock)
        self.assertEqual(out.count('objectName: "EngineX_WaveformCueCountdown"'), 1)
        self.assertLess(out.index("EngineX_WaveformCueCountdown"), out.index("    states: ["))
        self.assertEqual(out.count("{"), out.count("}"))
        box = bp.CUE_COUNT_WAVEFORM
        # The same count as the header capsule, bound only while the waveform is on screen; hidden without a count.
        self.assertIn("root.scNextCueInfo(rotateableSlipWaveform.deckIndex, root.scCueTickFor(rotateableSlipWaveform.deckIndex))", box)
        self.assertIn("readonly property var info: rotateableSlipWaveform.visible && ", box)
        self.assertIn("visible: info !== null", box)
        self.assertIn("root.scCueCountdown", box)
        # Large: the count is 80% of a box of up to 44 px; name and colour come with it.
        self.assertIn("font.pixelSize: Math.round(scCueCountBox.height * 0.8)", box)
        self.assertIn("scCueCountBox.info.color", box)
        self.assertIn("scCueCountBox.info.label", box)
        # Under the deck label on a vertical waveform. No timer, nothing rotated or clipped.
        self.assertIn("rotateableSlipWaveform.rotate && rotateableSlipWaveform.showIndicator ? 34 : 4", box)
        for banned in ("Timer", "transform", "clip:", "rotation"):
            self.assertNotIn(banned, box)
        for broken in (stock.replace("    states: [\n", ""), stock.replace("id: rotateableSlipWaveform", "id: other")):
            with self.assertRaises(ValueError):
                bp.cue_count_host(broken)

    def test_patch_anchor_is_the_loop_region_patch_output(self):
        old_root = bp.ROOT
        try:
            bp.ROOT = "Skins/Embedded/"
            patches = bp.edits(False)[OVERVIEW]
        finally:
            bp.ROOT = old_root
        ours = [(old, new) for old, new in patches if "MemoryCueMarker" in new]
        self.assertEqual(len(ours), 1)
        old, new = ours[0]
        # Nothing new is asked of the stock file: the anchor is text an earlier patch wrote.
        self.assertTrue(any(old in earlier for _, earlier in patches[: patches.index(ours[0])]))
        self.assertTrue(new.startswith(old[: old.index("        Rectangle {")]))
        self.assertTrue(new.endswith(old[old.index("        Rectangle {") :]))

    def test_main_is_part_of_the_root_and_registers_no_timer(self):
        self.assertIn("\tproperty var scMemoryCues: ({})", bp.MEMORY_CUES_MAIN)
        self.assertNotIn("Timer {", bp.MEMORY_CUES_MAIN)
        self.assertNotIn("\\", bp.MEMORY_CUES_MAIN)
        old_root = bp.ROOT
        try:
            bp.ROOT = "Skins/Embedded/"
            main = "\n".join(new for _, new in bp.edits(False)["Skins/Embedded/EmbeddedMain.qml"])
        finally:
            bp.ROOT = old_root
        self.assertIn("\tfunction scMemoryCueLoad(d, path) {", main)

    @unittest.skipUnless(shutil.which("node"), "node required for the QML function checks")
    def test_load_once_per_track_and_seek_through_engine_properties(self):
        script = r"""
const assert = require('node:assert/strict');
const calls = [], pending = [];
class XMLHttpRequest {
  open(method, url) { this.method = method; this.url = url }
  send() { calls.push(this.method + " " + this.url); pending.push(this) }
  finish(status, body) { this.status = status; this.responseText = body; this.readyState = 4; this.onreadystatechange() }
}
const props = {};
const scShadowEmptyArray = [];
let scMemoryCues = {}, scMemoryCueRequests = {};
const root = {
  get scMemoryCues() { return scMemoryCues }, get scMemoryCueRequests() { return scMemoryCueRequests },
  scTr: p => props[p] || (props[p] = {}),
};
""" + _main_functions() + r"""
root.scMemoryCueStore = scMemoryCueStore;
const reply = JSON.stringify({cues: [{timeMs: 1000}, {timeMs: 5000, endMs: 6000, loop: true, color: "#00ff00"}, {timeMs: -1}, null]});

assert.equal(scMemoryCuePath("file:///media/STICK/Contents/A%20B/c%23.mp3", "net://u/STICK/x"), "/media/STICK/Contents/A B/c#.mp3");
assert.equal(scMemoryCuePath("", "net://u/STICK/x.mp3"), "net://u/STICK/x.mp3");
assert.equal(scMemoryCuePath("streaming://TIDAL/Track/1", ""), "");

// One request per track of a deck.
scMemoryCueLoad(1, "");
assert.equal(calls.length, 0);
scMemoryCueLoad(1, "/media/STICK/a b.mp3");
scMemoryCueLoad(1, "/media/STICK/a b.mp3");
assert.deepEqual(calls, ["GET http://127.0.0.1:8080/v1/enginex/memory-cues?path=%2Fmedia%2FSTICK%2Fa%20b.mp3"]);
const warned = []; console.warn = m => warned.push(String(m));
pending.shift().finish(200, reply);
assert.deepEqual(scMemoryCuesOf(1).map(c => c.timeMs), [1000, 5000]);
assert.deepEqual(warned, ["EngineX memory cues deck=1 status=200 cues=2 colored=1 path=file"]);
assert.equal(scMemoryCuesOf(2), scShadowEmptyArray);

// The next track clears the markers at once, and a reply for a track that is gone is dropped.
scMemoryCueLoad(1, "/media/STICK/b.mp3");
assert.equal(scMemoryCuesOf(1), scShadowEmptyArray);
const late = pending.shift();
scMemoryCueLoad(1, "/media/STICK/c.mp3");
late.finish(200, reply);
assert.equal(scMemoryCuesOf(1), scShadowEmptyArray);
pending.shift().finish(200, '{"cues":[]}');
assert.equal(scMemoryCuesOf(1), scShadowEmptyArray);

// A failed or broken reply leaves the deck without markers; an unload removes them.
scMemoryCueLoad(2, "/media/STICK/d.mp3"); pending.shift().finish(500, "x");
scMemoryCueLoad(3, "/media/STICK/e.mp3"); pending.shift().finish(200, "not json");
assert.equal(scMemoryCuesOf(2), scShadowEmptyArray);
assert.equal(scMemoryCuesOf(3), scShadowEmptyArray);
scMemoryCueLoad(4, "/media/STICK/f.mp3"); pending.shift().finish(200, reply);
assert.equal(scMemoryCuesOf(4).length, 2);
scMemoryCueLoad(4, "");
assert.equal(scMemoryCuesOf(4), scShadowEmptyArray);

// The jump: a fraction of the track for SetSongPosition, track samples for CuePosition.
assert.equal(scMemoryCueSeek(1, 1000), false);
root.scTr("/Engine/Deck1/Track/SampleRate").value = 44100;
root.scTr("/Engine/Deck1/Track/TrackLength").unnormalized = 44100 * 100;
assert.equal(scMemoryCueSeek(1, 25000), true);
assert.equal(root.scTr("/Engine/Deck1/Track/SetSongPosition").value, 0.25);
assert.equal(root.scTr("/Engine/Deck1/Track/CuePosition").value, 44100 * 25);
for (const bad of [100000, -1, NaN]) assert.equal(scMemoryCueSeek(1, bad), false);
assert.equal(root.scTr("/Engine/Deck1/Track/SetSongPosition").value, 0.25);

// A playing deck is not moved by a touch.
assert.equal(scMemoryCueCanJump(1), true);
root.scTr("/Engine/Deck1/PlayState").state = true;
assert.equal(scMemoryCueCanJump(1), false);
"""
        res = subprocess.run(["node", "-e", script], capture_output=True, text=True)
        self.assertEqual(res.returncode, 0, f"memory cue functions failed:\n{res.stderr}\n{res.stdout}")


def _services_functions(*names: str) -> str:
    """Named functions of SERVICES_MAIN as plain JavaScript."""
    funcs = []
    for name in names:
        m = re.search(r"(?m)^\tfunction " + name + r"\([^\n]*\) \{", bp.SERVICES_MAIN)
        if not m:
            raise AssertionError(f"missing function {name} in SERVICES_MAIN")
        funcs.append(bp.SERVICES_MAIN[m.start() : bp.SERVICES_MAIN.index("\n\t}", m.end()) + 3])
    return "\n".join(funcs)


@unittest.skipUnless(shutil.which("node"), "node required for the countdown checks")
class MemoryCueCountdownTest(unittest.TestCase):
    """The BARS.BEATS countdown (#151) counts to the next memory cue as it does to the next hot cue."""

    # Engine's deck 1 as a model: the tempo at the playhead, the beat position in the bar (below 0 without a grid), eight
    # hot cue slots. The grid has a line every 60 / bpm s from `first`. count() is a table made now and the count on it.
    PRELUDE = r"""
const assert = require('node:assert/strict');
const sr = 44100;
const eng = {pos: 0, bpm: 120, first: 0, grid: true, hot: {}};
const tr = {
    '/Engine/Deck1/Track/SongLoaded': {state: true},
    '/Engine/Deck1/Track/TrackPosition': {get unnormalized() { return eng.pos * sr; }},
    '/Engine/Deck1/Track/SampleRate': {value: sr},
    '/Engine/Deck1/OriginalBPM': {get unnormalized() { return eng.bpm; }},
    '/Engine/Deck1/Track/CurrentBPM': {get unnormalized() { return eng.bpm; }},
    '/Engine/Deck1/BeatNumber': {get unnormalized() { return eng.grid ? (((eng.bpm / 60 * (eng.pos - eng.first)) % 4) + 4) % 4 : -1; }},
    '/Engine/Deck1/PlayState': {state: true},
};
for (let i = 1; i <= 8; i++) {
    const k = '/Engine/Deck1/Track/QuickCue' + i;
    tr[k + 'Exists'] = {get state() { return eng.hot[i] !== undefined; }};
    tr[k + 'Position'] = {get value() { return (eng.hot[i] || 0) * sr; }};
    tr[k + 'Name'] = {string: 'C' + i};
    tr[k + 'Color'] = {color: '#26a6ff'};
}
const root = globalThis;
globalThis.scTr = path => tr[path] || null;
globalThis.scCueCountdown = true;
globalThis.scCueProbe = 0;
var scCuePropCache = {}, scCueTexts = [], scCueBarTexts = [], scMemoryCues = {}, scMemoryCueRequests = {};
const scShadowEmptyArray = [];
const scShadowVisible = d => false, scCueFeedLine = d => null;
"""

    CHECKS = r"""
globalThis.scMemoryCuesOf = scMemoryCuesOf;
const memory = cues => { scMemoryCues = cues ? {1: {path: '/media/STICK/a.mp3', cues: cues}} : {}; };
const count = at => { eng.pos = at; return scCueCount(scCueTableOf(1)); };
const text = at => { const i = count(at); return i ? i.text : null; };

assert.deepEqual([scCueCountBars, scCueBeatBars], [64, 8]);
// 120 BPM: a beat is 0.5 s, a bar 2 s. Memory cues at 32 s and 64 s, no hot cue.
memory([{timeMs: 32000, name: 'Drop', color: '#00ff00'}, {timeMs: 64000}]);
// Far off the count is whole bars; in the last eight it names the beat.
assert.equal(text(0), '16');
assert.deepEqual([count(0).label, count(0).color, count(0).urgent], ['Drop', '#00ff00', false]);
assert.equal(text(0.6), '15'); // 62 beats and a part: 15 whole bars
assert.equal(text(16), '8');
assert.equal(text(16.1), '7.4');
assert.equal(text(24), '4.1');
assert.equal(count(24.1).urgent, true); // under four bars
assert.equal(text(30), '1.1');
assert.equal(text(31.6), '0.1'); // the last beat before the cue
// Exactly on a cue: it is reached, the count runs to the one after it.
assert.equal(text(32), '16');
assert.deepEqual([count(32).label, count(32).color], ['', '#ff3b30']);
// After the last cue, and on a track without cues: nothing.
assert.equal(count(64.5), null);
memory(null);
assert.equal(scCueTableOf(1), null);

// The count steps on Engine's grid lines: a cue set 0.4 beat past line 64 counts on that line.
memory([{timeMs: 32200}]);
assert.equal(text(28), '2.1');
assert.equal(text(28.49), '1.4'); // just before the next line: 7 whole beats and a part
assert.equal(text(28.51), '1.3'); // the line is crossed: the count steps there, not 0.4 beat later

// The tempo is the grid's at the playhead (OriginalBPM): another tempo there is another count.
memory([{timeMs: 32000}]);
eng.bpm = 60;
assert.equal(text(0), '8');
assert.equal(text(4), '7.1');
eng.bpm = 120;

// A track without a grid has no beat position: the count is the distance in beats of the track's tempo, and without a tempo nothing.
eng.grid = false;
assert.equal(text(0), '16');
assert.equal(text(20.3), '5.4');
eng.bpm = 0;
assert.equal(count(0), null);
eng.bpm = 120; eng.grid = true;

// The count appears 64 bars before the cue, not earlier.
memory([{timeMs: 200000}]);
assert.equal(count(71.9), null);
assert.equal(text(72), '64');
assert.equal(text(72.6), '63');
// Without the constants (the #151 tests run these functions bare) the range and the text are as they were.
scCueCountBars = 0; scCueBeatBars = 0;
assert.equal(text(0), '100.1');
scCueCountBars = 64; scCueBeatBars = 8;

// Hot cues and memory cues together: the next one ahead, whichever kind.
memory([{timeMs: 32000, name: 'Drop'}]);
eng.hot[1] = 10;
assert.deepEqual([count(0).text, count(0).label], ['5.1', 'C1']);
assert.deepEqual([count(10.1).text, count(10.1).label], ['10', 'Drop']);
eng.hot[1] = 40;
assert.deepEqual([count(0).text, count(0).label], ['16', 'Drop']);
assert.deepEqual([count(33).text, count(33).label], ['3.3', 'C1']);
"""

    def test_countdown_to_the_next_memory_cue_on_engines_grid(self):
        # The range and where the beat joins are the pack's own two constants.
        consts = "".join(
            "var %s = %s;\n" % (name, re.search(r"(?m)^\treadonly property int " + name + r": (\d+)$", bp.SERVICES_MAIN).group(1))
            for name in ("scCueCountBars", "scCueBeatBars"))
        script = (self.PRELUDE + consts + _main_functions() + "\n"
                  + _services_functions("scCueProps", "scCueTableOf", "scCuePlayhead", "scCueCount") + self.CHECKS)
        res = subprocess.run(["node", "-e", script], capture_output=True, text=True)
        self.assertEqual(res.returncode, 0, f"memory cue countdown failed:\n{res.stderr}\n{res.stdout}")

    def test_table_reads_the_memory_cues_through_the_root(self):
        table = _services_functions("scCueTableOf")
        # The #151 tests run this function without MEMORY_CUES_MAIN: the list is optional there.
        self.assertIn("root.scMemoryCuesOf ? root.scMemoryCuesOf(d) : null", table)


if __name__ == "__main__":
    unittest.main()
