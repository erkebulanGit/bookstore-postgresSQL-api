package handlers

import (
	"bookstore/database"
	"bookstore/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetFavorites(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 5
	}
	offset := (page - 1) * limit

	var favorites []models.FavoriteBook
	var total int64

	database.DB.Model(&models.FavoriteBook{}).
		Where("user_id = ?", userID).
		Count(&total)

	result := database.DB.
		Where("user_id = ?", userID).
		Preload("Book.Author").
		Preload("Book.Category").
		Limit(limit).
		Offset(offset).
		Find(&favorites)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	books := make([]models.Book, 0, len(favorites))
	for _, fav := range favorites {
		books = append(books, fav.Book)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  books,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func AddToFavorites(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	bookID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	var book models.Book
	if err := database.DB.First(&book, bookID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}
	var existing models.FavoriteBook
	if err := database.DB.
		Where("user_id = ? AND book_id = ?", userID, bookID).
		First(&existing).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Book already in favorites"})
		return
	}

	favorite := models.FavoriteBook{
		UserID: userID,
		BookID: uint(bookID),
	}

	if err := database.DB.Create(&favorite).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add to favorites"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Book added to favorites"})
}

func RemoveFromFavorites(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	bookID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	var favorite models.FavoriteBook
	if err := database.DB.
		Where("user_id = ? AND book_id = ?", userID, bookID).
		First(&favorite).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found in favorites"})
		return
	}

	if err := database.DB.Delete(&favorite).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove from favorites"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Book removed from favorites"})
}
