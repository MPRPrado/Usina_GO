package handlers

import (
	"GoUsina/config"
	"net/http"

	"github.com/gin-gonic/gin"
)

type statsResponse struct {
	TotalInversores    int64             `json:"total_inversores"`
	TotalMedidas       int64             `json:"total_medidas"`
	GeracaoTotal       float64           `json:"geracao_total"`
	GeracaoPorInversor []geracaoInversor `json:"geracao_por_inversor"`
}

type geracaoInversor struct {
	ID          int     `json:"id"`
	Nome        string  `json:"nome"`
	Localizacao string  `json:"localizacao"`
	Geracao     float64 `json:"geracao"`
}

func Stats(c *gin.Context) {
	var stats statsResponse

	config.DB.Raw("SELECT COUNT(*) FROM coletores").Scan(&stats.TotalInversores)
	config.DB.Raw("SELECT COUNT(*) FROM coletas").Scan(&stats.TotalMedidas)
	config.DB.Raw("SELECT COALESCE(SUM(maximo), 0) FROM coletas").Scan(&stats.GeracaoTotal)
	config.DB.Raw(`
		SELECT
			c.id,
			COALESCE(c.nome, CONCAT('Coletor ', c.id)) AS nome,
			COALESCE(NULLIF(l.nome, ''), NULLIF(l.cidade, ''), NULLIF(c.descricao, ''), 'Sem localização') AS localizacao,
			COALESCE(SUM(ct.maximo), 0) AS geracao
		FROM coletores c
		LEFT JOIN locais_coletas l ON l.id = c.local_coleta_id
		LEFT JOIN coletas ct ON ct.coletor_id = c.id
		GROUP BY c.id, c.nome, l.nome, l.cidade, c.descricao
		ORDER BY c.id
	`).Scan(&stats.GeracaoPorInversor)

	c.JSON(http.StatusOK, stats)
}
