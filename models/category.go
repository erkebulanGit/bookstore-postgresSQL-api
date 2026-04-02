package models

import "gorm.io/gorm"

type Category struct {
	gorm.Model
	Name  string `json:"name" gorm:"not null;unique"`
	Books []Book `json:"books,omitempty" gorm:"foreignKey:CategoryID"`
}
