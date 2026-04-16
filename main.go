package main

import (
	"GoUsina/config"
	_ "GoUsina/docs"
	"GoUsina/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// @title           GoUsina API
// @version         1.0
// @description     API de monitoramento de usina solar
// @host            localhost:8080
// @BasePath        /
func main() {
	config.ConnectDB()

	r := gin.Default()
	r.Use(cors.Default())
	routes.SetupRoutes(r)

	r.Run(":8080")
}
