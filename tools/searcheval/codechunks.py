#!/usr/bin/env python3
"""Zerleger für Python-Quelltext in Code-Stücke (Task 049, docs/indizierung.md,
„Suche messen“).

Ein Code-Stück ist eine Funktion, eine Methode oder eine Klasse (die Klasse
ohne ihre Methoden, mit Docstring und Attributen); der Modulkopf (ohne
Imports, mit Docstring und Konstanten) ist ein eigenes Stück. Verschachtelte
Funktionen gehören zu ihrer Funktion. Die id ist pfad::symbol; tragen
mehrere Definitionen einer Datei denselben Symbolpfad (etwa Getter und Setter
einer Property), bekommt die zweite und jede weitere ein #2, #3 … dahinter,
damit die id eindeutig bleibt. Das Messprogramm (main.go, code.go)
liest die Ausgabe als JSONL.

Nur Python 3 mit Standardbibliothek (ast). Zwei Befehle:

    codechunks.py chunk --repo DIR [--rev REV] [--exclude GLOB ...] [--max-chars N] [--stats DATEI]
        Stücke aller .py-Dateien eines Git-Repos auf dem Stand REV (Standard
        HEAD) als JSONL nach stdout: id, path, symbol, start, end, kind, text,
        idents, truncated. Dateien, die sich nicht parsen lassen, zählen in
        den Statistiken.

    codechunks.py locate --repo DIR < verweise.jsonl
        Je Zeile {"rev", "path", "line"} das umschließende Stück auf dem Stand
        rev: {"rev", "path", "line", "symbol", "kind", "start", "end"}; symbol
        ist null, wenn die Datei fehlt oder sich nicht parsen lässt.

Gelesen wird nur aus Git-Objekten (git ls-tree, git cat-file), nie aus dem
Arbeitsbaum: So ist der Stand fest und ein älterer Commit gleich zu lesen.
"""

import argparse
import ast
import fnmatch
import json
import platform
import subprocess
import sys

# Die Fassung der Zerlegung: steigt, wenn sich Stücke oder Text ändern.
VERSION = 2

DEFAULT_EXCLUDES = [
    "*/migrations/*",
    "migrations/*",
    "tests/*",
    "*/tests/*",
    "test/*",
    "*/test/*",
    "test_*.py",
    "*/test_*.py",
    "*_test.py",
    "*/conftest.py",
    "conftest.py",
    "*/tests.py",
    "tests.py",
]

MODULE = "<module>"


def git(repo, *args, data=None):
    return subprocess.run(["git", "-C", repo, *args], input=data, capture_output=True, check=True).stdout


def list_files(repo, rev):
    # -z: ohne gibt Git Pfade mit Nicht-ASCII-Zeichen in Anführungszeichen
    # und mit Escapes aus (core.quotepath), dann endet keiner auf .py.
    out = git(repo, "ls-tree", "-r", "-z", "--name-only", rev).decode("utf-8")
    return [p for p in out.split("\0") if p.endswith(".py")]


def excluded(path, patterns):
    return any(fnmatch.fnmatchcase(path, p) for p in patterns)


class Blobs:
    """Liest Dateien eines Standes über einen laufenden git cat-file --batch."""

    def __init__(self, repo):
        self.proc = subprocess.Popen(["git", "-C", repo, "cat-file", "--batch"], stdin=subprocess.PIPE,
                                     stdout=subprocess.PIPE)

    def read(self, rev, path):
        self.proc.stdin.write(f"{rev}:{path}\n".encode("utf-8"))
        self.proc.stdin.flush()
        header = self.proc.stdout.readline().decode("utf-8").split()
        if len(header) < 2 or header[1] == "missing":
            return None
        size = int(header[2])
        data = self.proc.stdout.read(size)
        self.proc.stdout.read(1)
        return data

    def close(self):
        self.proc.stdin.close()
        self.proc.wait()


def start_line(node):
    """Erste Zeile eines def oder class samt Dekoratoren."""
    lines = [node.lineno] + [d.lineno for d in getattr(node, "decorator_list", [])]
    return min(lines)


def is_def(node):
    return isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef))


def nested_bodies(node):
    """Die Anweisungslisten in if/try/with/for/while auf derselben Ebene, in
    denen Definitionen stehen können."""
    for field in ("body", "orelse", "finalbody"):
        yield from getattr(node, field, []) or []
    for h in getattr(node, "handlers", []) or []:
        yield from h.body
    for c in getattr(node, "cases", []) or []:
        yield from c.body


def level_defs(stmts):
    """Definitionen einer Ebene, auch in if/try/with auf dieser Ebene."""
    for s in stmts:
        if is_def(s):
            yield s
        elif isinstance(s, (ast.If, ast.Try, ast.With, ast.AsyncWith, ast.For, ast.AsyncFor, ast.While,
                            ast.Match)) or type(s).__name__ == "TryStar":
            yield from level_defs(list(nested_bodies(s)))


def level_imports(stmts):
    for s in stmts:
        if isinstance(s, (ast.Import, ast.ImportFrom)):
            yield s
        elif not is_def(s) and (isinstance(s, (ast.If, ast.Try, ast.With, ast.AsyncWith)) or
                                type(s).__name__ == "TryStar"):
            yield from level_imports(list(nested_bodies(s)))


def idents_of(node):
    """Bezeichner eines Teilbaums in der Reihenfolge des Auftretens, je einmal:
    Namen, Attribute, Argumente, Definitionen."""
    found = []
    for n in ast.walk(node):
        name = None
        if isinstance(n, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
            name = n.name
        elif isinstance(n, ast.Name):
            name = n.id
        elif isinstance(n, ast.Attribute):
            name = n.attr
        elif isinstance(n, (ast.arg, ast.keyword)):
            name = n.arg
        if name:
            found.append((getattr(n, "lineno", 0), getattr(n, "col_offset", 0), name))
    seen, out = set(), []
    for _, _, name in sorted(found):
        if name not in seen:
            seen.add(name)
            out.append(name)
    return out


def chunk_source(path, source, max_chars=0):
    """Die Stücke einer Datei als Liste von dicts; ValueError/SyntaxError, wenn
    sie sich nicht parsen lässt."""
    tree = ast.parse(source, filename=path)
    lines = source.splitlines()
    n = len(lines)
    out = []

    def text_of(ranges):
        parts = []
        for a, b in ranges:
            parts.extend(lines[a - 1:b])
        return "\n".join(parts).strip("\n")

    def emit(symbol, kind, start, end, body, node):
        header = " › ".join([path] + ([] if symbol == MODULE else symbol.split(".")))
        text = header + "\n\n" + body
        truncated = False
        if max_chars and len(text) > max_chars:
            text, truncated = text[:max_chars], True
        out.append({
            "id": f"{path}::{symbol}",
            "path": path,
            "symbol": symbol,
            "start": start,
            "end": end,
            "kind": kind,
            "text": text,
            "idents": idents_of(node) if node is not None else [],
            "truncated": truncated,
            "chars": len(header) + 2 + len(body),
        })

    def minus(start, end, holes):
        """Zeilenbereiche von start bis end ohne die Löcher (sortiert)."""
        ranges, cur = [], start
        for a, b in sorted(holes):
            if a > cur:
                ranges.append((cur, a - 1))
            cur = max(cur, b + 1)
        if cur <= end:
            ranges.append((cur, end))
        return ranges

    def walk(node, prefix):
        name = prefix + node.name
        start, end = start_line(node), node.end_lineno
        if isinstance(node, ast.ClassDef):
            inner = list(level_defs(node.body))
            holes = [(start_line(d), d.end_lineno) for d in inner]
            emit(name, "class", start, end, text_of(minus(start, end, holes)), node)
            for d in inner:
                walk(d, name + ".")
        else:
            kind = "method" if prefix and prefix_is_class.get(prefix) else "function"
            emit(name, kind, start, end, text_of([(start, end)]), node)

    # Welche Präfixe Klassen sind: Methoden heißen method, Funktionen function.
    prefix_is_class = {}

    def mark(nodes, prefix):
        for d in nodes:
            if isinstance(d, ast.ClassDef):
                p = prefix + d.name + "."
                prefix_is_class[p] = True
                mark(level_defs(d.body), p)

    top = list(level_defs(tree.body))
    mark(top, "")
    holes = [(start_line(d), d.end_lineno) for d in top]
    holes += [(i.lineno, i.end_lineno) for i in level_imports(tree.body)]
    head = text_of(minus(1, n, holes)) if n else ""
    module_out = len(out)
    for d in top:
        walk(d, "")
    if head.strip():
        mod = ast.Module(body=[s for s in tree.body if not is_def(s) and not isinstance(s, (ast.Import,
                                                                                          ast.ImportFrom))],
                         type_ignores=[])
        emit(MODULE, "module", 1, n, head, mod)
        out.insert(module_out, out.pop())
    seen = {}
    for c in out:
        n = seen[c["id"]] = seen.get(c["id"], 0) + 1
        if n > 1:
            c["id"] += f"#{n}"
    return out


def locate(chunks, line):
    """Das innerste Stück, das die Zeile enthält; der Modulkopf umfasst die
    ganze Datei, zählt aber nur für Zeilen außerhalb aller Definitionen."""
    best = None
    for c in chunks:
        if c["start"] <= line <= c["end"]:
            if best is None or (c["end"] - c["start"]) < (best["end"] - best["start"]):
                best = c
    return best


def percentiles(values, qs=(0.5, 0.9, 0.95, 0.99, 1.0)):
    if not values:
        return {}
    s = sorted(values)
    return {f"p{int(q * 100)}": s[min(len(s) - 1, max(0, int(round(q * len(s))) - 1))] for q in qs}


def cmd_chunk(args):
    rev = git(args.repo, "rev-parse", args.rev).decode().strip()
    excludes = args.exclude if args.exclude else DEFAULT_EXCLUDES
    files = list_files(args.repo, rev)
    kept = [p for p in files if not excluded(p, excludes)]
    blobs = Blobs(args.repo)
    failed, chunks_n, truncated, sizes, by_kind, lines_total = [], 0, 0, [], {}, 0
    try:
        for path in kept:
            data = blobs.read(rev, path)
            try:
                source = data.decode("utf-8")
                chunks = chunk_source(path, source, args.max_chars)
            except (SyntaxError, ValueError, UnicodeDecodeError) as e:
                failed.append({"path": path, "error": type(e).__name__})
                continue
            lines_total += len(source.splitlines())
            for c in chunks:
                chunks_n += 1
                truncated += c["truncated"]
                sizes.append(c["chars"])
                by_kind[c["kind"]] = by_kind.get(c["kind"], 0) + 1
                sys.stdout.write(json.dumps(c, ensure_ascii=False) + "\n")
    finally:
        blobs.close()
    stats = {
        "version": VERSION,
        "python": platform.python_version(),
        "rev": rev,
        "files_py": len(files),
        "files_excluded": len(files) - len(kept),
        "files_chunked": len(kept) - len(failed),
        "lines": lines_total,
        "parse_failures": failed,
        "chunks": chunks_n,
        "by_kind": by_kind,
        "max_chars": args.max_chars,
        "truncated": truncated,
        "chars": percentiles(sizes),
    }
    if args.stats:
        with open(args.stats, "w", encoding="utf-8") as f:
            json.dump(stats, f, ensure_ascii=False, indent=1)
    print(json.dumps({k: v for k, v in stats.items() if k != "parse_failures"} |
                     {"parse_failures": len(failed)}, ensure_ascii=False), file=sys.stderr)


def cmd_locate(args):
    blobs = Blobs(args.repo)
    cache = {}
    try:
        for raw in sys.stdin:
            if not raw.strip():
                continue
            ref = json.loads(raw)
            key = (ref["rev"], ref["path"])
            if key not in cache:
                data = blobs.read(ref["rev"], ref["path"])
                try:
                    cache[key] = None if data is None else chunk_source(ref["path"], data.decode("utf-8"))
                except (SyntaxError, ValueError, UnicodeDecodeError):
                    cache[key] = None
            out = dict(ref, symbol=None, kind=None, start=None, end=None)
            if cache[key] is not None:
                c = locate(cache[key], int(ref["line"]))
                if c is not None:
                    out.update(symbol=c["symbol"], kind=c["kind"], start=c["start"], end=c["end"])
            sys.stdout.write(json.dumps(out, ensure_ascii=False) + "\n")
    finally:
        blobs.close()


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    sub = ap.add_subparsers(dest="cmd", required=True)
    c = sub.add_parser("chunk", help="Stücke eines Standes als JSONL")
    c.add_argument("--repo", required=True)
    c.add_argument("--rev", default="HEAD")
    c.add_argument("--exclude", action="append", help="Glob auf den Pfad; ohne: Tests und Migrationen")
    c.add_argument("--max-chars", type=int, default=0, help="Text je Stück kürzen (0: nie)")
    c.add_argument("--stats", help="Statistik als JSON in diese Datei")
    c.set_defaults(fn=cmd_chunk)
    lo = sub.add_parser("locate", help="umschließendes Stück je Verweis")
    lo.add_argument("--repo", required=True)
    lo.set_defaults(fn=cmd_locate)
    args = ap.parse_args(argv)
    args.fn(args)


if __name__ == "__main__":
    main()
