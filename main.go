package main

import (
	"bookstore/database"
	"bookstore/handlers"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	database.Connect()

	r := gin.Default()

	// Books — 5 endpoints
	r.GET("/books", handlers.GetBooks)
	r.POST("/books", handlers.CreateBook)
	r.GET("/books/:id", handlers.GetBookByID)
	r.PUT("/books/:id", handlers.UpdateBook)
	r.DELETE("/books/:id", handlers.DeleteBook)

	// Authors — 3 endpoints
	r.GET("/authors", handlers.GetAuthors)
	r.POST("/authors", handlers.CreateAuthor)
	r.GET("/authors/:id", handlers.GetAuthorByID)

	// Categories — 2 endpoints
	r.GET("/categories", handlers.GetCategories)
	r.POST("/categories", handlers.CreateCategory)

	log.Println("Server running on :8080")
	r.Run(":8080")
}
