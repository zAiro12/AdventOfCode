# Preparare un nuovo giorno

Per ogni giorno usa una cartella separata con il codice, gli input e i test.
Serve Go installato (`go version` per controllare).

## 1. Crea la cartella e i file

Dalla cartella principale esegui lo script [new-day.ps1](new-day.ps1):

```powershell
.\new-day.ps1      # giorno corrente del mese
.\new-day.ps1 4    # giorno specifico
```

Lo script crea cartella, `N.go` (dal template), `N.txt`, `test.txt`, `N_test.go`
e `go.mod`. I file già esistenti non vengono sovrascritti.

Per il giorno 4 la struttura sarà:

```text
4\
  4.go
  4.txt
  4_test.go
  test.txt
  go.mod
```

## 2. Prepara la soluzione

- Il template ricava automaticamente il nome dell'input dalla cartella
  corrente: nella cartella `4` legge `4.txt`.
- Incolla l'input del problema in `4.txt` e un eventuale input di esempio in
  `test.txt`.
- Implementa `SolveA` e `SolveB` secondo il testo del problema.

## 3. Scrivi ed esegui i test

Nel file `4_test.go`, aggiungi test usando gli esempi e i risultati attesi
forniti dal problema. Per esempio, sostituisci i segnaposto qui sotto e rimuovi
`t.Skip` quando il caso è pronto:

```go
package main

import "testing"

func TestSolveA(t *testing.T) {
	t.Skip("sostituire input e risultato atteso")
	input := "input di esempio"
	want := 0
	if got := SolveA(input); got != want {
		t.Errorf("SolveA(%q) = %d, want %d", input, got, want)
	}
}
```

Aggiungi analogamente un test per `SolveB` quando conosci il risultato atteso
della parte B. Dalla cartella del giorno esegui:

```powershell
go test -v
```

Un test saltato (`SKIP`) non verifica la soluzione. I test possono fallire finché
la relativa funzione non è implementata.

## 4. Esegui il programma

Sempre dalla cartella del giorno:

```powershell
go run .       # nella cartella 4 legge 4.txt
go run . test  # legge test.txt
```

Il template legge `test.txt` quando è presente **qualsiasi** argomento: non
usa l'argomento come nome del file. Esegui il programma dalla cartella del
giorno: il nome dell'input dipende dalla cartella corrente. Per tornare alla
cartella principale usa `Set-Location ..`. La modifica al template si applica
ai nuovi giorni; i file già creati non vengono aggiornati automaticamente.

**Nota sul giorno 3:** i casi attualmente in `3_test.go` sono esempi ipotetici,
non risultati verificati del problema. Sostituiscili con quelli effettivi prima
di usarli per validare la soluzione.
