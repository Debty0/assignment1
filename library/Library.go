package library

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	if _, ok := l.books[b.ID]; ok {
		return errors.New("book already exists")
	}

	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exist := l.books[id]
	if !exist {
		return errors.New("book is not found")
	}
	if book.IsBorrowed {
		return errors.New("book is already taken")
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exist := l.books[id]
	if !exist {
		return errors.New("book is not found")
	}
	if !book.IsBorrowed {
		return errors.New("book is not borrowed")
	}

	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var books []Book
	for _, book := range l.books {
		if !book.IsBorrowed {
			books = append(books, book)
		}
	}
	return books
}

func RunMenu(lib *Library) {
	var UserChoice string
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\nLibrary")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		fmt.Print("> ")

		scanner.Scan()
		UserChoice = scanner.Text()
		choice := strings.TrimSpace(UserChoice)

		switch choice {
		case "1":
			fmt.Print("ID: ")
			scanner.Scan()
			UserChoice = scanner.Text()
			id := strings.TrimSpace(UserChoice)

			fmt.Print("Title: ")
			scanner.Scan()
			UserChoice = scanner.Text()
			title := strings.TrimSpace(UserChoice)

			fmt.Print("Author: ")
			scanner.Scan()
			UserChoice = scanner.Text()
			author := strings.TrimSpace(UserChoice)

			err := lib.AddBook(Book{ID: id, Title: title, Author: author})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}

		case "2":
			fmt.Print("ID: ")
			scanner.Scan()
			UserChoice = scanner.Text()
			id := strings.TrimSpace(UserChoice)

			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case "3":
			fmt.Print("ID: ")
			scanner.Scan()
			UserChoice = scanner.Text()
			id := strings.TrimSpace(UserChoice)

			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}

		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
				continue
			}
			for _, b := range books {
				fmt.Printf("[%s] %s by %s\n", b.ID, b.Title, b.Author)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option.")
		}
	}
}
