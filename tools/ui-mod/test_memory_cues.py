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
pending.shift().finish(200, reply);
assert.deepEqual(scMemoryCuesOf(1).map(c => c.timeMs), [1000, 5000]);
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


if __name__ == "__main__":
    unittest.main()
