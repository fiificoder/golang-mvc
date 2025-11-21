package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/fiificoder/mvc-book-app/models"
	"github.com/fiificoder/mvc-book-app/views"
)

type BookController struct {
	model *models.BookModel
	view  *views.BookView
}

func NewBookController(model *models.BookModel, view *views.BookView) *BookController {
	return &BookController{
		model: model,
		view:  view,
	}
}

func (c *BookController) HandleListBooks(w http.ResponseWriter, r *http.Request) {
	fmt.Println("\n🎮 [CONTROLLER] Received request to list books")
	fmt.Println("🎮 [CONTROLLER] Asking Model for book data...")
	
	books := c.model.GetAllBooks()
	count := c.model.GetBookCount()
	
	fmt.Printf("🎮 [CONTROLLER] Model returned %d books\n", count)
	
	c.view.RenderBookList(w, books, count)
	
	fmt.Println("[CONTROLLER]  View rendered successfully!")
}

func (c *BookController) HandleAddBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	title := r.FormValue("title")
	author := r.FormValue("author")
	yearStr := r.FormValue("year")
	year, err := strconv.Atoi(yearStr)
	if err != nil {
		fmt.Println("🎮 [CONTROLLER] Invalid year format received")
		c.view.RenderError(w, "Invalid year format")
		return
	}

	fmt.Printf("\n🎮 [CONTROLLER] Received request to add book:\n")
	fmt.Printf("   Title: '%s'\n", title)
	fmt.Printf("   Author: '%s'\n", author)
	fmt.Printf("   Year: %d\n", year)
	fmt.Println("[CONTROLLER] Forwarding to Model...")
	
	err = c.model.AddBook(title, author, year)
	if err != nil {
		fmt.Printf("🎮 [CONTROLLER] Model returned error: %v\n", err)
		c.view.RenderError(w, err.Error())
		return
	}

	fmt.Println("🎮 [CONTROLLER] ✓ Model confirmed book added!")
	fmt.Println("🎮 [CONTROLLER] Rendering success view...")
	
	c.view.RenderSuccess(w)
}