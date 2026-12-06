package database

import "gorm.io/gorm"

type User struct {
	gorm.Model
	UserName string `gorm:"size:255"`
	Password string `gorm:"size:255"`
	Email    string `gorm:"size:255"`
	Posts    []Post `gorm:"foreignKey:UserID"`
}

type Post struct {
	gorm.Model
	Title    string    `gorm:"size:255"`
	Content  string    `gorm:"size:255"`
	UserID   uint      `gorm:"not null"`
	Comments []Comment `gorm:"foreignKey:PostID"`
}

type Comment struct {
	gorm.Model
	Content string `gorm:"size:255"`
	PostID  uint   `gorm:"not null"`
	UserID  uint   `gorm:"not null"`
}
