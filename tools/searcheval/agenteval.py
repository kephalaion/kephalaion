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

Mit "answer": "doc" im Setup (Task 055, Versuch auf dem Doku-Goldset)
nennt der Agent statt Code-Stellen Abschnitte der Doku, je Zeile
„<n>. <dokument> | <anker>“ (oder „<dokument>#<anker>“); gezählt wird auf
Ebene Abschnitt (Gold-Abschnitt unter den Kandidaten) und Dokument, je
Sprache, mit und ohne Fälle mit unanswered. Dazu aus dem Verlauf: read je
Lauf, read auf einen Anker, den eine frühere Antwort von search unter also
nannte, und ob ein Gold-Abschnitt dort stand. Code-Stücke braucht es dann
nicht.

Ungültig ist ein Lauf, der laut Verlauf einen verbotenen Ort anspricht
(Teiltexte in den Argumenten eines Werkzeugs, Setup forbidden), in
Kephalaion eine andere Collection nennt, read außerhalb von docs/ oder
search mit path außerhalb von docs/ versucht, oder — in einem Satz mit
"no_also" — eine Antwort von search mit dem Feld also bekam; Pfade außerhalb
des Arbeitsverzeichnisses werden nur gezählt.

    agenteval.py --setup S --gold GOLD.jsonl [--chunks CHUNKS.jsonl] --runs DIR --out PREFIX
        schreibt PREFIX.json (je Lauf) und PREFIX.md (Tabellen)
"""

import argparse
import math
import json
import os
import re
import statistics
import sys
from collections import Counter, defaultdict

MODULE = "<module>"
GROUPS = ["inhalt", "bezeichner", "oberflaeche"]
LANGS = ["de", "en", "ident"]
PATH_KEYS = ("file_path", "path", "filePath", "notebook_path")


def result_text(block):
    """Der Text eines tool_result: eine Zeichenkette oder Textblöcke."""
    c = block.get("content")
    if isinstance(c, str):
        return c
    if isinstance(c, list):
        return "".join(x.get("text", "") for x in c if isinstance(x, dict))
    return ""


def parse_stream(path):
    """Init, Werkzeugaufrufe (Name, Eingabe, Fehler, Text der Antwort) und
    Ergebnis eines Laufs."""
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
                        if "content" in b:
                            by_id[b["tool_use_id"]]["output"] = result_text(b)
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


def parse_doc_answer(text):
    """Die Abschnitte aus dem letzten Block <answer>, höchstens drei: je
    Zeile Dokument und Anker, getrennt durch | oder #."""
    blocks = ANSWER.findall(text or "")
    if not blocks:
        return None
    out = []
    for line in blocks[-1].splitlines():
        m = LINE.match(line)
        if not m:
            continue
        parts = [p.strip().strip("`").strip() for p in m.group(2).split("|")]
        doc, anchor = parts[0], parts[1] if len(parts) > 1 else ""
        if "#" in doc:
            doc, _, a = doc.partition("#")
            anchor = anchor or a
        doc = doc.strip().strip("`").removeprefix("./")
        anchor = anchor.strip().strip("`").lstrip("#").strip()
        out.append({"doc": doc, "anchor": anchor})
        if len(out) == 3:
            break
    return out


def score_doc(cands, gold):
    """Erster Rang (1–3, 0 kein Treffer) auf Ebene Abschnitt und Dokument."""
    gold_sec = {(g["doc"], g["anchor"]) for g in gold}
    gold_doc = {g["doc"] for g in gold}
    rank_sec = rank_doc = 0
    for i, c in enumerate(cands or [], 1):
        if not rank_doc and c["doc"] in gold_doc:
            rank_doc = i
        if not rank_sec and (c["doc"], c["anchor"]) in gold_sec:
            rank_sec = i
    return rank_sec, rank_doc


def search_hits(output):
    """Die Treffer einer Antwort von search: (Dokument, Anker, also-Anker)."""
    try:
        o = json.loads(output or "")
    except ValueError:
        return None
    if not isinstance(o, dict):
        return None
    out = []
    for r in o.get("results") or []:
        for h in r.get("hits") or []:
            also = [a.get("anchor", "") for a in h.get("also") or []] if "also" in h else None
            out.append((h.get("name", ""), (h.get("section") or {}).get("anchor", ""), also))
    return out


def also_usage(calls, gold, search_tool, read_tool):
    """Aus der Folge der Aufrufe: read gesamt, read auf einen Anker, den eine
    frühere Antwort von search unter also nannte, ob ein Gold-Abschnitt dort
    stand und ob irgendeine Antwort das Feld also trug."""
    gold_sec = {(g["doc"], g["anchor"]) for g in gold}
    also_seen, reads, also_reads, gold_in_also, field = set(), 0, 0, False, False
    for c in calls:
        if c["name"] == search_tool:
            for name, _, also in search_hits(c.get("output")) or []:
                if also is None:
                    continue
                field = True
                for a in also:
                    also_seen.add((name, a))
                    if (name, a) in gold_sec:
                        gold_in_also = True
        elif c["name"] == read_tool:
            reads += 1
            key = (c["input"].get("name") or "", c["input"].get("section") or "")
            if key[1] and key in also_seen:
                also_reads += 1
    return {"reads": reads, "also_reads": also_reads, "gold_in_also": gold_in_also, "also_field": field}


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
            path = c["input"].get("path")
            if c["name"].endswith("__search") and path and not (
                    path.rstrip("/") == prefix.rstrip("/") or path.startswith(prefix)):
                reasons.append(f"{c['name']} path außerhalb von {prefix}: {path}")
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


def keph_tool(setup, suffix):
    for t in setup.get("rules", {}).get("keph_tools", []):
        if t.endswith(suffix):
            return t
    return None


def evaluate_doc_run(meta, setup, case, init, calls, result):
    """Ein Lauf auf dem Doku-Goldset (answer doc)."""
    reasons, outs = check(calls, setup)
    use = also_usage(calls, case.get("gold") or [], keph_tool(setup, "__search"), keph_tool(setup, "__read"))
    if setup["sets"].get(meta["set"], {}).get("no_also") and use["also_field"]:
        reasons = sorted(set(reasons + ["Antwort von search mit also im Satz ohne also"]))
    cands = parse_doc_answer((result or {}).get("result"))
    failure = None
    if meta.get("status") != "ok":
        failure = meta.get("status")
    elif not result or result.get("subtype") != "success":
        failure = (result or {}).get("subtype") or "ohne Ergebnis"
    elif not cands:
        failure = "ohne Antwortblock"
    rank_sec, rank_doc = score_doc(cands, case.get("gold") or [])
    if reasons or failure:
        rank_sec = rank_doc = 0
    t = tokens(result)
    return {
        "case": meta["case"], "set": meta["set"], "model": meta["model"], "rep": meta.get("rep", 1),
        "stage": meta.get("stage"), "group": case.get("lang"), "lang": case.get("lang"),
        "split": meta.get("split"), "unanswered": "unanswered" in (case.get("flags") or []),
        "valid": not reasons, "invalid": reasons, "failure": failure, "outside": outs,
        "rank_section": rank_sec, "rank_doc": rank_doc, "candidates": cands,
        "tool_counts": dict(Counter(c["name"] for c in calls)), "tool_errors": sum(c["error"] for c in calls),
        "reads": use["reads"], "also_reads": use["also_reads"], "gold_in_also": use["gold_in_also"],
        "tools_seen": (init or {}).get("tools"), "mcp_servers": (init or {}).get("mcp_servers"),
        "tokens": t, "tokens_total": sum(t.values()), "tokens_nocache": t["input"] + t["cache_write"] + t["output"],
        "cost_usd": (result or {}).get("total_cost_usd") or 0.0,
        "wall_s": meta.get("wall_s"), "duration_ms": (result or {}).get("duration_ms"),
        "turns": (result or {}).get("num_turns"), "denials": len((result or {}).get("permission_denials") or []),
    }


def evaluate_run(run_dir, setup, gold, chunks):
    with open(os.path.join(run_dir, "run.json"), encoding="utf-8") as f:
        meta = json.load(f)
    init, calls, result = parse_stream(os.path.join(run_dir, "stream.jsonl"))
    case = gold[meta["case"]]
    if setup.get("answer") == "doc":
        return evaluate_doc_run(meta, setup, case, init, calls, result)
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


def doc_hit(r, level, k):
    rank = r["rank_section"] if level == "section" else r["rank_doc"]
    return 1 if 0 < rank <= k else 0


def aggregate_doc(rows):
    """Kennzahlen eines Satzes auf dem Doku-Goldset."""
    n = len(rows)
    if not n:
        return {}
    agg = {"n": n, "failures": sum(bool(r["failure"]) for r in rows), "invalid": sum(not r["valid"] for r in rows)}
    for level in ("section", "doc"):
        for k in (1, 3):
            agg[f"{level}@{k}"] = sum(doc_hit(r, level, k) for r in rows) / n
    for g in LANGS:
        gr = [r for r in rows if r["lang"] == g]
        agg[f"n_{g}"] = len(gr)
        agg[f"section@3_{g}"] = sum(doc_hit(r, "section", 3) for r in gr) / len(gr) if gr else 0.0
    ans = [r for r in rows if not r.get("unanswered")]
    agg["n_answered"] = len(ans)
    agg["section@3_answered"] = sum(doc_hit(r, "section", 3) for r in ans) / len(ans) if ans else 0.0
    tools = Counter()
    for r in rows:
        tools.update(r["tool_counts"])
    agg["calls_mean"] = {k: v / n for k, v in sorted(tools.items())}
    agg["calls_total_mean"] = sum(tools.values()) / n
    agg["reads_mean"] = sum(r["reads"] for r in rows) / n
    agg["also_reads_mean"] = sum(r["also_reads"] for r in rows) / n
    agg["also_read_runs"] = sum(r["also_reads"] > 0 for r in rows)
    agg["gold_in_also_runs"] = sum(bool(r["gold_in_also"]) for r in rows)
    agg["tokens_mean"] = statistics.mean(r["tokens_total"] for r in rows)
    agg["tokens_nocache_mean"] = statistics.mean(r["tokens_nocache"] for r in rows)
    agg["cost_sum"] = sum(r["cost_usd"] for r in rows)
    agg["cost_mean"] = agg["cost_sum"] / n
    walls = [r["wall_s"] or 0 for r in rows]
    agg["wall_p50"], agg["wall_p95"] = pct(walls, 0.5), pct(walls, 0.95)
    return agg


def paired(rows_a, rows_b, level="section", k=3, only=None):
    """Gepaart je Fall, b gegen a: Fälle, Gewinne und Verluste (Hit@k)."""
    a = {r["case"]: r for r in rows_a}
    b = {r["case"]: r for r in rows_b}
    cases = sorted(c for c in a.keys() & b.keys() if only is None or c in only)
    wins = [c for c in cases if doc_hit(b[c], level, k) and not doc_hit(a[c], level, k)]
    losses = [c for c in cases if doc_hit(a[c], level, k) and not doc_hit(b[c], level, k)]
    return {"n": len(cases), "wins": wins, "losses": losses, "net": len(wins) - len(losses)}


def flips(rows_1, rows_2, level="section", k=3):
    """Paare aus Fall und Satz, deren Hit@k zwischen zwei Läufen kippt."""
    a = {(r["case"], r["set"]): r for r in rows_1}
    b = {(r["case"], r["set"]): r for r in rows_2}
    keys = sorted(a.keys() & b.keys())
    return sum(doc_hit(a[x], level, k) != doc_hit(b[x], level, k) for x in keys), len(keys)


def threshold(n, p, wins, losses):
    """Schwelle S für ein Netto jenseits des Rauschens: ⌈2·√max(n·p, G+V)⌉,
    mindestens 1 (Regel aus Task 055)."""
    return max(1, math.ceil(2 * math.sqrt(max(n * p, wins + losses))))


def median_ratio(rows_a, rows_b, key="tokens_nocache"):
    """Median der Verhältnisse b/a je Fall (gepaart)."""
    a = {r["case"]: r for r in rows_a}
    b = {r["case"]: r for r in rows_b}
    ratios = [b[c][key] / a[c][key] for c in a.keys() & b.keys() if a[c][key]]
    return statistics.median(ratios) if ratios else None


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


def table_doc(rows_by_key, title):
    lines = [f"### {title}", "",
             "| Modell | Satz | n | Abschnitt@1 | Abschnitt@3 | Dokument@1 | Dokument@3 | de | en | ident "
             "| ohne unanswered | Aufrufe | read | read auf also | Tokens ohne Cache-Lesen | Tokens | Kosten (Summe / Mittel) "
             "| Zeit p50 / p95 | ungültig | Fehlschlag |",
             "|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|"]
    for (model, s), rows in sorted(rows_by_key.items()):
        a = aggregate_doc(rows)
        lines.append(
            f"| {model} | {s} | {a['n']} | {f2(a['section@1'])} | {f2(a['section@3'])} | {f2(a['doc@1'])} "
            f"| {f2(a['doc@3'])} | {f2(a['section@3_de'])} | {f2(a['section@3_en'])} | {f2(a['section@3_ident'])} "
            f"| {f2(a['section@3_answered'])} | {a['calls_total_mean']:.1f} | {a['reads_mean']:.2f} "
            f"| {a['also_reads_mean']:.2f} ({a['also_read_runs']} Läufe) | {a['tokens_nocache_mean']:,.0f} "
            f"| {a['tokens_mean']:,.0f} | {a['cost_sum']:.2f} / {a['cost_mean']:.3f} USD "
            f"| {a['wall_p50']:.0f} / {a['wall_p95']:.0f} s | {a['invalid']} | {a['failures']} |")
    lines.append("")
    lines.append("Aufrufe je Werkzeug (Mittel je Lauf):")
    lines.append("")
    for (model, s), rows in sorted(rows_by_key.items()):
        a = aggregate_doc(rows)
        lines.append(f"- {model} {s}: " + ", ".join(f"{k} {v:.1f}" for k, v in a["calls_mean"].items()))
    lines.append("")
    return lines


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    ap.add_argument("--setup", required=True)
    ap.add_argument("--gold", required=True)
    ap.add_argument("--chunks", help="Code-Stücke, nur ohne answer doc")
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
    doc = setup.get("answer") == "doc"
    if not doc and not a.chunks:
        raise SystemExit("--chunks fehlt")
    chunks = None if doc else Chunks(a.chunks)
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
        md += (table_doc if doc else table)(by_stage[st], f"Etappe {st}")
    with open(a.out + ".md", "w", encoding="utf-8") as f:
        f.write("\n".join(md) + "\n")
    print(f"{len(rows)} Läufe ausgewertet → {a.out}.json, {a.out}.md")
    return 0


if __name__ == "__main__":
    sys.exit(main())
