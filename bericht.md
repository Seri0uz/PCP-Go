# Golang Bericht

## Einführung in Go

## Fokuspunkte

### Go Routinen & Channels

Mit dem Keyword `go` lässt sich ein Funktionsaufruf als Goroutine starten.
Der Go-Scheduler verteilt viele Goroutinen auf mehrere Betriebssystem-Threads, sodass nicht jede Goroutine einen eigenen Thread benötigt. Blockiert eine Goroutine an einem Channel, kann der Thread andere Goroutinen ausführen.
Goroutinen sind ressourcenschonend. Ihr Stack beginnt mit wenigen Kilobytes und wächst oder schrumpft bei Bedarf. Zusammen mit der Verwaltung durch die Go-Laufzeitumgebung ermöglicht dies viele nebenläufige Aufgaben bei geringem Speicher- und Verwaltungsaufwand.

#### Channels

Channels ermöglichen den typisierten Datenaustausch und die Synchronisation zwischen Goroutinen.

##### Pipeline Pattern

Channels eignen sich dabei besonders gut, um Verarbeitungsstufen zu einer Pipeline zu verbinden. Jede Stufe startet eine Goroutine, liest Werte aus einem Eingabe-Channel und reicht ihre Ergebnisse über einen Ausgabe-Channel weiter.

Im Beispiel unter `examples/goroutines/pipeline.go` wird eine einfache Pipline gezeigt.
Die Funktion `func generate(nums ...int) <-chan int` erwartet Zahlen und sendet sie mit `out <- n` einzeln über einen Channel zu der Funktion `double`. Diese empfängt die Zahlen mit einer For Schleife, verdoppelt jeden Wert und sendet die Ergebnisse über einen zweiten Channel zu `main`.

Die Signatur `double(in <-chan int) <-chan int` schränkt dabei die Zugriffsrichtung ein. `<-chan int` erlaubt ausschliesslich das Empfangen, `chan<- int` ausschliesslich das Senden.

#### Select

Mit `select` wartet eine Goroutine auf mehrere Channel-Operationen gleichzeitig.

Im Beispiel unter `examples/goroutines/select.go`sendet die Goroutine mit 50 % Wahrscheinlichkeit eine Zahl über den Channel `ch`, der Ticker liefert alle 200 Millisekunden ein Signal für eine Wartemeldung und `time.After` signalisiert nach einer Sekunde den Timeout wenn keine Zahl geliefert wurde. `return` beendet die Funktion, `defer ticker.Stop()` stoppt dabei den Ticker.
So lassen sich Ergebnisse, regelmässige Aktionen und Zeitlimits koordinieren.

### Structural & Nominal Typing

### Maps & Slices

### Go Interfaces

Im Beispiel unter `examples/interfaces/interface.go` definiert Shape ein Interface mit der Methode `Area() float64`. Circle und Triangle erfüllen dieses Interface automatisch, weil beide diese Methode bereitstellen. Der Slice `[]Shape` kann deshalb beide Formen aufnehmen.

Die Funktion `show` verwendet `any`, einen Alias für das leere Interface `interface{}`. Es kann Werte beliebiger Typen entgegennehmen, im Beispiel sowohl Formen als auch ihre berechnete Flächen.

## Technisches Team-Fazit

## Fazit Bruno

## Fazit Samuel
