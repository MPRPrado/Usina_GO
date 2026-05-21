package handlers

import (
	"GoUsina/config"
	"GoUsina/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type inversorPayload struct {
	Nome        string `json:"nome" binding:"required"`
	Localizacao string `json:"localizacao"`
}

type inversorResponse struct {
	ID            int    `json:"id"`
	Nome          string `json:"nome"`
	Localizacao   string `json:"localizacao"`
	LocalColetaID *int   `json:"local_coleta_id,omitempty"`
}

type inversorRow struct {
	ID            int    `json:"id"`
	Nome          string `json:"nome"`
	Descricao     string `json:"descricao"`
	LocalNome     string `json:"local_nome"`
	LocalCidade   string `json:"local_cidade"`
	LocalColetaID *int   `json:"local_coleta_id"`
}

func mapInversorRow(row inversorRow) inversorResponse {
	return inversorResponse{
		ID:            row.ID,
		Nome:          row.Nome,
		Localizacao:   stringOrFallback(row.LocalNome, row.LocalCidade, row.Descricao, "Sem localizacao"),
		LocalColetaID: row.LocalColetaID,
	}
}

// @Summary     Lista todos os inversores
// @Tags        inversores
// @Produce     json
// @Success     200  {array}   models.Inversor
// @Router      /inversores [get]
func ListarInversores(c *gin.Context) {
	localColetaID, err := scopedLocalColetaID(c, c.Query("local_coleta_id"))
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"erro": "usuario sem usina vinculada"})
		return
	}

	query := `
		SELECT
			c.id,
			COALESCE(c.nome, '') AS nome,
			COALESCE(c.descricao, '') AS descricao,
			COALESCE(l.nome, '') AS local_nome,
			COALESCE(l.cidade, '') AS local_cidade,
			c.local_coleta_id
		FROM coletores c
		LEFT JOIN locais_coletas l ON l.id = c.local_coleta_id
	`
	args := make([]interface{}, 0, 1)
	if localColetaID != nil {
		query += " WHERE c.local_coleta_id = ?"
		args = append(args, *localColetaID)
	}
	query += " ORDER BY c.id"

	var rows []inversorRow
	if err := config.DB.Raw(query, args...).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao listar inversores"})
		return
	}

	inversores := make([]inversorResponse, 0, len(rows))
	for _, row := range rows {
		inversores = append(inversores, mapInversorRow(row))
	}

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
	var row inversorRow
	if err := config.DB.Raw(`
		SELECT
			c.id,
			COALESCE(c.nome, '') AS nome,
			COALESCE(c.descricao, '') AS descricao,
			COALESCE(l.nome, '') AS local_nome,
			COALESCE(l.cidade, '') AS local_cidade,
			c.local_coleta_id
		FROM coletores c
		LEFT JOIN locais_coletas l ON l.id = c.local_coleta_id
		WHERE c.id = ?
		LIMIT 1
	`, c.Param("id")).Scan(&row).Error; err != nil || row.ID == 0 || !canAccessLocalColeta(c, row.LocalColetaID) {
		c.JSON(http.StatusNotFound, gin.H{"erro": "inversor nao encontrado"})
		return
	}

	c.JSON(http.StatusOK, mapInversorRow(row))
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
	var payload inversorPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	tipo := 1
	status := 1
	multiplicador := 1.0
	coletor := models.SolarColetor{
		Nome:          payload.Nome,
		Descricao:     payload.Localizacao,
		Tipo:          &tipo,
		Status:        &status,
		Multiplicador: &multiplicador,
	}

	if err := config.DB.Create(&coletor).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao criar inversor"})
		return
	}

	c.JSON(http.StatusCreated, inversorResponse{
		ID:          coletor.ID,
		Nome:        coletor.Nome,
		Localizacao: payload.Localizacao,
	})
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
	var payload inversorPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	var coletor models.SolarColetor
	if err := config.DB.First(&coletor, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "inversor nao encontrado"})
		return
	}

	coletor.Nome = payload.Nome
	coletor.Descricao = payload.Localizacao
	if err := config.DB.Save(&coletor).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao atualizar inversor"})
		return
	}

	c.JSON(http.StatusOK, inversorResponse{
		ID:            coletor.ID,
		Nome:          coletor.Nome,
		Localizacao:   payload.Localizacao,
		LocalColetaID: coletor.LocalColetaID,
	})
}

// @Summary     Deleta um inversor
// @Tags        inversores
// @Produce     json
// @Param       id   path      int  true  "ID do Inversor"
// @Success     200  {object}  map[string]string
// @Failure     404  {object}  map[string]string
// @Router      /inversores/{id} [delete]
func DeletarInversor(c *gin.Context) {
	var coletor models.SolarColetor
	if err := config.DB.First(&coletor, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "inversor nao encontrado"})
		return
	}

	id := coletor.ID
	config.DB.Exec("DELETE FROM coletas WHERE coletor_id = ?", id)
	config.DB.Exec("DELETE FROM usuarios_coletores_permissoes WHERE coletor_id = ?", id)
	config.DB.Exec("DELETE FROM coletores_relacoes WHERE coletor_master_id = ? OR coletor_id = ?", id, id)
	config.DB.Exec("DELETE FROM coletores_relacoes_virtuais WHERE coletor_id = ?", id)
	config.DB.Exec("DELETE FROM referencias WHERE coletor_id = ?", id)
	config.DB.Exec("DELETE FROM eventos WHERE coletor_id = ?", id)
	config.DB.Exec("DELETE FROM graficos WHERE coletor_id = ?", id)
	config.DB.Exec("DELETE FROM paginas WHERE coletor_id = ?", id)

	if err := config.DB.Delete(&coletor).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao deletar inversor"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "inversor deletado com sucesso"})
}
