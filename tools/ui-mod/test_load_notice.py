#!/usr/bin/env python3
"""Load notice: a streamed track that does not load says why on the deck's own warning."""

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
NODE = shutil.which("node")
# The stock 5.4.0 QML tree: the firmware fixture of the other pack tests, or QRC=<dir>.
QRC = Path(os.environ.get("QRC") or Path(os.environ.get("ENGINEX_LAB", "/root/build/sc5000-lab")) / "5.4.0" / "qrc")
BOX = "Skins/Embedded/Items/MessageBoxes/FileLoadErrorMessageBox.qml"


def qml_function(name):
    m = re.search(r"\n            function " + name + r"\(.*?\n            }\n", bp.LOAD_NOTICE_FIELDS, re.S)
    return m.group(0)


HARNESS = r"""
const posted = [], asks = [];
const PlanckGUI = {views: {prompts: {post(m) { posted.push(JSON.parse(JSON.stringify(m))) }}}};
class XMLHttpRequest {
  constructor() { this.readyState = 0; this.status = 0; this.aborted = false; asks.push(this) }
  open(method, url) { this.method = method; this.url = url }
  send() { this.sent = true }
  abort() { this.aborted = true }
  reply(status, body) { this.readyState = 4; this.status = status; this.responseText = body; if (this.onreadystatechange) this.onreadystatechange() }
}
const scLoadWait = {running: false, stop() { this.running = false }, restart() { this.running = true }};
const modelData = 2;
let scLoadPrompt = null, scLoadAsk = null;
const stock = () => ({id: "FileLoadErrorMessageBox Deck2", title: "Failed to load track", message: "File may be corrupt or format is unsupported."});
const out = {};
const step = (name) => { out[name] = {posted: posted.splice(0), waiting: scLoadWait.running, asks: asks.length} };

// stream-sync knows the cause: the stock prompt shows its text.
scLoadNotice(stock());
out.request = {method: asks[0].method, url: asks[0].url, sent: asks[0].sent, waiting: scLoadWait.running, posted: posted.length};
asks[0].reply(200, JSON.stringify({kind: "spotify-not-found", track: 2143, title: "Failed to load track",
  message: "Not found on Beatport in the same length. Search it in Beatport or log in to Deezer or SoundCloud."}));
step("known");

// Nothing to tell (204): the stock text.
scLoadNotice(stock());
asks[1].reply(204, "");
step("none");

// stream-sync does not answer: the timer posts the stock text, and a late reply changes nothing.
scLoadNotice(stock());
scLoadPost(null);
asks[2].reply(200, JSON.stringify({kind: "busy", message: "late"}));
out.lateAborted = asks[2].aborted;
step("timeout");

// A second failure while the first still waits: the first goes out with the stock text.
scLoadNotice(stock());
scLoadNotice(Object.assign(stock(), {id: "FileLoadErrorMessageBox Deck1"}));
asks[4].reply(200, JSON.stringify({kind: "busy", message: "Too many downloads at once. Wait a moment and try again."}));
asks[3].reply(200, JSON.stringify({kind: "busy", message: "stale"}));
step("twice");

// A broken answer is no notice.
scLoadNotice(stock());
asks[5].reply(200, "{not json");
step("garbage");
console.log(JSON.stringify(out));
"""


class LoadNoticeTest(unittest.TestCase):
    def test_patch_keeps_the_stock_prompt_as_the_one_mechanism(self):
        patches = bp.edits(False)["Skins/Embedded/Items/MessageBoxes/FileLoadErrorMessageBox.qml"]
        self.assertEqual(len(patches), 2)
        (fields_old, fields_new), (post_old, post_new) = patches
        self.assertTrue(fields_new.startswith(fields_old))
        self.assertEqual(post_old, "                    PlanckGUI.views.prompts.post(messageObject)\n")
        self.assertEqual(post_new, "                    scLoadBox.scLoadNotice(messageObject)\n")
        fields = bp.LOAD_NOTICE_FIELDS
        self.assertEqual(fields.count("PlanckGUI.views.prompts.post("), 1)
        self.assertIn('x.open("POST", "http://127.0.0.1:8080/v1/enginex/load-notice/take")', fields)
        self.assertIn("interval: 1500", fields)

    @unittest.skipUnless(NODE, "node not installed")
    def test_prompt_takes_the_notice_once_and_falls_back_to_the_stock_text(self):
        script = qml_function("scLoadPost") + qml_function("scLoadNotice") + HARNESS
        r = json.loads(subprocess.run([NODE, "-e", script], capture_output=True, text=True, check=True).stdout)
        self.assertEqual(r["request"], {"method": "POST", "url": "http://127.0.0.1:8080/v1/enginex/load-notice/take", "sent": True, "waiting": True, "posted": 0})
        known = r["known"]["posted"]
        self.assertEqual(len(known), 1)
        self.assertEqual(known[0]["message"], "Not found on Beatport in the same length. Search it in Beatport or log in to Deezer or SoundCloud.")
        self.assertEqual(known[0]["title"], "Failed to load track")
        self.assertEqual(known[0]["id"], "FileLoadErrorMessageBox Deck2")
        self.assertFalse(r["known"]["waiting"])
        self.assertEqual([p["message"] for p in r["none"]["posted"]], ["File may be corrupt or format is unsupported."])
        self.assertEqual([p["message"] for p in r["timeout"]["posted"]], ["File may be corrupt or format is unsupported."])
        self.assertTrue(r["lateAborted"])
        self.assertEqual([(p["id"], p["message"]) for p in r["twice"]["posted"]], [
            ("FileLoadErrorMessageBox Deck2", "File may be corrupt or format is unsupported."),
            ("FileLoadErrorMessageBox Deck1", "Too many downloads at once. Wait a moment and try again."),
        ])
        self.assertEqual([p["message"] for p in r["garbage"]["posted"]], ["File may be corrupt or format is unsupported."])

    @unittest.skipUnless((QRC / BOX).is_file(), f"stock QML not at {QRC}")
    def test_pack_builds_on_the_stock_message_box(self):
        stock = (QRC / BOX).read_text(encoding="utf-8")
        self.assertEqual(stock.count("PlanckGUI.views.prompts.post(messageObject)"), 1)
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp) / "packs"
            built = subprocess.run([sys.executable, bp.__file__, "--qrc", str(QRC), "--out", str(out)], capture_output=True, text=True)
            self.assertEqual(built.returncode, 0, built.stderr)
            for lang in ("en", "zh-Hans"):
                box = (out / lang / BOX).read_text(encoding="utf-8")
                self.assertEqual(box.count("id: scLoadBox"), 1)
                self.assertEqual(box.count("scLoadBox.scLoadNotice(messageObject)"), 1)
                self.assertNotIn("\n                    PlanckGUI.views.prompts.post(messageObject)", box)
                self.assertEqual(box.count("{"), box.count("}"))


if __name__ == "__main__":
    unittest.main()
