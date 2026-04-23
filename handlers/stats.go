package handlers

import (
	"GoUsina/config"
	"net/http"

	"github.com/gin-gonic/gin"
)

type statsResponse struct {
	TotalInversores  int64   `json:"total_inversores"`
	TotalMedidas     int64   `json:"total_medidas"`
	GeracaoTotal     float64 `json:"geracao_total"`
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

	config.DB.Raw("SELECT COUNT(*) FROM inversores").Scan(&stats.TotalInversores)
	config.DB.Raw("SELECT COUNT(*) FROM medidas").Scan(&stats.TotalMedidas)
	config.DB.Raw("SELECT COALESCE(SUM(geracao_mensal_realizada), 0) FROM relatorio_mensais").Scan(&stats.GeracaoTotal)
	if stats.GeracaoTotal == 0 {
		config.DB.Raw("SELECT COALESCE(SUM(geracao_kwh), 0) FROM medidas").Scan(&stats.GeracaoTotal)
	}
	config.DB.Raw(`
		SELECT i.id, i.nome, i.localizacao, COALESCE(SUM(m.geracao_kwh), 0) as geracao
		FROM inversores i
		LEFT JOIN medidas m ON m.inversor_id = i.id
		GROUP BY i.id, i.nome, i.localizacao
	`).Scan(&stats.GeracaoPorInversor)

	c.JSON(http.StatusOK, stats)
}
