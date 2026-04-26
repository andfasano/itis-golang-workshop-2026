# Esercizio 6 — Mini server web

## Obiettivo

Trasformare il programma in un piccolo server HTTP.

### Concetti usati
- net/http
- handler
- query string
- channel
- goroutine
- mutex

## Specifiche

Il server deve esporre questo endpoint:
```
/ordina
```
Esempio:
```
http://localhost:8080/ordina?cliente=Mario&prodotto=panino
```
Quando arriva una richiesta:

1. leggete `cliente` dalla query string
2. leggete `prodotto` dalla query string
3. controllate che entrambi siano presenti
4. create un nuovo ordine
5. inviate l’ordine al channel della cucina
6. rispondete al client con un messaggio di conferma

### Codice di partenza consigliato

Puoi usare la seguente traccia, e provare a completare
le sezioni `TODO`:

```
package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	StatoRicevuto     = "ricevuto"
	StatoPreparazione = "in preparazione"
	StatoPronto       = "pronto"
)

type Ordine struct {
	ID       int
	Cliente  string
	Prodotto string
	Prezzo   float64
	Stato    string
}

func (o *Ordine) IniziaPreparazione() {
	o.Stato = StatoPreparazione
}

func (o *Ordine) Completa() {
	o.Stato = StatoPronto
}

func creaMenu() map[string]float64 {
	return map[string]float64{
		"panino": 4.50,
		"pizza":  6.00,
		"caffe":  1.20,
		"bibita": 2.00,
	}
}

func nuovoOrdine(id int, cliente string, prodotto string, menu map[string]float64) (Ordine, error) {
	prezzo, trovato := menu[prodotto]

	if !trovato {
		return Ordine{}, errors.New("prodotto non disponibile")
	}

	return Ordine{
		ID:       id,
		Cliente:  cliente,
		Prodotto: prodotto,
		Prezzo:   prezzo,
		Stato:    StatoRicevuto,
	}, nil
}

func worker(id int, ordini <-chan Ordine) {
	for ordine := range ordini {
		fmt.Println("Worker", id, "prepara ordine", ordine.ID, "-", ordine.Prodotto)

		ordine.IniziaPreparazione()
		time.Sleep(2 * time.Second)
		ordine.Completa()

		fmt.Println("Worker", id, "ha completato ordine", ordine.ID, "-", ordine.Stato)
	}
}

func main() {
	menu := creaMenu()

	ordini := make(chan Ordine, 10)

	go worker(1, ordini)
	go worker(2, ordini)

	var mu sync.Mutex
	contatore := 0

	http.HandleFunc("/ordina", func(w http.ResponseWriter, r *http.Request) {
		// TODO 1:
		// leggere cliente e prodotto dalla query string

		// TODO 2:
		// se cliente o prodotto sono vuoti, rispondere con errore 400

		// TODO 3:
		// incrementare il contatore in modo sicuro usando il mutex

		// TODO 4:
		// creare un nuovo ordine usando nuovoOrdine

		// TODO 5:
		// se il prodotto non esiste, rispondere con errore 400

		// TODO 6:
		// inviare l'ordine al channel ordini

		// TODO 7:
		// rispondere al client con un messaggio di conferma
	})

	fmt.Println("Server avviato su http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
```
## Suggerimenti

Leggere un parametro dalla query string:

```go
cliente := r.URL.Query().Get("cliente")
```

Restituire un errore HTTP:

```go
http.Error(w, "Parametri mancanti", http.StatusBadRequest)
return
```

Scrivere una risposta:

```go
fmt.Fprintf(w, "Ordine ricevuto: %d\n", ordine.ID)
```

Proteggere il contatore:

```go
mu.Lock()
contatore++
id := contatore
mu.Unlock()
```

## Come provarlo

Avviare il server:
```
go run .
```
Da un altro terminale:
```
curl "http://localhost:8080/ordina?cliente=Mario&prodotto=panino"
```
Output del client:
```
Ordine ricevuto: 1
```
Nel terminale del server:
```
Worker 1 prepara ordine 1 - panino
Worker 1 ha completato ordine 1 - pronto
```
Provare più richieste:
```
curl "http://localhost:8080/ordina?cliente=Mario&prodotto=panino"
curl "http://localhost:8080/ordina?cliente=Luca&prodotto=pizza"
curl "http://localhost:8080/ordina?cliente=Giulia&prodotto=caffe"
curl "http://localhost:8080/ordina?cliente=Anna&prodotto=bibita"
```
Provare prodotto non valido:
```
curl "http://localhost:8080/ordina?cliente=Mario&prodotto=gelato"
```
Output atteso:
```
prodotto non disponibile
```
Provare richiesta incompleta:
```
curl "http://localhost:8080/ordina?cliente=Mario"
```
Output atteso:
```
Parametri mancanti: cliente e prodotto
```
## Checkpoint

Avete completato l’esercizio se:

- il server parte su `localhost:8080`;
- `/ordina` accetta ordini validi;
- prodotti non presenti vengono rifiutati;
- richieste incomplete vengono rifiutate;
- gli ordini vengono inviati ai worker.

---
## Aiuto se siete bloccati
```
http.HandleFunc("/ordina", func(w http.ResponseWriter, r *http.Request) {
	cliente := r.URL.Query().Get("cliente")
	prodotto := r.URL.Query().Get("prodotto")

	if cliente == "" || prodotto == "" {
		http.Error(w, "Parametri mancanti: cliente e prodotto", http.StatusBadRequest)
		return
	}

	mu.Lock()
	contatore++
	id := contatore
	mu.Unlock()

	ordine, err := nuovoOrdine(id, cliente, prodotto, menu)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ordini <- ordine

	fmt.Fprintf(w, "Ordine ricevuto: %d\n", ordine.ID)
})
```

