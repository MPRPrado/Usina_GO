package main

import (
	"GoUsina/config"
	_ "GoUsina/docs"
	"GoUsina/models"
	"GoUsina/routes"
	"log"
	"os"
	"strings"
	"time"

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
	if err := config.DB.AutoMigrate(&models.RelatorioMensal{}); err != nil {
		log.Fatal("erro ao migrar tabela relatorio_mensais: ", err)
	}

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins(),
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		ExposeHeaders:    []string{"Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	routes.SetupRoutes(r)

	r.Run(":8080")
}

func allowedOrigins() []string {
	originsEnv := os.Getenv("CORS_ALLOW_ORIGINS")
	if originsEnv == "" {
		return []string{"http://localhost:5173"}
	}

	rawOrigins := strings.Split(originsEnv, ",")
	origins := make([]string, 0, len(rawOrigins))
	for _, origin := range rawOrigins {
		trimmed := strings.TrimSpace(origin)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	if len(origins) == 0 {
		return []string{"http://localhost:5173"}
	}

	return origins
}
