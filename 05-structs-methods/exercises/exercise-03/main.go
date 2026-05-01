package main

import "fmt"

type Wallet struct {
	Balance float64
}

func (w *Wallet) Deposit(amount float64) {
	// TODO: incrementa el saldo.
}

func main() {
	wallet := Wallet{}
	wallet.Deposit(120)
	fmt.Println(wallet.Balance)
}
