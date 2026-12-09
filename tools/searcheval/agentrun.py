#!/usr/bin/env python3
"""Läufe für den Versuch mit dem Agenten (Task 054, docs/indizierung.md,
„Suche messen“): stellt einem frischen, isolierten Claude-Code-Agenten
(claude -p) eine Frage zum Code, mit genau einem Werkzeugsatz, und schreibt
den Verlauf (stream-json) und eine kurze Zusammenfassung je Lauf.

Was ein Werkzeugsatz ist, steht in einer Setup-Datei (JSON), nie hier: das
Arbeitsverzeichnis des Agenten (root), der Auftrag (prompt mit {question}
und {tools}), je Satz die eingebauten Werkzeuge, die MCP-Konfiguration, die
erlaubten Werkzeuge, ein Satz je Werkzeug für den Auftrag, Plugin-
Verzeichnisse und Pfade für PATH; dazu für alle Sätze deny, weitere Regeln
für --disallowedTools (etwa Read(//pfad/**) für Orte außerhalb der Kopie),
und restricted (--restricted: keine Werkzeuge, die Befehle ausführen, Datei-
werkzeuge nur im Arbeitsverzeichnis). Ohne eingebaute Werkzeuge (tools leer)
ist root ein leeres Verzeichnis und der Agent hat nur die MCP-Werkzeuge
seines Satzes (Task 055). Die Auswertung macht agenteval.py.

Nur Python 3 mit Standardbibliothek. Zwei Befehle:

    agentrun.py run --setup S --set NAME --model M --question TEXT --out DIR [--budget USD]
        Ein Lauf; DIR bekommt stream.jsonl, stderr.log und run.json. Mit --raw
        ist --question der ganze Auftrag, ohne Vorlage (Probelauf).

    agentrun.py batch --setup S --gold GOLD.jsonl --plan PLAN.jsonl --out-root DIR
                      [--parallel N] [--cost-limit USD] [--count-stages 3,4,5]
        Alle Läufe des Plans (je Zeile case, set, model, rep, stage), N
        zugleich; was schon ein run.json hat, läuft nicht noch einmal. Die
        Kosten (total_cost_usd) der gezählten Etappen werden laufend summiert;
        erreicht die Summe samt der laufenden Läufe die Grenze, startet kein
        Lauf mehr und der Befehl endet mit Code 3.
"""

import argparse
import concurrent.futures
import json
import os
import subprocess
import sys
import tempfile
import threading
import time

# Eingebaute Werkzeuge, die nie gehen: Befehle, Schreiben, Netz, Sub-Agenten.
ALWAYS_DENIED = ["Bash", "Edit", "Write", "NotebookEdit", "WebFetch", "WebSearch", "Agent", "Task"]

DEFAULT_TIMEOUT = 900  # Sekunden je Lauf


def load_setup(path):
    with open(path, encoding="utf-8") as f:
        setup = json.load(f)
    for key in ("root", "prompt", "sets"):
        if key not in setup:
            raise SystemExit(f"Setup: {key} fehlt")
    return setup


def prompt_for(setup, set_name, question):
    s = setup["sets"][set_name]
    tools = "\n".join(f"- {n}" for n in s.get("notes", []))
    return setup["prompt"].replace("{tools}", tools).replace("{question}", question)


def command_for(setup, set_name, model, budget):
    """Der Aufruf von claude für einen Lauf; der Auftrag kommt über stdin."""
    s = setup["sets"][set_name]
    cmd = [setup.get("claude", "claude"), "-p", "--model", model,
           "--output-format", "stream-json", "--verbose",
           "--setting-sources", "", "--strict-mcp-config",
           "--mcp-config", s["mcp"],
           "--tools", ",".join(s["tools"]),
           "--allowedTools", ",".join(s["allowed"]),
           "--disallowedTools", ",".join(ALWAYS_DENIED + setup.get("deny", [])),
           "--permission-mode", "dontAsk",
           "--no-session-persistence", "--disable-slash-commands",
           "--max-budget-usd", str(budget)]
    if setup.get("effort"):
        cmd += ["--effort", setup["effort"]]
    if setup.get("restricted"):
        cmd.append("--restricted")
    for d in s.get("plugin_dirs", []):
        cmd += ["--plugin-dir", d]
    return cmd


def clean_env(setup, set_name):
    """Die Umgebung ohne Variablen einer umgebenden Claude-Sitzung, mit den
    Pfaden des Satzes vorn in PATH."""
    env = {k: v for k, v in os.environ.items() if not k.startswith(("CLAUDE", "ANTHROPIC"))}
    extra = setup["sets"][set_name].get("path_prepend", [])
    if extra:
        env["PATH"] = os.pathsep.join(extra + [env.get("PATH", "")])
    return env


def summarize(stream_path):
    """Liest aus dem Verlauf das Ergebnis: Status, Kosten, Zeit, Antwort."""
    result, init = None, None
    with open(stream_path, encoding="utf-8") as f:
        for line in f:
            try:
                o = json.loads(line)
            except ValueError:
                continue
            if o.get("type") == "result":
                result = o
            elif o.get("type") == "system" and o.get("subtype") == "init":
                init = o
    out = {"result_subtype": None, "cost_usd": 0.0, "has_init": init is not None}
    if result:
        out.update(result_subtype=result.get("subtype"), is_error=result.get("is_error"),
                   cost_usd=result.get("total_cost_usd") or 0.0, duration_ms=result.get("duration_ms"),
                   num_turns=result.get("num_turns"))
    return out


def run_one(setup, set_name, model, question, out_dir, budget, timeout=DEFAULT_TIMEOUT, meta=None, raw=False):
    os.makedirs(out_dir, exist_ok=True)
    stream = os.path.join(out_dir, "stream.jsonl")
    cmd = command_for(setup, set_name, model, budget)
    start = time.time()
    status = "ok"
    with open(stream, "w", encoding="utf-8") as so, open(os.path.join(out_dir, "stderr.log"), "w") as se:
        try:
            prompt = question if raw else prompt_for(setup, set_name, question)
            p = subprocess.run(cmd, input=prompt, text=True, stdout=so,
                               stderr=se, cwd=setup["root"], env=clean_env(setup, set_name), timeout=timeout)
            if p.returncode != 0:
                status = f"exit {p.returncode}"
        except subprocess.TimeoutExpired:
            status = "timeout"
    wall = time.time() - start
    info = dict(meta or {}, set=set_name, model=model, status=status, wall_s=round(wall, 2),
                started=time.strftime("%Y-%m-%dT%H:%M:%S%z", time.localtime(start)), command=cmd)
    info.update(summarize(stream))
    write_json_atomic(os.path.join(out_dir, "run.json"), info)
    return info


def write_json_atomic(path, obj):
    """Schreibt obj als JSON nach path, erst in eine Temporärdatei im selben
    Verzeichnis, dann os.replace: Wer path liest (spent in einem anderen
    Thread), sieht nie eine halb geschriebene Datei."""
    fd, tmp = tempfile.mkstemp(dir=os.path.dirname(path) or ".", prefix=".run-", suffix=".tmp")
    try:
        with os.fdopen(fd, "w", encoding="utf-8") as f:
            json.dump(obj, f, ensure_ascii=False, indent=1)
        os.replace(tmp, path)
    except BaseException:
        try:
            os.unlink(tmp)
        except OSError:
            pass
        raise


def run_dir(out_root, e):
    return os.path.join(out_root, f"stage{e['stage']}", e["model"], f"r{e['rep']}", f"{e['case']}-{e['set']}")


def spent(out_root, stages):
    """Summe von total_cost_usd über alle run.json der gezählten Etappen."""
    total = 0.0
    for st in stages:
        base = os.path.join(out_root, f"stage{st}")
        for dirpath, _, files in os.walk(base):
            if "run.json" in files:
                with open(os.path.join(dirpath, "run.json"), encoding="utf-8") as f:
                    total += json.load(f).get("cost_usd") or 0.0
    return total


def batch(args):
    setup = load_setup(args.setup)
    gold = {}
    with open(args.gold, encoding="utf-8") as f:
        for line in f:
            if line.strip():
                c = json.loads(line)
                gold[c["id"]] = c
    with open(args.plan, encoding="utf-8") as f:
        plan = [json.loads(l) for l in f if l.strip()]
    stages = [s for s in args.count_stages.split(",") if s]
    todo = [e for e in plan if not os.path.exists(os.path.join(run_dir(args.out_root, e), "run.json"))]
    print(f"Plan {len(plan)}, offen {len(todo)}, parallel {args.parallel}", flush=True)
    lock = threading.Lock()
    state = {"running": 0, "done": 0, "costs": [], "stopped": False}

    def guarded(e):
        with lock:
            if state["stopped"]:
                return None
            counted = str(e["stage"]) in stages
            if counted:
                avg = sum(state["costs"]) / len(state["costs"]) if state["costs"] else 0.0
                if spent(args.out_root, stages) + state["running"] * avg >= args.cost_limit:
                    state["stopped"] = True
                    return None
            state["running"] += 1
        try:
            budget = setup.get("budget", {}).get(e["model"], args.budget)
            info = run_one(setup, e["set"], e["model"], gold[e["case"]]["question"], run_dir(args.out_root, e),
                           budget, args.timeout, meta=e)
        finally:
            with lock:
                state["running"] -= 1
        with lock:
            state["done"] += 1
            state["costs"].append(info.get("cost_usd") or 0.0)
            print(f"[{state['done']}/{len(todo)}] {e['case']} {e['set']} {e['model']} r{e['rep']}: "
                  f"{info['status']} {info.get('result_subtype')} {info.get('cost_usd', 0):.3f} USD "
                  f"{info['wall_s']:.0f} s", flush=True)
        return info

    with concurrent.futures.ThreadPoolExecutor(max_workers=args.parallel) as ex:
        list(ex.map(guarded, todo))
    total = spent(args.out_root, stages)
    print(f"Summe Etappen {','.join(stages)}: {total:.2f} USD", flush=True)
    if state["stopped"]:
        print(f"angehalten: Kostengrenze {args.cost_limit:.2f} USD erreicht", flush=True)
        return 3
    return 0


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    sub = ap.add_subparsers(dest="cmd", required=True)
    r = sub.add_parser("run")
    r.add_argument("--setup", required=True)
    r.add_argument("--set", required=True)
    r.add_argument("--model", required=True)
    r.add_argument("--question", required=True)
    r.add_argument("--out", required=True)
    r.add_argument("--budget", type=float, default=2.0)
    r.add_argument("--timeout", type=int, default=DEFAULT_TIMEOUT)
    r.add_argument("--raw", action="store_true", help="--question ist der ganze Auftrag (Probelauf)")
    b = sub.add_parser("batch")
    b.add_argument("--setup", required=True)
    b.add_argument("--gold", required=True)
    b.add_argument("--plan", required=True)
    b.add_argument("--out-root", required=True)
    b.add_argument("--parallel", type=int, default=4)
    b.add_argument("--budget", type=float, default=2.0)
    b.add_argument("--timeout", type=int, default=DEFAULT_TIMEOUT)
    b.add_argument("--cost-limit", type=float, default=float("inf"))
    b.add_argument("--count-stages", default="")
    a = ap.parse_args()
    if a.cmd == "run":
        info = run_one(load_setup(a.setup), a.set, a.model, a.question, a.out, a.budget, a.timeout, raw=a.raw)
        print(json.dumps({k: info[k] for k in ("status", "result_subtype", "cost_usd", "wall_s")}))
        return 0
    return batch(a)


if __name__ == "__main__":
    sys.exit(main())
