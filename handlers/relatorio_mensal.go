package handlers

import (
	"GoUsina/config"
	"GoUsina/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ListarRelatoriosMensais(c *gin.Context) {
	var relatorios []models.RelatorioMensal
	if err := config.DB.Order("mes desc").Find(&relatorios).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao listar dados mensais do relatorio"})
		return
	}

	c.JSON(http.StatusOK, relatorios)
}
