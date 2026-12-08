"""Tests für agenteval.py und agentrun.py, nur mit erfundenen Daten
(make searcheval-test)."""

import json
import os
import shutil
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import agenteval  # noqa: E402
import agentrun  # noqa: E402

CHUNKS = [
    {"id": "shop/cart.py::<module>", "path": "shop/cart.py", "symbol": "<module>", "start": 1, "end": 40, "kind": "module"},
    {"id": "shop/cart.py::Cart", "path": "shop/cart.py", "symbol": "Cart", "start": 5, "end": 30, "kind": "class"},
    {"id": "shop/cart.py::Cart.total", "path": "shop/cart.py", "symbol": "Cart.total", "start": 10, "end": 20,
     "kind": "method"},
    {"id": "shop/cart.py::helper", "path": "shop/cart.py", "symbol": "helper", "start": 32, "end": 38,
     "kind": "function"},
    {"id": "ui:0000", "path": "t/cart.html", "symbol": "ui:0000", "kind": "mapped", "start": 0, "end": 0},
]


class AgentEvalTest(unittest.TestCase):
    def setUp(self):
        self.dir = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, self.dir, ignore_errors=True)
        p = os.path.join(self.dir, "chunks.jsonl")
        with open(p, "w") as f:
            for c in CHUNKS:
                f.write(json.dumps(c) + "\n")
        self.chunks = agenteval.Chunks(p)

    def test_parse_answer(self):
        text = ("Erst ein Entwurf <answer>1. x.py | f | 1</answer> und dann:\n<answer>\n"
                "1. `shop/cart.py` | `Cart.total()` | 12\n- 2) /repo/shop/cart.py | shop.cart::helper | line 33\n"
                "3. shop/cart.py | <module> |\n4. zu.py | viel | 1\n</answer>")
        got = agenteval.parse_answer(text, "/repo")
        self.assertEqual(got, [
            {"path": "shop/cart.py", "symbol": "Cart.total", "line": 12},
            {"path": "shop/cart.py", "symbol": "shop.cart.helper", "line": 33},
            {"path": "shop/cart.py", "symbol": "<module>", "line": None},
        ])
        self.assertIsNone(agenteval.parse_answer("keine Antwort"))

    def test_resolve(self):
        r = self.chunks.resolve
        self.assertEqual(r({"path": "shop/cart.py", "symbol": "Cart.total", "line": None}), ("Cart.total", "symbol"))
        self.assertEqual(r({"path": "shop/cart.py", "symbol": "shop.cart.helper", "line": None}), ("helper", "symbol"))
        # Unbekanntes Symbol: die Zeile entscheidet, das kleinste Stück gewinnt.
        self.assertEqual(r({"path": "shop/cart.py", "symbol": "TOTAL_MAX", "line": 15}), ("Cart.total", "zeile"))
        self.assertEqual(r({"path": "shop/cart.py", "symbol": "LIMIT", "line": 2}), ("<module>", "zeile"))
        # Verschachtelte Funktion ohne Zeile: der längste vorhandene Anfang.
        self.assertEqual(r({"path": "shop/cart.py", "symbol": "helper.inner", "line": None}), ("helper", "anfang"))
        self.assertEqual(r({"path": "shop/cart.py", "symbol": "module", "line": None}), ("<module>", "symbol"))
        self.assertEqual(r({"path": "fehlt.py", "symbol": "x", "line": 1}), (None, "datei"))

    def test_score(self):
        gold = [{"path": "shop/cart.py", "symbol": "Cart.total"}]
        cands = [{"path": "shop/other.py", "symbol": "x", "line": 1},
                 {"path": "shop/cart.py", "symbol": "Cart", "line": None},
                 {"path": "shop/cart.py", "symbol": "", "line": 11}]
        rs, rf, resolved = agenteval.score(cands, gold, self.chunks)
        self.assertEqual((rs, rf), (3, 2))
        self.assertEqual(resolved[1]["symbol"], "Cart")

    def test_check(self):
        setup = {"root": "/w/repo", "rules": {"forbidden": ["/w/eval"], "keph_tools": ["mcp__k__search", "mcp__k__read"],
                                              "keph_collection": "hub:alpha", "keph_read_prefix": "docs/"}}
        calls = [
            {"name": "Read", "input": {"file_path": "/w/repo/a.py"}, "error": False},
            {"name": "Read", "input": {"file_path": "/usr/lib/python3/x.py"}, "error": False},
            {"name": "Grep", "input": {"pattern": "x", "path": "../eval"}, "error": True},
            {"name": "mcp__k__search", "input": {"query": "x", "collection": "alpha"}, "error": False},
        ]
        reasons, outs = agenteval.check(calls, setup)
        self.assertEqual(reasons, ["Grep greift auf /w/eval zu"])
        self.assertEqual(outs, ["Read /usr/lib/python3/x.py", "Grep ../eval"])
        calls.pop(2)
        self.assertEqual(agenteval.check(calls, setup)[0], [])
        calls += [{"name": "Glob", "input": {"pattern": "/w/eval/*.jsonl"}, "error": True},
                  {"name": "mcp__k__search", "input": {"query": "x", "collection": "hub:beta"}, "error": True},
                  {"name": "mcp__k__read", "input": {"name": "results/x.md"}, "error": True}]
        reasons, _ = agenteval.check(calls, setup)
        self.assertEqual(len(reasons), 3, reasons)

    def test_parse_stream_and_aggregate(self):
        p = os.path.join(self.dir, "stream.jsonl")
        events = [
            {"type": "system", "subtype": "init", "tools": ["Read"], "mcp_servers": []},
            {"type": "assistant", "message": {"content": [{"type": "tool_use", "id": "t1", "name": "Read",
                                                           "input": {"file_path": "a.py"}}]}},
            {"type": "user", "message": {"content": [{"type": "tool_result", "tool_use_id": "t1", "is_error": True}]}},
            {"type": "result", "subtype": "success", "result": "<answer>1. a.py | f | 1</answer>",
             "total_cost_usd": 0.5, "usage": {"input_tokens": 3, "output_tokens": 7}},
        ]
        with open(p, "w") as f:
            for e in events:
                f.write(json.dumps(e) + "\n")
        init, calls, result = agenteval.parse_stream(p)
        self.assertEqual(init["tools"], ["Read"])
        self.assertEqual(calls, [{"name": "Read", "input": {"file_path": "a.py"}, "error": True}])
        self.assertEqual(result["total_cost_usd"], 0.5)
        rows = [{"rank_symbol": 1, "rank_file": 1, "group": "inhalt", "valid": True, "failure": None,
                 "tool_counts": {"Read": 2}, "tokens_total": 10, "tokens": {"output": 7}, "cost_usd": 0.5,
                 "wall_s": 10, "outside": []},
                {"rank_symbol": 0, "rank_file": 3, "group": "bezeichner", "valid": False, "failure": None,
                 "tool_counts": {"Grep": 1}, "tokens_total": 20, "tokens": {"output": 3}, "cost_usd": 0.25,
                 "wall_s": 30, "outside": ["Read /x"]}]
        a = agenteval.aggregate(rows)
        self.assertEqual((a["symbol@1"], a["file@3"], a["invalid"], a["outside_runs"]), (0.5, 1.0, 1, 1))
        self.assertEqual(a["calls_mean"], {"Grep": 0.5, "Read": 1.0})
        self.assertAlmostEqual(a["wall_p95"], 29.0)


class AgentRunTest(unittest.TestCase):
    SETUP = {"root": "/w/repo", "claude": "claude", "effort": "medium",
             "prompt": "Frage: {question}\nWerkzeuge:\n{tools}\nEnde",
             "sets": {"S9": {"tools": ["Read", "LSP"], "mcp": "/w/mcp.json", "allowed": ["Read", "LSP", "mcp__k__search"],
                             "notes": ["Read: lesen", "LSP: Sprachserver"], "plugin_dirs": ["/w/plug"],
                             "path_prepend": ["/w/bin"]}}}

    def test_prompt_and_command(self):
        self.assertEqual(agentrun.prompt_for(self.SETUP, "S9", "Wo?"),
                         "Frage: Wo?\nWerkzeuge:\n- Read: lesen\n- LSP: Sprachserver\nEnde")
        cmd = agentrun.command_for(self.SETUP, "S9", "m", 1.5)
        self.assertEqual(cmd[cmd.index("--tools") + 1], "Read,LSP")
        self.assertEqual(cmd[cmd.index("--allowedTools") + 1], "Read,LSP,mcp__k__search")
        self.assertIn("Bash", cmd[cmd.index("--disallowedTools") + 1])
        self.assertEqual(cmd[cmd.index("--setting-sources") + 1], "")
        self.assertEqual(cmd[cmd.index("--plugin-dir") + 1], "/w/plug")
        self.assertEqual(cmd[cmd.index("--max-budget-usd") + 1], "1.5")
        self.assertEqual(cmd[cmd.index("--effort") + 1], "medium")
        self.assertIn("--strict-mcp-config", cmd)

    def test_clean_env(self):
        old = dict(os.environ)
        try:
            os.environ["CLAUDECODE"] = "1"
            os.environ["CLAUDE_EFFORT"] = "high"
            os.environ["PATH"] = "/usr/bin"
            env = agentrun.clean_env(self.SETUP, "S9")
            self.assertNotIn("CLAUDECODE", env)
            self.assertNotIn("CLAUDE_EFFORT", env)
            self.assertEqual(env["PATH"], "/w/bin" + os.pathsep + "/usr/bin")
        finally:
            os.environ.clear()
            os.environ.update(old)

    def test_spent(self):
        root = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, root, ignore_errors=True)
        for stage, cost in (("3", 1.25), ("3", 0.5), ("2", 9.0)):
            d = tempfile.mkdtemp(dir=os.makedirs(os.path.join(root, f"stage{stage}"), exist_ok=True) or
                                 os.path.join(root, f"stage{stage}"))
            with open(os.path.join(d, "run.json"), "w") as f:
                json.dump({"cost_usd": cost}, f)
        self.assertAlmostEqual(agentrun.spent(root, ["3", "4"]), 1.75)

    def test_run_json_atomic(self):
        # Ein Lauf schreibt run.json über eine Temporärdatei und os.replace;
        # liegt eine halb geschriebene Temporärdatei daneben, zählt spent sie nicht.
        root = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, root, ignore_errors=True)
        setup = dict(self.SETUP, root=root, claude="true")
        out = os.path.join(root, "stage3", "m", "r1", "c1-S9")
        info = agentrun.run_one(setup, "S9", "m", "Wo?", out, 1.0, timeout=30)
        self.assertEqual(info["status"], "ok")
        self.assertEqual(sorted(os.listdir(out)), ["run.json", "stderr.log", "stream.jsonl"])
        with open(os.path.join(out, "run.json"), encoding="utf-8") as f:
            self.assertEqual(json.load(f)["status"], "ok")
        with open(os.path.join(out, ".run-halb.tmp"), "w") as f:
            f.write('{"cost_usd": 1')
        agentrun.write_json_atomic(os.path.join(out, "run.json"), {"cost_usd": 0.25})
        self.assertAlmostEqual(agentrun.spent(root, ["3"]), 0.25)
        self.assertEqual(sorted(os.listdir(out)), [".run-halb.tmp", "run.json", "stderr.log", "stream.jsonl"])


if __name__ == "__main__":
    unittest.main()
