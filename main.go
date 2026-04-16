package main

import (
	"bookstore/database"
	"bookstore/handlers"
	"bookstore/middleware"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	database.Connect()

	r := gin.Default()

	r.POST("/auth/register", handlers.Register)
	r.POST("/auth/login", handlers.Login)

	r.GET("/authors", handlers.GetAuthors)
	r.POST("/authors", handlers.CreateAuthor)
	r.GET("/authors/:id", handlers.GetAuthorByID)

	r.GET("/categories", handlers.GetCategories)
	r.POST("/categories", handlers.CreateCategory)

	auth := r.Group("/books")
	auth.Use(middleware.AuthRequired())
	{
		auth.GET("/favorites", handlers.GetFavorites)
		auth.PUT("/:id/favorites", handlers.AddToFavorites)
		auth.DELETE("/:id/favorites", handlers.RemoveFromFavorites)
	}

	r.GET("/books", handlers.GetBooks)
	r.POST("/books", handlers.CreateBook)
	r.GET("/books/:id", handlers.GetBookByID)
	r.PUT("/books/:id", handlers.UpdateBook)
	r.DELETE("/books/:id", handlers.DeleteBook)

	log.Println("Server running on :8082")
	r.Run(":8082")
}
