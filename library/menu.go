package library

import (
	"bufio"
	"fmt"
	"strings"
)

func readLine(reader *bufio.Reader) string {
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func Menu(reader *bufio.Reader) {
	lib := NewLibrary()

	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		fmt.Print("> ")
		choice := readLine(reader)

		if choice == "1" {
			var b Book
			fmt.Print("ID: ")
			b.ID = readLine(reader)
			fmt.Print("Title: ")
			b.Title = readLine(reader)
			fmt.Print("Author: ")
			b.Author = readLine(reader)

			err := lib.AddBook(b)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		} else if choice == "2" {
			fmt.Print("ID: ")
			err := lib.BorrowBook(readLine(reader))
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		} else if choice == "3" {
			fmt.Print("ID: ")
			err := lib.ReturnBook(readLine(reader))
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		} else if choice == "4" {
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, b := range books {
				fmt.Println(b.ID, "-", b.Title, "by", b.Author)
			}
		} else if choice == "0" {
			return
		} else {
			fmt.Println("Wrong option.")
		}
	}
}
