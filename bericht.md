# Golang Bericht

## Fokuspunkte

### Go Routinen

Mit dem Keyword `go` lässt sich ein Funktionsaufruf als Goroutine starten.
Der Go-Scheduler verteilt viele Goroutinen auf mehrere Betriebssystem-Threads, sodass nicht jede Goroutine einen eigenen Thread benötigt. 
Goroutinen sind ressourcenschonend. Ihr Stack beginnt mit wenigen Kilobytes und wächst oder schrumpft bei Bedarf. Zusammen mit der Verwaltung durch die Go-Laufzeitumgebung ermöglicht dies viele nebenläufige Aufgaben bei geringem Speicher- und Verwaltungsaufwand.

Im Beispiel unter `examples/concrreny/goroutines` startet **`go func() { ... }()`** für jede Bestellung eine eigene Goroutine, sodass die Bestellungen nebenläufig bearbeitet werden.

Die `sync.WaitGroup` stellt sicher, dass `main` auf alle Bestellungen wartet, bevor das Programm endet. `wg.Add(1)` erhöht vor jedem Start die Anzahl ausstehender Aufgaben. `defer` verschiebt einen Funktionsaufruf bis zum Verlassen der umgebenden Funktion: `defer wg.Done()` reduziert den Zähler somit beim Beenden der Goroutine, auch bei einem vorzeitigen `return`. `wg.Wait()` blockiert `main`, bis der Zähler null ist und damit alle Bestellungen abgeschlossen sind.

### Channels

Channels ermöglichen den typisierten Datenaustausch und, wie WaitGroups, die Synchronisation zwischen Goroutinen. Eine Goroutine sendet Werte über einen Channel, eine andere empfängt sie.

* **Ungepufferte Channels** `(make(chan int))` übertragen einen Wert erst, wenn Sender und Empfänger bereit sind.
* **Gepufferte Channels** `(make(chan int, 3))` speichern bis zu drei Werte zwischen. Das Senden blockiert erst bei einem vollem Puffer, das Empfangen bei einem leerem, noch offenem Channel.

Channels eignen sich dabei besonders gut, um Verarbeitungsstufen zu einer Pipeline zu verbinden. Jede Stufe startet eine Goroutine, liest Werte aus einem Eingabe-Channel und reicht ihre Ergebnisse über einen Ausgabe-Channel weiter.

Im Beispiel unter `examples/concurrency/channels` wird eine einfache Pipline gezeigt.
Die Funktion `func generate(nums ...int) <-chan int` erwartet Zahlen und sendet sie mit `out <- n` einzeln über einen Channel zu der Funktion `double`. Diese empfängt die Zahlen mit einer For Schleife, verdoppelt jeden Wert und sendet die Ergebnisse über einen zweiten Channel zu `main`.

Die Signatur `double(in <-chan int) <-chan int` schränkt dabei die Zugriffsrichtung ein. `<-chan int` erlaubt ausschliesslich das Empfangen, `chan<- int` ausschliesslich das Senden.

### Select

Mit `select` wartet eine Goroutine auf mehrere Channel-Operationen gleichzeitig und führt einen bereiten Fall aus. So lassen sich Ergebnisse, regelmässige Aktionen und Timeouts in einer einzigen Kontrollstruktur koordinieren.
Sind mehrere Fälle bereit, wird einer davon zufällig ausgewählt.

Im Beispiel unter `examples/goroutines/select.go`sendet die Goroutine mit 50 % Wahrscheinlichkeit eine Zahl über den Channel `ch`, der Ticker liefert alle 200 Millisekunden ein Signal für eine Wartemeldung und `time.After` signalisiert nach einer Sekunde den Timeout wenn keine Zahl geliefert wurde. `return` beendet die Funktion, `defer ticker.Stop()` stoppt dabei den Ticker.
Der Timeout muss vor der Schleife erstellt werden, damit seine Wartezeit nicht bei jedem Durchlauf neu beginnt.

### Structural & Nominal Typing

Beim **Nominal Typing** zählt der Typname bzw. die Deklaration (z. B. Java), beim **Structural Typing** die vorhandene Struktur wie Methoden oder Felder (z. B. TypeScript). Go kombiniert beide Ansätze je nach Konstrukt:

* **Benannte Typen (nominal):** In `nominal-typing.go` sind `Country` und `City` trotz identischer Felder nicht austauschbar. Eine explizite Konvertierung (`Country(zh)`) ist aber möglich, da der Aufbau übereinstimmt.
* **Interfaces (strukturell):** In `structural-typing.go` erfüllen `Dog`, `Robot` und `Parrot` das Interface `Speaker` implizit über `Speak()` – eine zusätzliche Methoden wie `Fly()` stören nicht.
* **Anonyme Structs (strikt strukturell):** In `anonymous-struct.go` passen `Country` und `City` zu `printName`, während `CityWithCanton` wegen eines zusätzlichen Feldes scheitert.

**Vorteil**: Nominales Typing verhindert versehentliches Vertauschen (z. B. `City` statt `Country`) bereits zur Compile-Zeit. `Country(zh)` macht Umwandlungen explizit sichtbar.

**Probleme**: Ein Typ erfüllt ein Interface schon, wenn Methodenname und Signatur passen, auch wenn die Semantik abweicht (z. B. wenn `Speak()` in einem anderen Kontext etwas anderes bedeuten würde). Interfaces prüfen ausschliesslich Methoden (keine Struct-Felder), und anonyme Struct-Parameter verlangen exakte Übereinstimmung statt zusätzlicher Felder wie in TypeScript.

### Slices & Maps

Ein `slice` ist eine dynamisch erweiterbare Datenstruktur, die auf einem Array basiert und vom Konzept her beispielsweise einer `ArrayList` in Java ähnelt. Eine Besonderheit ist jedoch, dass sich mehrere Slices denselben Speicher teilen können und die Kapazität mit `cap(s)` abgefragt werden kann.

`Maps` ähnelt in Java vom Konzept den `HashMap`. Jeder Schlüssel ist eindeutig, jedoch kann die Reihenfolge nicht garantiert werden. Go variiert diese Reihenfolge sogar absichtlich, damit sich Programme nicht auf eine bestimmte Reihenfolge verlassen.

### Go Interfaces

Im Beispiel unter `examples/interfaces/interface.go` definiert Shape ein Interface mit der Methode `Area() float64`. Circle und Triangle erfüllen dieses Interface automatisch, weil beide diese Methode bereitstellen. Der Slice `[]Shape` kann deshalb beide Formen aufnehmen.

Die Funktion `show` verwendet `any`, einen Alias für das leere Interface `interface{}`. Es kann Werte beliebiger Typen entgegennehmen, im Beispiel sowohl Formen als auch ihre berechnete Flächen.

## Technisches Team-Fazit

Go ist eine einfache und übersichtliche Programmiersprache. Besonders stark ist die Nebenläufigkeit. Mit Goroutinen und Channels lassen sich viele Aufgaben mit wenig Code nebenläufig bearbeiten und koordinieren. Die statische Typisierung erkennt viele Fehler bereits beim Kompilieren, während implizite Interfaces flexible Schnittstellen ermöglichen.

Der kleine Sprachumfang erleichtert den Einstieg, schränkt aber auch die Ausdrucksmöglichkeiten ein. Beispielsweise gibt es keine echten Enums, und die explizite Fehlerbehandlung mit `if err != nil` führt häufig zu repetitivem Code. Ausserdem verhindert die einfache Verwendung von Goroutinen nicht automatisch Data Races oder Deadlocks. Go bietet dazu jedoch einen integrierten Race Detector.

Analog zu den Figurenvergleichen aus Seven Languages in Seven Weeks ist Go für uns Gru: Die Goroutinen sind seine Minions, die viele Aufgaben gleichzeitig erledigen, aber klare Koordination brauchen. Insgesamt eignet sich Go besonders für Backend- und Netzwerkdienste, bei denen Nebenläufigkeit und gut verständlicher Code wichtig sind. Dass auch Docker Engine, Kubernetes und Caddy in Go geschrieben sind, zeigt den praktischen Einsatz in diesem Bereich.

## Fazit Bruno

Mir gefällt dass Go eine einfache und schnelle Programmiersprache ist. Überzeugt hat mich Go vor allem bei der Nebenläufigkeit, so einfach habe ich das bisher bei keiner anderen Sprache gesehen.
Gewöhnungsbedürftig finde ich allerdings, dass Go teilweise vielleicht zu minimalistisch ist. Zum Beispiel gibt es bei der Sichtbarkeit nur zwei Stufen, die über die Gross- und Kleinschreibung gesteuert werden, und es gibt keine echten Enums. Ausserdem muss man Fehler immer explizit prüfen `(if err != nil)`, statt sie zum Beispiel mit try/catch zu behandeln. Das führt aus meiner Sicht zu viel repetitivem Code.

## Fazit Samuel

Ich hatte Spass, diese Programmiersprache kennenzulernen. Die Konzepte sind gut verständlich, vor allem die Nebenläufigkeit finde ich sehr cool und einfach gelöst.
Der Funktionsumfang ist eher schmal. Für die Use Cases von Go finde ich das aber positiv, weil die Sprache dadurch übersichtlich bleibt. Es gibt auch intelligente Features wie die Race Detection. Der Compiler ist sehr streng: Variablen oder Imports, die man deklariert, aber nicht nutzt, sind keine Warnung, sondern ein Error, und das Programm kompiliert gar nicht erst. Das hilft natürlich, weil der Code dadurch sauber bleibt. Beim Ausprobieren oder Debuggen kann es aber auch nervig sein, wenn man kurz etwas auskommentiert und dann plötzlich nichts mehr läuft.
Alles in allem hat mich Go gecatcht, und ich werde die Sprache sicher weiterverfolgen.