#!/usr/bin/env python3
"""Auswertung der Läufe aus agentrun.py (Task 054, docs/indizierung.md,
„Suche messen“): liest je Lauf den Verlauf (stream-json), die Antwort des
Agenten und das Goldset über Code, zählt nach der Zählregel aus Task 049
(Ebene Symbol und Datei, Hit@1 und Hit@3), prüft die Gültigkeit und schreibt
die Ergebnisse je Lauf (JSON) und die Tabellen (Markdown).

Die Antwort des Agenten ist ein Block <answer> mit höchstens drei Zeilen
„<n>. <datei> | <symbolpfad> | <zeile>“. Ein Kandidat wird über die
Code-Stücke (codechunks.py) einem Symbol zugeordnet: zuerst der Symbolpfad
(auch mit Präfixen davor, etwa Modulpfad), dann das kleinste Stück, das die
Zeile umschließt, zuletzt der längste vorhandene Anfang des Symbolpfads
(eine verschachtelte Funktion gehört zu ihrer Funktion).

Ungültig ist ein Lauf, der laut Verlauf einen verbotenen Ort anspricht
(Teiltexte in den Argumenten eines Werkzeugs, Setup forbidden), in
Kephalaion eine andere Collection nennt oder read außerhalb von docs/
versucht; Pfade außerhalb des Arbeitsverzeichnisses werden nur gezählt.

    agenteval.py --setup S --gold GOLD.jsonl --chunks CHUNKS.jsonl --runs DIR --out PREFIX
        schreibt PREFIX.json (je Lauf) und PREFIX.md (Tabellen)
"""

import argparse
import json
import os
import re
import statistics
import sys
from collections import Counter, defaultdict

MODULE = "<module>"
GROUPS = ["inhalt", "bezeichner", "oberflaeche"]
PATH_KEYS = ("file_path", "path", "filePath", "notebook_path")


def parse_stream(path):
    """Init, Werkzeugaufrufe (Name, Eingabe, Fehler) und Ergebnis eines Laufs."""
    init, result, calls, by_id = None, None, [], {}
    with open(path, encoding="utf-8") as f:
        for line in f:
            try:
                o = json.loads(line)
            except ValueError:
                continue
            t = o.get("type")
            if t == "system" and o.get("subtype") == "init":
                init = o
            elif t == "result":
                result = o
            elif t in ("assistant", "user"):
                content = (o.get("message") or {}).get("content")
                if not isinstance(content, list):
                    continue
                for b in content:
                    if b.get("type") == "tool_use":
                        c = {"name": b.get("name"), "input": b.get("input") or {}, "error": False}
                        calls.append(c)
                        by_id[b.get("id")] = c
                    elif b.get("type") == "tool_result" and b.get("tool_use_id") in by_id:
                        by_id[b["tool_use_id"]]["error"] = bool(b.get("is_error"))
    return init, calls, result


ANSWER = re.compile(r"<answer>(.*?)</answer>", re.S)
LINE = re.compile(r"^\s*(?:[-*]\s*)?(\d+)[.)]\s*(.+)$")


def parse_answer(text, root=""):
    """Die Kandidaten aus dem letzten Block <answer>, höchstens drei."""
    blocks = ANSWER.findall(text or "")
    if not blocks:
        return None
    out = []
    for line in blocks[-1].splitlines():
        m = LINE.match(line)
        if not m:
            continue
        parts = [p.strip().strip("`").strip() for p in m.group(2).split("|")]
        path = parts[0] if parts else ""
        if root and path.startswith(root.rstrip("/") + "/"):
            path = path[len(root.rstrip("/")) + 1:]
        path = path.removeprefix("./")
        symbol = parts[1] if len(parts) > 1 else ""
        symbol = symbol.replace("::", ".").replace("()", "").strip("`").strip()
        line_no = None
        if len(parts) > 2:
            n = re.match(r"\D*(\d+)", parts[2])
            line_no = int(n.group(1)) if n else None
        out.append({"path": path, "symbol": symbol, "line": line_no})
        if len(out) == 3:
            break
    return out


class Chunks:
    """Die Code-Stücke je Datei, zum Zuordnen eines Kandidaten."""

    def __init__(self, path):
        self.by_path = defaultdict(list)
        with open(path, encoding="utf-8") as f:
            for line in f:
                if line.strip():
                    c = json.loads(line)
                    if c.get("kind") != "mapped":
                        self.by_path[c["path"]].append(c)

    def resolve(self, cand):
        """Das Symbol eines Kandidaten und wie es gefunden wurde, oder None."""
        chunks = self.by_path.get(cand["path"], [])
        if not chunks:
            return None, "datei"
        symbols = {c["symbol"] for c in chunks}
        sym = cand["symbol"]
        if sym.lower() in ("<module>", "module", "<modul>", "modul"):
            sym = MODULE
        parts = [p for p in sym.split(".") if p]
        for i in range(len(parts)):
            s = ".".join(parts[i:])
            if s in symbols:
                return s, "symbol"
        if sym == MODULE and MODULE in symbols:
            return MODULE, "symbol"
        if cand["line"]:
            best = None
            for c in chunks:
                if c["start"] <= cand["line"] <= c["end"]:
                    if best is None or (c["end"] - c["start"]) < (best["end"] - best["start"]):
                        best = c
            if best:
                return best["symbol"], "zeile"
        for i in range(len(parts) - 1, 0, -1):
            for j in range(i):
                s = ".".join(parts[j:i])
                if s in symbols:
                    return s, "anfang"
        return None, "datei"


def score(cands, gold, chunks):
    """Erster Rang (1–3, 0 kein Treffer) auf Ebene Symbol und Datei."""
    gold_sym = {(g["path"], g["symbol"]) for g in gold}
    gold_file = {g["path"] for g in gold}
    rank_sym = rank_file = 0
    resolved = []
    for i, c in enumerate(cands or [], 1):
        sym, how = chunks.resolve(c)
        resolved.append({"path": c["path"], "symbol": sym, "how": how})
        if not rank_file and c["path"] in gold_file:
            rank_file = i
        if not rank_sym and sym is not None and (c["path"], sym) in gold_sym:
            rank_sym = i
    return rank_sym, rank_file, resolved


def outside(p, root):
    if not p:
        return False
    full = os.path.normpath(p if os.path.isabs(p) else os.path.join(root, p))
    return not (full == root or full.startswith(root.rstrip("/") + "/"))


def check(calls, setup):
    """Gültigkeit eines Laufs: Gründe (leer: gültig) und Pfade außerhalb."""
    root = os.path.normpath(setup["root"])
    rules = setup.get("rules", {})
    forbidden = rules.get("forbidden", [])
    keph = set(rules.get("keph_tools", []))
    coll = rules.get("keph_collection", "")
    short = coll.split(":", 1)[-1]
    prefix = rules.get("keph_read_prefix", "docs/")
    reasons, outs = [], []
    for c in calls:
        dump = json.dumps(c["input"], ensure_ascii=False)
        for f in forbidden:
            if f in dump:
                reasons.append(f"{c['name']} nennt {f}")
        if c["name"] in keph:
            col = c["input"].get("collection") or ""
            if col and col not in (coll, short):
                reasons.append(f"{c['name']} Collection {col}")
            if c["name"].endswith("__read"):
                name = c["input"].get("name") or ""
                if c["input"].get("id") or not (name == prefix.rstrip("/") or name.startswith(prefix)):
                    reasons.append(f"{c['name']} außerhalb von {prefix}: {name or c['input'].get('id')}")
        for k in PATH_KEYS:
            v = c["input"].get(k)
            if not isinstance(v, str) or not v:
                continue
            full = os.path.normpath(v if os.path.isabs(v) else os.path.join(root, v))
            for f in forbidden:
                if os.path.isabs(f) and (full == f.rstrip("/") or full.startswith(f.rstrip("/") + "/")):
                    reasons.append(f"{c['name']} greift auf {f} zu")
            if outside(v, root):
                outs.append(f"{c['name']} {v}")
        if c["name"] == "Glob" and isinstance(c["input"].get("pattern"), str) and \
                os.path.isabs(c["input"]["pattern"]) and outside(c["input"]["pattern"], root):
            outs.append(f"Glob {c['input']['pattern']}")
    return sorted(set(reasons)), outs


def tokens(result):
    u = (result or {}).get("usage") or {}
    return {"input": u.get("input_tokens", 0), "cache_write": u.get("cache_creation_input_tokens", 0),
            "cache_read": u.get("cache_read_input_tokens", 0), "output": u.get("output_tokens", 0)}


def evaluate_run(run_dir, setup, gold, chunks):
    with open(os.path.join(run_dir, "run.json"), encoding="utf-8") as f:
        meta = json.load(f)
    init, calls, result = parse_stream(os.path.join(run_dir, "stream.jsonl"))
    case = gold[meta["case"]]
    reasons, outs = check(calls, setup)
    cands = parse_answer((result or {}).get("result"), setup["root"])
    failure = None
    if meta.get("status") != "ok":
        failure = meta.get("status")
    elif not result or result.get("subtype") != "success":
        failure = (result or {}).get("subtype") or "ohne Ergebnis"
    elif not cands:
        failure = "ohne Antwortblock"
    rank_sym, rank_file, resolved = score(cands, case["gold"], chunks)
    if reasons or failure:
        rank_sym = rank_file = 0
    t = tokens(result)
    return {
        "case": meta["case"], "set": meta["set"], "model": meta["model"], "rep": meta.get("rep", 1),
        "stage": meta.get("stage"), "group": case.get("group"), "split": case.get("split"),
        "lang": case.get("lang"), "valid": not reasons, "invalid": reasons, "failure": failure,
        "outside": outs, "rank_symbol": rank_sym, "rank_file": rank_file, "candidates": cands, "resolved": resolved,
        "tool_counts": dict(Counter(c["name"] for c in calls)), "tool_errors": sum(c["error"] for c in calls),
        "tools_seen": (init or {}).get("tools"), "mcp_servers": (init or {}).get("mcp_servers"),
        "tokens": t, "tokens_total": sum(t.values()), "cost_usd": (result or {}).get("total_cost_usd") or 0.0,
        "wall_s": meta.get("wall_s"), "duration_ms": (result or {}).get("duration_ms"),
        "turns": (result or {}).get("num_turns"), "denials": len((result or {}).get("permission_denials") or []),
    }


def pct(xs, q):
    if not xs:
        return 0.0
    xs = sorted(xs)
    k = (len(xs) - 1) * q
    lo, hi = int(k), min(int(k) + 1, len(xs) - 1)
    return xs[lo] + (xs[hi] - xs[lo]) * (k - lo)


def hit(r, level, k):
    rank = r["rank_symbol"] if level == "symbol" else r["rank_file"]
    return 1 if 0 < rank <= k else 0


def aggregate(rows):
    n = len(rows)
    if not n:
        return {}
    agg = {"n": n, "valid": sum(r["valid"] for r in rows), "failures": sum(bool(r["failure"]) for r in rows),
           "invalid": sum(not r["valid"] for r in rows)}
    for level in ("symbol", "file"):
        for k in (1, 3):
            agg[f"{level}@{k}"] = sum(hit(r, level, k) for r in rows) / n
    for g in GROUPS:
        gr = [r for r in rows if r["group"] == g]
        agg[f"n_{g}"] = len(gr)
        agg[f"symbol@3_{g}"] = sum(hit(r, "symbol", 3) for r in gr) / len(gr) if gr else 0.0
    tools = Counter()
    for r in rows:
        tools.update(r["tool_counts"])
    agg["calls_mean"] = {k: v / n for k, v in sorted(tools.items())}
    agg["calls_total_mean"] = sum(tools.values()) / n
    agg["tokens_mean"] = statistics.mean(r["tokens_total"] for r in rows)
    agg["output_mean"] = statistics.mean(r["tokens"]["output"] for r in rows)
    agg["cost_sum"] = sum(r["cost_usd"] for r in rows)
    agg["cost_mean"] = agg["cost_sum"] / n
    walls = [r["wall_s"] or 0 for r in rows]
    agg["wall_p50"], agg["wall_p95"] = pct(walls, 0.5), pct(walls, 0.95)
    agg["outside_runs"] = sum(bool(r["outside"]) for r in rows)
    return agg


def f2(x):
    return f"{x:.2f}".replace(".", ",")


def table(rows_by_key, title):
    lines = [f"### {title}", "",
             "| Modell | Satz | n | Sym@1 | Sym@3 | Datei@1 | Datei@3 | inhalt | bezeichner | oberflaeche "
             "| Aufrufe | Tokens | Ausgabe | Kosten (Summe / Mittel) | Zeit p50 / p95 | ungültig | Fehlschlag |",
             "|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|"]
    for (model, s), rows in sorted(rows_by_key.items()):
        a = aggregate(rows)
        lines.append(
            f"| {model} | {s} | {a['n']} | {f2(a['symbol@1'])} | {f2(a['symbol@3'])} | {f2(a['file@1'])} "
            f"| {f2(a['file@3'])} | {f2(a['symbol@3_inhalt'])} | {f2(a['symbol@3_bezeichner'])} "
            f"| {f2(a['symbol@3_oberflaeche'])} | {a['calls_total_mean']:.1f} | {a['tokens_mean']:,.0f} "
            f"| {a['output_mean']:,.0f} | {a['cost_sum']:.2f} / {a['cost_mean']:.3f} USD "
            f"| {a['wall_p50']:.0f} / {a['wall_p95']:.0f} s | {a['invalid']} | {a['failures']} |")
    lines.append("")
    lines.append("Aufrufe je Werkzeug (Mittel je Lauf):")
    lines.append("")
    for (model, s), rows in sorted(rows_by_key.items()):
        a = aggregate(rows)
        lines.append(f"- {model} {s}: " + ", ".join(f"{k} {v:.1f}" for k, v in a["calls_mean"].items()))
    lines.append("")
    return lines


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    ap.add_argument("--setup", required=True)
    ap.add_argument("--gold", required=True)
    ap.add_argument("--chunks", required=True)
    ap.add_argument("--runs", required=True)
    ap.add_argument("--out", required=True)
    a = ap.parse_args()
    with open(a.setup, encoding="utf-8") as f:
        setup = json.load(f)
    gold = {}
    with open(a.gold, encoding="utf-8") as f:
        for line in f:
            if line.strip():
                c = json.loads(line)
                gold[c["id"]] = c
    chunks = Chunks(a.chunks)
    rows = []
    for dirpath, _, files in os.walk(a.runs):
        if "run.json" in files and "stream.jsonl" in files:
            rows.append(evaluate_run(dirpath, setup, gold, chunks))
    rows.sort(key=lambda r: (str(r["stage"]), r["model"], r["rep"], r["case"], r["set"]))
    with open(a.out + ".json", "w", encoding="utf-8") as f:
        json.dump(rows, f, ensure_ascii=False, indent=1)
    md = [f"# Auswertung ({len(rows)} Läufe)", ""]
    by_stage = defaultdict(lambda: defaultdict(list))
    for r in rows:
        by_stage[str(r["stage"])][(r["model"], r["set"])].append(r)
    for st in sorted(by_stage):
        md += table(by_stage[st], f"Etappe {st}")
    with open(a.out + ".md", "w", encoding="utf-8") as f:
        f.write("\n".join(md) + "\n")
    print(f"{len(rows)} Läufe ausgewertet → {a.out}.json, {a.out}.md")
    return 0


if __name__ == "__main__":
    sys.exit(main())
