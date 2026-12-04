# Istruzioni per gli agenti

Progetto: soluzioni giornaliere in Go, una cartella per giorno (`1\`, `2\`, `3\`, ...).

## Regole generali

- Rispondi in italiano, in modo conciso.
- Usa percorsi Windows e PowerShell.
- Dopo ogni prompt che modifica file, crea un commit e fai push sul branch di lavoro. Se non ci sono modifiche, non creare commit. Non committare né fare push direttamente su `main`. Porta il lavoro su `main` solo se l'utente lo richiede esplicitamente. In tal caso, fai lo squash dei commit del branch in un unico commit, esegui il push su `main`, poi elimina il branch di lavoro locale e remoto.
- Modifica solo ciò che serve: niente refactoring o file non richiesti.

## Struttura di ogni giorno

```text
N\
  N.go        # SolveA, SolveB, main (copiato da template.go.txt)
  N.txt       # input del problema
  test.txt    # input di esempio
  N_test.go   # test
  go.mod      # module giornoN
```

- `template.go.txt` è il template (estensione `.txt` per evitare errori "main redeclared" nell'editor). Non rinominarlo in `.go`.
- Il `main` ricava il file di input dal nome della cartella corrente (`N.txt`); con qualsiasi argomento (`go run . test`) legge `test.txt`.
- Per creare un nuovo giorno esegui `.\new-day.ps1 N`, dalla cartella principale, usando il numero del giorno indicato dall'utente; se non è indicato, chiedi quale numero usare. Dettagli in [README.md](README.md).

## Test

- Dalla cartella del giorno: `go test -v`.
- Usa solo esempi e risultati attesi forniti dal problema; non inventare risultati. Se mancano, usa `t.Skip` con un segnaposto e chiedilo all'utente.
- Il giorno 2 è il riferimento per lo stile dei test (tabelle di casi, `t.Errorf` con input e atteso).

## Aggiornare questo file

- Quando l'utente dà una nuova regola o preferenza duratura, proponi qui la modifica e applicala solo se l'utente la approva esplicitamente.
- Al termine del lavoro sul giorno corrente, aggiorna il `README.md` nella cartella principale: segna le stelle ottenute nella riga già predisposta per quel giorno nella sezione dell'anno corrente e aggiorna il totale annuale.
- Alla fine del lavoro sul giorno corrente, verifica se questo file necessita aggiornamenti (es. sezioni obsolete o non più valide) e segnala le modifiche proposte all'utente; sarà l'utente a decidere se applicarle.
