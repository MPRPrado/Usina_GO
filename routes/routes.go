package routes

import (
	"GoUsina/handlers"
	"GoUsina/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRoutes(r *gin.Engine) {
	r.POST("/login", handlers.Login)
	r.GET("/stats", handlers.Stats)

	auth := r.Group("/", middleware.AuthJWT())

	inversores := auth.Group("/inversores")
	{
		inversores.GET("", handlers.ListarInversores)
		inversores.GET("/:id", handlers.BuscarInversor)
		inversores.POST("", handlers.CriarInversor)
		inversores.PUT("/:id", handlers.AtualizarInversor)
		inversores.DELETE("/:id", handlers.DeletarInversor)
	}

	medidas := auth.Group("/medidas")
	{
		medidas.GET("", handlers.ListarMedidas)
		medidas.GET("/:id", handlers.BuscarMedida)
		medidas.GET("/inversor/:inversor_id", handlers.ListarMedidasPorInversor)
		medidas.POST("", handlers.CriarMedida)
		medidas.PUT("/:id", handlers.AtualizarMedida)
		medidas.DELETE("/:id", handlers.DeletarMedida)
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
