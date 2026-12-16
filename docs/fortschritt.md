# Fortschritt

Stand: 2026-12-16 (Task 057: `hub doc put --create` gebaut und dokumentiert; Task 056: JSON-Listen am Hub gebaut und dokumentiert; 2026-12-09: Task 055 Versuch mit dem Agenten auf dem Doku-Goldset ausgeführt: Agent liest Abschnitte unter `also` selten, trifft auch ohne sie, `also` bleibt Standard; 2026-12-08: Task 054 Versuch mit dem Agenten über Code ausgeführt: Grep allein trifft 0,93 Hit@3, Doku-Suche, Vektoren über Code und LSP ohne messbaren Gewinn, Vektoren über Code und LSP für Agenten nicht gebaut; Task 053 Verlust der Doku-Suche: Felder des Dokuments aus einer eigenen Zeile je Dokument und ein weiterer Abschnitt im Treffer (`also`) als neue Standardwerte, Kriterium in der Zählung mit Nachbarn gehalten, streng weiter unter der alten Fassung, noch kein Release — nach dem Update jede laufende Sitzung neu starten (neues Feld `also`); 2026-12-07: Task 052 Abschnittswahl der Suche gemessen: zweiter Durchgang und eigene Spalte für die Listen „Code:“ ohne neue Standardwerte, `near_best` als Parameter (aus); Task 051 Suchindex der Replica nach dem Abgleich zusammengelegt: Suche bleibt nach vielen Abgleichen so schnell wie nach `optimize`, Todo 33 erledigt, noch kein Release; Task 050 Code-Doku im neuen Format nachgemessen: Fragen zum Code 0,40 → 0,62, Suche über die Doku schlechter als erlaubt, Meldung an k-playbook angenommen; 2026-12-06: Task 049 Vektoren über Code ausgeführt: lohnen sich als Ergänzung der Suche über die Code-Doku, noch nicht gebaut; Release v0.7.1 mit Task 048, auf Wunsch des Nutzers als installierbarer Stand statt Dev-Build; Release v0.7.0 mit Task 046 und den Tasks 043–045, auf Wunsch des Nutzers, um die Suche im Alltag zu prüfen; nach dem Update jede laufende Sitzung neu starten, sonst lehnt sie die Antwort von `search` ab (neue Felder `text` und `truncated`); Meldung an k-playbook zur Umstellung auf `queries` offen; Task 048 RAG Stufe 1 ausgeführt: Vektoren ohne Gewinn, vorerst nicht gebaut; 2026-12-05: Task 047 Suchfeld `keywords`: gemessen, ohne Gewinn, nicht eingebaut; Task 046 lokale Suche verbessern: Anfrage mit Teilanfragen und Fusion,
Gewichte je Spalte, `queries`, Text der besten Abschnitte — Etappen 1–6 ausgeführt, Abnahme am
Goldset erfüllt, mit `make dev-install` am Node; Rang und Text in einer neuen Sitzung sind
Nacharbeit des Nutzers; 2026-11-26: Task 045 VS Code: der Baum zeigt ohne Einstellung nur die Collection des
Projekts aus `.k-playbook/K-PLAYBOOK.yaml` — gebaut und dokumentiert, die Handgriffe 15 und 16
im echten VS Code sind Nacharbeit des Nutzers; Task 044 VS Code: Einbinden von Collections als Workspace-Ordner entfernt,
`keph://`-Ordner neben dem Projekt nimmt die Erweiterung ohne Einstellung heraus — gebaut und
dokumentiert, die Handgriffe zum Herausnehmen im echten VS Code sind Nacharbeit des Nutzers;
2026-11-25: Task 043 VS Code: Collections als Baumansicht „Kephalaion“ im Explorer,
Schalter `kephalaion.workspaceFolders` (mit Task 044 entfallen), „Dokument öffnen“ und
„Suchen“ — gebaut und dokumentiert, der Baum am 2026-11-25 vom Nutzer im echten VS Code geprüft;
2026-11-24: Task 039 Export und Restore des Hubs: `hub export` und `hub restore`
gebaut und dokumentiert, in v0.5.0; Task 040 Anleitung für Clients: der Node gibt bei `initialize` einen festen
Text als `instructions` mit, gebaut und dokumentiert, in v0.5.0; Task 042 Abgleich
auf Anforderung: MCP-Werkzeug `sync` und `node sync` als
Client des Nodes gebaut und dokumentiert, in v0.5.0 — Mindestversion für k-playbook v0.5.0,
Abnahme im Devcontainer offen;
2026-11-14: Task 038 Sicherung des Hubs: `hub backup` und `hub reset-id` gebaut und
dokumentiert, in v0.4.3; Etappe 3 — Timer und Holen der Stände — ist offen, weil
der Hub nicht mehr auf der Dev-VM läuft;
2026-11-11: Task 037 `upgrade --auto` und Signale abgeschlossen, Release v0.4.2, an
k-playbook gemeldet; Task 036 `upgrade --auto` Etappen 1–4 ausgeführt, Abnahme Teil B mit dem
Folgerelease v0.4.2 jetzt möglich; 2026-11-10: Task 033 abgeschlossen, Release v0.4.0, an k-playbook gemeldet;
Stand 2026-10-08: Tasks 001–016 abgeschlossen; 018 und 019 auf der VM abgenommen; 020 und 021
Etappen 1–4 ausgeführt, die Abnahme auf der VM ist jeweils Nacharbeit des Nutzers; 022 auf der
WSL abgenommen; 023 auf der VM eingespielt und abgenommen; 024 abgenommen; 026 Etappen 1–4
ausgeführt, die Weboberfläche zeigt die Accounts des Users der Anmeldung des Proxys — auf der VM
eingespielt und abgenommen bis auf die Ansicht mit eigener Sitzung; ersetzt die Abnahme von 020;
028 Etappen 1–6 ausgeführt, der User richtet seinen Account selbst ein — auf der VM eingespielt,
die Abnahme mit echtem Einrichtungstoken ist Nacharbeit des Nutzers; 029 Etappen 1–6
ausgeführt, die Admin-Ansicht der Weboberfläche — auf der VM eingespielt, die Abnahme mit
eigenen Sitzungen ist Nacharbeit des Nutzers; 030 Etappen 1–2 ausgeführt, die Statusleiste
der Erweiterung warnt nur über genutzte Hubs — die Abnahme in der WSL mit einem Wegwerf-Node
ist Nacharbeit des Nutzers)

## So wird diese Datei aktualisiert

- **Wann:** nach jeder abgeschlossenen Etappe, nach jedem Task, der nach `done/` wandert, und
  wenn im Gespräch etwas entschieden oder neu als offen erkannt wird.
- **Quellen, in dieser Reihenfolge:**
  1. `keph:/user/kamran/tasks/` — Tabelle „Fortschritt“ je Task (offene Etappen);
  2. `keph:/user/kamran/tasks/done/` — Abschnitte „Offen (nicht gefixt)“, „Offen:“ und
     „Intent-Alignment“ der Ausführung (was nicht oder nur teilweise geprüft wurde);
  3. `git log --oneline` und `git status` — was committet ist, was gerade in Arbeit ist;
  4. `docs/konzept.md` — Abschnitte „Offene Punkte“, „Stufen“, „Werkzeuge“ und alles mit
     „offen“, „zurückgestellt“, „vorgemerkt“;
  5. `keph:/queue/findings/` — Befunde mit `sicherheit: unbestaetigt` als Anlass für offene
     Prüfungen; der Stichpunkt nennt den Sachverhalt selbst, ohne Verweis auf den Befund.
- **Wie:** nur Stichpunkte, jeder mit Verweis auf seine Quelle (Task/Etappe, Abschnitt).
  Erledigtes aus „In Arbeit“ und „Zu tun“ nach „Erledigt“ verschieben, dort knapp halten.
  Entschiedenes aus „Zu besprechen“ streichen — die Entscheidung gehört in `konzept.md`,
  nicht hierher. Datum oben anpassen.
- **Auftrag an die KI:** „Aktualisiere `docs/fortschritt.md` nach der Anleitung am Anfang der
  Datei.“

## Erledigt

- **Task 057 — Hub-CLI: Dokumente nur anlegen (2026-12-16):** `hub doc put --create` prüft
  und legt atomar an. Ein belegter Name ergibt Exit 4 ohne Änderung; der Upsert ohne Schalter
  bleibt unverändert. Exit-Codes: `project:/docs/installation.md`, „Dokumente am Hub nur anlegen“.
- **Task 056 — Hub-Listen für Skripte (2026-12-16):** `--json` für Collections, Accounts
  und Dokumente; Dokumentliste zusätzlich rekursiv und mit Frontmatter. Schnittstelle und
  Exit-Codes: `project:/docs/installation.md`, „JSON-Listen am Hub“.
- **Task 001 — Gerüst:** Modul, `version`, Makefile, CI, Release per Tag (Entwurf → Assets →
  veröffentlichen), `install.sh`, `upgrade` mit `SHA256SUMS`; v0.1.0 und v0.1.1 veröffentlicht.
- **Task 002 — Datenbank, config, status:** `hub init`, `node init`, `status`,
  `config show|export|import`; `sqlq`, `sqlitedb`, Hub-/Node-Store, Trenntest Hub ↔ Node.
- **Task 003 — Collections, Nodes, Hubs:** Schema 2, `hub_id`, `ident`, CLI
  `hub collection|node …`, `node hub|collection …`, Token nur über stdin, Export Format 2.
- **Task 004 — Dokumente und Abgleich über local** (2026-09-26, Etappen 1–6):
  - `listen` in der config, `hubs.node_name` (Node-Schema 3, Export Format 3);
  - Dokumente am Hub: `hub doc put|get|list|rm`, `hub import` (eine Revision je Import);
  - Vertrag Fassung 1 (`docs/vertrag.md`, `internal/contract`), Hub-Seite des `sync`;
  - Replica je Hub unter `replicas/`, Abgleich am Node (`internal/node/replica`), Reset bei
    `hub_id`-Wechsel bzw. `since` > Hub-Revision;
  - `node sync`, `node doc list|get`, `status` je Hub und Collection; Durchlauf über `local`
    im README.
- **Task 005 — Kommunikation** (2026-09-26, Etappen 1–6): Accounts am Hub (`hub account …`,
  `SYSTEM:A:`-Zeilen, `admin` reserviert, Export Format 4); Vertrag um `whoami`/`rotate`, Hub
  über HTTP `/v1/`; Node mit Transport `http`, `node hub check`, `--create`,
  `node account rotate|check`; `serve` nur auf Loopback mit Sperrdatei; Node als MCP-Server
  `/mcp` mit `whoami`; Durchlauf mit Testaccounts über `local` und `http`.
- **Task 007 — Review-Befunde aus Task 005** (2026-09-26): `rotate` stellt die Antwort vor dem
  Commit zusammen, unklarer Ausgang auch über `local`; Account-Zeile zuerst gesperrt,
  `principal_names` (Hub-Schema 4); HTTP-Client ohne Weiterleitungen, Hub prüft `Host`
  (`internal/loopback`).
- **Task 006 — User je Account** (2026-09-26): `hub account add|set --user` (ohne Angabe der
  Name des Accounts), `list --user`, `show`; `accounts."user"` mit Index, Hub-Schema 5; User in
  jeder `SYSTEM:A:`-Zeile, `set --user` schreibt alle lebenden Zeilen unter einer Revision;
  `rotate` schreibt `updated_by` = User; `whoami` (`/v1/`, `local`, MCP) nennt ihn nur bei
  gültiger Anmeldung; Export Format 5 mit `user` (Pflicht), Format 4 → User = Name
  (`konzept.md`, „Account und User“).
- **Task 008 — Abgleich im Hintergrund, whoami, node whoami** (2026-09-26, Etappen 1–5,
  in `done/`; Intent-Alignment „Teilweise“, siehe „Zu tun“):
  - `serve` gleicht als Node selbst ab: beim Start, dann je `sync_interval` (Standard 30 s,
    `0` aus), je Eintrag eine Goroutine, `https`/`ssh` übergangen; Log nur bei Zeilen, beim
    ersten Fehler, bei Wechsel der Art des Fehlers und bei Erholung;
  - `config set|unset <rolle> <schlüssel> [<wert>]`, erster Schlüssel `sync_interval`;
  - Stand je Hub in `hub_sync` (Node-Schema 4), geschrieben von `serve` und `node sync`,
    gezeigt von `status` und `whoami`; nicht im Export;
  - Nebenläufigkeit: `hubs.entry_id` (ULID, nie wiederkehrend) auch in `db_info` der Replica
    (Replica-Schema 3); jede schreibende Transaktion prüft Eintrag, `hub_id` und Stand, Zeilen
    und Stände nur vorwärts (Task 008, Etappe 2);
  - MCP `whoami` nach Konzept: `version`, alle Hubs mit `login`, `node`, `sync`,
    `unknown_hubs`; Anmeldung über alle Hubs als `mcpnode.Authenticate` (Grundlage für Task 009);
  - `kephalaion node whoami [<account>] [--hub] [--json]` aus derselben Funktion.
- **Task 010 — Arbeitsbranch `dev`** (2026-09-26): gearbeitet und gesichert wird auf `dev`,
  `main` rückt nur über `make -C k-playbook-local release` per Fast-Forward vor (von `dev`,
  gepusht, CI grün; alle Prüfungen vor dem ersten Push, wiederholbar); `sichern` nur auf
  `dev`; CI-Push nur für `main`/`dev`; Dependabot gegen `dev`; Ruleset „main und dev“ sperrt
  Force-Push und Löschen (`k-playbook-local/k-playbook.md`, „Branches“, „Release“).
- **Task 012 — Nachbesserung Task 008** (2026-09-26, Etappen 1–3):
  - `whoami` und `node whoami` bleiben bei einer unlesbaren Replica benutzbar: nur ihr Hub
    ist betroffen (`login` `missing`, „Replica nicht lesbar“, keine Revision); die volle
    Meldung ins Log bzw. nach stderr; `DescribeSync` ohne nil-Dereferenz (Review-Vorschlag 4);
  - der Abgleich verwirft auch eine eindeutig beschädigte Replica und legt sie neu an;
    vorübergehende Fehler verwerfen nichts;
  - `replica.Create` prüft nach `Open` die `entry_id`, sonst `ErrChanged` (Vorschlag 1);
  - `serve` wartet beim Beenden höchstens `shutdownGrace` auf den Abgleich (Vorschlag 2)
    (`konzept.md`, „`whoami`“, „Im Hintergrund“).
- **Task 009 — Lesen über MCP** (2026-09-26, Etappen 1–5):
  - MCP-Werkzeuge `list`, `read`, `changes` am Node, aus der Replica, auf `Authenticate`
    aufgesetzt; eine Meldung „nicht lesbar“, „noch nie abgeglichen“, unlesbare Replica nur für
    ihren Hub;
  - `list` mit Verzeichnissen, `sort`/`order`, `mask`, `limit` (100, höchstens 1000), Cursor;
    `read` per Name oder `id`, `content: false`, `writable` (den Inhalt seit Task 024 im Feld
    `content`); `changes` mit Cursor je Hub
    (`generation`) und Collection, `reset`, `dropped`, `since`;
  - `generation` in `db_info` der Replica (Replica-Schema 4); Durchlauf über `serve`
    (`konzept.md`, „Allgemein — lesen“).
- **VS-Code-Erweiterung, Lesen** (2026-09-26, ohne Task, Version 0.0.4): `vscode/`, reines
  JavaScript; Statusleiste und Menü aus `whoami`, Adresse aus `listen`, Tokens aus
  `tokens/<hub>/<account>.token`, Account je Hub wählbar (`kephalaion.accounts`); Collections
  als Ordner über `list`/`read`, Änderungen über `changes`. Im echten VS Code geprüft:
  „Collection einbinden“, Dokument öffnen; Account-Wahl nur mit Ersatz für `vscode`
  (`docs/vscode.md`, „Umsetzung“; README „VS Code“). Schreiben seit 0.0.5 (Task 014).

- **Task 011 — Installation pro User und global** (2026-09-26, Etappen 1–7):
  - config-Suche `--config` > `KEPHALAION_CONFIG` > User > `/etc/kephalaion/config.yaml` > Ort
    des Users; `status` zeigt Quelle und Dienst, meldet zwei Arten (Exit 1), global ohne
    Leserecht nur Hinweis (Exit 0); `init` bricht neben der globalen config ab;
  - `service install|uninstall|status|unit [--system]` (`internal/service`): Benutzer-Unit
    bzw. LaunchAgent `io.github.kephalaion`, System-Unit gehärtet mit `StateDirectoryMode=0700`;
    Abbruch bei `serve` von Hand, ohne systemd, neben globaler config; Hinweise Linger, WSL;
  - `upgrade --check [--json]` mit Schreibrecht und Weg (`self`, `explicit`, `admin`,
    `manual`), Abbruch vor dem Download, Neustart des Dienstes; `make dev-install` ebenso;
  - `serve` fragt höchstens einmal am Tag, `whoami` zeigt `update`;
  - CI-Job auf macOS (LaunchAgent mit `plutil`, `install.sh`), derzeit abgeschaltet (siehe
    „Zu tun“); `docs/installation.md` mit Ansible-Beispiel (`konzept.md`, „Installation und
    Betrieb“);
  - Durchlauf: pro User hier echt (Abbruch bei `serve` von Hand, Dienst eingerichtet, Neustart
    über `make dev-install`, `uninstall` und wieder `install`; der Dienst läuft), global im
    Container nach der Doku, Ansible gegen einen zweiten Container (echter Download von v0.1.1
    mit Prüfsumme, danach das lokale Binary; zweiter Lauf ohne Änderung).

- **Task 013 — Tests schnell und vollständig** (2026-09-26, Etappen 1–5):
  - `TestBackgroundSync` wackelt nicht mehr: Er wartet vor `hub doc put` auf die erste Runde;
    `eventuallyLog` gibt beim Fehlschlag den Log von `serve` aus;
  - langsame Tests (> ~0,5 s oder Warten auf Runden, Timer, Fristen) beginnen mit `slow` und
    fallen unter `-short` weg; `make check-quick`, `make check` bleibt vollständig;
  - CI: Push auf `dev` quick, `main` und Pull Requests full, von Hand `suite` (Vorgabe full)
    und `kennung`, der Name des Laufs nennt beides;
  - `release` verlangt den neuesten vollständigen Lauf auf `dev` für `HEAD`, stößt ihn bei
    Bedarf an, wartet darauf und prüft danach `origin` erneut.

- **Task 014 — Schreiben über MCP** (2026-09-27, Etappen 1–6):
  - Hub-Store schreibt mit Urheber — User in `created_by`/`updated_by`, `actions` je Dokument
    mit Account und Node; die CLI bleibt `admin` ohne Träger — und Rechten: `write` für Neues
    und Eigenes, `supersede` für Fremdes; Account-Zeile zuerst gesperrt;
  - Vertrag um `create`, `write`, `delete`, `rename` (Fassung 1, `/v1/…`), Codes
    `not_readable`, `forbidden`, `not_found`, `name_taken`, `path_conflict`,
    `stale_revision`; nie wiederholt, unklarer Ausgang über HTTP und `local`; Body der
    Schreibvorgänge 7 MiB, ungültiges UTF-8 abgelehnt (`vertrag.md`, „Schreibvorgänge“);
  - Werkzeuge am Node mit Code (dazu `unreachable`, `outcome_unknown`, `unsupported`,
    `internal`); die Zeilen der Antwort sofort in der Replica (`replica.WriteRows`), Anstoß des
    Abgleichs auch bei `sync_interval` `0`; `delete` mit `recursive` und `rename` nehmen
    Verzeichnisse als Ganzes, Ziel nach der Art (`name_taken` bzw. `path_conflict`);
  - Erweiterung für VS Code 0.0.5 schreibt (Tabelle `id` → Name, Fehler nach Code), geprüft
    mit Ersatz für `vscode`; Durchlauf mit zwei Nodes als `TestMCPWriteTwoNodes`
    (`konzept.md`, „Allgemein — schreiben“; `vscode.md`, „Umsetzung: Schreiben“).
- **Task 015 — Frontmatter in list und read** (2026-09-27, Etappen 1–3): Parameter
  `frontmatter` bei `list` und `read` — je `.md`-Dokument das Frontmatter (Block am Anfang
  zwischen zwei Zeilen `---`, YAML) als JSON-Objekt `frontmatter` oder `frontmatter_error`,
  Verzeichnisse und Collections über ihre `README.md`; nur die ersten 64 KiB, nur für die
  Einträge der Seite, nicht im Cursor; neutrales Paket `internal/frontmatter` (yaml.v3 über den
  Knotenbaum, Zeitangaben bleiben Text); Durchlauf gegen den echten Node (`home:eins`,
  `test/frontmatter/`). Nur Node, kein Vertrag, kein Schema, Erweiterung unberührt
  (`konzept.md`, „Datenmodell“, „Allgemein — lesen“).
- **Task 016 — vendor/ und Ordner abgleichen** (2026-09-28, Etappen 1–5):
  - Scope `vendor/<name>` in `rights.vendor` der Account-Zeile (Liste, ohne neue Fassung des
    Vertrags); die eine Regel in `contract.Rights.MayWrite`: unter `vendor/<name>/` allein der
    Scope, direkt in `vendor/` niemand, sonst `write`/`supersede`; Hub-Store prüft damit
    `create`, `write`, `delete`, `rename` (alter und neuer Name, je Dokument), der Node meldet
    `writable` danach; `hub account grant --vendor <name>` (wiederholbar), `show`, `list`,
    `whoami`; Exportformat 6, Format 5 und älter lesen ohne Scopes; gesperrt gemerkt
    (`vertrag.md`, „Account-Zeilen“);
  - neutrales Paket `internal/dirsync`: `Push` und `Pull` gegen die Schnittstelle `Target`
    (list, read, create, write, delete), Vergleich über den Inhalt, je Ebene löschen,
    anlegen/schreiben, absteigen; Vorabprüfung mit allen Treffern, `.git` und `--exclude`
    beidseitig unberührt, `--last`, `--dry-run`, Abbruch und Höchstzeit zwischen zwei
    Vorgängen, gemeldete Konflikte lassen den Lauf weitergehen (unvollständig), `pull`
    mit `--delete`, ohne Symlinks zu folgen, von vorn bei geändertem Stand;
  - `kephalaion node dir push|pull` als MCP-Client des Nodes (go-sdk, Header-Paar), Adresse
    aus `listen` oder `--node`, Token aus `tokens/<hub>/<account>.token`, `--token-file` oder
    `--token-stdin`; Exit 0/1/2/3; `push` nur unter `vendor/<name>/`;
  - Durchlauf im vorübergehenden Aufbau: `k-playbook/` (115 Dateien, `--exclude installer`,
    84 Symlinks übergangen, keine Treffer der Vorabprüfung) in 1,7 s nach
    `vendor/k-playbook/`, zweiter Lauf 0,5 s ohne Änderung, SIGINT nach 13 von 49 Änderungen
    und Fortsetzen, `pull` mit `diff -r` ohne Unterschied, Account nur mit `write`
    abgewiesen.

- **Task 018 — Transport `https`: Node zu einem Hub hinter einem Reverse-Proxy** (2026-09-29,
  Etappen 1–3):
  - Node-Seite: `connector`, Abgleich im Hintergrund, `kick` und `nodeHubLink` behandeln
    `https` wie `http`, nur über TLS; je Hub-Eintrag optional eine CA (`node hub add|set
    --ca-file`, gespeichert als Text in `hubs.ca`, Node-Schema 5; `show` mit Subject,
    Gültigkeit, Fingerabdruck, `list` mit Spalte CA), sonst die System-Roots;
    `httpapi.NewClient(address, rootCAs)` mit TLS ≥ 1.2 und HTTP/1.1, Zertifikatsfehler gelten
    als „nicht erreicht“ und werden nie wiederholt; `node hub check` erklärt Zertifikatsfehler,
    502/503 des Proxys und die Host-Prüfung (403); Exportformat 7 mit `ca`
    (`vertrag.md`, „HTTP“; `konzept.md`, „Kommunikation“); Nachtrag nach Entscheidung des
    Nutzers vom 2026-09-29: die Adresse darf einen Pfad als Präfix tragen
    (`https://<name>/kephhub`, Caddy `handle_path`; seit Task 019 `…/kephalaion/hub` mit
    `uri strip_prefix /kephalaion`), `check` erklärt dazu 404 und 401 des
    Proxys;
  - Hub unverändert, nur `reqlog` nennt hinter dem Proxy die Adresse des Aufrufers aus
    `X-Forwarded-For` (`via`); `serve` bleibt auf Loopback;
  - Doku: Caddyfile-Vorlage, zwei Zertifikatswege (Name mit Let's Encrypt; IP mit `tls
    internal` oder eigener CA), Freigabe der Ports, Ansible, Node-Seite, bekannte Grenze
    (Fehlversuche) und der Weg zum Neuanlegen von `node.db` (`installation.md`, „Hub für Nodes
    anderer Rechner“ und „Neue Schemafassung“; README, „Einrichten“);
  - Tests ohne Netz gegen „Proxy plus Hub“ (`internal/testcert`, `httptest` mit `StartTLS`):
    richtige, falsche und keine CA, falscher Name, abgelaufen, `serve` mit `https`-Eintrag
    (Abgleich, `create` über MCP, Anstoß, falsche CA). Abnahme auf der VM: Etappe 4, siehe
    „Zu testen“.

- **Task 019 — Das Binary hinter einem Präfix: Begrüßung an der Wurzel, der Hub unter
  `/hub/`** (2026-09-30, Etappen 1–3):
  - Hub-Listener von `serve` (`newHubHandler`): `GET /` eine Begrüßung mit Version
    (`text/plain`, `Cache-Control: no-store`), `/hub` und `/hub/` ein kurzer Text ohne
    Version, unter `/hub/` der Vertrag (Fassung 1 unverändert, `http.StripPrefix`), `/v1/…`
    an der Wurzel 404 `text/plain` mit dem Hinweis auf `/hub`, alles andere 404 `text/plain`;
    nie ein 3xx — `/hub` und `/v1` eigens registriert, unsaubere Pfade (`//`, `.`, `..`) vor
    dem Mux mit 404 statt der 301-Bereinigung von `ServeMux`; `loopback.Guard` davor;
  - Vertrag: der Pfad ist relativ zur Adresse des Hub-Eintrags, die eines `serve` endet auf
    `/hub`; ein 404 ohne Vertragsform gilt als „nicht erreicht“ — der Client setzt
    `sent: false`, `rotate` und die Schreibvorgänge melden den Fehler mit dem Text des Hubs
    statt „unklar“ (`vertrag.md`, „Ausgang und Wiederholung“, „HTTP“);
  - Adressen: `http://localhost:7434/hub`, hinter einem Proxy `https://<name>/kephalaion/hub`
    (der Proxy nimmt nur `/kephalaion` weg); Hilfe von `node hub add`, `hub init` und
    `status` nennen sie; `node hub check` sagt bei 404 „der Pfad ist nicht der Hub … fehlt
    /hub am Ende der Adresse, oder kennt der Proxy die Route nicht?“, bei 401 „… oder fehlt
    /hub am Ende der Adresse (dann landet die Anfrage in der Anmeldung vor dem Rest)?“;
  - Doku: `konzept.md` (config, „Kommunikation“: das Binary hinter einem Präfix, GUI später),
    `installation.md` (Caddyfile in der allgemeinen Form mit `handle /kephalaion/hub/*` und
    `uri strip_prefix /kephalaion`, die Anmeldung vor dem Rest als Option, Proben nach Ort),
    `begriffe.md` (`/hub`, `greeting`), README, Hilfetexte;
  - Tests: `TestServeHubListener` (22 Pfade und Methoden, nie `Location`),
    `TestNotFoundWithoutContract`, `TestAccountRotateOldAddress`, `TestNodeHubCheckHTTPS`
    gegen `proxyHubAt` mit `newHubHandler` (Präfix `/kephalaion`, Rest 401 bzw. 404).
    Abnahme auf der VM: Etappe 4, siehe „Zu testen“.

- **Task 020 — Weboberfläche am Hub: Kephalaion-Token abfragen, Zugriff des Accounts zeigen**
  (2026-09-30, Etappen 1–4):
  - Hub-Listener (`newHubHandler`): `GET /` entscheidet nach `Accept` — mit `text/html` die
    Seite, sonst die Begrüßung wie bisher, beide mit `Vary: Accept`; unter `/gui/` die Teile
    der Seite (`app.js`, `style.css`, `icon.svg`) und ihr Eingang `POST /gui/api/whoami`;
    `/gui`, `/gui/` und alles andere darunter 404, nie ein 3xx; der Node-Listener bleibt, wie
    er war;
  - Paket `internal/hub/gui`: Seite und Dateien eingebettet (`embed`), strenge
    Content-Security-Policy, `no-store`, nur relative Pfade; der Eingang nimmt nur `POST` mit
    `application/json` bis 4 KiB, 400 `invalid` für die Form, dieselbe 401 für unbekannten
    Account, falsches Token und gesperrt, Account im Log, nie Token oder Hash;
  - eine Anmeldung eines Accounts für Vertrag und Weboberfläche: `store.CheckAccount` (Hash in
    konstanter Zeit, Vergleichshash für unbekannte), `replication.checkAccount` benutzt sie;
  - die Seite: fragt Kephalaion-Account und Account-Token ab und grenzt es vom Passwort der
    Anmeldung davor ab, schickt nur ab, was wie ein Token aussieht, speichert nichts, zeigt
    je Collection lesen, schreiben, Fremdes ändern und die Scopes `vendor/<name>` samt den
    Regeln in Worten; unterscheidet die 401 des Hubs (JSON mit `code`) von der abgelaufenen
    Anmeldung des Proxys (401/403 ohne diese Form, Umleitung, HTML) und von „Hub nicht
    erreichbar“ (502/503, kein Netz);
  - Durchlauf im Browser (Playwright gegen einen Wegwerf-Hub): die sieben Proben bestanden;
    dabei gefunden und behoben: fehlendes Symbol (`/favicon.ico` 404 in der Konsole, jetzt
    `gui/icon.svg`), zerlegte Tabellenköpfe, zwei Fehler der schmalen Ansicht;
  - Doku: `begriffe.md` (`gui`, `account token`, `greeting`, `whoami`), `konzept.md`
    („Kommunikation“: die Weboberfläche am Hub; „Offene Punkte“), `installation.md` (Option
    Weboberfläche hinter der Anmeldung, zwei Arten 401, „Bekannte Grenze“: fail2ban zählt jede
    401), README („Weboberfläche“), Hilfe von `serve`;
  - Tests: `internal/hub/gui` (Eingang, Seite, Header, Entscheidungen im Skript),
    `TestCheckAccount`, `TestServeHubListener` (Seite nach `Accept`, `/gui/…`, Eingang über
    `serve`), `TestGUIBehindPrefix` (Präfix `/kephalaion`, Anmeldung vor dem Rest).
    Abfrage des Account-Tokens und `POST /gui/api/whoami` sind seit Task 026 abgelöst.
- **Task 021 — Verzeichnisse für push freigeben** (2026-09-30, Etappen 1–4):
  - Verzeichnis-Scope `rights.dirs` je Account und Collection (Liste, ohne neue Fassung des
    Vertrags): unter `<pfad>/` schreiben ohne `write` und unabhängig vom Urheber, Grenze ein
    ganzes Segment, **additiv** (nimmt niemandem ein Recht), nicht die Wurzel, nicht `vendor`;
    Regel in `contract.Rights.MayWrite`, geprüft von `CheckDirScope`; `hub account grant …
    --dir <pfad>` (wiederholbar), `show` und `list` als `dir <pfad>/`, gesperrt gemerkt;
    Exportformat 8 mit `dirs`, Format 7 und älter lesen ohne (`vertrag.md`, „Account-Zeilen“;
    `konzept.md`, „Verzeichnis-Scope“);
  - Node: `writable` folgt der Regel, `whoami` nennt die Scopes im Text und als Liste `dirs` je
    Collection; Weboberfläche: `dirs` in `POST /gui/api/whoami`, Anzeige und Regel in Worten;
  - `node dir push` schreibt außer unter `vendor/<name>/` in Verzeichnisse mit
    Verzeichnis-Scope (gleich oder darunter): die Scopes über `whoami` beim Node, vor dem
    ersten Vorgang und bei `--dry-run`; sonst Exit 2 mit den freigegebenen Verzeichnissen,
    `grant … --dir` und `node sync`; Stand des letzten Abgleichs, der Hub prüft trotzdem;
  - Durchlauf im vorübergehenden Aufbau: ohne Freigabe Exit 2 vor jedem Schreiben,
    `grant … --dir` und Entzug wirken erst nach `node sync`;
    Abnahme auf der VM: siehe „Zu testen“.
- **Task 022 — bei den Assistenten angemeldet:** `kephalaion node mcp add|remove|status|headers`
  (Paket `internal/assistant`) für Claude Code, OpenCode und Codex, auf User-Ebene, das Token nie
  im Klartext; die Erweiterung 0.0.6 meldet den Node als MCP-Server für Copilot (Sperre bei
  Log-Level Trace, entschieden am 2026-10-01); Anstoß aus `install.sh` und `node account
  rotate|check`. Auf der WSL am 2026-10-01 mit allen vier abgenommen, Codex über `codex
  app-server`.
- **Task 024 — `read` liefert den Inhalt in der Struktur** (2026-10-02, Etappen 1–3): Der
  Inhalt steht im Feld `content` von `ReadOutput`, der Text des Ergebnisses ist nur das JSON der
  Struktur. So bekommt auch Claude Code den Inhalt, das nur `structuredContent` weiterreicht.
  `node dir push|pull` und die Erweiterung 0.0.8 lesen `content`, bei einem älteren Node den
  Text. Abgenommen in neuen Sitzungen von Claude Code (kürzt `begriffe.md` mit 38 KB nicht),
  OpenCode, Codex (`app-server`) und VS Code: Die Erweiterung zeigt Markdown samt Frontmatter
  und speichert Markdown, Copilot liest mit `read` (`konzept.md`, „Allgemein — lesen“;
  `vscode.md`, „`read` mit `content`“).

- **Task 026 — Weboberfläche: Zugriff je User aus der Anmeldung des Proxys** (2026-10-05,
  Etappen 1–4; Entscheidung des Nutzers vom 2026-10-05: Umbau komplett, `konzept.md`,
  „Die Weboberfläche am Hub“):
  - Eingang `GET /gui/api/user` (Paket `internal/hub/gui`, `NewUser`): der angemeldete User
    (`viewer`) allein aus genau einem `X-User`, über `gui.Viewer` — gebaut an einer Stelle
    (`hubViewer` in `serve.go`), vorerst `gui.HeaderViewer`; ohne Anmeldung 403
    `unauthenticated`, kein gültiger User-Name 403 `invalid_user`, höchstens ein `name` (sonst
    400), ein anderer — auch leer — 403 `forbidden`; nie 401; Antwort `viewer`, `user` und die
    Accounts nach Name mit `locked` und Collections samt Rechten (`AccountsOfUser`, gesperrt
    die gemerkten), ohne Token und Hash; Log `viewer=` und `user=`;
  - `POST /gui/api/whoami` und `NewWhoami` entfallen; `store.CheckAccount` bleibt für `whoami`
    und `rotate` des Vertrags;
  - die Seite: Kopf „angemeldet als <viewer>“, je Account ein Block mit Status (gesperrt: die
    Rechte ruhen), Tabelle der Collections und dem Ort seines Tokens; Überschrift nach `user`
    gegenüber `viewer`; Meldungen für keine Anmeldung des Proxys, ungültigen User, abgelaufene
    Anmeldung, Hub nicht erreichbar, keinen Account; kein Formular, nur `GET`;
  - Durchlauf im Browser (Playwright gegen einen Wegwerf-Hub hinter einem Stellvertreter für
    Caddy mit authproxy): alle Proben bestanden, ohne Korrektur;
  - Doku: `begriffe.md` (`viewer`, `gui/api/user`, `gui`), `konzept.md` („Die Weboberfläche am
    Hub“, „Die Identität ist das Token — mit einer Ausnahme“, „Authentifizierung“, „Offene
    Punkte“), `installation.md` (Vorlage mit `request_header` für die ganze Site und
    `copy_headers X-User X-User-Email` in `route`, Falle der Reihenfolge, „Bekannte Grenze“),
    README („Weboberfläche“), Hilfe von `serve`;
  - Tests: `internal/hub/gui` (alle Codes, gesperrter Account, User ohne Account, kein Hash,
    eigener Viewer), `TestServeHubListener`, `TestGUIBehindPrefix` (Stellvertreter, der
    `X-User` setzt; über den Hub-Block erreicht `X-User` den Eingang nicht).
    Auf der VM eingespielt am 2026-10-05 (dev 1689ed9, enthält Task 027) und abgenommen bis auf
    die Ansicht mit eigener Sitzung: siehe „Zu testen“.

- **Task 028 — Account selbst einrichten und Token-Dateien auflisten** (2026-10-06, Etappen
  1–6):
  - am Node neben `/mcp` die Routen für Accounts `POST /account/rotate` (Body `new_hash`) und
    `POST /account/check`, je mit dem Header-Paar eines Hubs, je Vorgang eine Anfrage und eine
    Logzeile (`internal/node/mcpnode/account.go`): Der Hub entscheidet, ohne Vorprüfung gegen
    die Replica (geht direkt nach `add` + `grant`); nach `rotate` die Account-Zeilen in die
    Replica; ein vom Hub abgelehntes Token ist ein Fehlversuch (`login=invalid`); über den
    Proxy ohne gültige Anmeldung eine verdeckte Antwort für abgelehnt, unbekannten Hub und
    abgewiesenen Node, eigene Codes für `unreachable` und `outcome_unknown`; der Handler
    vergleicht den Pfad selbst, nie ein 3xx, und kodiert, wie das Log ihn nennt (eine kodierte
    Schreibweise wie `/account/rotat%65` oder `/%6dcp` ist 404 und geht nicht an der Jail
    vorbei);
  - `kephalaion node account setup <hub> <account> [<token> | --token-stdin] [--node url
    [--ca-file pfad]]`: zuerst alles ohne Token, dann `.pending`, `rotate` über den Node,
    Token-Datei (`0600`), Eintragen bei den Assistenten; „nicht erreicht“ nur vor dem
    Abschicken (`httpapi.NotSent`) oder bei 404 ohne Code des Nodes, sonst unklar; eine liegende
    `.pending` klärt derselbe Aufruf über `/account/check` (Exit 3: geklärt, erneut);
  - `kephalaion node account list [--node …] [--json]`: alle Token-Dateien mit Zustand, je
    Datei eine Anfrage;
  - Doku: `begriffe.md` (account routes, `node account setup|list`), `vertrag.md` (Prosa zu
    `rotate`), `konzept.md` („Einrichten durch den User“ mit Grenzen), `installation.md`
    (Regelweg, Client ohne Node, Caddyfile mit den Routen, Filter der Jail), README, Hilfe von
    `node account`, `hub account add`, `node mcp add`; Regeln in `k-playbook-local`;
  - Tests: `internal/node/mcpnode` (`TestAccount*`), `cmd/kephalaion` (`TestAccountRoutesThroughServe`,
    `TestNodeAccountSetup*`, `TestNodeAccountList*`).
    Auf der VM eingespielt am 2026-10-06 (dev 15f372c, Caddy und Jail; Proben mit Dummy-Token
    bestanden); Abnahme mit echtem Einrichtungstoken: siehe „Zu testen“.

- **Task 029 — Weboberfläche: Admin-Ansicht aller Accounts** (2026-10-07, Etappen 1–6;
  Entscheidungen des Nutzers vom 2026-10-05 und 2026-10-06, `konzept.md`, „Die Weboberfläche am
  Hub“):
  - Admin der Weboberfläche ist, wessen Anfrage einen gültigen `X-User` und genau einen
    `X-User-Roles` mit dem Eintrag `kephalaion.admin` trägt (`gui.HeaderViewer`, liefert
    `gui.Identity`; gebaut weiter nur in `hubViewer`); andere Rollen, auch `authproxy.admin`,
    zählen nicht;
  - `GET /gui/api/user` trägt `admin`; ein Admin darf jeden `name` abfragen (ungültig 400
    `invalid`, ohne Account 200 mit leerer Liste), für alle anderen bleibt es bei 403
    `forbidden`; neuer Eingang `GET /gui/api/users` (`gui.NewUsers`): nur für Admins, sonst 403,
    alle Accounts nach User mit `locked` und den Namen der Collections (`store.Accounts`, ohne
    Hash); Log `viewer=`, `admin=ja|nein`, bei `user` auch `user=`;
  - die Seite: Ein Admin landet auf der Liste („Alle Accounts“, Zahl der User und Accounts,
    eigener User mit „(du)“, Hinweis auf die Kommandozeile), ein Klick zeigt die Ansicht des
    Users, „Alle Accounts“ führt zurück, die Überschrift bekommt den Fokus, die Adresse bleibt;
    die Liste lädt sie erst, wenn der Hub `admin` meldet. Die Regel zu `fetch` in `page_test.go`
    ist bewusst neu gefasst (`wantOneFetch`): genau ein `fetch` in `apiGet`, gerufen nur mit
    `USER_API` (ohne Query oder `?name=` mit `encodeURIComponent`) und `USERS_API`, immer GET,
    `redirect: "manual"`, `same-origin`, `no-store`;
  - Durchlauf im Browser (Playwright, Stellvertreter, der `X-User*` entfernt und
    `X-User-Roles` setzt): alle Proben bestanden, ohne Korrektur;
  - Doku: `begriffe.md` (`gui admin`, `gui/api/users`, `gui/api/user`, Abgrenzung zu `admin`),
    `konzept.md` (Admin-Ansicht, größere Grenze, Absicherung des lokalen Zugriffs statt
    geheimem Header), `installation.md` (Vorlage mit `request_header -X-User*` und `-X_User*`,
    `copy_headers … X-User-Roles`, Hinweis zum Upgrade von der alten Vorlage samt Probe, andere
    Auth-Dienste, Grenze, Tabelle), README („Weboberfläche“, „Upgrade“), Hilfe von `serve`;
    Todo #17 angepasst;
  - Tests: `internal/hub/gui` (Varianten der Rolle, Admin mit fremdem und ungültigem `name`,
    Liste für Admin, Nicht-Admin und ohne Anmeldung, gesperrter Account, kein Hash, Log),
    `TestServeHubListener`, `TestGUIBehindPrefix` (ein mitgeschickter `X-User-Roles` erreicht
    den Hub nicht, je Schreibweise genau ein Header).
    Auf der VM eingespielt am 2026-10-07 (dev c77af6f), nachdem Caddy (läuft wie das Caddyfile
    im Repo, `X-User*` fällt vor jedem `handle` weg) und authproxy (schickt `X-User-Roles`)
    geprüft waren; mit Probenutzern von außen belegt: Ein selbst gesetzter `X-User-Roles`
    erreicht den Hub nicht (`~/dev/vm/kephalaion/README.md`, „Stand 2026-10-07“). Abnahme mit
    eigenen Sitzungen: siehe „Zu testen“.

- **Task 036 — create und write melden unlesbares Frontmatter und Kommentare im Wert**
  (2026-11-09, Etappen 1–3; `keph:/user/kamran/tasks/done/001-create-write-melden-frontmatter.md`,
  Anlass aus k-playbook, dort Task 136 für die Leseseite): `create` und `write` einer `.md`
  tragen nach Erfolg `frontmatter_error` (Grund wie bei `list`/`read`) und `frontmatter_hints`
  (unquotierter Wert eines Mappings mit Kommentar auf derselben Zeile, mit Dateizeile und
  Schlüssel), geprüft am Inhalt des Aufrufs, auch bei `replayed`; Warnung, kein Fehlercode,
  kein Vertrag; README nachgezogen.
  `frontmatter.Hints` teilt den Schnitt des Blocks mit `Parse`. Tests: `TestHints`,
  `TestWriteFrontmatter` (`konzept.md`, „Allgemein — schreiben“, „Frontmatter in `list` und
  `read`“; `begriffe.md`, „frontmatter“, „write error codes“).

- **Task 037 — Standard-Account je Hub und maschinenlesbare Auskunft für Clients**
  (2026-11-10, Etappen 1–7 ausgeführt;
  `keph:/user/kamran/tasks/done/002-standard-account-und-client-auskunft.md`, Anlass aus
  k-playbook: das Briefing scheiterte im Devcontainer der Dev-VM):
  - Standard-Account `tokens/<hub>/default` (`internal/assistant/standard.go`, `Resolve`) und
    die Reihenfolge der Wahl — Überschreibung, Standard, einzige Token-Datei, sonst „Wahl
    fehlt“ — in `node mcp add|status|headers`, `node dir` und der Erweiterung für VS Code; den
    ersten nach Namen gibt es nicht mehr;
  - `node account default <hub> [<account> | --unset]` (danach wie `add --auto`, OpenCode folgt
    dem bisherigen Standard, abweichende ausdrückliche Wahl genannt), `setup` setzt den Standard
    beim ersten Account und vor dem zweiten, `list` markiert ihn (`STANDARD`, JSON `default`);
  - der Helfer trägt `--account` nur für eine ausdrückliche Wahl, keine Übernahme mehr aus
    anderen Einträgen, `node mcp status` nennt Abweichungen vom Standard;
  - `node client [--json] [--format <n>] [--no-probe] [--hub …] [--account …]`: Auskunft Format
    1 über config, lokalen Node und Account je Hub, ohne Datenbank und ohne Token;
  - `status` meldet auf einem reinen Client „läuft nicht hier“ (Datenbank und Verzeichnis
    fehlen), Exit 0; fehlt nur die Datei, bleibt es ein Fehler;
  - Doku: `installation.md` („Mehrere Accounts an einem Hub“, „Auskunft für Clients“,
    „Verwalten“), `vscode.md`, `begriffe.md`, `konzept.md` („Bei den Assistenten angemeldet“,
    „Mehrere Hubs“, „Devcontainer“), README; die Version der Erweiterung folgt wie seit Task 027
    der des Binarys. Tests hermetisch (kein 127.0.0.1:7433, kein echtes Token-Verzeichnis).
    Abnahme an den drei Orten und Mindestversion: siehe „Zu testen“.

- **Task 033 — Indizierung von `docs/`: `index.md` je Verzeichnis und `search`** (2026-11-10,
  Etappen 1–7 ausgeführt; `keph:/user/kamran/tasks/done/033-docs-index-und-suche.md`, Entwurf
  `indizierung.md`, Abgleich mit k-playbook in `keph:/user/kamran/workbench/001-docs-indizierung.md`):
  - Vertrag: Vorgang `rebuild_docs` (`rebuilt`, `current`, `no_docs`; nie wiederholt,
    idempotent) und Code `generated_file` (403), ohne neue Fassung (`vertrag.md`);
  - Schreibschutz: `docs/README.md` und jede `index.md` unter `docs/` schreibt nur das System
    (`contract.IsGenerated`, `MayWrite`/`DenyGenerated`, auch der Admin; `hub import` übergeht
    sie); Mahnung erkannt an Name und Urheber `system`, ersetzt mit `write` (übernommen),
    löschen ja, einzeln umbenennen nein; `delete` mit `recursive` nimmt sie mit, `rename` eines
    Verzeichnisses entfernt sie, nach `docs/` hinein mit `index.md` abgelehnt; nach dem Review
    kein neuer Name, der `index.md` oder `README.md` unter `docs/` als Verzeichnis nutzt
    (`contract.ReservedDirOf`, `generated_file`), und der Neubau übergeht einen solchen Bestand,
    statt an `path_conflict` zu scheitern;
  - Hub: `internal/hub/docsindex` (`Build`, `layout.yaml` mit `manual/` und `generated/`,
    Vorlage für `docs/README.md`, Golden-Tests), `Store.RebuildDocs` unter Sperre der
    Collection; CLI `hub collection rebuild-docs`, MCP-Werkzeug `rebuild_docs`;
  - Node: `internal/sections`, Replica Schema 6 mit FTS5 (`sections`, `sections_fts`, `porter
    unicode61`), nachgezogen in `apply`; Werkzeug `search`, `read` mit `section`
    (`section_not_found`), `changes` mit `frontmatter`;
  - Doku: `begriffe.md`, `vertrag.md`, `konzept.md` („Indizierung“, „Allgemein — lesen“,
    „Stufen“), `indizierung.md` (Stand: gebaut), README, `k-playbook-local/k-playbook.md`;
  - Durchlauf mit lokalem `serve` (isoliert, eigene config und Ports) am 2026-11-10. Release
    v0.4.0 am 2026-11-10, der k-playbook-Sitzung gemeldet.

## In Arbeit

- **Task 055 — Versuch mit dem Agenten auf dem Doku-Goldset: liest er die Abschnitte unter
  `also`?** (2026-12-09, Etappen 1–6 ausgeführt; `docs/indizierung.md`, „Suche messen“,
  `docs/konzept.md`, Stufe 5):
  - `searcheval -agent-mcp` gibt die Anleitung des Nodes weiter und schaltet `also` mit
    `-agent-keph-no-also` aus Beschreibung, Schema, Anleitung und Antwort; `agentrun.py` mit
    `restricted`, `agenteval.py` mit `"answer": "doc"` (Abschnitte statt Code-Stellen), Tests mit
    erfundenen Daten;
  - 170 Läufe gegen Node v0.8.0, alle gültig, 11 USD Listenpreis: Hit@3 Abschnitt Sonnet ohne
    `also` 0,90, mit 0,94 (netto +2 im Rauschen), Tokens +4 %; Opus auf Test in beiden Sätzen
    1,00; der Agent liest Anker aus `also` selten und trifft die Fälle, die nur mit Nachbarn
    treffen, auch ohne; `also` bleibt Standard; Messbericht unter
    `keph:/results/2026-12-09-agent-doku-also/README.md`;
  - offen: das Kriterium aus Task 053 gegen die alte Fassung der Code-Doku mit dem Agenten
    (bräuchte die alte Fassung hinter der Hülle) und schwerere Fälle, falls das Thema wiederkommt.

- **Task 054 — Versuch mit dem Agenten: welche Werkzeuge bringen ihn zur richtigen
  Code-Stelle** (2026-12-08, Etappen 1–7 ausgeführt; `docs/indizierung.md`, „Suche messen“,
  `docs/konzept.md`, Stufe 5):
  - `searcheval -agent-mcp` (Hülle für `search`/`read` auf eine Collection, `code_search` über
    Code-Stücke), `tools/searcheval/agentrun.py` (isolierte Läufe mit `claude -p`, Kostengrenze)
    und `agenteval.py` (Zählung, Gültigkeit), Tests mit erfundenen Daten;
  - 295 Läufe auf den 45 Fragen zum Code, alle gültig, 14 USD Listenpreis: Hit@3 Symbol mit Grep
    allein 0,93, mit Doku-Suche 0,93, mit Vektoren über Code 0,91, mit LSP 0,98 (im Rauschen,
    nicht aus LSP-Aufrufen); keine Stufe spart 25 % Tokens oder Aufrufe; Opus auf Test
    widerspricht nicht; Messbericht unter
    `keph:/results/2026-12-08-agent-code-werkzeuge/README.md`;
  - ob Agenten den Abschnitt unter `also` lesen, misst Task 055 (selten, ohne Schaden);
    offen: ein schwereres Goldset für Agenten (Begriffe der Oberfläche), falls das Thema wiederkommt.

- **Task 053 — Verlust der Doku-Suche nach der feiner geschnittenen Code-Doku beheben**
  (2026-12-08, Etappen 1–5 ausgeführt; `docs/indizierung.md`, „Entschieden am 2026-12-08“ und
  „Suche messen“, `docs/konzept.md`, Stufe 5):
  - Hebel A gebaut: `doc_fields` in `replica.SearchParams`, der Rang der Felder des Dokuments
    aus einer eigenen Zeile je Dokument (FTS5-Tabelle `docs_fts`, Fassung der Zerlegung 3);
    eine Replica der Fassung 2 ordnet bis zum nächsten Schreiben wie vorher;
  - Hebel B gebaut: `also`/`also_max`, ein Treffer nennt weitere Abschnitte seines Dokuments
    (`also` mit `heading` und `anchor` in der Antwort von `search`), die Rangfolge bleibt; das
    Messprogramm zählt dazu „mit Nachbarn“ und misst die Länge der Antwort mit dem Code des
    Werkzeugs;
  - gemessen an Doku- und Code-Goldset, neue Standardwerte `doc_fields` `document`, `also` 0,3,
    `also_max` 1: mit Nachbarn gegen die alte Fassung im Wortlaut −0,02/−0,02, Agentenanfrage
    und Wortlaut +0,08/0,00 (Kriterium höchstens −0,04 gehalten); streng Wortlaut Hit@5/MRR
    0,67/0,60 → 0,67/0,61, Agentenanfrage und Wortlaut 0,69/0,43 → 0,69/0,49, weiter unter der
    alten Fassung; Fragen zum Code 0,62 unverändert; Antwort 4,5 % länger; Messbericht unter
    `keph:/results/2026-12-08-doku-suche-verlust/README.md`;
  - Anleitung für Clients und Beschreibung von `search` nennen `also`; Meldung an k-playbook für
    seinen Text zur Suche angelegt;
  - offen: Release (nur auf Wunsch; danach laufende Sitzungen neu starten, sie kennen das Feld
    `also` nicht); der Versuch mit einem Agenten, der zeigt, ob Agenten den Abschnitt unter
    `also` lesen (Workbench 003).

- **Task 052 — Abschnittswahl der Suche für fein geschnittene Dokumente** (2026-12-07, Etappen
  1–6 ausgeführt; `docs/indizierung.md`, „Suche messen“, und `docs/konzept.md`, Stufe 5):
  - zweiter Durchgang der Auswahl gebaut: `near_best`/`near_best_max` in `replica.SearchParams`
    (Standard aus, Ergebnis wie vorher), `fusion.RRFScores`; das Messprogramm gibt Weg A eigene
    Suchparameter (`doc_search`);
  - eigene Spalte für die Listen „Code:“ gebaut, gemessen und zurückgenommen (Listen wieder im
    Text, Fassung der Zerlegung 2);
  - gemessen an Doku- und Code-Goldset: Agentenanfrage und Wortlaut Hit@5/MRR 0,69/0,43 →
    0,77/0,51, Wortlaut 0,67/0,60 → 0,67/0,61, Fragen zum Code 0,62 → 0,60; Kriterium
    (höchstens −0,04 gegen die alte Fassung) von keiner Zeile gehalten, deshalb keine neuen
    Standardwerte; Messbericht unter `keph:/results/2026-12-07-abschnittswahl/README.md`.

- **Task 051 — Suchindex der Replica nach dem Abgleich zusammenlegen** (2026-12-07, Etappen
  1–4 ausgeführt; `docs/indizierung.md`, „Zusammenlegen nach dem Abgleich“):
  - nach jedem Abgleich zählt der Node die Segmente von `sections_fts` und legt sie mit FTS5
    `optimize` zu einem zusammen, sobald es mehr als eines sind (`tidyIndex`); ohne Änderung
    nichts, eine zerfallene Replica einmal ganz;
  - gemessen an einer Kopie der echten Replica mit nachgespielten Abgleichen: ohne Zusammenlegen
    9- bis 14-mal so lange Anfragen, mit dem Verfahren 1,05-fach, Zusatzzeit je Abgleich im
    Median 53 bis 64 ms, höchstens 109 ms; volles Zusammenlegen 75 bis 89 ms; Top 10 gleich;
  - Messprogramm `internal/node/replica/mergeeval_test.go` (Build-Tag `mergeeval`); Todo 33
    erledigt;
  - offen: Release (nur auf Wunsch); bei deutlich größerem Index die Zusatzzeit von `optimize`
    prüfen.

- **Task 050 — Code-Doku im neuen Format nachgemessen** (2026-12-07, Etappen 1–5 ausgeführt;
  `docs/konzept.md`, Stufe 5); kein Code geändert, die Zählregel des Messprogramms erkennt das
  neue Format:
  - alte gegen neue Fassung der erzeugten Code-Doku auf derselben Kopie der Replica; Gold-Anker
    des Doku-Goldsets vorher nach Inhalt nachgezogen und vom Nutzer bestätigt;
  - Fragen zum Code (Weg A, Hit@5 Symbol, alle 45 Fälle) 0,40 → 0,62, Kriterium gehalten;
    Doku-Goldset im Wortlaut Hit@5/MRR 0,71/0,65 → 0,67/0,60, Agentenanfrage und Wortlaut
    0,77/0,58 → 0,69/0,43, Kriterium (höchstens −0,04) verfehlt, Ursache vor allem die
    Abschnittswahl im feiner geschnittenen Dokument;
  - Meldung an k-playbook auf „angenommen“; Messbericht unter
    `keph:/results/2026-12-07-code-doku-nachmessen/README.md`;
  - offen: Versuch mit dem Agenten selbst auf dem Goldset über Code; ob die Abschnittswahl
    zuerst angegangen wird, entscheidet der Nutzer.

- **Task 049 — Fragen zum Code: Code-Doku, Volltext und Vektoren
  über Code** (2026-12-06, Etappen 1–7 ausgeführt; `docs/konzept.md`, Stufe 5;
  `docs/indizierung.md`, „Suche messen“):
  - `tools/searcheval/codechunks.py` (Zerleger für Python-Quelltext in **code chunk**s, Python 3
    mit Standardbibliothek, Test über `make searcheval-test`); Messung über Code in
    `tools/searcheval` mit den Wegen Code-Doku, Volltext über Stücke, Vektoren, Fusion;
    Varianten der Doku über `-code-doc-variant`, Stücke aus Zuordnungen (**mapped chunk**);
  - Goldset mit 45 Fragen (in der Collection, nicht im Repo), Split 28/17, test einmal
    gerechnet: Hit@5 Symbol über alle Code-Doku 0,40, Volltext über Code 0,47, Fusion
    Code-Doku mit Vektoren (granite-97m) 0,69 — Stufe „Vektoren über Code“; Code-Doku mit
    Verweisen je Abschnitt samt Symbol 0,56 (an k-playbook gemeldet); Zuordnung Oberfläche →
    Code als eigene Stücke hebt die Oberflächenfragen um 0,15–0,23; Messbericht unter
    `keph:/results/2026-12-06-code-vektoren/README.md`;
  - offen: ob und wie gebaut wird (Zusammenführen von Abschnitten und Code-Stücken, Herkunft
    der Code-Stücke, Kosten auf dem Hub); Oberflächenfragen bleiben schwach.

- **Task 048 (`048-rag-offline-vergleich`) — RAG Stufe 1: Vektoren gegen die lokale Suche**
  (2026-12-06, Etappen 1–5 ausgeführt; `docs/konzept.md`, Stufe 5; `docs/indizierung.md`,
  „Suche messen“):
  - Einstieg in `replica.Search` für weitere `fusion.List`s (Standard keine, verhaltensneutral
    gemessen); `tools/searcheval` mit Vektorliste über `/v1/embeddings`, Gruppe „englischer
    Weg“, `make searcheval-test`, `SEARCHEVAL_KEEP=1`;
  - granite-97m, granite-311m und harrier-270m auf dem Dev-Split gewählt und einmal auf Test
    bestätigt: kein Gewinn (0,00), Entscheidung „vorerst nicht bauen“; Azure nicht gemessen
    (kein Zugang); Messbericht unter `keph:/results/2026-12-06-rag-offline/README.md`;
  - offen: größeres Goldset (der Dev-Split enthält keinen Fehlschlag des englischen Wegs außer
    Fragen ohne Antwort); Abschnittswahl im Dokument als eigener Versuch.

- **Task 047 (`047-suchfeld-keywords`) — Suchfeld `keywords` im Kopf** (2026-12-05, Etappen
  1–3 ausgeführt, Etappe 4 entfällt; `docs/indizierung.md`, „Entschieden am 2026-12-05“):
  - Spalte `keywords` im Index als Feld des Dokuments gebaut, Schlagwörter für die Messung von
    isolierten Sub-Agenten allein aus den Dokumenten erzeugt, am Goldset gemessen;
  - kein Gewinn für deutsche Fragen im Wortlaut, Bezeichner leicht schlechter: nicht eingebaut,
    Code und Begriff zurückgenommen, Meldung an k-playbook; Messbericht unter
    `keph:/results/2026-12-05-suchfeld-keywords.md`;
  - bleibt: Das Messprogramm prüft die Nebenbedingung auch für `multi`.

- **Task 046 (`046-lokale-suche-verbessern`) — lokale Suche verbessern** (2026-12-05, Etappen
  1–6 ausgeführt; `docs/indizierung.md`, „Entschieden am 2026-12-05“, „Suche messen“):
  - Messprogramm `tools/searcheval` (Build-Tag `searcheval`) und `make searcheval`: Kopie der
    Replica, Goldset aus der Collection, Hit@5 und MRR je Gruppe und Variante, Dev-/Test-Split,
    Koordinatensuche auf Dev; Messbericht unter `keph:/results/2026-12-05-lokale-suche/`;
  - Anfrage (`replica/query.go`): Füllwörter, Bezeichner und Phrasen, Teilanfragen alle /
    irgendeiner / Bezeichner, gewichtete RRF (`internal/fusion`);
  - Index: Spalten `heading` und `idents`, `sections.Version` 2, Neubau mit `optimize`; Gewichte
    je Spalte neu, Felder des Dokuments mit eigenem Faktor, ein Abschnitt je Dokument;
  - `search` mit `queries` (höchstens 5) und `max_tokens`; die besten drei Treffer tragen
    `text`/`truncated` (`replica/text.go`); Beschreibung und `instructions.md` neu;
  - Endmessung: Hit@5/MRR aller Fragen im Wortlaut von 0,55/0,47 auf 0,73/0,65, auf dem
    Test-Split +0,10/+0,11; kein Paar unter dem Ausgangswert; `make dev-install` am 2026-12-05;
  - offen: Probe in einer neuen Sitzung (siehe „Zu testen“); Release und Meldung an k-playbook zur Umstellung auf
    `queries`.

- **Task 045 (`045-vscode-baum-eigene-collection`) — VS Code: Baum zeigt ohne Einstellung nur
  die Collection des Projekts** (2026-11-26, Etappen 1–3 ausgeführt; `docs/vscode.md`,
  „Baumansicht“, „Welche Collections“):
  - **Geändertes Verhalten:** Ungesetzt zeigt der Baum nicht mehr alle lesbaren Collections,
    sondern die **project collection** — `hub` und `collection` im Block `kephalaion:` der
    `.k-playbook/K-PLAYBOOK.yaml` jedes Projektordners, nur dort, nicht aufwärts. **Ein Projekt
    ohne `K-PLAYBOOK.yaml` zeigt nach dem Update einen leeren Baum.** Zurück geht es mit
    „Collection im Baum zeigen“ oder indem man `kephalaion.collections` setzt;
  - Regeln in `vscode/rules.js`: `parseProjectCollection` (ohne YAML-Bibliothek),
    `shownCollections(setting, readable, project)`, `removalWritesSetting`;
  - `vscode/extension.js`: Lesen über `workspace.fs` beim Aktivieren, nach jeder Änderung der
    Workspace-Ordner und über einen Watcher je Projektordner; das Lesen läuft in der
    Warteschlange vor dem Herausnehmen der `keph://`-Ordner, „Collection im Baum zeigen“ und
    „… aus dem Baum nehmen“ warten darauf; das Herausnehmen schreibt die Einstellung auch
    ungesetzt, sobald eine herausgenommene Collection nicht gezeigt wird;
  - `viewsWelcome` und die Beschreibung von `kephalaion.collections` nennen Datei und
    Einstellung; Tests in `vscode/test/rules.test.js` und `vscode/test/extension.test.js`;
  - Doku: `docs/vscode.md`, `docs/konzept.md` (zweite Stelle, an der Kephalaion k-playbook beim
    Namen kennt), `docs/begriffe.md`, `README.md`, `vscode/README.md`.

- **Task 044 (`044-vscode-ordner-entfernen`) — VS Code: Einbinden von Collections als
  Workspace-Ordner entfernen** (2026-11-26, Etappen 1–3 ausgeführt; `docs/vscode.md`,
  „Baumansicht“):
  - `syncWorkspaceFolders` nimmt jeden `keph://`-Ordner neben einem anderen Ordner beim
    Aktivieren und nach jeder Änderung der Workspace-Ordner heraus, ohne Einstellung, nach
    `rules.folderRemovalPlan`; ein reiner Collection-Workspace bleibt (geduldeter Grenzfall);
  - weg: Einstellung `kephalaion.workspaceFolders`, das Wiedereinhängen aus dem
    `workspaceState` (der Schlüssel `kephalaion.removedFolders` wird einmal geleert), die Befehle
    „Collection einbinden“ und „Projektterminal öffnen“, die Vorgabe `terminal.integrated.cwd`;
  - Tests in `vscode/test/extension.test.js` nachgezogen, neu: kein Befehl hängt einen
    Workspace-Ordner ein;
  - Doku: `docs/vscode.md`, `README.md`, `vscode/README.md`, `konzept.md`, `begriffe.md`;
    Todo 31 erledigt.

- **Task 043 (`043-vscode-collection-baum`) — VS Code: Collections als Baumansicht statt
  Workspace-Ordner** (2026-11-25, Etappen 1–7 ausgeführt; `docs/vscode.md`, „Baumansicht“):
  - Regeln ohne `vscode` in `vscode/rules.js` (`shownCollections`, `folderRemovalPlan`,
    `mergeCollections`, `dropTarget`, `headingLine`, `treeNameError`) mit Tests;
  - Baum „Kephalaion“ im Explorer über `KephFs` (Wurzel nach `kephalaion.collections` und
    `whoami`, Neuladen aus `onDidChangeFile`, `reveal`), Bearbeiten über `workspace.fs`,
    Ziehen und Ablegen (verschieben in der Collection, Kopie aus dem Projekt, nie
    überschreiben), „In den Projektordner kopieren…“;
  - „Kephalaion: Dokument öffnen“ (`list` mit `recursive`) und „Kephalaion: Suchen“
    (`search`, nur `docs/`) — Abkehr von „keinen eigenen Suchbefehl“ (2026-09-26), vom Nutzer
    am 2026-11-25 bestätigt;
  - „Collection im Baum zeigen“ / „… aus dem Baum nehmen“ schreiben `kephalaion.collections`;
    Schalter `kephalaion.workspaceFolders` (Standard `true`), `false` nimmt die
    `keph://`-Ordner Bereich für Bereich heraus und merkt sie, `true` hängt sie wieder ein;
  - der Baum am 2026-11-25 vom Nutzer im echten VS Code geprüft; Offenes unter „Zu testen“;
  - **Folgeschritt** (Todo 31): erledigt mit Task 044 — das Einhängen ist entfernt, ohne den
    Zwischenschritt mit Standard `false`.

- **Task 039 (`039-hub-export-restore`) — Hub-Export und -Restore unabhängig von der Datenbank**
  (2026-11-24, Etappen 1–3 ausgeführt, in v0.5.0):
  - Format `internal/hub/archive` (Fassung 1): `tar.gz` mit `manifest.json` (Format,
    Schemafassung, Revision, `hub_id`, `serve_stopped`, Zeitpunkt, Binary, Zeilen je Teil), je
    Tabelle `<tabelle>.jsonl`, `files/<collection>/<name>` nur zum Lesen;
  - `Store.Dump` liest alle Tabellen außer `requests` samt `db_info` in einer Lesetransaktion
    mit `ReadOnly: true` (unter SQLite `BEGIN`, kein Schreiber wartet); die Spalten an einer
    Stelle (`store.DumpTables`), ein Test hält sie am Schema fest. `Store.Restore` schreibt in
    einen leeren Hub, in einer Transaktion, nichts Eigenes; die `SchemaVersion` blieb 7;
  - `hub export` versucht die Sperre von `serve` (`serve_stopped`), `hub restore
    [--keep-hub-id]` nur bei angehaltenem `serve`, `--keep-hub-id` nur nach `serve_stopped:
    true`;
  - Tests: Rundreise Export → Restore → Export je Teil als Multimenge samt Revision und
    `hub_id`; ein Schreiber neben dem Export wartet nicht; Ablehnungen ohne Änderung; der Node
    gleicht nach `--keep-hub-id` ohne Leeren weiter ab und leert nach einem Restore ohne die
    Option seine Replica;
  - Doku: `begriffe.md` (hub export, hub restore, dump, export archive), `konzept.md` („Export
    und Restore des Hubs“), `installation.md` („Umzug und Wiederherstellen über einen Export“,
    „Neue Schemafassung“), README; Projektregeln „Datenbanken“ nachgezogen (Ausnahme der
    Lesetransaktion, Abbildung in `hub restore` bei neuer Schemafassung, „Abgeleitetes steht
    nicht im Export“ meint `config export`).
- **Task 040 (`040-mcp-instructions`) — Anleitung für Clients bei `initialize`** (2026-11-24,
  Etappen 1–3 ausgeführt, in v0.5.0): Der Node gibt jedem Client einen festen Text
  als `instructions` mit — Grundprinzip, Adresse `<hub>:<collection>`, `whoami` als Einstieg, je
  Fall (`login` `missing`, `invalid`, `never_synced`) die Abhilfe auf der Kommandozeile und der
  Verweis auf die Doku im Repo.
  - Text in `internal/node/mcpnode/instructions.md` (`go:embed`), voll und verdeckt derselbe,
    ohne Version und Namen; höchstens 2048 Bytes. Claude Code kürzt `instructions` nach 4096
    Zeichen (vor v2.1.296 nach 2048), belegt aus seiner Doku und gemessen mit 2.1.331;
  - Tests: gleicher Text lokal, verdeckt und über den Proxy angemeldet, Länge, keine Namen des
    Test-Setups; jedes Wort in Backticks ist ein Werkzeug oder ein Feld aus `whoami`, jedes
    genannte Kommando gibt es (`cmd/kephalaion`);
  - nebenbei richtiggestellt: Die Beschreibung von `search` sagte, neu Geschriebenes finde es
    erst nach dem Abgleich — eigene Schreibvorgänge stehen sofort im Index (Test
    `TestSearchFindsOwnWrite`);
  - Doku: `begriffe.md` (instructions), `konzept.md` („Werkzeuge“, „Anleitung für Clients“),
    `installation.md` („Bei den Assistenten anmelden“), README.
- **Task 042 (`042-abgleich-auf-anforderung`) — Abgleich auf Anforderung: MCP-Werkzeug `sync` am
  Node, `node sync` auch vom reinen Client aus** (2026-11-24, Etappen 1–5 ausgeführt, in
  v0.5.0): Anlass war die Befund-Vorprüfung von k-playbook, die im Devcontainer an
  `node sync: Datenbankdatei fehlt` scheiterte.
  - Werkzeug `sync` (`internal/node/mcpnode/sync.go`): Feld `hub`; antwortet erst, wenn ein
    Abgleich des Eintrags geendet hat, der nach der Anfrage begonnen hat; Erfolg mit
    `sync.revision`, `sync.last_success` des abgewarteten Abgleichs und ohne `sync.last_error`;
    jeder Fehler mit `error.code`. Neu sind zwei Codes, `sync_timeout` (Wartefrist 40 s) und
    `never_synced`; `unknown_hub` und `hub_refused` sind nun auch Codes eines Werkzeugs.
    Angestoßen wird erst nach `login` `ok`, ohne Drosselung; über einen Proxy ohne gültige
    Anmeldung bleibt die Antwort verdeckt;
  - Abgleich im Hintergrund (`cmd/kephalaion/bgsync.go`): der wartende Anstoß `kickWait` neben
    `kick` — der gestartete Abgleich oder, läuft schon einer, der Nachfolger, den sich alle
    Wartenden teilen; entfernter Eintrag und Ende von `serve` wecken die Wartenden sofort. Der
    Vertrag ist unberührt: kein Schreibvorgang, kein `request_id`;
  - `kephalaion node sync` geht mit `--node` oder auf einem reinen Client über MCP (dieselbe
    Erkennung wie `status`, `pureClient`); ohne Alias der eine Hub unter `tokens/`, sonst
    Exit 2; ein Node ohne das Werkzeug wird an `tools/list` erkannt. Anmeldung und Verbindung
    teilt es mit `node dir` (`nodelogin.go`, `connectNodeSession`, `callTool`);
  - Doku: `begriffe.md` (on-demand sync, sync (tool), never_synced, sync_timeout), `konzept.md`
    („Abgleich“, „Auf Anforderung“, mit der Tabelle der Codes je Fall), `installation.md`
    („Einen Abgleich anfordern“ — die Vorlage, nach der k-playbook umstellt), README;
  - offen: das Release und die Abnahme im Devcontainer („Zu tun“, „Zu testen“). Die Umstellung
    selbst (`SyncHub` ruft das Werkzeug) geschieht im Projekt k-playbook.
- **Task 038 (`038-hub-backup`) — Sicherung des Hubs: Snapshot der `hub.db` im laufenden
  Betrieb, Rotation, Timer auf der VM** (2026-11-14, Etappen 1–2 ausgeführt): `kephalaion hub
  backup [--dir] [--keep]` schreibt neben `serve` einen Snapshot (`VACUUM INTO` als einzelne
  Anweisung), stellt ihn auf WAL, prüft ihn (`integrity_check`, `journal_mode`, Rolle,
  Schemafassung) und benennt ihn erst dann in `hub-<UTC>-r<revision>.db` um (`0600`, Verzeichnis
  `backups/` `0700`); eine Datei, die die Prüfung nicht besteht, wird gelöscht; Rotation nur
  über Dateien mit dem Namen einer Sicherung. `kephalaion hub reset-id` vergibt nach dem
  Zurückspielen eine neue `hub_id`, nur bei angehaltenem `serve`. Belegt durch Tests: Snapshots
  neben Schreibern sind ein Stand; nach dem Einsetzen einer älteren Sicherung und `reset-id`
  leert ein Node seine Replica und gleicht neu ab; ein nach der Sicherung rotiertes Node-Token
  kennt der Hub nicht mehr, der Node kann es nicht selbst rotieren, erst `hub node token` hilft
  (`installation.md`, „Sicherung und Wiederherstellung“; `konzept.md`, „Speicherung“). **Etappe 3
  ist offen, nichts dazu geändert:** Sie ist auf die Dev-VM geschrieben (Rolle `kephalaion` in
  `~/dev/vm`: `kephalaion-backup.service` und `.timer`, `make kephalaion-backup-pull` über
  `ssh devvm-admin`). Seit dem 2026-11-12 läuft der Hub aber auf einem eigenen Server, die Dev-VM
  trägt keinen Hub mehr (`~/dev/vm/hub/README.md`; dort steht das Umzielen von Task 038 als
  Entscheidung des Nutzers). Zu entscheiden, bevor Etappe 3 läuft: Timer auf dem Rechner des Hubs
  (Playbook `hub`), über welchen Zugang die Stände geholt werden und wohin. Die Units selbst
  stehen in `installation.md`. Export und Restore unabhängig von der Datenbank: Task 039 (oben).

- **Task 037 (`037-upgrade-auto-signale`) — `upgrade --auto`: SIGTERM und SIGINT ohne halben
  Zustand** (2026-11-11, Etappen 1–4 ausgeführt): Signale fängt nur der Zweig `--auto` ab;
  vor dem Ersetzen `failed`, `interrupted` ohne Änderung, danach laufen Neustart, Prüfung und
  Rückweg mit eigenen Fristen zu Ende (Höchstdauer 75 s mit Dienst, 5 s ohne), Kinder ab der
  Grenze in eigener Prozessgruppe; ein ausstehender Neustart wird nachgeholt; Rückweg-Datei
  `.kephalaion-upgrade-backup-<version>-…`, Aufräumen alter temporärer Dateien
  (`installation.md`, „`upgrade --auto`“; `konzept.md`, „Upgrade ohne Menschen“). Abnahme sind
  die Tests mit eingespeistem Signal. Veröffentlicht in v0.4.2 (2026-11-11) und der
  k-playbook-Sitzung zu deren Task 141 gemeldet (reason `interrupted`, Höchstdauer, Abstand
  SIGTERM → SIGKILL mindestens 75 s, JSON nach SIGTERM auswerten, ausstehender Neustart).

- **Task 036 (`036-upgrade-auto-fuer-nodes`) — `kephalaion upgrade --auto`: ein Node
  aktualisiert sich selbst, wenn es gefahrlos geht** (2026-11-11, Etappen 1–4
  ausgeführt): `whoami` nennt das Release des Hubs (`release`, additiv, `vertrag.md`); `upgrade
  --preflight --json` prüft mit dem neuen Binary die Datenbanken; `upgrade --auto [--json]` mit
  den Stufen 1–13, Sperre, Rückweg nach dem Neustart (`installation.md`, „Upgrade: was
  Kephalaion meldet“; `konzept.md`, „Upgrade ohne Menschen“). Abnahme Teil A sind die Tests mit
  nachgespieltem GitHub und Hub. **Einspielen von Hand:** erst die VM per Ansible auf das
  Release mit Task 036, dann `kephalaion upgrade` in der WSL; ein älteres Binary kennt `--auto`
  nicht (Exit 2). Offen Teil B (unten, „Zu testen“) und der Folgetask in k-playbook
  (`k-playbook upgrade` ruft `--auto --json`).

- **Task 032 — Idempotenzschlüssel für die Schreibvorgänge** (2026-10-15, Etappen 1–5
  ausgeführt; Anlass k-playbook Task 088): wahlweise `request_id` bei `create`, `write`, `delete`
  und `rename` im Vertrag und an den Werkzeugen des Nodes; der Hub merkt sich einen Erfolg in
  derselben Transaktion (Tabelle `requests`, Hub-Store Fassung 7, nicht im Export, Frist 24
  Stunden) und antwortet auf eine Wiederholung `replayed` mit Revision und `ids`, ohne Zeilen;
  derselbe Schlüssel für einen anderen Vorgang ist `invalid` (`vertrag.md`, „Wiederholung mit
  Schlüssel“). Lokal mit curl gegen Hub und Node durchgespielt. **Reihenfolge beim Einspielen:
  erst den Hub (Export/Import, `installation.md`, „Neue Schemafassung“), dann die Nodes** — ein
  älterer Hub übergeht den Schlüssel still. Offen das Einspielen auf der VM.

- **Task 031 — Eine Collection, die der Hub selbst aus einem Release füllt** (2026-10-12,
  Etappen 1–5 ausgeführt): `public` als Eigenschaft jeder Collection, die eingebettete Liste
  der Quellen (`internal/hub/source`, erster Eintrag `k-playbook`), fest abonnierte
  Collections, `hub collection fetch|show`, Vorgang `fetch` und MCP-Werkzeug `fetch_release`;
  Hub-Store Fassung 6, Replica Fassung 5, Exportformat 9 (`konzept.md`, „Öffentliche
  Collections und Collections mit Quelle“). Lokal durchgespielt über die Tests mit
  nachgespieltem GitHub. Offen der Durchlauf auf der VM mit `kascada/k-playbook`, sobald ein
  Release `k-playbook-defaults.tar.gz` trägt (v0.12.0 trägt es nicht) — vorher `vm:k-playbook`
  in `k-playbook-dev` umbenennen, Schema per Export/Import, dann `hub collection fetch
  k-playbook`; dazu Todo #19 (Anfrage über den Node einschränken) und #20 (Abo abschaltbar).

- **Task 025 — Fehlversuche fälschungssicher zählen, ohne richtige Clients zu sperren:** gebaut
  am 2026-10-09 (Etappe 1: Weg 4 lokal mit Caddy 2.11.7 und mit `fail2ban-regex` auf der VM
  belegt; Etappe 2: Antwort-Header `X-Keph-Login: invalid` über den Proxy; Etappe 3: Anstoß des
  Abgleichs nach einem abgewiesenen Paar zu einem bekannten Account, gedrosselt; Etappe 4: die
  Erweiterung für VS Code mit Schranke, Pause je Paar und Budget in der Pausendatei für alle
  Fenster, `vscode/pause.js`), auf der VM ausgerollt (Etappe 5: Rollen `kephalaion`, `caddy`,
  `fail2ban`; die Jail `kephalaion-mcp` liest das Zugriffslog von Caddy mit `remote_ip`; Abnahmen
  T1–T10 in `~/dev/vm/ansible/roles/kephalaion/README.md`, „Stand 2026-10-09“), dokumentiert
  (Etappe 6). Offen die Abnahme durch den Nutzer mit mehreren
  VS-Code-Fenstern und mit `rotate` gegen die VM, Schritte unter „Zu testen“.

- **Task 030 — Abnahme der Statusleiste in der WSL:** gebaut am 2026-10-08 (Etappe 1, belegt
  am Wegwerf-Node mit zwei Einträgen auf denselben Hub), Doku
  nachgezogen (Etappe 2); offen die Abnahme durch den Nutzer in der WSL mit einem Wegwerf-Node
  und im DevContainer der VM, Schritte unter „Zu testen“.

- **Task 029 — Abnahme der Admin-Ansicht auf der VM:** eingespielt am 2026-10-07 und von der KI
  mit Probenutzern geprüft; offen die Abnahme mit eigenen Sitzungen (Rolle im Portal vergeben),
  Schritte unter „Zu testen“.

- **Task 028 — Abnahme mit echtem Einrichtungstoken auf der VM:** Nacharbeit des Nutzers,
  Schritte unter „Zu testen“ und in `~/dev/vm/kephalaion/README.md`, „Stand 2026-10-06“.

- **Task 018 und 019, Etappe 4 — Abnahme auf der VM:** Nacharbeit des Nutzers, Schritte in
  `~/dev/vm/kephalaion/README.md`, „Abnahme des HTTPS-Wegs“ (mit `/kephalaion/hub` und
  `uri strip_prefix /kephalaion`); siehe „Zu testen“.
- **Task 026 — Abnahme der Weboberfläche auf der VM:** eingespielt am 2026-10-05 und von der KI
  abgenommen (Punkte 2–4 unter „Zu testen“, die Seite über Caddy und authproxy mit einem
  Probenutzer); offen nur Punkt 1, die eigenen Accounts im Browser mit Sitzung als `kamran` bzw.
  `gabriel` (Nutzer). Sie ersetzt die offenen
  Schritte der Abnahme von Task 020 (G2–G5, G7 in `~/dev/vm/kephalaion/README.md`, „Abnahme der
  Weboberflaeche“): Die Abfrage des Account-Tokens gibt es nicht mehr.
- **Task 021 — Abnahme des Verzeichnis-Scopes auf der VM:** Nacharbeit des Nutzers, Schritte
  unter „Zu testen“ und in `~/dev/vm/kephalaion/README.md`, „Abnahme von Task 021“.
- **Task 023 — MCP und Kommandozeile über `https`, Etappe 6:** gebaut (Etappe 1–3), auf der VM
  eingespielt am 2026-10-02 (Etappe 4: Binary dev 493b6bd, Caddy mit `/kephalaion/mcp` und Log
  ohne Request-Header, Jail `kephalaion-mcp`; `~/dev/vm/kephalaion/README.md`, „Stand
  2026-10-02“), dokumentiert (Etappe 5: `installation.md`, „Node für Clients anderer Rechner“),
  abgenommen am 2026-10-02 aus der WSL: `node dir pull|push` und `node mcp add|status --node`
  aus einem `HOME` ohne Node, `whoami` über `https` in neuen Sitzungen von Claude Code, OpenCode
  und Codex (`app-server`), verdeckt ohne Anmeldung, lokal alles wie bisher, kein Token im
  Journal, lokale Einträge wie vorher; VS Code 0.0.7 mit entfernter `nodeUrl` vom Nutzer
  abgenommen (A10). Gemessen: Die Erweiterung schickt rund 2 Anfragen je
  Sekunde, ein ungültiges Token sperrt in Sekunden; nach `rotate` ein Fenster bis zum Abgleich
  des entfernten Nodes (siehe „Zu besprechen“).

## Zu tun

- **Spätere Rotation ohne eigenen Node** (Todo 18, Folgearbeit von Task 028): `setup` richtet
  nur ein; wer keinen eigenen Node hat, braucht für jedes spätere Rotieren den Admin
  (`installation.md`, „Ein Client ohne eigenen Node“).
- **Anleitung für neue Mitarbeiter** (Folgearbeit von Task 028, nicht Teil davon): den Teil
  für den Mitarbeiter in `squad-km-dev-setup/k-playbook-local/docs/manual/einrichtung-neue-mitarbeiter.md`
  auf `kephalaion node account setup` umstellen.
- **Absicherung des lokalen Zugriffs (Todo #17)** (Folge-Task nach Task 029; Entscheidung des
  Nutzers vom 2026-10-06: die größere Grenze bis dahin hingenommen): Der Hub glaubt jedem
  `X-User` und `X-User-Roles`, der ihn auf Loopback erreicht. Wer den Port erreicht —
  Benutzer und Prozesse auf dem Rechner des Hubs, lokale KIs, Container mit Host-Netz,
  SSH-Tunnel der Nodes —, sieht so Accounts und Rechte eines beliebigen Users oder, mit der
  Rolle, aller (keine Tokens). Zwei Wege: (a) der Hub prüft eine signierte Bestätigung von
  authproxy (Ed25519, `aud=kephalaion`, `exp` etwa 60 s, User und Rollen darin, nur der
  öffentliche Schlüssel in der config) oder (b) die Weboberfläche auf einem eigenen Listener als
  Unix-Socket, den nur Caddy erreicht. Die Task ändert den Viewer (`gui.HeaderViewer`) und die
  Stelle, an der er entsteht (`hubViewer` in `serve.go`), bei (b) dazu den Listener — nicht
  Eingänge und Seite (`konzept.md`, „Die Weboberfläche am Hub“; `installation.md`, Option
  Weboberfläche, „Grenze lokaler Prozesse“).
- **Hinweis zum Upgrade (Task 029):** am 2026-11-10 mit `gh release edit` in die Notizen von
  v0.4.0 aufgenommen („Upgrade von einer Fassung vor v0.3.0“); in v0.3.0–v0.3.2 fehlt er.
  `release.yml` schreibt ihn nicht von selbst.

- **Nach Task 016 und 021:** Die Sperre von `push` bleibt (entschieden am 2026-09-30); weitere
  Ziele nur als einzeln freigegebene Verzeichnisse — gebaut in Task 021 (`konzept.md`,
  „Verzeichnis-Scope“, „Einen Ordner abgleichen“). Nicht gebaut: exklusive Verzeichnisse und
  `write` als Liste von Präfixen. Das Update von `vendor/k-playbook/` und das Überlagern macht
  k-playbook. Die Erweiterung für VS Code merkt sich `writable` je Collection aus dem letzten
  `read` (`extension.js`, `this.writable`) — unter `vendor/` und in einem Verzeichnis mit
  Verzeichnis-Scope kann die Anzeige eines Ordners deshalb vom Recht des zuletzt gelesenen
  Dokuments abhängen; `stat` je Dokument ist richtig.

- **MCP bei den Assistenten, dann über `https`** (entschieden am 2026-09-30):
  - **Task 022 — bei den Assistenten anmelden, lokal:** erledigt, siehe „Erledigt“.
  - **Task 023 — MCP und Kommandozeile über `https`:** gebaut und auf der VM eingespielt, siehe
    „In Arbeit“ (`konzept.md`, „Entfernt: MCP über HTTPS“; Fehlversuche über die Jail
    `kephalaion-mcp`). Grenzen
    (`installation.md`, „Node für Clients anderer Rechner“, „Grenzen“): entfernte Adresse auf
    einem Rechner mit eigenem Node nur bis zum nächsten automatischen Anstoß; kein abweichender
    Alias am entfernten Node; eigene CA bei den Assistenten nur aus den Binaries belegt, nicht
    geprobt.
  - **Devcontainer:** nur dokumentiert, zwei Wege (`konzept.md`, „Devcontainer“); die
    Einzelheiten entstehen im Projekt mit dem Devcontainer. Unter WSL probiert: Ein Container
    erreicht den Node des Hosts über `host.docker.internal`; mit einem Weiterleiter im
    Container gehen MCP und `node dir` ohne Änderung am Binary. Auf dem Mac nicht probiert.

- **macOS-Job in CI wieder einschalten:** seit 2026-09-26 auf Wunsch des Nutzers abgeschaltet
  (`if: false` in `.github/workflows/ci.yml`, Job `macos`); später `if: false` entfernen. Stand:
  Er lief, einzig `TestBackgroundSync` scheiterte (Läufe 36260080975, 36260519391; grün waren
  36259254294 im dritten Versuch und 36260980326) — an einer Race-Condition im Test, seit
  Task 013 behoben; der Job bleibt trotzdem vorerst aus (Task 011, Etappe 5).

- **Update-Hinweis einstellbar oder zwischengespeichert** (vorgemerkt 2026-09-26, Todo):
  `node whoami` fragt GitHub bei jedem Aufruf, auch ohne Account und vor der Prüfung des
  Namens (ohne Netz bis zu 10 s, geteiltes Limit 60 Anfragen je Stunde und Adresse); `whoami`
  zeigt `update` immer. Nicht immer ausgeben: einstellbar machen oder die Antwort
  zwischenspeichern, auch für die Kommandozeile. Hängt mit „Tägliche Frage nach einem Update
  abschaltbar?“ unter „Zu besprechen“ zusammen (Task 011, Code-Review, Punkt 1).
- **Kleinere Punkte aus dem Review von Task 011** (`done/011-…`, „Code-Review“, Punkte 2–5):
  - `upgrade` endet mit Exit 1, wenn nach dem Ersetzen der Neustart des Dienstes scheitert;
    die Hilfe sagt zu Exit 1 „das Binary bleibt unverändert“ — eigener Exit-Code oder Hilfe
    und `docs/installation.md` ergänzen (2);
  - `serve` fragt bei jedem Start nach einem Update; „höchstens einmal am Tag“ gilt je Prozess,
    häufige Neustarts (`make dev-install`, `Restart=on-failure`) fragen jedes Mal (3);
  - `config.Location.System()` erkennt die globale config nur am bereinigten Pfad; über einen
    Symlink gilt sie nicht als global (Weg des Upgrades, Dienstzeile) (4);
  - `make dev-install` wiederholt Unit-Name und Label aus `internal/service` (5).
- **Kleinere Punkte aus dem Review von Task 013** (`done/013-…`, „Code-Review“, Punkte 1, 2, 5, 6):
  - der Ausdruck für die Suite steht in `ci.yml` zweimal (`run-name`, `env.SUITE`); laufen
    sie auseinander, zählt `release` womöglich einen schnellen Lauf als vollständig (1);
  - `release` liest die URL nur aus stdout von `gh workflow run`; steht sie woanders, greift
    der Rückfall über die Kennung, bis zu 60 s später (2);
  - `TestServe` ist nur langsam, weil das Beenden 5 s auf eine ungenutzte Verbindung wartet;
    mit `CloseIdleConnections` vor dem Beenden wieder schnell (5);
  - `make check` gibt `go test  ./...` mit doppeltem Leerzeichen aus (6).

- **VS-Code-Erweiterung in die Installation:** heute nur aus `vscode/` von Hand gebaut und
  mit `code --install-extension` installiert. Gehört ins gemeinsame Release und in die
  Installation — als Asset `.vsix` oder ins Binary eingebettet (`kephalaion vscode install`),
  dazu `upgrade`; Node.js und `vsce` in der CI (`docs/vscode.md`, „Ein Repository, ein
  Release“; Task 011).

- **Rotation des Node-Tokens** (vorgemerkt 2026-09-26): Ein Node rotiert sein Token bei einem
  Hub selbst, anders als ein Account — er hält es in `node.db` (`hubs.token`) und kann das neue
  dort ablegen, ohne fremde Konfiguration. Vorbild `rotate` der Accounts: neues Token vor dem
  Aufruf als ausstehend merken, altes zur Anmeldung, Hash des neuen, danach ersetzen.
  **Entschieden 2026-09-26: Auch beim Node ist der erste Vorgang ein `rotate`** — das Token aus
  `hub node add` taugt nur zur Einrichtung; das erste `rotate` prüft Verbindung und
  Zusammenspiel gleich bei der Einrichtung. Kommt erst, wenn `rotate` gebaut ist. Grundsatz: Nodes werden wie Accounts behandelt, außer wo es anders sinnvoll
  ist (`konzept.md`, „Offene Punkte“, Token-Rotation).
- **Danach (Konzept, „Stufen“):**
  - Stufe 1, Rest nach Task 033: Ereignisstrom (SSE/Long-Polling, Todo #10); automatischer
    Neubau von `docs/` (zurückgestellt, `indizierung.md`, „Zurückgestellt“);
  - Stufe 2, Rest nach Task 014: `create_numbered`;
  - Stufe 3: `append`, `replace_section`, `supersede`, `replace_directory`;
  - Transport `ssh` (Entwurf geparkt in `k-playbook-local/inbox/chat/`, derselbe Anschluss
    wie `https` im `connector`); der Hub bleibt auf Loopback, nach außen spricht der Proxy;
  - Lauschen auf der Docker-Bridge für Devcontainer unter Docker Engine (Linux ohne Docker
    Desktop, mit `--add-host=host.docker.internal:host-gateway`) — unter Docker Desktop nicht
    nötig (`konzept.md`, „Devcontainer“);
  - PostgreSQL-Umsetzung des Hub-Stores (DDL, `BIGINT`);
  - Migrationsrahmen, sobald Daten bleiben müssen;
  - Markdown-Export des Stores;
  - Begrenzung von Fehlversuchen bei der Anmeldung — dringlicher, seit der Hub hinter dem
    Proxy nach außen spricht (Task 018); die Weboberfläche fragt seit Task 026 kein Token mehr
    ab. Übergang fail2ban auf das Caddy-Log (`installation.md`, „Bekannte Grenze“). Am
    MCP-Eingang des Nodes über den Proxy: fail2ban auf `login=invalid` im Log des Nodes
    (Task 023, `installation.md`, „Node für Clients anderer Rechner“).
- **Kleinere Punkte aus dem Review von Task 008** (`done/008-…`, „Code-Review“, Vorschläge 3–12):
  - `reset` prüft nur `entry_id`, nicht die alte `hub_id` — doppeltes Verwerfen bei zwei
    parallelen Resets (3);
  - neues `sync_interval` wirkt erst nach dem laufenden Timer, bei `0` bis zu 30 s
    (`syncIdle`); in der Hilfe nennen (5, Ausführung);
  - `outcome`/`skipped` in `bgsync.go` für entfernte Einträge nicht geräumt; https → http →
    https ohne zweite Logzeile (6);
  - verwaiste `.db.new-<ULID>`-Dateien nach einem Absturz; `os.Link` setzt Hardlinks voraus (7);
  - je Runde ein neuer `connector`, bei `http` womöglich offene Idle-Verbindungen (8);
  - `whoami` liest die Hubs zweimal und öffnet je Replica bis zu zweimal (9);
  - nach `Remove` in `openForSync` sehen lesende Pfade eines alten `*sql.DB` womöglich die neue
    Datei — nur schreibende Pfade geschützt; im Kommentar festhalten (10);
  - Unit-Test der Log-Zustandsmaschine mit gefälschtem Connector; die Langsamkeit der
    Log-Tests über `serve` ist mit Task 013 gelöst — sie fallen unter `-short` weg und laufen
    nur noch im vollständigen Lauf, auf `dev` bleibt die Zustandsmaschine ungeprüft (11);
  - geloggte „Revision“ ist das Minimum über die Collections; so benennen (12);
  - ungültiges `sync_interval` aus `config import` wird nicht abgewiesen, `serve` nimmt 30 s
    (Ausführung, Restrisiken);
  - `last_error` in `whoami` nur als fester Satz je Fehlerart (Adresse); bewusst, ggf.
    besprechen (Ausführung, Restrisiken).
- **Kleinere Punkte aus Reviews (Task 003):**
  - `node hub add` prüft Transportregeln erst nach der Token-Eingabe;
  - `parseFlags`: Flag-Wert `--` gilt als Ende der Optionen;
  - `status` auf eine schreibgeschützte Datenbank;
  - Index für `CollectionCountDocs`/`AccountRows` prüfen, jetzt wo es Dokumente gibt.

## Zu testen

- **Task 046 — `search` in einer neuen Sitzung** (nur der Nutzer; nach `make dev-install` und
  Neustart der Sitzung): Eine Sitzung, die vor dem Update lief, lehnt die Antwort von `search` ab,
  weil ihr gespeichertes Ausgabeschema `text` und `truncated` nicht kennt. In einer neuen
  Sitzung prüfen, dass `search` `queries` und `max_tokens` anbietet, die besten drei Treffer
  `text` tragen und der Rang zum Messbericht passt (drei Fälle aus dem Goldset je Sprache).

- **Task 043/044 — Baumansicht im echten VS Code** (nur der Nutzer; nach einem Build mit der
  Erweiterung, `make vscode-install`): der Baum ist am 2026-11-25 geprüft. Offen sind die
  Handgriffe in `docs/vscode.md`, „Baumansicht im echten VS Code noch zu prüfen“, Punkt 8
  (Baum → Explorer, Ergebnis notieren) und Punkte 12 und 13 (Task 044): gespeicherter Workspace
  mit Projekt und `keph://`-Ordner an Index 1 bzw. 0 → der Ordner verschwindet, die Datei
  verliert nur diese Zeile, der Baum zeigt die Collection, danach Terminal ohne Ordnerauswahl
  und ob ty läuft (sofort, nach Neuladen des Fensters oder erst nach Neustart; Ergebnis
  notieren). Dazu Punkte 15 und 16 (Task 045): Projekt mit `K-PLAYBOOK.yaml` öffnen → nur die
  eigene Collection, „Collection im Baum zeigen“ → beide; bei ungesetzter Einstellung die Datei
  ändern → der Baum folgt.

- **Task 039 — Export und Restore, Probe an einem echten Hub** (nur der Nutzer; nach dem Release
  mit `hub export`, eingespielt über Ansible): neben dem laufenden Dienst `sudo -u kephalaion
  kephalaion hub export --output …` (Zeile mit `serve_stopped: false`, kein Schreiber hängt),
  das Archiv auf einem Wegwerf-Hub mit eigener config einspielen (`hub init --config …`, `hub
  restore`), `kephalaion status` dort mit Revision und neuer `hub_id`; ein Node gegen den
  Wegwerf-Hub leert seine Replica und gleicht neu ab. Der Umzug mit `--keep-hub-id` ist nur durch
  Tests belegt (`cmd/kephalaion/hubrestore_test.go`), an einem echten Hub nicht geprobt.
- **Task 042 — Abgleich auf Anforderung, Abnahme im Devcontainer** (nur der Nutzer; WSL und
  Dev-VM, nach dem Release mit dem Werkzeug `sync` und dem Neustart von `serve` auf dem Host):
  im Container `kephalaion status` (Node „läuft nicht hier“, `Antwort: ja` mit der neuen
  Version) und `kephalaion node sync <alias>` — Exit 0 mit `Hub <alias>: abgeglichen …,
  Revision … (über den Node …)` statt „Datenbankdatei fehlt“; ohne Alias bei genau einem Hub
  unter `tokens/` ebenso, bei mehreren Exit 2 mit den Aliasen. Das Werkzeug über einen
  MCP-Client: `sync` mit `hub` liefert `sync.revision` und `sync.last_success`, ohne
  `sync.last_error`; mit einem Alias, den der Node nicht kennt, `unknown_hub`. Nach der
  Umstellung in k-playbook: die Befund-Vorprüfung (`k_playbook_findings_check`) im Container
  mit `ready=true`. Bisher nur durch Tests belegt (`cmd/kephalaion/synccmd_test.go`,
  `mcpsync_test.go`, `bgsync_test.go`, `internal/node/mcpnode/sync_test.go`).
- **Task 038 — Sicherung des Hubs, Abnahme auf dem Rechner des Hubs** (nur der Nutzer; nach
  Etappe 3 und dem ersten Release mit `hub backup`, eingespielt über Ansible, nichts von Hand):
  `systemctl list-timers kephalaion-backup.timer` nennt den nächsten Lauf; `sudo systemctl start
  kephalaion-backup.service` schreibt neben dem laufenden Dienst eine Sicherung nach
  `/var/lib/kephalaion/backups/` (Datei `0600`, Verzeichnis `0700`, beides `kephalaion`), die
  Zeile steht im Journal; der neueste Stand lässt sich auf den eigenen Rechner holen. Das
  Wiederherstellen selbst ist nur durch Tests belegt, an einem echten Hub nicht geprobt: einmal
  mit einem Wegwerf-Hub oder in einem Wartungsfenster durchgehen (`installation.md`,
  „Wiederherstellen“) — samt `hub reset-id` und dem Blick, ob die Nodes der anderen Rechner
  ihre Replica leeren und neu abgleichen.
- **Task 038 — vor einem Lauf des Timers mit älterem Binary:** Die Units dürfen erst mit einem
  Release eingespielt werden, das `hub backup` kennt; mit einem älteren scheitert jeder Lauf mit
  „Unbekanntes Kommando: hub backup“ (kein Schaden, aber ein fehlgeschlagener Dienst im Journal).

- **Task 036 — `upgrade --auto`, Abnahme Teil B** (nach dem Folgerelease, also dem ersten Release
  nach dem mit Task 036; vorher beide Rechner von Hand auf genau das Release mit Task 036: die VM
  per Ansible mit fester `kephalaion_version`, die WSL mit `kephalaion upgrade --version <vN>`):
  auf der VM vor dem Folgerelease als User und als `sudo` `skipped`, `admin`; in der WSL vor dem
  Folgerelease der VM `skipped`, `hub_older` mit Alias `vm`, Binary unverändert; nach `make diff`
  und `make deploy ROLE=kephalaion` auf das Folgerelease in der WSL `upgraded`, `restarted: true`,
  `kephalaion status` grün; ein zweiter Lauf `current` (Task 036, „Abnahme“).

- **Task 037 — Standard-Account und Auskunft, Abnahme an den drei Orten** (nach dem Release;
  Binary auf der Dev-VM über die Ansible-Rolle `kephalaion` in `~/dev/vm`, nichts von Hand; ohne
  `KEPHALAION_CONFIG`):
  1. **WSL** (pro User): wo Einträge bestehen, `kephalaion node mcp remove`, danach `kephalaion
     node mcp add`; dann `kephalaion node client --json` (Node `http://127.0.0.1:7433/mcp`,
     richtiger Account je Hub, `choice`) und `kephalaion status`.
  2. **Dev-VM** (globale Installation): je User wie oben `remove`, dann `add`; `node client
     --json` und `status`.
  3. **Devcontainer** mit eingebundenem `~/.config/kephalaion`: `node client --json` liefert
     `127.0.0.1:7433` und den Account; `status` meldet bei Hub und Node „läuft nicht hier“ mit
     gültiger Probe und Anmeldung, Exit 0. Im Devcontainer auf der Dev-VM setzt `status` Task
     120 in OMNI voraus (`/etc/kephalaion` lesend eingebunden); ohne ihn wird dort nur `node
     client --json` abgenommen (erwartet: `config.source` `none`, Standardadresse).
  4. Zwei Token-Dateien an einem Hub ohne Standard: `node client` meldet „Wahl fehlt“ mit beiden
     Kandidaten; nach `kephalaion node account default <hub> <account>` gilt er in der CLI, in
     `node mcp add|status|headers` und in der Erweiterung für VS Code.
- **Task 037 — Release gemeldet:** Mindestversion v0.4.0 in `installation.md`, „Auskunft für
  Clients“, nachgetragen und der k-playbook-Sitzung gemeldet (2026-11-10).

- **Task 025 — Fehlversuche fälschungssicher, Abnahme mit VS Code und `rotate`** (Nacharbeit des
  Nutzers; braucht die Fenster und Token-Dateien des Nutzers. Auf der VM ist alles ausgerollt und
  ohne VS Code belegt: `~/dev/vm/ansible/roles/kephalaion/README.md`, „Stand 2026-10-09“,
  T1–T10). Die eigene Adresse muss auf der
  Allowlist stehen (`~/dev/vm/ansible/roles/fail2ban/files/fail2ban/allowlist`; Adresse von außen
  gegen die Liste prüfen) — gezählt wird an den Zeilen im Journal von Caddy, nicht an
  `fail2ban-client status`:
  1. **Mehrere Fenster, ein Dummy-Token:** lokal in der WSL `make vscode-install`, „Developer:
     Reload Window“ in allen Fenstern. In einem eigenen Token-Verzeichnis (`XDG_CONFIG_HOME` auf
     ein Temp-Verzeichnis mit `tokens/vm/probe.token`, Inhalt ein Dummy wie
     `keph_` + 43 Zeichen; den Extension Host damit starten, etwa `XDG_CONFIG_HOME=… code .` in
     zwei bis vier Fenstern) `kephalaion.nodeUrl` auf
     `https://kplaybook-89d61defe0.germanywestcentral.cloudapp.azure.com/kephalaion` und
     `kephalaion.hubs` auf `["vm"]`, dazu eine wiederhergestellte `keph://vm/test`-Einbindung in
     einem Fenster. Erwartet: über alle Fenster genau eine Anfrage beim Start (die Probe), die
     Statusleiste `$(warning) Keph vm` mit Tooltip „pausiert — Anmeldung ungültig (1 Fehlversuch),
     nächste Probe in 1 min …“, die Ordner als „nicht verfügbar“ (nicht gelöscht); nach 1 min die
     zweite Probe, danach keine bis 10 min; im Log „Kephalaion“ nur Wechsel des Stands. Auf der VM
     `ssh devvm-admin 'sudo journalctl -u caddy -o cat --since "-10min"' | grep -c
     '"keph_login":"invalid"'` → höchstens 4 in 10 min (erwartet 2), `fail2ban-client status
     kephalaion-mcp` ohne Sperre. Die Pausendatei
     `$XDG_STATE_HOME/kephalaion/vscode-pause.json` (sonst `~/.local/state/kephalaion/`) nennt
     das Paar ohne Token. Danach Einstellungen und Temp-Verzeichnis entfernen.
  2. **`rotate` mit entfernter `nodeUrl`:** mit dem echten Token `kamran-wsl` in der WSL
     `kephalaion.nodeUrl` auf die VM, ein zweiter Hub ist nicht nötig. `kephalaion node account
     rotate vm kamran-wsl` (rotiert am Hub der VM; die Replica des VM-Nodes ist bis zu 30 s alt).
     Erwartet: die Erweiterung erkennt das neue Token (Kennung der Token-Datei) und probt sofort —
     der Node der VM weist es gegen die alte Zeile ab, stößt den Abgleich an und nimmt es ab dem
     nächsten Abgleich (Sekunden, nicht 30 s) an; über alle Fenster höchstens 2–3 Zeilen
     `"keph_login":"invalid"` im Journal von Caddy, danach `ok`; eine Sitzung von Claude Code
     gleich danach ebenso höchstens 2–3; keine Sperre. Eine laufende MCP-Sitzung mit dem alten
     Token zählt je Werkzeugaufruf einen Fehlversuch (dokumentierte Grenze) — sie neu verbinden.
     Danach `kephalaion.nodeUrl` wieder leeren.
- **Task 030 — Abnahme der Statusleiste in der WSL** (Nacharbeit des Nutzers; die Erweiterung
  liest `~/.config/kephalaion/tokens/` des Nutzers — deshalb Aliase, die der WSL-Node nicht
  kennt, nicht `vm`). Lokal in der WSL `make vscode-install`, dann „Developer: Reload Window“.
  Ein Wegwerf-Hub und -Node mit zwei Einträgen `<a>` (`local`) und `<b>` (`http`) auf denselben
  Hub wie in Etappe 1:
  1. In einem Temp-Verzeichnis, jedes Kommando mit `--config <tmp>/config.yaml`: `hub init --db
     sqlite:///<tmp>/hub.db --listen 127.0.0.1:17434`, `hub collection add <c>`, `hub node add
     <na>` und `hub node add <nb>` (Token je in eine Datei, `umask 077`), `hub node grant <na>
     <c>` und `… <nb> <c>`, `hub account add <acc>` (Einrichtungstoken in eine Datei), `hub
     account grant <acc> <c> --write`; `node init --db sqlite:///<tmp>/node.db --listen
     127.0.0.1:17433`, `node hub add <a> --node <na> --transport local --token-stdin < <datei>`,
     `node hub add <b> --node <nb> --transport http --address http://127.0.0.1:17434/hub
     --token-stdin < <datei>`, `node collection add <a>:<c>` und `<b>:<c>`; dann `kephalaion
     serve --config <tmp>/config.yaml` in einem zweiten Terminal (gleicht beide Einträge beim
     Start ab, Log „Abgleich <a>: 1 Zeile, Revision 1“ und ebenso `<b>`).
  2. Token-Datei nur für `<a>`: das Einrichtungstoken nach
     `~/.config/kephalaion/tokens/<a>/<acc>.token` (`0600`; am Node gilt es vor dem Rotieren).
     In VS Code `kephalaion.nodeUrl` auf `http://127.0.0.1:17433` → Statusleiste `Keph <a>`
     neutral (Datenbanksymbol, nicht gelb); Tooltip bzw. „Kephalaion: Status anzeigen“ nennen
     `<a>` mit Anmeldung `ok` und `<b>` als „nicht genutzt — kein Token“ (`vm` steht dort nur
     unter „Token-Verzeichnisse ohne Hub am Node“, auch nicht gelb).
  3. Leere Token-Datei für `<b>`: `mkdir -p ~/.config/kephalaion/tokens/<b> && install -m 600
     /dev/null ~/.config/kephalaion/tokens/<b>/<acc>.token` → nach dem nächsten `whoami` (bis
     30 s) gelb, `Keph <a> <b>`, im Tooltip „Warnung: Token-Datei tokens/<b>/<acc>.token leer
     oder nicht lesbar“.
  4. Danach `kephalaion.nodeUrl` wieder entfernen, `serve` beenden, `tokens/<a>/` und
     `tokens/<b>/` und das Temp-Verzeichnis löschen; die Leiste zeigt wieder `Keph vm`.

  Im DevContainer der VM nur: `Keph vm` weiterhin neutral — mit dem ausgerollten Binary
  (`KEPHALAION_BIN=<pfad>` in `~/dev/vm/local.mk`, `make deploy ROLE=kephalaion`, dann
  `kephalaion vscode install` im Container) oder mit dem nächsten Release.

- **Task 029 — Abnahme der Admin-Ansicht auf der VM** (Nacharbeit des Nutzers: Er vergibt die
  Rolle `kephalaion.admin` im Portal von authproxy und nimmt sie danach wieder weg, und er
  stellt die Sitzungen bereit oder macht die Schritte im Browser selbst). Keine neue
  Schemafassung. Eingespielt am 2026-10-07 (dev c77af6f) — erst nachdem Caddy geprüft war:
  Die laufende Konfiguration entfernt `X-User*` und `X_User*` vor jedem `handle`, und
  `copy_headers` löscht `X-User-Roles` zusätzlich (`~/dev/vm/kephalaion/README.md`, „Stand
  2026-10-07“). authproxy schickt `X-User-Roles` (geprüft mit Probenutzer). Rollen auf der VM
  zu diesem Zeitpunkt: `kamran` und `gabriel` `authproxy.admin`, `sebastian` keine,
  `kephalaion.admin` niemand. Keine der Proben erzeugt eine 401:
  1. Ein Admin (Benutzer mit der Rolle, für kephalaion freigeschaltet, gültiger User am Hub)
     öffnet `https://<name>/kephalaion/` → „Alle Accounts“, oben die Zahl der User und
     Accounts, je User eine Gruppe (der eigene mit „(du)“), je Account Status und Collections;
     Klick auf einen anderen User → „Accounts von <user>“ mit Rechten und Scopes; „Alle
     Accounts“ → zurück zur Liste; die Adresse bleibt.
  2. Ein Nicht-Admin (für kephalaion freigeschaltet, gültiger User am Hub, **ganz ohne Rolle**,
     auch ohne `authproxy.admin` — derzeit nur `sebastian`) → „Deine Accounts“, nur die
     eigenen, kein „Alle Accounts“; in der Konsole keine 403.
  3. Mit der Sitzung dieses Nicht-Admins und **genau einem** mitgeschickten Header: `curl -s -b
     'authproxy=<sitzung>' -H 'X-User-Roles: kephalaion.admin'
     https://<name>/kephalaion/gui/api/users` → 403 `forbidden` (ebenso `…/gui/api/user?name=<anderer>`).
     Nur ohne jede Rolle beweist das, dass Caddy den Header entfernt (mit einer Rolle
     überschriebe `copy_headers` ihn ohnehin; authproxy schickt `X-User-Roles` nur bei
     mindestens einer Rolle). Im Journal `hub GET /gui/api/users 403 … viewer=<user>
     admin=nein`.
  4. Nach dem Wegnehmen der Rolle sieht der frühere Admin wieder nur die eigenen Accounts.
  5. `journalctl -u kephalaion` → `… /gui/api/users 200 … viewer=<admin> admin=ja`, nirgends ein
     Token; im Journal von Caddy keine 401 auf `/kephalaion/gui/…`.

  Lokal belegt am 2026-10-07 (Playwright gegen einen Wegwerf-Hub hinter einem Stellvertreter):
  alle Proben bestanden, ohne Korrektur.

  **Von der KI geprüft am 2026-10-07** (Probenutzer `probe029a` mit `kephalaion.admin` und
  `probe029n` ohne Rolle, danach gelöscht): Admin → Liste 200, fremder User 200, ungültiger
  `name` 400; Nicht-Admin → eigene Ansicht, Liste 403, mit je genau einem selbst gesetzten
  `X-User-Roles` (auch `x-user-roles`, `X_User_Roles`) 403, auch aus der WSL von außen;
  ohne Sitzung 302, über den Hub-Block 404; keine 401, kein Header im Log von Caddy. Damit sind
  3 und 5 sinngemäß belegt; **offen sind 1, 2 und 4** mit echten Benutzern und Sitzungen.

- **Task 028 — Abnahme mit echtem Einrichtungstoken auf der VM** (Nacharbeit des Nutzers; ein
  Agent legt keinen Account an — die Ausgabe von `hub account add` brächte das Token in seinen
  Kontext). Eingespielt am 2026-10-06 (dev 15f372c, Caddy mit `/kephalaion/account/rotate` und
  `/kephalaion/account/check`, Filter der Jail `kephalaion-mcp` für beide; Proben mit
  Dummy-Token bestanden: kein Header im Log von Caddy, Fehlversuch mit `via` im Journal,
  `Ignore … by command`, `fail2ban-regex` trifft; `~/dev/vm/kephalaion/README.md`, „Stand
  2026-10-06“). Keine neue Schemafassung. Schritte:
  1. Test-Account anlegen: `sudo -u kephalaion kephalaion hub account add <name> --user <user>`,
     `… hub account grant <name> omni --write` (das Einrichtungstoken tippt der Nutzer selbst).
  2. Auf der VM als normaler Linux-User: `kephalaion node account setup vm <name>
     <einrichtungstoken>` ohne `--node` (Node aus der globalen config) → `Token rotiert`, Datei
     unter `~/.config/kephalaion/tokens/vm/<name>.token` (`0600`), Eintrag bei den
     Assistenten; danach `kephalaion node account list` → `gültig`.
  3. Vom Mac im Modus `hub` mit einem Binary ab Task 028: `kephalaion node account setup vm
     <name2> <einrichtungstoken> --node https://<name>/kephalaion`, dann `node account list
     --node https://<name>/kephalaion` → `gültig`; eine neue Sitzung eines Assistenten sieht
     den Node.
  4. Im Journal von `kephalaion.service` und `caddy.service` kein Token (`grep -c -F -f
     <token-datei>` → 0); danach die Test-Accounts entfernen (`hub account rm`).

- **Task 021 — Abnahme des Verzeichnis-Scopes auf der VM** (Nacharbeit des Nutzers; die KI
  tauscht Binary, Dienst und `node.db` der VM nicht). Keine neue Schemafassung; zuerst der Hub
  (VM), dann die WSL (`make dev-install`). Schritte in `~/dev/vm/kephalaion/README.md`,
  „Abnahme von Task 021“: `grant kamran-wsl test --write --vendor test-docs --dir test-docs`,
  `node sync vm`, `node dir push vm:test test-docs ./docs`, `push` an die Wurzel abgelehnt.
  Lokal belegt im vorübergehenden Aufbau.
- **Task 026 — Abnahme der Weboberfläche auf der VM** (eingespielt am 2026-10-05 16:14, dev
  1689ed9 mit Task 027; Punkte 2–4 abgenommen, Punkt 1 offen für den Nutzer). Keine neue
  Schemafassung: Binary ersetzen und Dienst neu starten genügt. Caddy steht schon wie die Vorlage in `installation.md` (`request_header
  -X-User` u. a. für die ganze Site seit 2026-10-05, `copy_headers X-User X-User-Email` im
  `route` von `handle /kephalaion/*`). Keine der Proben erzeugt eine 401:
  1. Im Browser mit Sitzung als `kamran` `https://<name>/kephalaion/` → „angemeldet als
     kamran“, „Deine Accounts“ mit `kamran-vm` und `kamran-wsl`, ihren Collections und Rechten;
     ebenso als `gabriel` mit `gabriel-vm`.
  2. `curl -si https://<name>/kephalaion/gui/api/user` ohne Sitzung → 302 des Auth-Proxys
     (keine 401), auch mit `-H 'X-User: kamran'`; `curl -si -H 'X-User: kamran'
     https://<name>/kephalaion/hub/gui/api/user` → 404 in Vertragsform.
  3. Auf der VM: `curl -s -H 'X-User: kamran' http://localhost:7434/gui/api/user` → 200 mit den
     Accounts (die dokumentierte Grenze lokaler Prozesse), ohne `X-User` → 403
     `unauthenticated`; `curl -s -X POST http://localhost:7434/gui/api/whoami` → 404.
  4. `journalctl -u kephalaion` → `hub GET /gui/api/user 200 … via=<adresse> viewer=kamran
     user=kamran`, nirgends ein Token; im Journal von Caddy keine 401 auf `/kephalaion/gui/…`.
  5. `sebastian` hat keinen Benutzer im authproxy und sieht die Seite nicht — Sache der VM,
     nicht des Binarys.

  Lokal belegt (Playwright gegen einen Wegwerf-Hub hinter einem Stellvertreter für Caddy mit
  authproxy) am 2026-10-05: alle Proben bestanden, ohne Korrektur.

  **Abgenommen am 2026-10-05 (KI):** 2, 3 und 4 wie beschrieben, dazu `X-User` doppelt bzw.
  `admin` → 403 `unauthenticated` bzw. `invalid_user`, fremder und leerer `name` → 403
  `forbidden`, `POST` → 405; keine 401 am Hub und bei Caddy, fail2ban ohne Sperre. Die Seite im
  Browser (Playwright) über Caddy und authproxy mit dem Probenutzer `probe026` (nur Dienst
  `kephalaion`, danach gelöscht): „angemeldet als probe026“, „Deine Accounts“, „noch keinen
  Account“, Konsole leer; fremder `name` per `fetch` → 403, nur der Eintrag des Browsers; CSP
  und `no-referrer` an der Seite; 375 px ohne waagrechtes Scrollen, dunkles Schema; ohne Cookie
  `opaqueredirect` (302 des authproxy), Neuladen führt zur Anmeldung. **Offen: Punkt 1** — die
  eigenen Accounts sieht nur, wer mit eigener Sitzung anmeldet.
- **Task 020 — Abnahme der Weboberfläche auf der VM: abgelöst durch Task 026.** Ausgeführt
  waren G1 und G6; die Schritte mit Account-Token (G2–G5,
  G7 in `~/dev/vm/kephalaion/README.md`, „Abnahme der Weboberflaeche“) gelten nicht mehr — die
  Seite fragt kein Token mehr ab.
- **Task 018 und 019, Etappe 4 — Abnahme auf der VM: abgenommen 2026-09-30.** Binary dev
  fa5d6a6 auf VM (global, `node.db` neu in Schema 5, Import) und WSL (pro User, frisch);
  Caddyfile mit `handle /kephalaion/hub/*` (ohne `forward_auth`, `uri strip_prefix
  /kephalaion`) und `handle /kephalaion/*` (mit); Node `wsl-kleist`, Account `kamran-wsl`;
  aus der WSL `check`, `sync` (Revision 3 → 4 nach `rotate`), `create` über MCP
  (`wsl-hallo.md`, Revision 6); Hub-Journal `POST /hub/v1/{whoami,sync,rotate,create} 200 …
  via=<WSL-IP> node=wsl-kleist [account=kamran-wsl]`, Caddy-Log 200 auf `/kephalaion/hub/v1/…`;
  von außen `…/kephalaion/hub/` → 200 Hub-Text, `…/hub/nix` → 404 `invalid`, `GET
  …/hub/v1/whoami` → 405 `invalid`; auf der VM `/` → Begrüßung mit Version, `POST /v1/whoami` →
  Hinweis auf `/hub`, `vmhttp` mit `/hub` erreichbar. Bestätigt: „Proxy setzt Host, Hub
  unverändert“, „`strip_prefix /kephalaion` reicht `/hub/v1/…` durch“, `via` trägt die WSL-IP
  (kein LB/NAT vor `9.141.8.157`).
  **Bewusst nicht geprobt** (fail2ban, 10× 401 in 10 min): das 401 in Vertragsform von außen und
  `node hub check` mit alter Adresse `…/kephalaion` — beides ist im Repo getestet
  (`TestNodeHubCheckHTTPS`, `TestAccountRotateOldAddress`). Ablauf als Skripte:
  `~/dev/vm/kephalaion/deploy-vm.sh`, `bind-wsl.sh`; Hinweis des Nutzers: für eine Installation
  ohne entfernte Hubs reicht beim Schemawechsel `node init` + `node hub add … --create` statt
  Export/Import.
- **Task 008:** Abgleich im Hintergrund mit einem echten Client über längere Zeit; der
  Race-Detector lief über `cmd/kephalaion` und `internal/node/...` sauber. (Der Weg, `node.db`
  nach einem Sprung der Schemafassung neu anzulegen — Review-Punkt 9, `init` bricht bei
  eingetragener Rolle ab —, steht seit Task 018 im README, „Einrichten“, und in
  `installation.md`, „Neue Schemafassung“; geschlossen.)

- **Erster Security-PR von Dependabot** gegen `main`: lokal nach `dev` holen und prüfen, ob
  GitHub ihn nach dem Release als gemergt markiert — auch wenn Dependabot den Branch rebased
  (Task 010, Review-Punkt 5, vertagt).
- **macOS:** `install.sh` und der LaunchAgent (`plutil -lint`) liefen in CI (Task 011, Job
  derzeit abgeschaltet);
  `service install` mit `launchctl` und `upgrade` nie echt auf einem Mac getestet (Task 001,
  Intent-Alignment; Task 011).
- **Task 011, global mit systemd als PID 1:** Im Container lief `serve` von Hand; die
  System-Unit ist nur mit `systemd-analyze verify` geprüft, `enable --now`, der Handler und
  `service status`/`status` gegen eine laufende System-Unit nur mit ersetztem `systemctl`.
- **Task 011, Neustart nach echtem `upgrade`:** nur über Tests mit ersetzter Schnittstelle;
  echt geprüft ist der Neustart über `make dev-install` (kein Release mit den neuen
  Kommandos).
- **`upgrade`-Abbruch:** nur per httptest belegt, nicht durch einen echten Abbruch.
- **PostgreSQL:** Tauglichkeit der Hub-Abfragen nur per Check auf verbotene Konstrukte;
  Eindeutigkeit bei gleichzeitigen Schreibern liefert dort rohe Treiberfehler (Task 003).
- **Großer Import:** eine Revision = eine unbegrenzte Seite; Verhalten über HTTP prüfen. Ebenso
  `delete` und `rename` eines großen Verzeichnisses: eine Revision, die Antwort trägt jede Zeile
  (`vertrag.md`, „Bekannte Grenzen“; Task 014).
- **Task 014, im echten VS Code:** die Handgriffe aus `docs/vscode.md`, „Im echten VS Code noch
  zu prüfen“ — speichern, neue Datei und Ordner, Drag & Drop (auch mit Binärdatei), umbenennen,
  verschieben mit „Ersetzen“ und in eine andere Collection, löschen, „Datei ist neuer“,
  fremdes Dokument; dabei klären, wie der `FileService` den Provider ruft (`vscode.md`, „Im
  echten VS Code noch zu prüfen“, Punkt 13).
- **Task 014, PostgreSQL:** `rename` eines Verzeichnisses kommt zeilenweise ohne Zwischennamen
  aus — nur mit SQLite geprüft, für PostgreSQL nur aus der Überlegung (unbestätigt): Alle neuen
  Namen liegen unter dem neuen, alle alten unter dem alten Präfix, und ineinanderliegende
  Präfixe lehnen `ident.CheckRename` und `renameTargetFree` vorher ab.
- **Task 035 — Erweiterung bei globaler Installation, im echten VS Code** (nur der Nutzer): über
  Remote-SSH auf der Dev-VM ohne `kephalaion.nodeUrl` (die Umgehung steht weder in den
  Remote-Einstellungen der VM noch in den User-Einstellungen unter Windows) prüfen, dass die
  Erweiterung die globale config findet und die Statusleiste stimmt. `status` und die
  Installation der 0.3.2 auf der VM sind schon belegt.
- **Ranking mit FTS5:** Korrektur aus k-playbook Task 056 (Zeiger vor Zielen) neu nachweisen —
  die Suche steht seit Task 033. Die Gewichte in `bm25()` sind in Task 046 an echter Doku
  gemessen und nachgestellt (`replica.DefaultSearchParams`).

## Zu besprechen

- **Fehlversuche nach `rotate` und durch die Rate der Erweiterung** (Task 023):
  **erledigt** — entschieden am 2026-10-02, gebaut in Task 025: Der Node
  stößt bei einem abgewiesenen Paar zu einem bekannten Account den Abgleich an (gedrosselt, keine
  Gnadenfrist), die Erweiterung pausiert ungültige Paare mit Schranke und Budget über alle
  Fenster (höchstens 4 Fehlversuche in 10 min), und die Jail zählt im Log von Caddy mit der
  echten Adresse (`konzept.md`, „Kommunikation“; `vscode.md`, „Fehlversuche“). Die Rate der
  Erweiterung bei gültigem Paar ist unverändert.
- **Abfragen der Erweiterung für VS Code:** Jedes Fenster fragt `changes` alle 3 s und `whoami`
  alle 30 s, auch ohne eingebundene Collection — mit vier Fenstern unter WSL rund 80 `POST /mcp`
  je Minute im Log des Nodes (gemessen am 2026-10-01).
  So lassen oder nur mit eingebundener Collection bzw. im Fokus fragen (`vscode.md`, „Offen“)?
  Fehlversuche begrenzt seit Task 025 die Pause, die Rate bleibt.
- **Admins in der Weboberfläche** (Task 026): **erledigt** — entschieden am 2026-10-05 (Header
  `X-User-Roles` von authproxy, Rolle `kephalaion.admin`), gebaut in Task 029 (`konzept.md`,
  „Die Weboberfläche am Hub“).
- **Verwaltung in der Weboberfläche** (Accounts, Rechte, Nodes): vorerst die Kommandozeile;
  eine eigene Task, wenn sie kommen soll — samt der Frage, wer dort verwalten darf (etwa der
  Admin der Weboberfläche aus Task 029; `konzept.md`, „Offene Punkte“, GUI).
- **Anmeldung eines Accounts und Antwortzeit:** Der Hash wird immer in konstanter Zeit
  verglichen, aber ein bekannter Account kostet eine Abfrage mehr als ein unbekannter
  (`store.CheckAccount` liest die Rechte mit). Nicht gemessen; ob das zu ändern ist, zusammen
  mit der Begrenzung von Fehlversuchen entscheiden.
- **Tägliche Frage nach einem Update abschaltbar?** (ohne Netz, Datenschutz; `konzept.md`,
  „Offene Punkte“, Node als Dienst). Richtung (2026-09-26): einstellbar oder zwischengespeichert,
  siehe „Zu tun“, Update-Hinweis.
- **Name:** TMview-Recherche (griechische nationale Marken, wegen Kefalaio). Marke erst bei Entscheidung zur Vermarktung (siehe Konzept, „Der Name“).
- **Release-Signatur** statt nur `SHA256SUMS` (cosign/minisign/Attestations) — wann?
- **Obergrenze je Schreibvorgang** oder Datenstrom für große `sync`-Seiten über HTTP.
- **Verwaltung über MCP:** eigenes Recht (`admin` je Hub?), wer am Node verwalten darf, ob
  Werkzeuge nur mit Recht erscheinen, Token-Ausgabe ohne KI-Kontext.
- **k-playbook ↔ Kephalaion:** welche k-playbook-Werkzeuge (Eingang, Warteschlange, Todos,
  Tasks, `publish`, Status) Kephalaion trägt; welche die KI nicht sehen soll; in welcher
  Collection die Tasks eines Projekts liegen; wie Werkzeuge zuschaltbar werden.
- **Token-Dateien:** Ort `~/.config/kephalaion/tokens/<hub>/<account>.token` ist bisher nur
  Konvention; ob `node account rotate|check` ihn ohne `--token-file` selbst nimmt
  (`konzept.md`, „Orte nach XDG“).
- **Token-Rotation mit Frist** für Menschen/KIs; wie ein neues Token zu k-playbook gelangt.
- **Persönliche Verzeichnisse** (`personal`, `numbered` als Eigenschaften eines Verzeichnisses)
  — vorgemerkt; ob es sie braucht, wer sie setzt, Übergabe an einen anderen User
  (`konzept.md`, „Persönliche Verzeichnisse“).
- **Collection „nur nach Bestätigung“** schreiben — ja/nein?
- **Was eine Collection im Betrieb ist** (Team, Produkt, Thema).
- **Ausgangskorb** bei nicht erreichbarem Hub — derzeit nein.
- **`append`:** gemeinsamer Vertrag mit k-playbook Task 078.
- **Semantische Suche (Stufe 5):** Einbettung der Frage lokal oder BM25 zuerst.
- **Zurückgestellt, bei Bedarf:** Schnipsel und Einordnen durch den Hub, KI im Hub (Kosten,
  Anbieterbindung, Protokoll, Warteschlange), Dopplungen, History (`document_versions`),
  stdio-Bridge, `write` als Namenspräfixe.
