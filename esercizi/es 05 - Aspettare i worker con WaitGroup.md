# Esercizio 5 — Aspettare i worker con WaitGroup

## Obiettivo

Eliminare lo `Sleep` finale e aspettare correttamente il completamento degli ordini.

### Concetti usati
- sync.WaitGroup
- sincronizzazione tra goroutine

## Specifiche

Modificate il programma precedente usando un `sync.WaitGroup`.

La funzione worker deve diventare:
```
func worker(id int, ordini <-chan Ordine, wg *sync.WaitGroup)
```
Ogni volta che un ordine viene completato, il worker deve chiamare:
```
wg.Done()
```
Nel main, prima di inviare ogni ordine, chiamate:
```
wg.Add(1)
```
Alla fine, dopo `close(ordini)`, chiamate:
```
wg.Wait()
```

### Suggerimento

Struttura del main:
```
var wg sync.WaitGroup

ordini := make(chan Ordine)

go worker(1, ordini, &wg)
go worker(2, ordini, &wg)

for _, ordine := range listaOrdini {
	wg.Add(1)
	ordini <- ordine
}

close(ordini)

wg.Wait()

fmt.Println("Tutti gli ordini sono stati completati")
```

## Checkpoint

Avete completato l’esercizio se:

- non usate più `time.Sleep` nel main
- il programma aspetta davvero la fine degli ordini
- alla fine stampa:
```
Tutti gli ordini sono stati completati
```