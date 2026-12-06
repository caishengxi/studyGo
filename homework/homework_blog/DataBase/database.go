package database

import (
	"fmt"
	config "homework_blog/Config"
	errinfo "homework_blog/Error"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDatabase() {

	path := config.GetConfig("database.path").(string)
	fmt.Println("数据库路径:", path)

	var err error
	DB, err = gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		errinfo.CommonError("failed to connect database", err)
	}

	InitTables(DB)
}

func InitTables(db *gorm.DB) {

	err := db.AutoMigrate(&User{}, &Post{}, &Comment{})
	if err != nil {

		errinfo.CommonError("failed to migrate database", err)
	}
}

func GetDB() *gorm.DB {
	return DB
}

// CreateUser creates a new user in the database
func CreateUser(user *User) error {
	result := DB.Create(user)
	return result.Error
}

func CreatePost(post *Post) error {
	result := DB.Create(post)
	return result.Error
}

func CreateComment(comment *Comment) error {
	result := DB.Create(comment)
	return result.Error
}
