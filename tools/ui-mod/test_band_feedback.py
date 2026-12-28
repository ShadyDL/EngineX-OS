#!/usr/bin/env python3
"""EQ on Waveform: the band colours of the scrolling waveform follow the channel EQ."""

from __future__ import annotations

import json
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
WAVEFORM = "Skins/Embedded/Views/Common/Waveform/Waveform.qml"


def js_function(name):
    m = re.search(r"\n\tfunction " + name + r"\(.*?\n\t}\n", bp.BAND_FEEDBACK_MAIN, re.S)
    return m.group(0).replace("\n\tfunction ", "\nfunction ", 1)


class BandFeedbackTest(unittest.TestCase):
    def test_each_band_colour_gets_one_binding_that_rests_at_full_gain(self):
        patch = bp.band_feedback_waveform()
        for band in ("High", "Mid", "Low"):
            for kind in ("height", "color"):
                prop = f'property: "{kind}{band}Color"'
                self.assertEqual(patch.count(prop), 1, prop)
                line = next(l for l in patch.splitlines() if prop in l)
                self.assertIn(f"when: waveformView.scBandGain{band} < 1;", line)
                self.assertIn(f".a * waveformView.scBandGain{band})", line)
                self.assertIn("restoreMode: Binding.RestoreBinding", line)
        # Level0 is high, Level1 mid, Level2 low
        for i, band in enumerate(("High", "Mid", "Low")):
            self.assertIn(f"scBandGain{band}: scBandOn ? root.scBandGain(deckIndex, {i}) : 1\n", patch)
        # hidden copies and a shadow deck read no knob at all
        self.assertIn("!!root.scBandFeedback && !!root.scBandGain && visible && !isRemoteDeck\n", patch)
        self.assertNotIn("Timer", patch)

    def test_base_colours_are_the_ones_the_style_patch_writes(self):
        patch = bp.band_feedback_waveform()
        for band in bp.BAND_COLORS:
            self.assertIn(f'scBandHeight{band}: rgbMode ? "{bp.RGB_COLORS[band]}" : ' + bp.band_style(f"waveform{band}FadeColor", band, bp.BAND_FADE, bp.BLUE_FADE) + "\n", patch)
            self.assertIn(f"scBandColor{band}: " + bp.band_style(f"waveform{band}Color", band) + "\n", patch)

    def test_switch_is_off_by_default_and_sits_under_cue_countdown(self):
        self.assertEqual(SOURCE.count("\tproperty bool scBandFeedback: false\n"), 1)
        self.assertNotIn("scBandFeedback: true", SOURCE)
        self.assertNotIn("scBandFeedback = true", SOURCE)
        self.assertEqual(SOURCE.count("\t\t\tscBandFeedback = !!v.bandFeedback\n"), 1)
        self.assertEqual(SOURCE.count('\t\t\telse if (key === "bandFeedback") scBandFeedback = on\n'), 1)
        self.assertEqual(SOURCE.count('\t\t\telse if (key === "band_feedback") root.scBandFeedback = val === "1"\n'), 1)
        entries = bp.VIEW_ENTRIES
        row = entries.index('text: "EQ on Waveform"')
        self.assertEqual(entries.count('text: "EQ on Waveform"'), 1)
        self.assertLess(entries.index('text: "Cue Countdown"'), row)
        block = entries[row : entries.index("},", row)]
        self.assertIn("checkedExternally: !!root.scBandFeedback", block)
        self.assertIn('onClicked: root.scCall("bandFeedback=" + (root.scBandFeedback ? 0 : 1))', block)

    def test_translated(self):
        rows = [l.split("\t") for l in (Path(bp.__file__).parent / "i18n.tsv").read_text(encoding="utf-8").splitlines()]
        row = [r for r in rows if r[0] == "EQ on Waveform"]
        self.assertEqual(len(row), 1)
        self.assertEqual(len(row[0]), 4)
        self.assertTrue(all(row[0]))

    @unittest.skipUnless(NODE, "node not installed")
    def test_gain_follows_the_knob_in_eighths_and_stays_full_in_stems_mode(self):
        script = (js_function("scBandGain") + js_function("scBandStep") + js_function("scBandLine") + r"""
const scBandStat = {raw: 0, steps: 0, min: 1, max: 0}, scBandLog = {running: false, started: 0, start() { this.started++; this.running = true }};
const props = {}, asked = [];
function scTr(path) { asked.push(path); return props[path] || null }
const level = (d, i, v) => props["/Engine/Mixer/Channel" + d + "/ChannelStrip/Level" + i] = {value: v};
const out = {};
out.missing = scBandGain(1, 0);
for (const v of [1, 0.75, 0.5, 0.49, 0.4, 0.25, 0.1, 0.03, 0]) { level(1, 2, v); (out.low = out.low || []).push(scBandGain(1, 2)) }
level(2, 0, 0.2); out.eqMode = scBandGain(2, 0);
props["/Engine/Mixer/Channel2/ChannelStrip/Mode"] = {index: 1}; out.stemsMode = scBandGain(2, 0);
props["/Engine/Mixer/Channel2/ChannelStrip/Mode"] = {index: 0}; out.backToEq = scBandGain(2, 0);
level(3, 1, NaN); out.nan = scBandGain(3, 1);
out.paths = [...new Set(asked)].sort();
scBandStep(); scBandStep();
out.started = scBandLog.started; out.line = scBandLine(scBandStat);
console.log(JSON.stringify(out));
""")
        r = json.loads(subprocess.run([NODE, "-e", script], capture_output=True, text=True, check=True).stdout)
        self.assertEqual(r["missing"], 1)
        self.assertEqual(r["low"], [1, 1, 1, 1, 0.75, 0.5, 0.25, 0, 0])
        self.assertEqual(r["eqMode"], 0.375)
        self.assertEqual(r["stemsMode"], 1)
        self.assertEqual(r["backToEq"], 0.375)
        self.assertEqual(r["nan"], 1)
        self.assertIn("/Engine/Mixer/Channel1/ChannelStrip/Level2", r["paths"])
        self.assertIn("/Engine/Mixer/Channel2/ChannelStrip/Mode", r["paths"])
        self.assertEqual(r["started"], 1)
        self.assertRegex(r["line"], r"^EngineX band feedback raw=\d+ steps=2 min=0\.000 max=1\.000$")

    @unittest.skipUnless((QRC / WAVEFORM).is_file(), f"stock QML not at {QRC}")
    def test_pack_builds_on_the_stock_waveform(self):
        stock = (QRC / WAVEFORM).read_text(encoding="utf-8")
        self.assertEqual(stock.count("    readonly property var deckData: deckView && deckView.deckData\n"), 1)
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp) / "packs"
            built = subprocess.run([sys.executable, bp.__file__, "--qrc", str(QRC), "--out", str(out)], capture_output=True, text=True)
            self.assertEqual(built.returncode, 0, built.stderr)
            wave = (out / "en" / WAVEFORM).read_text(encoding="utf-8")
            self.assertEqual(wave.count("Binding { target: waveformView;"), 6)
            # the style patch's own six colour lines are still there
            for band in bp.BAND_COLORS:
                self.assertEqual(wave.count(f"    color{band}Color: " + bp.band_style(f"waveform{band}Color", band) + "\n"), 1)
            main = (out / "en" / "Skins/Embedded/EmbeddedMain.qml").read_text(encoding="utf-8")
            self.assertEqual(main.count("\tfunction scBandGain(d, i) {"), 1)
            self.assertEqual(main.count("id: scBandLog"), 1)


if __name__ == "__main__":
    unittest.main()
