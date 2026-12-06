package main

import (
	config "homework_blog/Config"
	database "homework_blog/DataBase"
	"homework_blog/router"
	"strconv"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置文件
	config.InitConfig()
	database.InitDatabase()

	r := gin.Default()
	router.RegisterRoutes(r)

	r.Run(":" + strconv.Itoa(config.GetConfig("server.port").(int)))
}
