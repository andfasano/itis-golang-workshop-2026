# Mini sistema ordini in Go

Laboratorio pratico per prendere confidenza con Go costruendo, passo dopo passo, un piccolo sistema di gestione ordini per un bar.

Il programma partirà da una semplice gestione di prodotti e ordini da terminale, per arrivare a un piccolo server HTTP che riceve ordini e li invia a worker concorrenti.

## Obiettivo

Alla fine del laboratorio avremo un programma Go che:

- gestisce un menu di prodotti
- crea ordini validi
- rifiuta prodotti non presenti nel menu
- aggiorna lo stato degli ordini
- usa goroutine e channel per simulare una cucina
- espone un piccolo server HTTP
- permette di consultare lo stato degli ordini ricevuti

---
## Prerequisiti

Verificate di avere Go installato:

```bash
go version
```

Se il comando stampa una versione di Go, siete pronti.

## Setup iniziale

1. Create una cartella
```
mkdir go-bar
cd go-bar
```
2. Inizializzate il modulo Go
```
go mod init go-bar
```
3. Create il file principale
```
touch main.go
```
4. Verificate che tutto funzioni

Scrivete:
```
package main

import "fmt"

func main() {
	fmt.Println("Mini sistema ordini")
}
```
E lanciate:
```
go run .
```
Output atteso:
```
Mini sistema ordini
```
---

# Come lavorare

Per ogni esercizio:

1. leggete l’obiettivo
2. implementate il codice richiesto
3. lanciate il programma con:

```bash
go run .
```

4. controllate il checkpoint
5. passate all’esercizio successivo

Non cercate subito la soluzione completa: fate prima funzionare una versione semplice.