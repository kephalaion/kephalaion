"""Tests des Zerlegers codechunks.py an einem erfundenen Beispiel (make
searcheval-test); nur unittest aus der Standardbibliothek."""

import json
import os
import subprocess
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

import codechunks  # noqa: E402

SAMPLE = '''"""Lagerverwaltung für Teekannen."""

import os
from typing import List

MAX_KANNEN = 12
FARBEN = ["blau", "rot"]


def zaehle(kannen: List[str]) -> int:
    """Zählt Kannen."""

    def inner(x):
        return 1

    return sum(inner(k) for k in kannen)


class Regal:
    """Ein Regal."""

    breite = 3

    @property
    def voll(self):
        return False

    class Fach:
        tiefe = 2

        def leer(self):
            return True

    async def raeume(self):
        pass


if os.environ.get("X"):
    def nur_mit_x():
        return 1
'''


class ChunkTest(unittest.TestCase):
    def setUp(self):
        self.chunks = codechunks.chunk_source("lager/kanne.py", SAMPLE)
        self.by = {c["symbol"]: c for c in self.chunks}

    def test_symbols_and_kinds(self):
        self.assertEqual(
            [(c["symbol"], c["kind"]) for c in self.chunks],
            [("<module>", "module"), ("zaehle", "function"), ("Regal", "class"), ("Regal.voll", "method"),
             ("Regal.Fach", "class"), ("Regal.Fach.leer", "method"), ("Regal.raeume", "method"),
             ("nur_mit_x", "function")])

    def test_module_head_without_imports_and_defs(self):
        t = self.by["<module>"]["text"]
        self.assertIn("Lagerverwaltung", t)
        self.assertIn("MAX_KANNEN = 12", t)
        self.assertNotIn("import os", t)
        self.assertNotIn("from typing", t)
        self.assertNotIn("def zaehle", t)
        self.assertTrue(t.startswith("lager/kanne.py\n\n"))

    def test_class_without_methods(self):
        t = self.by["Regal"]["text"]
        self.assertTrue(t.startswith("lager/kanne.py › Regal\n\n"))
        self.assertIn("breite = 3", t)
        self.assertIn('"""Ein Regal."""', t)
        self.assertNotIn("def voll", t)
        self.assertNotIn("tiefe", t)

    def test_function_keeps_nested_def_and_decorator(self):
        self.assertIn("def inner", self.by["zaehle"]["text"])
        self.assertNotIn("inner", self.by)
        voll = self.by["Regal.voll"]
        self.assertIn("@property", voll["text"])
        self.assertEqual(SAMPLE.splitlines()[voll["start"] - 1].strip(), "@property")

    def test_lines_and_locate(self):
        lines = SAMPLE.splitlines()
        tiefe = lines.index("        tiefe = 2") + 1
        self.assertEqual(codechunks.locate(self.chunks, tiefe)["symbol"], "Regal.Fach")
        ret = lines.index("        return 1") + 1
        self.assertEqual(codechunks.locate(self.chunks, ret)["symbol"], "zaehle")
        self.assertEqual(codechunks.locate(self.chunks, 6)["symbol"], "<module>")
        self.assertIsNone(codechunks.locate(self.chunks, 999))

    def test_idents(self):
        self.assertEqual(self.by["zaehle"]["idents"][:3], ["zaehle", "kannen", "List"])

    def test_truncation(self):
        chunks = codechunks.chunk_source("a.py", SAMPLE, max_chars=40)
        self.assertTrue(all(len(c["text"]) <= 40 for c in chunks))
        self.assertTrue(any(c["truncated"] for c in chunks))
        self.assertGreater(max(c["chars"] for c in chunks), 40)

    def test_syntax_error(self):
        with self.assertRaises(SyntaxError):
            codechunks.chunk_source("kaputt.py", "def (:\n")

    def test_same_symbol_twice_gets_unique_id(self):
        src = ("class Kanne:\n"
               "    @property\n"
               "    def farbe(self):\n"
               "        return self._f\n"
               "\n"
               "    @farbe.setter\n"
               "    def farbe(self, f):\n"
               "        self._f = f\n")
        chunks = codechunks.chunk_source("k.py", src)
        self.assertEqual([c["id"] for c in chunks], ["k.py::Kanne", "k.py::Kanne.farbe", "k.py::Kanne.farbe#2"])
        self.assertEqual([c["symbol"] for c in chunks], ["Kanne", "Kanne.farbe", "Kanne.farbe"])
        self.assertEqual([c["start"] for c in chunks[1:]], [2, 6])

    def test_excluded(self):
        ex = codechunks.DEFAULT_EXCLUDES
        for p in ["app/migrations/0001_x.py", "tests/a.py", "app/tests/b.py", "app/test_c.py", "conftest.py",
                  "app/tests.py"]:
            self.assertTrue(codechunks.excluded(p, ex), p)
        for p in ["app/models.py", "app/testing_tools.py", "latest/x.py"]:
            self.assertFalse(codechunks.excluded(p, ex), p)


class GitTest(unittest.TestCase):
    """chunk und locate lesen aus Git-Objekten, auch einen älteren Stand."""

    def git(self, *args):
        subprocess.run(["git", "-C", self.repo, *args], check=True, capture_output=True)

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.repo = self.tmp.name
        self.git("init", "-q")
        self.git("config", "user.email", "t@example.invalid")
        self.git("config", "user.name", "t")
        self.git("config", "core.quotepath", "true")  # Git-Standard, auch bei anderer globaler Einstellung
        os.makedirs(os.path.join(self.repo, "lager", "tests"))
        with open(os.path.join(self.repo, "lager", "kanne.py"), "w") as f:
            f.write("def a():\n    return 1\n")
        with open(os.path.join(self.repo, "lager", "tests", "test_kanne.py"), "w") as f:
            f.write("def test_a():\n    pass\n")
        with open(os.path.join(self.repo, "kaputt.py"), "w") as f:
            f.write("def (:\n")
        # Ein Pfad mit Nicht-ASCII-Zeichen: git ls-tree ohne -z setzt ihn in
        # Anführungszeichen.
        with open(os.path.join(self.repo, "lager", "größe.py"), "w", encoding="utf-8") as f:
            f.write("def g():\n    return 2\n")
        self.git("add", ".")
        self.git("commit", "-qm", "eins")
        self.first = subprocess.run(["git", "-C", self.repo, "rev-parse", "HEAD"], check=True,
                                    capture_output=True).stdout.decode().strip()
        with open(os.path.join(self.repo, "lager", "kanne.py"), "w") as f:
            f.write("X = 1\n\n\ndef a():\n    return 1\n")
        self.git("commit", "-qam", "zwei")

    def tearDown(self):
        self.tmp.cleanup()

    def run_tool(self, *args, data=None):
        return subprocess.run([sys.executable, os.path.join(os.path.dirname(os.path.abspath(__file__)),
                                                            "codechunks.py"), *args],
                              input=data, check=True, capture_output=True)

    def test_chunk(self):
        stats = os.path.join(self.repo, "stats.json")
        out = self.run_tool("chunk", "--repo", self.repo, "--stats", stats).stdout.decode()
        chunks = [json.loads(x) for x in out.splitlines()]
        self.assertEqual(sorted(c["id"] for c in chunks),
                         ["lager/größe.py::g", "lager/kanne.py::<module>", "lager/kanne.py::a"])
        with open(stats) as f:
            s = json.load(f)
        self.assertEqual((s["files_py"], s["files_excluded"], s["files_chunked"]), (4, 1, 2))
        self.assertEqual(s["parse_failures"], [{"path": "kaputt.py", "error": "SyntaxError"}])
        self.assertEqual(s["chunks"], 3)

    def test_locate_old_rev(self):
        refs = "\n".join(json.dumps(r) for r in [
            {"rev": self.first, "path": "lager/kanne.py", "line": 2},
            {"rev": "HEAD", "path": "lager/kanne.py", "line": 2},
            {"rev": "HEAD", "path": "fehlt.py", "line": 1},
        ])
        out = self.run_tool("locate", "--repo", self.repo, data=refs.encode()).stdout.decode()
        got = [json.loads(x) for x in out.splitlines()]
        self.assertEqual([g["symbol"] for g in got], ["a", "<module>", None])
        self.assertEqual(got[0]["start"], 1)


if __name__ == "__main__":
    unittest.main()
