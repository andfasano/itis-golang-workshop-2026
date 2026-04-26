# Esercizio 4 — Simulare la cucina

## Obiettivo

Creare una cucina che prepara ordini usando worker concorrenti.

### Concetti usati
- goroutine
- channel
- range su channel
- time.Sleep

## Specifiche

Create una funzione:
```
func worker(id int, ordini <-chan Ordine)
```
La funzione deve:

1. ricevere ordini da un channel
2. stampare quale worker sta preparando l’ordine
3. impostare lo stato dell’ordine a `in preparazione`
4. aspettare 2 secondi
5. impostare lo stato dell’ordine a `pronto`
6. stampare che l’ordine è stato completato

Nel `main`:

1. create un channel di ordini
2. avviate 2 worker
3. create almeno 3 ordini
4. inviate gli ordini sul channel
5. chiudete il channel

### Esempio di struttura
```
func worker(id int, ordini <-chan Ordine) {
	for ordine := range ordini {
		fmt.Println("Worker", id, "prepara ordine", ordine.ID)

		ordine.IniziaPreparazione()
		fmt.Println("Stato:", ordine.Stato)

		time.Sleep(2 * time.Second)

		ordine.Completa()
		fmt.Println("Worker", id, "ha completato ordine", ordine.ID)
	}
}
```
Nel main:
```
ordini := make(chan Ordine)

go worker(1, ordini)
go worker(2, ordini)
```
Poi create alcuni ordini e inviateli sul channel:
```
ordine1, _ := nuovoOrdine(1, "Mario", "panino", menu)
ordine2, _ := nuovoOrdine(2, "Luca", "pizza", menu)
ordine3, _ := nuovoOrdine(3, "Giulia", "caffe", menu)

ordini <- ordine1
ordini <- ordine2
ordini <- ordine3
```
Chiudete il channel:
```
close(ordini)
```
Per ora, alla fine del main, aggiungete:
```
time.Sleep(5 * time.Second)
```

## Nota

Il channel riceve copie degli ordini.

Quindi questa parte:

```go
ordine.Completa()
```

modifica la copia locale ricevuta dal worker.

Per questo esercizio va bene: vogliamo solo simulare la preparazione e stampare il risultato.

### Output atteso

L’ordine delle stampe può cambiare, perché i worker lavorano in concorrenza.

Esempio:
```
Worker 1 prepara ordine 1
Stato: in preparazione
Worker 2 prepara ordine 2
Stato: in preparazione
Worker 1 ha completato ordine 1
Worker 1 prepara ordine 3
Stato: in preparazione
Worker 2 ha completato ordine 2
Worker 1 ha completato ordine 3
```

## Checkpoint

Avete completato l’esercizio se:

- avete creato un channel di ordini
- avete avviato almeno 2 worker con go
- gli ordini vengono distribuiti tra i worker
- il programma non termina subito
- avete usato range sul channel