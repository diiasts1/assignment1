package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func readLine(reader *bufio.Reader) string {
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func readAmount(reader *bufio.Reader) (float64, error) {
	fmt.Print("Amount: ")
	return strconv.ParseFloat(readLine(reader), 64)
}

func Menu(reader *bufio.Reader) {
	acc := &BankAccount{AccountNumber: "KZ001", HolderName: "Dias"}

	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. History  0. Back")
		fmt.Print("> ")
		choice := readLine(reader)

		if choice == "1" {
			amount, err := readAmount(reader)
			if err != nil {
				fmt.Println("Error: enter a number")
				continue
			}
			err = acc.Deposit(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Done.")
			}
		} else if choice == "2" {
			amount, err := readAmount(reader)
			if err != nil {
				fmt.Println("Error: enter a number")
				continue
			}
			err = acc.Withdraw(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Done.")
			}
		} else if choice == "3" {
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		} else if choice == "4" {
			if len(acc.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, t := range acc.Transactions {
				fmt.Println(i+1, t)
			}
		} else if choice == "0" {
			return
		} else {
			fmt.Println("Wrong option.")
		}
	}
}
