package handlers

import (
	"GoUsina/config"
	"GoUsina/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// @Summary     Lista todos os inversores
// @Tags        inversores
// @Produce     json
// @Success     200  {array}   models.Inversor
// @Router      /inversores [get]
func ListarInversores(c *gin.Context) {
	var inversores []models.Inversor
	config.DB.Find(&inversores)
	c.JSON(http.StatusOK, inversores)
}

// @Summary     Busca inversor por ID
// @Tags        inversores
// @Produce     json
// @Param       id   path      int  true  "ID do Inversor"
// @Success     200  {object}  models.Inversor
// @Failure     404  {object}  map[string]string
// @Router      /inversores/{id} [get]
func BuscarInversor(c *gin.Context) {
	var inversor models.Inversor
	if err := config.DB.First(&inversor, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Inversor não encontrado"})
		return
	}
	c.JSON(http.StatusOK, inversor)
}

// @Summary     Cria um novo inversor
// @Tags        inversores
// @Accept      json
// @Produce     json
// @Param       inversor  body      models.Inversor  true  "Dados do Inversor"
// @Success     201       {object}  models.Inversor
// @Failure     400       {object}  map[string]string
// @Router      /inversores [post]
func CriarInversor(c *gin.Context) {
	var inversor models.Inversor
	if err := c.ShouldBindJSON(&inversor); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	if err := config.DB.Create(&inversor).Error; err != nil {
    c.JSON(500, gin.H{"error": "erro ao criar inversor"})
    return
}

c.JSON(201, inversor)
}

// @Summary     Atualiza um inversor
// @Tags        inversores
// @Accept      json
// @Produce     json
// @Param       id        path      int              true  "ID do Inversor"
// @Param       inversor  body      models.Inversor  true  "Dados do Inversor"
// @Success     200       {object}  models.Inversor
// @Failure     400       {object}  map[string]string
// @Failure     404       {object}  map[string]string
// @Router      /inversores/{id} [put]
func AtualizarInversor(c *gin.Context) {
	var inversor models.Inversor
	if err := config.DB.First(&inversor, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Inversor não encontrado"})
		return
	}
	if err := c.ShouldBindJSON(&inversor); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	if err := config.DB.Save(&inversor).Error; err != nil {
		c.JSON(500, gin.H{"error": "erro ao atualizar inversor"})
		return
	}
	c.JSON(201, gin.H{"mensagem": "Inversor atualizado com sucesso"})
}

// @Summary     Deleta um inversor
// @Tags        inversores
// @Produce     json
// @Param       id   path      int  true  "ID do Inversor"
// @Success     200  {object}  map[string]string
// @Failure     404  {object}  map[string]string
// @Router      /inversores/{id} [delete]
func DeletarInversor(c *gin.Context) {
	var inversor models.Inversor
	if err := config.DB.First(&inversor, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Inversor não encontrado"})
		return
	}
	if err := config.DB.Delete(&inversor).Error; err != nil {
		c.JSON(500, gin.H{"error": "erro ao deletar inversor"})
		return
	}
	c.JSON(201, gin.H{"mensagem": "Inversor deletado com sucesso"})
}
