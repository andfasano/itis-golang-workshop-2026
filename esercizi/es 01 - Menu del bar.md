# Esercizio 1 — Menu del bar

## Obiettivo

Creare un menu di prodotti con i relativi prezzi.

### Concetti usati
- map
- for range
- funzioni
- tipi base

## Specifiche

Nel file main.go:

1. create una funzione `creaMenu`
2. la funzione deve restituire una `map[string]float64`
3. stampate il menu nel main

La funzione deve avere questa firma:

`func creaMenu() map[string]float64`

Il menu deve contenere almeno questi prodotti:
```
panino  -> 4.50
pizza   -> 6.00
caffe   -> 1.20
bibita  -> 2.00
```

### Suggerimento

Una map può essere creata così:
```
menu := map[string]float64{
	"panino": 4.50,
}
```

Per scorrere una map:
```
for prodotto, prezzo := range menu {
	fmt.Println(prodotto, prezzo)
}
```

### Output atteso

L’ordine di stampa può cambiare, perché le map in Go non garantiscono l’ordine.

Esempio:
```
Menu:
panino 4.5
pizza 6
caffe 1.2
bibita 2
```

## Checkpoint

Avete completato l’esercizio se:

- il programma compila
- il menu viene stampato
- avete usato una `map[string]float64`
- avete usato almeno un `for range`