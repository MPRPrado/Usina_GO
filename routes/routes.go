package routes

import (
	"GoUsina/handlers"
	"GoUsina/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRoutes(r *gin.Engine) {
	r.GET("/ambientes", handlers.ListarAmbientes)
	r.POST("/login", handlers.Login)
	r.GET("/stats", handlers.Stats)

	auth := r.Group("/", middleware.AuthJWT())

	inversores := auth.Group("/inversores")
	{
		inversores.GET("", handlers.ListarInversores)
		inversores.GET("/:id", handlers.BuscarInversor)
		inversores.POST("", middleware.RequireRole("admin"), handlers.CriarInversor)
		inversores.PUT("/:id", middleware.RequireRole("admin"), handlers.AtualizarInversor)
		inversores.DELETE("/:id", middleware.RequireRole("admin"), handlers.DeletarInversor)
	}

	medidas := auth.Group("/medidas")
	{
		medidas.GET("", handlers.ListarMedidas)
		medidas.GET("/:id", handlers.BuscarMedida)
		medidas.GET("/inversor/:inversor_id", handlers.ListarMedidasPorInversor)
		medidas.POST("", middleware.RequireRole("admin"), handlers.CriarMedida)
		medidas.PUT("/:id", middleware.RequireRole("admin"), handlers.AtualizarMedida)
		medidas.DELETE("/:id", middleware.RequireRole("admin"), handlers.DeletarMedida)
	}

	relatorios := auth.Group("/relatorios")
	{
		relatorios.GET("/opcoes", handlers.ListarOpcoesRelatorio)
		relatorios.GET("/mensais", handlers.ListarRelatoriosMensais)
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
