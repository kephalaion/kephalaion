---
title: Kephalaion — Installation und Betrieb
description: Wie Kephalaion ohne Clone installiert, als Dienst betrieben und aktualisiert wird — pro User (Linux, macOS) und global für alle User eines Linux-Rechners, von Hand, mit Ansible oder durch eine KI.
---

# Installation und Betrieb

Diese Anleitung gilt für Menschen, für Ansible und für eine KI gleichermaßen: Jeder Schritt
steht mit seinem Befehl da, die festen Angaben für eine Automatisierung stehen gesammelt im
letzten Abschnitt. Die Entscheidungen dahinter stehen in [`konzept.md`](konzept.md),
„Installation und Betrieb“, die Begriffe in [`begriffe.md`](begriffe.md).

Diese Datei beschreibt immer das Release, zu dem sie gehört:
`https://raw.githubusercontent.com/kephalaion/kephalaion/main/docs/installation.md` ist die
Anleitung zum neuesten Release (`main` trägt nur veröffentlichte Stände), mit einem Tag statt
`main` die zu genau dieser Version, etwa `…/kephalaion/v0.2.0/docs/installation.md`.

## Überblick

Es gibt zwei Arten, Kephalaion zu betreiben, und **je Rechner genau eine**: Beide wollten
dieselben Ports, und ein Client wüsste nicht, welchen Node er meint. Keine braucht Git oder Go;
Binary und `SHA256SUMS` kommen aus dem Release.

| | pro User | global |
|---|---|---|
| Für | einen Menschen auf seinem Rechner | alle User eines Rechners |
| Plattform | Linux, macOS | nur Linux, mit systemd |
| Binary | `~/.local/bin/kephalaion`, gehört dem User | `/usr/local/bin/kephalaion`, root, `0755` |
| Installiert durch | `install.sh` | Ansible oder der Verwalter, nach dieser Anleitung |
| Läuft als | der User | Systembenutzer `kephalaion` |
| config | `~/.config/kephalaion/config.yaml` | `/etc/kephalaion/config.yaml`, `0644` |
| Verzeichnis der config | gehört dem User | `/etc/kephalaion/`, gehört `kephalaion`, `0755` |
| Daten | `~/.local/share/kephalaion/`, `0700` | `/var/lib/kephalaion/`, gehört `kephalaion`, `0700` |
| Dienst | `kephalaion service install`: systemd `--user` bzw. LaunchAgent | System-Unit aus `kephalaion service unit --system` |
| Log | `journalctl --user -u kephalaion`, auf macOS `~/.local/state/kephalaion/serve.log` | `journalctl -u kephalaion` |
| Upgrade | der User: `kephalaion upgrade` | der Verwalter: Ansible oder `sudo kephalaion upgrade && sudo systemctl restart kephalaion` |

Pro User folgen die Orte `XDG_CONFIG_HOME`, `XDG_DATA_HOME` und `XDG_STATE_HOME`, auf macOS
ebenso. Global sind die Orte fest.

**Die config wird ohne Angabe gefunden**, in dieser Reihenfolge: `--config`,
`KEPHALAION_CONFIG`, die config des Users (wenn es sie gibt), `/etc/kephalaion/config.yaml`
(wenn es sie gibt), sonst der Ort des Users — dort legt `init` sie an. `kephalaion status`
zeigt, welche gilt und woher (`Quelle:`). Gibt es die config des Users und die globale
nebeneinander, meldet `status` zwei Arten auf einem Rechner als Fehler; der Weg ist, die
Installation pro User zu entfernen (unten).

**Global ist bisher nur für User auf dem Rechner selbst gebaut:** Der Node lauscht auf
Loopback (`127.0.0.1:7433`), das teilen alle User eines Rechners. Devcontainer erreichen ihn
noch nicht, weder global noch pro User; die beiden vorgesehenen Wege stehen in `konzept.md`,
„Devcontainer“.
Der Hub dagegen ist von anderen Rechnern erreichbar — über einen Reverse-Proxy auf seinem
Rechner, siehe „Hub für Nodes anderer Rechner“. Über denselben Proxy auch der MCP-Eingang des
Nodes, für Clients ohne eigenen Node (seit Task 023), siehe „Node für Clients anderer
Rechner“.

## Pro User

### Installieren

```sh
curl -fsSL https://github.com/kephalaion/kephalaion/releases/latest/download/install.sh | sh
```

Das Skript lädt das Binary der Plattform und `SHA256SUMS` aus dem neuesten Release, prüft die
Prüfsumme und legt das Binary atomar nach `~/.local/bin/kephalaion`. Liegt `~/.local/bin`
nicht im `PATH`, nennt es die Zeile fürs Shell-Profil. Eine bestimmte Version, ohne Frage an
die GitHub-API:

```sh
curl -fsSL https://github.com/kephalaion/kephalaion/releases/latest/download/install.sh | KEPHALAION_VERSION=v0.2.0 sh
```

**macOS:** Nur über `curl` bzw. `install.sh` laden, nicht über den Browser — eine im Browser
geladene Datei trägt die Quarantäne-Markierung, und macOS verweigert das nicht notarisierte
Binary. `~/.local/bin` steht auf macOS meist nicht im `PATH`; `install.sh` nennt die Zeile
für `~/.zshrc`.

### Erweiterung für VS Code

Die Erweiterung steckt im Binary und trägt seine Version. `install.sh` installiert sie gleich
mit, wenn das Editor-CLI im `PATH` eindeutig ist — dieselbe Wahl wie `vscode install` ohne
`--code`. Stehen mehrere zur Wahl, nennt es den Befehl mit `--code`; scheitert die Installation,
bleibt es bei einem Hinweis, und die Installation des Binarys gilt trotzdem. Von Hand, als
eigener User, nicht über sudo:

```sh
kephalaion vscode install                # VS Code; Cursor, VSCodium, Insiders: --code cursor usw.
kephalaion vscode status                 # eingebettete und installierte Fassungen
```

Danach im Editor „Developer: Reload Window“. Unter WSL, über SSH oder im Devcontainer aus einem
Terminal dort aufrufen, dann landet sie im Server des Editors. Ohne Editor-CLI im `PATH`:
`kephalaion vscode vsix -o kephalaion.vsix` und „Extensions: Install from VSIX…“. Einzelheiten
in [`vscode.md`](vscode.md), „Installation — ohne Marketplace“.

### Rollen einrichten

Hub und Node werden je mit einem Aufruf eingerichtet, ohne Rückfragen und nie überschreibend
— Einzelheiten im [README](../README.md), „Einrichten“:

```sh
kephalaion node init
kephalaion hub init     # nur, wenn dieser Rechner auch den Hub trägt
```

Gibt es auf dem Rechner die globale config, bricht `init` ohne `--config` ab: Kephalaion ist
dann global eingerichtet.

### Dienst

```sh
kephalaion service install
kephalaion service status
kephalaion status          # Zeile „Dienst:“
```

`service install` schreibt unter Linux die Benutzer-Unit
`~/.config/systemd/user/kephalaion.service` (bzw. unter `$XDG_CONFIG_HOME`) und ruft
`systemctl --user daemon-reload` und `systemctl --user enable --now kephalaion.service`. Die
Unit startet genau dieses Binary mit `serve` (absoluter Pfad), dazu `--config`, wenn die config
nicht unter `~/.config/kephalaion/config.yaml` liegt; `Restart=on-failure`, `RestartSec=5s`,
`WantedBy=default.target`. Auf macOS schreibt es den LaunchAgent
`~/Library/LaunchAgents/io.github.kephalaion.plist` (`RunAtLoad`, `KeepAlive` bei erfolglosem
Ende, Log nach `~/.local/state/kephalaion/serve.log`) und lädt ihn mit `launchctl bootstrap
gui/<uid>`. Läuft der Dienst schon, schreibt `install` neu und startet ihn neu.
`kephalaion service unit` zeigt, was `install` schreiben würde, ohne etwas zu schreiben.

`service install` bricht ab,

- wenn Kephalaion auf dem Rechner global eingerichtet ist;
- ohne systemd (siehe unten);
- wenn keine Rolle eingerichtet ist;
- wenn `kephalaion serve` schon von Hand läuft (Sperre `<db>.lock`) — erst dieses `serve`
  beenden, sonst startete der Dienst immer wieder und scheiterte an der Sperre.

`init` richtet keinen Dienst ein; es nennt am Ende den nächsten Schritt.

**Linger:** Ohne Linger laufen die Dienste eines Users nur, solange er angemeldet ist. Für
den Node reicht das. Für einen Hub, den andere Rechner erreichen sollen, nicht — dann
einmal `loginctl enable-linger` (braucht auf manchen Systemen `sudo`). `service install`
schaltet es nicht selbst ein, nennt es aber, wenn ein Hub eingerichtet ist.

**WSL:** Der Dienst braucht systemd in der WSL (`[boot]` `systemd=true` in `/etc/wsl.conf`).
Die WSL fährt ohne offenes Terminal bzw. VS Code herunter; ein laufender Dienst hält sie
nicht wach.

Log: `journalctl --user -u kephalaion` (Linux), `~/.local/state/kephalaion/serve.log` (macOS).

Exit-Code von `service install`: 0, wenn der Dienst eingerichtet ist und läuft; 1, wenn er
abbricht oder der Dienst danach nicht läuft (dann steht der Zustand da, etwa `activating`,
und der Verweis aufs Log); 2 bei falschem Aufruf. `service status`: 0, wenn die Abfrage
gelang — ob eingerichtet und laufend, steht in der Ausgabe —, 1 ohne systemd oder bei einem
Fehler von `systemctl` bzw. `launchctl`.

### Upgrade

```sh
kephalaion upgrade --check          # nachsehen
kephalaion upgrade                  # auf das neueste Release
kephalaion upgrade --version v0.2.0 # genau diese Version, auch zurück; nötig für einen dev build
kephalaion upgrade --auto           # nur, wenn es gefahrlos geht (für k-playbook und Skripte)
```

`upgrade` prüft die Prüfsumme gegen `SHA256SUMS` und ersetzt das Binary atomar; scheitert
etwas, bleibt das alte unverändert. Danach startet es einen laufenden Dienst pro User neu
(`systemctl --user restart kephalaion.service` bzw. `launchctl kickstart -k
gui/<uid>/io.github.kephalaion`). Danach installiert das neue Binary seine Erweiterung für
VS Code neu, in jedem Editor, in dem sie installiert ist (`kephalaion vscode install --code
<cli>`); scheitert das, bleibt es bei einer Warnung, der Exit-Code ändert sich nicht. Was
`--check` meldet, steht unten unter „Upgrade: was Kephalaion meldet“.

**Einmal beim Übergang:** Das erste `upgrade` auf eine Fassung mit eingebetteter Erweiterung
läuft noch mit dem alten Binary, das die Erweiterung nicht anfasst — danach einmal `kephalaion
vscode install`.

`kephalaion upgrade --auto` (mit `--json` als JSON) prüft erst, ob ein Upgrade ansteht und ob es
ohne Menschen gehen darf, und führt es nur dann aus — auf einem Rechner mit Node pro User, der
als Dienst pro User läuft. Es überspringt ohne jede Änderung, was ein Mensch entscheiden muss:
einen dev build, die globale config (das macht der Verwalter), einen Hub in der config, ein
Binary ohne Schreibrecht, einen Node, der nicht als Dienst pro User mit diesem Binary läuft
(etwa im Devcontainer), einen Hub des Nodes, der noch kein mindestens so neues Release trägt,
und ein Veto des neuen Binarys (etwa eine neue Schemafassung). Vor dem Ersetzen prüft es das
heruntergeladene Binary mit `upgrade --preflight --json`; nach dem Neustart muss der Node mit
der neuen Version antworten, sonst kommt das alte Binary zurück. Was es meldet und was bei jedem
Grund zu tun ist: „Upgrade: was Kephalaion meldet“ unten.

**Einmal beim Übergang auf `--auto`:** Der erste Schritt auf ein Release mit `--auto` (Task 036)
geht von Hand — erst der Hub, global per Ansible, dann `kephalaion upgrade` auf jedem Rechner mit
Node pro User. Ein älteres Binary kennt `--auto` nicht und antwortet mit Exit 2. Danach trägt
der Hub ein Release, das er in `whoami` nennt, und das nächste Release kommt auf den Nodes mit
`--auto`, sobald der Hub es hat.

### Installation pro User entfernen

Nötig auch, bevor der Rechner global eingerichtet wird:

```sh
kephalaion service uninstall                       # Dienst anhalten und entfernen
kephalaion config export --output ~/keph-config.yaml   # wahlweise: Einstellungen sichern (enthält Tokens, 0600)
rm ~/.config/kephalaion/config.yaml                # die config — danach gilt sie nicht mehr
rm -r ~/.local/share/kephalaion                    # Datenbanken und Replicas, wenn sie weg sollen
rm ~/.local/bin/kephalaion                         # das Binary
```

Die Token-Dateien unter `~/.config/kephalaion/tokens/` gehören dem User als Client; sie
können bleiben — auch bei einer globalen Installation meldet sich der User mit seinen Tokens an.

## Global (Linux)

Ein Dienst für alle User eines Rechners, unter dem Systembenutzer `kephalaion`. Die User
betreiben nichts; sie sind Clients mit je einem Account und seinem Token.

**Voraussetzungen:** Linux mit systemd. Eine Installation pro User auf dem Rechner vorher
entfernen (oben) — Kephalaion prüft das bei der globalen Einrichtung nicht; `kephalaion
status` meldet es danach als Fehler.

### Schritte von Hand, in dieser Reihenfolge

```sh
# 1. Binary mit Prüfsumme
VERSION=v0.2.0                                   # das gewünschte Release
case "$(uname -m)" in x86_64) ARCH=amd64 ;; aarch64) ARCH=arm64 ;; esac
BASE="https://github.com/kephalaion/kephalaion/releases/download/$VERSION"
cd "$(mktemp -d)"
curl -fsSLO "$BASE/kephalaion-linux-$ARCH"
curl -fsSLO "$BASE/SHA256SUMS"
sha256sum --check --ignore-missing SHA256SUMS    # muss „OK“ melden
sudo install -o root -g root -m 0755 "kephalaion-linux-$ARCH" /usr/local/bin/kephalaion

# 2. Systembenutzer
sudo useradd --system --user-group --home-dir /var/lib/kephalaion --no-create-home \
  --shell /usr/sbin/nologin kephalaion

# 3. Verzeichnisse und Rechte
sudo install -d -o kephalaion -g kephalaion -m 0755 /etc/kephalaion
sudo install -d -o kephalaion -g kephalaion -m 0700 /var/lib/kephalaion

# 4. Rollen einrichten, als Systembenutzer, immer mit --config und --db
sudo -u kephalaion kephalaion node init --config /etc/kephalaion/config.yaml \
  --db sqlite:///var/lib/kephalaion/node.db
sudo -u kephalaion kephalaion hub init --config /etc/kephalaion/config.yaml \
  --db sqlite:///var/lib/kephalaion/hub.db       # nur, wenn dieser Rechner auch den Hub trägt

# 5. System-Unit aus dem Binary, einschalten, starten
kephalaion service unit --system | sudo tee /etc/systemd/system/kephalaion.service >/dev/null
sudo systemctl daemon-reload
sudo systemctl enable --now kephalaion
systemctl status kephalaion
```

**Rechte:** `/etc/kephalaion/` gehört `kephalaion` (`0755`), die config darin ist `0644` —
für alle lesbar, sie enthält kein Geheimnis und sagt, wo der Node lauscht. So schreibt `init`
sie als Systembenutzer. Der laufende Dienst schreibt dort nie: Die System-Unit hat
`ProtectSystem=strict`, schreibbar ist für ihn nur `/var/lib/kephalaion`. Die config ändert
nur, wer als Systembenutzer ein Kommando aufruft (`sudo -u kephalaion kephalaion …`).
`/var/lib/kephalaion/` ist `0700` und gehört `kephalaion`; die System-Unit hält das mit
`StateDirectory=kephalaion` und `StateDirectoryMode=0700`.

**Die System-Unit** (`kephalaion service unit --system`) startet `/usr/local/bin/kephalaion
serve` als `User=`/`Group=kephalaion` mit `KEPHALAION_CONFIG=/etc/kephalaion/config.yaml`,
`Restart=on-failure`, gehärtet mit `NoNewPrivileges`, `ProtectSystem=strict`, `ProtectHome`
und `PrivateTmp`, `WantedBy=multi-user.target`. Das Binary erzeugt sie, damit sie zu seiner
Version passt; `service unit --system` schreibt nichts.

### Hub-Einträge und Accounts, von Hand

Tokens gehen nie durch Ansible. Die Hub-Einträge des Nodes und die Accounts samt Rechten legt
der Verwalter von Hand an, als Systembenutzer; eingerichtet wird ein Account von seinem User
selbst (Task 028). Ohne `--config` findet `sudo -u kephalaion kephalaion …` die globale config
selbst.

```sh
K="sudo -u kephalaion kephalaion"

# Trägt dieser Rechner auch den Hub: Transport local, der Node legt sich am Hub selbst an.
$K node hub add team --node server --transport local --create
$K hub collection add wissen
$K hub node grant server wissen
$K node collection add team:wissen

# Je User ein Account; das Einrichtungstoken zeigt der Hub genau einmal — der Verwalter gibt es
# dem User (es gilt nur, bis der User es eingetauscht hat).
$K hub account add alice --user alice
$K hub account grant alice wissen --write

# Die mitgelieferten Dateien von k-playbook: eine Collection aus der Liste der Quellen im
# Binary. Der Hub holt das neueste Release selbst, jeder Node gleicht sie von selbst ab (ohne
# grant und node collection add), lesen darf sie jeder Account mit einer Collection auf diesem
# Node; schreiben niemand.
$K hub collection add k-playbook
```

**Einrichten durch den User — der Regelweg.** Der User tauscht das Einrichtungstoken mit einem
Aufruf selbst ein, als er selbst, ohne Zugriff auf `node.db` und ohne `sudo`:

```sh
kephalaion node account setup team alice <einrichtungstoken>     # oder: … --token-stdin
kephalaion node account list                                      # was gilt
```

`setup` findet den Node über die globale config (`listen`, hier `http://127.0.0.1:7433`), prüft
ihn ohne Token, erzeugt das neue Token auf dem Rechner des Users, lässt den Node rotieren (zum
Node und zum Hub geht nur der Hash), schreibt `~alice/.config/kephalaion/tokens/team/alice.token`
(`0600`) und trägt den Node bei den Assistenten des Users ein — je Schritt eine Zeile, Tokens
nur gekürzt. Der Account muss eine Collection haben, die der Node abgleichen darf; den Abgleich
braucht er nicht (direkt nach `add` und `grant` geht es). Ein unklarer Ausgang lässt die Datei
`….token.pending` liegen; derselbe Aufruf klärt ihn, ohne zu rotieren. Das Einrichtungstoken
darf hier als Argument kommen, weil es sofort rotiert wird — auf einem Rechner mit mehreren
Usern sieht jeder die Prozessliste; gilt es beim Rotieren nicht mehr, erzeugt der Verwalter
ein neues (`$K hub account token alice`). Grenzen: [`konzept.md`](konzept.md), „Einrichten durch
den User“.

**Sonderfall: das erste `rotate` durch den Verwalter** — etwa für einen User ohne Shell auf
diesem Rechner. Dann über eine Datei nur für den Systembenutzer, und die Datei übergeben:

```sh
DIR="$(sudo -u kephalaion mktemp -d)"
sudo -u kephalaion sh -c "umask 077; cat > $DIR/alice.token"   # Einrichtungstoken einfügen, Enter, Strg-D
$K node account rotate team alice --token-file "$DIR/alice.token"
sudo -u alice install -d -m 0700 ~alice/.config/kephalaion/tokens ~alice/.config/kephalaion/tokens/team
sudo install -o alice -g alice -m 0600 "$DIR/alice.token" ~alice/.config/kephalaion/tokens/team/alice.token
sudo rm -r "$DIR"
```

Liegt der Hub auf einem anderen Rechner, trägt `node hub add` ihn mit Transport `https`,
Adresse, gegebenenfalls `--ca-file` und dem Token des Nodes ein („Hub für Nodes anderer
Rechner“ unten; README, „Hub und Node auf einem Rechner“); das Token kommt über
`--token-stdin`, nie als Argument.

### Verwalten

Verwaltet wird als Systembenutzer: `sudo -u kephalaion kephalaion status`, `… hub account
…`, `… config set node sync_interval 1m` usw. Ein anderer User sieht mit `kephalaion
status` die globale config (`Quelle: global`), den Zustand der System-Unit und, statt eines
Fehlers an der Datenbank, den Hinweis auf die globale Installation (Exit-Code 0). Am Node
stehen für ihn seit Task 035 zwei Zeilen, die auch pro User erscheinen: `Antwort:` — ob der
Node unter `listen` antwortet (`ja, Version …` oder `nein — <Grund>`; eine Probe ohne Token,
Frist 3 s) — und je Token-Datei unter `tokens/<hub>/` eine Zeile `Anmeldung: <hub>/<account>
gültig|ungültig|nicht geprüft|…`, geprüft über `/account/check` des Nodes beim Hub, dieselbe
Prüfung wie `node account list` (Frist 5 s je Datei, danach `nicht geprüft`; die Erweiterung
für VS Code prüft dagegen mit `whoami` gegen die Replica). Antwortet der Node nicht, geht
keine Anfrage mit Token hinaus, und jede Datei heißt `nicht geprüft`. Ohne Token-Dateien
steht der Hinweis auf `node account setup`; ist das Token-Verzeichnis nicht lesbar (etwa `sudo
-u kephalaion` mit dem `HOME` des Aufrufers), nur der Grund. Kein Token steht in der Ausgabe,
und der Exit-Code ändert sich durch beide Zeilen nie. **Nebenwirkung:** Jede ungültige
Token-Datei ist bei jedem Aufruf von `status` ein Fehlversuch am Node — die Zeile trägt
denselben Hinweis wie `node account list`: die Datei löschen oder neu einrichten. Eine Option,
die Prüfung abzuschalten, gibt es nicht. `kephalaion init` und `kephalaion service install`
brechen für einen anderen User als den Systembenutzer ab.

**`status` auf einem reinen Client (Task 037).** Ein reiner Client liest die config eines
Rechners, auf dem die Rollen laufen, ohne selbst eine Rolle zu tragen — etwa ein Devcontainer,
der die config des Hosts einbindet (global oder pro User) und den Node des Hosts über
`127.0.0.1:7433` erreicht. Dort fehlen die Datenbankdatei und ihr Verzeichnis
(`/var/lib/kephalaion` bzw. das Datenverzeichnis des Host-Users). Fehlen **beide**, meldet
`status` die Rolle als `läuft nicht hier` statt eines Fehlers: beim Node mit `Antwort:` und den
Zeilen `Anmeldung:`, beim Hub ohne beides; das trägt nicht zum Exit-Code bei, und gelten Probe
und Anmeldung, endet `status` mit Exit 0. Fehlt nur die Datei und das Verzeichnis existiert,
bleibt es ein Fehler (Exit 1): Dann ist auf einem eingerichteten Rechner etwas kaputt — die
Datenbank gelöscht oder der Pfad in der config falsch. **Grenze:** Ein ganz gelöschtes
Datenverzeichnis auf einem eingerichteten Rechner sieht genauso aus wie ein reiner Client; eine
Erkennung des Containers gibt es nicht. Eine Datenbank, die der Aufrufer bei der globalen config
mangels Rechten nicht lesen darf, bleibt der Fall oben (Hinweis auf die globale Installation).
Ohne config bleibt `status` wie bisher („Keine Rolle eingerichtet“). Nicht zu verwechseln mit
einem **Client ohne eigenen Node** („Node für Clients anderer Rechner“ unten): Der erreicht
einen Node auf einem anderen Rechner über `https`, ein reiner Client den Node seines Hosts.

**`node sync` auf einem reinen Client (Task 042).** Nach derselben Erkennung — der Abschnitt
`node:` steht in der config, Datenbankdatei und Verzeichnis fehlen beide — öffnet `kephalaion
node sync <alias>` dort keine Datenbank, sondern fordert den Abgleich beim Node des Hosts an
(über MCP, Werkzeug `sync`) und endet mit Exit 0, wenn der abgeglichen hat; früher scheiterte es
mit „Datenbankdatei fehlt“. Mit `--node <url>` nimmt es diesen Weg auf jedem Rechner. Account und
Token kommen wie bei `node dir` aus `tokens/<hub>/` oder den Optionen `--account`,
`--token-file`, `--token-stdin`. Ohne Alias gilt der eine Hub unter `tokens/`; bei mehreren oder
keinem ist es ein falscher Aufruf (Exit 2), der die Aliase nennt. Fehlt nur die Datei, bleibt es
der bisherige Fehler. Was der Node antwortet, steht unter „Einen Abgleich anfordern“ unten.

Die User melden sich am Node wie pro User an: je Hub ein Header-Paar
(`X-Keph-Account-<hub>`, `X-Keph-Token-<hub>`) an `http://127.0.0.1:7433/mcp`, siehe README,
„serve und MCP“. Bei ihren KI-Assistenten tragen sie den Node selbst ein
(`kephalaion node mcp add`, „Bei den Assistenten anmelden“ unten).

## Bei den Assistenten anmelden

Damit die KI-Assistenten des Users die Werkzeuge des Nodes sehen, trägt Kephalaion den Node bei
ihnen als MCP-Server ein — ein Eintrag `kephalaion` je Assistent auf User-Ebene, für alle Hubs,
ohne das Token im Klartext ([`konzept.md`](konzept.md), „Bei den Assistenten angemeldet“):

```sh
kephalaion node mcp status       # je Assistent: eingetragen, fehlt, weicht ab
kephalaion node mcp add          # bei allen gefundenen eintragen (Claude Code, OpenCode, Codex)
kephalaion node mcp add --assistant codex --dry-run   # nur melden, was geschähe
kephalaion node mcp remove --assistant opencode       # nur diesen Eintrag entfernen
```

| Assistent | Eintrag | woher das Token kommt |
|---|---|---|
| Claude Code | `mcpServers.kephalaion` in `~/.claude.json` (über `claude mcp add-json --scope user`) | der Helfer `kephalaion node mcp headers` bei jeder Verbindung |
| OpenCode | `mcp.kephalaion` in `~/.config/opencode/opencode.json(c)` (über `opencode mcp add`) | `{file:~/.config/kephalaion/tokens/<hub>/<account>.token}` |
| Codex | `[mcp_servers.kephalaion]` in `~/.codex/config.toml` (bzw. `$CODEX_HOME`) | der Helfer, wie bei Claude Code |
| VS Code (Copilot) | die Erweiterung für VS Code meldet den Node selbst ([`vscode.md`](vscode.md), „MCP-Server für Copilot“) | aus den Token-Dateien, erst beim Start des Servers |

Beim Verbinden bekommt jeder Client in der Antwort auf `initialize` die **Anleitung für
Clients** (`instructions`): Grundprinzip, Adressen, `whoami` als Einstieg und je Fall die
Abhilfe auf der Kommandozeile; Claude Code führt sie unter „MCP Server Instructions“
([`konzept.md`](konzept.md), „Anleitung für Clients“).

Der Helfer steht mit absolutem Pfad im Eintrag (`/home/<user>/.local/bin/kephalaion node mcp
headers --tokens-dir …`, dazu `--account <hub>=<account>` nur für eine ausdrückliche Wahl):
Assistenten aus einer GUI erben kein `PATH`, und Codex leert die Umgebung. Alles andere in den Dateien bleibt, auch Kommentare.
Gefunden werden die Assistenten über `PATH`; ein nicht gefundener wird übergangen und genannt.

**Wann eingetragen wird:**

- **Von Hand** mit `kephalaion node mcp add` — bei allen gefundenen Assistenten (oder den mit
  `--assistant` genannten), jederzeit wiederholbar; ein richtiger Eintrag bleibt unverändert.
- **Automatisch** am Ende von `install.sh` (`kephalaion node mcp add --auto`, bei einer
  Erstinstallation ohne Wirkung), nach `kephalaion node account rotate` bzw. `check`, wenn
  die Token-Datei unter `~/.config/kephalaion/tokens/` liegt, und nach `kephalaion node account
  setup` (mit dem Node der config ebenso, mit `--node` wie `node mcp add --node … --hub
  <hub>`). Diese Anstöße ändern nur
  Assistenten, die schon einen Eintrag haben; hat noch keiner einen, tragen sie überall ein —
  so entsteht der Eintrag mit dem ersten Account von selbst.
- Ein `remove --assistant <name>` hält gegen die automatischen Anstöße, **nicht** gegen ein
  `add` von Hand ohne `--assistant`. Nach `remove` bei allen tragen die Anstöße wieder überall
  ein.
- **Bekannte Grenzen:** Ein später installierter Assistent bekommt den Eintrag nur über `add`
  von Hand. Ebenso OpenCode, nachdem `add` seinen Eintrag entfernt hat, weil keine Token-Datei
  mehr da war — ein `{file:…}`-Verweis auf eine fehlende Datei machte die ganze config von
  OpenCode ungültig, deshalb nimmt `add` nur vorhandene Token-Dateien auf und bereinigt tote
  Verweise; `status` warnt.

**Welcher Account je Hub:** die ausdrückliche Wahl (`--account`), sonst der Standard-Account des
Hubs, sonst die einzige Token-Datei — siehe „Mehrere Accounts an einem Hub“ unten.

**Nach `rotate`** stimmt der Eintrag ohne Zutun — der Helfer bzw. der Verweis liest die Datei —,
wirksam aber erst mit einer neuen Sitzung des Assistenten bzw. einer Neuverbindung (in VS Code:
den Server „Kephalaion“ neu starten).

**Nach einem Update** des Binarys (`upgrade`, `make dev-install`) jeden Assistenten neu
verbinden: eine neue Sitzung in Claude Code, OpenCode und Codex (bzw. dort den MCP-Server neu
starten), in VS Code „Developer: Reload Window“. Ein Assistent liest die Werkzeuge samt
Output-Schema beim Verbinden. Ändert ein Update ein Schema, kann eine laufende Sitzung die
Antworten gegen das alte prüfen und ablehnen: Die Schemas sind streng
(`additionalProperties: false`), seit Task 024 trägt etwa `read` das Feld `content`.

**Global** trägt jeder User für sich ein, Ansible trägt nichts ein: `kephalaion node account
setup` des Users trägt am Ende selbst ein (oben, „Hub-Einträge und Accounts, von Hand“). Nur
nach dem Sonderfall, dem ersten `rotate` durch den Verwalter, ruft der User nach der Übergabe
der Token-Datei selbst auf — das `rotate` des Systembenutzers schreibt in eine Datei außerhalb
des eigenen `tokens/` und stößt nichts an:

```sh
kephalaion node mcp add
```

**`node mcp headers` ist für die Assistenten, nicht für Menschen:** Es ist die einzige Ausgabe
mit Token und schreibt deshalb nicht in ein Terminal. Die Shell eines KI-Agenten ist aber kein
Terminal — ein Agent ruft es nie gegen echte Token-Dateien so auf, dass die Ausgabe bei ihm
ankommt; höchstens die Schlüssel: `kephalaion node mcp headers | jq -r 'keys[]'`.

Exit-Codes von `add`, `remove` und `status`: 0 fertig, 1 Fehler bei einem Assistenten oder ein
übergangener Hub, 2 falscher Aufruf.

### Mehrere Accounts an einem Hub

Seit Task 037 gibt es je Rechner und Hub einen **Standard-Account**: die Datei
`~/.config/kephalaion/tokens/<hub>/default` neben den Token-Dateien, nur der Name des Accounts
und eine Zeilenschaltung, `0600`, nie ein Token. Alle Clients dieses Rechners lesen ihn — die
Kommandozeile, der Helfer der Assistenten, die Erweiterung für VS Code und Clients wie
k-playbook über die Auskunft (unten, „Auskunft für Clients“). Er steht nicht in der config: Die
beschreibt die Installation, und bei einer globalen gibt es keine des Users; `tokens/` gibt es
bei beiden Arten und im Devcontainer, der es einbindet.

**Reihenfolge der Wahl**, in jedem Client gleich:

1. die eigene Überschreibung des Clients — `--account <hub>=<account>` an `node mcp
   add|headers` und `node client`, `--account <name>` an `node dir`, `kephalaion.accounts` in
   VS Code;
2. der Standard;
3. die einzige Token-Datei.

Trifft nichts zu, **fehlt die Wahl**: Der Hub bekommt keine Anmeldung, und die Kandidaten
werden genannt. Nennt der Standard einen Account ohne Token-Datei, gibt es einen Hinweis, und
die nächste Regel greift. Eine Überschreibung ohne Token-Datei fällt dagegen nicht zurück. Den
ersten Account nach Namen nimmt niemand mehr.

```sh
kephalaion node account default vm             # zeigen: Standard, Token-Dateien, welcher gilt
kephalaion node account default vm alice-wsl   # setzen; der Account braucht eine Token-Datei
kephalaion node account default vm --unset     # entfernen
kephalaion node account list --node …          # Spalte STANDARD markiert ihn je Hub
```

- **`setup`** setzt den Standard, wenn es der erste Account des Hubs ist. Bei jedem weiteren
  bleibt er, und die Ausgabe nennt den Weg, ihn zu ändern. Hat der Hub noch keinen Standard,
  setzt `setup` vorher den bisher einzigen Account als Standard und sagt es — sonst fiele der Hub
  mit dem zweiten sofort in „Wahl fehlt“.
- **`default <hub> <account>`** stößt mit eigenem Node danach `node mcp add --auto` an, wie
  `setup`. Claude Code und Codex: Ohne ausdrückliche Wahl steht im Helfer kein `--account`; er
  löst bei jeder Verbindung auf, ein neuer Standard wirkt dort also ohne `add`. OpenCode trägt
  den Account immer fest im Eintrag (Header und Verweis auf die Token-Datei) — ausdrücklich oder
  aufgelöst ist dort nicht zu unterscheiden: Trägt der Eintrag den bisherigen Standard (gab es
  keinen: die bisher einzige Token-Datei), zieht `default` ihn auf den neuen nach; trägt er einen
  anderen Account, gilt das als ausdrückliche Wahl und bleibt. `default` nennt jeden Eintrag,
  dessen ausdrückliche Wahl vom neuen Standard abweicht, mit dem Weg, sie zu ändern.
- **Ohne eigenen Node** (kein `node:` in der config, etwa ein Client mit `--node https://…`)
  stößt `default` kein `add --auto` an: Claude Code und Codex folgen dem Standard ohne `add`; für
  OpenCode nennt es den Weg `kephalaion node mcp add --node … --assistant opencode --account
  <hub>=<account>`.
- **`node mcp add`** mit `--account <hub>=<account>` schreibt eine ausdrückliche Wahl in den
  Eintrag; sie bleibt bei jedem weiteren `add`, solange ihre Datei da ist. Ohne `--account` lässt
  `add` bei OpenCode den Account im Eintrag stehen, solange seine Token-Datei existiert. Eine
  Wahl wird **nicht mehr aus den Einträgen anderer Assistenten** übernommen; das tut jetzt der
  Standard. Ein Hub ohne Wahl und ohne Standard wird übergangen und genannt (Exit 1), die übrigen
  werden eingetragen.
- **`node mcp status`** nennt je Assistent eine ausdrückliche Wahl, die vom Standard abweicht
  (`Hinweis: ausdrückliche Wahl vm=alice im Eintrag, nicht der Standard bob`), dazu am Ende
  einen Standard ohne Token-Datei.
- **`node dir push|pull`** wählt ebenso: `--account`, der Standard, die einzige Token-Datei;
  fehlt die Wahl, bricht es mit den Kandidaten ab. `--token-file` und `--token-stdin` bleiben,
  wie sie sind (dann ist `--account` Pflicht).

**Umstieg von einer Version vor Task 037:** Jeder alte Eintrag im Helfer trägt `--account` für
jeden Hub, und das bleibt als ausdrückliche Wahl — ein bloßes `add` ändert daran nichts. Damit
die Einträge dem Standard folgen, je Rechner einmal neu einrichten:

```sh
kephalaion node mcp remove
kephalaion node mcp add                 # mit Node der config; sonst wie bisher mit --node … --hub …
```

## Auskunft für Clients

Clients außerhalb dieses Repos — etwa k-playbook — brauchen auf jedem Rechner dieselben drei
Angaben: welche config gilt, unter welcher Adresse der Node dieses Rechners lauscht und welcher
Account je Hub gilt. Statt die Suche nachzubauen, fragen sie seit Task 037 die Kommandozeile
(`konzept.md`, „Bei den Assistenten angemeldet“):

```sh
kephalaion node client --json --format 1 --no-probe --hub vm
kephalaion node client                  # dasselbe lesbar, mit Probe des Nodes
```

`node client [--json] [--format <n>] [--no-probe] [--config pfad] [--hub <alias>]… [--account
<hub>=<account>]…` öffnet keine Datenbank und schickt keine Anfrage mit Token; die Probe des
Nodes geht ohne Token. In keiner Ausgabe steht ein Token, nur die Pfade der Token-Dateien. Ohne
`--json` ist die Ausgabe lesbarer Text. Mit `--json` steht auf stdout genau ein JSON-Objekt,
alles andere geht auf stderr.

**Format 1:**

```json
{
  "format": 1,
  "kephalaion": "vX.Y.Z",
  "config": {
    "path": "/home/anna/.config/kephalaion/config.yaml",
    "source": "user",
    "exists": true,
    "problem": null
  },
  "node": {
    "listen": "127.0.0.1:7433",
    "url": "http://127.0.0.1:7433/mcp",
    "source": "config",
    "reachable": null,
    "version": null
  },
  "tokensDir": "/home/anna/.config/kephalaion/tokens",
  "hubs": [
    {
      "alias": "vm",
      "account": "anna-wsl",
      "choice": "default",
      "tokenFile": "/home/anna/.config/kephalaion/tokens/vm/anna-wsl.token",
      "candidates": ["anna-laptop", "anna-wsl"],
      "pending": [],
      "notes": []
    }
  ]
}
```

| Feld | Bedeutung |
|---|---|
| `format` | die Fassung dieses Objekts (Zahl) |
| `kephalaion` | die Version des Binarys |
| `config.path` | die config, die gilt, oder `null` |
| `config.source` | `flag` (`--config`), `env` (`KEPHALAION_CONFIG`), `user`, `system` oder `none`. `none` und `path: null` nur, wenn nichts angegeben ist und weder die config des Users noch die globale existiert. Zeigen `--config` oder `KEPHALAION_CONFIG` auf eine fehlende Datei, ist `path` dieser Pfad, `source` `flag` bzw. `env` und `exists` `false` |
| `config.exists` | ob es die Datei gibt |
| `config.problem` | der Grund, wenn die config da, aber nicht lesbar oder ungültig ist — ohne Inhalt der Datei; sonst `null`. Dann gilt für den Node die Standardadresse (`node.source: default`), Exit 0 |
| `node` | immer der **lokale** Node dieses Rechners, nie ein entfernter; es gibt kein `--node` |
| `node.listen` | `listen` aus dem Abschnitt `node:` der config oder `null` |
| `node.url` | die fertige MCP-Adresse; eine Wildcard wird umgesetzt: `0.0.0.0` zu `127.0.0.1`, `[::]` zu `[::1]` |
| `node.source` | `config` oder `default` (die Standardadresse `127.0.0.1:7433`) |
| `node.reachable` | aus einer Probe ohne Token mit einer Frist von 3 s wie bei `status`; mit `--no-probe` `null` |
| `node.version` | die Version aus der Probe, sonst `null` |
| `tokensDir` | das Verzeichnis der Token-Dateien |
| `hubs` | mit `--hub` genau ein Eintrag je genanntem Alias, auch ohne Verzeichnis oder Token-Datei; ohne `--hub` je Hub mit Verzeichnis unter `tokens/`, dazu je Hub aus `--account`. Nach Alias sortiert |
| `hubs[].alias` | der Alias des Hubs |
| `hubs[].account` | der gewählte Account oder `null` |
| `hubs[].choice` | `override` (`--account`), `default` (Standard), `only` (einzige Token-Datei) oder `missing` (Wahl fehlt) |
| `hubs[].tokenFile` | der Pfad der Token-Datei oder `null`, nie ihr Inhalt |
| `hubs[].candidates` | die Accounts mit Token-Datei, immer eine Liste, auch leer |
| `hubs[].pending` | die Accounts mit wartendem Token (`.pending`), immer eine Liste. Eine `.pending` allein macht keinen Kandidaten; liegt daneben die `.token` (ein offenes `rotate`), steht der Account in beiden Listen |
| `hubs[].notes` | Texte nur zum Anzeigen, nie mit Token; entschieden wird nach `choice` und den übrigen Feldern |

Eine **Überschreibung ohne Token-Datei** (`--account vm=x`, aber kein `x.token`) ergibt
`choice: override`, `account: x`, `tokenFile: null` und einen Hinweis in `notes` — ohne Rückfall
auf den Standard oder die einzige Datei. Ein Standard ohne Token-Datei fällt dagegen auf die
nächste Regel zurück.

**Format 1 beschreibt den lokalen Rechner und seinen lokalen Node.** Auf einem Client ohne
eigenen Node (Einträge mit `--node https://…`, „Ein Client ohne eigenen Node“ unten) nennt die
Auskunft deshalb die Standardadresse, in der Regel nicht erreichbar; einen entfernten Node
beschreibt sie nicht. Auf einem reinen Client — etwa einem Devcontainer, dessen
`127.0.0.1:7433` über einen Weiterleiter den Node des Hosts erreicht — ist die Standardadresse
dagegen richtig. Fehlt die config ganz (Devcontainer auf einem Host mit globaler Installation,
ohne eingebundenes `/etc/kephalaion`), sagt die Auskunft das (`source: none`) und nennt die
Standardadresse, statt abzubrechen.

**Exit-Codes:** 0, sobald die Auskunft entstehen konnte — eine fehlende oder nicht lesbare
config, ein Node, der nicht antwortet, und „Wahl fehlt“ stehen im JSON; 1, wenn sie nicht
entstehen konnte (Heimatverzeichnis unbekannt); 2 nur bei falschem Aufruf, auch bei einem
`--format`, das dieses Binary nicht trägt — stderr nennt dann die getragenen Fassungen.

**Fassungen und `--format`:** Ohne `--format` kommt die neueste. Eine höhere Nummer heißt: ein
Feld wurde umbenannt oder entfernt, oder eine Bedeutung hat sich geändert. Ein neues Feld
erhöht sie nicht; Clients übergehen unbekannte Felder. Clients prüfen genau und rufen mit
`--format <n>` auf. Eine ältere Fassung trägt das Binary mindestens bis zum Release nach dem,
das die neue einführt.

| Fassung | eingeführt | getragen |
|---|---|---|
| 1 | Task 037, v0.4.0 | ja |

**Mindestversion für Clients:** v0.4.0, die erste Version mit Format 1. Ein älteres Binary kennt `node client` nicht und
endet mit Exit 2 („Unbekanntes Kommando“).

**Orte des Binarys für Clients**, verbindlich, in dieser Reihenfolge: zuerst `PATH`, dann
`~/.local/bin/kephalaion` (`install.sh`), dann `/usr/local/bin/kephalaion` (globale
Installation). Ein MCP-Server, den ein Assistent aus einer GUI startet, erbt `PATH` nicht immer.

### Einen Abgleich anfordern

Ein Client, der eine frische Replica braucht — etwa k-playbook vor seiner Befund-Vorprüfung —,
fordert den Abgleich beim Node an, statt `kephalaion node sync` als Prozess zu starten: mit dem
MCP-Werkzeug **`sync`** (Task 042; `konzept.md`, „Abgleich“, „Auf Anforderung“). Der Abgleich
läuft im Prozess von `serve`; der Client braucht weder `node.db` noch ihr Verzeichnis und ist
damit auch als reiner Client (Devcontainer mit der config des Hosts) ein vollwertiger Aufrufer.
Ohne den Aufruf zeigen `read`, `list`, `changes` und `search` den Stand des letzten Abgleichs,
den der Node regelmäßig selbst macht.

**Mindestversion:** v0.5.0. Ein
älterer Node kennt das Werkzeug nicht; das go-sdk beantwortet ein unbekanntes Werkzeug mit dem
JSON-RPC-Fehler -32602, wie ungültige Argumente — die Antwort taugt also nicht dazu, einen alten
Node zu erkennen. Clients entscheiden an der Version aus `whoami` (`version`) oder an der
Werkzeugliste (`tools/list` nennt `sync`).

**Aufruf.** `initialize`, `whoami` (die Version), dann `tools/call` mit dem Namen `sync`, mit dem
Header-Paar des Hubs (`X-Keph-Account-<hub>`, `X-Keph-Token-<hub>`) und immer mit `hub`:

```json
{"name": "sync", "arguments": {"hub": "vm"}}
```

| Eingabe | Bedeutung |
|---|---|
| `hub` | der Alias des Hub-Eintrags am Node, wie `whoami` ihn nennt. Fehlt das Feld, gilt bei nur einem Hub dieser: der eine Hub, an dem der Aufrufer gültig angemeldet ist, sonst der einzige Eintrag des Nodes — die Regel für den fehlenden Hub-Teil einer Adresse. Ein Alias, den der Node nicht kennt, ist ein Fehler, nie ein Rückfall auf den einzigen Hub |

Aufrufen darf, wer am Hub des Eintrags gültig angemeldet ist (`login` `ok` in `whoami`); ohne
gültige Anmeldung löst der Aufruf nie einen Abgleich aus.

**Was der Node tut.** Er antwortet erst, wenn ein Abgleich des Eintrags geendet hat, der nach
dem Eingang der Anfrage begonnen hat. Läuft keiner, startet einer; läuft schon einer, gilt erst
sein Nachfolger — der laufende kann die Änderung, um die es dem Aufrufer geht, verpasst haben.
Mehrere Aufrufer, die während desselben Abgleichs kommen, teilen sich den einen Nachfolger;
gedrosselt wird nicht. Das gilt auch bei `sync_interval` `0`.

**Wartefrist: 40 s.** So lange wartet der Node höchstens, eine feste Zahl. Ein Client, der selbst
nach einer Minute abbricht, hat damit Luft für `initialize` und `whoami`.

**Erfolg** (ohne `isError`):

```json
{"hub": "vm", "sync": {"last_success": "2026-11-24T16:05:12Z", "revision": 5411}}
```

Ein Erfolg ist eindeutig, und drei Eigenschaften sind zugesichert:

- `sync.revision` steht immer in der Antwort, mit einem Wert von 0 an. Sie ist `0` für einen
  Hub-Eintrag ohne gewünschte Collection.
- `sync.last_error` ist leer (das Feld fehlt).
- `sync.last_success` ist der Zeitpunkt des abgewarteten Abgleichs (RFC 3339, UTC).

Erfolg und `last_success` stammen aus dem abgewarteten Abgleich selbst, nicht aus dem Stand, den
`whoami` zeigt: Dort kann beim Antworten schon ein späterer Abgleich stehen, auch ein
gescheiterter. `revision` ist der Stand der Replica beim Antworten — das Minimum über die Stände
ihrer Collections — und **nicht als monoton zugesichert**: Leert ein späterer Abgleich die Replica
(andere `hub_id`, Replica weiter als der Hub), liegt der Wert vorübergehend unter dem des
abgewarteten. Der Textteil des Ergebnisses ist eine Zeile für Menschen (`Hub vm: abgeglichen …,
Revision …`).

**Fehler** (`isError`): der Textteil ist die Meldung, die Struktur trägt `hub` und `error` mit
`code` und `message` — wie bei den Werkzeugen, die schreiben:

```json
{"hub": "vm", "error": {"code": "sync_timeout", "message": "Hub vm: der Abgleich ist nach 40 s noch nicht beendet (Wartefrist). …"}}
```

Ein gescheiterter, nicht bestätigter oder nicht rechtzeitig beendeter Abgleich ist nie ein
Erfolg. Die Meldung ist für sich lesbar und nennt weder Adresse noch Token; die eines
gescheiterten Abgleichs ist der Alias mit einem festen Satz je Art (wie `last_error` in
`whoami`). Ohne Code kommen nur zwei Fälle, wie bei den Werkzeugen, die schreiben: **ein Aufruf,
den der Client abbricht** (ein Fehler der Anfrage; die Antwort liest niemand mehr, der Abgleich
läuft im Hintergrund weiter) und Argumente, die schon das SDK gegen das Schema ablehnt.

Neu sind zwei Codes, **`sync_timeout`** und **`never_synced`**; alle anderen gab es schon.

| Code | Bedeutung | Abhilfe |
|---|---|---|
| `sync_timeout` | die Wartefrist (40 s) ist abgelaufen, bevor der abgewartete Abgleich geendet hat. **Nicht „gescheitert“:** Der Abgleich läuft im Hintergrund weiter. Der Code kann auch einen Hub bedeuten, der hängt — gegen einen solchen läuft ein Abgleich viel länger als die Frist; dort ist dieser Code die Regel, nicht `unreachable` | den Aufruf wiederholen; den Stand nennt `whoami` |
| `never_synced` | der Hub-Eintrag hat noch keine Replica. Über einen Proxy sieht ein Client diesen Code nur, wenn er an einem anderen Hub des Nodes gültig angemeldet ist; sonst ist die Antwort verdeckt (`not_readable`) | `kephalaion node sync <alias>` **am Rechner des Nodes**, nicht beim Client |
| `unreachable` | der Hub wurde nicht erreicht — auch, wenn statt seiner etwas davor antwortet (ein Proxy mit 502 vor einem gestoppten Hub, eine Antwort, die kein JSON ist) | Hub und Netz prüfen, wiederholen |
| `unauthenticated` | der Hub nimmt den Node nicht an (gesperrt, Token des Nodes ungültig) | am Hub bzw. am Rechner des Nodes: `node hub check <alias>` |
| `unsupported_version` | der Hub bedient die Fassung des Vertrags dieses Nodes nicht | Hub oder Node aktualisieren |
| `hub_refused` | der Hub hat geantwortet und mit einem Fehler des Vertrags abgelehnt, oder seine Antwort passt nicht zur Anfrage | Log des Nodes, Verwalter |
| `unknown_hub` | der Node hat keinen Hub-Eintrag mit dem Alias (nur, wenn die Antwort nicht verdeckt ist) | den Alias aus `whoami` nehmen |
| `not_readable` | der Aufrufer ist am Hub nicht gültig angemeldet — und, verdeckt, jeder Alias, gleich ob es ihn gibt | Header-Paar und Token prüfen |
| `invalid` | `hub` ist kein gültiger Alias, oder `hub` fehlt und die Regel ergibt keinen Hub; die Meldung nennt das Feld `hub` und, wenn die Antwort nicht verdeckt ist, die Aliase des Nodes | `hub` angeben |
| `unsupported` | der Hub-Eintrag hat den Transport `ssh`, oder dieser Eingang hat keinen wartenden Anstoß | — |
| `internal` | ein Fehler des Nodes: `node.db` oder Replica nicht lesbar oder nicht schreibbar; der Hub-Eintrag wurde während des Wartens entfernt oder neu angelegt; `serve` endet | wiederholen (beim Ende von `serve`: sobald der Node wieder läuft) |

**Codes je Fall.** Die Zeilen bis zum Warten stehen in der Reihenfolge der Prüfung.

| Fall | Code |
|---|---|
| Eingang ohne wartenden Anstoß | `unsupported` |
| `node.db` nicht lesbar | `internal` |
| `hub` ist kein gültiger Alias, oder `hub` fehlt und die Regel für den fehlenden Hub-Teil ergibt keinen Hub | `invalid` |
| verdeckt (über einen Proxy, an keinem Hub gültig angemeldet), gleich ob es den Alias gibt | `not_readable` |
| nicht verdeckt, kein Hub-Eintrag mit dem Alias | `unknown_hub` |
| Replica des Eintrags nicht lesbar | `internal` |
| Eintrag ohne Replica | `never_synced` |
| Eintrag mit Replica, Aufrufer dort ohne `login` `ok` | `not_readable` |
| Transport `ssh` | `unsupported` |
| `serve` endet, vor oder während des Wartens | `internal` |
| der Eintrag wird während des Wartens entfernt oder neu angelegt | `internal` |
| Wartefrist abgelaufen | `sync_timeout` |
| Abgleich gescheitert, Art `unreachable` oder `connect`, oder Art `hub` ohne Fehler des Vertrags (etwa ein HTTP-Status ohne Code des Vertrags oder eine Antwort, die kein JSON ist) | `unreachable` |
| Abgleich gescheitert, Art `unauthenticated` | `unauthenticated` |
| Abgleich gescheitert, Art `unsupported_version` | `unsupported_version` |
| Abgleich gescheitert, Art `hub` mit einem Fehler des Vertrags, oder Art `protocol` | `hub_refused` |
| Abgleich gescheitert, Art `replica` | `internal` |
| `revision` nach dem Abgleich nicht lesbar | `internal` |

Die Arten sind die des Stands in `hub_sync` (`begriffe.md`).

**Für Clients, die nur „bereit“ oder „nicht bereit“ brauchen:** Jede Antwort mit `isError`, jede
unlesbare Antwort und jeder Abbruch ist „nicht bereit“; die Codes steuern nur den Abhilfetext.
Die Meldung lässt sich wörtlich an den Nutzer weiterreichen.

**Kommandozeile.** `kephalaion node sync <alias>` nimmt denselben Weg, wenn es als Client des
Nodes läuft — auf einem reinen Client oder mit `--node <url>` (oben, „`node sync` auf einem
reinen Client“) —, und schickt `hub` immer mit. Erfolg ist Exit 0 mit einer Zeile (`Hub <alias>:
abgeglichen …, Revision … (über den Node <adresse>)`), ein Fehler des Werkzeugs Exit 1 mit `node
sync: <code>: <meldung>` auf stderr, ein falscher Aufruf Exit 2. Einen Node, der das Werkzeug
nicht kennt, erkennt es an der Werkzeugliste und meldet, dass er zu aktualisieren ist.

## Hub für Nodes anderer Rechner: hinter einem Reverse-Proxy

Der Hub lauscht nur auf Loopback und spricht kein TLS — das bleibt so. Ein Node auf einem
anderen Rechner erreicht ihn über einen **Reverse-Proxy auf dem Rechner des Hubs** (hier
Caddy), der nach außen `https` spricht, TLS beendet und `/kephalaion/hub/*` an
`localhost:7434` weiterreicht. Der Hub braucht dafür keine Änderung und keine Einstellung —
außer Adresse und Alias für den Einrichtungscode („Am Hub: Adresse und Alias für den Einrichtungscode“ unten):
Der Proxy nimmt nur seinen Präfix `/kephalaion` weg — das Binary ordnet seine Teile selbst,
der Hub-Listener bedient den Vertrag unter `/hub/` und antwortet an seiner Wurzel einem
Browser mit der Weboberfläche, allem anderen mit einer Begrüßung — und setzt `Host` auf die
Loopback-Adresse des Hubs, damit dessen Host-Prüfung
gilt (entschieden am 2026-09-28 und 2026-09-29, [`konzept.md`](konzept.md),
„Kommunikation“). Die Adresse für Nodes ist `https://<name>/kephalaion/hub`. Die Identität
bleibt das Token; TLS verschlüsselt und weist den Server aus. Ein Node, dessen
Zertifikatsprüfung scheitert, schickt kein Token.

### Caddyfile

`/etc/caddy/Caddyfile` (apt-Paket `caddy`, eigene Unit, bindet 443 selbst — die Unit trägt
`CAP_NET_BIND_SERVICE`). Vorlage für Weg 2 (nur IP, Caddys eigene CA); für Weg 1 steht der
Name statt der IP, und die Zeile `tls internal` entfällt:

```text
https://9.141.8.157 {
    tls internal
    handle /kephalaion/hub/* {
        uri strip_prefix /kephalaion
        request_body {
            max_size 8MiB
        }
        reverse_proxy localhost:7434 {
            header_up Host {upstream_hostport}
        }
    }
    handle {
        respond 404
    }
    log {
        output file /var/log/caddy/kephalaion.log
    }
}
```

- Nur `/kephalaion/hub/*` geht zum Binary, alles andere ist 404 — der Proxy zeigt nach außen
  nichts vom Hub, was der Vertrag nicht kennt, außer dem kurzen Text an `/kephalaion/hub/`
  (ohne Version). `uri strip_prefix /kephalaion` nimmt nur den Präfix des Proxys weg; der
  Hub-Listener sieht `/hub/v1/…` und bedient den Vertrag dort. Der Node trägt die Adresse
  mit `/hub` am Ende ein (`--address https://<name>/kephalaion/hub`), der Client hängt
  `/v1/<vorgang>` an. Ein anderer Präfix als `/kephalaion` geht ebenso; `/hub` gehört dem
  Binary.
- **Fristen.** Der Block setzt für `reverse_proxy` keine Frist, und Caddy hat für die Antwort
  des Hubs von sich aus keine. Das braucht `fetch` (Task 031): Der Hub holt dabei bis zu 20 s
  bei GitHub, der Node wartet 30 s. Wer eine Frist setzt (`transport http {
  response_header_timeout … }`), nimmt mindestens 30 s.
- **Holen bei GitHub.** Eine Collection mit Quelle (`k-playbook`) holt der Hub selbst über
  HTTPS von `github.com` und dem Speicher, auf den GitHub für Release-Assets weiterleitet. Ein
  Proxy für ausgehende Verbindungen kommt aus der Umgebung des Dienstes (`HTTPS_PROXY`,
  `NO_PROXY`, in der Unit über `Environment=`). Ohne Netz bleibt die Collection leer; `hub
  collection fetch` holt später nach.
- **Option — der Rest von `/kephalaion/*` nach außen: die Weboberfläche.** Unter
  `https://<name>/kephalaion/` liegt dann die Weboberfläche des Hubs (seit Task 020; `curl`
  bekommt an derselben Stelle die Begrüßung), ihre Teile unter `/kephalaion/gui/…`. Seit Task
  026 zeigt sie dem am Proxy angemeldeten User alle seine Accounts mit ihren Rechten, ohne
  Token: Wen, sagt die Anmeldung davor (`forward_auth` auf einen Auth-Dienst, auf der VM
  authproxy) im Header `X-User`. Seit Task 029 sieht ein Admin der Weboberfläche — der
  Auth-Dienst nennt im Header `X-User-Roles` unter seinen durch Komma getrennten Einträgen
  genau `kephalaion.admin` — zuerst die Accounts aller User. Vorlage wie auf der VM, zusätzlich
  zum Block oben:

  ```text
  https://<name> {
      # X-User, X-User-Email und X-User-Roles setzt nur der Auth-Dienst: aus jeder Anfrage des
      # Browsers weg, für die ganze Site. Mit * fällt jeder Header ab X-User weg, auch künftige;
      # die Varianten mit _ auch (WSGI macht aus X-User und X_User dieselbe Variable).
      request_header -X-User*
      request_header -X_User*

      redir /kephalaion /kephalaion/ 308

      handle /kephalaion/hub/* {
          # … wie oben, ohne Anmeldung
      }

      handle /kephalaion/* {
          route {
              forward_auth 127.0.0.1:9091 {
                  uri /auth/check
                  copy_headers X-User X-User-Email X-User-Roles
              }
              uri strip_prefix /kephalaion
              reverse_proxy localhost:7434 {
                  header_up Host {upstream_hostport}
              }
          }
      }
      # … handle { respond 404 }, log wie oben
  }
  ```

  Die Seite nennt ihre Teile relativ (`gui/app.js`, `gui/api/user`) und braucht den
  Schrägstrich am Ende (`redir`). Der eine Block deckt Seite und Teile; mehr braucht der Proxy
  nicht. `route` hält `forward_auth` vor `uri strip_prefix`: Sonst fragte Caddy den
  Auth-Dienst schon mit dem gekürzten Pfad. Der Hub-Block bleibt ohne Anmeldung (Nodes sind
  Maschinen und weisen sich per Token aus) und greift zuerst — Caddy sortiert gleiche
  Direktiven nach Pfadlänge, deshalb `handle` statt `handle_path` in allen Blöcken. Die
  Anmeldung davor ist Pflicht: Begrüßung und Seite nennen die Version, und der Eingang der
  Seite glaubt `X-User`. Ohne Sitzung antwortet dort der Auth-Dienst (authproxy: `GET` und
  `HEAD` 302 zur Anmeldung, sonst 401), nie das Binary — Proben gegen die Wurzel gehen nur auf
  dem Rechner des Hubs (unten).
  - **Upgrade von der alten Vorlage (vor Task 029).** Die alte Vorlage entfernte nur `X-User`,
    `X_User`, `X-User-Email` und `X_User_Email` — einen `X-User-Roles` des Browsers reicht sie
    durch. **Vor dem Upgrade auf eine Fassung mit Admin-Ansicht das Caddyfile anpassen**
    (`request_header -X-User*` und `-X_User*` wie oben, `copy_headers … X-User-Roles`), sonst
    macht sich jeder, der die Seite sehen darf, mit einem selbst gesetzten
    `X-User-Roles: kephalaion.admin` zum Admin und sieht die Accounts aller User. Kephalaion
    selbst merkt das nicht und hat keinen Schalter dafür. Probe von außen, mit der Sitzung eines
    Nicht-Admins **ganz ohne Rolle** (auch ohne `authproxy.admin`; sonst überschriebe
    `copy_headers` den mitgeschickten Header ohnehin, und die Probe bewiese nichts) und genau
    einem mitgeschickten Header: `curl -b 'authproxy=<sitzung>' -H 'X-User-Roles:
    kephalaion.admin' https://<name>/kephalaion/gui/api/users` → 403 `forbidden`. Kommt die
    Liste, entfernt der Proxy den Header nicht.
  - **Andere Auth-Dienste.** Der Hub braucht vom Auth-Dienst genau einen Header `X-User` mit
    dem Namen des Users und, für Admins, genau einen Header `X-User-Roles` mit dem Eintrag
    `kephalaion.admin` (Einträge durch Komma getrennt; Leerraum um einen Eintrag zählt nicht,
    Groß- und Kleinschreibung zählt; andere Rollen zählen nicht). Der Proxy muss beide aus der
    Anfrage des Browsers entfernen und nur die des Auth-Dienstes durchreichen.
  - **Falle der Reihenfolge.** `request_header` gehört auf die Ebene der Site, wie oben: Dort
    führt Caddy es vor jedem `handle` aus, und auch die Blöcke ohne Anmeldung (Hub, MCP) reichen
    nie einen mitgeschickten `X-User` oder `X-User-Roles` weiter. In einem `handle` ohne `route` sortiert Caddy
    `request_header` hinter `forward_auth` — es löscht dann den geprüften Namen wieder, und die
    Seite zeigt „keine Anmeldung des Proxys“.
  - **Eine Anmeldung.** Die des Proxys ist die einzige; die Seite fragt kein Token ab, zeigt
    und überträgt keins. Der Benutzer im Auth-Dienst und der User am Hub sind über den gleichen
    Namen verbunden — Konvention, keine Verknüpfung. Wer im Auth-Dienst fehlt, sieht die Seite
    nicht; ein Name, der am Hub kein gültiger User ist (etwa `admin` oder mit Großbuchstaben),
    bekommt „Dieser Name ist am Hub kein gültiger User“.
  - **Die 401 der Weboberfläche entfällt.** Seite und Eingang antworten nie 401; fehlt die
    Anmeldung, ist es 403. Läuft die Sitzung des Proxys ab, während die Seite offen ist,
    antwortet auf das `GET` des Eingangs authproxy mit 302; die Seite folgt nicht und sagt
    „Deine Anmeldung an dieser Seite ist abgelaufen — Seite neu laden und neu anmelden“. Die 401
    des Vertrags (`/kephalaion/hub/v1/`, falsches Token eines Nodes) bleibt und zählt für
    fail2ban („Bekannte Grenze“).
  - **Grenze lokaler Prozesse.** Der Hub glaubt jedem `X-User` und `X-User-Roles`, der ihn auf
    Loopback erreicht; Caddy entfernt die Header nur auf dem Weg von außen. Wer den Port des
    Hubs (`localhost:7434`) erreicht, kann beide selbst setzen und sieht dann die Accounts und
    Rechte eines beliebigen Users oder, als Admin, aller auf einmal — keine Tokens, keine
    Hashes. Den Port erreichen alle Benutzer und Prozesse auf dem Rechner des Hubs, auch lokal
    laufende KIs und Container mit Host-Netz, und jeder SSH-Tunnel zu ihm (etwa der eines
    Nodes, `ssh -N -L 7434:localhost:7434 …`). Das ist hingenommen (Entscheidung vom
    2026-10-06); schließen soll es die **Absicherung des lokalen Zugriffs (Todo #17)**, eine
    eigene Task: (a) eine signierte Bestätigung des Auth-Dienstes (Ed25519, `aud=kephalaion`,
    `exp` etwa 60 s) oder (b) die Weboberfläche auf einem eigenen Unix-Socket, den nur Caddy
    erreicht.
  - **Ohne Proxy** (Browser auf `http://localhost:7434/`) setzt niemand `X-User`: Die Seite
    zeigt nur „keine Anmeldung des Proxys“. Lokal nennt `kephalaion hub account list --user
    <user>` die Accounts.
  - **Proben.** Im Browser mit Sitzung `https://<name>/kephalaion/` → „angemeldet als <user>“
    und die Accounts dieses Users. Auf dem Rechner des Hubs: `curl -H 'Accept: text/html'
    http://localhost:7434/` → die Seite (HTML), `curl http://localhost:7434/` → weiter die
    Begrüßung, `curl -H 'X-User: <user>' http://localhost:7434/gui/api/user` → 200 mit den
    Accounts, ohne `X-User` → 403 `unauthenticated` (keine 401); `curl -H 'X-User: <user>' -H
    'X-User-Roles: kephalaion.admin' http://localhost:7434/gui/api/users` → 200 mit der Liste
    aller Accounts, ohne `X-User-Roles` → 403 `forbidden`. Von außen ohne Sitzung:
    `curl https://<name>/kephalaion/` und `…/kephalaion/gui/api/user` → 302 des Auth-Dienstes;
    `curl -H 'X-User: <user>' https://<name>/kephalaion/hub/gui/api/user` → 404 in
    Vertragsform (der Hub-Block erreicht den Eingang nicht). Im Log des Hubs (`journalctl -u
    kephalaion`) steht je Aufruf `hub GET /gui/api/user 200 … via=<adresse> viewer=<user>
    admin=nein user=<user>` bzw. `hub GET /gui/api/users 200 … viewer=<user> admin=ja` — nie
    ein Token. Ob der Proxy einen `X-User-Roles` des Browsers entfernt, zeigt die Probe unter
    „Upgrade von der alten Vorlage“.
- `header_up Host {upstream_hostport}` schickt `Host: localhost:7434`; genau das verlangt der
  Hub (`vertrag.md`, „Host“). Ohne die Zeile antwortet er 403, und `node hub check` sagt es.
- `request_body max_size 8MiB` liegt über den 7 MiB, die der Hub für einen Schreibvorgang
  annimmt; Caddys Zeitlimits lassen eine `sync`-Seite von bis zu 10 Minuten durch (Standard:
  keine Grenze für die Antwort des Upstreams). TLS mindestens 1.2 ist Caddys Standard.
- Das Zugriffslog ist die Grundlage für fail2ban (siehe „Bekannte Grenze“) — als Datei wie
  hier oder, ohne `output`, im Journal von `caddy.service`; der Filter muss zur Quelle passen.
  Nodes schicken ihr Token als `Authorization: Bearer`, das Caddy von sich aus schwärzt. Kommt
  der MCP-Eingang des Nodes dazu, gehören alle Request-Header aus dem Log, an zwei Stellen
  („Node für Clients anderer Rechner“).
- Prüfen vor dem Einspielen: `caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile`,
  danach `systemctl reload caddy`.
- **Proben.** Von außen, ohne Token: `curl https://<name>/kephalaion/hub/` → 200, `Kephalaion
  Hub. Nodes: POST /hub/v1/<vorgang>` (ohne Version); `curl -X POST
  https://<name>/kephalaion/hub/v1/whoami` → 401 in Vertragsform (`unauthenticated`, vom Hub —
  zählt bei einer Ratenbegrenzung des Proxys als Fehlversuch, also nicht wiederholen);
  `curl https://<name>/kephalaion/hub/nix` → 404 in Vertragsform (`invalid`) vom Hub; ohne
  die Option oben `curl https://<name>/kephalaion/` → 404 des Proxys. Auf dem Rechner des
  Hubs: `curl http://localhost:7434/` → Begrüßung mit Version (`Kephalaion <version>, Rolle
  hub.`; mit `-H 'Accept: text/html'` die Weboberfläche); `curl -X POST
  http://localhost:7434/v1/whoami` → 404 `text/plain` mit dem Hinweis
  „der Vertrag liegt unter /hub/v1/… — fehlt /hub am Ende der Adresse des Hub-Eintrags?“.
  Vom Node: `node hub check <alias>` — mit `/hub` „erreichbar“; ohne `/hub` „der Pfad ist
  nicht der Hub (HTTP 404: …): fehlt /hub am Ende der Adresse …“ (404 des Proxys oder der
  Wurzel), hinter der Anmeldung der Option „eine Anmeldung des Proxys, nicht der Hub (HTTP
  401: …): … oder fehlt /hub am Ende der Adresse?“. Kein Pfad des Binarys antwortet mit einer
  Umleitung.

### Zertifikat: zwei Wege

Der Code kann beide; welcher gilt, entscheidet der Betrieb.

1. **Mit Namen (empfohlen, sobald es einen gibt).** Ein DNS-Name auf der öffentlichen IP —
   in Azure ein DNS-Label (`<label>.<region>.cloudapp.azure.com`) oder ein eigener Name. Caddy
   holt das Zertifikat selbst bei Let's Encrypt: per HTTP-01 muss **Port 80 für alle offen**
   sein (nur für die Prüfung, dort gibt es keine Inhalte; auch bei jeder Verlängerung), oder
   per DNS-01 mit dem DNS-Plugin des Anbieters (nicht für `cloudapp.azure.com`, die Zone
   gehört Azure). Die Nodes brauchen keine CA: `node hub add … --address
   https://<name>/kephalaion/hub` ohne `--ca-file`, das Zertifikat gilt gegen die
   System-Roots. Nur mit dem Namen, nicht mit der IP — das Zertifikat gilt für den Namen.
2. **Ohne Namen (nur IP).** Let's Encrypt scheidet aus. Entweder Caddys eigene CA (`tls
   internal`: Caddy stellt auch für eine IP-Adresse ein Zertifikat aus) oder eine eigene,
   offline geführte CA mit einem Server-Zertifikat mit IP-SAN (`tls /etc/caddy/hub.crt
   /etc/caddy/hub.key`). Das CA-Zertifikat geht an jeden Node: bei `tls internal` liegt es
   auf dem Rechner des Hubs unter
   `/var/lib/caddy/.local/share/caddy/pki/authorities/local/root.crt`; der Node trägt es mit
   `--ca-file` ein (gespeichert wird der Inhalt, nicht der Pfad). Wechselt Caddy seine CA
   (Neuinstallation), müssen die Nodes die neue bekommen (`node hub set … --ca-file`).

### Freigabe der Ports

| Port | Für wen | Wofür |
|---|---|---|
| 443 | die Rechner der Nodes (Allowlist, wie bei SSH) | `https` zum Proxy |
| 80 | alle | nur bei Weg 1: die Prüfung durch Let's Encrypt |

In Azure geschieht das in der NSG vor der VM. Steht vor der VM ein Load Balancer, NAT oder
eine Firewall (der Metadatendienst nennt am NIC keine öffentliche IP), braucht der Port auch
dort eine Regel — auf der VM zu bestätigen.

### Am Hub: Adresse und Alias für den Einrichtungscode

Damit `hub node add` einen **Einrichtungscode** ausgibt statt des rohen Tokens, nennt der Hub in
seinen `settings`, wie Nodes ihn erreichen und unter welchem Alias sie ihn eintragen (Task 034).
Beides gehört nicht in die `config.yaml` (die trägt nur `db` und `listen`), sondern in die
Datenbank des Hubs; es geht mit `config export|import`. Einmal, als der User bzw.
Systembenutzer des Hubs:

```sh
kephalaion config set hub public_url https://hub.example.org/kephalaion/hub   # Weg 2: https://9.141.8.157/kephalaion/hub
kephalaion config set hub alias vm
kephalaion config show                     # settings hub: alias = vm, public_url = …
```

`public_url` ist dieselbe Adresse wie bei `node hub add --address` (nur `https`, bis `/hub`);
`alias` folgt der Namensregel eines Hub-Alias und ist auf allen Rechnern derselbe — die
Token-Dateien der Accounts liegen unter `tokens/<alias>/`. Ohne `alias` verlangt `node setup`
`--alias`; ohne `public_url` gibt `hub node add` wie früher das Token aus (oder den Code mit
`--address <url>`).

### Node-Seite

```sh
# Am Hub: ein Node je Rechner, gleich mit seinen Collections. Ausgegeben wird der
# Einrichtungscode (kephsetup_…) genau einmal; er trägt Adresse, Alias, Node-Namen und Token.
kephalaion hub node add wsl-kleist --grant test
# Den Code zum User des Nodes bringen (per SSH, Messenger …). Er ist wertlos, sobald
# node setup ihn eingelöst hat; bis dahin gilt er wie ein Token.

# Auf dem Rechner des Nodes, als der User, dem der Node gehört (Installation pro User, oben):
kephalaion node setup <code>                          # Weg 1, Name
kephalaion node setup <code> --ca-file ~/vm-ca.pem    # Weg 2, IP mit CA (die CA kommt nicht mit dem Code)
# ohne Shell-Verlauf: kephalaion node setup --code-stdin (eine Zeile)
```

`node setup` macht, was früher acht Befehle waren, je Schritt mit einer Zeile: `node init`
(falls die Rolle fehlt), den Hub-Eintrag unter dem Alias vom Hub — erst nach einem gelungenen
`whoami` gespeichert, ein gescheiterter Check (etwa ohne nötige `--ca-file`) hinterlässt nichts
—, das **Rotieren des Node-Tokens** (`node_rotate`: danach ist der Code wertlos), die erlaubten
Collections (`node collection add`, ohne die fest abonnierten), `service install` (außer
`--no-service` oder schon eingerichtet) und den Eintrag bei den Assistenten (wie `node mcp add
--auto`; ohne Token-Datei unter `tokens/<alias>/` der Hinweis auf `node account setup`). Zum
Schluss eine Übersicht: Ort und Inhalt der `config.yaml`, der Hub-Eintrag (Token gekürzt), die
Collections, der Dienst samt Log, die Assistenten und die Token-Dateien.

Wiederholbar: Ein zweiter Aufruf setzt fort, wo der erste stehen blieb, und überschreibt
nichts, was anders eingerichtet ist — steht der Alias mit anderer Adresse, anderem Node-Namen,
Transport oder anderer CA da, bricht er ab. Ob schon rotiert ist, fragt er den Hub (`whoami`).
Ein neuer Code aus `hub node token <name>` für einen vorhandenen Eintrag wird übernommen und
rotiert. Lehnt der Hub alles ab (ein alter Code, inzwischen ersetzt), nennt er `hub node token
<name>`. Kennt der Hub `node_rotate` noch nicht (älter als Task 034), bricht er ab: **erst den
Hub aktualisieren, dann die Nodes** — derselbe Aufruf setzt danach fort. `kephalaion upgrade
--auto` hält diese Reihenfolge selbst ein: Es aktualisiert einen Node erst, wenn jeder seiner
Hubs ein mindestens so neues Release nennt. `node setup` gibt es
nur pro User; neben der globalen config bricht es ab. Exit 0 eingerichtet, 1 Fehler, 2 falscher
Aufruf. Den Code darf `node setup` als Argument nehmen, weil er sofort rotiert wird; bricht es
vorher ab, gilt er weiter (Grenzen: [`konzept.md`](konzept.md), „Einen Node mit einem Code
einrichten“).

**Der alte Weg, als Sonderfall** — für einen vorhandenen Node, Automatisierung oder wer das
Token selbst eintragen will: `--no-code` gibt das Token statt des Codes aus, auch wenn
`public_url` gesetzt ist; ohne `public_url` (und ohne `--address`) ist das ohnehin so.

```sh
# Am Hub: das Token geht per SSH zum Rechner des Nodes, nie als Argument.
kephalaion hub node add wsl-kleist --grant test --no-code

# Am Node (Weg 1, Name):
read -rs TOKEN; printf '%s\n' "$TOKEN" | kephalaion node hub add vm --node wsl-kleist \
  --transport https --address https://hub.example.org/kephalaion/hub --token-stdin; unset TOKEN
# Am Node (Weg 2, IP mit CA):
printf '%s\n' "$TOKEN" | kephalaion node hub add vm --node wsl-kleist \
  --transport https --address https://9.141.8.157/kephalaion/hub --ca-file ~/vm-ca.pem --token-stdin

kephalaion node hub check vm          # erreichbar, hub_id, Node-Name, erlaubte Collections
kephalaion node collection add vm:test
kephalaion node sync vm
kephalaion node hub rotate vm         # das übergebene Token gegen eines tauschen, das nur der Node kennt
```

`node hub rotate <alias>` macht den Wechsel aus `node setup` einzeln (über `local`, `http`,
`https`): Das neue Token liegt vorher in `hub-<entry_id>.pending` neben der `node.db` (`0600`)
und ersetzt danach das in `node.db`; bei unklarem Ausgang klärt der nächste Aufruf über
`whoami`, ohne erneut zu rotieren (Exit 3: die `.pending` galt nicht und ist verworfen —
erneut aufrufen).

`node hub check` nennt, was schiefgeht: „Zertifikat von … nicht vertraut (Aussteller …;
--ca-file?)“, „Zertifikat gilt nicht für …“, „Zertifikat abgelaufen seit …“, „Proxy
antwortet, aber der Hub dahinter nicht (HTTP 502)“ (läuft `kephalaion serve`?),
„Host-Prüfung des Hubs schlägt fehl (HTTP 403)“ (fehlt `header_up Host`?), „der Pfad ist
nicht der Hub (HTTP 404)“ (fehlt `/hub` am Ende der Adresse, oder kennt der Proxy die Route
nicht? — der Text nach dem Status sagt, wer antwortete: die Wurzel des Binarys nennt `/hub`),
„eine Anmeldung des Proxys, nicht der Hub (HTTP 401)“ (die Route steht hinter
`forward_auth`, oder die Adresse ohne `/hub` landet in der Anmeldung vor dem Rest; eine
Weiterleitung zur Anmeldung meldet der Client als 3xx). Ein 404 ohne Vertragsform gilt auch
bei `rotate` und den Schreibvorgängen als „nicht erreicht“ (nichts geschehen), nicht als
unklar. Der Port 443 ist in der Adresse weglassbar. Am Hub steht jede Anfrage im Log mit der Adresse des Aufrufers aus
`X-Forwarded-For` (`via`), ohne Token; im Caddy-Log stehen 200 auf `/kephalaion/hub/v1/…` und 404 daneben.

### Ansible

Zu den Aufgaben oben kommen für den Rechner des Hubs (alles wiederholbar; die NSG liegt
außerhalb der VM, etwa in Terraform):

```yaml
- name: Reverse-Proxy vor dem Hub (Caddy)
  hosts: kephalaion
  become: true
  vars:
    caddy_site: "https://9.141.8.157"   # Weg 1: "https://hub.example.org"
    caddy_tls: "tls internal"           # Weg 1: ""; eigene CA: "tls /etc/caddy/hub.crt /etc/caddy/hub.key"
  tasks:
    - name: Caddy-Repo (Schlüssel und Quelle)
      ansible.builtin.deb822_repository:
        name: caddy-stable
        types: deb
        uris: https://dl.cloudsmith.io/public/caddy/stable/deb/debian
        suites: any-version
        components: main
        signed_by: https://dl.cloudsmith.io/public/caddy/stable/gpg.key

    - name: Caddy
      ansible.builtin.apt:
        name: caddy
        update_cache: true

    - name: Zertifikat und Schlüssel der eigenen CA
      ansible.builtin.copy:
        src: "{{ item }}"
        dest: "/etc/caddy/{{ item }}"
        owner: caddy
        group: caddy
        mode: "0600"
      loop: [hub.crt, hub.key]
      when: caddy_tls is search('^tls /')
      notify: caddy neu laden

    - name: Caddyfile
      ansible.builtin.template:
        src: Caddyfile.j2
        dest: /etc/caddy/Caddyfile
        owner: root
        group: root
        mode: "0644"
        validate: caddy validate --config %s --adapter caddyfile
      notify: caddy neu laden

    - name: Caddy läuft
      ansible.builtin.systemd:
        name: caddy
        enabled: true
        state: started

  handlers:
    - name: caddy neu laden
      ansible.builtin.systemd:
        name: caddy
        state: reloaded
```

`Caddyfile.j2` ist die Vorlage oben mit `{{ caddy_site }}` in der ersten Zeile und
`{{ caddy_tls }}` an der Stelle von `tls internal` (leer bei Weg 1). Bei `tls internal`
holt ein Lauf das CA-Zertifikat für die Nodes mit `ansible.builtin.slurp` von
`/var/lib/caddy/.local/share/caddy/pki/authorities/local/root.crt`. Adresse und Alias für den
Einrichtungscode setzt ein Lauf mit `config set hub public_url …` und `config set hub alias …`
als Systembenutzer (wiederholbar, „Für Automatisierung“). Der Code je Node bleibt Handarbeit
(`hub node add`, Übergabe an den User des Nodes).

### Bekannte Grenze

Der Hub begrenzt Fehlversuche am Vertrag nicht ([`vertrag.md`](vertrag.md), „Bekannte
Grenzen“); nach außen wird das dringlicher. Die Weboberfläche fragt seit Task 026 kein Token
mehr ab und antwortet nie 401. Caddy hat ohne
Plugin keine Ratenbegrenzung. Übergang: fail2ban auf Caddys Zugriffslog, die Allowlist in der
NSG, und die Begrenzung am Hub als eigene Aufgabe.

So wie auf der Dev-VM eingerichtet, zählt fail2ban **jede 401 auf 80/443**, ohne Bindung an
einen Pfad: Der Filter liest das Journal von `caddy.service` (dort loggt Caddy ohne `output`;
ein eigenes Log gibt es nicht) und greift auf `"status":401`. Es zählen also gleich: das
abgewiesene Token eines Nodes am Hub (`/kephalaion/hub/v1/`), ein falsches Passwort an der
Anmeldung des Proxys und ein `POST` ohne Sitzung. Die Weboberfläche trägt nichts dazu bei: Ihr
Eingang ist ein `GET` (ohne Sitzung 302 der Anmeldung) und antwortet selbst nie 401.
10 in 10 Minuten sperren dort die Adresse für 80 und 443; 403 zählt nicht, 400 auch nicht.
Wer ins Log einer Datei schreibt wie im Caddyfile oben, richtet den Filter auf die Datei.
Fehlversuche am MCP-Eingang des Nodes sind kein 401; sie zählt eine eigene Jail an einem Feld
im selben Zugriffslog, das der Node über einen Antwort-Header setzt („Node für Clients anderer
Rechner“, „Fehlversuche“).

### Auf dem Rechner des Hubs zu bestätigen

Zwei Annahmen dieser Anleitung sind nur aus der Caddy-Dokumentation belegt, nicht im Betrieb:
dass `header_up Host {upstream_hostport}` beim Hub als `Host: localhost:7434` ankommt (sonst
403, siehe `node hub check`; auf der Dev-VM am 2026-09-29 bestätigt), und ob die öffentliche
IP über LB/NAT kommt und dort eine eigene Freigabe braucht. Seit Task 019 dazu: dass `uri
strip_prefix /kephalaion` nur den Präfix wegnimmt und der Hub `/hub/v1/…` sieht (sonst 404
mit dem Hinweis auf `/hub`, siehe „Proben“).

## Node für Clients anderer Rechner: MCP und Kommandozeile über https

Auch der MCP-Eingang des Nodes (`/mcp`) ist über denselben Reverse-Proxy erreichbar — für
Clients auf einem anderen Rechner, vor allem solche **ohne eigenen Node**: die Assistenten
(`node mcp add --node`), die Erweiterung für VS Code (`kephalaion.nodeUrl`) und die
Kommandozeile (`node dir push|pull --node`). Der Node lauscht weiter nur auf Loopback und
spricht kein TLS; TLS beendet der Proxy, und der Node prüft `Host` und `Origin` wie lokal.
Die **Adresse für Clients** ist `https://<name>/kephalaion` — die Basis ohne `/mcp`, die
Clients hängen `/mcp` an. Entschieden am 2026-10-01, gebaut in Task 023, zuerst auf der
Dev-VM ([`konzept.md`](konzept.md), „Entfernt: MCP über HTTPS“). Für Devcontainer ist dieser
Weg nicht gedacht ([`konzept.md`](konzept.md), „Devcontainer“). Auf einem Rechner mit eigenem
Node bleibt alles lokal wie bisher.

### Caddyfile

Die Vorlage aus „Hub für Nodes anderer Rechner“ mit dem Block für den Node und dem Filter
für das Log (Weg 1 mit Namen; Weg 2 wie oben mit IP und `tls internal`):

```text
{
    # Admin-API nur als Unix-Socket: Auf 127.0.0.1:2019 (Standard) könnte jeder Prozess des
    # Rechners die Konfiguration ersetzen — auch das Log der Fehlversuche abschalten.
    admin unix//var/lib/caddy/admin.sock
    # Kein Request-Header im Log: auch Fehlerlog und reverse_proxy (Logger default).
    log default {
        format filter {
            wrap json
            fields {
                request>headers delete
            }
        }
    }
}

https://hub.example.org {
    # Zugriffslog (Grundlage für fail2ban), ohne Request-Header.
    log {
        format filter {
            wrap json
            fields {
                request>headers delete
            }
        }
    }
    handle /kephalaion/hub/* {
        uri strip_prefix /kephalaion
        request_body {
            max_size 8MiB
        }
        reverse_proxy localhost:7434 {
            header_up Host {upstream_hostport}
        }
    }
    # Fehlversuche des Nodes: sein Antwort-Header X-Keph-Login kommt als Feld keph_login ins
    # Zugriffslog (log_append) und aus der Antwort (header_down) — in allen drei Blöcken des Nodes.
    handle /kephalaion/mcp {
        uri strip_prefix /kephalaion
        request_body {
            max_size 8MiB
        }
        log_append keph_login {http.reverse_proxy.header.X-Keph-Login}
        reverse_proxy localhost:7433 {
            header_up Host {upstream_hostport}
            header_down -X-Keph-Login
        }
    }
    # Routen für Accounts (node account setup und list, Task 028): je ein Block mit genau dem Pfad.
    handle /kephalaion/account/rotate {
        uri strip_prefix /kephalaion
        request_body {
            max_size 64KiB
        }
        log_append keph_login {http.reverse_proxy.header.X-Keph-Login}
        reverse_proxy localhost:7433 {
            header_up Host {upstream_hostport}
            header_down -X-Keph-Login
        }
    }
    handle /kephalaion/account/check {
        uri strip_prefix /kephalaion
        request_body {
            max_size 64KiB
        }
        log_append keph_login {http.reverse_proxy.header.X-Keph-Login}
        reverse_proxy localhost:7433 {
            header_up Host {upstream_hostport}
            header_down -X-Keph-Login
        }
    }
    handle {
        respond 404
    }
}
```

- **Kein Token im Log des Proxys.** Caddy schreibt die Request-Header mit ins Log und schwärzt
  von sich aus nur `Authorization`, `Cookie`, `Proxy-Authorization` und `Set-Cookie`. Ein
  MCP-Client schickt sein Token aber als `X-Keph-Token-<alias>` — ohne Filter stünde es im
  Klartext im Log. Der Name hängt am Alias, ein Filter auf einzelne Header-Namen deckt das nicht
  ab; deshalb fallen alle Request-Header heraus (`request>headers delete`), und zwar an **zwei**
  Stellen: im `log` der Site (Zugriffslog) und als globale Option `log default`. Dorthin
  schreiben das Fehlerlog (ab Status 500, etwa 502, während Kephalaion neu startet) und
  `reverse_proxy` (wenn ein Stream abbricht) — beide mit dem ganzen Request samt Headern. Ein
  Filter nur auf `log` reicht also nicht. `remote_ip` und `status` bleiben; ein fail2ban-Filter
  auf 401 greift weiter. Mit `output file …` gilt dasselbe. Erst wenn der Filter ausgerollt und
  mit einem Dummy-Token geprüft ist, geht ein echtes Token durch den Proxy; steht doch eines im
  Log, wird es rotiert (`node account rotate`).
- **`X-Forwarded-For` ist Voraussetzung.** Daran erkennt der Node, dass eine Anfrage über den
  Proxy kam. Ohne gültige Anmeldung an mindestens einem Hub antwortet er dann **verdeckt**:
  keine Version (`initialize` nennt eine leere Version), kein `update`, keine Namen von Node und
  Hubs — er antwortet, als hätte er keinen Hub-Eintrag. Mit gültiger Anmeldung an einem Hub
  antwortet er wie lokal. Caddys `reverse_proxy` setzt den Header selbst und verwirft einen, den
  der Client mitschickt (solange `trusted_proxies` nicht gesetzt ist). Ein Proxy ohne diesen
  Header ließe jede Anfrage lokal aussehen: Der Node nennte dann jedem Version und Hubs, und er
  setzte den Antwort-Header für Fehlversuche nicht. Für die Sperre selbst spielt
  `X-Forwarded-For` seit Task 025 keine Rolle mehr: Die Jail zählt mit `remote_ip` aus der
  TCP-Verbindung („Fehlversuche“ unten).
- **Admin-API nur als Unix-Socket** (`admin unix//var/lib/caddy/admin.sock`, wie auf der Dev-VM
  seit 2026-10-05). Auf `127.0.0.1:2019` (Standard) könnte jeder Prozess des Rechners ohne
  Anmeldung die laufende Konfiguration ersetzen — `forward_auth` abschalten, jede Antwort mit
  dem Header für Fehlversuche versehen oder das Log davon abschalten. Caddy legt den Socket mit
  `0200` im Home von `caddy` (`0750`) an: nur `caddy` und root kommen heran. `systemctl reload
  caddy` nimmt die Adresse aus dem Caddyfile; ändert sie sich (beim Umstieg), einmal `restart`
  statt `reload`. Die Warnung „admin endpoint on open interface; host checking disabled“ im
  Journal ist dann erwartet: An einen Unix-Socket kommt kein Browser. Grenze: root oder Rechte
  wie root (`sudo`, Gruppe `docker`) und ein Prozess, der den Port des Nodes übernimmt, solange
  der Node neu startet.
- **Ohne Anmeldung des Proxys.** MCP-Clients können kein Formular; sie weisen sich je Hub mit
  `X-Keph-Account-<alias>` und `X-Keph-Token-<alias>` aus, wie Nodes am Hub mit ihrem Token.
  Nach außen ist `/kephalaion/mcp` so offen wie `/kephalaion/hub/`. Steht die Option mit
  `forward_auth` für den Rest von `/kephalaion/*` darin („Hub für Nodes anderer Rechner“), greift
  dieser Block zuerst (Caddy sortiert `handle` nach Pfadlänge).
- **Nur genau `/kephalaion/mcp`**, der Node sieht `/mcp`. Eine andere Adresse
  (`…/kephalaion/mcp/`, `…/kephalaion/x/mcp`, ohne Präfix) landet in `respond 404` bzw. in der
  Anmeldung der Option — dort zählt ein 401 für fail2ban. Die Kommandozeile und die Erweiterung
  erklären das als „Präfix falsch oder Anmeldung des Proxys“.
- **Die Routen für Accounts** (Task 028): `node account setup` rotiert über den Node das
  Einrichtungstoken, `node account list` prüft Token-Dateien — je Vorgang eine Anfrage an
  `/account/rotate` bzw. `/account/check` mit dem Header-Paar, also wie `/mcp` ohne Anmeldung
  des Proxys und ohne Header im Log. Je ein `handle` mit genau dem Pfad, kein benannter Matcher:
  So sortiert Caddy sie (wie `/kephalaion/mcp`) vor einen Block für den Rest von
  `/kephalaion/*` (`caddy adapt` zeigt die Reihenfolge). Ohne die beiden Blöcke antwortet statt
  des Nodes der Proxy (404 bzw. die Anmeldung): `setup` nennt das „dort antwortet kein Node“ und
  lässt das Einrichtungstoken gelten. Über den Proxy verdeckt der Node ohne gültige Anmeldung
  auch hier: „falsches Token“, „Hub unbekannt“ und „der Hub nimmt den Node nicht an“ sind eine
  Antwort (403 `account_unauthenticated`, `hidden`); „Hub nicht erreichbar“ und „Ausgang
  unklar“ bleiben eigene Codes, ohne Version und Namen.
- `header_up Host {upstream_hostport}` wie beim Hub (sonst 403 der Host-Prüfung des Nodes);
  `request_body max_size 8MiB` über den 7 MiB, die `/mcp` annimmt. `Origin` reicht Caddy
  durch: Eine fremde `Origin` bekommt vom Node 403, wie lokal (MCP für Browser ist nicht
  vorgesehen).

### Fehlversuche: eine Jail auf dem Zugriffslog des Proxys

Der Node antwortet bei falschem Token nie 401, sondern wie lokal mit einer Antwort des Werkzeugs
(`isError`) — ein 401 nähmen MCP-Clients als Beginn einer Anmeldung per OAuth, und lokal verlöre
`whoami` seine Hilfe bei falsch eingerichteten Clients. Ein fail2ban-Filter auf 401 im Log des
Proxys sieht davon also nichts. Stattdessen setzt der Node über den Proxy auf jede Anfrage mit
mindestens einem ungültigen Header-Paar (falsches Token, unbekannter oder gesperrter Account,
halbes Paar, Hub noch nie abgeglichen — auch neben einem gültigen Paar) den Antwort-Header
**`X-Keph-Login: invalid`** ([`begriffe.md`](begriffe.md); Task 025). Das Caddyfile oben schreibt
ihn mit `log_append keph_login {http.reverse_proxy.header.X-Keph-Login}` als Feld `keph_login`
in die Zeile des Zugriffslogs — neben `remote_ip` aus der TCP-Verbindung — und nimmt ihn mit
`header_down -X-Keph-Login` aus der Antwort: Der Client sieht ihn nie, und ein Fremder erfährt an
der Antwort nicht, welche Aliase der Node kennt. Der Platzhalter trägt den Header der Antwort des
Upstreams auch nach `header_down`; `resp_headers` im Log zeigt nur, was an den Client geht, und
taugt deshalb nicht (belegt mit Caddy 2.11.7). Die Zeile, gekürzt:

```text
{"level":"info",…,"msg":"handled request","request":{"remote_ip":"80.131.88.238",…,"uri":"/kephalaion/mcp"},…,"status":200,…,"keph_login":"invalid"}
```

Ohne Paar (`initialize` ohne Token), mit gültigem Paar und bei Paaren nur zu Aliasen, die der
Node nicht kennt, ist `keph_login` `null` — dort ist nichts geprüft worden, und unbekannte Aliase
mitzuzählen träfe richtig eingerichtete Clients mit Paaren für Hubs, die dieser Node nicht führt.
**Ein Fehlversuch ist eine Anfrage**, gleich wie viele Paare darin ungültig sind. An den Routen
für Accounts (Task 028) ist ein Fehlversuch eine Anfrage, deren Token der Hub ablehnt (Status 403,
`uri` `/kephalaion/account/rotate` bzw. `/kephalaion/account/check`); nicht bei unbekanntem Alias
und nicht erreichtem Hub. `node account list` verursacht so höchstens einen Fehlversuch je
ungültiger Token-Datei, `node account setup` mit liegender `.pending` höchstens zwei je Aufruf.
Im Log des Nodes steht je Anfrage weiter `login=invalid` hinter `via` (der ersten Adresse aus
`X-Forwarded-For`), zur Diagnose — bis Task 025 zählte die Jail dort, und ein Prozess auf dem
Rechner des Nodes konnte mit gefälschtem `X-Forwarded-For` direkt am Node eine Zeile mit fremder
Adresse erzeugen und sie sperren lassen; bei Caddy erzeugt so eine Anfrage keine Zeile.

Fälschen lässt sich die Zeile nicht: `remote_ip` stammt aus der TCP-Verbindung, `keph_login`
nur aus der Antwort des Nodes, Caddy maskiert Anführungszeichen in Pfad und Host (`\"`), und der
Filter hält `remote_ip` und `uri` im selben `request`-Objekt. Auch eine kodierte Schreibweise des
Pfads geht nicht an der Jail vorbei: Caddy wählt seine Route am dekodierten Pfad und reicht
`…/account/rotat%65` oder `…/%6dcp` so an den Node durch, der Node wählt seine Route aber am
Pfad, wie die Anfrage ihn schreibt — eine solche Anfrage ist 404, ohne dass ein Token geprüft
wird, und ohne Header. `uri` steht im Log mit Präfix und Query (der Node übergeht die Query), der
Filter lässt sie zu. Grenze: root oder Rechte wie root (`sudo`, Gruppe `docker`) und ein Prozess,
der den Port des Nodes übernimmt, solange der Node neu startet.

Filter und Jail, Schwelle und Fenster wie bei der Jail für 401 im Log des Proxys:

```ini
# /etc/fail2ban/filter.d/kephalaion-mcp.conf
[Definition]
failregex = "request":\{"remote_ip":"<ADDR>",[^}]*"uri":"/kephalaion/(?:mcp|account/rotate|account/check)(?:\?[^"]*)?"[^}]*\}.*"keph_login":"invalid"
ignoreregex =
journalmatch = _SYSTEMD_UNIT=caddy.service

# /etc/fail2ban/jail.d/kephalaion.local (Auszug)
[kephalaion-mcp]
enabled  = true
backend  = systemd
filter   = kephalaion-mcp
port     = http,https
findtime = 10m
maxretry = 10
bantime  = 1h
```

Prüfen ohne Sperre: `fail2ban-regex systemd-journal /etc/fail2ban/filter.d/kephalaion-mcp.conf`
trifft nur Zeilen der drei Routen mit `"keph_login":"invalid"`; `journalctl -u caddy -o cat |
grep -c '"keph_login":"invalid"'` zählt sie. Wer ins Log einer Datei schreibt, richtet `logpath`
auf die Datei. Der Filter ist nicht an der Zeit verankert: fail2ban nimmt sie aus dem
Journal-Eintrag (Präfix `<host> caddy[<pid>]: …`). Geprüft am 2026-10-09 mit Caddy 2.11.7 und
fail2ban 1.0.2 gegen 16 Zeilen (6 Treffer, 10 Negativzeilen übergangen) und auf der Dev-VM
(`~/dev/vm/ansible/roles/kephalaion/README.md`, „Stand 2026-10-09“).

**Folgen einer Sperre.** fail2ban sperrt die ganze Adresse auf 80 und 443 — auch den Abgleich
eines Nodes vom selben Rechner mit dem Hub hinter demselben Proxy und die Weboberfläche. Die
eigene Adresse ist nicht ausgenommen, nur was die Jail ausdrücklich ausnimmt. Ein falsch
eingerichteter Assistent zählt schon beim Start einer Sitzung mehrere Fehlversuche
(`initialize`, `tools/list`, je eine Anfrage) und danach einen je Werkzeugaufruf: Nach wenigen
Sitzungen ist die Adresse gesperrt — ebenso mit einem veralteten Token, etwa einer Kopie nach
`rotate` am Original; eine Adresse mit früherer Sperre zählt doppelt, für sie reichen 5.
Erkennbar an `"keph_login":"invalid"` im Log des Proxys und `login=invalid` im Log des Nodes;
Abhilfe: das Token beim Client erneuern, dann `fail2ban-client set kephalaion-mcp unbanip
<adresse>` per SSH. Eine Jail für 401 im Log des Proxys zählt getrennt. Zwei Schranken davor
(Task 025): Die Erweiterung für VS Code pausiert an einer entfernten Adresse ein ungültiges Paar
von selbst — über alle Fenster eines Rechners höchstens 4 Fehlversuche in 10 min
([`vscode.md`](vscode.md), „Fehlversuche“) —, und nach `node account rotate` an einem anderen
Rechner stößt der Node den Abgleich an, sobald er das neue Token gegen die alte Zeile abweist
(gedrosselt; [`konzept.md`](konzept.md), „Kommunikation“): Das Fenster dauert Sekunden, nicht bis
zu `sync_interval`. Eine laufende Verbindung mit dem alten Token zählt weiter je Werkzeugaufruf —
nach `rotate` die Sitzung neu starten bzw. den MCP-Server neu verbinden.

### Proben

Von außen (ohne Token; nur Dummy-Tokens, solange der Filter nicht geprüft ist):

```sh
U=https://hub.example.org/kephalaion/mcp
H='-H Content-Type:application/json -H Accept:application/json,text/event-stream'
# initialize ohne Anmeldung: 200, "serverInfo":{"name":"kephalaion","version":""}
curl -sS $H -X POST "$U" --data '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"probe","version":"0"}}}'
# whoami ohne Paar: "hidden":true, leere hubs, keine Version
curl -sS $H -X POST "$U" --data '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"whoami","arguments":{}}}'
# fremde Origin: 403 vom Node (kein 401, zählt nirgends)
curl -sS -o /dev/null -w '%{http_code}\n' $H -H 'Origin: https://example.com' -X POST "$U" --data '{}'
# Route für Accounts ohne Paar: 400 invalid vom Node (nicht die Anmeldung des Proxys)
curl -sS -X POST https://hub.example.org/kephalaion/account/check
# mit Dummy-Paar: 403, "hidden":true, ohne X-Keph-Login in der Antwort; im Journal von Caddy
# eine Zeile mit "keph_login":"invalid", im Journal des Nodes via=… login=invalid
curl -sS -X POST -H 'X-Keph-Account-team: probe' -H "X-Keph-Token-team: <dummy-token>" \
  https://hub.example.org/kephalaion/account/check
```

Auf dem Rechner des Nodes zeigt dasselbe `whoami` an `http://127.0.0.1:7433/mcp` (ohne
`X-Forwarded-For`) alles wie bisher; `ss -ltn` zeigt den Node nur auf `127.0.0.1:7433`. Im Log
des Proxys steht kein `X-Keph-Token-…` — je Token gesucht, ohne es auszugeben:
`journalctl -u caddy | grep -c -F -f <token-datei>` → 0.

### Client-Seite

```sh
N=https://hub.example.org/kephalaion

# Kommandozeile: Ordner abgleichen über den entfernten Node
kephalaion node dir pull vm:test vendor/test-docs ./test-docs --node "$N"
kephalaion node dir push vm:test vendor/meins ./meins --node "$N"     # Ziel wie lokal (vendor/, Scope)

# Assistenten: Eintrag mit dieser Adresse, nur die gewählten Hubs
kephalaion node mcp add --node "$N" --hub vm
kephalaion node mcp status --node "$N" --hub vm   # eingetragen / weicht ab / fehlt
```

- `<hub>` und `--hub` nennen den **Alias des Hub-Eintrags am entfernten Node** (auf der VM
  `vm`); so heißt auch das Verzeichnis unter `tokens/`. Der Account kommt wie lokal aus
  `--account`, dem Standard-Account oder der einzigen Token-Datei unter
  `~/.config/kephalaion/tokens/<alias>/` („Mehrere Accounts an einem Hub“ oben).
- `http` geht nur zu diesem Rechner (`localhost`, `127.0.0.1`, `[::1]`) und zu
  `host.docker.internal`, alles andere nur über `https` — sonst gingen Tokens im Klartext übers
  Netz. Keine Query, kein User in der Adresse, keiner Weiterleitung wird gefolgt.
- **Erst prüfen, dann eintragen.** Vor dem ersten Token fragen `node dir`, `node mcp add` und
  `status` den Node an: das Zertifikat gegen die System-Roots oder `--ca-file`, dann
  `initialize` ohne Token. Scheitert das, schreibt `add` nichts und sagt warum: Zertifikat
  nicht vertraut, für einen anderen Namen oder abgelaufen; Gegenseite ohne TLS; „Präfix falsch
  oder Anmeldung des Proxys“ (401, Weiterleitung, HTML); nicht erreichbar.
- **Wahl der Hubs** (`--hub <alias>`, wiederholbar): An eine entfernte Adresse gehen nur die
  Header-Paare der gewählten Hubs — sonst gingen Tokens von Hubs, die der entfernte Node nicht
  kennt, durch den Proxy. Die Wahl steht fest im Eintrag (beim Helfer als `--hub`, bei OpenCode
  als Verweise nur auf ihre Token-Dateien); ein Hub, der später unter `tokens/` hinzukommt,
  geht nicht mit. Ohne `--hub` nimmt `add` den Hub nur, wenn unter `tokens/` genau einer liegt.
- Die Erweiterung für VS Code folgt denselben Regeln: `kephalaion.nodeUrl` auf die Adresse,
  `kephalaion.hubs` als Wahl ([`vscode.md`](vscode.md)).

### Ein Client ohne eigenen Node

Ein Rechner, auf dem kein Node läuft, braucht nur das Binary (für `node account setup|list`,
`node mcp headers` — den Helfer von Claude Code und Codex — und `node dir`) und einen Account am
Hub. Eingerichtet wird er über den entfernten Node (Task 028):

1. **Am Hub** ein eigener Account je Rechner (Schema `<user>-<rechner>`), mit Rechten:
   `hub account add alice-laptop --user alice`, `hub account grant alice-laptop wissen
   --write`. Das Einrichtungstoken zeigt der Hub genau einmal; der Verwalter gibt es dem User.
   Der Account braucht eine Collection, die der entfernte Node abgleichen darf.
2. **Die Adresse des Clients freigeben**, wo 443 nur für freigegebene Adressen offen ist (in
   Azure die NSG).
3. **Der User richtet ein**, auf seinem Rechner, mit einem Aufruf:

   ```sh
   kephalaion node account setup team alice-laptop <einrichtungstoken> --node https://<name>/kephalaion
   kephalaion node account list --node https://<name>/kephalaion
   ```

   `team` ist der Alias des Hub-Eintrags **am entfernten Node**, denn er steht im Namen des
   Headers und des Verzeichnisses unter `tokens/`. `setup` prüft den Node ohne Token (mit
   `--ca-file` gegen eine eigene CA), lässt ihn rotieren, schreibt
   `~/.config/kephalaion/tokens/team/alice-laptop.token` (`0600`) und trägt den Node bei den
   Assistenten ein wie `kephalaion node mcp add --node https://<name>/kephalaion --hub team`.
4. `node dir … --node https://<name>/kephalaion`.

Der alte Weg — das erste `rotate` am Node des Hub-Rechners als Systembenutzer und die
Token-Datei per SSH übergeben („Hub-Einträge und Accounts, von Hand“, Sonderfall) — geht weiter,
ist aber nur noch ein Sonderfall.

**Standard und Auskunft auf einem Client ohne eigenen Node (Task 037):** `node account default`
trägt hier nichts ein; Claude Code und Codex folgen dem Standard über den Helfer, OpenCode zieht
`kephalaion node mcp add --node https://<name>/kephalaion --assistant opencode --account
<hub>=<account>` nach. `node client` beschreibt den lokalen Rechner: Es nennt die Standardadresse
`127.0.0.1:7433`, nicht den entfernten Node („Auskunft für Clients“ oben).

**Spätere Rotation:** `setup` richtet nur ein (es bricht ab, wenn die Token-Datei schon da
ist), und `node account rotate` braucht einen Hub-Eintrag am eigenen Node; die automatischen
Anstöße (`install.sh`, `rotate`, `check`) laufen auf einem Rechner ohne Node nie. Wer keinen
eigenen Node hat, braucht für jedes spätere Rotieren weiter den Verwalter: ein neues
Einrichtungstoken (`hub account token alice-laptop`), die alte Token-Datei löschen, dann `setup`
erneut — oder `rotate` am Node mit Hub-Eintrag und die Datei übergeben. Ein Kommando für das
spätere Rotieren über den Node ist Folgearbeit (Todo 18). Der Eintrag bei den Assistenten
bleibt richtig (er liest die Datei), wirksam mit einer neuen Sitzung. Bis die neue Datei da ist,
schickt der Client das alte Token — jede Anfrage ein Fehlversuch für die Jail (die Erweiterung
für VS Code pausiert das Paar nach dem ersten; ein Assistent nicht).

### Grenzen

- **Ein Rechner mit eigenem Node:** `--node` überschreibt die Adresse aus der config nur für
  diesen Aufruf. Die automatischen Anstöße setzen wieder die lokale Adresse ein, und `node mcp
  status` ohne `--node` meldet bis dahin „weicht ab“. Gedacht ist die entfernte Adresse für
  Rechner ohne eigenen Node.
- **Ein abweichender Alias geht nicht.** Auf einem Rechner mit eigenem Node trägt das
  Verzeichnis unter `tokens/` den eigenen Alias des Hubs; der entfernte Node erwartet seinen.
  Das geht nur, wenn beide gleich heißen (auf der WSL heißen beide `vm`).
- **Eigene CA:** `--ca-file` dient nur der Prüfung vor dem Eintragen. Die Assistenten prüfen
  das Zertifikat mit ihren eigenen Trust-Stores: Mit Let's Encrypt (Weg 1) nehmen Claude Code,
  OpenCode, Codex und die Erweiterung für VS Code die Adresse ohne Weiteres an (abgenommen am
  2026-10-02 gegen die Dev-VM). Für eine eigene CA (Weg 2) kennen die Assistenten je einen Weg —
  Codex `CODEX_CA_CERTIFICATE` oder `SSL_CERT_FILE`, OpenCode `NODE_EXTRA_CA_CERTS` (oder die
  System-CA), Claude Code `NODE_EXTRA_CA_CERTS`, die Erweiterung für VS Code die CA des Extension
  Hosts (`NODE_EXTRA_CA_CERTS`) —, gesetzt in der Umgebung, in der der Assistent startet. Geprüft
  ist das nicht; nur die Zeichenketten stehen in den Binaries (gefunden mit strings, 2026-10-01).
- **Devcontainer:** nicht dieser Weg ([`konzept.md`](konzept.md), „Devcontainer“).

### Ansible

Wie „Hub für Nodes anderer Rechner“, „Ansible“: `Caddyfile.j2` ist die Vorlage oben (mit
`admin unix//…`, beiden Filtern und den drei Blöcken des Nodes samt `log_append` und
`header_down`), dazu Filter und Jail für fail2ban als Dateien:

```yaml
- name: fail2ban für den MCP-Eingang des Nodes
  ansible.builtin.copy:
    src: "{{ item.src }}"
    dest: "{{ item.dest }}"
    owner: root
    group: root
    mode: "0644"
  loop:
    - { src: fail2ban/kephalaion-mcp.conf, dest: /etc/fail2ban/filter.d/kephalaion-mcp.conf }
    - { src: fail2ban/kephalaion.local, dest: /etc/fail2ban/jail.d/kephalaion.local }
  notify: fail2ban neu laden    # Handler: fail2ban-client -t, dann fail2ban-client reload
```

**Reihenfolge:** erst das Binary mit Task 025 (es setzt den Antwort-Header; ein Node vor Task 023
nennte über den Block seine Version), dann das Caddyfile, dann die Jail; Tokens der Clients erst
danach. Wie es auf der Dev-VM aussieht: `~/dev/vm/ansible/roles/kephalaion/README.md`, „Stand
2026-10-09“ (Rollen `kephalaion`, `caddy`, `fail2ban`, je `make deploy ROLE=…`).

## Sicherung und Wiederherstellung

Gesichert wird die Datenbank des Hubs. Sie hält alles, was sich nicht neu erzeugen lässt:
Inhalte, Versionsgeschichte, Collections, Nodes, Accounts und Rechte. `node.db` und die Replicas
brauchen keine Sicherung — Replicas sind abgeleitet und gleichen sich neu ab, die Hub-Einträge
des Nodes samt ihren Tokens sichert `config export`.

### Sichern: `hub backup`

```sh
sudo -u kephalaion kephalaion hub backup        # global; pro User: kephalaion hub backup
# Sicherung: /var/lib/kephalaion/backups/hub-20261114T021500Z-r5411.db (48234496 Bytes, Revision 5411); 14 Stände behalten, 1 gelöscht.
```

`kephalaion hub backup [--dir <verzeichnis>] [--keep <n>] [--config <pfad>]` läuft **neben
`serve`**: Der Dienst bleibt an, und kein Schreiber wartet. Die Sicherung ist ein Stand — eine
Revision, nie die Kopie einer halb geschriebenen Datei. Die `hub.db` von Hand zu kopieren,
leistet das nicht: Die Datenbank steht auf WAL, der jüngste Stand liegt dann in `hub.db-wal`.

- **Ablauf:** Snapshot (`VACUUM INTO`, in einer Lesetransaktion) in eine verdeckte Datei
  `.hub-backup-<zufall>.tmp` im Zielverzeichnis, auf WAL umstellen, prüfen, schließen und erst
  dann umbenennen in `hub-<UTC JJJJMMTTThhmmssZ>-r<revision>.db`. Die Revision im Namen ist die
  aus `db_info` der geschriebenen Datei, also die des Snapshots.
- **Prüfung** der geschriebenen Datei: `PRAGMA integrity_check` ist `ok`, `journal_mode` ist
  `wal`, die Rolle ist `hub`, die Schemafassung die dieses Binarys. Besteht sie eine davon nicht,
  wird sie gelöscht, und das Kommando endet mit Exit-Code 1 — eine fehlerhafte Sicherung bleibt
  nie liegen. Die Rotation läuft dann nicht: Ein Fehlschlag kostet keinen alten Stand.
- **Ort und Rechte:** ohne `--dir` das Verzeichnis `backups/` neben der `hub.db` (global
  `/var/lib/kephalaion/backups/`); fehlt es, wird es mit `0700` angelegt. Jede Sicherung hat
  `0600`. Sie enthält alle Inhalte und die Hashes der Tokens — sie gehört nur dem Benutzer, unter
  dem der Hub läuft, und wird auf dem Rechner nicht weiter freigegeben.
- **Rotation:** Nach einer gelungenen Sicherung bleiben die jüngsten `--keep` Stände (Standard
  14, die neue mitgezählt), ältere werden gelöscht. Gezählt und gelöscht werden nur Dateien, die
  genau wie eine Sicherung heißen (`hub-<zeit>-r<revision>.db`); alles andere im Verzeichnis
  bleibt. `--keep 0` löscht nichts.
- **Ausgabe:** eine Zeile mit Pfad, Größe, Revision und der Zahl behaltener und gelöschter
  Stände. Exit-Code 0 gesichert, 1 Fehler (auch wenn die Sicherung liegt, aber alte Stände sich
  nicht löschen ließen — die Zeile steht dann trotzdem da), 2 falscher Aufruf.
- **Als Systembenutzer:** In der globalen Installation `hub backup` von Hand nur als `sudo -u
  kephalaion …`. Als root angelegt, gehörten `backups/` und die Dateien root, und der Timer, der
  als `kephalaion` läuft, scheiterte daran.
- Gesichert wird nur eine SQLite-Datenbank.

### Regelmäßig: ein Timer (global)

Zwei Units neben `kephalaion.service`. Der Dienst der Sicherung übernimmt aus der System-Unit
(`kephalaion service unit --system`) Benutzer, config und Härtung — und `StateDirectory`: Unter
`ProtectSystem=strict` wäre `/var/lib/kephalaion` sonst nicht beschreibbar, und `backups/` liegt
darunter.

```ini
# /etc/systemd/system/kephalaion-backup.service
[Unit]
Description=Kephalaion: Sicherung der Hub-Datenbank (kephalaion hub backup)
Documentation=https://github.com/kephalaion/kephalaion/blob/main/docs/installation.md
ConditionPathExists=/var/lib/kephalaion/hub.db

[Service]
Type=oneshot
User=kephalaion
Group=kephalaion
Environment=KEPHALAION_CONFIG=/etc/kephalaion/config.yaml
ExecStart=/usr/local/bin/kephalaion hub backup --keep 14
StateDirectory=kephalaion
StateDirectoryMode=0700
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
```

```ini
# /etc/systemd/system/kephalaion-backup.timer
[Unit]
Description=Kephalaion: tägliche Sicherung der Hub-Datenbank

[Timer]
OnCalendar=*-*-* 03:15:00
Persistent=true

[Install]
WantedBy=timers.target
```

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now kephalaion-backup.timer
systemctl list-timers kephalaion-backup.timer       # nächster Lauf
sudo systemctl start kephalaion-backup.service      # einmal sofort
journalctl -u kephalaion-backup.service             # die Zeile jeder Sicherung, oder der Fehler
```

`Persistent=true` holt einen Lauf nach, den der Rechner ausgeschaltet verpasst hat. Der Timer
läuft unabhängig von `kephalaion.service` — auch bei angehaltenem Dienst. Pro User gibt es keinen
fertigen Timer; dort ruft ein eigener Timer oder cron `kephalaion hub backup` auf.

**Die Sicherungen liegen auf demselben Rechner wie die `hub.db`.** Gegen den Verlust des Rechners
oder seiner Platte hilft nur eine Kopie woanders. Geholt wird sie über den Zugang des Verwalters,
ohne das Verzeichnis freizugeben:

```sh
ssh <admin>@<hub> 'sudo ls /var/lib/kephalaion/backups'
ssh <admin>@<hub> 'sudo cat /var/lib/kephalaion/backups/hub-20261114T021500Z-r5411.db' \
  > hub-20261114T021500Z-r5411.db && chmod 600 hub-20261114T021500Z-r5411.db
```

### Wiederherstellen

Zurückgespielt wird bei angehaltenem Dienst, global als Verwalter:

```sh
K="sudo -u kephalaion kephalaion"
sudo systemctl stop kephalaion                                   # 1. Dienst stoppen
sudo install -d -o kephalaion -g kephalaion -m 0700 /var/lib/kephalaion/alt
sudo sh -c 'mv /var/lib/kephalaion/hub.db* /var/lib/kephalaion/alt/'   # 2. hub.db samt -wal, -shm (und .lock) beiseite
sudo install -o kephalaion -g kephalaion -m 0600 \
  /var/lib/kephalaion/backups/hub-20261114T021500Z-r5411.db \
  /var/lib/kephalaion/hub.db                                     # 3. die Sicherung als hub.db einsetzen
$K hub reset-id                                                  # 4. neue hub_id: <alt> → <neu>
sudo systemctl start kephalaion                                  # 5. Dienst starten
$K status                                                        # 6. Revision der Sicherung, neue hub_id, serve läuft
```

- **Schritt 2** nimmt `-wal` und `-shm` mit: Ein liegengebliebenes `hub.db-wal` der alten Datei
  gehört nicht zur eingesetzten. Ist die `hub.db` verloren, entfällt der Schritt bis auf solche
  Reste. `alt/` löscht der Verwalter, wenn der Hub wieder läuft.
- **Schritt 3 von außen:** Liegt die Sicherung nur noch auf dem eigenen Rechner, kommt sie zuerst
  zurück auf den Rechner des Hubs und von dort an ihre Stelle:

  ```sh
  scp -p hub-20261114T021500Z-r5411.db <admin>@<hub>:
  ssh <admin>@<hub> 'sudo install -o kephalaion -g kephalaion -m 0600 \
    hub-20261114T021500Z-r5411.db /var/lib/kephalaion/hub.db && rm hub-20261114T021500Z-r5411.db'
  ```
- **Schritt 4 als Systembenutzer**, wie `hub backup`: `hub reset-id` nimmt die Sperre von `serve`
  und legt dafür `hub.db.lock` an; beim Öffnen entstehen `-wal` und `-shm`. Als root angelegt,
  gehörten sie root, und `serve` scheiterte als `kephalaion` daran. Läuft `serve` noch, endet
  `hub reset-id` mit Exit-Code 1 und ändert nichts.
- **Dieselbe Schemafassung:** Eine Sicherung passt nur zu einem Binary mit der Schemafassung, mit
  der sie geschrieben wurde (`kephalaion status` zeigt sie). Passt sie nicht, lehnen `hub
  reset-id` und `serve` die Datei ab. Über einen Sprung der Schemafassung hinweg führt der Weg
  über einen Export (unten), sobald `hub restore` die Vorfassung abbilden kann, sonst der unter
  „Neue Schemafassung“ (`config export`, `hub import`).

Pro User dasselbe ohne `sudo`, mit den Orten unter `~/.local/share/kephalaion/` und `kephalaion
service uninstall` bzw. `install` statt `systemctl`.

**Warum `hub reset-id` dazugehört.** Eine Sicherung entsteht im laufenden Betrieb und ist nie
sicher der letzte Stand: Nodes können danach schon spätere Revisionen abgeglichen haben. Mit
derselben `hub_id` bemerkt ein Node das nur, solange sein Stand über der Revision des Hubs liegt.
Schreibt der zurückgespielte Hub weiter und erreicht diese Revision wieder, fragt der Node „alles
seit X“, bekommt nur das Neue, und seine Replica behält Stände, die es am Hub nicht mehr gibt —
still. `kephalaion hub reset-id [--config <pfad>]` vergibt dem Hub eine neue `hub_id` (Ausgabe
`hub_id: <alt> → <neu>`); Dokumente und Revision bleiben. An der neuen `hub_id` erkennt jeder
Node den Wechsel: Beim nächsten Abgleich leert er seine Replica und gleicht von vorn ab (`node
sync` meldet „hub_id gewechselt … Replica geleert und von vorn abgeglichen“; `serve` tut es im
Hintergrund von selbst). Clients sehen das wie jedes Leeren der Replica: `changes` meldet
`reset`.

**Was nach der Sicherung geschah, fehlt dem Hub** — Dokumente und Revisionen, aber auch jede
Änderung an Collections, Nodes, Accounts und Rechten, und jedes Token, das danach ersetzt wurde.
Der Hub speichert von einem Token nur den Hash; zurückgespielt gilt wieder der Hash aus der Zeit
der Sicherung. Für einen Node oder Account, dessen Token nach der Sicherung rotiert wurde (`node
setup`, `node hub rotate`, `node account setup`, `node account rotate`), heißt das:

- **Das Token, das er jetzt hat, kennt der Hub nicht.** Der Node bekommt bei `node sync` und
  `node hub check` „nicht angemeldet“; er leert seine Replica dann auch nicht, sondern liefert
  weiter aus dem alten Stand, bis er wieder hineinkommt. Ein Account ist `ungültig` (`node account
  list`, `status`); kommt schon sein Node nicht hinein, steht dort `nicht geprüft`.
- **Selbst rotieren hilft nicht:** `node hub rotate` und `node account rotate` melden sich mit dem
  bisherigen Token an, und das gilt nicht — der Hub lehnt ab, nichts ändert sich.
- **Am Hub gilt wieder das Token von vor der Rotation** — auch ein Einrichtungscode oder
  Einrichtungstoken, das längst eingelöst war. Wer es noch hat (Shell-Verlauf, Messenger), käme
  damit hinein, bis es ersetzt ist.

Der Verwalter gibt deshalb für jeden solchen Node und Account ein neues aus; das alte ist damit
wertlos, und eingelöst wird wie bei der Einrichtung:

```sh
$K hub node token <name>            # neuer Einrichtungscode (ohne public_url: das Token)
# am Node: kephalaion node setup <code> — übernimmt ihn für den vorhandenen Hub-Eintrag und rotiert;
# ohne Code: kephalaion node hub token <alias> --token-stdin, danach kephalaion node hub rotate <alias>

$K hub account token <name>         # neues Einrichtungstoken
# beim User: die alte Token-Datei ~/.config/kephalaion/tokens/<hub>/<account>.token löschen
# (setup bricht ab, solange sie liegt), dann kephalaion node account setup <hub> <account> <token>
```

Welche Tokens betroffen sind, weiß der Hub nicht — von der Rotation steht in der Sicherung
nichts. Es zeigt sich am Node (`node hub check <alias>`, `node account list`). Nodes und
Accounts, die erst nach der Sicherung angelegt wurden, gibt es am Hub nicht mehr; sie werden neu
angelegt.

### Umzug und Wiederherstellen über einen Export

`hub backup` kopiert die SQLite-Datei: Sie passt nur zu SQLite und nur zu einem Binary mit
derselben Schemafassung. `kephalaion hub export` schreibt den Inhalt des Hubs dagegen in ein
Archiv, das an keiner Datenbank hängt, und `kephalaion hub restore` spielt es in einen frisch
angelegten, leeren Hub ein — der Weg für einen Umzug (auf einen anderen Rechner, später auf
PostgreSQL) und über eine neue Schemafassung.

```sh
sudo -u kephalaion kephalaion hub export --output /var/lib/kephalaion/hub-export.tar.gz
# Export: /var/lib/kephalaion/hub-export.tar.gz (9512338 Bytes, Revision 5411, hub_id 01J…, 23817 Zeilen, 1210 Dateien), bei angehaltenem serve (serve_stopped: true).
```

- **Inhalt:** alles aus der Datenbank des Hubs — Dokumente samt Versionsgeschichte und
  Löschmarken, Protokoll (`actions`), Collections samt geholtem Stand, Nodes, Accounts mit
  Rechten, `settings`, Revision und `hub_id`; nur `requests` (Idempotenzschlüssel, gelten 24
  Stunden) nicht. Im `tar.gz`, ohne kephalaion lesbar: `manifest.json`, je Tabelle
  `<tabelle>.jsonl` (eine Zeile JSON je Datenbankzeile) und unter `files/<collection>/<name>`
  der lebende Inhalt jedes Dokuments, nur zum Lesen.
- **Ein Stand, kein Schreiber wartet:** gelesen in einer einzigen Lesetransaktion, auch neben
  `serve`. Vorher versucht `hub export`, ohne zu warten, die Sperre von `serve` zu nehmen
  (`<db>.lock`); gelingt das, hält es sie bis zum Ende und vermerkt `serve_stopped: true` im
  Manifest, sonst `false`.
- **Datei `0600`,** erst verdeckt neben dem Ziel, dann umbenannt; eine vorhandene Datei wird
  ersetzt. Sie enthält alle Inhalte und die Hashes der Tokens — nach dem Umzug löschen.
- **Abgrenzung:** `config export` trägt die config beider Rollen, `settings` und die lokalen
  Tabellen samt den Tokens der Hub-Einträge des Nodes, aber keine Inhalte; `hub export` trägt den
  Inhalt der Hub-Datenbank, Tokens nur als Hash. Beides zusammen ist der vollständige Stand.

Der Ablauf, global als Verwalter. Der Ziel-Hub bekommt eine **eigene config**, denn `hub init`
bricht ab, solange die config schon einen Abschnitt `hub:` hat; sie liegt ebenfalls in
`/etc/kephalaion/` (das Verzeichnis gehört `kephalaion`, der laufende Dienst schreibt dort nie):

```sh
K="sudo -u kephalaion kephalaion"
sudo systemctl stop kephalaion                                    # 1. serve anhalten
$K hub export --output /var/lib/kephalaion/hub-export.tar.gz      # 2. serve_stopped: true
$K hub init --config /etc/kephalaion/hub-neu.yaml   --db sqlite:///var/lib/kephalaion/hub-neu.db                    # 3. Ziel-Hub, leer, eigene config
$K hub restore --config /etc/kephalaion/hub-neu.yaml --keep-hub-id   /var/lib/kephalaion/hub-export.tar.gz                           # 4. einspielen, alte hub_id
sudo -u kephalaion $EDITOR /etc/kephalaion/config.yaml            # 5. in hub: nur db auf den Wert aus hub-neu.yaml
sudo systemctl start kephalaion                                   # 6. Dienst starten
$K status                                                         # 7. Revision des Exports, hub_id, serve läuft
```

- **Schritt 1 und `--keep-hub-id`:** Nur ein Export bei angehaltenem `serve` ist sicher der
  letzte Stand; nur er trägt `serve_stopped: true`, und nur dann nimmt `hub restore
  --keep-hub-id` an — die Nodes gleichen danach ohne Neuaufbau weiter ab. Zwischen Export und
  Schritt 5 darf gegen die alte Datenbank nichts mehr schreiben: weder `serve` noch ein
  schreibendes `hub`-Kommando. Ohne die Option (auch nach einem Export aus dem laufenden Betrieb,
  etwa zum Wiederherstellen) behält der neue Hub die `hub_id` aus `hub init`, und jeder Node leert
  beim nächsten Abgleich seine Replica und gleicht von vorn ab — wie nach `hub reset-id` oben.
- **Schritt 3:** `hub restore` schreibt nur in einen leeren Hub: keine Tabelle des Exports hat
  eine Zeile (`requests` zählt nicht). Ein frisches `hub init` erfüllt das; sonst nennt die
  Meldung die belegte Tabelle, und nichts ändert sich. `--db` mit neuem Pfad, solange der alte
  belegt ist.
- **Schritt 4** läuft nur bei angehaltenem `serve` (es nimmt dessen Sperre) und schreibt alles
  oder nichts, in einer Transaktion. Darüber hinaus schreibt es nichts: keine Zeile ins
  Protokoll, in `db_info` nur die Revision des Exports und mit `--keep-hub-id` dessen `hub_id`.
  Es lehnt ab, ohne etwas zu ändern: eine unbekannte Format-Fassung, eine Schemafassung, für die
  das Binary keine Abbildung kennt, Teile, deren Zeilen nicht zum Manifest passen,
  `--keep-hub-id` nach einem Export mit `serve_stopped: false`.
- **Schritt 5:** Im Abschnitt `hub:` der config des Dienstes nur `db` umstellen (unter
  PostgreSQL samt `db_password_env`, wenn die neue config es nennt); `listen` und ein Abschnitt
  `node:` bleiben — in der globalen Installation stehen `hub:` und `node:` meist zusammen in
  `/etc/kephalaion/config.yaml`. Die Datei tauschen nur, wenn sie allein `hub:` trägt. Wo
  Ansible den Hub einrichtet, stellt die Rolle die config um (ihre Vorlage der config), nicht
  die Hand; `hub init`, `hub export` und `hub restore` laufen dort wie hier von Hand.
- **Als Systembenutzer:** `hub init`, `hub export` und `hub restore` in der globalen
  Installation nur als `sudo -u kephalaion …`. Als root angelegt, gehörten Datenbank und
  Sperrdatei `<db>.lock` root, und `serve` scheiterte als `kephalaion` daran.
- **Danach:** Die alte Datenbank (`hub.db` samt `-wal`, `-shm`, `.lock`) beiseitelegen, wie unter
  „Wiederherstellen“, und löschen, wenn der Hub wieder läuft; ebenso den Export.
- **Tokens:** Was nach dem Export geschah, fehlt dem Hub — auch jedes Token, das danach rotiert
  wurde. Es gilt dasselbe wie nach einer Sicherung („Was nach der Sicherung geschah, fehlt dem
  Hub“, oben): Der Verwalter gibt es neu aus. Nach einem Export bei angehaltenem `serve` kann
  nichts dazwischen liegen.

Pro User dasselbe ohne `sudo`, mit einer eigenen config etwa unter `~/.config/kephalaion/hub-neu.yaml`
und `kephalaion service uninstall` bzw. `install` statt `systemctl`.

## Neue Schemafassung: node.db oder hub.db neu anlegen

`kephalaion upgrade --auto` erkennt einen solchen Sprung vor dem Ersetzen (die Probe mit dem neuen
Binary, „Upgrade: was Kephalaion meldet“) und meldet `skipped`, `schema` — das Upgrade geht dann
den Weg hier, von Hand.

Migrationen gibt es noch nicht; ein Sprung der Schemafassung (zuletzt `node.db` 4 → 5 mit
`hubs.ca`, Task 018) heißt: Das neue Binary lehnt die vorhandene `node.db` ab, sie ist neu
anzulegen. `init` überschreibt nicht und bricht ab, solange die Rolle in der config steht —
deshalb in dieser Reihenfolge, global als Systembenutzer:

```sh
K="sudo -u kephalaion kephalaion"
$K config export --output /var/lib/kephalaion/keph-config.yaml   # 1. mit dem ALTEN Binary (Tokens, 0600)
# 2. das neue Binary installieren (oben), dann:
sudo systemctl stop kephalaion                                    # 3. serve stoppen
sudo rm /var/lib/kephalaion/node.db /var/lib/kephalaion/node.db.lock
sudo rm -r /var/lib/kephalaion/replicas                           # 4. node.db und die Replicas daneben
sudo -u kephalaion $EDITOR /etc/kephalaion/config.yaml            # 5. den Abschnitt node: herausnehmen
$K node init --config /etc/kephalaion/config.yaml \
  --db sqlite:///var/lib/kephalaion/node.db --listen 127.0.0.1:7433   # 6. neu anlegen
$K config import /var/lib/kephalaion/keph-config.yaml             # 7. Hub-Einträge samt Tokens zurück
sudo rm /var/lib/kephalaion/keph-config.yaml
sudo systemctl start kephalaion                                   # 8. die Replicas gleichen sich neu ab
```

Die Hub-Einträge behalten ihre Tokens über Export und Import, `hub.db` bleibt unberührt, die
Replicas legt der erste Abgleich neu an. Pro User dasselbe ohne `sudo` mit den Orten unter
`~/.local/share/kephalaion/` und `kephalaion service uninstall` bzw. `install` statt
`systemctl` (README, „Einrichten“).

**`hub.db` neu anlegen** (zuletzt 6 → 7 mit der Tabelle `requests` für den Idempotenzschlüssel
der Schreibvorgänge, Task 032; davor 5 → 6 mit `collections.public` und dem geholten Stand, Task
031) geht denselben Weg mit `hub` statt `node` — Export mit dem alten Binary, `serve` stoppen,
`hub.db` und `hub.db.lock` entfernen, den Abschnitt `hub:` herausnehmen, `hub init --db
sqlite:///var/lib/kephalaion/hub.db --listen 127.0.0.1:7434`, `config import` —, danach:

```sh
$K hub import wissen /pfad/zur/sicherung/wissen       # Dokumente zurück, je Collection
$K hub collection fetch k-playbook                    # eine Collection mit Quelle holt neu
```

**Über einen Export (Task 039).** Mit `hub export` (altes Binary) und `hub restore` (neues
Binary) kommt der ganze Inhalt samt Versionsgeschichte über den Sprung — ohne `hub import` und
ohne neues Holen —, Ablauf wie unter „Umzug und Wiederherstellen über einen Export“. Wer die
Schemafassung des Hubs erhöht, ergänzt die Abbildung in `hub restore` für Exporte der
Vorfassung, samt Test mit einem Export der Vorfassung. Bis ein Binary eine solche Abbildung
kennt, nimmt `hub restore` nur Exporte seiner eigenen Schemafassung an, und es bleibt beim Weg
hier.

Der neue Hub hat eine neue `hub_id`; jeder Node verwirft beim nächsten Abgleich seine Replica
und gleicht von vorn ab. Den geholten Stand trägt der Export nicht — sonst gälte die leere
Collection als schon aktuell. **Rechte auf `k-playbook` weist der Import ab:** Gab es eine eigene
Collection dieses Namens (in k-playbook bis 2026-10-09 die Entwicklungs-Collection), vor dem
Import im Export umbenennen — unter `collections`, `node_collections` und den Rechten der
Accounts, etwa in `k-playbook-dev` — und ihre Dokumente unter dem neuen Namen einspielen.

**Ab Task 032 erst den Hub, dann die Nodes** (`kephalaion upgrade --auto` hält das ein: Es
überspringt einen Node, solange ein Hub älter ist, `hub_older`). Der Sprung auf Fassung 7 betrifft nur `hub.db`; die
Nodes bekommen nur das neue Binary, `node.db` bleibt. Die Reihenfolge zählt: Ein Hub vor Task 032
übergeht den Schlüssel `request_id` still und schriebe eine Wiederholung ein zweites Mal; ein Node
vor Task 032 lehnt einen Aufruf mit `request_id` dagegen laut ab (das go-sdk verbietet
unbekannte Argumente) und schreibt nichts. Die Tabelle `requests` steht nicht im Export: Nach dem
Neuanlegen kennt der Hub keinen Schlüssel mehr — ohne Folgen, sie gelten ohnehin nur 24 Stunden.

## Upgrade: was Kephalaion meldet

`kephalaion upgrade --check` fragt GitHub nach dem neuesten Release und meldet, ob es eine
neuere Version gibt, ob sich **dieses** Binary selbst ersetzen kann (Schreibrecht im
Verzeichnis, geprüft mit einer Probedatei wie beim Ersetzen) und den Weg:

| `method` | wann | Weg (`command`) |
|---|---|---|
| `self` | Schreibrecht | `kephalaion upgrade` |
| `explicit` | Schreibrecht, dev build | `kephalaion upgrade --version vX.Y.Z` |
| `admin` | kein Schreibrecht, die globale config gilt | `sudo kephalaion upgrade && sudo systemctl restart kephalaion` — oder über Ansible (Version anheben) |
| `manual` | kein Schreibrecht, sonst | — (wer im Verzeichnis schreiben darf) |

`kephalaion upgrade --check --json` gibt dasselbe als JSON aus, für k-playbook und Skripte:

```json
{
  "state": "ok",
  "checked_at": "2026-09-26T08:00:00Z",
  "version": "v0.1.1",
  "dev_build": false,
  "latest": "v0.2.0",
  "update_available": true,
  "self_upgrade": false,
  "method": "admin",
  "command": "sudo kephalaion upgrade && sudo systemctl restart kephalaion",
  "hint": "globale Installation — das Upgrade macht der Verwalter: über Ansible (Version anheben) oder sudo kephalaion upgrade && sudo systemctl restart kephalaion"
}
```

| Feld | Bedeutung |
|---|---|
| `state` | `ok` (GitHub hat geantwortet), `failed` (Frage gescheitert, Grund in `error`), `unchecked` (noch nicht gefragt; nur in `whoami` von `serve`) |
| `error` | Grund, wenn `state` nicht `ok` ist |
| `checked_at` | Zeitpunkt der Frage, RFC 3339, UTC |
| `version`, `dev_build` | installierte Version; `dev_build` für ein selbst gebautes Binary |
| `latest`, `update_available` | neuestes Release ohne Suffix und ob es neuer ist — nur bei `ok`; bei einem dev build ist `update_available` nie gesetzt |
| `self_upgrade` | ob dieses Binary sich selbst ersetzen kann |
| `method`, `command`, `hint` | der Weg (Tabelle oben), als Befehl und als Satz |

Exit-Code von `upgrade --check` (mit und ohne `--json`): 0, wenn GitHub geantwortet hat —
gleich, ob es eine neue Version gibt —; 1, wenn die Frage scheitert (kein Netz, Rate-Limit,
kein Release; mit `--json` steht der Grund auch im JSON); 2 bei falschem Aufruf. `upgrade`
ohne `--check`: 0 erledigt, 1 gescheitert (das Binary bleibt unverändert), 2 falscher Aufruf.
Ohne Schreibrecht bricht `upgrade` vor dem Download ab und nennt den Weg.

**Über MCP:** Das Werkzeug `whoami` des Nodes trägt dieselben Angaben im Feld `update`, aus
Sicht des `serve`-Prozesses — global also der Weg des Verwalters. `serve` fragt GitHub beim
Start und danach höchstens einmal am Tag, nach einem Fehler frühestens nach einer Stunde, und
merkt sich die Antwort; `whoami` fragt GitHub nie. Ohne Anmeldung erlaubt die GitHub-API 60
Anfragen je Stunde und Adresse, geteilt von allen Usern eines Rechners. Ersetzen kann das
Binary über MCP niemand.

**Global** kann ein User nicht upgraden. Der Verwalter hebt die Version in Ansible an (das
Playbook lädt das neue Binary und startet den Dienst neu) oder ruft
`sudo kephalaion upgrade && sudo systemctl restart kephalaion`.

**Vor dem Upgrade auf eine Fassung mit Admin-Ansicht (Task 029)** prüft, wer die Weboberfläche
hinter einem Proxy nach außen reicht, ob der Proxy auch `X-User-Roles` des Browsers entfernt.
Eine Vorlage aus der Zeit davor tut das nicht; Kephalaion meldet es nicht. Wie man anpasst und
prüft: „Hub für Nodes anderer Rechner“, Option Weboberfläche, „Upgrade von der alten
Vorlage“.

### `upgrade --auto`

`kephalaion upgrade --auto` prüft, ob ein Upgrade ansteht und ob es ohne Menschen gehen darf,
und führt es dann aus — prüfen und ausführen in einem Aufruf. Die erste zutreffende Stufe
entscheidet: GitHub fragen; dev build; nicht neuer; die globale config; ein Hub in der config;
Schreibrecht beim Binary; läuft der Node hier als Dienst pro User mit diesem Binary; sind alle
Hubs des Nodes mindestens so neu; die Sperre; Download und Prüfsumme; die Probe mit dem neuen
Binary; ersetzen; neu starten und prüfen. Bis einschließlich der Probe bleiben Binary, Dienst und
Datenbanken unverändert; liegen bleibt höchstens die Sperrdatei `.kephalaion-upgrade.lock` neben
dem Binary (keine temporäre Datei — sie bleibt, wie `<db>.lock` bei `serve`). `--auto` stuft nie
zurück und ersetzt nie einen dev build. Ist das Binary schon aktuell, der Dienst läuft aber noch
mit einem älteren Release, holt `--auto` den Neustart nach (unten, „Ausstehender Neustart“). Ohne
`--json` stehen dieselben Angaben in Zeilen da.

`kephalaion upgrade --auto --json`:

```json
{
  "outcome": "skipped",
  "reason": "hub_older",
  "from": "v0.4.0",
  "to": "v0.5.0",
  "warnings": [],
  "hint": "Hub vm hat v0.4.0, älter als das Ziel v0.5.0 — erst den Hub auf v0.5.0 oder neuer bringen, dann erneut kephalaion upgrade --auto",
  "check": { "state": "ok", "version": "v0.4.0", "latest": "v0.5.0", "…": "der Report wie bei upgrade --check --json" }
}
```

| Feld | Bedeutung |
|---|---|
| `outcome` | `upgraded` (ersetzt, wenn ein Dienst lief: neu gestartet und geprüft), `current` (nichts zu tun), `skipped` (nicht angefasst, Grund in `reason`), `failed` (gescheitert, Grund in `reason` und `error`) |
| `reason` | nur bei `skipped` und `failed`, Tabelle unten |
| `from`, `to` | installierte Version und Ziel — `to` auch bei `skipped`, sobald GitHub geantwortet hat; beim Nachholen eines Neustarts die Version des Nodes und die des Binarys |
| `restarted` | nur, wenn ein Dienst pro User lief; dann `true` |
| `rolled_back` | nur bei `failed`, `restart`: ob das alte Binary zurück ist und der Dienst mit ihm neu gestartet |
| `warnings` | Warnungen, die das Ergebnis nicht ändern: von der Erweiterung für VS Code, ein Signal nach dem Ersetzen, liegengebliebene oder entfernte Rückweg-Dateien, entfernte alte temporäre Dateien; sonst `[]` |
| `error` | bei `failed` der Fehler |
| `hint` | in einem Satz, was zu tun ist — zum Anzeigen, etwa in k-playbook |
| `check` | der Report wie bei `upgrade --check --json` (oben) |

**`restarted: true`** steht bei `upgraded` mit Neustart und immer bei `failed`, `restart` — der
Dienst lief und wurde neu gestartet, gleich ob der Rückweg danach gelang (`rolled_back: true`)
oder nicht (`rolled_back: false`). Lief kein Dienst pro User, fehlt das Feld.

| `outcome` | `reason` | wann | was zu tun ist |
|---|---|---|---|
| `skipped` | `dev_build` | ein selbst gebautes Binary | von Hand: `kephalaion upgrade --version vX.Y.Z` |
| `skipped` | `admin` | die globale config gilt — immer, auch als root, auch mit Schreibrecht | der Verwalter: Ansible (Version anheben) oder `sudo kephalaion upgrade && sudo systemctl restart kephalaion` |
| `skipped` | `hub` | die config pro User hat einen Abschnitt `hub:` — ein Hub wird nie automatisch aktualisiert | von Hand: `kephalaion upgrade`, danach die Nodes |
| `skipped` | `manual` | kein Schreibrecht im Verzeichnis des Binarys | wer dort schreiben darf, oder wie es installiert wurde |
| `skipped` | `not_here` | der Node läuft nicht als Dienst pro User mit diesem Binary: reiner Client (Datenbank und Verzeichnis fehlen, etwa im Devcontainer), ohne config antwortet trotzdem ein Node an der Standardadresse, die Unit pro User startet ein anderes Binary oder eine andere config, oder ein Node antwortet ohne Dienst | `hint` lesen: auf dem Rechner aktualisieren, auf dem der Node läuft; bei abweichender Unit `kephalaion service install`; bei `serve` von Hand `kephalaion upgrade` und `serve` selbst neu starten |
| `skipped` | `hub_older` | ein Hub des Nodes nennt ein älteres Release als das Ziel (`hint` nennt den Alias) | erst diesen Hub aktualisieren, dann erneut `--auto` |
| `skipped` | `hub_unknown` | ein Hub nennt kein Release (älter als Task 036), läuft als dev build oder antwortet nicht (auch: Node gesperrt, Token ungültig); oder die Hub-Einträge lassen sich nicht lesen | `hint` lesen. Nennt er einen Alias, den Hub aktualisieren bzw. erreichbar machen. Nennt er einen Fehler statt eines Alias (`node.db` fehlt, ihr Verzeichnis aber nicht; config nicht lesbar), liegt es am Node selbst: seine Einrichtung reparieren (`kephalaion status`) |
| `skipped` | `busy` | ein anderer `upgrade --auto` hält die Sperre | später erneut |
| `skipped` | `schema` | das neue Binary lehnt die Schemafassung einer Datenbank ab (Probe) | von Hand: „Neue Schemafassung“ oben; `hint` kommt aus dem neuen Binary |
| `skipped` | `release` | das neue Binary verlangt aus einem anderen Grund einen Schritt von Hand (Probe) | `hint` des neuen Binarys und die Release-Notizen |
| `failed` | `check` | GitHub nicht erreichbar, Rate-Limit, kein Release | später erneut |
| `failed` | `download` | Download oder Prüfsumme gescheitert | später erneut; das Binary ist unverändert |
| `failed` | `preflight` | das neue Binary kennt `--preflight` nicht, stürzt ab oder antwortet unlesbar | von Hand: `kephalaion upgrade`, danach `kephalaion status` |
| `failed` | `replace` | Ersetzen gescheitert | Rechte im Verzeichnis prüfen; das Binary ist unverändert |
| `failed` | `restart` | nach dem Neustart lief der Dienst nicht binnen 10 s mit der Zielversion an | mit `rolled_back: true` läuft wieder das alte Binary: Log ansehen (`journalctl --user -u kephalaion`), dann von Hand; mit `rolled_back: false` nennt `hint` den Weg von Hand |
| `failed` | `interrupted` | SIGTERM, SIGINT oder SIGHUP vor dem Ersetzen (unten, „Signale“); nichts verändert | später erneut |

`current` hat keinen Grund: Das Release ist nicht neuer, und es steht kein Neustart aus — oder
ein anderer Lauf hat das Binary ersetzt, während dieser auf die Sperre kam.

**Die Probe.** Bevor `--auto` ersetzt, ruft es das heruntergeladene und gegen `SHA256SUMS`
geprüfte Binary mit derselben config auf (`KEPHALAION_CONFIG`): `<neues Binary> upgrade
--preflight --json`. Das öffnet je Rolle der config die Datenbank wie beim Start (Rolle und
Schemafassung) und schließt sie sofort; geändert wird nichts, auch nicht neben einem laufenden
`serve`. Die Antwort ist `ok` oder `veto`:

```json
{
  "result": "veto",
  "reason": "schema",
  "hint": "Release v0.5.0 erwartet eine andere Schemafassung (node: Datenbank 5, erwartet 6); das Upgrade geht nur von Hand: docs/installation.md, „Neue Schemafassung“",
  "version": "v0.5.0",
  "config": "/home/anna/.config/kephalaion/config.yaml",
  "roles": { "node": { "state": "schema", "want": "6", "got": "5", "error": "…" } }
}
```

Je Rolle steht `state` `ok`, `schema` (mit `want` und `got`) oder `error`. Ein Veto `schema` wird
`skipped`, `schema`; jedes andere (dieses Binary kennt noch `database` und `config`, ein künftiges
darf eigene nennen) wird `skipped`, `release` — beide reichen `hint` durch. Exit 0, sobald die
Probe geantwortet hat. `--preflight` ist der Aufruf für `--auto`, kein Werkzeug für Menschen.

**Fristen:** jede Frage an einen Hub 5 s, die Probe 30 s, jeder Neustart des Dienstes 30 s (der
des Upgrades wie der des Rückwegs; `serve` braucht bis 20 s zum Beenden), die Prüfung nach dem
Neustart 10 s — strikt, jede Abfrage und jede Probe endet mit ihr —, die Erweiterung für VS Code
60 s.

**Signale.** `--auto` fängt SIGTERM, SIGINT und SIGHUP ab; die anderen Aufrufe von `upgrade`
behandeln sie wie bisher. Die Grenze liegt unmittelbar vor dem Ersetzen, beim Nachholen eines
Neustarts unmittelbar vor dem Neustart.

- **Davor** bricht der Lauf ab: Ein laufender Download und die Probe enden, die heruntergeladene
  Datei ist weg, die Sperre fällt. Ergebnis `failed`, `interrupted`, Exit 1 — in jeder Stufe,
  auch wenn die Probe selbst am Signal stirbt (Signal an die Prozessgruppe). Binary, Dienst und
  Datenbanken sind unverändert. Das dauert wenige Sekunden.
- **Danach** wird das Signal vermerkt, aber nicht befolgt: Ersetzen, Neustart, Prüfung und
  gegebenenfalls der Rückweg laufen mit ihren eigenen Fristen zu Ende; das Ergebnis ist
  `upgraded` oder `failed`, `restart` wie ohne Signal. Sofort steht eine Zeile auf stderr, auch
  mit `--json` (etwa `upgrade --auto: SIGTERM empfangen, Neustart läuft, endet spätestens in
  75 s`), und in `warnings` steht das Signal. Die Erweiterung für VS Code entfällt, mit einer
  Warnung und dem Befehl von Hand; kommt das Signal, während sie läuft, bricht sie ab. Ein zweites
  Signal ändert nichts; SIGKILL bleibt der harte Abbruch.
- `systemctl --user` bzw. `launchctl` und `vscode install` starten ab der Grenze in einer eigenen
  Prozessgruppe: Strg-C im Terminal oder ein Signal an die Gruppe trifft sie nicht. Die Probe
  davor bleibt in der Gruppe des Laufs und endet mit ihm.

**Höchstdauer** vom Signal bis zum Ende: mit laufendem Dienst **75 s** (zwei Neustarts zu 30 s,
die Prüfung zu 10 s, 5 s Spielraum), ohne laufenden Dienst **5 s** (nur Ersetzen und Aufräumen).
Ein Aufrufer, der `--auto` nach einer Frist mit SIGTERM beendet, wartet bis SIGKILL mindestens
75 s und wertet dann das JSON aus; „Ausgang unbekannt“ bleibt nur ohne JSON, also nach SIGKILL —
dann ist `kephalaion status` der Prüfschritt, und der nächste Lauf von `--auto` holt einen
ausstehenden Neustart nach.

**Ausstehender Neustart.** Endet ein Lauf nach dem Ersetzen und vor dem Neustart (SIGKILL), oder
hat jemand `kephalaion upgrade` von Hand ohne Neustart gerufen, liegt das neue Binary da und der
Dienst läuft mit dem alten. Ist das Binary aktuell, fragt `--auto` deshalb vor `current` den Node,
wenn ein Dienst pro User mit diesem Binary und dieser config läuft (eine Probe, 3 s). Meldet er ein
lesbares Release ohne Suffix, das älter ist als das Binary, holt der Lauf den Neustart nach: Ziel
ist die Version des Binarys, nicht das neueste Release; die Stufen bis zur Sperre laufen wie sonst
(die Hubs müssen mindestens die Version des Binarys tragen); Download und Ersetzen entfallen; die
Probe läuft mit dem installierten Binary; dann Neustart und Prüfung. Ergebnis `upgraded` mit `from`
gleich der Version des Nodes und `restarted: true`. Scheitert die Prüfung, ist es `failed`,
`restart`: Liegt eine Rückweg-Datei mit der Version des Nodes da, kommt die jüngste davon zurück
und der Dienst startet erneut (`rolled_back: true`); sonst `rolled_back: false`, und `hint` nennt
Log und Weg von Hand. Meldet der Node dieselbe oder eine neuere Version, `dev`, nichts oder eine
unlesbare, oder antwortet er nicht, bleibt es bei `current` — kein Neustart auf Verdacht. Hält der
Dienst an, nachdem der Node gefragt wurde und bevor der Lauf neu startet, ist es ebenfalls
`current`: Es gibt nichts nachzuholen, serve benutzt das Binary beim nächsten Start; Rückweg-Dateien
bleiben liegen und stehen in einer Warnung.

**Rückweg-Datei und Aufräumen.** Vor dem Ersetzen hält `--auto` das alte Binary als Rückweg fest:
`.kephalaion-upgrade-backup-<version>-<zeit>-<zufall>` neben dem Binary, mit der Version des alten
Binarys — ein harter Link, wo das Dateisystem keinen erlaubt, eine Kopie. Sie bleibt, bis ein Lauf
damit endet, dass der Node mit der Version des Binarys läuft (`upgraded`, oder `current`, weil der
Node die Version des Binarys meldet); dann entfernt er sie unter der Sperre. Ist die Sperre
belegt, oder endet der Lauf anders, bleibt sie, und eine Warnung nennt sie samt `kephalaion
status` und Log. Außerdem entfernt jeder Lauf nach der Sperre Reste abgebrochener Läufe: Dateien
nach `.kephalaion-upgrade-*` im Verzeichnis des Binarys, die keine Rückweg-Datei sind und älter als
eine Stunde — jüngere können einem gleichzeitigen `kephalaion upgrade` ohne `--auto` gehören. Die
Sperrdatei bleibt. Was entfernt wurde, steht in `warnings`.

Exit-Code von `upgrade --auto` (mit und ohne `--json`): 0 bei `upgraded`, `current` und
`skipped`; 1 bei `failed`, auch `interrupted`; 2 bei falschem Aufruf (`--auto` mit `--check` oder `--version`) — und
von jedem Binary, das `--auto` noch nicht kennt (vor Task 036). Ein Aufrufer wertet Exit 2 als
„Binary zu alt für `--auto`“ und fällt auf `upgrade --check --json` zurück.

## Ohne systemd

Auf Systemen ohne systemd (Alpine mit OpenRC, schlanke Container, WSL ohne `systemd=true`)
richtet Kephalaion keinen Dienst ein; `service install` bricht mit dem Hinweis ab. Ein eigener
Supervisor startet dann

```sh
kephalaion serve                                   # pro User
KEPHALAION_CONFIG=/etc/kephalaion/config.yaml kephalaion serve   # global, als Systembenutzer kephalaion
```

`serve` läuft im Vordergrund, schreibt sein Log nach stderr und endet mit SIGINT oder SIGTERM;
eigene Dateien für andere Supervisoren gibt es nicht. `kephalaion status` zeigt dann
`Dienst: ohne systemd` — kein Fehler.

## Für Automatisierung (Ansible, KI)

### Dokumente am Hub nur anlegen

`kephalaion hub doc put <collection> <name> --create [--file <pfad>]` liest den Inhalt
wie `put` aus der Standardeingabe oder aus der angegebenen Datei. Der Hub prüft und legt
in derselben Transaktion an. Ist der Name bereits durch ein lebendes Dokument belegt,
ändert der Aufruf weder Inhalt noch Revision; eine Löschmarke hindert die Anlage nicht.

| Exit-Code mit `--create` | Bedeutung |
|---|---|
| 0 | Dokument angelegt; Erfolgsmeldung wie bei `put` |
| 1 | Betriebsfehler |
| 2 | Aufruffehler |
| 3 | Unbekannte Collection |
| 4 | Name bereits belegt; die Meldung auf stderr nennt Collection und Namen |

Ohne `--create` bleibt `put` ein Upsert; eine unbekannte Collection ergibt dort Exit 1.

### JSON-Listen am Hub

Diese Befehle lesen als Admin am Hub direkt aus der Hub-Datenbank. Ohne `--json` geben
sie wie bisher Text aus. Im JSON-Modus steht bei Erfolg (Exit 0) genau ein JSON-Wert auf
stdout. Alle angegebenen Felder sind Pflicht, sofern nicht anders vermerkt. Leere Arrays
sind `[]`, nie `null`. Die JSON-Form wird nur additiv erweitert; Clients sollen unbekannte
Felder ignorieren.

- `kephalaion hub collection list --json` gibt ein Array von Objekten aus. `name` und
  `description` sind Strings, `public` ist ein Boolean und `source` ist ein String: die
  konfigurierte Repo-URL oder `""` ohne Quelle. Eine Collection mit Quelle ist auch für
  Admins nicht beschreibbar.
- `kephalaion hub account list [--user <user>] --json` gibt ein Array von Objekten aus.
  `name`, `user` und `description` sind Strings, `locked` ist ein Boolean. `collections`
  ist ein Array der expliziten Grants; jeder Grant hat `collection` (String), `rights`
  (String-Array wie in MCP `whoami`: `read`, gegebenenfalls `write`, `supersede`,
  `vendor/<name>` und `dir <pfad>/`) und `dirs` (String-Array der Verzeichnis-Scopes ohne
  abschließenden Schrägstrich). Öffentliche Collections ohne expliziten Grant werden nicht
  ergänzt. Bei gesperrten Accounts sind die Grants gespeichert, aber nicht wirksam.
  Tokens und Token-Hashes fehlen.
- `kephalaion hub doc list <collection> [verzeichnis] --json [--recursive] [--frontmatter]`
  gibt ein Objekt mit `collection` und `dir` (Strings) sowie `entries` (Array) aus. `dir`
  ist relativ zur Collection, ohne abschließenden Schrägstrich; die Wurzel ist `""`. Auch
  alle Werte von `name` sind relativ zur **Collection**, nicht zu `dir`.

**Lesbarkeit am Hub:** Die Ziel-Collection muss existieren. Mindestens ein ungesperrter
Account des Users muss sie lesen dürfen: Entweder ist `public` wahr oder dieser Account hat
für die Collection einen expliziten Grant mit `read`. Gibt es keinen oder nur gesperrte
Accounts, kann der User auch öffentliche Collections nicht lesen. Vendor- und
Verzeichnis-Scopes sind keine eigenständigen Leserechte. Die Lesbarkeit auf einem Node
setzt zusätzlich voraus, dass der Account sich dort am Hub anmelden kann und der Node die
Collection führt.

**Dokumentliste:** Ohne `--recursive` enthält `entries` die direkten Dokumente und jedes
direkte Unterverzeichnis einmal. Mit `--recursive` enthält es nur Dokumente, in allen Tiefen
unter `dir`. Ein Verzeichnisobjekt hat nur `kind: "directory"` und `name` (String ohne
abschließenden Schrägstrich). Ein Dokumentobjekt hat `kind: "document"`, `name` und `id`
(Strings), `revision` (Ganzzahl) und `updated` (Objekt mit `at`, einem RFC-3339-Zeitstempel,
und `by`, dem Namen des letzten Bearbeiters, beide Strings). Löschmarken und `SYSTEM:`-Zeilen
bleiben unsichtbar. Die Liste prüft die Existenz der Collection und liest die Dokumente
im selben Datenbankstand. Verzeichnisse sind virtuelle Präfixe; in einer vorhandenen
Collection liefert ein gültiges Präfix ohne Treffer `entries: []`, auch wenn dort nie ein
Dokument lag.

Mit `--frontmatter` trägt ein Markdown-Dokument (`.md`) optional `frontmatter` (JSON-Objekt
nach derselben Dokument-Konvention wie MCP `list`) oder `frontmatter_error` (String mit
kurzem Grund). Fehlerhaftes Frontmatter bricht die Liste nicht ab. Ohne Flag, ohne
Frontmatter, bei anderen Dateitypen oder bei Verzeichnissen fehlen beide Felder.
Ohne `--frontmatter` liest die JSON-Liste nur Metadaten. Mit dem Flag wird der
Inhaltsanfang nur für Markdown-Dokumente ausgewertet, die selbst in der Liste erscheinen.
`--recursive` und `--frontmatter` sind nur mit `--json` gültig.

**Fehler:** Für eine unbekannte Collection liefert `hub doc list` im JSON-Modus Exit 3 und
auf stdout genau ein Fehlerobjekt mit den Strings `code` (`"collection_not_found"`),
`collection` und `message`, kein Listenobjekt. Sonstige Fehler liefern kein JSON auf stdout,
sondern eine Diagnose auf stderr: Exit 1 bei Betriebsfehlern, Exit 2 bei Aufruffehlern.

### Feste Angaben

Feste Angaben, die sich nicht ohne Hinweis im Release ändern:

| Angabe | Wert |
|---|---|
| Binary eines Releases | `https://github.com/kephalaion/kephalaion/releases/download/<tag>/kephalaion-<os>-<arch>` |
| Prüfsummen | `https://github.com/kephalaion/kephalaion/releases/download/<tag>/SHA256SUMS` (Format von `sha256sum`) |
| neuestes Release | `https://github.com/kephalaion/kephalaion/releases/latest` (Weiterleitung auf `…/tag/<tag>`), API `https://api.github.com/repos/kephalaion/kephalaion/releases/latest` |
| `<tag>` | `vX.Y.Z`; mit Suffix (`-rc1`) eine Vorabversion, nie `latest` |
| `<os>` | `linux` (global nur `linux`), `darwin` |
| `<arch>` | `amd64` (aus `x86_64`), `arm64` (aus `aarch64`) — `ansible_architecture` bzw. `uname -m` |
| Binary | `/usr/local/bin/kephalaion`, `root:root`, `0755` |
| Systembenutzer | `kephalaion`, `--system`, eigene Gruppe, Home `/var/lib/kephalaion`, Shell `/usr/sbin/nologin` |
| config | `/etc/kephalaion/config.yaml`, `0644`; Verzeichnis `/etc/kephalaion/`, `kephalaion:kephalaion`, `0755` |
| Daten | `/var/lib/kephalaion/` (`node.db`, `hub.db`, `replicas/`, `backups/`), `kephalaion:kephalaion`, `0700` |
| Unit | `/etc/systemd/system/kephalaion.service`, Inhalt aus `kephalaion service unit --system`, `0644` |
| Sicherung des Hubs | `kephalaion hub backup --keep 14` als `kephalaion`, täglich über `kephalaion-backup.timer` und `kephalaion-backup.service` (oneshot) in `/etc/systemd/system/`, `0644`; Ziel `/var/lib/kephalaion/backups/hub-<UTC JJJJMMTTThhmmssZ>-r<revision>.db`, `0600`, Verzeichnis `0700` — siehe „Sicherung und Wiederherstellung“ |
| Ports | Node `127.0.0.1:7433` (MCP unter `/mcp`), Hub `127.0.0.1:7434` |
| Reverse-Proxy | Caddy, `/etc/caddy/Caddyfile`: nur `/kephalaion/hub/*` nach `localhost:7434`, mit `uri strip_prefix /kephalaion` und `header_up Host {upstream_hostport}`; Adresse für Nodes `https://<name>/kephalaion/hub`; wahlweise der Rest von `/kephalaion/*` (Weboberfläche unter `https://<name>/kephalaion/`) hinter `forward_auth` mit `copy_headers X-User X-User-Email X-User-Roles` in `route`, dazu für die ganze Site `request_header -X-User*` und `-X_User*` (entfernt jeden Header ab `X-User` des Browsers, auch `X-User-Roles`; die alte Vorlage mit vier einzelnen Zeilen vor dem Upgrade auf die Admin-Ansicht anpassen); nach außen 443 (und 80 nur für Let's Encrypt) — siehe „Hub für Nodes anderer Rechner“ |
| settings des Hubs | `public_url` (die Adresse für Nodes, `https://<name>/kephalaion/hub`) und `alias` (der Alias, unter dem Nodes den Hub eintragen): stehen im Einrichtungscode von `hub node add` und `hub node token`; gesetzt mit `config set hub …` |

Reihenfolge und Regeln:

1. Binary laden, gegen `SHA256SUMS` prüfen, ablegen. Ändert sich das Binary, danach den Dienst
   neu starten.
2. Systembenutzer, dann die Verzeichnisse mit ihren Rechten.
3. `init` als Systembenutzer, **nur wenn die Datenbank fehlt** (`creates:`); immer mit
   `--config /etc/kephalaion/config.yaml` und `--db sqlite:///var/lib/kephalaion/<rolle>.db`.
   `init` überschreibt nie und bricht ab, wenn es die Rolle schon gibt.
4. Unit aus `kephalaion service unit --system` ablegen, `daemon-reload`, einschalten und
   starten. Ändert sich die Unit, neu starten.
5. **Kein Token.** Hub-Einträge des Nodes und die Accounts richtet der Verwalter von Hand ein
   (oben); eingetauscht wird das Einrichtungstoken vom User selbst (`kephalaion node account
   setup`), die Tokens der User gehören den Usern bzw. k-playbook. Bei den KI-Assistenten trägt
   Ansible nichts ein; das macht `setup` bzw. jeder User selbst (`kephalaion node mcp add`,
   „Bei den Assistenten anmelden“). Ebenso der Einrichtungscode eines Nodes (`hub node add`)
   und `node setup` auf dem Rechner des Nodes.
6. **Am Hub die Angaben für den Einrichtungscode**, in den `settings` (nicht in der config):
   `kephalaion config set hub public_url https://<name>/kephalaion/hub` und `kephalaion config
   set hub alias <alias>`, als Systembenutzer mit `--config /etc/kephalaion/config.yaml`. Beide
   prüft `config set` (`public_url` nur `https`, `alias` nach der Namensregel); ein zweiter Lauf
   mit denselben Werten ändert nichts, `config show` zeigt sie.

7. **Sicherung des Hubs**, nur auf einem Rechner mit Hub: die beiden Units aus „Sicherung und
   Wiederherstellung“ ablegen, `daemon-reload`, den Timer einschalten und starten
   (`kephalaion-backup.timer`; der Dienst dazu wird nicht eingeschaltet, ihn startet der Timer).
   `hub backup` braucht ein Release, das es kennt — vorher scheitert der Lauf des Timers mit
   „Unbekanntes Kommando“, sonst geschieht nichts. Wiederhergestellt wird nie automatisch.

Alle Schritte sind wiederholbar: Ein zweiter Lauf ändert nichts, solange Version und Unit
gleich bleiben.

### Beispiel mit Ansible

```yaml
- name: Kephalaion global installieren
  hosts: kephalaion
  become: true
  vars:
    kephalaion_version: v0.2.0
    kephalaion_hub: false          # true, wenn dieser Rechner auch den Hub trägt
    kephalaion_manage_service: true   # false nur zum Testen ohne systemd
    kephalaion_arch: "{{ {'x86_64': 'amd64', 'aarch64': 'arm64'}[ansible_facts['architecture']] }}"
    kephalaion_base: "https://github.com/kephalaion/kephalaion/releases/download/{{ kephalaion_version }}"
  tasks:
    - name: Binary laden und gegen SHA256SUMS prüfen
      ansible.builtin.get_url:
        url: "{{ kephalaion_base }}/kephalaion-linux-{{ kephalaion_arch }}"
        checksum: "sha256:{{ kephalaion_base }}/SHA256SUMS"
        dest: /usr/local/bin/kephalaion
        owner: root
        group: root
        mode: "0755"
      notify: kephalaion neu starten

    - name: Systembenutzer
      ansible.builtin.user:
        name: kephalaion
        system: true
        home: /var/lib/kephalaion
        create_home: false
        shell: /usr/sbin/nologin

    - name: Verzeichnis der config
      ansible.builtin.file:
        path: /etc/kephalaion
        state: directory
        owner: kephalaion
        group: kephalaion
        mode: "0755"

    - name: Datenverzeichnis
      ansible.builtin.file:
        path: /var/lib/kephalaion
        state: directory
        owner: kephalaion
        group: kephalaion
        mode: "0700"

    - name: Node einrichten, wenn die Datenbank fehlt
      ansible.builtin.command:
        argv: [/usr/local/bin/kephalaion, node, init, --config, /etc/kephalaion/config.yaml,
               --db, "sqlite:///var/lib/kephalaion/node.db"]
        creates: /var/lib/kephalaion/node.db
      become_user: kephalaion

    - name: Hub einrichten, wenn gewünscht und die Datenbank fehlt
      ansible.builtin.command:
        argv: [/usr/local/bin/kephalaion, hub, init, --config, /etc/kephalaion/config.yaml,
               --db, "sqlite:///var/lib/kephalaion/hub.db"]
        creates: /var/lib/kephalaion/hub.db
      become_user: kephalaion
      when: kephalaion_hub | bool

    - name: System-Unit aus dem Binary erzeugen
      ansible.builtin.command:
        argv: [/usr/local/bin/kephalaion, service, unit, --system]
      register: kephalaion_unit
      changed_when: false

    - name: System-Unit ablegen
      ansible.builtin.copy:
        content: "{{ kephalaion_unit.stdout }}\n"
        dest: /etc/systemd/system/kephalaion.service
        owner: root
        group: root
        mode: "0644"
      notify: kephalaion neu starten

    - name: Dienst einschalten und starten
      ansible.builtin.systemd:
        name: kephalaion
        enabled: true
        state: started
        daemon_reload: true
      when: kephalaion_manage_service | bool

  handlers:
    - name: kephalaion neu starten
      ansible.builtin.systemd:
        name: kephalaion
        state: restarted
        daemon_reload: true
      when: kephalaion_manage_service | bool
```

`get_url` lädt nur, wenn sich die Prüfsumme ändert; mit einer URL als `checksum` sucht das
Modul die Zeile zum Namen des Assets in `SHA256SUMS` selbst heraus. `become_user` braucht auf
dem Rechner `sudo`. Ohne systemd — etwa in einem Test-Container — übergeht
`-e kephalaion_manage_service=false` die Aufgabe mit systemd und den Handler; `--skip-tags`
reichte dafür nicht, Ansible führt benachrichtigte Handler trotzdem aus. Ein Upgrade ist ein
Lauf mit neuer `kephalaion_version`: neues Binary, der Handler startet den Dienst neu.
