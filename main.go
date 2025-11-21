package main

import (
	"fmt"
	"net/http"

	"github.com/fiificoder/mvc-book-app/controllers"
	"github.com/fiificoder/mvc-book-app/models"
	"github.com/fiificoder/mvc-book-app/views"
)

func main() {
	fmt.Println("Initializing MVC Components...")
	model := models.NewBookModel()
	fmt.Println("   ✓ Model ready! (Handles data & business logic)")
	
	view := views.NewBookView()
	fmt.Println("   ✓ View ready! (Handles HTML rendering)")
	
	fmt.Println("Injecting Model into Controller")
	fmt.Println("Injecting View into Controller")
	controller := controllers.NewBookController(model, view)
	

	// Set up HTTP routes
	http.HandleFunc("/", controller.HandleListBooks)
	http.HandleFunc("/add", controller.HandleAddBook)
	

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Error starting server: %v\n", err)
	}
}