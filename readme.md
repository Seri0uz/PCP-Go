# Golang

## Instalation
> :warning: **Warning:** Installation wurde nur auf macOS von uns getestet
### Windows
Für **Windows Benutzer** ist es am einfachsten wenn man es auf der [offiziellen Downloadseite](https://go.dev/dl/) herunterlädt, doppelklick auf die `.msi` Datei und den Setup-Wizard durchgeht.

### macOS und Linux
Es ist hier auch möglich via der offziellen Downloadseite **Go** zu installieren, wir jedoch haben es via Package manager installiert.

Auf dem Mac mit Homebrew kann man `brew install go` auf dem Terminal ausführen, um es aktuell zu halten folgenden Befehl ausführen `brew update go`.

```
brew install go
```

Linux Benutzer können folgenden Befehl auf ihrem Terminal ausführen `sudo apt install golang-go` auf *Debian* und *Ubuntu*. Fedora mit dem Befehl `sudo dnf install golang`.

```
sudo apt install golang-go
```

### Funktionscheck
Danach im Terminal folgenden Befehl ausführen um zu checken ob die Installation erfolgreich war.
```
go version
```
