package models

import "fmt"

type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

type BookModel struct {
	books []Book
}

func NewBookModel() *BookModel {
	return &BookModel{
		books: []Book{
			{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
			{ID: 2, Title: "Clean Code", Author: "Robert Martin", Year: 2008},
			{ID: 3, Title: "Design Patterns", Author: "Gang of Four", Year: 1994},
		},
	}
}

func (m *BookModel) GetAllBooks() []Book {
	return m.books
}

func (m *BookModel) GetBookByID(id int) *Book {
	for _, book := range m.books {
		if book.ID == id {
			return &book
		}
	}
	return nil
}

func (m *BookModel) AddBook(title, author string, year int) error {
	fmt.Println("[MODEL] Validating book data...")
	
	// validation
	if title == "" || author == "" {
		return fmt.Errorf("title and author cannot be empty")
	}
	if year < 1000 || year > 2025 {
		return fmt.Errorf("invalid year")
	}

	newID := len(m.books) + 1
	
	fmt.Printf("📦 [MODEL] Adding book with ID %d to database...\n", newID)
	
	m.books = append(m.books, Book{
		ID:     newID,
		Title:  title,
		Author: author,
		Year:   year,
	})
	
	fmt.Println("📦 [MODEL] Book successfully added!")
	return nil
}

func (m *BookModel) GetBookCount() int {
	return len(m.books)
}