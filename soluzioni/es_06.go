package main

import (
	"errors"
	"fmt"
	"net/http"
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

	fmt.Println("Server avviato su http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
