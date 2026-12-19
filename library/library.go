package library

import "fmt"

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{Books: make(map[string]Book)}
}

func (l *Library) AddBook(b Book) error {
	_, exists := l.Books[b.ID]
	if exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.Books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	b, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if b.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	b.IsBorrowed = true
	l.Books[id] = b
	return nil
}

func (l *Library) ReturnBook(id string) error {
	b, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !b.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	b.IsBorrowed = false
	l.Books[id] = b
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var result []Book
	for _, b := range l.Books {
		if !b.IsBorrowed {
			result = append(result, b)
		}
	}
	return result
}
