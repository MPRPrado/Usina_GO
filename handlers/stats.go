package handlers

import (
	"GoUsina/config"
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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
	if config.IsMultiDBEnabled() {
		var stats statsResponse
		inversores := make([]geracaoInversor, 0)

		err := config.ForEachDatabase(func(_ config.DatabaseTarget, db *gorm.DB) error {
			partial, err := collectStats(db)
			if err != nil {
				return err
			}
			stats.TotalInversores += partial.TotalInversores
			stats.TotalMedidas += partial.TotalMedidas
			stats.GeracaoTotal += partial.GeracaoTotal
			inversores = append(inversores, partial.GeracaoPorInversor...)
			return nil
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao carregar estatisticas"})
			return
		}

		sort.Slice(inversores, func(i, j int) bool {
			return inversores[i].Nome < inversores[j].Nome
		})
		for i := range inversores {
			inversores[i].ID = i + 1
		}
		stats.GeracaoPorInversor = inversores
		c.JSON(http.StatusOK, stats)
		return
	}

	stats, err := collectStats(config.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao carregar estatisticas"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func collectStats(db *gorm.DB) (statsResponse, error) {
	var stats statsResponse

	if err := db.Raw("SELECT COUNT(*) FROM coletores").Scan(&stats.TotalInversores).Error; err != nil {
		return stats, err
	}
	if err := db.Raw("SELECT COUNT(*) FROM coletas").Scan(&stats.TotalMedidas).Error; err != nil {
		return stats, err
	}
	if err := db.Raw("SELECT COALESCE(SUM(maximo), 0) FROM coletas").Scan(&stats.GeracaoTotal).Error; err != nil {
		return stats, err
	}
	if err := db.Raw(`
		SELECT
			c.id,
			COALESCE(c.nome, CONCAT('Coletor ', c.id)) AS nome,
			COALESCE(NULLIF(l.nome, ''), NULLIF(l.cidade, ''), NULLIF(c.descricao, ''), 'Sem localizacao') AS localizacao,
			COALESCE(SUM(ct.maximo), 0) AS geracao
		FROM coletores c
		LEFT JOIN locais_coletas l ON l.id = c.local_coleta_id
		LEFT JOIN coletas ct ON ct.coletor_id = c.id
		GROUP BY c.id, c.nome, l.nome, l.cidade, c.descricao
		ORDER BY c.id
	`).Scan(&stats.GeracaoPorInversor).Error; err != nil {
		return stats, err
	}

	return stats, nil
}
