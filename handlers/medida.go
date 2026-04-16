package handlers

import (
	"GoUsina/config"
	"GoUsina/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// @Summary     Lista todas as medidas
// @Tags        medidas
// @Produce     json
// @Success     200  {array}   models.Medida
// @Router      /medidas [get]
func ListarMedidas(c *gin.Context) {
	var medidas []models.Medida
	config.DB.Find(&medidas)
	c.JSON(http.StatusOK, medidas)
}

// @Summary     Busca medida por ID
// @Tags        medidas
// @Produce     json
// @Param       id   path      int  true  "ID da Medida"
// @Success     200  {object}  models.Medida
// @Failure     404  {object}  map[string]string
// @Router      /medidas/{id} [get]
func BuscarMedida(c *gin.Context) {
	var medida models.Medida
	if err := config.DB.First(&medida, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Medida não encontrada"})
		return
	}
	c.JSON(http.StatusOK, medida)
}

// @Summary     Lista medidas por inversor
// @Tags        medidas
// @Produce     json
// @Param       inversor_id  path      int  true  "ID do Inversor"
// @Success     200          {array}   models.Medida
// @Router      /medidas/inversor/{inversor_id} [get]
func ListarMedidasPorInversor(c *gin.Context) {
	var medidas []models.Medida
	config.DB.Where("inversor_id = ?", c.Param("inversor_id")).Find(&medidas)
	c.JSON(http.StatusOK, medidas)
}

// @Summary     Cria uma nova medida
// @Tags        medidas
// @Accept      json
// @Produce     json
// @Param       medida  body      models.Medida  true  "Dados da Medida"
// @Success     201     {object}  models.Medida
// @Failure     400     {object}  map[string]string
// @Router      /medidas [post]
func CriarMedida(c *gin.Context) {
	var medida models.Medida
	if err := c.ShouldBindJSON(&medida); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	config.DB.Create(&medida)
	c.JSON(http.StatusCreated, medida)
}

// @Summary     Atualiza uma medida
// @Tags        medidas
// @Accept      json
// @Produce     json
// @Param       id      path      int            true  "ID da Medida"
// @Param       medida  body      models.Medida  true  "Dados da Medida"
// @Success     200     {object}  models.Medida
// @Failure     400     {object}  map[string]string
// @Failure     404     {object}  map[string]string
// @Router      /medidas/{id} [put]
func AtualizarMedida(c *gin.Context) {
	var medida models.Medida
	if err := config.DB.First(&medida, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Medida não encontrada"})
		return
	}
	if err := c.ShouldBindJSON(&medida); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	config.DB.Save(&medida)
	c.JSON(http.StatusOK, medida)
}

// @Summary     Deleta uma medida
// @Tags        medidas
// @Produce     json
// @Param       id   path      int  true  "ID da Medida"
// @Success     200  {object}  map[string]string
// @Failure     404  {object}  map[string]string
// @Router      /medidas/{id} [delete]
func DeletarMedida(c *gin.Context) {
	var medida models.Medida
	if err := config.DB.First(&medida, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Medida não encontrada"})
		return
	}
	config.DB.Delete(&medida)
	c.JSON(http.StatusOK, gin.H{"mensagem": "Medida deletada com sucesso"})
}
