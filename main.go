package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/diiasts1/assignment1/bank"
	"github.com/diiasts1/assignment1/company"
	"github.com/diiasts1/assignment1/library"
	"github.com/diiasts1/assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n===== Assignment 1 =====")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")
		text, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(text)

		switch choice {
		case "1":
			library.Menu(reader)
		case "2":
			shapes.ShowShapes()
		case "3":
			company.ShowCompany()
		case "4":
			bank.Menu(reader)
		case "0":
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Wrong option.")
		}
	}
}
