package router

import (
	"fmt"
	auth "homework_blog/Auth"
	database "homework_blog/DataBase"
	errorinfo "homework_blog/Error"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm/clause"
)

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

func RegisterRoutes(r *gin.Engine) {

	//r.Use(auth.AuthMiddleware())
	ruser := r.Group("/user")
	ruser.POST("/register", Register)
	ruser.POST("/login", Login)
	ruser.POST("/logout", Logout)

	rapi := ruser.Group("/api")
	rapi.Use(auth.AuthMiddleware())
	rapi.POST("/addpost", AddPost)
	rapi.POST("/getallposts", GetAllPosts)
	rapi.POST("/updatepost", UpdatePost)
	rapi.POST("/deletepost", DeletePost)
	rapi.POST("/addcomment", AddComment)
	rapi.POST("/getallcommentsofpost", GetAllCommentsOfPost)

}

func Register(c *gin.Context) {
	// 处理注册逻辑

	var user database.User
	if err := c.ShouldBindJSON(&user); err != nil {

		errorinfo.ResponseErrorInfo(c, http.StatusBadRequest, err.Error())
		return
	}
	fmt.Println("注册用户信息:", user)
	password, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	user.Password = string(password)
	fmt.Println("密码:", user.Password)
	if err := database.CreateUser(&user); err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusInternalServerError, "Failed to create user")
		return
	}
	// fmt.Println("成功:")
	c.JSON(http.StatusOK, gin.H{"message": "user register success"})

}

func Login(c *gin.Context) {
	// 处理登录逻辑
	var user database.User
	if err := c.ShouldBindJSON(&user); err != nil {

		errorinfo.ResponseErrorInfo(c, http.StatusBadRequest, err.Error())
		return

	}

	var dbUser database.User
	if err := database.GetDB().Where("user_name = ?", user.UserName).First(&dbUser).Error; err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusUnauthorized, "username not find in database")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(user.Password)); err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusUnauthorized, "Invalid username or password")
		return
	}
	tokenstr, err := auth.GenerateToken(dbUser.ID, dbUser.UserName)
	if err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusInternalServerError, "Failed to generate token")
		return
	}
	c.SetCookie("token", tokenstr, 3600, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"message": "Login successful"})
}

func Logout(c *gin.Context) {
	c.SetCookie("token", "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "Logout successful"})
}

func AddPost(c *gin.Context) {
	// 处理添加文章逻辑
	var post database.Post
	if err := c.ShouldBindJSON(&post); err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusBadRequest, err.Error())
		return
	}

	post.UserID = c.MustGet("user_id").(uint)

	if err := database.CreatePost(&post); err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusInternalServerError, "Failed to create post")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Post added successfully"})
}

func GetAllPosts(c *gin.Context) {
	var posts []database.Post
	if err := database.GetDB().Preload("Comments").Find(&posts).Error; err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusInternalServerError, "Failed to retrieve posts")
		return
	}
	c.JSON(http.StatusOK, posts)
}

func UpdatePost(c *gin.Context) {
	var post database.Post
	if err := c.ShouldBindJSON(&post); err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusBadRequest, err.Error())
		return
	}

	var dbPost database.Post
	if err := database.GetDB().Where("id = ?", post.ID).First(&dbPost).Error; err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusNotFound, "Post not found")
		return
	}

	if c.MustGet("user_id").(uint) != dbPost.UserID {
		errorinfo.ResponseErrorInfo(c, http.StatusForbidden, "You are not authorized to update this post")
		return
	}

	if err := database.GetDB().Model(&database.Post{}).Where("id = ?", post.ID).Updates(post).Error; err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusInternalServerError, "Failed to update post")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Post updated successfully"})
}

func DeletePost(c *gin.Context) {
	var post database.Post
	if err := c.ShouldBindJSON(&post); err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusBadRequest, err.Error())
		return
	}

	var dbPost database.Post
	if err := database.GetDB().Where("id = ?", post.ID).First(&dbPost).Error; err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusNotFound, "Post not found")
		return
	}

	if c.MustGet("user_id").(uint) != dbPost.UserID {
		errorinfo.ResponseErrorInfo(c, http.StatusForbidden, "You are not authorized to delete this post")
		return
	}

	if err := database.GetDB().Unscoped().Select(clause.Associations).Delete(&database.Post{}, post.ID).Error; err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusInternalServerError, "Failed to delete post")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Post deleted successfully"})
}

func AddComment(c *gin.Context) {
	// 处理添加评论逻辑
	var comment database.Comment
	if err := c.ShouldBindJSON(&comment); err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusBadRequest, err.Error())
		return
	}

	comment.UserID = c.MustGet("user_id").(uint)

	if err := database.CreateComment(&comment); err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusInternalServerError, "Failed to create comment")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Comment added successfully"})
}

func GetAllCommentsOfPost(c *gin.Context) {
	var request struct {
		PostID uint `json:"post_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusBadRequest, err.Error())
		return
	}

	var comments []database.Comment
	if err := database.GetDB().Where("post_id = ?", request.PostID).Find(&comments).Error; err != nil {
		errorinfo.ResponseErrorInfo(c, http.StatusInternalServerError, "Failed to retrieve comments")
		return
	}
	c.JSON(http.StatusOK, comments)
}
