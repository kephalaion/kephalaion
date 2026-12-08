Kephalaion ist eine geteilte Wissensablage aus Textdokumenten für Menschen, KIs und Projekte. Dieser MCP-Server ist ein Node: ein Dienst, meist auf deinem Rechner, mit einer Kopie (Replica) jedes Hubs, bei dem er eingetragen ist. Der Hub ist der einzige Schreiber.

Suchen: `docs/` einer Collection ist das durchsuchbare Wissen. Konkrete Frage: `search` mit mehreren Formulierungen (queries), immer eine kurze englische, Bezeichner wörtlich extra; die besten Treffer tragen ihren Text, sonst `read` mit section, auch für weitere Abschnitte im Treffer (also). Überblick: `docs/index.md`, neu mit `rebuild_docs`.

Lesen ist lokal, Schreiben geht über den Hub:
- `list`, `read`, `search` und `changes` lesen aus der Replica, auch ohne Netz.
- `create`, `write`, `delete` und `rename` gehen über den Hub. Eigenes steht sofort in der Replica, Änderungen anderer (auch an deinen Rechten) erst nach dem Abgleich.
- `sync` fordert einen Abgleich an und wartet; nur für den Stand von jetzt.

Eine Collection heißt `<hub>:<collection>`, wie `whoami` sie nennt; bei nur einem Hub darf der Hub-Teil fehlen. Ein Dokument ist ein Pfad wie `docs/manual/thema.md` mit fester id und Revision.

Beginne mit `whoami`: je Hub die Anmeldung (`login`), deine Collections mit Rechten, der Stand des Abgleichs. Fehlt dort etwas, behebst du es nicht über MCP, auch nicht mit `sync`; das tut der Mensch auf der Kommandozeile:
- `login` `missing`: am Rechner des Assistenten `kephalaion node account setup` mit Einrichtungstoken vom Admin, für einen schon eingerichteten Account `kephalaion node mcp add`; danach eine neue Sitzung.
- `login` `invalid`: `kephalaion node account list` zeigt, ob das Token beim Hub gilt. Gilt es, holt `kephalaion node sync` am Rechner des Nodes den Stand; sonst neu mit `kephalaion node account setup`.
- `never_synced` (noch keine Replica): `kephalaion node sync` am Rechner des Nodes.
Tokens siehst du nie, frag nicht danach.

Ausführlich: https://github.com/kephalaion/kephalaion, docs/konzept.md, begriffe.md, installation.md.
