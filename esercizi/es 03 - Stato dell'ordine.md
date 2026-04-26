# Esercizio 3 — Stato dell’ordine

## Obiettivo

Aggiungere uno stato all’ordine e modificarlo con un metodo.

### Concetti usati
- metodi
- pointer receiver
- const

## Specifiche

Modificate la struct `Ordine` aggiungendo un campo `Stato`.
```
type Ordine struct {
	ID       int
	Cliente  string
	Prodotto string
	Prezzo   float64
	Stato    string
}
```
Create tre costanti:
```
const (
	StatoRicevuto     = "ricevuto"
	StatoPreparazione = "in preparazione"
	StatoPronto       = "pronto"
)
```
Quando viene creato un nuovo ordine, lo stato iniziale deve essere:
```
StatoRicevuto
```
Create poi due metodi:
```
func (o *Ordine) IniziaPreparazione()
func (o *Ordine) Completa()
```
Il primo deve impostare lo stato a `StatoPreparazione`.
Il secondo deve impostare lo stato a `StatoPronto`.

### Suggerimento

Il metodo deve usare un pointer receiver perché deve modificare l’ordine originale:
```
func (o *Ordine) Completa() {
	o.Stato = StatoPronto
}
```
### Esempio di uso
```
ordine, err := nuovoOrdine(1, "Mario", "panino", menu)

if err != nil {
	fmt.Println("Errore:", err)
	return
}

fmt.Println(ordine)

ordine.IniziaPreparazione()
fmt.Println(ordine)

ordine.Completa()
fmt.Println(ordine)
```

### Output atteso
```
{1 Mario panino 4.5 ricevuto}
{1 Mario panino 4.5 in preparazione}
{1 Mario panino 4.5 pronto}
```

## Checkpoint

Avete completato l’esercizio se:

- l’ordine ha un campo `Stato`
- il nuovo ordine parte da `ricevuto`
- i metodi modificano davvero lo stato
- avete usato pointer receiver