package bank

import (
	"errors"
	"fmt"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []string
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	a.Balance = a.Balance + amount
	record := fmt.Sprintf("Deposit: +%.2f", amount)
	a.transactions = append(a.transactions, record)
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	if amount > a.Balance {
		return errors.New("not enough balance")
	}
	a.Balance = a.Balance - amount
	record := fmt.Sprintf("Withdraw: -%.2f", amount)
	a.transactions = append(a.transactions, record)
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) ShowHistory() {
	if len(a.transactions) == 0 {
		fmt.Println("No transactions yet.")
		return
	}
	for i, t := range a.transactions {
		fmt.Printf("%d. %s\n", i+1, t)
	}
}

func RunMenu(acc *BankAccount) {
	var choice string

	for {
		fmt.Println("\nBank Account")
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		fmt.Print("> ")
		fmt.Scan(&choice)

		switch choice {
		case "1":
			var amount float64
			fmt.Print("Amount: ")
			fmt.Scan(&amount)

			err := acc.Deposit(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Done.")
			}

		case "2":
			var amount float64
			fmt.Print("Amount: ")
			fmt.Scan(&amount)

			err := acc.Withdraw(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Done.")
			}

		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())

		case "4":
			acc.ShowHistory()

		case "0":
			return

		default:
			fmt.Println("Invalid option.")
		}
	}
}
