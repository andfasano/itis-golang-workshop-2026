# Esercizio 2 — Creare un ordine

## Obiettivo

Rappresentare un ordine usando una struct.

### Concetti usati
- type
- struct
- funzioni
- error

## Specifiche

Create una struct chiamata `Ordine`.

Deve contenere:
```
type Ordine struct {
	ID       int
	Cliente  string
	Prodotto string
	Prezzo   float64
}
```
Create poi una funzione:
```
func nuovoOrdine(id int, cliente string, prodotto string, menu map[string]float64) (Ordine, error)
```
La funzione deve:
1. ricevere id, cliente, prodotto e menu
2. controllare se il prodotto esiste nel menu
3. se il prodotto non esiste, restituire un errore
4. se il prodotto esiste, creare e restituire un Ordine.

### Suggerimento

Per controllare se una chiave esiste in una map:
```
prezzo, trovato := menu[prodotto]

if !trovato {
	// prodotto non trovato
}
```
Per creare un errore potete usare:
```
import "errors"

errors.New("prodotto non disponibile")
```

### Esempio di uso nel main
```
func main() {
	menu := creaMenu()

	ordine, err := nuovoOrdine(1, "Mario", "panino", menu)

	if err != nil {
		fmt.Println("Errore:", err)
		return
	}

	fmt.Println("Ordine creato:", ordine)
}
```

### Output atteso
```
Ordine creato: {1 Mario panino 4.5}
```
Se invece provate con:
```
nuovoOrdine(1, "Mario", "gelato", menu)
```
dovreste ottenere qualcosa come:
```
Errore: prodotto non disponibile
```

## Checkpoint

Avete completato l’esercizio se:

- avete creato una struct Ordine
- avete creato la funzione `nuovoOrdine`
- il programma accetta prodotti presenti nel menu
- il programma rifiuta prodotti non presenti
- gestite l’errore con `if err != nil`