package models

import "gorm.io/gorm"

type Book struct {
	gorm.Model
	Title      string   `json:"title" gorm:"not null"`
	AuthorID   uint     `json:"author_id" gorm:"not null"`
	CategoryID uint     `json:"category_id" gorm:"not null"`
	Price      float64  `json:"price" gorm:"not null"`
	Author     Author   `json:"author,omitempty" gorm:"foreignKey:AuthorID"`
	Category   Category `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
}
