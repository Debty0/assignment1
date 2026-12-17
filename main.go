package main

import (
	"assignment1/bank"
	"assignment1/company"
	"assignment1/library"
	"assignment1/shapes"
	"fmt"
)

func main() {
	lib := library.NewLibrary()
	var choice string
	comp := company.NewCompany()

	acc := &bank.BankAccount{
		AccountNumber: "KZ001",
		HolderName:    "Akram",
		Balance:       1000,
	}

	for {
		fmt.Println("\nMenu")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")
		fmt.Scan(&choice)

		switch choice {
		case "1":
			library.RunMenu(lib)
		case "2":
			shapes.RunDemo()
		case "3":
			company.RunMenu(comp)
		case "4":
			bank.RunMenu(acc)
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}
