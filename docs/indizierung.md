---
title: Kephalaion — Indizierung von docs/
description: Entwurf vom 2026-10-16, entschieden bis 2026-11-10 und gebaut in Task 033 — Kephalaion indiziert das Verzeichnis docs/ einer Collection für den Zugriff der KI über MCP, Volltext mit FTS5 im Node und Navigation über eine index.md je Verzeichnis nach Google OKF v0.2, dazu eine erzeugte README.md als Anleitung, Mahnungen und Schreibschutz; was entschieden ist, was OKF festlegt und offen lässt, was zurückgestellt ist.
---

# Indizierung von `docs/`

**Stand: gebaut in Task 033, Etappen 1–7 am 2026-11-10, veröffentlicht in v0.4.0 und an
k-playbook gemeldet** (2026-10-16,
`keph:/user/kamran/tasks/done/033-docs-index-und-suche.md`), nachgezogen am 2026-11-09 nach der
Übergabe aus k-playbook (siehe „Entschieden am 2026-11-09“) und am 2026-11-10 bei der Prüfung des
Tasks (siehe „Entschieden am 2026-11-10“); die Suche gemessen und verbessert am 2026-12-05 in
Task 046 (siehe „Entschieden am 2026-12-05“); der Index nach dem Abgleich zusammengelegt seit
Task 051 am 2026-12-07 (siehe „Zusammenlegen nach dem Abgleich“); die Felder des Dokuments aus der
Dokumentzeile und ein weiterer Abschnitt im Treffer seit Task 053 am 2026-12-08 (siehe
„Entschieden am 2026-12-08“). Was das Konzept betrifft, steht mit seinem Datum in
[`konzept.md`](konzept.md) („Indizierung“), der Vorgang `rebuild_docs` und der Code
`generated_file` in [`vertrag.md`](vertrag.md). Begriffe nach [`begriffe.md`](begriffe.md).

## Das Wichtigste

- **Maßstab ist der Zugriff der KI über MCP.** Alles hier dient dazu, dass eine KI über die
  Werkzeuge des Nodes schnell findet, was in `docs/` liegt.
- **Kephalaion indiziert, nicht k-playbook.** Gegenstand ist das Verzeichnis `docs/` einer
  Collection, der zentrale Ort für Doku. Was außerhalb liegt, indiziert Kephalaion nicht.
- **Zwei Arten Index:** Volltext (FTS5 im Node, Stufe 1 — entschieden) und Navigation
  (`index.md` je Verzeichnis).
- **An Google OKF v0.2 halten, wo es sinnvoll ist.** Was wir übernehmen und wo wir abweichen,
  ist zu besprechen.
- **`index.md` je Verzeichnis ist der Index**, erzeugt vom System (Urheber `system`), schreibgeschützt,
  bei jedem Neubau einfach überschrieben.
- **`docs/README.md` ist die Anleitung**, ebenfalls erzeugt und schreibgeschützt: wie `docs/`
  funktioniert, welche Indizes es gibt, dass `index.md` der Index ist und dass hier nichts von
  Hand geschrieben wird.
- **Erzeugte Dateien schreibt niemand außer dem System**, auch der Admin nicht: `docs/README.md`
  und jede `index.md` unter `docs/`. Eine Ablehnung trägt den Code `generated_file`. Unter `docs/`
  sind `index.md` und `README.md` nie ein Verzeichnis (siehe „Schreibschutz“).
- **In jedem Unterverzeichnis eine beschreibbare `README.md`** mit der Beschreibung des
  Verzeichnisses; k-playbook schreibt sie aus Vorlagen. Fehlt sie, legt das System eine
  **Mahnung** an, die das Fehlen anmahnt; jeder mit `write` ersetzt sie mit `write`.
- **Inhalte in `docs/` sind englisch**, gesucht wird mit `porter`. Übersetzen ist Sache von
  k-playbook, nicht von Kephalaion.
- **Ein Kopf für alle Dokumente** (`title`, `description`, `generated`, `hints`, `questions`,
  `sources`, `verified`); `questions` zählen in der Suche hoch. `type`, `tags`, `status` entfallen.
- **Eine feste Struktur unter `docs/`** legt Kephalaion fest und legt fehlende Verzeichnisse
  selbst an: vorerst `docs/manual/` und `docs/generated/`, aus einer Liste im Binary.
- **Finden über `search`**, Treffer je Abschnitt mit Name, Anker, Titel, Beschreibung und Auszug,
  seit 2026-12-08 wahlweise mit einem weiteren Abschnitt desselben Dokuments (`also`) —
  das ist das zentrale Ergebnis, siehe „Suche über MCP“.
- **Ein Befehl stößt den Neubau an:** `rebuild_docs`, als MCP-Werkzeug für jeden Account mit
  Lesezugriff, als CLI am Hub für den Admin (`kephalaion hub collection rebuild-docs`); nur wo
  `docs/` schon existiert. Der automatische Neubau bei jeder Änderung ist zurückgestellt.
- **`/k-docs-index` entfällt** in k-playbook samt Stichwort-Index A–Z und „Frage → Datei“.

## Entschieden am 2026-10-16

- **Zugriff der KI über MCP ist das Kriterium** für Aufbau und Inhalt beider Dateien.
- **`docs/` ist der zentrale Ort.** Wie k-playbook Doku außerhalb von `docs/` findet oder
  einbezieht, ist eine Frage von k-playbook und gehört nicht hierher.
- **`index.md`:** je Verzeichnis unter `docs/`, vom System erzeugt, schreibgeschützt, beim
  Neubau überschrieben — eine von Hand geschriebene gibt es nicht.
- **`docs/README.md`:** auf oberster Ebene von `docs/`, vom System erzeugt, schreibgeschützt;
  Anleitung, kein Index. Inhalt: wie `docs/` funktioniert, welche Indizes es gibt (Volltext
  über `search`, Navigation über `index.md`), dass `index.md` der Index ist und dass in den
  erzeugten Dateien nichts von Hand geschrieben wird. Kephalaion schreibt sie selbst aus einer
  Vorlage im Binary — für alle Installationen gleich.
- **Sprache: Englisch als Standard**, nicht fest. Was „Sprache“ alles umfasst (erzeugte Texte,
  Zerlegung für die Suche) und wo sie abweichend eingestellt wird, ist offen. *Am 2026-11-09
  entschieden: Englisch, ohne Einstellung — siehe unten.*
- **Neubau per Befehl**, CLI und MCP, vorerst für jeden Account. Wann das System von selbst neu
  baut, ist zurückgestellt; bis dahin genügt der Befehl. Er nimmt die Collection als Argument
  und gilt **nur für `docs/`** — ein Neubau von `docs/`; andere Neubauten kommen später als
  eigene. *Am 2026-11-10 präzisiert: MCP für jeden Account mit Lesezugriff,
  CLI nur am Hub für den Admin, nur wo `docs/` existiert — siehe unten.*
- **`search` kommt mit**, nicht in einem eigenen Schritt danach. Aufbau der `index.md` und Namen
  der Felder von `search` werden vorher festgelegt.
- **`/k-docs-index` fällt weg.** k-playbook schreibt keinen Index mehr in die Collection.
- **Schreibschutz der erzeugten Dateien** (`docs/README.md`, jede `index.md` unter `docs/`):
  vorerst einfach, später schöner. Niemand schreibt sie außer dem System — kein Account über
  einen Node und auch nicht der Admin. Siehe „Schreibschutz — was es schon gibt“.
- **`README.md` nur oben fest.** Allein `docs/README.md` ist erzeugt und gesperrt. In jedem
  Verzeichnis darunter ist `README.md` beschreibbar und trägt die Beschreibung des Verzeichnisses
  — im Frontmatter (`description`), woraus sie heute schon `list` liefert (Task 015) und künftig
  der Eintrag in der übergeordneten `index.md`.
- **Fehlt eine `README.md`** in einem Verzeichnis unter `docs/`, legt das System eine an, die das
  Fehlen anmahnt.
- **Feste Verzeichnisse:** Kephalaion legt eine Struktur unter `docs/` fest und fehlende
  Verzeichnisse selbst an — Kephalaion ergänzt dort später einiges. Vorerst nur `manual/` und
  `generated/`, nur diese erste Ebene; was darunter liegt, überlässt Kephalaion den Nutzern wie
  k-playbook. Siehe „Struktur unter `docs/`“.
- **Drei Fragen, drei Wege:** Übersicht über `index.md`, Finden über `search` mit einem
  maschinellen, schnellen Index, Neues über `changes` — siehe „Suche über MCP“.
- **Schreibweise wie OKF:** `index.md` klein.

## Entschieden am 2026-11-09

Übergabe aus k-playbook (Sitzung k-playbook-6f; dort Workbench `vm:k-playbook-dev` →
`user/kamran/workbench/004-docs-struktur.md`, Entscheidungen 26, 30, 33–35) und Gespräch mit dem
Nutzer am selben Tag.

- **Sprache.** Inhalte in `docs/` einer Collection sind englisch. Das stellt k-playbook sicher
  (Erzeuger und Handdoku englisch; der Spiegel bleibt eine reine Kopie, übersetzt werden die
  Quellen selbst, entschieden dort am 2026-11-10); Kephalaion übersetzt nicht. Die Suche
  bleibt bei `porter unicode61`, ohne Sprache je Collection und ohne eigenen Stemmer. Die
  Beschreibung von `search` sagt, dass auf Englisch angefragt wird. Kephalaion geht davon aus,
  dass `docs/` englisch ist; was es nicht ist, wird schlechter gefunden. Die Doku dieses Repos
  wird später übersetzt (Nutzer, 2026-11-10); das Spiegeln ist bei k-playbook zurückgestellt.
- **Ein Kopf für alle Dokumente unter `docs/`:** `title` (Pflicht), `description` (Pflicht, ein
  Satz), `generated: {by, at, stats?}` (nur erzeugte), `hints`, `questions`,
  `sources: [{resource, item?, version?}]`, `verified`; unter `docs/generated/sources/` zusätzlich
  `mirror`.
  `type`, `tags` und `status` entfallen, damit auch der Filter `type`/`tags` in `search`.
- **Suchfelder und Gewichte:** Titel, Überschriften und `questions` hoch; `description` und
  `hints` mittel; der Text normal. `questions` sind Fragen, die genau dieses Dokument beantwortet;
  eine Fragen-Tabelle im Briefing von k-playbook gibt es nicht, die Suche ist der einzige Weg, auf
  dem sie wirken. `mirror`, `generated.stats`, `sources` und `verified` sind keine Suchfelder.
- **`index.md` ist kein Suchtreffer** (bestätigt).
- **Spiegel:** Quellen außerhalb von `docs/` spiegelt k-playbook nach
  `docs/generated/sources/<mirror>/`. Für Kephalaion ist das gewöhnliches `docs/`, indiziert wie
  alles andere, samt `index.md` je Verzeichnis; nichts Eigenes für externe Quellen.
- **`README.md` unterhalb von `docs/`** schreibt k-playbook aus Vorlagen, mit `title` und
  `description`, ohne `generated`. `docs/README.md` ganz oben bleibt Kephalaions. Die Mahnung
  braucht es nur dort, wo niemand schreibt.
- **`changes` bekommt `frontmatter`** (Nutzer, 2026-11-10), wie `list` und `read`: Die KI sieht
  bei „Was ist neu?“ gleich Titel, Beschreibung und Fragen der geänderten Dokumente.
- **FTS5 ist im Treiber:** `modernc.org/sqlite` mit SQLite 3.53.4; `porter unicode61`,
  `unicode61` und `trigram` getestet.

## Entschieden am 2026-11-10

Bei der Prüfung von Task 033 (`/k-task-refine`) mit dem Nutzer; im Task Entscheidungen 16–22.

- **`read` mit Abschnitt (16):** `read` bekommt `section` (Anker) in Task 033, aus derselben
  Zerlegung wie die Suche. Ein Anker, den es nicht gibt: Fehler `section_not_found` — ein Fehler
  der Anfrage, als Code neben der Meldung, kein interner Fehler.
- **Verzeichnisvorgänge (17):** `delete` mit `recursive` nimmt erzeugte Dateien mit; die Sperre
  gilt für Einzelvorgänge. Für jedes `rename` eines Verzeichnisses gilt dieselbe Regel: Erzeugte
  Dateien und Mahnungen darunter wandern nie unter einen neuen Namen mit — der Hub entfernt sie
  im selben Vorgang, ob das Verzeichnis aus `docs/` hinaus oder innerhalb von `docs/` umzieht
  (`docs/a/` → `docs/b/`), und der nächste Neubau stellt her, was unter `docs/` fehlt; bis dahin
  hat das verschobene Verzeichnis keine `index.md`. Grund: `rename` setzt `updated_by` auf den
  User, eine mitgenommene Mahnung wäre nicht mehr zu erkennen. Abgelehnt, mit klarer Meldung,
  wird nur ein `rename` von außerhalb nach `docs/` hinein, das eine `index.md` mitbringt oder eine
  `README.md`, die dabei zu `docs/README.md` würde.
- **Mahnung (18):** eine `README.md` unterhalb von `docs/` (nicht `docs/README.md`), die zuletzt
  `system` geschrieben hat. Jeder mit `write` darf sie ersetzen. Erkannt wird sie an Name und
  Urheber `system`, nicht am Frontmatter; das Frontmatter `generated` trägt sie trotzdem, für
  Leser. „Erzeugte Dateien“ im gesperrten Sinn sind nur `docs/README.md` und jede `index.md`
  unter `docs/`; die Mahnung wird eigens benannt.
- **Neubau (19)** nur, wo `docs/` auf oberster Ebene schon existiert; sonst „nichts zu tun“.
  Anstoßen darf ihn jeder Account mit Lesezugriff.
- **Namen (20):** Vorgang und MCP-Werkzeug `rebuild_docs`; CLI nur am Hub, für den Admin:
  `kephalaion hub collection rebuild-docs <collection>` (neben `hub collection fetch`). Accounts
  stoßen ihn über MCP an, wie `fetch_release`.
- **Felder von `search` (21)** — *abgelöst am 2026-12-05 (Task 046): dazu `queries`,
  `max_tokens`, `text`, `truncated`; ein Abschnitt je Dokument statt drei.* Eingabe `query`,
  `collection`, `path`, `limit` (Standard 10, höchstens 50); Antwort je Collection eine Liste
  `hits` mit `rank`, `name`, `title`, `description`, `section` (`heading`, `headings` als Pfad,
  `anchor`), `excerpt`; ohne Treffer ein Hinweis auf `docs/index.md`. Von einem Dokument
  erscheinen in einer Antwort höchstens drei Abschnitte; die Felder des Dokuments (Titel,
  `description`, `questions`, `hints`) stehen an jedem Abschnitt.
- **Anfrage aus einer Frage (22)** — *abgelöst am 2026-12-05 (Task 046): Teilanfragen mit
  Fusion.* Der Node verbindet die Wörter mit `OR`, `bm25()` ordnet.

## Entschieden am 2026-12-05

In Task 046 (`keph:/user/kamran/tasks/done/046-lokale-suche-verbessern.md`), jede Änderung gemessen
mit `make searcheval` (siehe „Suche messen“), die Werte auf dem Dev-Split gewählt. Löst die
Entscheidungen 21 und 22 vom 2026-11-10 ab.

- **Anfrage:** Aus jeder Formulierung werden Begriffe — Wörter, Bezeichner (`APP_KEY`,
  `fooBar`, `index.md`, `v2`) und Text in Anführungszeichen als Phrase. Füllwörter (eine kurze
  feste Liste, deutsch und englisch) fallen weg, außer die Formulierung besteht nur aus ihnen;
  höchstens 32 Wörter. Daraus drei Teilanfragen an FTS5: alle Begriffe zugleich (`AND`),
  irgendeiner (`OR`, dazu die Teilwörter der Bezeichner) und nur die Bezeichner. Ein Bezeichner
  sucht auch seine Formen: zusammengeschrieben und in Teilwörtern nach camelCase.
- **Gewichtung:** in `bm25()` je Spalte; der Abschnitt zählt mit seiner eigenen Überschrift,
  den Überschriften darüber und seinem Text, die Felder des Dokuments (Titel, `questions`,
  `description`, `hints`) mit einem eigenen Faktor, damit sie nicht jeden Abschnitt eines
  Dokuments gleich heben. Die Werte stehen in `replica.DefaultSearchParams` und im Messbericht
  (`keph:/results/2026-12-05-lokale-suche/`).
- **Fusion:** Die Listen der Teilanfragen und der Formulierungen führt gewichtete Reciprocal
  Rank Fusion zusammen (Paket `internal/fusion`, neutral). Eine Liste aus der semantischen Suche
  kommt später ohne Umbau dazu.
- **Mehrere Formulierungen:** `search` nimmt `queries` (höchstens 5) neben `query`; `query`
  steht dann vorn. Die erste Formulierung zählt am meisten. Die Beschreibung bittet um eine
  kurze englische zuerst, Bezeichner und Fehlertexte wörtlich als eigene.
- **Ein Abschnitt je Dokument:** Die Liste zeigt mehr verschiedene Dokumente; die
  Nachbarabschnitte liest die KI mit `read`.
- **Text der besten Treffer:** Die besten drei Treffer über alle Collections tragen `text`, den
  Abschnitt wie `read` mit `section` ihn liefert, zusammen höchstens `max_tokens` (Standard
  2000, höchstens 8000, gezählt grob als Bytes/4). Was nicht passt, endet an einer Zeilengrenze
  mit `truncated`. Die übrigen Treffer tragen nur `excerpt`.
- **Index:** Spalten `heading` (die eigene Überschrift) und `idents` (die Formen der Bezeichner
  aus Überschrift und Text) neu; `headings` hält nur noch die Überschriften darüber.
  `sections.Version` 2; der Neubau des Index schließt mit FTS5 `optimize`.
- **Kein Feld `keywords` (Task 047,
  `keph:/user/kamran/tasks/done/047-suchfeld-keywords.md`):** Schlagwörter im Kopf (deutsche
  Suchwörter und Synonyme, aus dem Dokument allein erzeugt) als eigene, niedrig gewichtete
  Spalte des Index wurden gebaut und am Goldset gemessen. Deutsche Fragen im Wortlaut fanden
  damit nicht messbar öfter den richtigen Abschnitt — bei keinem Gewicht, auch nicht mit
  einfachen Wortvarianten —, weil die Schlagwörter ein Feld des Dokuments sind und den Abschnitt
  nicht wählen; Bezeichner-Fragen wurden leicht schlechter. Das Feld wird nicht indiziert, der
  Code ist zurückgenommen. Zahlen im Messbericht (`keph:/results/2026-12-05-suchfeld-keywords.md`).

## Entschieden am 2026-12-08

In Task 053 (`keph:/user/kamran/tasks/done/053-doku-suche-verlust.md`), gemessen wie in Task 052
an Doku- und Code-Goldset, alte gegen neue Fassung der Code-Doku, die Werte auf dem Dev-Split
gewählt (siehe „Suche messen“). Ergänzt die Entscheidungen vom 2026-12-05.

- **Felder des Dokuments aus der Dokumentzeile (`doc_fields` `document`):** Titel, `questions`,
  `description` und `hints` gehen weiter mit eigenem Faktor in den Rang eines Abschnitts ein,
  ihr bm25-Rang kommt aber aus einer eigenen Zeile je Dokument (FTS5-Tabelle `docs_fts`, nur
  diese Felder) und ist in jedem Abschnitt des Dokuments gleich. Bis dahin rechnete `bm25()` sie
  über die Zeile des Abschnitts, also mit der Länge seines Textes: Ein kurzer Abschnitt bekam aus
  denselben Feldern mehr als der lange, der die Antwort trägt. Die Dokumentzeile wird mit den
  Begriffen der Teilanfrage als `OR` gefragt; welche Abschnitte eine Teilanfrage trifft, bleibt.
- **Ein weiterer Abschnitt im Treffer (`also`):** Ein Treffer nennt unter `also` (je `heading`
  und `anchor`) einen weiteren Abschnitt seines Dokuments, dessen Wert in der Fusion mindestens
  0,3 des seinen erreicht und der nicht selbst in der Liste steht (`also` 0,3, `also_max` 1).
  Er belegt keinen Platz, die Rangfolge bleibt; es bleibt bei einem Abschnitt je Dokument in
  der Liste. `read` mit `name` und dem Anker liest ihn.
- **Was das bringt und was nicht:** In der strengen Zählung (Gold ist der Abschnitt des
  Treffers) holt die Dokumentzeile einen Teil des Verlusts zurück, die neue Fassung der Code-Doku
  bleibt aber unter der alten. Das Kriterium des Tasks hält erst in der Zählung mit Nachbarn
  (Gold ist der Abschnitt des Treffers oder steht unter `also`). Sie ist eine obere Schranke: Sie
  setzt voraus, dass ein Agent den genannten Abschnitt liest, und rund sechs von zehn Treffern
  nennen einen. Der Versuch mit dem Agenten auf dem Doku-Goldset (Task 055, unten) zeigt: Ein
  Agent mit `search` und `read` liest den Abschnitt unter `also` selten (Sonnet in 6 % der
  Läufe), trifft aber auch ohne ihn fast immer; `also` schadet nicht und bleibt Standard. Für
  Agenten sind beide Zählungen eine untere Schranke.
- **Index:** `sections.Version` 3 für die Tabelle `docs_fts`; `sections_fts` bleibt, wie sie ist.
  Der Node baut den Index beim nächsten Abgleich neu, auch wenn der nichts Neues bringt; bis
  dahin (etwa ohne Netz) ordnet die Suche wie vorher (`doc_fields` `section`).
- **Wirkung bei Agenten erst mit einem Release.** Eine Sitzung, die vor dem Update des Nodes
  begonnen hat, kennt das Feld `also` im Ausgabeschema nicht und kann die Antwort ablehnen; nach
  dem Update neue Sitzungen beginnen.

Zahlen im Messbericht (`keph:/results/2026-12-08-doku-suche-verlust/`).

## Struktur unter `docs/`

**Entschieden am 2026-10-16: vorerst nur `manual/` und `generated/`**, alles Weitere später.

```
docs/
  README.md        Anleitung                      erzeugt, gesperrt
  index.md         Index der Ebene, okf_version   erzeugt, gesperrt
  manual/          von Hand geschrieben
    README.md      Beschreibung                   beschreibbar, sonst Mahnung
    index.md                                      erzeugt, gesperrt
  generated/       von Werkzeugen erzeugt (bei k-playbook code/, libs/, versions/)
    README.md      Beschreibung                   beschreibbar, sonst Mahnung
    index.md                                      erzeugt, gesperrt
```

Zurückgestellt aus dem Layout-Entwurf von k-playbook vom 2026-10-09: `extracted/`, `findings/`,
`pitfalls/`. `queue/` und `user/<name>/` sind keine Doku und bleiben außerhalb.

**Die Liste** steht wie die Liste der Quellen als YAML im Binary
(`internal/hub/docsindex/layout.yaml`, `go:embed`; Task 033, Etappe 3): je festem Verzeichnis
`title` und `description` (englisch). Die Mahnung eines festen Verzeichnisses trägt beides, und
der Index zeigt so auch vor der ersten `README.md` eine Beschreibung. Die festen Verzeichnisse
bleiben, auch wenn nichts darin liegt; legt jemand eine `README.md` hinein, gilt deren
Beschreibung. Was Kephalaion später selbst ergänzt, kommt in dieselbe Liste.

**Weitere Verzeichnisse direkt unter `docs/`** (bei k-playbook etwa `sources/` und
`guidelines/`) kennt die Liste nicht, und `docs/README.md` zählt sie nicht auf; sie sagt nur,
dass es mehr geben kann und `docs/index.md` alle nennt (2026-11-14, Anfrage aus k-playbook).
Der Index führt sie wie jedes Verzeichnis mit Titel und Beschreibung aus ihrer `README.md`.

## Aufbau der `index.md` (entschieden am 2026-10-16)

So knapp wie möglich und ausreichend genau. Beispiel `docs/generated/index.md`:

```markdown
# Directories

* [Code](code/) - Documentation generated from the source code, one document per package.
* [libs](libs/) - *no description*

# Documents

* [Version inventory](inventory.md) - Versions of all tools and libraries, from declarative sources.
* [notes.md](notes.md) - *no description*
```

- **Eine Ebene.** Ein Unterverzeichnis ist ein Eintrag mit Link auf `sub/`; tiefer geht es über
  dessen `index.md`.
- **Links relativ, Wurzel des OKF-Bundles ist `docs/`.** Bei einer Ebene heißt ein Link immer
  `x.md` oder `sub/`, nie `../` — der Name für `read` ist das Verzeichnis der `index.md` plus
  Link. Relative Links gehen auch in der Markdown-Vorschau von VS Code (ein `/`-Link zeigte dort
  auf `keph://<hub>/docs/…`, ohne Collection). `docs/index.md` trägt als einzige Frontmatter,
  nur `okf_version: "0.2"`.
- **Zwei Abschnitte:** `# Directories`, dann `# Documents`; ein leerer entfällt. Keine Gruppierung
  nach `type`.
- **Reihenfolge nach Name** in jedem Abschnitt — stabil, nummerierte Namen bleiben in ihrer Folge.
- **Titel:** Frontmatter `title`, sonst die erste `#`-Überschrift, sonst der Dateiname. Bei einem
  Verzeichnis aus dem Frontmatter seiner `README.md`, sonst der Name des Verzeichnisses.
- **Beschreibung:** Frontmatter `description`, bei einem Verzeichnis die seiner `README.md` —
  auch einer Mahnung: Die eines festen Verzeichnisses trägt die Beschreibung aus der Liste, jede
  andere keine. Fehlt sie, steht `*no description*`. Kein Ersatz aus dem ersten Satz.
- **Welche Verzeichnisse:** Ein Verzeichnis zählt nur über Dokumente, die nicht erzeugt sind —
  keine `index.md`, keine Mahnung; die festen Verzeichnisse zählen immer. Ein Verzeichnis, das
  nur noch erzeugte Dateien und Mahnungen trägt, verliert sie beim nächsten Neubau. Ein Dokument,
  das `index.md` oder `README.md` als Verzeichnis nutzt (`docs/index.md/x.md`, aus der Zeit vor
  der Sperre), zählt nicht und steht in keinem Index; auf den belegten Namen legt der Neubau keine
  Datei (siehe „Schreibschutz“).
- **Keine Einträge** für `index.md` und `README.md` des Verzeichnisses selbst; die Beschreibung des
  Verzeichnisses steht im Eintrag darüber, die README findet `search`.
- **Andere Dateien als `.md`** erscheinen unter `Documents` mit dem Dateinamen, ohne Beschreibung.
- **Keine fremden Felder** (`type`, `tags`) im Eintrag; die liefert `list` mit `frontmatter`.
- **Größe:** Wird ein Verzeichnis so groß, dass seine `index.md` an 1 MiB stößt (grob ab 8000
  Einträgen), achtet der schreibende Prozess darauf; Kephalaion prüft das vorerst nicht (Todo #22).

## Suche über MCP

**Der Kern dessen, was hier herauskommen muss.** Eine KI hat drei verschiedene Fragen, und jede
bekommt ihren eigenen Weg (2026-10-16):

| Frage | Weg | Werkzeug |
|---|---|---|
| „Was gibt es hier?“ | kurze Übersicht genau einer Ebene, je Eintrag Titel und ein Satz | `read` auf `index.md` |
| „Wo steht X?“ | maschineller, schneller Volltextindex, Treffer je Abschnitt | `search` (neu) |
| „Was ist neu?“ | Änderungen seit einem Stand oder Zeitpunkt | `changes` (gebaut, Task 009) |

**Im Index sucht die KI nicht.** Dafür müsste sie ihn erst ganz lesen und dann raten; er trägt
nur Titel und Beschreibungen, nicht den Inhalt. Ein großer Gesamtindex auf einmal kostet Kontext,
und das meiste braucht sie nicht. So arbeitet eine KI heute auf der Platte: Index lesen, `grep -n`
auf Überschriften, gezielt Zeilen lesen — über MCP: `index.md`, `search`, `read` mit Abschnitt.

### Was ein Treffer von `search` trägt

- **`name` und Abschnitt** (Überschrift samt Pfad der Überschriften darüber, dazu der Anker),
  unverändert an `read` weiterzugeben;
- **`title` und `description` des Dokuments**, damit die KI ohne Lesen entscheidet, ob es passt;
- **ein kurzer Auszug**, zwei bis drei Zeilen um den Treffer;
- **bei den besten drei Treffern der Text des Abschnitts** (`text`), zusammen höchstens
  `max_tokens`, gekürzt an einer Zeilengrenze mit `truncated` (2026-12-05) — so braucht die KI
  für die Antwort meist kein `read`;
- **Rang ab 1, kein Punktwert** (wie im Konzept, „Suche über mehrere Collections“);
- **wenige Treffer** als Standard, etwa 10, mit `limit` mehr; ein Abschnitt je Dokument;
- **wahlweise `also`** (2026-12-08): ein weiterer Abschnitt desselben Dokuments mit `heading`
  und `anchor`, der die Anfrage auch trifft, aber keinen Platz in der Liste hat. Beantwortet der
  Treffer die Frage nicht, liest die KI ihn mit `read` und dem Anker, bevor sie neu sucht. Das
  Feld fehlt, wenn kein Abschnitt die Schwelle erreicht.

### Wie die Anfrage aussieht

- **Einfache englische Wörter**, keine FTS5-Syntax; Fragen gehen. Seit 2026-12-05 (Task 046)
  fallen Füllwörter weg, Bezeichner und Text in Anführungszeichen gelten als Phrase, und drei
  Teilanfragen (alle Begriffe, irgendeiner, nur Bezeichner) werden per gewichteter RRF
  zusammengeführt; bis dahin verband der Node die Wörter mit `OR` (2026-11-10). Ein Wort, das
  nicht vorkommt, lässt die Anfrage nicht scheitern.
- **Mehrere Formulierungen** in `queries` (höchstens 5), die erste zählt am meisten: eine kurze
  englische zuerst, Bezeichner wörtlich als eigene. Ihre Listen gehen in dieselbe Fusion.
- **Filter wahlweise:** `path` unter `docs/` und die Collection(s) wie bei den anderen
  Werkzeugen. Kein Filter `type`/`tags` (entfallen am 2026-11-09).
- **Die Beschreibung des Werkzeugs** sagt selbst, wie man anfragt: mehrere Formulierungen, eine
  kurze englische zuerst, Bezeichner wörtlich, Treffer je Abschnitt, die besten mit Text, was
  unter `also` steht, `read` mit `name` und Anker nur für Gekürztes oder mehr.
- **Keine Treffer** sind `index.md`, `docs/README.md` und die Mahnung — sie verdrängten im
  Ranking die Dokumente, auf die sie zeigen.
- **Ohne Treffer** ein klares „nichts gefunden“ mit dem Hinweis auf `docs/index.md`, statt dünner
  Treffer.

Vorbild: `k_playbook_knowledge_search` liefert heute je Treffer `path`, `heading`, `excerpt`,
`rank`, `anchor` (k-playbook, `docs/mcp.md`). Die Felder von `search` sind entschieden
(„Entschieden am 2026-11-10“, 21, abgelöst durch „Entschieden am 2026-12-05“): `rank`, `name`,
`title`, `description`, `section` mit `heading`, `headings` und `anchor`, `excerpt`, bei den
besten Treffern `text` und `truncated`, seit 2026-12-08 wahlweise `also` (Liste aus `heading` und
`anchor`); ein Abschnitt je Dokument.

### Der Index: FTS5 im Node (entschieden am 2026-10-16)

FTS5 ist die Volltextsuche, die SQLite mitbringt. Der Suchindex ist eine Tabelle in der Replica
des Nodes, neben den Dokumenten, und wird in derselben Transaktion nachgezogen, in der der
Abgleich die Zeilen schreibt — er passt immer zur Revision, ohne zweiten Speicher.

- **Zerlegung an den Überschriften:** Ein Abschnitt ist eine Überschrift samt Text bis zur
  nächsten. Indiziert wird der ganze Text, nicht nur die Überschriften.
- **Felder je Abschnitt**, gewichtet in `bm25()`: Titel des Dokuments, Überschriften darüber und
  `questions` hoch, `description` und `hints` mittel, der Text normal. Der Auszug kommt aus
  `snippet()`. Die Gewichte im Einzelnen nach Messung — gemessen und neu gesetzt am 2026-12-05
  (siehe dort): die eigene Überschrift hoch, die Felder des Dokuments mit eigenem Faktor.
- **Fassung der Zerlegung** in der Replica; ändert sie sich, baut der Node neu.
- **Sprache:** Englisch, `porter unicode61` (entschieden am 2026-11-09). Die Inhalte sind
  englisch; eine zweite Sprache in der Suche ist nicht vorgesehen.
- **Treiber:** `modernc.org/sqlite` (`go.mod`), FTS5 enthalten (geprüft am 2026-11-09).
- **Gebaut (Task 033, Etappe 5):** Paket `internal/sections` (Zerlegung an ATX-Überschriften
  außerhalb von Codeblöcken, Anker wie GitHub, eindeutig je Dokument; Fassung
  `sections.Version`), in der Replica (Schemafassung 6) die Tabelle `sections` (Dokument-`id`,
  Collection, Name, Reihenfolge, Anker, Überschrift, Pfad der Überschriften, Titel, Beschreibung)
  und die FTS5-Tabelle `sections_fts` (Titel, Überschriften, `questions`, `description`, `hints`,
  Text) mit derselben `rowid`. Nachgezogen in `Replica.apply`, je Zeile, die der Upsert
  tatsächlich schreibt; beim Entfernen einer Collection und bei `reset` mit. Indiziert werden
  nur **Markdown-Dokumente** (`.md`) unter `docs/` — die Zerlegung gilt Markdown; ein Bild oder
  eine YAML-Datei brächte nur Rauschen. Die Fassung der Zerlegung steht in `db_info`
  (`sections_version`); weicht sie ab, baut der nächste Schreibvorgang der Replica den Index neu.
- **Seit Task 046 (2026-12-05):** `sections_fts` hat dazu die Spalten `heading` (eigene
  Überschrift) und `idents` (Formen der Bezeichner); `headings` hält nur die Überschriften
  darüber. `sections.Version` 2. Der Neubau verwirft die Tabellen des Index, legt sie neu an und
  schließt mit FTS5 `optimize` — ohne das zerfällt der Index in viele Segmente, und die Suche
  wird um ein Vielfaches langsamer. Im laufenden Abgleich legt der Node seit Task 051 ebenso
  zusammen (nächster Abschnitt).
- **Seit Task 053 (2026-12-08):** dazu die FTS5-Tabelle `docs_fts` mit einer Zeile je Dokument,
  der **document row**: nur `title`, `questions`, `description` und `hints`, ihre `rowid` ist die
  des ersten Abschnitts des Dokuments. Geschrieben und gelöscht wird sie mit den Abschnitten des
  Dokuments, `optimize` legt beide Tabellen zusammen. `sections.Version` 3; an der Zerlegung und
  an `sections_fts` ändert sich nichts. Eine Replica der Fassung 2 bekommt die Tabelle mit dem
  nächsten Abgleich (`apply` läuft je Antwort des Hubs, auch ohne Zeilen), sonst beim Leeren
  oder Zusammenlegen; bis dahin fragt die Suche sie nicht (`hasDocumentRows`) und ordnet wie
  vorher. Maßgeblich ist dabei die Fassung in `db_info`, nicht die Tabelle allein: Läuft nach
  einem Binary der Fassung 3 noch einmal eines der Fassung 2, baut es `sections` und
  `sections_fts` neu, lässt `docs_fts` stehen und schreibt Fassung 2 — die Dokumentzeilen sind
  dann veraltet, und die Suche fragt sie bis zum Neubau ebenfalls nicht. Leert ein Binary der
  Fassung 2 die Replica dagegen (`reset` nach gewechselter `hub_id`), leert es nur `sections`
  und `sections_fts` und lässt `docs_fts` und die Fassung 3 stehen: Die Dokumentzeilen sind
  dann verwaist, und die ids in `sections` beginnen wieder bei 1. Deshalb prüft `ensureIndex`
  bei passender Fassung vor jedem Schreiben am Index, ob an der `rowid` jeder Dokumentzeile ein
  erster Abschnitt steht, und baut den Index sonst neu, statt neben die alten Zeilen zu
  schreiben.
- **Reihenfolge des Joins (Task 053, Review, 2026-12-08):** Die Anfrage der Suche verbindet
  `sections_fts` und `sections` mit `CROSS JOIN`; SQLite ordnet den Join dann nicht um. FTS5
  liefert so die Treffer einer Teilanfrage in einem Durchgang, `sections` kommt je Treffer über
  die `id` dazu. Mit `JOIN` nahm SQLite `sections` als äußere Schleife und fragte FTS5 je
  Abschnitt der Collection neu; bei häufigen Begriffen wuchs die Arbeit quadratisch mit der Zahl
  der Abschnitte (Begriff in jedem zehnten von 16.000 Abschnitten: rund 0,9 s je Teilanfrage,
  mit festgelegter Reihenfolge 5 ms). Zeilen, Reihenfolge und Rang sind dieselben, für beide
  Werte von `doc_fields` (`TestSearchJoinOrder`).

### Zusammenlegen nach dem Abgleich (entschieden am 2026-12-07)

Gebaut in Task 051 (`keph:/user/kamran/tasks/done/051-suchindex-zusammenlegen.md`).

- **Warum:** FTS5 schreibt jede Transaktion, die den Index ändert, als eigenes kleines
  **Segment**; eine Änderung an einem Dokument lässt seine alten Einträge in älteren Segmenten
  stehen, bis diese zusammengelegt werden. Von selbst legt FTS5 nur stufenweise zusammen
  (`automerge` erst nach 64 geschriebenen Seiten, `crisismerge` ab 16 Segmenten einer Ebene).
  Jede Anfrage durchsucht alle Segmente; schon ein zweites, kleines Segment kostete an einer
  Kopie der echten Replica fast das Dreifache der Zeit. Die laufende Replica stand am 2026-12-07
  bei 7 Segmenten und 1.258 Datenblöcken, nach `optimize` bei 1 und 711; 73 feste Anfragen
  brauchten 137 s gegen 16,4 s, bei gleichen Top 10.
- **Wie:** Nach jedem Abgleich (`syncHub`, nach den Seiten, auch wenn er mittendrin scheiterte)
  zählt der Node die Segmente von `sections_fts` aus ihrer Strukturzeile (`indexSegments`, die
  Zeile mit `id` 10 in `sections_fts_data`). Sind es mehr als eines (`indexMaxSegments`), legt
  er sie in einer eigenen Transaktion mit FTS5 `optimize` zu einem zusammen (`tidyIndex`, prüft
  zuerst den Eintrag wie jedes Schreiben). Segmente kommen nur durch Schreiben in den Index
  dazu: Ein Abgleich ohne Änderung findet eines und tut nichts. Eine schon zerfallene Replica,
  etwa aus einem älteren Binary, legt der erste Abgleich danach einmal ganz zusammen, auch ohne
  Änderung. Lesen geht währenddessen weiter (WAL). Auch der erste Abgleich einer neuen Replica,
  der viele Seiten schreibt, endet so mit einem Segment.
- **Gemessen** an einer Kopie der echten Replica (`sections_fts` rund 5 MB, 1.976 Abschnitte),
  ausgehend von der Kopie nach `optimize`, mit über `apply` nachgespielten Abgleichen; vorher
  festgelegt waren die Last und die Obergrenze für die Zusatzzeit je Abgleich mit Änderungen
  (Median 100 ms, höchstens 250 ms). Last N: 30 Abgleiche zu je 21 Dokumenten einer
  Collection in einer Seite (wie eine Neuerzeugung der Code-Doku); Last E: 150 Abgleiche zu je
  einem Dokument. Ohne Zusammenlegen zerfiel der Index sichtbar (N: 16 Segmente, Anfragen 14-mal
  so lang wie nach `optimize`; E: 13 Segmente, 9-mal). Verworfen: `merge` mit begrenzter Arbeit
  (8 bis 10 Segmente, 5- bis 8-mal so lang), `automerge` 2 und `crisismerge` 4 (7 bis 12
  Segmente), `secure-delete` (8 Segmente, und `apply` einer Seite 1,9 s statt 0,14 s),
  `optimize` erst über 4 Segmenten (am Ende von E 2 Segmente, 2,9-mal so lang). Die Zeit hängt
  an der Zahl der Segmente, kaum an der Größe.
- **Ergebnis** mit dem Verfahren des Nodes, gemessen nach den nachgespielten Abgleichen (nicht
  gleich nach einem vollen Zusammenlegen): N 1 Segment, 18,5 s gegen 17,6 s nach `optimize`
  (1,05-fach), Zusatzzeit je Abgleich im Median 64 ms, höchstens 91 ms; E 1 Segment, 16,9 s gegen
  17,0 s, Zusatzzeit im Median 53 ms, höchstens 109 ms; je Anfrage dieselben Top 10. Das volle Zusammenlegen der zerfallenen
  Kopie dauerte 75 bis 89 ms (7 → 1 Segment, 1.258 → 711 Datenblöcke), mit gleichen Top 10;
  ein zweiter Aufruf tut nichts.
- **Grenze:** `optimize` schreibt den ganzen Index neu; die Zusatzzeit wächst mit seiner Größe.
  Wird der Index deutlich größer (etwa über 50 MB), ist zu prüfen, ob begrenzte Arbeit (`merge`
  mit negativem Wert, über mehrere Abgleiche) die Zusatzzeit wieder unter die Obergrenze bringt.
- **Tests:** `TestIndexSegmentsBounded` (apply allein hinterlässt ein Segment je Seite, der
  Abgleich hält eines), `TestIndexTidyWithoutChange` (ohne Änderung bleibt die Struktur
  unverändert; eine zerfallene Replica wird ohne Änderung zusammengelegt), gemessen an der Zahl
  der Segmente, nicht an Zeiten.

Verworfen oder zurückgestellt:

- **Indexdatei vom Hub im Verzeichnis** (etwa JSON): sprengt 1 MiB und UTF-8-Text je Dokument,
  jeder Schreibvorgang erneuert sie und schickt sie an alle Nodes, Ranking und Sprache bräuchte
  trotzdem jeder Client. Clients ohne Node gibt es nach dem Konzept nicht.
- **Zerlegung am Hub, Node indiziert nur:** widerspricht „Die Zerlegung gibt es nur im Node“.
- **Bleve** (Volltextbibliothek in reinem Go, eingebettet; Analyzer je Sprache, unscharfe Suche,
  Facetten): Rückfall, wenn FTS5 nicht reicht. Kosten: eigener Index neben der Replica, ohne
  gemeinsame Transaktion, größeres Binary.
- **Semantische Suche** (Stufe 5): Einbettungen rechnet der Hub mit einem Modell; auch die Frage
  braucht eine vom selben Modell. Zusatz, kein Ersatz; zurückgestellt.

### `changes` — reicht es?

Gebaut in Task 009 ([`konzept.md`](konzept.md), „Allgemein — lesen“): seit einem Cursor oder
Zeitpunkt (`since`), wahlweise `collection` und `path` als Präfix; je geändertem Dokument einmal
Name, `id`, Revision, gelöscht ja/nein, geändert (wann, von wem); aus der Replica, ohne Netz.
„Was ist neu in `docs/` seit gestern“ geht damit in einem Aufruf. Was für die KI fehlte, kam mit
Task 033: der Parameter **`frontmatter`** wie bei `list` — je geändertem `.md`-Dokument sein
Frontmatter, so dass die KI Titel, Beschreibung und Fragen sieht, ohne jedes Dokument zu lesen.
Bekannte Grenze: Wer ein Dokument aus `path` heraus umbenennt, erscheint dort nicht mehr.

## Suche messen

Jede Änderung an Anfrage, Gewichtung oder Fusion von `search` wird gemessen, nicht vermutet
(Task 046). Das Messprogramm liegt im Repo, Goldset und Replica nie.

- **Goldset:** ein Testsatz aus Fällen, je Fall eine Frage im Wortlaut, wahlweise die englische
  Anfrage eines Agenten, Sprache (`de`, `en`, `ident` für Bezeichner) und die richtigen
  Abschnitte (Dokument und Anker, Grad 2 = beantwortet, 1 = hilft). Es liegt als JSONL in einer
  Collection (Standard `kephalaion-dev`, `results/2026-12-01-goldset-omni/goldset.jsonl`) und
  bezieht sich auf die Doku einer anderen Collection (Standard `omni`). Inhalte aus beiden kommen
  nie ins Repo, auch nicht in Tests, Commit-Texte oder diese Doku.
- **Messprogramm:** `tools/searcheval`, im Hauptmodul hinter dem Build-Tag `searcheval` — `make
  check`, `go vet` und der normale Bau sehen es nicht. Es ruft denselben Weg wie das Werkzeug
  `search` (`replica.Search` mit `replica.SearchParams`); die freien Parameter kommen über `-params`
  (JSON), fehlende Felder haben die Standardwerte des Codes. Es gibt keine zweite Fassung einer
  Regel im Messprogramm.
- **Ein Befehl:** `make searcheval` kopiert die Replica mit `sqlite3 <replica> ".backup <ziel>"`
  nach `/tmp/kephalaion-searcheval/` (Verzeichnis nur für den eigenen User; die laufende Datei wird
  nie geöffnet oder geändert), liest das Goldset aus der Kopie und misst. Weitere Flags über
  `SEARCHEVAL_ARGS`, etwa `SEARCHEVAL_ARGS='-split dev -out /tmp/kephalaion-searcheval/a.json'`;
  Ort und Name des Goldsets über `GOLD_COLLECTION` und `GOLD_NAME`, die Replica über
  `SEARCHEVAL_REPLICA`. Die Replica enthält alle Collections ihres Hubs: Die Kopie wird nach der
  Messung gelöscht. Tokens liegen nicht in der Replica. bm25 rechnet mit der Statistik des ganzen
  Index, also aller Collections der Replica: Eine neue Kopie kann Ränge leicht verschieben, auch
  wenn sich in der gemessenen Collection nichts geändert hat. `SEARCHEVAL_KEEP=1` misst deshalb
  eine Messreihe auf der vorhandenen Kopie.
- **Ausgabe** je Paar aus Gruppe (alle im Wortlaut, deutsch, englisch, Bezeichner) und Variante
  (`question` = Wortlaut, `agent_en` = nur die englische Agentenanfrage deutscher Fälle, `multi` =
  beides zusammen als `queries`): n, Hit@1/3/5, MRR, Recall@5 und der Anteil mit Text (unten); je
  einmal mit und ohne Fälle, die die Doku nicht beantwortet (`unanswered`). Mit `-baseline
  <datei>` (eine frühere Ausgabe von `-out`) kommen die Differenzen und Gewinn und Verlust je Fall
  dazu. Seit Task 053 zwei Zählungen: streng (`first_rank`, Gold ist der Abschnitt des Treffers)
  und mit Nachbarn (`first_rank_n`, Gold ist der Abschnitt des Treffers oder steht unter `also`;
  eine zweite Tabelle, wenn `also` an ist), dazu die Länge der Antwort (`answer_bytes`): die
  JSON-Ausgabe, wie das Werkzeug sie liefert, gebaut mit dessen Code (`mcpnode.SearchResultOf`,
  `SearchOutputOf`), summiert über `question` und `multi`.
- **Dev/Test-Split:** fest, je Sprache nach einem Hash der Fall-id geschichtet, 60 % dev
  (`-split dev|test|all`). Parameter werden nur auf dem Dev-Split gesucht (`-sweep`: Koordinatensuche
  über eine JSON-Liste von Parametern und Werten, nur mit `-split dev`); der Test-Split bestätigt
  einmal am Ende.
- **Vektorliste (Task 048):** Mit `-embed-url` (OpenAI-kompatibel, `…/v1/embeddings`) und
  `-embed-model` bettet ein Embedding-Dienst die Abschnitte der Collection unter dem Pfad ein —
  zerlegt wie der Index (`internal/sections`), als Text `Titel › Überschriftenpfad`, `description`
  und Abschnittstext — und die Formulierungen der Fälle; gesucht wird per Kosinus über alle
  Abschnitte. Die Liste geht über den Einstieg von `replica.Search` (weitere `fusion.List`s) in
  dieselbe RRF wie der Volltext, vor dem Vorrang der Bezeichner und `max_hits_per_document`; das
  Werkzeug `search` übergibt keine. Ihre Parameter kennt nur das Messprogramm (`-params`):
  `weight_vector`, `vector_depth`, `vector_queries` (`first` oder `all`, je Formulierung eine Liste
  mit dem Faktor der Formulierung wie beim Volltext), `vector_only` (ohne Volltext). Präfixe nach
  der Modellkarte über `-query-prefix` und `-doc-prefix`, Kürzen (Matryoshka) über `-embed-dims`,
  die Vektoren im Cache `-vectors-cache <datei>` (je Modell und Fassung der Zerlegung, nur unter
  `/tmp/kephalaion-searcheval/`), Zeiten mit `-embed-timing`. Die Gruppe „englischer Weg“
  (englisch im Wortlaut und `multi`) steht in der Ausgabe und im Ziel der Koordinatensuche.
  Tests ohne Dienst: `make searcheval-test`.
- **Embedding-Dienst für die Messung:** Text Embeddings Inference im CPU-Image per Docker, Port
  nur auf `127.0.0.1`, Modelle unter `/tmp/kephalaion-searcheval/`, etwa
  `docker run -d -p 127.0.0.1:18080:80 -v /tmp/kephalaion-searcheval/models:/data
  ghcr.io/huggingface/text-embeddings-inference:cpu-1.10 --model-id <modell> --max-batch-tokens 8192`.
  Abschnittstexte gehen nur an diesen lokalen Dienst. Kein cgo im Repo; Python nur im Zerleger
  für Quelltext (nächster Punkt).
- **Code-Stücke (Task 049):** `tools/searcheval/codechunks.py` (Python 3, nur Standardbibliothek,
  `ast`) zerlegt die `.py`-Dateien eines Git-Repos auf einem festen Stand in **code chunk**s und
  schreibt sie als JSONL (id, Pfad, Symbolpfad, Zeilen von–bis, Art, Text für die Vektoren,
  Bezeichner); die id ist `pfad::symbolpfad`, gleichnamige Definitionen einer Datei (etwa Getter
  und Setter einer Property) bekommen ab der zweiten `#2`, `#3` … angehängt, das Messprogramm lehnt
  eine doppelte id ab und wertet Treffer über Pfad und Symbolpfad; `chunk --repo <dir> --rev <stand>`, Tests und Migrationen fallen weg (`--exclude`),
  `--max-chars` kürzt und zählt, was über dem Kontextfenster liegt, `--stats` hält Fassung von
  Python, Dateien, nicht lesbare Dateien und Größen fest. `locate` bildet Verweise `datei:zeile` auf
  einem älteren Stand auf das umschließende Stück ab. Er liest nur aus Git-Objekten, nie aus dem
  Arbeitsbaum; Ausgabe nur unter `/tmp/kephalaion-searcheval/`. Sein Test läuft mit
  `make searcheval-test`.
- **Messung über Code (Task 049):** Mit `-code-chunks <jsonl>` misst das Messprogramm Fragen zum
  Code an einem eigenen Goldset (`-code-gold`, JSONL: id, Gruppe `inhalt`/`bezeichner`/
  `oberflaeche`, Herkunft, Frage, Gold als Datei plus Symbol, wahlweise `split`; sonst je Gruppe
  und Herkunft geschichtet, 60 % dev). Vier Wege: A `search` über die Code-Doku der Collection
  (`-collection`, `-path`), B derselbe Volltext über die Stücke — je Stück ein Dokument in einer
  eigenen Replica (`-code-db`, wird neu angelegt), der Pfad als Titel, der Symbolpfad als Überschrift,
  Code im Zaun —, C Vektoren über die Stücke (`-embed-url` wie oben), D die Fusion von B mit C über
  den Einstieg von `replica.Search` und von A mit C als RRF nur im Messprogramm (nicht wie ein
  künftiger Betrieb). Ein Abschnitt der Doku trifft die Datei, wenn sein eigener Text ihren Pfad
  nennt, und das Symbol, wenn ein Verweis `datei:zeile` darin im Symbol liegt oder er Datei und
  Symbol ausdrücklich nennt; Treffer nur über den Sammelabschnitt „Key places in the code“ zählt
  die Ausgabe gesondert. Die Verweise bildet `codechunks.py locate` auf dem Stand ab, der zu
  `generated` der Doku galt (`-code-repo`, letzter Commit davor), und überträgt das Symbol über
  seinen Symbolpfad auf den gemessenen Stand (`-code-rev`); die Raten der nicht abbildbaren
  Verweise stehen in der Ausgabe. Ausgabe je Weg, Ebene (Datei, Symbol) und Gruppe Hit@1/3/5, MRR,
  Recall@5, die Abdeckung (Gold irgendwo in der Doku genannt, Obergrenze von A) und je Fall den
  ersten Rang je Weg; `-code-pool` schreibt die Top 10 aller Wege als Kandidaten je Fall für das
  Vorlabel, `-code-params` die freien Parameter (Suche für A als `doc_search`, Standard wie das
  Werkzeug, seit Task 052; Suche für B — seit Task 053 mit `doc_fields` `section` und ohne `also`,
  wie davor gemessen —, Gewicht und Tiefe der Vektorliste, Gewichte, Tiefe und k
  der RRF von A mit C).
- **Varianten der Doku und Zuordnungen (Task 049):** `-code-doc-variant <verzeichnis>` (nur unter
  `/tmp`) kopiert die Replica nach `<verzeichnis>.db`, ersetzt dort die gleichnamigen Dokumente
  unter `-path` durch die Markdown-Dateien des Verzeichnisses (neue Namen kommen hinzu) und baut den
  Index neu wie der Node (Fassung in `db_info` zurück, `EnsureIndex`); so misst A eine geänderte
  Doku mit der Statistik der ganzen Kopie. Die unveränderte Doku, so eingespielt, ergibt dieselben
  Top 10 (Neutralität). Ein Code-Stück der Art `mapped` mit `targets` (Datei plus Symbol) ist eine
  **mapped chunk**: Es kommt wie jedes Stück in B und C, ist aber nie selbst Gold, sondern trifft wie
  ein Verweis der Doku die Datei bzw. das Symbol seiner Ziele; ohne Ziele trifft es nichts.

- **Zusammenlegen messen (Task 051):** `internal/node/replica/mergeeval_test.go` hinter dem
  Build-Tag `mergeeval`, an einer Kopie der Replica unter `/tmp/kephalaion-searcheval/` (wie
  oben mit `sqlite3 <replica> ".backup <ziel>"`), etwa
  `MERGEEVAL_DB=/tmp/kephalaion-searcheval/run.db MERGEEVAL_STEP=measure go test -tags mergeeval
  -run TestMergeEval -v -timeout 0 ./internal/node/replica`. Schritte über `MERGEEVAL_STEP`:
  `measure` (Segmente, Datenblöcke, Zeit der Anfragen aus dem Goldset der Kopie in
  `MERGEEVAL_COLLECTION`, Top 10 nach `MERGEEVAL_OUT`), `optimize`, `full` (`tidyIndex` mit
  Dauer) und `replay` (`MERGEEVAL_SYNCS` Abgleiche zu je `MERGEEVAL_DOCS` Dokumenten unter
  `docs/` von `MERGEEVAL_REPLAY` über `apply`, danach das Verfahren `MERGEEVAL_METHOD`: `node`
  wie der Node, zum Vergleich `none`, `optimize`, `merge:<n>`, `threshold:<n>`, `automerge:<n>`,
  `crisismerge:<n>`, `securedelete`; je Abgleich die Zeit von `apply` und die Zusatzzeit).

- **Abschnittswahl (Task 052, 2026-12-07):** Für die fein geschnittene Code-Doku zwei Hebel
  gemessen, an Doku- und Code-Goldset, alte gegen neue Fassung der Code-Doku auf derselben,
  vorher mit FTS5 `optimize` zusammengelegten Kopie. (1) **near best**, der zweite Durchgang der
  Auswahl: `near_best` und `near_best_max` in `replica.SearchParams` nehmen über
  `max_hits_per_document` hinaus weitere Abschnitte eines Dokuments, deren Wert in der Fusion nahe
  am besten des Dokuments liegt (`fusion.RRFScores`), an ihrem Platz; Standard aus. (2) Eine
  eigene Spalte für die Listen „Code:“ der Code-Doku mit eigenem Gewicht. Beide heben die
  deutschen Fälle mit Agentenanfrage (`multi`) um einen Fall bei Hit@5 und rund 0,08 bei MRR,
  keiner hält das Kriterium „höchstens 0,04 unter der alten Fassung“ (`multi` MRR bleibt 0,07
  darunter); schon ein kleines Gewicht der Listen kostet Fragen zum Code einen Treffer. Deshalb
  keine neuen Standardwerte: `near_best` bleibt als Parameter (aus), die eigene Spalte ist
  zurückgenommen, die Listen stehen im Text. Nebenbei belegt: FTS5-bm25 normiert über die Länge
  der ganzen Zeile, eine abgespaltene Spalte mit dem Gewicht von `body` ändert keinen Rang, und die
  Felder des Dokuments zählen bei kurzen Abschnitten mehr. Messbericht in der Collection unter
  `results/2026-12-07-abschnittswahl/`.

- **Verlust der Doku-Suche beheben (Task 053, 2026-12-08):** Zwei weitere Hebel, gleicher
  Aufbau. (A) **doc fields**: der Rang der Felder des Dokuments aus der **document row**
  (`doc_fields` `document`) statt aus der Zeile des Abschnitts. (B) **also**: ein Treffer nennt
  weitere Abschnitte seines Dokuments nahe an seinem Wert in der Fusion, ohne Platz in der
  Liste; gemessen in einer zweiten Zählung „mit Nachbarn“ und an der Länge der Antwort. Kriterien
  auf allen Fällen: gegen die alte Fassung bei gleichen Parametern höchstens 0,04 darunter (mit
  `also` in der Zählung mit Nachbarn), streng nicht unter den Werten davor, Weg A mindestens 26
  von 45, Antwort höchstens 10 % länger. Hebel A allein holt streng `multi` MRR um 0,06 zurück
  und bleibt unter der alten Fassung (`multi` −0,08 Hit@5, −0,10 MRR); Hebel B allein verfehlt
  in der Zählung mit Nachbarn knapp (`question` MRR −0,05); beide zusammen halten alles: mit
  Nachbarn `question` −0,02 / −0,02 und `multi` +0,08 / 0,00 gegen die alte Fassung, Weg A 28 von
  45, Antwort 4,5 % länger. Seitdem Standard: `doc_fields` `document`, `also` 0,3, `also_max` 1.
  `near_best` bleibt Parameter (aus); ein dritter Weg für Hebel A (Mittelwert der Anteile über
  die getroffenen Abschnitte eines Dokuments, ohne Schema) änderte keinen Rang eines
  Gold-Abschnitts und ist wieder heraus. Die Zählung mit Nachbarn ist eine obere Schranke für
  die Suche allein; für Agenten sind beide Zählungen eine untere (Task 055). Im Messprogramm bleibt die Suche über die
  Code-Stücke (Weg B) bei den Werten davor: Mit der Dokumentzeile fiele sie von 23 auf 21 von
  45. Messbericht in der Collection unter `results/2026-12-08-doku-suche-verlust/`.

- **Versuch mit dem Agenten (Task 054, 2026-12-08):** Statt der Suche mit der Frage im Wortlaut
  beantwortet ein isolierter Agent (Claude Code headless, `claude -p`) jede Frage des Goldsets über
  Code in einer Kopie des Repos, mit genau einem **tool set**: S1 Read, Grep, Glob; S2 dazu
  `search` und `read` von Kephalaion, nur für eine Collection; S3 dazu `code_search`, Vektoren über
  die **code chunk**s; S4 dazu LSP (Plugin `pyright-lsp`). Werkzeug im Messprogramm:
  - `searcheval -agent-mcp` (Build-Tag `searcheval`) ist ein MCP-Server über stdio für den Agenten.
    Mit `-agent-keph-url`, `-agent-keph-headers` (ein Befehl, der die Header als JSON ausgibt, wie
    `headersHelper`; die Werte gibt der Server nie aus) und `-agent-keph-collection` bietet er
    `search` und `read` des Nodes als Hülle an: `collection` fest, `read` nur unter `docs/` und
    nicht mit `id`. Mit `-agent-chunks` (Code-Stücke als JSONL, mehrere mit Komma), `-embed-url`
    und `-embed-model` bietet er `code_search`: Kosinus über alle Stücke, mehrere Formulierungen
    über RRF wie `search`, die besten 10 mit Datei, Symbolpfad, Zeilen, Art und Auszug; Stücke der
    Art `mapped` erscheinen mit ihren Zielen. `-agent-warm` bettet nur ein (Cache) und endet.
  - `tools/searcheval/agentrun.py` (Python 3, Standardbibliothek) startet die Läufe: `run` für
    einen, `batch` für einen Plan (JSONL: Fall, Satz, Modell, Wiederholung, Etappe), parallel,
    überspringt Läufe mit Ergebnis und hält an, wenn die Summe von `total_cost_usd` der gezählten
    Etappen `--cost-limit` erreicht (Code 3). Was ein Satz ist, steht in einer Setup-Datei (JSON,
    nie im Repo): Arbeitsverzeichnis, Auftrag mit `{question}` und `{tools}`, je Satz Werkzeuge,
    MCP-Konfiguration, Plugin-Verzeichnisse und `deny` — Regeln wie `Read(//pfad/**)` für
    `--disallowedTools`. Isoliert wird mit `--setting-sources ""`, `--strict-mcp-config`,
    `--tools`, `--allowedTools`, `--disallowedTools` und `--permission-mode dontAsk`; `dontAsk`
    allein lässt Lesen außerhalb des Arbeitsverzeichnisses zu, erst die Regeln in `deny`
    verhindern es (auch für Grep, Glob und relative Pfade). Je Lauf `stream.jsonl`, `stderr.log`,
    `run.json`.
  - `tools/searcheval/agenteval.py` wertet aus: liest die Antwort (Block `<answer>`, höchstens drei
    Kandidaten „Datei | Symbolpfad | Zeile“), ordnet jeden Kandidaten einem Code-Stück zu (Symbolpfad,
    sonst Zeile) und zählt nach der Zählregel von oben Hit@1 und Hit@3 auf Ebene Symbol und Datei;
    prüft die Gültigkeit (verbotene Orte und Collections in den Argumenten der Aufrufe, auch
    abgelehnte), zählt Aufrufe je Werkzeug, Tokens, Kosten und Zeit. Tests mit erfundenen Daten
    in `make searcheval-test`.
  Ergebnis auf den 45 Fragen zum Code (Sonnet, Gegenprobe Opus auf Test, Rauschen aus einer
  Wiederholung): Der Agent mit Grep allein trifft Hit@3 Symbol 0,93; Doku-Suche ±0, Vektoren über
  Code −0,02 bei −12 % Tokens, LSP +0,07 im Rauschen, ohne dass LSP die Gewinne bringt. Der Agent
  ruft die zusätzlichen Werkzeuge selten auf. Vektoren über Code und LSP werden für Agenten nicht
  gebaut. Messbericht in der Collection unter `results/2026-12-08-agent-code-werkzeuge/`.

- **Versuch mit dem Agenten auf dem Doku-Goldset (Task 055, 2026-12-09):** Derselbe Aufbau, aber
  der Agent hat nur `search` und `read` von Kephalaion (`--tools ""`, `--restricted`, leeres
  Arbeitsverzeichnis) und beantwortet die Fragen des Doku-Goldsets mit höchstens drei
  Abschnitten „Dokument | Anker“; zwei Sätze gegen denselben Node: D1 ohne `also`, D2 mit.
  Neu im Messprogramm:
  - `searcheval -agent-mcp` gibt die Anleitung des Nodes (Server-Instructions) weiter, gekürzt
    auf den ersten Absatz und den Absatz „Suchen:“, und reicht die Antwort von `search` in
    beiden Sätzen gleich weiter (Text und strukturierte Antwort aus demselben Wert).
    `-agent-keph-no-also` nimmt `also` aus Beschreibung und Ausgabeschema von `search`, aus der
    Anleitung und aus jeder Antwort; nennt danach noch etwas `also`, startet die Hülle nicht.
  - `agentrun.py`: `restricted` im Setup setzt `--restricted`; ohne eingebaute Werkzeuge ist das
    Arbeitsverzeichnis leer.
  - `agenteval.py` mit `"answer": "doc"` im Setup: zählt Hit@1 und Hit@3 auf Ebene Abschnitt und
    Dokument, je Sprache, mit und ohne Fälle mit `unanswered`; zählt `read` und `read` auf einen
    Anker, den eine frühere Antwort unter `also` nannte. Ungültig ist dazu `search` mit `path`
    außerhalb von `docs/` und in einem Satz mit `no_also` jede Antwort, die `also` trug.
    `--chunks` braucht es dann nicht.
  Ergebnis auf den 49 Fällen mit Gold (Sonnet, Gegenprobe Opus auf Test, Rauschen aus einer
  Wiederholung): Hit@3 Abschnitt D1 0,90, D2 0,94, netto +2 im Rauschen (Schwelle 4), Tokens
  +4 %; Opus trifft auf Test in beiden Sätzen alle 20. Auf den vier Fällen, die nur in der Zählung
  mit Nachbarn treffen, trifft der Agent auch ohne `also`. Die Suche allein trifft auf demselben
  Stand 0,63 streng und 0,71 mit Nachbarn. `also` bleibt Standard; der Agent gleicht aus.
  Messbericht in der Collection unter `results/2026-12-09-agent-doku-also/`.

Regeln der Optimierschleife:

1. Jede Änderung, die die Rangfolge ändern kann, wird vorher und nachher gemessen.
2. Freie Parameter werden nur auf dem Dev-Split gewählt, nach Hit@5 und MRR über alle Paare, mit
   der Nebenbedingung, dass kein Paar unter seinen Ausgangswert auf dem Dev-Split fällt.
3. Bestätigt wird einmal am Ende auf dem Test-Split. Fällt die Wahl dort ab, wird einmal der
   robustere, einfachere Wert genommen, ohne auf dem Test-Split nachzuoptimieren.
4. Was nach Messung nichts bringt oder schadet, wird zurückgenommen oder abgeschaltet.
5. Jede Messung steht als Zeile im Messbericht (in der Collection unter `results/`, nicht im Repo).

Mit rund 50 Fällen sind nur Unterschiede ab etwa 10 Punkten belastbar; kleinere Gewinne gelten
als „im Rauschen“.

## Herkunft

Übergabe aus einer k-playbook-Sitzung am 2026-10-16. Was dort schon galt:

- Die Suche liegt vollständig bei Kephalaion; k-playbook gibt seine Suche (BM25 im Go-Prozess
  über `k-playbook-local/knowledge/`) schrittweise ab ([`konzept.md`](konzept.md), „Ein
  Programm, zwei Rollen“). Indiziert wird auf dem Node über die Replica, zerlegt nur im Node
  („Indizierung“). Stufe 1 ist nicht gebaut ([`fortschritt.md`](fortschritt.md), „Zu tun“).
- Der Abgleich zieht einen Index je Dokument nach — beim Start, alle 30 s, nach jedem eigenen
  Schreibvorgang („Abgleich“). Der Volltextindex braucht deshalb keinen Anstoß.
- Verzeichnisse und Collections tragen in `list` und `read` das Frontmatter ihrer `README.md`
  (Task 015, „Allgemein — lesen“).
- In k-playbook liefert die `README.md` an der Wurzel keine Abschnitte für die Suche, weil ein
  Stichwort-Index im Ranking die Dokumente verdrängte, auf die er zeigt — dasselbe gilt für
  `index.md` und die erzeugte `README.md`.
- k-playbooks Generatoren schreiben Frontmatter nach OKF seit 2026-07-29; `index.md` wurde
  damals bewusst nicht übernommen, `README.md` blieb Einstieg. Das dreht sich jetzt.

## Arten von Index

| Art | heute | Ziel | wer |
|---|---|---|---|
| Volltext mit Ranking | BM25 in k-playbook | FTS5 im Node, beim Abgleich | Kephalaion, Stufe 1 |
| Navigation (was liegt wo) | eine `README.md` über alles aus `/k-docs-index` | `index.md` je Verzeichnis (OKF) | Kephalaion |
| Stichwort A–Z, Frage → Datei | Teil der `README.md` | entfällt | — |
| Facetten `type`, `tags`, `status` | im Frontmatter, ungenutzt | entfallen (2026-11-09) | — |
| Semantisch | nicht gebaut; am Goldset gemessen ohne Gewinn (Task 048, 2026-12-06), über Code für Agenten ohne Gewinn (Task 054, 2026-12-08) | Stufe 5, zurückgestellt | Kephalaion |

## Was OKF festlegt

Open Knowledge Format, Version 0.2,
`github.com/GoogleCloudPlatform/open-knowledge-format`, `SPEC.md`, gelesen am 2026-10-16.

**`index.md` (§8):**

- reservierter Name, klein geschrieben, in jedem Verzeichnis erlaubt, auch an der Wurzel des
  Bundles; optional; kein Concept;
- „enumerates the directory's contents to support progressive disclosure“;
- **kein Frontmatter**, einzige Ausnahme `okf_version` in der `index.md` an der Wurzel (§12);
- Inhalt: „one or more sections, each grouping concepts under a heading“;
- Einträge SOLLEN die `description` aus dem Frontmatter des Ziels tragen;
- Erzeuger dürfen sie generieren, Konsumenten dürfen sie bilden, wenn sie fehlt.

Beispiel der Spezifikation:

```markdown
# Section / Group Heading

* [Title 1](relative-url-1) - short description of item 1
* [Title 2](relative-url-2) - short description of item 2

# Another Section

* [Subdirectory](subdir/) - short description of the subdirectory
```

**`log.md` (§9):** reserviert, auf jeder Ebene erlaubt; Änderungen dieser Ebene, nach Datum
`YYYY-MM-DD` gruppiert, neueste zuerst; Einträge sind Prosa, ein fettes Leitwort
(`**Update**`, `**Creation**`) ist Konvention.

**Concepts (§4.1):** alle anderen `.md`-Dateien. Pflicht nur `type`; empfohlen `title` (sonst
aus dem Dateinamen), `description` (ein Satz), `resource`, `tags`. Fremde Schlüssel erlaubt.

**Links:** relativ wie in Markdown oder mit `/` ab der Wurzel des Bundles — empfohlen, weil
stabil beim Verschieben innerhalb eines Unterverzeichnisses. Konsumenten müssen kaputte Links
hinnehmen.

## Was OKF offen lässt

- **Gruppierung:** welche Überschriften — nach `type`, nach Thema, eine einzige.
- **Reihenfolge** der Einträge.
- **Tiefe:** ob eine `index.md` nur ihre Ebene zeigt. Das Beispiel legt es nahe
  (Unterverzeichnis als ein Eintrag), der Text sagt es nicht.
- **Prosa:** weder erlaubt noch verboten; das Beispiel zeigt nur Überschriften und Listen.
- **Linkform im Index:** das Beispiel relativ, allgemein empfohlen `/`.
- **Eintrag ohne `description`**, Dokument ohne Frontmatter.

Die Übergabe nannte zwei Punkte als Vorgabe, die so nicht in `SPEC.md` stehen: „Prosa unter den
Überschriften erlaubt“ und „eine Ebene je Datei“.

## Abweichung: `README.md`

OKF kennt keine `README.md`; für OKF wäre sie ein Concept und bräuchte `type`. Wir nehmen sie
bewusst hinzu: `docs/README.md` als Anleitung, weil ein Mensch wie eine KI zuerst dort
nachsieht, darunter je Verzeichnis als dessen Beschreibung. Einen `type` trägt sie nicht: Der
Kopf vom 2026-11-09 kennt `type` nicht mehr (siehe „Abweichung: kein `type`“); die Frage, ob
`README.md` für OKF-Leser einen trägt, ist damit erledigt.

## Abweichung: kein `type`

OKF verlangt `type` in jedem Concept (§4.1). Der Kopf vom 2026-11-09 kennt `type` nicht mehr;
die Dokumente unter `docs/` sind damit keine strengen OKF-Concepts. Wir nehmen das hin, weil
weder Index noch Suche `type` brauchen.

## Schreibschutz — was es schon gibt

Zwei Sperren, an zwei Stellen:

- **Nach dem Namen, nur über einen Node.** Die Regel `contract.Rights.MayWrite`
  (`internal/contract/account.go:241`) sperrt `vendor` und alles direkt in `vendor/`
  (`DenyReserved`, `VendorOf` `account.go:168`). Der Hub-Store prüft sie bei jedem Vorgang eines
  Accounts (`internal/hub/store/write.go:242`), bei `rename` alten und neuen Namen; der Node meldet
  danach `writable`, VS Code zeigt die Datei schreibgeschützt. **Der Admin ist davon nicht
  betroffen:** `hub doc put|rm` und `hub import` laufen über `writeDocs`
  (`internal/hub/store/documents.go:202`) ohne `MayWrite` — er schreibt auch direkt in `vendor/`.
- **Die ganze Collection, auch für den Admin.** Eine Collection mit Quelle lehnt `writeDocs` ab
  (`documents.go:211`, `sourceLocked`); allein `fetch` schreibt dort, als `system`.

Für die erzeugten Dateien unter `docs/` heißt das: Die Sperre über den Node ist ein weiterer Fall
in `MayWrite` (eine Funktion wie `VendorOf`, die `docs/README.md` und `docs/**/index.md`
erkennt); für den Admin kommt eine Prüfung in `writeDocs` dazu, wie bei der Quelle. „So wie
`vendor/`“ allein reichte nicht, weil der Admin dort schreiben darf. **Ein Import** (`hub
import`), der eine solche Datei enthält, übergeht sie und nennt sie in seiner Ausgabe; der Neubau
stellt sie her (entschieden in Task 033, Etappe 2). Ablehnen hätte jeden Import eines Verzeichnisses
mit einer alten `index.md` scheitern lassen; übernehmen hätte die Sperre umgangen.

**Kein Verzeichnis namens `index.md` oder `README.md` unter `docs/`** (Task 033, nach einem
Befund des Reviews). Wer `write` hat, konnte ein Dokument wie `docs/index.md/x.md` oder
`docs/a/README.md/b.md` anlegen. Damit war der Name, auf den der Neubau eine Datei legt
(`docs/README.md`, die `index.md` eines Verzeichnisses, die Mahnung), ein Verzeichnis. Der Neubau
der ganzen Collection scheiterte daran (`path_conflict` im Store, über HTTP ein 500), bis jemand
das Dokument entfernte. Seitdem gilt:

- **Ein solcher Name entsteht nicht neu.** `create`, ein `rename` auf ihn (auch jedes Dokument
  eines Verzeichnisses, das umzieht) und `hub doc put` eines neuen Dokuments sind
  `generated_file`, gleich mit welchen Rechten; `hub import` übergeht ihn und nennt ihn. Erkannt
  am Namen (`contract.ReservedDirOf`): ein Pfadteil `index.md` oder `README.md` unter `docs/`,
  der nicht der letzte ist. Der Code ist derselbe wie für die erzeugten Dateien, weil es um
  dieselben Namen geht: Nur das System legt dort etwas an.
- **Ein Bestand blockiert nicht.** Ein Dokument, das schon so heißt, bleibt änderbar und
  löschbar und lässt sich hinaus umbenennen. Der Neubau übergeht es und legt auf den belegten
  Namen keine Datei; dort fehlen `index.md`, Mahnung oder `docs/README.md`, bis es fort ist.
  Alles Übrige baut er wie sonst.

## Unterverzeichnisse und ihre `README.md`

- **Beschreibung im Frontmatter:** `description` (ein Satz, wie OKF), dazu wahlweise `title`. Der
  Text darunter erklärt das Verzeichnis ausführlicher.
- **Wer sie schreibt (2026-11-09):** k-playbook, aus Vorlagen (`defaults/docs/<pfad>/README.md`),
  mit `title` und `description`, ohne `generated`. Die Mahnung bleibt für Verzeichnisse, in die
  niemand eine `README.md` schreibt.
- **Volltext:** Eine von Hand geschriebene `README.md` ist eine gewöhnliche Beschreibung und kommt
  in den Volltextindex. Nicht hinein kommen `index.md`, `docs/README.md` und die Mahnung — sie
  verdrängten im Ranking die Dokumente, auf die sie zeigen (Erfahrung aus k-playbook).
- **Die Mahnung** trägt OKF-gemäß `generated: {by: kephalaion, at: …}` im Frontmatter — für
  Leser. **Erkannt** wird sie an Name und Urheber (2026-11-10): eine `README.md` unterhalb von
  `docs/` (nicht `docs/README.md`), die zuletzt `system` geschrieben hat (`updated_by`). Das
  Frontmatter ließe sich fälschen; den Urheber setzt allein der Hub. Index, Suche und Mensch
  erkennen so, dass sie noch nicht ersetzt wurde.
- **Ersetzen:** Jeder mit `write` ersetzt sie mit `write`, ohne `supersede` — obwohl sie `system`
  gehört (2026-11-10); `create` scheitert am belegten Namen. Danach ist sie eine gewöhnliche
  `README.md` des Users, gleich welches Frontmatter darin steht: Wer sie ersetzt, übernimmt sie
  (`created_by` wird er, auch beim Admin), damit er sie danach wie jedes eigene Dokument mit
  `write` ändert. Nur die Mahnung gilt so; andere Dokumente von `system` (etwa `defaults/` einer
  Collection mit Quelle) bleiben fremd. Wer `supersede` hat, ersetzt sie ebenso.
- **Eine einzelne Mahnung löschen oder umbenennen** (entschieden in Task 033, Etappe 2, im Sinn
  von Entscheidung 18): **Löschen** geht mit demselben Recht wie Ersetzen (`write` oder
  `supersede`); der nächste Neubau legt sie wieder an, wenn die `README.md` weiter fehlt — so
  bleibt Löschen harmlos, und niemand braucht ein Recht über das Ersetzen hinaus. **Umbenennen**
  einer einzelnen Mahnung lehnt der Hub ab (`generated_file`), aus dem Grund von Entscheidung 17:
  Unter einem neuen Namen trüge sie den User in `updated_by` und wäre nicht mehr als Mahnung zu
  erkennen; ein Text „hier fehlt die `README.md`“ an anderer Stelle hätte auch keinen Sinn. Wer
  sie loswerden will, ersetzt oder löscht sie. In einem Verzeichnisvorgang gilt Entscheidung 17:
  `delete` mit `recursive` nimmt sie mit, `rename` entfernt sie.

## Zurückgestellt

Die offenen Fragen sind entschieden (2026-11-09 und 2026-11-10, siehe oben; im Task 033 die
Entscheidungen 1–22). Was bleibt, ist bewusst zurückgestellt:

- **Automatischer Neubau:** wann und wer — im Schreibvorgang des Hubs, danach, oder nie von
  selbst. Bis dahin stößt k-playbook `rebuild_docs` an, nachdem es veröffentlicht hat.
- **`log.md`:** Vorschlag, keine. „Was ist neu“ beantwortet `changes` genauer; eine `log.md` je
  Verzeichnis wäre eine gröbere Fassung davon und änderte sich bei jedem Schreibvorgang mit.
- **Bleve, semantische Suche.** (Deutsch in der Suche entfällt: Die Inhalte sind englisch.)
- **Größe einer `index.md`** (Todo #22): Kephalaion prüft sie vorerst nicht.
- **Gewichte der Suchfelder** im Einzelnen: ~~vorerst nach Entscheidung 12, nachzustellen nach
  Messung~~ — gemessen und gesetzt am 2026-12-05 (Task 046, „Entschieden am 2026-12-05“).
