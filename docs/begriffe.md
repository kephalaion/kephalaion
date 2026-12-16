# Begriffe

Verbindliche Namen. Begriffe sind englisch — in Code, Konfiguration, Befehlen und Werkzeugen;
die Dokumentation ist vorerst deutsch. Wer einen neuen Begriff braucht, trägt ihn hier ein,
bevor er ihn benutzt.

Ausführlich: [`konzept.md`](konzept.md).

## Programm und Rollen

- **kephalaion** — Produkt, Paket, Binary. Kurzform im Gespräch: Keph.
- **serve** — `kephalaion serve`, der Dienst. Trägt die Rollen, die in der Konfiguration
  stehen: `hub:`, `node:` oder beide in einem Prozess. Keine eigene Rolle und kein eigener
  Eintrag in der config, sondern der eine Aufruf, der nicht endet: Er lauscht je Rolle auf
  ihrem `listen` (MCP für Clients unter `/mcp`, daneben die **account routes**; am Hub-Listener an der Wurzel die **gui** für
  Browser und die **greeting** für alles andere, der Vertrag für Nodes unter **/hub**), nur auf
  Loopback — Nodes anderer Rechner kommen über einen **reverse proxy** (`https`). Als Node
  gleicht er im Hintergrund ab (`sync_interval`); später hält er
  den Index warm. Alle anderen Kommandos sind kurze Aufrufe und arbeiten neben ihm direkt auf
  der Datenbank. Beendet durch SIGINT/SIGTERM, mit Frist; ein laufender Abgleich bricht ab.
- **lock file** (Sperrdatei) — `<db>.lock` neben der Datenbank einer Rolle. `serve` hält darauf
  eine exklusive Sperre (`flock`), solange es läuft; ein zweiter `serve` auf derselben Rolle
  scheitert daran. `status` prüft sie, ohne zu warten, und zeigt, ob `serve` läuft. CLI-Kommandos
  kümmern sich nicht darum — außer **hub reset-id** und **hub restore**, die dieselbe Sperre
  nehmen und deshalb nur bei angehaltenem `serve` laufen, und **hub export**, das sie ohne zu
  warten zu nehmen versucht und danach `serve_stopped` setzt.
- **config** — `~/.config/kephalaion/config.yaml` pro User, `/etc/kephalaion/config.yaml`
  global. Sagt nur, welche Rollen eingerichtet sind, wo ihre Datenbank liegt (`db:`) und wo
  ihr Dienst lauscht (`listen:`). Alles andere steht in der Datenbank der Rolle. Gefunden wird
  sie ohne Angabe: `--config` > `KEPHALAION_CONFIG` > die des Users, wenn es sie gibt > die
  globale, wenn es sie gibt > der Ort des Users (dort legt `init` an); `status` nennt Ort und
  **Quelle** (`--config`, `KEPHALAION_CONFIG`, pro User, global). Die Erweiterung für VS Code
  sucht seit Task 035 genauso (`locateConfig` in `vscode/rules.js`, ohne `--config`).
  `kephalaion config show` zeigt sie samt den `settings` je Rolle.
  - **config set** / **config unset** — `kephalaion config set <rolle> <schlüssel> <wert>`
    setzt einen bekannten Schlüssel der `settings` einer Rolle, nach Prüfung des Werts;
    `config unset <rolle> <schlüssel>` entfernt ihn, dann gilt sein Standard. Unbekannte
    Schlüssel werden abgewiesen. Bisher kennt nur der Node einen: `sync_interval`.
  - **export** — `kephalaion config export`: sichert config, `settings` und lokale Tabellen
    je Rolle als YAML mit einer Fassung des Formats (`format: 4`, darin `tables:`; am Hub
    auch die Accounts samt Rechten), getrennt von den Inhalten; ohne `db_info` und `actions`.
  - **import** — `kephalaion config import <datei>`: schreibt einen Export in bereits
    eingerichtete Rollen und ersetzt dort je Rolle `settings` und lokale Tabellen; ein
    Export im Format 1 ersetzt nur die `settings`, einer vor Format 4 lässt die Accounts. Am
    Hub gleicht er die `SYSTEM:A:`-Zeilen an die Accounts des Exports an, unter einer
    Revision. Die config bleibt unverändert.
- **db address** (db-Adresse) — der Wert von `db:` in der config: `sqlite:///<absoluter
  Pfad>`; `postgres://…` ist vorgesehen.
- **settings** (Einstellungen) — Tabelle `settings (key, value)` in der Datenbank jeder Rolle:
  alles, was nicht in der config steht. Wird mit `config export` gesichert, mit `config set`
  gesetzt.
- **sync_interval** — Schlüssel der `settings` des Nodes: Abstand des Abgleichs im
  Hintergrund, eine Go-Dauer (`30s`, `2m`), mindestens `1s`; `0` schaltet ihn ab, auch den
  beim Start — nicht aber den Abgleich, den ein Schreibvorgang über MCP für seinen Hub
  anstößt. Standard 30 s. `serve` liest ihn je Runde, ein Neustart ist nicht nötig.
- **public_url** — Schlüssel der `settings` des Hubs (Task 034): die Adresse, unter der Nodes
  anderer Rechner den Hub erreichen, `https://<host>[/<präfix>]/hub` (etwa
  `https://vm.example/kephalaion/hub`), geprüft wie `node hub add --address` bei `https`. Steht
  im **setup code**; ohne sie geben `hub node add|token` das Token statt des Codes aus (außer
  mit `--address`). Gesetzt mit `config set hub public_url …`, auf der VM von Ansible.
- **alias** (Schlüssel der Rolle hub) — Schlüssel der `settings` des Hubs (Task 034): der Alias,
  unter dem Nodes diesen Hub eintragen (Namensregel wie ein Hub-Alias am Node, etwa `vm`). Steht
  im **setup code**, damit der Alias überall derselbe ist und die Token-Pfade der Accounts
  (`tokens/<alias>/<account>.token`) stimmen. Ohne ihn verlangt `node setup` `--alias`.
- **db_info** — Tabelle `db_info (key, value)` in der Datenbank jeder Rolle und in jeder
  Replica. Hält die Schemafassung (`schema_version`), die Rolle (`role`: `hub`, `node` oder
  `replica`), die Anlagezeit (`created_at`), am Hub auch die Revision (`revision`), in der
  Replica die `hub_id`, die `entry_id` des Hub-Eintrags und die `generation`. Passt Fassung oder
  Rolle nicht, wird die Datenbank nicht benutzt.
- **init** — `kephalaion hub init`, `kephalaion node init`: richtet eine Rolle ein — Datenbank,
  Schema, Abschnitt in der config. Nur `init` legt eine Datenbank an; einzige Ausnahme ist die
  Replica, die der erste `sync` anlegt. Ohne `--config` und `KEPHALAION_CONFIG` nur pro User:
  Gibt es die globale config, bricht es ab. Nennt am Ende den nächsten Schritt, den Dienst;
  einrichten tut es ihn nicht.
- **status** — `kephalaion status`: welche config gilt und woher, ob der Dienst eingerichtet
  ist und läuft (Zeile `Dienst:`), welche Rollen eingerichtet sind, wo ihre Datenbank liegt,
  welche Verbindungen bestehen; am Node je Hub der Stand des Abgleichs aus `hub_sync`. Am Node
  seit Task 035 außerdem `Antwort:` (eine Probe ohne Token an `http://<listen>/mcp`, Frist 3 s)
  und je Token-Datei des aufrufenden Users `Anmeldung: <hub>/<account> …`, geprüft über die
  **account routes** wie `node account list` (Frist 5 s je Datei; ohne Antwort des Nodes keine
  Anfrage mit Token, `nicht geprüft`) — pro User wie global, nur Information. Exit 1,
  wenn eine Datenbank fehlt oder nicht passt oder es die config des Users und die globale
  nebeneinander gibt (zwei Arten auf einem Rechner); bei der globalen config ohne Leserecht
  auf die Datenbanken nur ein Hinweis, Exit 0. Fehlen die Datenbankdatei einer Rolle **und**
  ihr Verzeichnis, heißt die Rolle **läuft nicht hier** (Task 037): ein **pure client**, kein
  Fehler — der Node mit `Antwort:` und `Anmeldung:`, der Hub ohne beides. Fehlt nur die Datei,
  bleibt es ein Fehler.
- **pure client** (reiner Client, Task 037) — ein Rechner, der die config eines anderen liest
  und dessen Node erreicht, ohne selbst eine Rolle zu tragen: etwa ein **devcontainer** mit der
  eingebundenen config des Hosts, dessen `127.0.0.1:7433` über einen Weiterleiter beim Node des
  Hosts ankommt. `status` meldet dort **läuft nicht hier**; `node sync` fordert den Abgleich
  dort beim Node an, statt `node.db` zu öffnen (**on-demand sync**, Task 042) — nach derselben
  Erkennung wie `status`. Grenze: Ein ganz gelöschtes
  Datenverzeichnis auf einem eingerichteten Rechner sieht genauso aus. Nicht zu verwechseln mit
  einem Client ohne eigenen Node, der einen Node auf einem anderen Rechner über `https` nutzt
  (`installation.md`, „Ein Client ohne eigenen Node“).
- **client** (MCP-Client) — was per MCP mit dem Node redet: Claude Code, Cursor, OpenCode,
  k-playbook. Für ihn ist der Node der MCP-Server. Die KI im Client sieht Name und Token nicht.
- **header** (Header-Paar) — wie ein Client sich am Node anmeldet, je Hub ein Paar:
  `X-Keph-Account-<alias>` und `X-Keph-Token-<alias>`, eingetragen in seiner MCP-Konfiguration.
  Header-Namen zählen ohne Groß- und Kleinschreibung; der Alias ist der Rest des Namens nach
  dem Präfix, klein geschrieben. Der Node prüft das Paar bei jeder Anfrage gegen die
  `SYSTEM:A:`-Zeilen der Replica dieses Hubs, ohne Cache — über alle Hubs in einem Schritt
  (`mcpnode.Authenticate`), auf dem jedes Werkzeug aufsetzt. Zum Hub meldet sich der Node selbst
  mit `X-Keph-Node` und `Authorization: Bearer <token>`.
- **node** (Knoten) — Rolle, Abschnitt `node:`. Einmal je Rechner. MCP-Server über HTTP
  für Clients, Client eines oder mehrerer Hubs. Hält Replica, Index, Suche,
  Revisionen.
- **hub** (Zentrale) — Rolle, Abschnitt `hub:`. Einmal je Installation. Hält Store, Journal,
  Accounts, Token. Einziger Schreiber. Kein MCP, sucht nicht. Eigene Datenbank, getrennt von
  der Replica eines Nodes im selben Prozess.
- **transport** — wie ein Node einen Hub erreicht: `https` (zu einem anderen Rechner, TLS bis
  zum Reverse-Proxy vor dem Hub), `ssh` (dasselbe HTTP, getunnelt; noch nicht gebaut) oder
  `local` (Funktionsaufruf im selben Prozess, mit denselben Prüfungen). Dazu `http` ohne TLS,
  nur für `localhost` — zum Testen des HTTP-Wegs auf einem Rechner; Adresse
  `http://localhost:7434/hub` (der Vertrag liegt unter **/hub**).
- **https** — Transport zu einem Hub auf einem anderen Rechner: `--address
  https://<host>[:<port>]/<präfix>/hub`, etwa `https://<name>/kephalaion/hub`; der Pfad ist
  ein Präfix, die Vorgänge liegen unter `<adresse>/v1/…`: Der Proxy nimmt seinen Anteil
  (`/kephalaion`) weg, der Hub-Listener bedient `/hub/v1/…`. Der Node prüft das
  Zertifikat gegen die System-Roots oder, mit
  `--ca-file`, gegen die **ca** des Eintrags; TLS mindestens 1.2, HTTP/1.1, kein
  Client-Zertifikat — die Identität bleibt das Token. Scheitert die Prüfung, geht kein Token
  hinaus; der Abgleich hält das als `unreachable` fest, `node hub check` nennt den Grund.
- **ca** — bei `https` die Zertifizierungsstelle, gegen die der Node das Zertifikat des Hubs
  prüft: ein oder mehrere Zertifikate als PEM, mit `node hub add|set --ca-file <pfad>`
  gelesen und als Text in `node.db` (`hubs.ca`) abgelegt, nicht als Pfad — der Node läuft
  global unter einem anderen User als der Verwalter. Leer heißt System-Roots (ein öffentlich
  gültiges Zertifikat, etwa von Let's Encrypt). Ein Wechsel des Transports verwirft sie;
  `show` nennt Subject, Gültigkeit und SHA-256-Fingerabdruck, `list` „ja“ oder „–“; im Export
  ab Format 7.
- **reverse proxy** — der Dienst vor dem Hub auf dessen Rechner (Caddy), der nach außen TLS
  spricht und `/kephalaion/hub/*` an den Hub auf Loopback weiterreicht — nur seinen Präfix
  nimmt er weg (`uri strip_prefix /kephalaion`) —, mit `Host` auf dessen
  Loopback-Adresse gesetzt (`header_up Host {upstream_hostport}`). Der Hub bleibt unverändert
  und lauscht weiter nur auf Loopback; Zertifikat, ACME und Härtung liegen beim Proxy. Im
  Log des Hubs steht die Adresse des Aufrufers als `via` (aus `X-Forwarded-For`). Aufbau in
  [`installation.md`](installation.md).
- **node address** (Adresse des Nodes) — wie ein Client auf der Kommandozeile den Node nennt
  (`--node` bei `node dir`, `node mcp add|status` und `node account setup|list`): die Basis ohne
  `/mcp`, angehängt wird `/mcp` bzw. der Pfad einer der **account routes**. Lokal `http://127.0.0.1:7433` (aus `listen`), über einen Proxy
  `https://<name>/<präfix>`, etwa `https://<name>/kephalaion` (Task 023). `http` nur zu diesem
  Rechner (`localhost`, `127.0.0.1`, `[::1]`) und zu `host.docker.internal`, alles andere nur
  `https` — sonst gingen Tokens im Klartext übers Netz; keine Query, kein User, keiner
  Weiterleitung folgen. Bei `https` prüft die Kommandozeile das Zertifikat gegen die
  System-Roots oder die CA aus `--ca-file`, TLS mindestens 1.2. Vor dem ersten Token fragt sie
  den Node mit `initialize` ohne Token an; antwortet statt seiner der Proxy (401, Weiterleitung,
  HTML), heißt das „Präfix falsch oder Anmeldung des Proxys“. **Entfernt** (remote) ist jede
  Adresse außer `http` zu Loopback — also `https` und `http://host.docker.internal`; für einen
  **entry** mit entfernter Adresse gilt die Wahl der Hubs (**--hub**).
- **via proxy** (über den Proxy) — eine Anfrage an `/mcp` oder eine der **account routes**, die
  den Header `X-Forwarded-For` trägt; daran erkennt der Node, dass sie über einen **reverse
  proxy** kam (Task 023). Kein zweiter Listener, keine Einstellung. Voraussetzung: Der Proxy setzt den Header selbst und
  verwirft einen mitgeschickten — Caddy tut beides von sich aus; hinter einem Proxy ohne ihn
  sähe jede Anfrage lokal aus. Ohne gültige Anmeldung an mindestens einem Hub ist die Antwort
  dann **hidden**; lokal (ohne den Header) bleibt alles, wie es war.
- **hidden** (verdeckt) — die Antwort des Nodes auf eine Anfrage **via proxy** ohne gültige
  Anmeldung an einem seiner Hubs: keine Version (`initialize` nennt in `serverInfo` eine leere
  Version), kein `update`, keine Namen von Node und Hubs — in keinem Werkzeug, keinem
  Fehlertext und keinem Feld wie `unreadable_hubs`. Der Node antwortet, als hätte er keinen
  Hub-Eintrag: Eine Adresse ohne Hub-Teil ist „an keinem Hub gültig angemeldet“, eine mit
  Hub-Teil „nicht lesbar“ — gleich, ob es den Hub gibt. `whoami` trägt dann `hidden: true`, leere
  `hubs` und `unknown_hubs` und einen Satz zur Anmeldung. Mit gültiger Anmeldung an mindestens
  einem Hub antwortet der Node wie lokal, auch zu den übrigen Hubs. An den **account routes**
  ist verdeckt die eine Antwort für „vom Hub abgelehnt“, „Hub dem Node unbekannt“ und „der Hub
  nimmt den Node nicht an“: 403 `account_unauthenticated` mit `hidden: true`, ohne Namen.
- **login=invalid** (Fehlversuch) — Vermerk in der Logzeile einer Anfrage an `/mcp` mit
  mindestens einem ungültigen Header-Paar (falsches Token; unbekannter oder gesperrter
  Account; ein Header des Paars fehlt; der Node hat den Hub noch nie abgeglichen) und einer
  Anfrage an eine der **account routes**, deren Token der Hub ablehnt (`rotate`:
  `account_unauthenticated`, `whoami`: `valid` falsch). Er steht direkt hinter `via` bzw. der
  Dauer, vor allen Namen, und zählt je Anfrage einmal, gleich wie viele Paare ungültig sind.
  Eine Anfrage ohne Header-Paar (etwa `initialize` ohne Token) und eine mit Paaren nur zu
  Aliasen, die der Node nicht kennt, tragen ihn nicht — an den **account routes** ebenso wenig
  ein unbekannter Alias und ein Hub, der nicht erreicht wurde. Auf dem Rechner des Proxys zählt
  eine fail2ban-Jail die Zeilen mit `via` und `login=invalid` im Journal des Dienstes
  ([`installation.md`](installation.md)); der Node selbst antwortet nie 401. **Seit Task 025**
  zählt die Jail im Log des Proxys (**X-Keph-Login**); `login=invalid` im Log des Nodes bleibt zur
  Diagnose.
- **X-Keph-Login** (Antwort-Header, Task 025) — der Header `X-Keph-Login: invalid`, den der Node auf
  eine Anfrage **via proxy** an `/mcp` oder eine der **account routes** setzt, die ein Fehlversuch
  ist (**login=invalid**: mindestens ein ungültiges Header-Paar zu einem Alias, den der Node kennt —
  auch neben einem gültigen; an den **account routes** ein vom Hub abgelehntes Token). Keine Anfrage
  ohne Paar, keine mit Paaren nur zu unbekannten Aliasen und keine lokale (ohne `X-Forwarded-For`)
  trägt ihn; ein anderer Wert als `invalid` kommt nicht vor. Der Proxy schreibt ihn mit der Adresse
  der TCP-Verbindung in sein Zugriffslog (Caddy: `log_append keph_login
  {http.reverse_proxy.header.X-Keph-Login}` als Feld `keph_login`) und nimmt ihn aus der Antwort
  (`header_down -X-Keph-Login`): Der Client sieht ihn nie, und ein Fremder erfährt an der Antwort
  nicht, welche Aliase der Node kennt. Darauf zählt die Jail (`kephalaion-mcp`,
  [`installation.md`](installation.md), „Fehlversuche“) — mit der echten Adresse statt mit `via`,
  das ein lokaler Prozess fälschen konnte.
- **account routes** (Weg für Accounts) — die zwei Routen am Node-Listener neben `/mcp` (Task
  028), über die ein Client ohne Zugriff auf die Datenbank des Nodes das Token eines Accounts
  rotieren und prüfen lässt — für **node account setup** und **node account list**. Kein MCP:
  je Vorgang genau eine HTTP-Anfrage und eine Logzeile. Beide nehmen Account und Token im
  Header-Paar genau eines Hubs (`X-Keph-Account-<alias>`, `X-Keph-Token-<alias>`), antworten
  mit JSON und nie mit einem Token; es entscheidet der Hub, ohne Vorprüfung gegen die Replica —
  so gelten sie auch für einen Account, den der Node noch nicht abgeglichen hat.
  - **/account/rotate** — `POST`, Body `{"new_hash": "<sha256 des neuen Tokens, hex>"}`: Der
    Node ruft `rotate` über seinen Hub-Eintrag (er ist der **carrier**), schreibt die
    Account-Zeilen in seine Replica und antwortet mit Hub, Account, User und Collections. Das
    neue Token erzeugt der Client; zum Node und zum Hub geht nur sein Hash.
  - **/account/check** — `POST` ohne Body: Der Node fragt den Hub (`whoami` mit Account-Teil)
    und antwortet bei gültigem Token mit Hub, Account, User und Collections.
  - Fehler als `{"code": …, "message": …}`: `invalid` (400; 405 für anderes als `POST`),
    `account_unauthenticated` (403, vom Hub abgelehnt: ein Fehlversuch, **login=invalid**),
    `unknown_hub` (403, der Node hat keinen Eintrag mit dem Alias), `hub_refused` (502, der Hub
    nimmt den Node nicht an), `no_shared_collection` (409, nur `rotate`), `unreachable` (503,
    Hub nicht erreicht: nichts geändert bzw. **nicht geprüft**), `outcome_unknown` (504, nur
    `rotate`: abgeschickt, Ausgang unklar), `internal` (500, Fehler des Nodes, nichts
    abgeschickt). **Via proxy** ohne gültige Anmeldung sind `account_unauthenticated`,
    `unknown_hub` und `hub_refused` dieselbe Antwort (403 `account_unauthenticated`, `hidden:
    true`, ohne Namen); `unreachable`, `outcome_unknown` und `internal` bleiben eigene Codes,
    ohne Version und ohne Namen. Nach außen reicht der Proxy genau `/kephalaion/account/rotate`
    und `/kephalaion/account/check` durch, wie `/kephalaion/mcp`. Nie ein 3xx; jeder andere Pfad
    am Node-Listener ist 404.
- **/hub** (Hub-Pfad) — der Ort des Vertrags am Hub-Listener von `serve`: `POST
  /hub/v1/<vorgang>`. Die Adresse eines **hub entry** endet darauf (`http://localhost:7434/hub`,
  hinter einem Proxy `https://<name>/kephalaion/hub`), der Client hängt `/v1/<vorgang>` an;
  `hub init` und `status` nennen sie. `GET /hub` und `/hub/` selbst antworten mit einer Zeile
  Text ohne Version („Kephalaion Hub. Nodes: POST /hub/v1/<vorgang>“) — diese Route liegt nach
  außen ohne Anmeldung. `/v1/…` an der Wurzel (die alte Form ohne `/hub`) ist 404 ohne
  Vertragsform mit dem Hinweis auf `/hub`; `check` gibt ihn weiter, und bei `rotate` und
  den Schreibvorgängen gilt so ein 404 als „nicht erreicht“ (nichts geschehen).
- **greeting** (Begrüßung) — die Antwort des Hub-Listeners an seiner Wurzel (`GET /`, auch
  `HEAD`), wenn `Accept` kein `text/html` nennt: eine kurze Textnachricht mit Name, Rolle und
  Version („Kephalaion <version>, Rolle hub. Der Hub antwortet unter /hub/v1/<vorgang>.“),
  `text/plain`, `Cache-Control: no-store`, `Vary: Accept`, kein HTML, keine Links, nie eine
  Umleitung — ein Lebenszeichen für `curl`. Nennt `Accept` `text/html` (ein Browser), kommt an
  derselben Stelle die **gui**. Hinter einem Proxy liegt sie unter dessen Präfix
  (`/kephalaion/`) und gehört hinter eine Anmeldung, weil sie die Version nennt; alles andere
  an der Wurzel ist 404 `text/plain` („unbekannter Pfad“), auch ein Pfad mit `//`, `.` oder
  `..`, den `ServeMux` sonst umleitete.
- **gui** (Weboberfläche) — die Seite des Hub-Listeners für Browser: an seiner Wurzel (`GET
  /` mit `text/html` in `Accept`), ihre Teile unter `/gui/` (`gui/app.js`, `gui/style.css`,
  `gui/icon.svg`, die Eingänge **gui/api/user** und **gui/api/users**). Sie zeigt dem
  **viewer** — dem User, mit dem der Browser am Proxy angemeldet ist — alle Accounts seines
  Users: Name, Beschreibung, Status (gesperrt: die Rechte ruhen) und je Collection Rechte,
  Scopes `vendor/<name>` und Verzeichnis-Scopes (`dir <pfad>/`). Einem **gui admin** zeigt sie
  zuerst die Liste aller Accounts, nach User geordnet; ein Klick auf einen User zeigt dessen
  Ansicht, „Alle Accounts“ führt zurück — innerhalb der Seite, die Adresse bleibt (Task 029).
  Ein Token fragt sie nicht ab, zeigt und überträgt keins (Task 026; bis dahin fragte sie
  Account und **account token** ab). Kein Teil des Vertrags, nur lesen, keine Verwaltung (die
  bleibt in der CLI).
  Nur relative Pfade, nie eine Umleitung: Hinter einem Proxy liegt sie unter dessen Präfix
  (`https://<name>/kephalaion/`) und hinter dessen Anmeldung, aus der sie den **viewer**
  kennt. Ohne Proxy (Browser auf `http://localhost:7434/`) setzt niemand `X-User`: Die Seite
  zeigt dann nur „keine Anmeldung des Proxys“. `/gui` und `/gui/` selbst und alles andere
  darunter sind 404 `text/plain`. Nur am Hub-Listener; der Node-Listener (`/mcp`) hat keine.
- **viewer** (angemeldeter User) — der User, mit dem ein Browser an der Anmeldung des Proxys
  angemeldet ist, für die **gui**: der Wert von genau einem Header `X-User`, den Caddy aus der
  Antwort von authproxy in die Anfrage an den Hub kopiert (`forward_auth … copy_headers`;
  einen `X-User` des Browsers entfernt Caddy vorher). Benutzer im authproxy und **user** am Hub
  sind über den gleichen Namen verbunden — Konvention, keine Verknüpfung. Fehlt der Header,
  ist er leer oder steht er mehrfach da, ist niemand angemeldet; ist der Wert am Hub kein
  gültiger User-Name (etwa `admin`), auch nicht. Wem der Hub `X-User` glaubt, entscheidet eine
  Stelle (`gui.Viewer`, gebaut in `hubViewer`), vorerst jedem: Ein Prozess auf dem Rechner des
  Hubs kann ihn auf Loopback selbst setzen und Accounts und Rechte eines beliebigen Users
  sehen, keine Tokens. Der **viewer** ist keine Anmeldung im Vertrag und gibt kein Recht außer
  dieser Leseansicht. `gui.Viewer` meldet zum User auch, ob er **gui admin** ist.
- **gui admin** (Admin der Weboberfläche) — ein **viewer**, dessen Anfrage genau einen Header
  `X-User-Roles` trägt, der unter seinen durch Komma getrennten Einträgen genau
  `kephalaion.admin` enthält (Leerraum um einen Eintrag zählt nicht, Groß- und Kleinschreibung
  zählt; Task 029). Den Header setzt authproxy aus den Rollen des Benutzers im Portal (dort
  vergeben), Caddy kopiert ihn wie `X-User` per `copy_headers` und entfernt vorher jeden
  `X-User-Roles` des Browsers (`request_header -X-User*`). Andere Rollen machen niemanden zum
  **gui admin**, auch `authproxy.admin` nicht; zweimal der Header, ein Teiltreffer
  (`kephalaion.admins`) oder kein gültiger **viewer**: kein **gui admin**. Er sieht in der
  **gui** die Accounts aller User und darf in **gui/api/user** jeden `name` abfragen — lesen,
  nie verwalten, nie ein Token. Entscheidet dieselbe Stelle wie den **viewer** (`gui.Viewer`,
  gebaut in `hubViewer`), mit derselben Grenze: Wer den Port des Hubs erreicht, kann auch
  `X-User-Roles` selbst setzen. Nicht zu verwechseln mit **admin**, dem reservierten Namen, unter
  dem die CLI am Hub handelt: Der **gui admin** ist ein gewöhnlicher **user** mit einer Rolle am
  Proxy und schreibt nichts.
- **gui/api/user** — der Eingang der **gui**, `GET /gui/api/user` (auch `HEAD`) am
  Hub-Listener: kein Vorgang des Vertrags, keine Fassung, ohne Token. Nennt `viewer`, `admin`
  (ob der **viewer** **gui admin** ist), `user` und `accounts` nach Name, je Account `name`,
  `description`, `locked` und `collections` nach Name mit `description` und `rights`
  (`write`, `supersede`, `vendor`, `dirs`; Listen immer da); ein User ohne Account ist eine
  leere Liste. Query höchstens ein `name` (sonst 400 `invalid`): ohne ihn der **viewer**. Ein
  anderer — auch ein leeres `name=` — ist 403 `forbidden`, außer für einen **gui admin**: Er
  darf jeden `name` abfragen; ist der kein gültiger User-Name (auch leer), 400 `invalid`, ein
  gültiger ohne Account 200 mit leerer Liste (Task 029). Ohne **viewer** 403
  `unauthenticated`, mit einem Namen, der am Hub kein User sein kann, 403 `invalid_user`; nie
  401. Ins Log `viewer`, `admin` und `user`, nie Token oder Hash.
- **gui/api/users** — der Eingang der **gui** für die Liste aller Accounts, `GET
  /gui/api/users` (auch `HEAD`, sonst 405) am Hub-Listener, nur für einen **gui admin** (Task
  029): kein Vorgang des Vertrags, ohne Token. Nennt `viewer`, `admin` und `users` nach Name,
  je User `name` und `accounts` nach Name, je Account `name`, `locked` und `collections` (die
  Namen; bei einem gesperrten Account die gemerkten). Nur User mit mindestens einem Account —
  eine eigene Tabelle der User gibt es nicht. Ohne **viewer** 403 `unauthenticated`, mit
  ungültigem User 403 `invalid_user`, ohne die Rolle 403 `forbidden`; nie 401, nie Hash oder
  Token; 500 `internal` mit der Einzelheit nur im Log. Ins Log `viewer` und `admin`.
- **bridge** (Brücke) — *zurückgestellt.* Wäre der Prozess, den ein Client über stdio
  startet, und reichte an den Node weiter. Nur falls ein Client zwingend stdio braucht.
- **devcontainer** — ein Container für die Entwicklung (VS Code Dev Containers). Zwei Wege:
  am Node außerhalb des Containers (dem des Hosts; im Container nur das Binary als
  Kommandozeile für `node dir`, config und `tokens/` des Hosts nur lesbar eingebunden) oder mit
  eigenem Node, der über `ssh` mit dem Hub abgleicht. *Noch nicht gebaut*; die Einzelheiten
  entstehen im Projekt mit dem Devcontainer (`konzept.md`, „Devcontainer“).
- **node mcp** — `kephalaion node mcp add|remove|status|headers` (Task 022): trägt den Node
  bei den KI-Assistenten des Users als MCP-Server ein, entfernt ihn und zeigt den Stand je
  Assistent — auf User-Ebene, ein **entry** `kephalaion` für alle Hubs, möglichst über das
  eigene Kommando des Assistenten, das Token nie im Klartext (`konzept.md`, „Installation und
  Betrieb“; `installation.md`, „Bei den Assistenten anmelden“). Optionen von `add`, `remove` und
  `status`: **--assistant**; von `add` dazu **--account**, `--dry-run` (nur melden, was
  geschähe) und **--auto**; von `add` und `status` dazu `--node <url>` (eine **node address**
  statt `listen` der config, auch ohne eigene config; zuerst wird der Node ohne Token geprüft,
  scheitert das, schreibt `add` nichts), `--ca-file` (nur für diese Prüfung) und **--hub**
  (Task 023). Exit 0 fertig, 1 Fehler bei einem Assistenten, ein übergangener Hub oder ein
  Node, der nicht wie erwartet antwortet, 2 falscher Aufruf.
- **assistant** (Assistent) — ein KI-Assistent des Users, bei dem `node mcp` den Node einträgt.
  Die Werte von **--assistant**: `claude` (Claude Code), `opencode` (OpenCode), `codex` (Codex
  CLI), `vscode` (VS Code mit Copilot — dort trägt `node mcp` nichts ein, das macht die
  Erweiterung für VS Code). Gefunden über `PATH`; ein nicht gefundener wird übergangen und
  genannt.
- **--assistant** — `--assistant <name>`, wiederholbar: beschränkt `node mcp add|remove|status`
  auf die genannten Assistenten; ohne Angabe alle gefundenen.
- **entry** (Eintrag) — der Eintrag `kephalaion` in der Konfiguration eines Assistenten auf
  User-Ebene: die Adresse des Nodes (`http://<listen>/mcp`) und, wie die Header-Paare entstehen
  — bei Claude Code und Codex über den **headers helper**, bei OpenCode als Verweis auf die
  Token-Dateien (`{file:…}`). `status` nennt je Assistent einen Zustand: **eingetragen**,
  **fehlt** oder **weicht ab** (ein Eintrag, den `add` ändern würde: andere Adresse, anderer
  Helfer, fremder Inhalt); bei `vscode` „über die Erweiterung“.
- **headers helper** (Helfer) — die Kommandozeile, die ein Assistent bei jeder Verbindung
  aufruft, um die Header-Paare zu bekommen: `<absoluter Pfad>/kephalaion node mcp headers
  --tokens-dir <pfad> [--hub <alias>]… [--account <hub>=<account>]…` — `--account` nur für
  eine ausdrückliche Wahl (Task 037); alle übrigen Hubs löst der Helfer bei jeder Verbindung
  über den **default account** bzw. die einzige Token-Datei auf. `node mcp headers` gibt
  die Header-Paare aller Hubs mit Token-Datei (mit **--hub** nur dieser) als ein JSON-Objekt aus (`{"X-Keph-Account-<alias>":"…",
  "X-Keph-Token-<alias>":"…"}`), ohne Token-Datei `{}`. Es ist die einzige Ausgabe mit Token:
  nur, wenn die Standardausgabe kein Terminal ist. Außer im Terminal und bei falschem Aufruf
  endet es mit Exit 0 und gültigem JSON; ein Hub ohne eindeutiges, lesbares Token fehlt im
  Objekt, mit einer Meldung ohne Token auf stderr.
- **--tokens-dir** — `node mcp headers --tokens-dir <pfad>`: das Verzeichnis der Token-Dateien
  (`<pfad>/<hub>/<account>.token`); ohne Angabe `tokens/` neben der config des Users. Der
  **headers helper** nennt es ausdrücklich, weil ein Assistent ihn mit anderer Umgebung
  aufruft (Codex ohne `XDG_CONFIG_HOME`).
- **--account** (bei `node mcp`) — `--account <hub>=<account>`, wiederholbar: die ausdrückliche
  Wahl des Accounts je Hub, vor dem **default account** (Task 037). `add` schreibt nur sie in
  den Eintrag, und sie bleibt bei weiteren `add`, solange ihre Datei liegt; aus den Einträgen
  anderer Assistenten wird keine Wahl übernommen. Ein Hub ohne Wahl, ohne Standard und mit
  mehreren Token-Dateien wird übergangen und genannt. Bei OpenCode steht der Account immer fest
  im Eintrag; `add` ohne `--account` lässt ihn stehen, solange seine Token-Datei existiert. (Bei
  `node dir` nennt `--account <name>` den Account vor dem Standard, bei `node whoami` nur den
  Account; bei `node client` ist es die Überschreibung des Clients, ohne Rückfall.)
- **--hub** (Wahl der Hubs) — bei `node mcp add|status --node <url>`: `--hub <alias>`,
  wiederholbar, nennt die Hubs, deren Header-Paare an einen Node mit **entfernter** Adresse
  gehen (Task 023); `<alias>` ist der Hub-Eintrag am entfernten Node, und so heißt auch das
  Verzeichnis unter `tokens/`. Die Wahl steht fest im **entry** — im **headers helper** als
  `--hub <alias>`, bei OpenCode als Verweise nur auf ihre Token-Dateien —, nie dynamisch: Ein
  Hub, der später unter `tokens/` hinzukommt, geht nicht mit. Ohne `--hub` nimmt `add` den Hub
  nur, wenn unter `tokens/` genau einer liegt; sonst bricht es ab und schreibt nichts (Exit 2),
  auch mit eigenem Node. Bei einer lokalen Adresse gibt es keine Wahl (alle Hubs mit
  Token-Datei, Task 022). `node mcp headers --hub <alias>` gibt nur die Paare dieser Hubs aus.
  Das Gegenstück der Erweiterung für VS Code ist **kephalaion.hubs**. (Bei `node whoami`
  beschränkt `--hub` nur die Anzeige.)
- **--auto** (automatischer Anstoß) — `node mcp add --auto`: der Aufruf aus `install.sh`;
  dieselbe Regel gilt nach `node account rotate` und `check` und nach `node account setup` mit
  dem Node aus der config. Er ändert nur Assistenten, die
  schon einen Eintrag `kephalaion` haben; hat noch keiner der gefundenen einen, trägt er wie
  `add` bei allen gefundenen ein. Ohne Node in der config endet er ohne Meldung mit Exit 0.
- **default account** (Standard-Account, Task 037) — je Rechner und Hub der Account, den alle
  Clients ohne eigene Wahl nehmen: die Datei `tokens/<hub>/default` neben den Token-Dateien, nur
  der Name und eine Zeilenschaltung, `0600`, nie ein Token, atomar geschrieben. **Reihenfolge der
  Wahl** in jedem Client: (1) die eigene Überschreibung (`--account` an `node mcp add|headers`,
  `node dir` und **node client**, `kephalaion.accounts` in VS Code), (2) der Standard, (3) die
  einzige Token-Datei; sonst **Wahl fehlt**, mit den Kandidaten. Ein Standard ohne Token-Datei
  ergibt einen Hinweis, dann greift die nächste Regel. Gesetzt mit **node account default**,
  beim ersten Account eines Hubs von **node account setup**; **node account list** markiert ihn
  (Spalte `STANDARD`, im JSON `default`). Nicht in der config: Die beschreibt die Installation,
  `tokens/` gibt es bei beiden Arten und im **devcontainer**.
- **node account default** — `kephalaion node account default <hub> [<account> | --unset]`
  (Task 037): ohne Account zeigen, mit Account setzen (er braucht eine Token-Datei), mit
  `--unset` entfernen. Nach dem Setzen mit eigenem Node wie **--auto**; ein OpenCode-Eintrag, der
  den bisherigen Standard trägt (gab es keinen: die bisher einzige Token-Datei), folgt dem neuen,
  einer mit anderem Account bleibt als ausdrückliche Wahl. Genannt wird jeder Eintrag, dessen
  ausdrückliche Wahl vom neuen Standard abweicht. Ohne eigenen Node kein `add`: Claude Code und
  Codex folgen dem Standard über den **headers helper**, für OpenCode nennt es den Weg mit
  `--node`. Exit 0, 1 (keine Token-Datei, nicht schreibbar), 2 (falscher Aufruf).
- **node client** (Auskunft für Clients, Task 037) — `kephalaion node client [--json] [--format
  <n>] [--no-probe] [--config pfad] [--hub <alias>]… [--account <hub>=<account>]…`: sagt Clients
  außerhalb dieses Repos (etwa k-playbook), welche config gilt (`path`, `source`
  `flag|env|user|system|none`, `exists`, `problem`), wo der **lokale** Node lauscht (`listen`,
  `url`, `source` `config|default`, `reachable` aus einer Probe ohne Token, `version`) und
  welcher Account je Hub gilt (`account`, `choice` `override|default|only|missing`, `tokenFile`,
  `candidates`, `pending`, `notes`) — dieselbe Suche und Reihenfolge der Wahl wie in der CLI.
  Mit `--json` genau ein Objekt auf stdout, versioniert über `format` (eine höhere Fassung nur,
  wenn ein Feld umbenannt oder entfernt wird oder sich eine Bedeutung ändert; Clients rufen mit
  `--format <n>` und übergehen unbekannte Felder). Öffnet keine Datenbank, schickt keine Anfrage
  mit Token, nennt kein Token. Exit 0, sobald die Auskunft entstand; 2 bei falschem Aufruf, auch
  einem unbekannten `--format` (`installation.md`, „Auskunft für Clients“).
- **kephalaion.nodeUrl** — Einstellung der Erweiterung für VS Code: die Adresse des Nodes als
  **node address** (Basis ohne `/mcp`), leer `listen` der config. Seit 0.0.7 (Task 023)
  geprüft wie `--node`: `http` nur zu Loopback und `host.docker.internal`, sonst `https`;
  eine Antwort des Proxys (401, Weiterleitung, HTML) heißt „Präfix falsch oder Anmeldung des
  Proxys“, einer Weiterleitung folgt sie nicht.
- **kephalaion.hubs** — Einstellung der Erweiterung für VS Code (Liste von Aliasen, Vorgabe
  leer): die Wahl der Hubs für eine entfernte **kephalaion.nodeUrl** wie **--hub** — nur ihre
  Header-Paare gehen an den Node, im Dateisystem wie im MCP-Server für Copilot, fest, auch
  wenn später ein Hub unter `tokens/` hinzukommt. Leer nur, wenn unter `tokens/` genau ein Hub
  liegt; sonst schickt die Erweiterung nichts und meldet den MCP-Server nicht. Für die lokale
  Adresse ohne Belang.
- **kephalaion.mcpServer.enabled** — Einstellung der Erweiterung für VS Code (Vorgabe `true`):
  Die Erweiterung meldet den Node als MCP-Server „Kephalaion“ für Copilot
  (`vscode.lm.registerMcpServerDefinitionProvider`, Anbieter `kephalaion.node`), mit Adresse
  und Header-Paaren wie `node mcp headers`; das Token setzt sie erst beim Start des Servers ein
  (`resolveMcpServerDefinition`), nie in die gemeldete Definition, die VS Code zwischenspeichert.
  `false` schaltet das ab.
- **collection tree** (Baumansicht „Kephalaion“, Task 043) — der Abschnitt „Kephalaion“ im
  Explorer von VS Code (View `kephalaion.collections`): oben die gezeigten Collections als
  Knoten `<hub>:<collection>`, darunter Verzeichnisse und Dokumente. Er liest und schreibt über
  den FileSystemProvider und die `keph://`-URIs; seit Task 044 ist er der einzige Weg zu den
  Collections, Workspace-Ordner hängt die Erweiterung nicht mehr ein. Welche Collections er
  zeigt, sagt **kephalaion.collections**.
- **kephalaion.collections** — Einstellung der Erweiterung für VS Code (Liste von
  `<hub>:<collection>`, ohne Vorgabe): die Collections im **collection tree**, in dieser
  Reihenfolge. Ungesetzt (auf keiner Ebene) zeigt der Baum seit Task 045 die **project
  collection** jedes Projektordners, ohne eine keine (bis dahin alle lesbaren Collections der
  genutzten Hubs). Gesetzt auch leer, und dann geht sie vor; eine Adresse, die `whoami` nicht
  als lesbar meldet, erscheint als Knoten mit Hinweis. Geschrieben von „Kephalaion: Collection
  im Baum zeigen“ und „… aus dem Baum nehmen“ — ungesetzt von den gezeigten aus — und beim
  Herausnehmen eines `keph://`-Ordners, dessen Collection nicht gezeigt wird; auf
  Workspace-Ebene, wenn ein Workspace oder Ordner offen ist.
- **project collection** (Collection des Projekts, Task 045) — die Collection, die die
  `.k-playbook/K-PLAYBOOK.yaml` eines Projektordners (`file` oder `vscode-remote`) im Block
  `kephalaion:` nennt, als `<hub>:<collection>` aus `hub` und `collection`; die Datei ist die
  Konfiguration von k-playbook im Projekt. Die Erweiterung für VS Code liest davon nur diese
  beiden Werte und nur `<ordner>/.k-playbook/K-PLAYBOOK.yaml` selbst, nicht aufwärts wie
  k-playbook. Sie bestimmt, was der **collection tree** zeigt, solange
  **kephalaion.collections** ungesetzt ist. Regel `parseProjectCollection` in
  `vscode/rules.js`.
- **kephalaion.workspaceFolders** — Geschichte: bis Task 044 (2026-11-26) der Schalter der
  Erweiterung für VS Code für den alten Weg über `keph://`-Workspace-Ordner, seitdem entfallen;
  eine noch gesetzte Einstellung zeigt VS Code ausgegraut als unbekannt.
- **used hub** (genutzter Hub) — aus Sicht eines Clients der Erweiterung für VS Code (Task 030):
  ein Hub-Eintrag des Nodes, für den der Client ein Header-Paar hat — lokal jeder Hub mit
  Token-Datei unter `tokens/<hub>/`, an eine entfernte **kephalaion.nodeUrl** nur die in
  **kephalaion.hubs** gewählten —, dazu jeder Hub, den `whoami` mit `login` `ok` oder `invalid`
  meldet (der Node hat ein Paar gesehen). Ein Node bedient viele Hubs, ein Client nutzt davon
  einige: Die Statusleiste nennt nur die genutzten und warnt nur über sie (`invalid`, `missing`
  trotz Token-Datei, Fehler im Abgleich, Wahl fehlt (Task 037)) — und wenn kein Hub genutzt
  ist. Ein Hub ohne Token des Clients ist `missing` und kein Fehler; Tooltip und „Kephalaion:
  Status anzeigen“ führen ihn als „nicht genutzt“. Regel `hubStatus` in `vscode/rules.js`.
- **probe** (Probe, Task 025) — ein `whoami` der Erweiterung für VS Code an eine entfernte
  **kephalaion.nodeUrl**, das klärt, welche Paare gelten, bevor etwas anderes hinausgeht
  (Schranke): Vor jeder anderen Anfrage an die Adresse geht genau eine Probe mit den aktuellen
  Paaren; `stat`, `readDirectory`, `readFile`, `changes`, die Schreibvorgänge und der Start des
  MCP-Servers warten auf ihr Ergebnis — ein gemeinsames, keine zweite. Neu geprobt wird, wenn sich
  ein Paar ändert (Token-Datei, Wahl des Accounts, **kephalaion.hubs**, `nodeUrl`, „Neu
  verbinden“ — sofort, zählt ins **budget**, wartet nicht darauf), sonst für ein **paused pair**
  nach wachsender Pause (1, 2, 4, 8, 16, 30 min, danach alle 30 min) und nur, wenn das Budget es
  erlaubt. Zur selben Zeit probt nur ein Fenster des Rechners (Sperrdatei neben der **pause
  file**, nach 30 s verwaist); die anderen übernehmen das Ergebnis aus der Datei. Eine **Probe
  ohne Ergebnis** (keine Verbindung, 5xx des Proxys, Abbruch) öffnet die Schranke nicht: Die
  wartenden Anfragen scheitern mit der Ursache, und die Adresse wird mit wachsendem Abstand neu
  geprobt — 5, 10, 30 s, dann alle 60 s, geteilt über die Pausendatei; ein geändertes Paar und
  „Neu verbinden“ proben sofort. Sie ist kein Fehlversuch; eine 401 des Proxys dagegen ist ein
  Ergebnis. Lokal keine Probe. Modul `vscode/pause.js`.
- **paused pair** (pausiertes Paar, Task 025) — ein Header-Paar (Hub, Account) der Erweiterung an
  einer entfernten Adresse, das als ungültig erkannt ist: Es geht nicht mehr mit — weder in
  Anfragen der Erweiterung noch beim Start des MCP-Servers für Copilot —, bis eine **probe** es
  klärt; die übrigen Paare arbeiten weiter, ein Aufruf des Dateisystems für den Hub scheitert ohne
  Anfrage als `Unavailable`, und ein laufender MCP-Server behält seine Header. Erkannt wird
  „ungültig“ an der Antwort selbst: `whoami` mit `hidden` (alle geschickten Paare) oder `login`
  `invalid` je Hub; `changes`, das alle eben noch lesbaren Collections eines Hubs als `dropped`
  meldet (fällt nur eine weg, ist das kein Fehlversuch); eine 401 des Proxys (alle Paare der
  Adresse). Grenze: Verliert der Account alle Collections eines Hubs, sieht das aus wie ein
  ungültiges Paar — bis zur nächsten Probe. Die Statusleiste zeigt es gelb mit dem Grund
  „pausiert“ (`hubStatus`), mit nächster Probe, Zahl der Fehlversuche, Schwelle der Jail und
  Abhilfe.
- **budget** (Budget, Task 025) — je entfernter Adresse die Zeiten der Fehlversuche der letzten
  10 min (`findtime` der Jail), über alle Paare und alle Fenster des Rechners, in der **pause
  file**: jede Anfrage mit mindestens einem ungültigen Paar, wie der Node sie zählt — Proben wie
  der Übergang gültig → ungültig im Betrieb, auch Anfragen anderer Fenster, die vor dem Vermerk
  schon unterwegs waren. Proben von selbst nur, wenn weniger als 2 darin stehen; die übrigen 2 der
  4 bleiben für einen Übergang samt Anfragen unterwegs — nach einer früheren Sperre reichen der
  Jail schon 5. Ohne Zutun des Nutzers so über alle Fenster höchstens 4 Fehlversuche in 10 min;
  darüber nur, wenn im Betrieb binnen 10 min mehrere Paare ungültig werden oder beim Übergang
  schon mehr als 2 Anfragen zugleich unterwegs sind.
- **pause file** (Pausendatei, Task 025) — die Datei, in der alle Extension Hosts eines Rechners
  Pause und **budget** teilen: `$XDG_STATE_HOME/kephalaion/vscode-pause.json` (sonst
  `~/.local/state/kephalaion/`, [`konzept.md`](konzept.md), „Orte nach XDG“), unabhängig von
  Profil, Ausgabe (Insiders) und Fenster — nicht `globalStorageUri`, das daran hängt. Je **paused
  pair** Adresse des Nodes, Hub, Account, die Kennung der Token-Datei (Größe und Zeit, ohne
  Inhalt), Zahl der Fehlversuche und Zeit der nächsten Probe; je Adresse das Budget und der
  Abstand nach **Proben ohne Ergebnis** (`unanswered`: Zahl, Zeit der letzten und der nächsten).
  Kein Token und kein Hash. Atomar geschrieben (neue Datei, `rename`, `0600`), mit der Zeit des
  Schreibens (`writtenAt`); vor jeder Anfrage übernimmt ein Fenster den Stand, billig (nur, wenn
  sie sich geändert hat); ist sie kaputt oder fehlt sie, gelten Schranke und Sperrdatei trotzdem.
  Lässt sich am ersten Ort nichts anlegen (Verzeichnis ohne Schreibrecht, Platte voll), liegen
  Pausen- und Sperrdatei zusammen am **Ersatzort** `os.tmpdir()/kephalaion-<uid>/` (`0700`, nur
  wenn es dem Benutzer gehört), den alle Fenster des Benutzers teilen; jedes Schreiben und
  Sperren versucht den ersten Ort zuerst und kehrt zurück, sobald er wieder geht; jedes Fenster
  liest beide Orte und nimmt den jüngeren Stand, die Sperre gilt an beiden; je Wechsel einmal im
  Log. Erst wenn auch der Ersatzort nicht geht, hält das Fenster denselben Stand im Speicher und
  arbeitet damit weiter, bis das Schreiben wieder gelingt (einmal im Log) — Grenze: Sind beide
  Orte unschreibbar, zählt der Stand nur je Fenster. Nach einer gültigen Antwort ist die Pause
  des Paars weg, die Zeiten im Budget bleiben, bis sie 10 min alt sind. Grenze: ein Stand je
  Benutzer und Betriebssystem, auf dem die Token-Dateien liegen — Fenster unter Windows und in
  der WSL desselben Rechners teilen ihn nicht (dieselbe Adresse nach außen), haben aber ohnehin
  eigene Token-Dateien.

## Daten

- **store** (Bestand) — alle Collections eines Hubs.
- **address** (Adresse) — `<hub>:<collection>`, wie Node und Clients eine Collection
  ansprechen. Den Hub-Namen vergibt der Node.
- **collection** (Sammlung) — unabhängige Einheit des Stores, gemeint ist der Inhalt, nicht
  der Speicherort. Keine Überschneidung mit anderen. Einheit für Rechte und Abgleich. Ein Hub
  hat mehrere. Ersetzt den Begriff „Bereich“ aus dem Konzept.
- **document** (Dokument) — eine Datei im Store. Stabile `id`; der Name ist sein Pfad und
  kann sich ändern.
- **name** (Name) — Pfad eines Dokuments in seiner Collection, Segmente durch `/` getrennt;
  eindeutig je Collection. Verzeichnisse gibt es nur als Präfix vorhandener Namen. Regeln in
  `konzept.md`, „Datenmodell“. Einzige Ausnahme: `SYSTEM:`-Zeilen.
- **deleted** (Löschmarke) — ein gelöschtes Dokument: Die Zeile bleibt mit `deleted = 1`, ohne
  Inhalt und mit neuer Revision, damit der Abgleich davon erfährt. Der Name ist danach wieder
  frei; eine Neuanlage bekommt eine neue `id`.
- **doc** — `kephalaion hub doc put|get|list|rm`: Dokumente am Hub. `put` legt an oder
  ersetzt (Admin-Upsert; unveränderter Inhalt zählt keine Revision), `rm` setzt eine
  Löschmarke. Am Node liest `kephalaion node doc list|get <hub>:<collection> …` aus der
  Replica, ohne Löschmarken und `SYSTEM:`-Zeilen.
- **`--create`** — `hub doc put --create` legt als Admin nur neu an, ohne ein lebendes
  Dokument zu ersetzen. Eine Löschmarke hindert nicht. Exit-Codes: 0 Anlage, 1 Betriebsfehler,
  2 Aufruffehler, 3 unbekannte Collection, 4 belegter Name. Ohne Schalter bleibt `put` ein Upsert.
- **`--json`** — maschinenlesbare Ausgabe für `hub collection list`, `hub account list`
  und `hub doc list`. Nur in der JSON-Dokumentliste: **`--recursive`** für alle Dokumente
  unter dem Präfix statt direkter Dokumente und Unterverzeichnisse; **`--frontmatter`** für
  Dokument-Frontmatter nach der Konvention von MCP `list`. Felder, Lesbarkeit und Exit-Codes:
  `project:/docs/installation.md`, „JSON-Listen am Hub“.
- **hub import** — `kephalaion hub import <collection> <verzeichnis>`: spielt ein Verzeichnis
  als Dokumente ein, Name = relativer Pfad; ein Schreibvorgang, eine Revision. Nicht zu
  verwechseln mit `config import`.
- **hub backup** (Sicherung) — `kephalaion hub backup [--dir <verzeichnis>] [--keep <n>]`
  (Task 038): schreibt neben dem laufenden `serve` eine **Sicherung** der Hub-Datenbank, ohne
  einen Schreiber aufzuhalten — ein **snapshot**, auf WAL gestellt, geprüft (`integrity_check`,
  `journal_mode` `wal`, Rolle `hub`, Schemafassung des Binarys) und erst dann umbenannt in
  `hub-<UTC JJJJMMTTThhmmssZ>-r<revision>.db` (`0600`) im Verzeichnis `backups/` neben der
  `hub.db` (`0700`) bzw. `--dir`. Die Revision im Namen ist die aus `db_info` der Datei. Eine
  Datei, die die Prüfung nicht besteht, wird gelöscht (Exit-Code 1). Danach **Rotation**: Es
  bleiben die jüngsten `--keep` Stände (Standard 14, `0` löscht nichts); gezählt und gelöscht
  werden nur Dateien mit genau diesem Namensmuster. Nur SQLite. Nicht zu verwechseln mit `config
  export` (Einstellungen und Tabellen ohne Inhalte) und mit der Rückweg-Datei von **auto
  upgrade**. Wiederherstellen: `installation.md`, „Sicherung und Wiederherstellung“.
- **snapshot** — die Kopie der Hub-Datenbank, die **hub backup** schreibt: ein Stand, eine
  Revision, gelesen in einer Lesetransaktion (`VACUUM INTO`), auch während andere schreiben —
  nie die Kopie einer halb geschriebenen Datei.
- **hub reset-id** — `kephalaion hub reset-id` (Task 038): vergibt dem Hub eine neue **hub_id**
  und nennt die bisherige und die neue; Dokumente, Revision, Collections, Nodes und Accounts
  bleiben. Der Schritt nach dem Zurückspielen einer Sicherung: Jeder Node leert daraufhin beim
  nächsten Abgleich seine Replica und gleicht von vorn ab. Nur bei angehaltenem `serve` — es
  nimmt dessen **lock file** und endet sonst mit Exit-Code 1, ohne etwas zu ändern. In
  **actions** steht `hub.reset_id` mit der bisherigen `hub_id` als `subject`.
- **hub export** — `kephalaion hub export --output <datei>` (Task 039): schreibt den **dump**
  des Hubs in ein **export archive**, unabhängig von Datenbank und Schemafassung. Gelesen in
  einer einzigen Lesetransaktion (`ReadOnly`, unter SQLite ohne `IMMEDIATE`), ohne einen
  Schreiber aufzuhalten. Vorher versucht es, ohne zu warten, die **lock file** von `serve` zu
  nehmen: Gelingt das, hält es sie bis zum Ende und vermerkt `serve_stopped: true` im
  Manifest, sonst `false`. Datei `0600`, erst verdeckt neben dem Ziel, dann umbenannt. Nicht zu
  verwechseln mit `config export` (config, `settings` und lokale Tabellen ohne Inhalte) und mit
  **hub backup** (Kopie der SQLite-Datei).
- **hub restore** — `kephalaion hub restore [--keep-hub-id] <datei>` (Task 039): spielt ein
  **export archive** in einen frisch angelegten, leeren Hub ein (keine Tabelle des **dump** hat
  eine Zeile; `requests` zählt nicht), in einer Transaktion, nur bei angehaltenem `serve` (es
  nimmt dessen **lock file**). Schreibt nichts Eigenes: keine Zeile in **actions**, in
  `db_info` nur die Revision des Exports und mit `--keep-hub-id` dessen `hub_id`. Ohne die
  Option bleibt die `hub_id` aus `hub init`, und jeder Node leert beim nächsten Abgleich seine
  Replica; `--keep-hub-id` nur nach einem Export mit `serve_stopped: true`. Lehnt eine
  unbekannte Format-Fassung und eine Schemafassung ohne Abbildung ab. Nicht zu verwechseln mit
  **hub import** (ein Verzeichnis als Dokumente) und `config import`.
- **dump** (Abzug) — der vollständige Inhalt der Hub-Datenbank, Tabelle für Tabelle: alle
  Tabellen außer `requests` und `db_info`, aus der nur Schemafassung, Revision und `hub_id`
  mitgehen. Anders als `config export` auch das Abgeleitete (`principal_names`, der geholte
  Stand einer Collection mit Quelle) und das Protokoll **actions**.
- **export archive** (Export-Archiv) — die Datei von **hub export**, ein `tar.gz` im Format
  Fassung 1: `manifest.json` (Format-Fassung, Schemafassung der Quelle, Revision, `hub_id`,
  `serve_stopped`, Zeitpunkt, Binary, Zeilen je Teil), je Tabelle `<tabelle>.jsonl` (eine
  Zeile JSON je Datenbankzeile, Spalten mit Namen, Ganzzahlen als Zahlen, NULL als `null`) und
  unter `files/<collection>/<name>` der lebende Inhalt jedes Dokuments außer `SYSTEM:`, nur
  zum Lesen. Ohne kephalaion lesbar; die Reihenfolge der Zeilen ist fest, aber nichts hängt an
  ihr.
- **vendor/** — Oberstes Verzeichnis jeder Collection für mitgelieferte
  Vorlagen, etwa `vendor/k-playbook/`. Lesen darf jeder mit `read`; schreiben unter
  `vendor/<name>/` nur mit dem Scope `vendor/<name>` (siehe „scope“), direkt in `vendor/`
  niemand über einen Node.
- **public** (öffentlich) — Eigenschaft einer Collection: Jeder Account des Hubs liest sie, ohne
  eigene Zeile darin; schreiben braucht weiter das Recht aus einer eigenen Zeile (ohne:
  `forbidden`). Gesetzt mit `hub collection add|set … --public`, bei einer Collection aus der
  **source list** immer, nicht abschaltbar. Steht am Hub in `collections.public`; der Hub nennt
  sie in `sync` und `whoami` (`public`), der Node merkt sie sich in `sync_state`. Am Node liest
  sie nur ein Account, der sich an diesem Hub gültig anmeldet — mit einer lebenden
  `SYSTEM:A:`-Zeile in irgendeiner Collection desselben Hubs in dieser Replica, anders kennt
  ihn der Node nicht. **Grenze** (hingenommen am 2026-10-12): Eine öffentliche Collection allein,
  ohne eine eigene auf diesem Node, bekommt man nicht. Abgleichen darf ein Node eine Collection,
  die nur öffentlich ist, weiter nur nach `hub node grant` und `node collection add` (Task 031).
- **source** (Quelle) — woraus der Hub eine Collection selbst füllt: ein Archiv (**asset**) im
  neuesten **release** eines öffentlichen GitHub-Repos. Eine Collection mit Quelle entsteht nur
  über die **source list**: `hub collection add <name>` mit einem Namen aus der Liste bekommt
  deren Vorgaben, ohne Flag. In ihr schreibt niemand — kein Account über einen Node
  (`forbidden`), auch nicht der Admin mit `hub doc put|rm` oder `hub import`; `hub account
  grant` auf sie lehnt der Hub ab (lesen ist ohnehin öffentlich). Den Inhalt ändert allein
  **fetch**. `hub collection rm` bleibt möglich und entfernt die geholten Dokumente samt
  Löschmarken in derselben Transaktion; die Nodes lassen die Collection über `allowed` fallen.
- **source list** (Liste der Quellen) — eine YAML-Datei im Binary (`go:embed`,
  `internal/hub/source/sources.yaml`), strikt gelesen: je Collection-Name die festen Vorgaben
  `public`, die Quelle (`source.git`: URL des Repos, `source.asset`: Name des Archivs im
  Release) und `max_bytes` (Obergrenze für Archiv und entpackten Inhalt). Erster und einziger
  Eintrag: `k-playbook` aus `kascada/k-playbook` mit `k-playbook-defaults.tar.gz` — die einzige
  Stelle im Binary, an der Kephalaion k-playbook beim Namen kennt, eine bewusste Ausnahme von der
  Trennung beider Projekte; die zweite liegt in der Erweiterung für VS Code (**project
  collection**, `docs/konzept.md`, „Die Liste der Quellen“). Maßgeblich für Quelle, Sperre, `public` und **subscribed** ist zur
  Laufzeit die Liste, nicht die Datenbank; eine geänderte URL braucht ein neues Release von
  Kephalaion.
- **subscribed** (fest abonniert) — eine Collection aus der **source list**, die es am Hub
  gibt: Sie steht für jeden Node in `allowed`, ohne Zeile in `node_collections`, und jeder Node
  gleicht sie von selbst ab, ohne `node collection add`; `node collection rm` darauf lehnt ab.
  Der Hub sagt es in `sync` und `whoami` (`subscribed`), der Node merkt es sich in
  `sync_state`. Vorerst immer eingeschaltet (Todo #20).
- **defaults/** — Verzeichnis an der Wurzel einer Collection mit Quelle
  (`<hub>:k-playbook/defaults/…`): der Inhalt des zuletzt geholten Releases, immer genau einer,
  ohne Versionsebene. Der Name sagt „Vorgabe“: Eine gleichnamige Datei im eigenen Projekt
  ersetzt die aus `defaults/` — das regelt k-playbook, Kephalaion merkt davon nichts.
- **fetch** (holen) — der Hub holt das neueste Release der Quelle einer Collection nach
  `defaults/`: Tag aus der Weiterleitung von `releases/latest` (ohne API, ohne Token), dann das
  Archiv, entpackt im Speicher. Bewusst nicht „Abgleich“ — das ist `sync`. Ist der Tag schon
  geholt, ist nichts zu tun (**current**). Sonst ersetzt der Hub `defaults/` als Ganzes in einer
  Transaktion unter einer Revision (löschen, ersetzen, anlegen nur, was sich unterscheidet);
  Urheber **system**. Geholt wird beim Anlegen der Collection, von Hand (`kephalaion hub
  collection fetch <name>`) und auf Anfrage eines Accounts über einen Node (Vorgang des
  Vertrags `fetch`, Werkzeug **fetch_release**); **Lesen holt nie**. Den geholten Tag und den
  Zeitpunkt merkt sich der Hub in `collections` (`fetched_tag`, `fetched_at`; nicht im Export),
  `hub collection show` zeigt sie. Nicht ausführbar übernommen: Modus-Bits und leere
  Verzeichnisse gehen nicht mit, Dokumente kennen beides nicht.
- **system** (Urheber) — `created_by`/`updated_by` der Dokumente, die **fetch** und
  **rebuild_docs** schreiben (`contract.SystemAuthor`). Kein User kann so heißen (Namensregel:
  kein Präfix `system`). In `actions` steht trotzdem, wer angestoßen hat: der Account bzw.
  `admin`, dazu der Node als Träger.
- **dir push** / **dir pull** — `kephalaion node dir push|pull`: gleicht
  einen lokalen Ordner mit einem Verzeichnis einer Collection ab, als Client des Nodes über
  MCP, mit Account und Token des Aufrufers. Vergleich über den Inhalt, Einzelvorgänge,
  abbrechbar und wiederholbar; `push` ersetzt den Inhalt des Ziels (löscht, was lokal fehlt),
  nur unter `vendor/<name>/` und in Verzeichnisse, für die der Account einen
  **Verzeichnis-Scope** hat (gleich oder darunter, nie die Wurzel) — die Scopes fragt es vorab
  beim Node ab (`whoami`, Stand des letzten Abgleichs: nach `grant` erst `node sync`), ein
  anderes Ziel ist Exit 2; `pull` löscht lokal nur mit `--delete`. Optionen `--exclude`,
  `--last` (`push`), `--dry-run`, `--timeout`; Exit 3 heißt unvollständig — erneut ausführen.
  Den Node nennt `--node` (eine **node address**, auch über `https` mit `--ca-file`), sonst
  `listen` der config. Paket `internal/dirsync`, Client in `cmd/kephalaion` (Task 016, Ziele
  außerhalb von `vendor/` Task 021, `https` Task 023).
- **personal** (persönliches Verzeichnis) — *vorgemerkt.* Eigenschaft eines Verzeichnisses:
  Auflisten, Lesen und Schreiben zeigen nur Dokumente des eigenen Users, der Schalter `all`
  alles; die Suche bleibt unberührt. Eine Ansicht, kein Recht — anders als eine private
  Collection, die eine Rechtegrenze ist.
- **numbered** (nummeriert) — *vorgemerkt.* Eigenschaft eines Verzeichnisses: Namen werden vom
  Hub fortlaufend nummeriert. Ersetzt den früheren Gedanken der „Reihen“ (`series_*`).
- **mask** (Maske) — Glob auf das letzte Segment eines Namens (`*.md`, `0*-*.md`), etwa bei
  `list`; kein regulärer Ausdruck.
- **frontmatter** — Block ganz am Anfang einer `.md`-Datei zwischen zwei Zeilen, die genau
  `---` lauten, darin YAML (UTF-8-BOM davor und `\r\n` erlaubt). Er bleibt Teil des Inhalts;
  `list` und `read` liefern ihn mit dem Parameter `frontmatter` als JSON-Objekt (Feld
  `frontmatter`, bei einem Fehler `frontmatter_error` mit kurzem Grund; ohne Frontmatter fehlt
  beides). Gelesen werden nur die ersten 64 KiB. Ein Verzeichnis und eine Collection haben das
  Frontmatter ihrer **README.md**. Paket `internal/frontmatter` (Task 015). `create` und `write`
  einer `.md` prüfen den geschriebenen Inhalt und tragen in der Antwort `frontmatter_error`
  (derselbe Grund) oder `frontmatter_hints` (Task 036): je unquotiertem Wert eines Mappings mit
  Kommentar auf derselben Zeile ein Satz mit Zeile und Schlüssel — YAML schneidet einen solchen
  Wert am „ #“ ab. Warnung, keine Ablehnung.
- **directory** (Verzeichnis) — ein Präfix von Namen bis zu einem `/`; es gibt es, solange ein
  lebendes Dokument darunter liegt. `list` zeigt die Verzeichnisse der nächsten Ebene als
  eigene Einträge (Art `directory`), `read` erkennt eines an seinem Namen.
- **README.md** — das Dokument, das ein Verzeichnis oder eine Collection beschreibt:
  `<verzeichnis>/README.md` bzw. `README.md` auf oberster Ebene, genau so geschrieben. Sein
  Frontmatter liefern `list` und `read` als Frontmatter des Verzeichnisses bzw. der Collection;
  sonst ist es ein gewöhnliches Dokument. Ausnahmen unter **docs/**: `docs/README.md` ist eine
  **generated file**, eine `README.md` darunter kann eine **notice** sein.
- **docs/** — das Verzeichnis `docs/` auf oberster Ebene einer Collection, der zentrale Ort für
  Doku ([`indizierung.md`](indizierung.md), Task 033). Nur hier indiziert Kephalaion: je
  Verzeichnis eine **index.md**, `docs/README.md` als Anleitung und der Volltext für **search**.
  Inhalte sind englisch. Vorgegeben sind nur die **fixed directories**; alles darunter gehört den
  Nutzern. Ein `docs` tiefer in der Collection (`a/docs/`) ist ein gewöhnliches Verzeichnis.
- **fixed directories** (feste Verzeichnisse) — `docs/manual/` (von Hand geschrieben) und
  `docs/generated/` (von Werkzeugen erzeugt), nur diese erste Ebene. Sie stehen mit Titel und
  Beschreibung in einer YAML-Datei im Binary (`internal/hub/docsindex/layout.yaml`, `go:embed`,
  wie die **source list**); der **rebuild_docs** legt sie an — mit einer **notice**, solange
  ihnen eine `README.md` fehlt — und sie bleiben, auch leer.
- **index.md** — der Index eines Verzeichnisses unter **docs/**, nach Google OKF v0.2: eine Ebene,
  `# Directories`, dann `# Documents`, je Eintrag `* [Titel](x.md) - Beschreibung` mit relativem
  Link; nur `docs/index.md` trägt Frontmatter (`okf_version: "0.2"`). Jede `index.md` unter
  `docs/` ist eine **generated file**, auch eine, die es vor Task 033 schon gab; außerhalb von
  `docs/` ist der Name frei. Aufbau: [`indizierung.md`](indizierung.md), „Aufbau der `index.md`“.
- **generated file** (erzeugte Datei) — `docs/README.md` und jede **index.md** unter **docs/**,
  erkannt allein am Namen (`contract.IsGenerated`). Nur das System schreibt sie, beim
  **rebuild_docs**: Über einen Node lehnt der Hub jeden Einzelvorgang darauf ab (`create`,
  `write`, `delete`, `rename` mit altem oder neuem Namen; Code **generated_file**), ebenso für
  den Admin (`hub doc put|rm`); `hub import` übergeht sie und nennt sie. `delete` mit
  `recursive` und `rename` eines Verzeichnisses nehmen sie mit, siehe dort. `writable` ist für
  sie nie wahr. Kein Treffer von **search**. Die **notice** ist keine erzeugte Datei in diesem
  Sinn. Unter **docs/** sind `index.md` und `README.md` nie ein Verzeichnis: Ein neuer Name wie
  `docs/index.md/x.md` oder `docs/a/README.md/b.md` nähme dem **rebuild_docs** den Platz und ist
  ebenfalls **generated_file** (`contract.ReservedDirOf`; `create`, neuer Name eines `rename`,
  `hub doc put`; `hub import` übergeht ihn). Ein solches Dokument von früher bleibt änderbar,
  löschbar und lässt sich hinaus umbenennen; der **rebuild_docs** übergeht es.
- **notice** (Mahnung) — eine `README.md` unterhalb von **docs/** (nicht `docs/README.md`), die
  zuletzt **system** geschrieben hat (`updated_by`); erkannt an Name und Urheber, nicht am
  Frontmatter (`contract.IsNotice`). Der **rebuild_docs** legt sie an, wo einem Verzeichnis die
  `README.md` fehlt; sie trägt `generated: {by: kephalaion, at: …}` für Leser, bei einem der
  **fixed directories** auch `title` und `description` aus deren Liste. Jeder mit `write` ersetzt
  sie mit `write` (nicht `create`: der Name ist belegt), ohne `supersede`; wer `supersede` hat,
  ebenso; wer sie ersetzt, übernimmt sie (`created_by`). Danach ist sie eine gewöhnliche `README.md`. Mit demselben Recht lässt sie sich
  löschen — der nächste Neubau legt sie wieder an, wenn die `README.md` weiter fehlt —, aber
  nicht einzeln umbenennen (**generated_file**): Unter einem neuen Namen wäre sie nicht mehr zu
  erkennen. Kein Treffer von **search**.
- **rebuild_docs** (Neubau von docs/) — Vorgang des Vertrags und Werkzeug des Nodes (Task 033),
  am Hub als Admin `kephalaion hub collection rebuild-docs <collection>`: baut **docs/** einer
  Collection neu — `docs/README.md` aus der Vorlage im Binary, die **fixed directories**, eine
  **notice**, wo eine `README.md` fehlt, und jede **index.md** —, in einer Transaktion unter
  einer Revision, Urheber **system**; nur Geändertes wird geschrieben, eine verwaiste `index.md`
  oder Mahnung gelöscht. Nur, wo `docs/` schon existiert; sonst nichts zu tun. Ein Dokument, das
  `index.md` oder `README.md` als Verzeichnis nutzt, übergeht er, und auf den belegten Namen legt
  er keine Datei. Anstoßen darf jeder Account, der die Collection lesen darf; eine Collection mit
  Quelle nicht. Kein automatischer Neubau: Bis zum nächsten Aufruf veraltet `index.md`, und nach
  einem `rename` eines Verzeichnisses fehlt sie dort.
- **section** (Abschnitt) — Teil eines Dokuments unter **docs/** für **search** und `read` mit
  `section`: eine Markdown-Überschrift samt Text bis zur nächsten Überschrift, außerhalb von
  Codeblöcken; Text vor der ersten Überschrift ist ein eigener Abschnitt. Er trägt die
  Überschrift, den Pfad der Überschriften darüber (`headings`) und einen **anchor**. Die
  Zerlegung hat eine Fassung (`sections.Version`, seit Task 053 die 3); ändert sie sich, baut der
  Node seinen Suchindex neu.
- **anchor** (Anker) — Kennung eines **section** in seinem Dokument, eindeutig je Dokument,
  gebildet aus der Überschrift wie bei GitHub (klein, Leerzeichen zu `-`, Satzzeichen weg, bei
  Doppel `-1`, `-2`). Ein **hit** nennt ihn, `read` nimmt ihn als `section`; einen, den es nicht
  gibt, beantwortet `read` mit `section_not_found`.
- **hit** (Treffer) — ein Ergebnis von **search**: ein **section** mit `rank` (ab 1 je
  Collection, kein Punktwert), `name`, `title` und `description` des Dokuments, `section`
  (`heading`, `headings`, `anchor`) und `excerpt`; die besten drei einer Antwort dazu `text`, den
  Abschnitt selbst, gekürzt mit `truncated`, wenn `max_tokens` nicht reicht. Von einem Dokument
  ein Treffer je Antwort (bis Task 046 drei); seit Task 053 kann er unter **also** einen weiteren
  Abschnitt seines Dokuments nennen.
- **search** — Werkzeug des Nodes (Task 033): Volltextsuche über **docs/** der lesbaren
  Collections, aus der Replica mit FTS5 (`porter unicode61`). Eingabe `query` oder mehrere
  Formulierungen in `queries` (höchstens 5, die erste zählt am meisten; einfache Wörter, eine
  kurze englische zuerst, Bezeichner wörtlich), wahlweise `collection`, `path`, `limit` (Standard
  10, höchstens 50) und `max_tokens` für den Text der besten Treffer (Standard 2000, höchstens
  8000). Seit Task 046 fallen Füllwörter weg, Teilanfragen und Formulierungen gehen per
  **fusion** zusammen; bis dahin verband der Node die Wörter mit `OR`. Antwort je Collection eine
  Liste `hits`, ohne Treffer ein Hinweis auf `docs/index.md`. Keine Treffer sind **index.md**,
  `docs/README.md` und **notice**.
- **segment** (Segment) — ein Teil des FTS5-Index `sections_fts` der Replica: Jede
  Transaktion, die den Index ändert, schreibt ein eigenes; eine Anfrage durchsucht alle. Nach
  jedem Abgleich legt der Node sie zu einem zusammen, sobald es mehr als eines sind (Task 051,
  `tidyIndex`; [`indizierung.md`](indizierung.md), „Zusammenlegen nach dem Abgleich“). Nicht zu
  verwechseln mit dem Segment eines **name** (Pfadteil zwischen `/`).
- **fusion** (Fusion, RRF) — Zusammenführen mehrerer Trefferlisten zu einer nach gewichteter
  Reciprocal Rank Fusion (Task 046, `internal/fusion`): Ein Eintrag bekommt je Liste Gewicht /
  (k + Rang) und wird nach der Summe geordnet. **search** führt so die Teilanfragen (alle Begriffe,
  irgendeiner, nur Bezeichner) und die Formulierungen aus `queries` zusammen; weitere Listen,
  etwa die **vectorlist**, nimmt `replica.Search` in dieselbe Fusion auf (Task 048).
- **near best** (zweiter Durchgang der Auswahl) — freier Parameter von **search** (Task 052,
  `near_best` und `near_best_max` in `replica.SearchParams`): Über `max_hits_per_document` hinaus
  nimmt die Liste bis zu `near_best_max` weitere **section**s eines Dokuments, deren Wert in der
  **fusion** mindestens `near_best` mal so hoch ist wie der seines besten Abschnitts, an ihrem
  Platz in der Fusion. `near_best` 0 schaltet ihn ab.
- **doc fields** (Felder des Dokuments im Rang) — freier Parameter von **search** (Task 053,
  `doc_fields` in `replica.SearchParams`): wie `title`, `questions`, `description` und `hints` in
  den Rang eines **section** eingehen. `document` (Standard): Der Anteil kommt aus der
  **document row** und ist in jedem Abschnitt des Dokuments gleich. `section` (bis Task 053):
  bm25 über die Zeile des Abschnitts, also mit der Länge seines Textes — ein kurzer Abschnitt
  bekommt daraus mehr; so ordnet die Suche auch, solange der Index einer Replica nicht auf der
  Fassung des Binarys steht, ihr die Dokumentzeilen also fehlen oder veraltet sind (nach einem
  Update bis zum nächsten Abgleich).
- **document row** (Dokumentzeile) — eine Zeile je Dokument in der FTS5-Tabelle `docs_fts` der
  Replica (Task 053, `sections.Version` 3), nur mit den Feldern des Dokuments; ihr bm25-Rang
  hängt nicht an der Länge eines Abschnitts. **doc fields** `document` liest sie.
- **also** (weitere Abschnitte im Treffer) — freier Parameter von **search** (Task 053, `also`
  und `also_max` in `replica.SearchParams`): Ein **hit** nennt bis zu `also_max` weitere
  **section**s seines Dokuments (`also`: je `heading` und `anchor`), deren Wert in der **fusion**
  mindestens `also` mal so hoch ist wie seiner und die nicht selbst in der Liste stehen. Sie
  belegen keinen Platz, die Rangfolge bleibt; `read` mit `name` und dem Anker liest sie. Standard
  `also` 0,3 und `also_max` 1; `also` 0 schaltet es ab.
- **goldset** (Goldset) — Testsatz für **search**: je Fall eine Frage, wahlweise die englische
  Anfrage eines Agenten, Sprache und die richtigen **section**s mit Grad. Liegt in einer
  Collection, nie im Repo; gemessen wird mit dem **searcheval**.
- **searcheval** (Messprogramm) — `tools/searcheval`, hinter dem Build-Tag `searcheval`: misst
  **search** an einem **goldset** gegen eine Kopie einer Replica, auf demselben Weg wie das
  Werkzeug; `make searcheval` kopiert und misst in einem Schritt.
- **vectorlist** (Vektorliste) — Trefferliste der semantischen Suche: Abschnitte nach Kosinus
  zwischen dem Vektor einer Formulierung und den Vektoren der **section**s, die ein
  **embedding service** liefert. Bisher nur im **searcheval** (Task 048), über **fusion** mit dem
  Volltext zusammengeführt.
- **embedding service** (Embedding-Dienst) — Dienst, der Text in Vektoren umrechnet, hinter der
  OpenAI-kompatiblen Schnittstelle `/v1/embeddings`; für die Messung Text Embeddings Inference
  (TEI) lokal per Docker.
- **englischer Weg** — Gruppe des **searcheval**: Fälle englisch im Wortlaut und deutsche Fälle mit
  englischer Agentenanfrage zuerst (`multi`), der Weg, den Agenten mit **search** gehen; Maßstab
  von Task 048.
- **code chunk** (Code-Stück) — Einheit der Messung über Quelltext (Task 049): eine Funktion,
  Methode oder Klasse (ohne ihre Methoden, mit Docstring und Attributen) oder der Modulkopf (ohne
  Imports, mit Docstring und Konstanten), mit Pfad, Symbolpfad und Zeilen. Zerlegt von
  `tools/searcheval/codechunks.py`; bisher nur im **searcheval**, Kephalaion indiziert keinen Code.
- **mapped chunk** (Stück aus einer Zuordnung) — **code chunk** der Art `mapped` im
  **searcheval** (Task 049): Text aus einer Zuordnung, etwa Begriffe der Oberfläche, mit den
  Code-Stellen (`targets`, Datei plus Symbol), auf die er zeigt. Nie selbst Gold; trifft wie ein
  Verweis der Doku über seine Ziele.
- **tool set** (Werkzeugsatz) — im Versuch mit dem Agenten (Task 054) die Werkzeuge, die ein
  isolierter Agent in einem Lauf bekommt, etwa nur Read, Grep und Glob oder dazu **search** und
  `code_search` (Vektoren über **code chunk**s aus `searcheval -agent-mcp`) oder LSP. Steht in
  einer Setup-Datei für `tools/searcheval/agentrun.py`; je Lauf genau ein Satz. Im Versuch auf
  dem Doku-Goldset (Task 055) zwei Sätze mit denselben Werkzeugen **search** und **read**: D1
  ohne **also** (`-agent-keph-no-also`), D2 mit.
- **with neighbours** (Zählung mit Nachbarn) — Zählregel des **searcheval** (Task 053): Ein
  **hit** trifft, wenn Gold sein **section** ist oder unter **also** steht; „streng“ zählt nur
  den Abschnitt des Treffers. Für die Suche allein eine obere Schranke; ein Agent mit **search**
  und **read** trifft öfter als beide (Task 055).
- **flip rate** (Kipprate) — im Versuch mit dem Agenten (Tasks 054, 055) der Anteil der Paare
  aus Fall und **tool set**, deren Treffer zwischen zwei Läufen derselben Frage kippt; daraus
  die Schwelle, ab der ein Unterschied zwischen zwei Sätzen nicht mehr im Rauschen liegt.
- **list** — Werkzeug des Nodes: Inhalt eines Verzeichnisses aus der Replica, ohne Löschmarken
  und `SYSTEM:`-Namen; ohne `collection` die lesbaren Collections. Sortiert nach `name`,
  `created` oder `updated`, geblättert mit `limit` und `cursor`, gefiltert mit `mask`.
- **read** — Werkzeug des Nodes: ein Dokument aus der Replica, per Name oder `id`; Art
  `document`, `directory` oder `none` (kein Fehler). Mit `content: false` nur die Angaben —
  so beantwortet die Erweiterung für VS Code `stat`. Löschmarken sind `none`. Mit `section` (einem
  **anchor**) nur dieser **section** eines Dokuments unter **docs/** (Task 033); einen Anker, den es
  nicht gibt, beantwortet es mit dem Code `section_not_found` — ein Fehler der Anfrage am Node, kein
  Code des Vertrags.
- **writable** (schreibbar) — Angabe von `read`: Der Account dürfte das Dokument anlegen oder
  als Eigenes ändern, nach der Regel des Hubs (`contract.Rights.Writable`): `write` in der
  Collection, unter `vendor/<name>/` der Scope `vendor/<name>`, direkt in `vendor/` nie, unter
  einem Verzeichnis-Scope immer, eine **generated file** nie; bei einem Verzeichnis, ob darunter
  etwas angelegt werden dürfte. Ob er ein fremdes Dokument ändern darf (`supersede`), sagt sie
  nicht; das entscheidet der Hub beim Schreiben. Eine **notice** ist mit `write` schreibbar.
- **changes** — Werkzeug des Nodes: je Dokument, das sich seit dem `cursor` (oder seit einem
  Zeitpunkt, `since`) geändert hat, einmal der aktuelle Stand, Löschmarken eingeschlossen, ohne
  alten Namen. Ohne beides nur der `cursor` für „ab jetzt“. Dazu **reset** — Hubs, deren
  Replica seit dem `cursor` neu angelegt oder geleert wurde (andere `generation`); der Aufrufer
  liest sie neu mit `list` — und **dropped** — Collections des `cursor`, die nicht mehr lesbar
  sind; ihre Dokumente verschwinden ohne Löschmarke.
- **cursor** — undurchsichtige Angabe in der Antwort von `list` und `changes`, mit der der
  nächste Aufruf weiterfragt; der Client gibt sie unverändert zurück. Bei `list` die Stelle
  nach dem letzten Eintrag, bei `changes` der Stand je Collection und die `generation` je Hub.
- **create** / **write** / **delete** / **rename** — Werkzeuge des Nodes und Vorgänge des
  Vertrags, die schreiben (Task 014): anlegen (scheitert an einem lebenden Namen), ersetzen,
  löschen (Löschmarke) und umbenennen (`id` bleibt; der neue Name heißt **new_name**, in
  derselben Collection). Ziel von `rename`, geprüft im Stand davor: von derselben Art belegt
  (Dokument auf ein lebendes Dokument, Verzeichnis auf ein bestehendes) ist `name_taken` —
  nichts wird überschrieben, zwei Verzeichnisse werden nicht zusammengelegt —, von der anderen
  Art `path_conflict`. `delete` und `rename` nehmen auch ein Verzeichnis, als Ganzes: eine
  Revision, alles oder nichts; die Werkzeuge antworten dann mit Art `directory` und der Zahl
  der Dokumente (**count**). Der Node prüft Anmeldung und Lesbarkeit gegen seine Replica und
  reicht an den Hub; der Hub prüft das Recht — `write` für Neues und Eigenes, `supersede` für
  Fremdes, `write` ist dafür nicht nötig; unter `vendor/<name>/` allein dieser Scope, unter
  einem Verzeichnis-Scope keines von beiden — und die Vorbedingung. Die Zeilen der Antwort
  schreibt der Node in die Replica, bevor er antwortet, und stößt den Abgleich an. Nie
  von selbst wiederholt; mit **request_id** darf der Aufrufer wiederholen. `hub doc put|rm` und
  `hub import` sind Vorgänge des Admins am Hub, keine davon. Unter **docs/** (Task 033): Eine
  **generated file** lehnt jeder Einzelvorgang ab (**generated_file**); `delete` mit
  `recursive` nimmt erzeugte Dateien und Mahnungen mit, und jedes `rename` eines Verzeichnisses
  — aus `docs/` hinaus wie innerhalb — entfernt sie im selben Vorgang, statt sie unter den neuen
  Namen mitzunehmen (der nächste **rebuild_docs** stellt her, was fehlt); ein `rename` von
  außerhalb nach `docs/` hinein, das eine `index.md` mitbrächte oder eine `README.md`, die zu
  `docs/README.md` würde, ist **generated_file**, ebenso ein neuer Name, der `index.md` oder
  `README.md` unter `docs/` als Verzeichnis nutzte. Eine **notice** ersetzt jeder mit `write`.
- **base_revision** — Die Revision, auf der ein `write`, `delete` oder `rename` beruht,
  wahlweise, mindestens 1. Weicht die des Dokuments am Hub ab, lehnt er ab (`stale_revision`),
  geprüft vor dem Vergleich des Inhalts. Nur für Dokumente; bei einem Verzeichnis ist sie
  `invalid`.
- **recursive** — Angabe bei `delete`: ein Verzeichnis mit allen Dokumenten darunter löschen;
  ohne sie ist ein Verzeichnis kein Ziel von `delete` (`invalid`). Für ein Dokument ohne
  Belang.
- **request_id** (Idempotenzschlüssel, Task 032) — wahlweise Angabe bei `create`, `write`,
  `delete` und `rename`, im Vertrag und an den Werkzeugen des Nodes: ein Schlüssel des
  Aufrufers je Aufruf (etwa eine UUID), 1–128 Zeichen aus `A`–`Z`, `a`–`z`, `0`–`9`, `.`, `_`
  und `-`, gültig je Account und 24 Stunden. Nach einem Erfolg merkt sich der Hub in derselben
  Transaktion Schlüssel, Vorgang, **fingerprint** (Fingerabdruck: SHA-256 über Vorgang,
  Collection, Name, `new_name`, Inhalt, `base_revision` und `recursive`), Revision und ids — in
  der Tabelle **requests**, abgeleitet, nicht im Export. Kommt derselbe Schlüssel mit demselben
  Fingerabdruck wieder, schreibt er nichts und antwortet **replayed**; mit einem anderen ist es
  `invalid`. Eine Ablehnung merkt er sich nicht; nach Ablauf der Frist ist der Schlüssel
  vergessen. Transport, Node und Erweiterung wiederholen nie selbst; mit Schlüssel darf der
  Aufrufer nach `outcome_unknown` denselben Aufruf noch einmal schicken.
- **replayed** (Wiederholung) — Merkmal der Antwort eines Schreibvorgangs mit **request_id**,
  den der Hub schon ausgeführt hatte: Revision und `ids` des ursprünglichen Vorgangs, keine
  Zeilen und keine Art (Dokument oder Verzeichnis). Der Node schreibt dann nichts in die
  Replica und stößt den Abgleich an; nachsehen lässt sich danach mit `read`.
- **write error codes** (Fehlercodes beim Schreiben) — `name_taken` (Name vergeben),
  `stale_revision` (Revision veraltet), `path_conflict` (Name wäre zugleich Datei und
  Verzeichnis), `not_found`, `forbidden` (Recht fehlt), `not_readable` (Collection für diesen
  Account oder Node nicht lesbar). Am Node dazu `unreachable` (Hub nicht erreicht, nichts
  gespeichert) und `outcome_unknown` (**Ausgang unklar**: abgeschickt, keine brauchbare
  Antwort — kann gespeichert sein; wie bei `rotate`, `contract.ErrOutcomeUnknown`),
  `unsupported` (**noch nicht unterstützt**: der Hub kennt den Vorgang nicht, oder der Node
  erreicht ihn über einen Transport, den er noch nicht kann — nichts gespeichert) und
  `internal` (ein Fehler des Nodes selbst, etwa `node.db` oder eine Replica nicht lesbar —
  nichts abgeschickt). Für **fetch** dazu `no_source` (Collection ohne Quelle),
  `source_missing` (an der Quelle nicht vorhanden), `source_invalid` (Archiv nicht übernehmbar)
  und `source_unreachable` (Quelle nicht erreichbar), alle mit einem Status unter 500. Unter
  **docs/** dazu **generated_file** (Task 033, 403): eine **generated file** schreibt nur das
  System, eine **notice** soll einzeln umbenannt werden, oder ein neuer Name nutzte `index.md`
  oder `README.md` unter **docs/** als Verzeichnis. `account_unauthenticated` des Hubs meldet der Node als `not_readable`,
  `unauthenticated` und `unsupported_version` reicht er durch. Die Werkzeuge melden einen
  Fehler mit `isError`, der Meldung als Text und strukturiert als `error` mit `code` und
  `message`; Clients entscheiden nach dem Code, nicht nach der Meldung. `frontmatter_error` und
  `frontmatter_hints` in der Antwort von `create` und `write` (Task 036) sind keine Fehlercodes:
  Sie stehen neben einem Erfolg, ohne `isError` — gespeichert ist. Das Werkzeug `sync` meldet Fehler in
  derselben Form; seine Codes stehen bei **sync (tool)**.
- **fetch_release** — Werkzeug des Nodes: lässt den Hub das neueste Release in `defaults/` einer
  Collection mit Quelle holen (Adresse `<hub>:<collection>`), danach stößt der Node den Abgleich
  an. Liest keine URLs — der Name ist bewusst nicht `fetch`, das bei Assistenten üblich zum Lesen
  von URLs gehört; der Vorgang im Vertrag heißt weiter `fetch`. Vorerst darf es jeder Account,
  der am Hub angemeldet ist (Todo #19). Nie wiederholt; bei unklarem Ausgang darf der Aufrufer
  es erneut anstoßen — dann antwortet der Hub „schon aktuell“.
- **tool** (Werkzeug) — ein MCP-Werkzeug des Nodes für Clients. Gesammelt in `konzept.md`,
  „Werkzeuge“.
- **instructions** (Anleitung für Clients, Task 040) — der feste Text, den der Node jedem
  **client** in der Antwort auf `initialize` mitgibt (Feld `instructions`): das Grundprinzip
  (Hub als einziger Schreiber, Lesen aus der **replica**, Schreiben über den Hub, Sichtbarkeit
  eigener und fremder Änderungen, `sync`), die Adresse `<hub>:<collection>`, `whoami` als
  Einstieg und je Fall die Abhilfe auf der Kommandozeile, dazu der Verweis auf die Doku im Repo.
  Statisch, im Binary (`internal/node/mcpnode/instructions.md`): ohne Version, ohne Namen von
  Node, Hubs oder Accounts, **hidden** derselbe Text. Höchstens 2048 Bytes (`konzept.md`,
  „Werkzeuge“, „Anleitung für Clients“).
- **id** (Kennung) — stabile Kennung eines Dokuments, vom Hub vergeben.
- **journal** (Journal) — fortlaufende Folge der Änderungen eines Hubs.
- **revision** (Stand) — fortlaufende Nummer je Hub über alle Collections, vergeben beim
  Schreiben. Der Node merkt sich je Collection die letzte und fragt „alles seit Revision X“.
- **replica** (Kopie) — der Ausschnitt des Stores auf einem Node: je Hub-Eintrag eine eigene
  SQLite-Datei `replicas/<alias>.db` neben `node.db` (Verzeichnis `0700`), in `db_info` mit
  der Rolle `replica`, der `hub_id`, der `entry_id` und der `generation`. Darin `documents` wie am Hub, aber ohne eindeutigen
  Index auf den Namen — auf dem Node zählt die `id` —, und `sync_state`. Abgeleitet, nie
  selbst beschrieben: Sie enthält genau die Zeilen, die der Hub geliefert hat, und lässt sich
  jederzeit neu abgleichen. Der erste `sync` eines Hub-Eintrags legt sie an; `node hub rm`
  löscht sie mit, ebenso `config import` für Aliase, die im Export fehlen. Eine Replica mit
  fremder Schemafassung, fremder `entry_id` oder eindeutig beschädigt verwirft `sync` und legt
  sie neu an. Lässt sie sich nicht lesen, zeigt `whoami` für ihren Hub `login` `missing` und
  „Replica nicht lesbar“; die übrigen Hubs betrifft das nicht.
- **generation** (Generation der Replica) — Kennung in `db_info` der Replica, eine ULID. Sie
  wechselt bei jeder Neuanlage und jedem Leeren der Replica (andere `hub_id`, Hub aus einer
  Sicherung), sonst nie — auch bei gleicher `hub_id`. `changes` trägt sie je Hub im Cursor und
  meldet `reset`, wenn sie nicht mehr passt.
- **sync_state** — Tabelle der Replica: je Collection der Stand des Abgleichs (`revision`), der
  Zeitpunkt der letzten Seite (`synced_at`) und die Merkmale aus der letzten Seite, **public**
  und **subscribed**.
- **contract** (Vertrag) — die Schnittstelle zwischen Node und Hub, beschrieben in
  [`vertrag.md`](vertrag.md), im Code das neutrale Paket `internal/contract`. Trägt eine
  **Fassung** (`version`, derzeit 1); der Hub nennt sie in jeder Antwort.
- **sync** (Abgleich) — der Vorgang des Vertrags, mit dem ein Node je Collection alles seit
  einer Revision holt, in Seiten; jede Seite ist eine Transaktion in der Replica. Dazu gleicht
  er jede Collection ab, die der Hub als **subscribed** nennt. Collections, die der Hub nicht
  erlaubt oder der Node nicht mehr will (und die nicht fest abonniert sind), entfernt er aus der
  Replica; bei
  anderer `hub_id` oder einem Stand über der Revision des Hubs gleicht er von vorn ab.
  Kommando: `kephalaion node sync [<alias>]`, über `transport local`, `http` oder `https`;
  scheitert ein Hub-Eintrag, laufen die übrigen weiter, der Exit-Code ist 1. **Im
  Hintergrund** gleicht `serve` selbst ab: beim Start je Hub-Eintrag, danach je
  `sync_interval`, jeder Eintrag für sich, `ssh` übergangen; dazu außer der Reihe, wenn ein
  Schreibvorgang über MCP ihn
  für seinen Hub **anstößt** (nach Erfolg und nach unklarem Ausgang, auch bei `sync_interval`
  `0`; läuft schon einer, folgt genau einer). Beide halten das Ergebnis in `hub_sync` fest.
  Ein Client fordert einen Abgleich über das Werkzeug `sync` an und wartet auf das Ergebnis
  (**on-demand sync**).
- **on-demand sync** (Abgleich auf Anforderung, Task 042) — ein Client des Nodes fordert den
  Abgleich eines Hub-Eintrags an und bekommt dessen Ergebnis zurück, ohne die Datenbank des
  Nodes zu öffnen: über das Werkzeug **sync (tool)**. Der Abgleich läuft immer im Prozess von
  `serve`, über den Abgleich im Hintergrund; das Werkzeug öffnet die Replica nur lesend. Die
  Antwort kommt erst, wenn ein Abgleich des Eintrags geendet hat, der **nach der Anfrage
  begonnen** hat (**started after the request**): Läuft beim Eingang keiner, startet einer, und
  auf ihn wird gewartet; läuft schon einer, gilt erst sein Nachfolger — der laufende kann die
  Änderung, um die es dem Aufrufer geht, verpasst haben. Mehrere Wartende, die während desselben
  laufenden Abgleichs ankommen, teilen sich den einen Nachfolger; gedrosselt wird nicht. Wirkt
  auch bei `sync_interval` `0`. Gewartet wird höchstens die **wait limit** (Wartefrist), eine
  feste Zahl im Node: 40 s. Läuft sie ab oder bricht der Aufrufer ab, läuft der Abgleich im
  Hintergrund weiter; ein Erfolg ist beides nie. Kein Schreibvorgang des Vertrags: kein
  **request_id**, keine Zeile in **actions** — es ist der vorhandene Vorgang **sync**.
- **sync (tool)** (Werkzeug `sync`, Task 042) — Werkzeug des Nodes für den **on-demand sync**.
  Eingabe: `hub`, der Alias des Hub-Eintrags; ohne das Feld gilt bei nur einem Hub dieser (der
  eine Hub, an dem der Aufrufer gültig angemeldet ist, sonst der einzige Eintrag des Nodes —
  dieselbe Regel wie für den fehlenden Hub-Teil einer **address**). Aufrufen darf, wer am Hub
  des Eintrags gültig angemeldet ist (`login` `ok`); angestoßen wird erst danach. Antwort: `hub`
  und unter `sync` der Stand nach dem Abgleich wie in `whoami`. Ein Erfolg (ohne `isError`) ist
  zugesichert eindeutig: `sync.revision` steht in der Antwort (Wert ab 0; `0` für einen
  Hub-Eintrag ohne gewünschte Collection), `sync.last_error` ist leer, `sync.last_success` ist
  der Zeitpunkt des abgewarteten Abgleichs. `revision` ist der Stand der Replica beim Antworten
  und nicht als monoton zugesichert. Jeder Fehler trägt `error.code` und `error.message` wie bei
  den **write error codes**, mit denselben zwei Ausnahmen (ein Aufruf, den der Aufrufer abbricht;
  Argumente, die schon das SDK ablehnt). Die Codes: `invalid` (`hub` ist kein gültiger Alias,
  oder `hub` fehlt und die Regel ergibt keinen Hub), `not_readable` (der Aufrufer ist am Hub
  nicht gültig angemeldet; **hidden** auch für jeden Alias, gleich ob es ihn gibt),
  `unknown_hub` (nicht **hidden**: kein Hub-Eintrag mit dem Alias — nie ein Rückfall auf den
  einzigen Hub), **never_synced**, `unsupported` (Transport `ssh`, oder ein Eingang ohne
  wartenden Anstoß), **sync_timeout**, `unreachable` (Hub nicht erreicht; auch eine Antwort
  ohne Fehler des Vertrags, etwa von einem Proxy vor einem gestoppten Hub), `unauthenticated`
  und `unsupported_version` (durchgereicht wie bei den Werkzeugen, die schreiben), `hub_refused`
  (der Hub lehnt mit einem Fehler des Vertrags ab, oder seine Antwort passt nicht zur Anfrage)
  und `internal`. `unknown_hub` und `hub_refused` waren bis Task 042 nur Codes der **account
  routes** und sind nun auch Codes dieses Werkzeugs. `internal` deckt hier neben `node.db` und
  einer Replica, die sich nicht lesen oder schreiben lässt, auch zwei Fälle des Wartens ab: Der
  Hub-Eintrag wurde währenddessen entfernt oder unter demselben Alias neu angelegt, oder `serve`
  endet. Die Meldung nennt jeweils die Abhilfe — beim ersten: den Aufruf wiederholen; beim
  zweiten: wiederholen, sobald der Node wieder läuft. Die Meldung eines gescheiterten Abgleichs
  ist der Alias mit dem festen Satz je Art (wie `last_error` in `whoami`), nie der Fehlertext
  des Abgleichs: Der kann die Adresse des Hubs nennen. Kommando dazu: `kephalaion node sync` auf
  einem **pure client** oder mit `--node`.
- **never_synced** (Code, Task 042) — Fehlercode des Werkzeugs **sync (tool)**: Der Hub-Eintrag
  hat noch keine Replica (wie `never_synced` im Stand des Abgleichs von `whoami`). Den ersten
  Abgleich macht `kephalaion node sync <alias>` am Rechner des Nodes; die Meldung sagt, dass die
  Abhilfe dort liegt, nicht beim Client. Geprüft vor der Anmeldung: Ohne Replica ist jede
  Anmeldung `invalid`. **Hidden** ist die Antwort stattdessen `not_readable`; ein Client hinter
  einem Proxy sieht den Code also nur, wenn er an einem anderen Hub des Nodes gültig angemeldet
  ist.
- **sync_timeout** (Code, Task 042) — Fehlercode des Werkzeugs **sync (tool)**: Die **wait
  limit** (40 s) ist abgelaufen, bevor der abgewartete Abgleich geendet hat. Er heißt nicht, dass
  der Abgleich gescheitert ist: Der läuft im Hintergrund weiter, und gegen einen Hub, der hängt,
  ist dieser Code die Regel, nicht `unreachable`. Die Meldung nennt die Frist als Zahl.
- **hub_sync** (Stand des Abgleichs) — Tabelle in `node.db`: je Hub-Eintrag letzter Erfolg und
  letzter Fehler mit Zeit und Art (`error_kind`: `connect`, `unreachable`,
  `unauthenticated`, `unsupported_version`, `hub`, `protocol`, `replica`); ein Erfolg leert
  den Fehler. Geschrieben von `serve` und `node sync`, gezeigt von `status` und `whoami`.
  Abgeleitet: nicht im Export; `node hub rm` und `config import` räumen mit ab.
- **page** (Seite) — eine Antwort des Abgleichs: ganze Revisionen, bis die **page size**
  (Seitengröße, Zeilen je Seite, Standard 500, am Hub höchstens 5000) erreicht ist; eine
  einzelne größere Revision kommt ganz. **until** (`bis`) ist die Revision, bis zu der der
  Node danach alles hat — auf der letzten Seite, auch einer leeren, die Revision des Hubs
  (**hub_revision**); **more** (`mehr`) sagt, dass eine weitere Seite folgen kann. Der Node
  setzt den Stand jeder angefragten Collection auf max(`since`, `until`), nie zurück.

## Zugriff

- **account** (Konto) — ein Zugang: eine Zugriffsart auf einem Rechner (KI-Sitzung,
  Automatisierung, Leseprozess). Name, Token, Rechte je Collection; gehört einem **user**.
  Liegt auf genau einem Rechner — eine Regel, die nicht geprüft wird; ein zweiter Rechner mit
  demselben Token verliert den Zugang beim ersten `rotate`. Am Hub
  `kephalaion hub account add|list|show|set|rm|lock|unlock|grant|revoke|token`: User,
  Beschreibung, gesperrt und den maßgeblichen Hash führt die lokale Tabelle **accounts**; die
  Rechte je Collection stehen in den `SYSTEM:A:`-Zeilen, bei einem gesperrten Account gemerkt
  in `accounts` (`locked_rights`). Name gemeinsam mit den Nodes eindeutig.
- **user** (Nutzer) — wem ein Account gehört; ein Merkmal am Account wie ein Tag, ohne Token,
  ohne Rechte, ohne Anmeldung. Setzt nur der Admin (`hub account add|set … --user`); ohne Angabe
  der Name des Accounts. Steht in `accounts` (mit Index, `hub account list --user`), in den
  `SYSTEM:A:`-Zeilen und in `created_by`/`updated_by` der Dokumente; `whoami` nennt ihn. Ein
  User hat meist mehrere Accounts; die **gui** zeigt sie dem **viewer** gleichen Namens und jedem **gui admin**. Namensregel wie bei Accounts, nicht `admin`; er gehört nicht
  zu den gemeinsamen Namen von Nodes und Accounts (`principal_names`) und darf wie ein Node
  heißen.
- **setup token** (Einrichtungstoken) — das Token, das `hub account add` und `hub account
  token` einmal anzeigen: das erste Token des Accounts. Sein erster Vorgang tauscht es per
  `rotate` gegen ein eigenes, danach ist es wertlos — üblich mit **node account setup** durch
  den User selbst; neben **node setup** (mit dem **setup code**) das einzige Kommando, bei dem
  ein Token als Argument kommen darf.
- **setup code** (Einrichtungscode, Task 034) — alles, was ein Node braucht, um sich an einen
  Hub anzuschließen, in einer Zeile: Fassung, Adresse (`public_url` oder `--address`), Alias
  (`alias`, wenn gesetzt), Node-Name und Token des Nodes. Format
  `kephsetup_<base64url ohne Padding>` — der Präfix lässt Scanner wie gitleaks ihn erkennen wie
  `keph_` ein Token; darin JSON (`v` 1, `address`, `alias`, `node`, `token`). Keine CA: Der Hub
  kennt sie nicht. `hub node add <name> [--grant <collection>]… [--address <url>]` und `hub
  node token <name> [--address <url>]` geben ihn genau einmal aus, wenn `public_url` gesetzt
  ist oder `--address` kommt; sonst wie bisher das Token. `--no-code` gibt in jedem Fall das
  Token aus (der Weg über `node hub add … --token-stdin`). **node setup** rotiert das Token
  sofort; danach ist der Code wertlos. Angezeigt nur gekürzt (`kephsetup_…` und die letzten
  vier Zeichen), außer genau einmal bei `hub node add|token`.
- **node setup** — `kephalaion node setup [<code> | --code-stdin] [--alias <alias>] [--ca-file
  <pfad>] [--no-service]` (Task 034): richtet mit einem **setup code** einen Node pro User ein,
  der den Hub abgleicht und bei den Assistenten eingetragen ist — je Schritt eine Zeile, Tokens
  nur gekürzt: Code prüfen (vorher alles, was kein Token braucht), `node init`, falls die Rolle
  fehlt (nicht neben der globalen config), Hub-Eintrag (fehlt er, erst nach gelungenem
  `whoami` gespeichert; steht er mit anderen Angaben da, Abbruch), **node_rotate**, die erlaubten
  Collections abonnieren (ohne die fest abonnierten), `service install` (außer `--no-service`
  oder schon eingerichtet), `node mcp add` wie **--auto**, eine Übersicht zum Schluss.
  Wiederholbar: Ein zweiter Aufruf erkennt am Hub per `whoami`, was gilt — eine liegende
  `.pending` des Eintrags, das gespeicherte Token oder das aus dem Code (ein neuer Code aus
  `hub node token`) — und setzt fort. Der Code darf als Argument kommen, weil er sofort rotiert
  wird (Grenzen: [`konzept.md`](konzept.md), „Einen Node mit einem Code einrichten“). Exit 0
  eingerichtet, 1 Fehler, 2 falscher Aufruf.
- **token** — Geheimnis eines Accounts, Format `keph_<geheimnis>`. Jede Anfrage trägt
  Account-Name und Token. Gespeichert wird nur der Hash. Unabhängig vom Transport.
- **account token** (Account-Token) — das **token** eines Accounts, wenn es von anderen zu
  unterscheiden ist: das, was ein Client als `X-Keph-Token-<hub>` schickt; es liegt meist in
  der Datei **--token-file**
  (`~/.config/kephalaion/tokens/<hub>/<account>.token`). Nicht das Token eines Nodes (**node
  entry**: damit meldet sich der Node selbst am Hub an, `Authorization: Bearer`) und nicht das
  Passwort einer Anmeldung vor dem Hub (Reverse-Proxy). Das **setup token** ist das erste
  Account-Token eines Accounts; nach dem ersten `rotate` gilt das eigene.
- **scope** — ein Recht eines Accounts auf einer Collection, geschrieben
  `<collection>:<recht>`. Ein Account hat mehrere. Gespeichert je Collection in der
  Account-Zeile. Rechte:
  - `read` — hat jeder in der Collection eingetragene Account.
  - `write` — anlegen; Eigenes (`created_by` = eigener User) ändern und löschen; gelöschte
    Namen neu anlegen.
  - `supersede` — Fremdes ändern, ablösen, umbenennen, löschen; `write` ist dafür nicht nötig.
  - `vendor/<name>` — Unter `vendor/<name>/` schreiben: allein dieser Scope zählt dort, ohne
    `write` und unabhängig vom Urheber; anderswo gibt er nichts. Gesetzt mit `hub account
    grant --vendor <name>` (wiederholbar), in der Account-Zeile die Liste `rights.vendor`,
    im Export ab Format 6 (Task 016).
  - **Verzeichnis-Scope** (`dir <pfad>/`) — Unter `<pfad>/` schreiben: anlegen, ändern,
    umbenennen, löschen, ohne `write` und unabhängig vom Urheber; anderswo gibt er nichts.
    Grenze ist ein ganzes Segment (`docs` deckt `docs/…`, nicht `docs2/…`). **Additiv**, anders
    als `vendor/<name>`: Er nimmt niemandem ein Recht — wer `write` oder `supersede` hat,
    schreibt dort weiter wie sonst. Nicht die Wurzel, nicht `vendor` und nichts darunter.
    Gesetzt mit `hub account grant --dir <pfad>` (wiederholbar), in der Account-Zeile die
    Liste `rights.dirs`, im Export ab Format 8. Das einzige Ziel von **dir push** außer
    `vendor/<name>` (Task 021).
  - `replicate` — kein Scope eines Accounts, sondern das Recht eines Nodes: Inhalt und
    Account-Zeilen der Collection abgleichen. Steht am Hub in `node_collections`; eine
    Collection aus der **source list** darf jeder Node abgleichen, ohne Zeile dort.
- **node entry** (Node-Eintrag) — ein Node am Hub: Zeile in `nodes`, Name vom Admin, Token
  (nur der Hash), gesperrt ja/nein. Name gemeinsam mit den Accounts eindeutig.
- **principal_names** (belegte Namen) — Tabelle des Hubs: je Node und Account eine Zeile
  (`name` als Primärschlüssel, `kind` `node` oder `account`). Sichert die gemeinsame
  Eindeutigkeit der Node- und Account-Namen in der Datenbank ab; geschrieben in derselben
  Transaktion wie Anlegen und Entfernen. Abgeleitet aus `nodes` und `accounts`: nicht im
  Export, `config import` baut sie neu auf.
- **hub entry** (Hub-Eintrag) — ein Hub am Node: Zeile in `hubs` in `node.db`, Alias vom
  Node, Name des Nodes am Hub (`node_name`, `--node`), Transport, Adresse, Token, `hub_id`
  (Kopie aus der Replica), `entry_id`.
- **entry_id** — Kennung eines Hub-Eintrags, eine ULID, beim Anlegen vergeben und nie wieder
  vergeben: `node hub rm` und `add` unter demselben Alias ergeben eine neue. Steht in `hubs`
  und in `db_info` der Replica, nicht im Export; `config import` behält sie für Aliase, die
  bleiben. An sie ist jedes Schreiben des Abgleichs gebunden — Seiten der Replica, `hub_id`,
  `hub_sync` —, damit ein Abgleich, der neben `node hub rm|add` oder `config import` läuft,
  nie in einen neuen Eintrag schreibt.
- **hub_id** — Kennung des Hubs, eine ULID, von `hub init` vergeben und in `db_info`
  gehalten; `status` zeigt sie. Am Node ist `db_info.hub_id` der Replica maßgeblich,
  `hubs.hub_id` in `node.db` nur Kopie für Anzeige und Export. Weicht sie ab, gleicht der Node
  von vorn ab. Eine neue vergibt außer `hub init` nur **hub reset-id** — für einen Hub, der aus
  einer Sicherung zurückgespielt wurde: Eine Sicherung (**hub backup**) trägt die `hub_id` ihres
  Hubs, und ohne den Wechsel bemerkte ein Node den älteren Stand nur, solange seine Replica über
  der Revision des Hubs liegt.
- **grant** / **revoke** — `kephalaion hub node grant <node> <collection>`: gibt einem Node
  `replicate` auf eine Collection; `revoke` nimmt es zurück. `kephalaion hub account grant
  <name> <collection> [--write] [--supersede] [--vendor <name>]… [--dir <pfad>]…` setzt die
  Rechte eines Accounts in einer Collection vollständig (ohne `--write` wird `write` entzogen,
  ohne `--vendor` jeder Scope `vendor/<name>`, ohne `--dir` jeder **Verzeichnis-Scope**);
  `revoke` macht seine Zeile zur Löschmarke.
- **lock** / **unlock** — `kephalaion hub node lock <name>`: sperrt einen Node; `unlock` hebt
  die Sperre auf. `hub account lock` macht alle Zeilen eines Accounts zu Löschmarken und merkt
  seine Rechte; `unlock` legt sie wieder an.
- **admin** — Account und User, als die die CLI am Hub handelt; steht in `created_by` und in
  `actions`. Als Account- und Node-Name reserviert (`ident.CheckPrincipalName`). Nicht der
  **gui admin** (Rolle `kephalaion.admin` am Proxy, nur lesen in der **gui**).
- **actions** (Protokoll) — Tabelle des Hubs: wer (Account, nicht User) wann was getan hat. `subject` nennt das
  Ziel einer Handlung ohne Dokument — Collection, Node oder `<node>:<collection>`. Ein
  Schreibvorgang über einen Node trägt je Dokument eine Zeile mit `account`, `carrier` (der
  Node) und `action` (`create`, `update`, `delete`, `rename`) unter der Revision des Vorgangs;
  die CLI am Hub schreibt `admin` ohne Träger. **node_rotate** schreibt `node.rotate` mit dem
  Node als `account`, `carrier` und `subject`, ohne Revision; **hub reset-id** schreibt
  `hub.reset_id` als `admin` mit der bisherigen `hub_id` als `subject`.
- **--token-stdin** — liest ein Token als eine Zeile von der Standardeingabe. Ein Token wird
  nie als Argument übergeben und nur gekürzt angezeigt (`keph_…` und die letzten vier
  Zeichen).
- **--token-file** — eine Datei, die das Token eines Accounts als eine Zeile hält (`0600`), bei
  `node account rotate|check` (**node account setup** schreibt sie selbst); üblicher Ort `~/.config/kephalaion/tokens/<hub>/<account>.token`,
  `<hub>` der Alias des Hub-Eintrags. Daneben **pending** (`<datei>.pending`): das neue Token eines
  laufenden `rotate`, geschrieben vor dem Aufruf; nach Erfolg ersetzt es die Datei, bei
  unklarem Ausgang bleibt es, bis `check` es klärt. Bei **node account setup** liegt nur
  `.pending` (das Einrichtungstoken kommt als Argument oder über stdin); ein zweiter Aufruf
  von `setup` klärt sie über **/account/check**, **node account list** zeigt sie.
- **check** — `kephalaion node hub check <alias>`: `whoami` am Hub, zeigt Erreichbarkeit,
  Node-Namen und erlaubte Collections und merkt beim ersten Kontakt die `hub_id`. Bei `https`
  erklärt es, was schiefgeht: Zertifikat nicht vertraut (mit Aussteller; `--ca-file`?), gilt
  nicht für den Host, abgelaufen; der Proxy antwortet, aber der Hub dahinter nicht (502,
  503); die Host-Prüfung des Hubs schlägt fehl (403: setzt der Proxy `Host`?); der Pfad ist
  nicht der Hub (404 ohne Vertragsform: fehlt **/hub** am Ende der Adresse, oder kennt der
  Proxy die Route nicht?); eine Anmeldung des Proxys (401: Route hinter `forward_auth`, oder
  die Adresse ohne `/hub` landet in der Anmeldung vor dem Rest).
  `kephalaion node account check <hub> <account>`: `whoami` mit Account-Teil, ob ein Token
  gilt; löst ein liegengebliebenes `pending` auf. Es braucht die eigene `node.db` mit
  Hub-Eintrag; ohne sie prüft **node account list** über einen Node (**/account/check**).
- **node account setup** — `kephalaion node account setup <hub> <account> [<token> |
  --token-stdin] [--node <url> [--ca-file <pfad>]]` (Task 028): Der User richtet seinen Account
  mit dem **setup token** selbst ein, ohne eigenen Node und ohne Zugriff auf `node.db` — über
  einen Node, den er erreicht: ohne `--node` `listen` der config des Users bzw. der globalen
  (auf der VM `http://127.0.0.1:7433`), sonst die **node address** (`https://<name>/kephalaion`);
  steht in der config kein Node, ist `--node` Pflicht. Zuerst alles ohne Token: Adresse, keine
  Token-Datei da, Node antwortet (`initialize` ohne Token). Dann erzeugt es das neue Token,
  legt es als **pending** ab (`0600`), lässt den Node über **/account/rotate** rotieren,
  schreibt `tokens/<hub>/<account>.token` (`0600`) und trägt den Node bei den Assistenten ein —
  mit dem Node aus der config wie **--auto**, mit `--node` wie `node mcp add --node <url> --hub
  <hub>`. Je Schritt eine Zeile, Tokens nur gekürzt. Liegt schon eine **pending**, rotiert es
  nicht, sondern klärt sie über **/account/check**: Gilt sie, wird sie die Token-Datei; gilt
  sie nicht, aber das Einrichtungstoken, wird sie gelöscht (dann `setup` erneut); sonst bleibt
  sie, mit Hinweis auf den Admin (`hub account token`). Das Einrichtungstoken darf als Argument
  kommen, weil es sofort rotiert wird (Grenzen: [`konzept.md`](konzept.md), „Einrichten durch
  den User“). Exit 0 eingerichtet, 1 Fehler, 2 falscher Aufruf, 3 geklärt — erneut aufrufen.
- **node account list** — `kephalaion node account list [--node <url> [--ca-file <pfad>]]
  [--json]` (Task 028): alle Token-Dateien des Linux-Users unter `tokens/` (`<account>.token`
  und **pending**) mit Hub, Account, Datei, Zustand, User und Collections — gefragt beim Node
  über **/account/check**, je Datei genau eine Anfrage, nicht in einer eigenen Datenbank;
  Adresse wie bei **node account setup**. Zustände: **gültig**, **ungültig**, **unbekannt** (der
  Node kennt den Hub nicht), über einen Proxy **ungültig oder unbekannt** (die verdeckte
  Antwort trennt beides nicht), **nicht geprüft** (Node oder Hub nicht erreichbar, der Hub
  nimmt den Node nicht an), **unlesbar** (die Datei hält kein gültiges Token; keine Anfrage).
- **--create** — `kephalaion node hub add <alias> --transport local --create`: legt den Node
  am Hub derselben config an und trägt sein Token direkt in `node.db` ein, ohne es anzuzeigen.
- **name rule** (Namensregel) — Namen von Collections, Nodes, Accounts und Hub-Aliasen:
  `[a-z0-9][a-z0-9._-]{0,62}`, kein `:`, kein Präfix `system` in beliebiger Schreibweise;
  Accounts und Nodes dürfen nicht `admin` heißen.
- **SYSTEM:** — reservierter Präfix im Namen eines Dokuments, nur der Hub schreibt ihn.
  `SYSTEM:A:<account>` ist die Zeile eines Accounts in einer Collection.
- **carrier** (Träger) — der Node, der eine Anfrage an den Hub trägt; meldet sich mit seinem
  eigenen Token an. Das Token des Accounts steht in der Anfrage.
- **rotate** — ersetzt das Token eines Accounts: altes Token zur Anmeldung, Hash des neuen.
  Erster Vorgang jedes Accounts; eine eigene Begrüßung gibt es nicht. Vorgang des Vertrags,
  nie wiederholt; ein Schreibvorgang mit einer Zeile `rotate` in `actions`. Am Node das
  Kommando `kephalaion node account rotate <hub> <account> (--token-file pfad |
  --token-stdin)` — ein CLI-Kommando, kein MCP-Werkzeug. Ohne eigenen Node rotiert ein Client
  über den Node: **node account setup** und **/account/rotate**; das neue Token erzeugt dann
  der Client.
- **node_rotate** — Vorgang des Vertrags (Task 034): ersetzt das Token des Nodes selbst — das
  bisherige zur Anmeldung, Hash des neuen. Nie wiederholt; ein unklarer Ausgang wird über
  `whoami` mit dem neuen Token geklärt. Am Hub eine Zeile `node.rotate` in `actions`, keine
  Revision. Das neue Token liegt vorher in der **.pending** des Hub-Eintrags:
  `hub-<entry_id>.pending` neben der `node.db` (`0600`; `entry_id` im Namen und im Inhalt, nicht
  im Export, `node hub rm` und `config import` räumen sie ab). Übernommen heißt: erst in
  `node.db`, dann die Datei gelöscht; verworfen wird sie nur, wenn ein anderes Token per
  `whoami` nachweislich gilt oder der Hub eindeutig abgelehnt hat. Ein Hub vor Task 034 kennt den
  Vorgang nicht: Abbruch mit dem Hinweis, erst den Hub zu aktualisieren.
- **node hub rotate** — `kephalaion node hub rotate <alias>` (Task 034): **node_rotate** für einen
  Hub-Eintrag, über `local`, `http` oder `https` (`ssh` noch nicht). Liegt eine `.pending` des
  Eintrags, rotiert es nicht, sondern klärt sie. Exit 0 rotiert (auch: die liegende `.pending`
  galt und ist übernommen), 1 Fehler, 2 falscher Aufruf, 3 die `.pending` galt nicht und ist
  verworfen — erneut aufrufen. Den ersten Wechsel nach dem Einrichten macht **node setup**.
- **whoami** — Vorgang des Vertrags: bestätigt den Node, nennt die `hub_id` und seine
  erlaubten Collections (dazu `public` und `subscribed` unter ihnen) und prüft wahlweise einen
  Account (`valid`). Am Node auch ein
  MCP-Werkzeug für Clients: Version, `update` (neueste Version und Weg, aus der Antwort, die
  `serve` höchstens einmal am Tag bei GitHub holt), je Hub-Eintrag `login` (`ok`, `invalid`, `missing`),
  Node-Name und Stand des Abgleichs (`sync`), bei `ok` Account, User und Collections mit
  Rechten (`rights`, als Text je Recht) und Verzeichnis-Scopes (`dirs`, immer eine Liste); dazu
  `unknown_hubs`, die Aliase aus Headern ohne Eintrag. Nie Token, Hash, Adresse, Transport
  oder `hub_id`. Über einen Proxy ohne gültige Anmeldung **hidden**: nur `hidden: true`, leere
  `hubs` und `unknown_hubs`. Den Eingang der **gui** mit Account und Token, `POST
  /gui/api/whoami` (Task 020), gibt es seit Task 026 nicht mehr; die **gui** fragt
  **gui/api/user**.
- **node whoami** — `kephalaion node whoami [<account>] [--hub <alias>] [--json]`: ohne
  Account Version, je Hub Node-Name und Stand und die Accounts, die der Node aus seinen
  Replicas kennt; mit Account die Antwort des Werkzeugs `whoami` für ihn (`login: ok`, wo er
  lebende `SYSTEM:A:`-Zeilen hat, sonst `missing`), aus derselben Funktion. Ohne Token.

## Auslieferung

- **release** — eine veröffentlichte Version auf GitHub, erzeugt aus einem Git-Tag `v*`. Die
  Version ist der Tag; eine `VERSION`-Datei gibt es nicht. Trägt die Assets.
- **asset** — eine Datei an einem Release: je Plattform ein nacktes Binary
  `kephalaion-<os>-<arch>`, dazu `SHA256SUMS` und `install.sh`.
- **SHA256SUMS** — Asset mit den SHA-256-Prüfsummen der Binaries eines Releases, nicht
  mehr. Prüft die Unversehrtheit, nicht die Herkunft.
- **latest** — das neueste veröffentlichte Release ohne Suffix; so, wie die GitHub-API es
  unter `releases/latest` nennt.
- **prerelease** (Vorabversion) — ein Release, dessen Tag ein Suffix trägt
  (`v0.2.0-rc1`). Nie `latest`; nur ausdrücklich per Version zu erreichen.
- **dev build** (Entwicklungs-Build) — ein Binary, das nicht aus einem Release stammt. Trägt
  die Version `dev`, dazu den Commit aus `git describe`; seine eingebettete Erweiterung für
  VS Code trägt `0.0.0`.
- **version** — `kephalaion version`: zeigt Version, Commit, Go-Version, Plattform und die
  Version der eingebetteten Erweiterung für VS Code.
- **vscode** — `kephalaion vscode`: die Erweiterung für VS Code, eingebettet im Binary mit
  dessen Version (`vX.Y.Z[-…]` → `X.Y.Z`). `install [--code <cli>]` installiert sie mit dem CLI
  des Editors (`code`, `code-insiders`, `cursor`, `codium`) und `--force`, als eigener User,
  nie über sudo; `vsix -o <datei>` schreibt nur die Datei; `status` zeigt die eingebettete und
  die installierten Fassungen je Editor. Ein Binary **ohne Erweiterung gebaut** (ohne
  Node.js) sagt das.
- **upgrade** — `kephalaion upgrade`: ersetzt das laufende Binary durch das Binary eines
  Releases, nach Prüfung gegen `SHA256SUMS`, atomar. Stuft nie von selbst zurück. Ohne
  Schreibrecht bricht es vor dem Download mit dem Weg ab; nach Erfolg startet es einen
  laufenden Dienst pro User neu und installiert mit dem neuen Binary die Erweiterung für
  VS Code neu, wo sie installiert ist (nur Warnungen). `--check` sagt, ob es eine neuere Version gibt, ob sich dieses
  Binary selbst ersetzen kann (**self upgrade**, Schreibrecht in seinem Verzeichnis) und den
  Weg (**method**: `self`, `explicit` für einen dev build, `admin` global, `manual`);
  `--check --json` dasselbe als JSON, dieselbe Struktur wie das Feld `update` in `whoami`.
- **auto upgrade** — `kephalaion upgrade --auto [--json]` (Task 036): prüft, ob ein Upgrade
  ansteht und ob es ohne Menschen gehen darf, und führt es nur dann aus; das Ergebnis ist
  **outcome** (`upgraded`, `current`, `skipped`, `failed`) mit **reason** und `hint`. Global,
  bei einem Hub in der config, einem dev build oder einem Hub des Nodes, der kein mindestens so
  neues **release** nennt, ändert es nichts. Vor dem Ersetzen die **Probe** (`upgrade
  --preflight --json`): Das neue Binary öffnet die Datenbanken und antwortet `ok` oder **veto**;
  nach dem Neustart muss der Node die Zielversion melden, sonst der **Rückweg** (das alte Binary
  lag als **Rückweg-Datei** `.kephalaion-upgrade-backup-<version>-…` daneben). Eine **Sperre**
  (`.kephalaion-upgrade.lock` neben dem Binary) hält parallele Läufe auseinander. Ein Signal vor
  dem Ersetzen bricht ab (**interrupted**), eines danach wird nur vermerkt; die **Höchstdauer**
  vom Signal bis zum Ende ist 75 s mit laufendem Dienst, 5 s ohne (Task 037). Ein **ausstehender
  Neustart** — das Binary ist aktuell, der Node läuft noch mit einem älteren Release — wird
  nachgeholt. Einzelheiten: [`installation.md`](installation.md), „Upgrade: was Kephalaion
  meldet“.
- **install.sh** — Installationsskript für die Erstinstallation pro User nach
  `~/.local/bin/kephalaion`; liegt im Repo und hängt an jedem Release. Nennt am Ende die
  nächsten Schritte (Rollen, `service install`, `vscode install`, wenn ein Editor-CLI im
  `PATH` ist).
- **user installation** (Installation pro User) — Binary, config, Daten und Dienst gehören
  einem User: `~/.local/bin`, `~/.config/kephalaion/`, `~/.local/share/kephalaion/`, systemd
  `--user` bzw. LaunchAgent (`service install`). Linux und macOS.
- **linger** — systemd-Einstellung je User (`loginctl enable-linger`): Seine Dienste laufen auch
  ohne Anmeldung. `service install` schaltet es nicht ein; ist ein Hub eingerichtet, nennt es
  den Befehl.
- **system installation** (globale Installation) — ein Dienst für alle User eines Rechners,
  nur Linux mit systemd: `/usr/local/bin/kephalaion`, Systembenutzer `kephalaion`,
  `/etc/kephalaion/config.yaml` (Verzeichnis gehört `kephalaion`, `0755`; config `0644`),
  `/var/lib/kephalaion/` (`0700`), System-Unit aus `service unit --system`; eingerichtet per
  Ansible oder von Hand nach [`installation.md`](installation.md). Die User sind nur Clients.
  Gebaut für User auf dem Rechner selbst, über Loopback; Devcontainer noch nicht (siehe
  **devcontainer**). Je Rechner gibt es genau eine der beiden Arten (`konzept.md`,
  „Installation und Betrieb“).
- **service** (Dienst) — `kephalaion service install|uninstall|status`: richtet den Dienst pro
  User ein, der `serve` startet, entfernt und zeigt ihn — unter Linux die Benutzer-Unit
  `~/.config/systemd/user/kephalaion.service` (systemd `--user`), auf macOS den LaunchAgent
  `io.github.kephalaion`. `kephalaion service unit --system` gibt die System-Unit der globalen
  Installation aus, die Ansible oder der Verwalter ablegt; `service unit` ohne `--system` die
  Unit bzw. den LaunchAgent pro User. Festgelegt am 2026-09-26; `init` richtet keinen Dienst
  ein, es nennt nur den nächsten Schritt.
- **unit** (Unit) — die Datei, mit der systemd einen Dienst startet; hier `kephalaion.service`,
  pro User oder global (System-Unit). Erzeugt vom Binary, damit sie zur Version passt.
- **LaunchAgent** — das Gegenstück auf macOS: eine plist unter `~/Library/LaunchAgents/`,
  geladen von launchd für den angemeldeten User. Label `io.github.kephalaion`.
