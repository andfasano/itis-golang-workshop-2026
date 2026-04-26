# Bonus 1 — Endpoint /menu

## Obiettivo

Aggiungere un endpoint che mostra il menu disponibile.

## Specifiche

Aggiungere il seguente endpoint:
```
/menu
```
Esempio:
```
curl "http://localhost:8080/menu"
```
Output atteso:
```
panino: 4.50
pizza: 6.00
caffe: 1.20
bibita: 2.00
Suggerimento
```
Dentro `main`, prima di `ListenAndServe`:
```
http.HandleFunc("/menu", func(w http.ResponseWriter, r *http.Request) {
	for prodotto, prezzo := range menu {
		fmt.Fprintf(w, "%s: %.2f\n", prodotto, prezzo)
	}
})
```
---
# Bonus 2 — Avviare più worker con un ciclo

## Obiettivo

Evitare questo:
```
go worker(1, ordini)
go worker(2, ordini)
```
e sostituirlo con un ciclo.

## Specifiche

Usare una variabile:
```
numeroWorker := 3
```
e poi:
```
for i := 1; i <= numeroWorker; i++ {
	go worker(i, ordini)
}
```
---
# Bonus 3 — Tempo diverso per prodotto

## Obiettivo

Simulare prodotti più o meno lenti da preparare.

## Specifiche

Nella funzione worker, cambiare il tempo di preparazione in base al prodotto.

Esempio:
```
func tempoPreparazione(prodotto string) time.Duration {
	if prodotto == "caffe" {
		return 1 * time.Second
	}

	if prodotto == "pizza" {
		return 4 * time.Second
	}

	return 2 * time.Second
}
```
Poi nel worker:
```
time.Sleep(tempoPreparazione(ordine.Prodotto))
```
---
# Bonus 4 — Endpoint /ordina solo con metodo POST

Questo è un bonus un po’ più avanzato.

## Obiettivo

Rifiutare richieste che non siano POST.

## Specifiche

All’inizio dell’handler:
```
if r.Method != http.MethodPost {
	http.Error(w, "Metodo non consentito", http.StatusMethodNotAllowed)
	return
}
```
Poi testare con:
```
curl -X POST "http://localhost:8080/ordina?cliente=Mario&prodotto=panino"
```
---
# Bonus finale — Stato degli ordini

## Obiettivo

Finora il server riceve gli ordini e li manda ai worker, ma il client non può sapere cosa sta succedendo dopo.
Aggiungere un endpoint:
```
/stato
```
che mostra tutti gli ordini ricevuti e il loro stato attuale.

## Nuove specifiche

Il programma deve:

1. salvare tutti gli ordini ricevuti
2. aggiornare lo stato degli ordini mentre i worker li preparano
3. permettere al client di vedere gli ordini con /stato
4. proteggere l’accesso agli ordini con un `sync.Mutex`

### Esempio

Lanciate alcune richieste:
```
curl "http://localhost:8080/ordina?cliente=Mario&prodotto=panino"
curl "http://localhost:8080/ordina?cliente=Luca&prodotto=pizza"
curl "http://localhost:8080/ordina?cliente=Giulia&prodotto=caffe"
```
Poi:
```
curl "http://localhost:8080/stato"
```
Output possibile:
```
Ordine 1 - Mario - panino - pronto
Ordine 2 - Luca - pizza - in preparazione
Ordine 3 - Giulia - caffe - ricevuto
```
L’output può cambiare a seconda del momento in cui chiamate `/stato`.

### Suggerimento

Per implementare `/stato` conviene fare un piccolo salto: invece di mandare copie di `Ordine` ai worker, \
salviamo gli ordini in memoria e mandiamo ai worker un puntatore all’ordine. 
Così lo stato aggiornato dal worker è visibile anche dall’endpoint HTTP.

Quindi il channel deve diventare:
```
codaOrdini := make(chan *Ordine, 10)
```
La lista degli ordini creati può essere:
```
ordiniCreati := []*Ordine{}
```
La funzione `nuovoOrdine` può diventare:
```
func nuovoOrdine(id int, cliente string, prodotto string, menu map[string]float64) (*Ordine, error)
```

Quindi:
* mantieni una lista condivisa di ordini
* proteggi la lista con un `sync.Mutex` 
* manda ai worker `*Ordine`, non `Ordine`
* l’endpoint `/stato` legge la lista e stampa lo stato corrente