package handlers

import (
	"GoUsina/config"
	"GoUsina/models"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type relatorioMensalAggRow struct {
	Ano              int     `json:"ano"`
	MesNumero        int     `json:"mes_numero"`
	Cliente          string  `json:"cliente"`
	NumeroCliente    string  `json:"numero_cliente"`
	LocalColetaID    *int    `json:"local_coleta_id"`
	ColetorVirtualID *int    `json:"coletor_virtual_id"`
	UsinaNome        string  `json:"usina_nome"`
	GeracaoProjetada float64 `json:"geracao_projetada"`
	GeracaoRealizada float64 `json:"geracao_realizada"`
	EnergiaInjetada  float64 `json:"energia_injetada"`
	ConsumoForaPonta float64 `json:"consumo_fora_ponta"`
	ConsumoPonta     float64 `json:"consumo_ponta"`
	SaldoGeracao     float64 `json:"saldo_geracao"`
	Economia         float64 `json:"economia"`
	DeficitDemanda   float64 `json:"deficit_demanda"`
	DemandaBase      float64 `json:"demanda_base"`
}

type climaMensalRow struct {
	Ano       int    `json:"ano"`
	MesNumero int    `json:"mes_numero"`
	Clima     string `json:"clima"`
	Total     int    `json:"total"`
}

type relatorioMensalBase struct {
	Relatorio models.RelatorioMensal
	Dias      float64
}

type relatorioFiltro struct {
	LocalColetaID    *int
	ColetorVirtualID *int
}

type relatorioOpcaoRow struct {
	LocalColetaID      int     `json:"local_coleta_id"`
	UsinaNome          string  `json:"usina_nome"`
	UsinaCidade        string  `json:"usina_cidade"`
	ColetorVirtualID   int     `json:"coletor_virtual_id"`
	Nome               string  `json:"nome"`
	Cliente            string  `json:"cliente"`
	NumeroCliente      string  `json:"numero_cliente"`
	EnergiaPercentual  float64 `json:"energia_percentual"`
	SaldoSempreZeroRaw int     `json:"saldo_sempre_zero"`
	BaseConsumption    float64 `json:"base_consumption"`
	BaseBill           float64 `json:"base_bill"`
}

type relatorioOpcaoInstituicao struct {
	ColetorVirtualID  int     `json:"coletor_virtual_id"`
	Nome              string  `json:"nome"`
	Cliente           string  `json:"cliente"`
	NumeroCliente     string  `json:"numero_cliente"`
	LocalColetaID     int     `json:"local_coleta_id"`
	UsinaNome         string  `json:"usina_nome"`
	EnergiaPercentual float64 `json:"energia_percentual"`
	SaldoSempreZero   bool    `json:"saldo_sempre_zero"`
	BaseConsumption   float64 `json:"base_consumption"`
	BaseBill          float64 `json:"base_bill"`
}

type relatorioOpcaoUsina struct {
	ID           int                         `json:"id"`
	Nome         string                      `json:"nome"`
	Cidade       string                      `json:"cidade"`
	Instituicoes []relatorioOpcaoInstituicao `json:"instituicoes"`
}

func ListarOpcoesRelatorio(c *gin.Context) {
	db := requestDB(c)
	localColetaID, err := scopedLocalColetaID(c, c.Query("local_coleta_id"))
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"erro": "usuario sem usina vinculada"})
		return
	}

	where := ""
	args := make([]interface{}, 0, 1)
	if localColetaID != nil {
		where = "WHERE cv.local_coleta_id = ?"
		args = append(args, *localColetaID)
	}

	var rows []relatorioOpcaoRow
	err = db.Raw(`
		SELECT
			COALESCE(cv.local_coleta_id, 0) AS local_coleta_id,
			COALESCE(l.nome, 'Usina sem nome') AS usina_nome,
			COALESCE(l.cidade, '') AS usina_cidade,
			cv.id AS coletor_virtual_id,
			COALESCE(NULLIF(cv.cliente, ''), NULLIF(cv.nome, ''), 'Instituicao sem nome') AS nome,
			COALESCE(NULLIF(cv.cliente, ''), NULLIF(cv.nome, ''), 'Instituicao sem nome') AS cliente,
			COALESCE(cv.numero_cliente, '') AS numero_cliente,
			COALESCE(AVG(COALESCE(cvv.perc_injetado, 0)), 0) AS energia_percentual,
			CASE
				WHEN MAX(CASE WHEN ABS(COALESCE(cvv.saldo_hfp, 0) + COALESCE(cvv.saldo_hp, 0)) > 0.001 THEN 1 ELSE 0 END) = 0 THEN 1
				ELSE 0
			END AS saldo_sempre_zero,
			COALESCE(AVG(COALESCE(cvv.consumo_hfp, 0) + COALESCE(cvv.consumo_hp, 0)), 0) AS base_consumption,
			COALESCE(AVG(
				COALESCE(cvv.economia_hfp, 0) +
				COALESCE(cvv.economia_hp, 0) +
				COALESCE(cvv.economia_hfp_verde, 0) +
				COALESCE(cvv.economia_hp_verde, 0) +
				COALESCE(cvv.economia_hfp_amarela, 0) +
				COALESCE(cvv.economia_hp_amarela, 0) +
				COALESCE(cvv.economia_hfp_vermelha, 0) +
				COALESCE(cvv.economia_hp_vermelha, 0) +
				((COALESCE(cvv.consumo_hfp, 0) + COALESCE(cvv.consumo_hp, 0)) * 0.85)
			), 0) AS base_bill
		FROM coletores_virtuais cv
		LEFT JOIN locais_coletas l ON l.id = cv.local_coleta_id
		LEFT JOIN coletas_virtuais cvv ON cvv.coletor_virtual_id = cv.id
		`+where+`
		GROUP BY cv.id, cv.local_coleta_id, l.nome, l.cidade, cv.cliente, cv.nome, cv.numero_cliente
		ORDER BY l.nome, nome
	`, args...).Scan(&rows).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao listar opcoes de relatorio"})
		return
	}

	byUsina := make(map[int]*relatorioOpcaoUsina)
	order := make([]int, 0)

	for _, row := range rows {
		if _, ok := byUsina[row.LocalColetaID]; !ok {
			byUsina[row.LocalColetaID] = &relatorioOpcaoUsina{
				ID:           row.LocalColetaID,
				Nome:         row.UsinaNome,
				Cidade:       row.UsinaCidade,
				Instituicoes: []relatorioOpcaoInstituicao{},
			}
			order = append(order, row.LocalColetaID)
		}

		byUsina[row.LocalColetaID].Instituicoes = append(byUsina[row.LocalColetaID].Instituicoes, relatorioOpcaoInstituicao{
			ColetorVirtualID:  row.ColetorVirtualID,
			Nome:              row.Nome,
			Cliente:           row.Cliente,
			NumeroCliente:     row.NumeroCliente,
			LocalColetaID:     row.LocalColetaID,
			UsinaNome:         row.UsinaNome,
			EnergiaPercentual: row.EnergiaPercentual,
			SaldoSempreZero:   row.SaldoSempreZeroRaw == 1,
			BaseConsumption:   row.BaseConsumption,
			BaseBill:          row.BaseBill,
		})
	}

	result := make([]relatorioOpcaoUsina, 0, len(order))
	for _, localID := range order {
		usina := byUsina[localID]
		sort.Slice(usina.Instituicoes, func(i, j int) bool {
			return usina.Instituicoes[i].Nome < usina.Instituicoes[j].Nome
		})
		result = append(result, *usina)
	}

	c.JSON(http.StatusOK, result)
}

func ListarRelatoriosMensais(c *gin.Context) {
	db := requestDB(c)
	filtro, err := parseRelatorioFiltro(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	relatorios, err := montarRelatoriosMensais(db, filtro)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao listar dados mensais do relatorio"})
		return
	}

	c.JSON(http.StatusOK, relatorios)
}

func parseRelatorioFiltro(c *gin.Context) (relatorioFiltro, error) {
	db := requestDB(c)
	filtro := relatorioFiltro{}

	localColetaID, err := scopedLocalColetaID(c, c.Query("local_coleta_id"))
	if err != nil {
		return filtro, err
	}
	filtro.LocalColetaID = localColetaID

	if raw := strings.TrimSpace(c.Query("coletor_virtual_id")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil {
			return filtro, err
		}
		if currentRole(c) != "admin" {
			var coletor models.SolarColetorVirtual
			if err := db.Select("id, local_coleta_id").First(&coletor, value).Error; err != nil || !canAccessLocalColeta(c, coletor.LocalColetaID) {
				return filtro, strconv.ErrSyntax
			}
		}
		filtro.ColetorVirtualID = &value
	}

	return filtro, nil
}

func montarRelatoriosMensais(db *gorm.DB, filtro relatorioFiltro) ([]models.RelatorioMensal, error) {
	localColetaID, err := resolveLocalColetaID(db, filtro)
	if err != nil {
		return nil, err
	}

	query, args := buildRelatorioMensalQuery(filtro)
	var aggRows []relatorioMensalAggRow
	if err := db.Raw(query, args...).Scan(&aggRows).Error; err != nil {
		return nil, err
	}

	if len(aggRows) == 0 {
		return montarRelatoriosFallbackColetas(db, filtro, localColetaID)
	}

	climas, err := carregarClimasMensais(db, localColetaID)
	if err != nil {
		return nil, err
	}

	bases := make([]relatorioMensalBase, 0, len(aggRows))
	var accInjected float64
	var accEconomy float64
	var accDeficit float64

	for _, row := range aggRows {
		mes := time.Date(row.Ano, time.Month(row.MesNumero), 1, 0, 0, 0, 0, time.Local)
		dias := float64(time.Date(row.Ano, time.Month(row.MesNumero)+1, 0, 0, 0, 0, 0, time.Local).Day())
		consumoTotal := row.ConsumoForaPonta + row.ConsumoPonta
		billWithout := row.Economia + (consumoTotal * 0.85)
		if billWithout < row.Economia {
			billWithout = row.Economia
		}
		billWith := billWithout - row.Economia
		if billWith < 0 {
			billWith = 0
		}
		demandaSem := row.DemandaBase
		if demandaSem == 0 {
			demandaSem = consumoTotal * 0.12
		}
		demandaCom := demandaSem + row.DeficitDemanda

		accInjected += row.EnergiaInjetada
		accEconomy += row.Economia
		accDeficit += row.DeficitDemanda

		clima := climas[monthKeyParts(row.Ano, row.MesNumero)]
		if clima == "" {
			clima = "Sem dados"
		}

		geracaoRealizada := row.GeracaoRealizada
		if geracaoRealizada == 0 {
			geracaoRealizada = consumoTotal
		}
		geracaoProjetada := row.GeracaoProjetada
		if geracaoProjetada == 0 {
			geracaoProjetada = geracaoRealizada
		}

		bases = append(bases, relatorioMensalBase{
			Dias: dias,
			Relatorio: models.RelatorioMensal{
				ID:                        len(bases) + 1,
				Mes:                       mes,
				Cliente:                   row.Cliente,
				NumeroCliente:             row.NumeroCliente,
				LocalColetaID:             row.LocalColetaID,
				ColetorVirtualID:          row.ColetorVirtualID,
				UsinaNome:                 row.UsinaNome,
				GeracaoDiariaProjetada:    geracaoProjetada / dias,
				GeracaoDiariaRealizada:    geracaoRealizada / dias,
				GeracaoMensalProjetada:    geracaoProjetada,
				GeracaoMensalRealizada:    geracaoRealizada,
				EnergiaInjetada:           row.EnergiaInjetada,
				EnergiaInjetadaAcumulada:  accInjected,
				ConsumoForaPonta:          row.ConsumoForaPonta,
				ConsumoPonta:              row.ConsumoPonta,
				ConsumoTotalTE:            consumoTotal,
				SaldoGeracao:              row.SaldoGeracao,
				FaturaComGeracao:          billWith,
				FaturaSemGeracao:          billWithout,
				Economia:                  row.Economia,
				EconomiaPrevisao:          row.Economia * 1.04,
				EconomiaAcumulada:         accEconomy,
				EconomiaAcumuladaPrevisao: accEconomy * 1.04,
				DemandaComGeracao:         demandaCom,
				DemandaSemGeracao:         demandaSem,
				DeficitDemanda:            row.DeficitDemanda,
				DeficitDemandaAcumulada:   accDeficit,
				ReducaoCO2:                geracaoRealizada * 0.0817,
				NumeroArvores:             (geracaoRealizada * 0.0817) / 0.14,
				ClimaPredominante:         clima,
			},
		})
	}

	aplicarPercentualClima(bases)
	return ordenarRelatoriosDesc(bases), nil
}

func resolveLocalColetaID(db *gorm.DB, filtro relatorioFiltro) (*int, error) {
	if filtro.LocalColetaID != nil {
		return filtro.LocalColetaID, nil
	}

	if filtro.ColetorVirtualID == nil {
		return nil, nil
	}

	var coletor models.SolarColetorVirtual
	if err := db.Select("local_coleta_id").First(&coletor, *filtro.ColetorVirtualID).Error; err != nil {
		return nil, err
	}

	return coletor.LocalColetaID, nil
}

func buildRelatorioMensalQuery(filtro relatorioFiltro) (string, []interface{}) {
	reportTsExpr := config.UnixTimestampExpr("data")
	yearExpr := config.YearExpr(reportTsExpr)
	monthExpr := config.MonthExpr(reportTsExpr)
	whereClauses := []string{"cv.coletor_virtual_id IS NOT NULL", reportTsExpr + " IS NOT NULL"}
	args := make([]interface{}, 0, 2)

	if filtro.ColetorVirtualID != nil {
		whereClauses = append(whereClauses, "cv.coletor_virtual_id = ?")
		args = append(args, *filtro.ColetorVirtualID)
	} else if filtro.LocalColetaID != nil {
		whereClauses = append(whereClauses, "cvmeta.local_coleta_id = ?")
		args = append(args, *filtro.LocalColetaID)
	}

	query := `
		SELECT
			` + yearExpr + ` AS ano,
			` + monthExpr + ` AS mes_numero,
			COALESCE(MAX(NULLIF(cvmeta.cliente, '')), MAX(NULLIF(cvmeta.nome, '')), 'Instituicao sem nome') AS cliente,
			COALESCE(MAX(cvmeta.numero_cliente), '') AS numero_cliente,
			MAX(cvmeta.local_coleta_id) AS local_coleta_id,
			MAX(cv.coletor_virtual_id) AS coletor_virtual_id,
			COALESCE(MAX(l.nome), '') AS usina_nome,
			COALESCE(SUM(COALESCE(cv.valor_ref, cv.valor)), 0) AS geracao_projetada,
			COALESCE(SUM(COALESCE(cv.valor, 0)), 0) AS geracao_realizada,
			COALESCE(SUM(COALESCE(cv.injetado_hfp, 0) + COALESCE(cv.injetado_hp, 0)), 0) AS energia_injetada,
			COALESCE(SUM(COALESCE(cv.consumo_hfp, 0)), 0) AS consumo_fora_ponta,
			COALESCE(SUM(COALESCE(cv.consumo_hp, 0)), 0) AS consumo_ponta,
			COALESCE(SUM(COALESCE(cv.saldo_hfp, 0) + COALESCE(cv.saldo_hp, 0)), 0) AS saldo_geracao,
			COALESCE(SUM(
				COALESCE(cv.economia_hfp, 0) +
				COALESCE(cv.economia_hp, 0) +
				COALESCE(cv.economia_hfp_verde, 0) +
				COALESCE(cv.economia_hp_verde, 0) +
				COALESCE(cv.economia_hfp_amarela, 0) +
				COALESCE(cv.economia_hp_amarela, 0) +
				COALESCE(cv.economia_hfp_vermelha, 0) +
				COALESCE(cv.economia_hp_vermelha, 0)
			), 0) AS economia,
			COALESCE(SUM(COALESCE(cv.deficit_demanda, 0)), 0) AS deficit_demanda,
			COALESCE(SUM(
				COALESCE(cv.demanda_unico_valor, 0) +
				COALESCE(cv.demanda_sem_icms_valor, 0) +
				COALESCE(cv.demanda, 0)
			), 0) AS demanda_base
		FROM coletas_virtuais cv
		LEFT JOIN coletores_virtuais cvmeta ON cvmeta.id = cv.coletor_virtual_id
		LEFT JOIN locais_coletas l ON l.id = cvmeta.local_coleta_id
		WHERE ` + strings.Join(whereClauses, " AND ") + `
		GROUP BY ` + yearExpr + `, ` + monthExpr + `
		ORDER BY ` + yearExpr + `, ` + monthExpr + `
	`

	return query, args
}

func carregarClimasMensais(db *gorm.DB, localColetaID *int) (map[string]string, error) {
	reportTsExpr := config.UnixTimestampExpr("data")
	yearExpr := config.YearExpr(reportTsExpr)
	monthExpr := config.MonthExpr(reportTsExpr)
	whereClauses := []string{reportTsExpr + " IS NOT NULL"}
	args := make([]interface{}, 0, 1)
	if localColetaID != nil {
		whereClauses = append(whereClauses, "local_coleta_id = ?")
		args = append(args, *localColetaID)
	}

	var climaRows []climaMensalRow
	err := db.Raw(`
		SELECT
			`+yearExpr+` AS ano,
			`+monthExpr+` AS mes_numero,
			COALESCE(clima, 'Sem dados') AS clima,
			COUNT(*) AS total
		FROM climas
		WHERE `+strings.Join(whereClauses, " AND ")+`
		GROUP BY `+yearExpr+`, `+monthExpr+`, clima
		ORDER BY `+yearExpr+`, `+monthExpr+`, total DESC
	`, args...).Scan(&climaRows).Error
	if err != nil {
		return nil, err
	}

	result := make(map[string]string)
	bestCount := make(map[string]int)
	for _, row := range climaRows {
		key := monthKeyParts(row.Ano, row.MesNumero)
		if row.Total > bestCount[key] {
			bestCount[key] = row.Total
			result[key] = row.Clima
		}
	}

	return result, nil
}

func montarRelatoriosFallbackColetas(db *gorm.DB, filtro relatorioFiltro, localColetaID *int) ([]models.RelatorioMensal, error) {
	type coletaFallbackRow struct {
		Ano              int     `json:"ano"`
		MesNumero        int     `json:"mes_numero"`
		LocalColetaID    *int    `json:"local_coleta_id"`
		UsinaNome        string  `json:"usina_nome"`
		GeracaoRealizada float64 `json:"geracao_realizada"`
		PotenciaMedia    float64 `json:"potencia_media"`
	}

	reportTsExpr := config.UnixTimestampExpr("data")
	yearExpr := config.YearExpr(reportTsExpr)
	monthExpr := config.MonthExpr(reportTsExpr)
	whereClauses := []string{reportTsExpr + " IS NOT NULL"}
	args := make([]interface{}, 0, 1)
	if localColetaID != nil {
		whereClauses = append(whereClauses, "col.local_coleta_id = ?")
		args = append(args, *localColetaID)
	}

	var rows []coletaFallbackRow
	if err := db.Raw(`
		SELECT
			`+yearExpr+` AS ano,
			`+monthExpr+` AS mes_numero,
			MAX(col.local_coleta_id) AS local_coleta_id,
			COALESCE(MAX(l.nome), '') AS usina_nome,
			COALESCE(SUM(COALESCE(c.maximo, 0)), 0) AS geracao_realizada,
			COALESCE(AVG(COALESCE(c.maximo / 5.4, 0)), 0) AS potencia_media
		FROM coletas c
		LEFT JOIN coletores col ON col.id = c.coletor_id
		LEFT JOIN locais_coletas l ON l.id = col.local_coleta_id
		WHERE `+strings.Join(whereClauses, " AND ")+`
		GROUP BY `+yearExpr+`, `+monthExpr+`
		ORDER BY `+yearExpr+`, `+monthExpr+`
	`, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}

	bases := make([]relatorioMensalBase, 0, len(rows))
	var accInjected float64
	var accEconomy float64

	for _, row := range rows {
		mes := time.Date(row.Ano, time.Month(row.MesNumero), 1, 0, 0, 0, 0, time.Local)
		dias := float64(time.Date(row.Ano, time.Month(row.MesNumero)+1, 0, 0, 0, 0, 0, time.Local).Day())
		injetada := row.GeracaoRealizada * 0.16
		consumoTotal := row.GeracaoRealizada * 0.11
		economia := row.GeracaoRealizada * 0.085

		accInjected += injetada
		accEconomy += economia

		bases = append(bases, relatorioMensalBase{
			Dias: dias,
			Relatorio: models.RelatorioMensal{
				ID:                        len(bases) + 1,
				Mes:                       mes,
				Cliente:                   "Instituicao sem nome",
				NumeroCliente:             "",
				LocalColetaID:             row.LocalColetaID,
				UsinaNome:                 row.UsinaNome,
				GeracaoDiariaProjetada:    row.GeracaoRealizada / dias,
				GeracaoDiariaRealizada:    row.GeracaoRealizada / dias,
				GeracaoMensalProjetada:    row.GeracaoRealizada,
				GeracaoMensalRealizada:    row.GeracaoRealizada,
				EnergiaInjetada:           injetada,
				EnergiaInjetadaAcumulada:  accInjected,
				ConsumoForaPonta:          consumoTotal * 0.85,
				ConsumoPonta:              consumoTotal * 0.15,
				ConsumoTotalTE:            consumoTotal,
				SaldoGeracao:              0,
				FaturaComGeracao:          consumoTotal*0.85 - economia,
				FaturaSemGeracao:          consumoTotal * 0.85,
				Economia:                  economia,
				EconomiaPrevisao:          economia * 1.04,
				EconomiaAcumulada:         accEconomy,
				EconomiaAcumuladaPrevisao: accEconomy * 1.04,
				DemandaComGeracao:         row.PotenciaMedia * 1.1,
				DemandaSemGeracao:         row.PotenciaMedia,
				DeficitDemanda:            row.PotenciaMedia * 0.1,
				DeficitDemandaAcumulada:   row.PotenciaMedia * 0.1,
				ReducaoCO2:                row.GeracaoRealizada * 0.0817,
				NumeroArvores:             (row.GeracaoRealizada * 0.0817) / 0.14,
				ClimaPredominante:         "Sem dados",
			},
		})
	}

	aplicarPercentualClima(bases)
	return ordenarRelatoriosDesc(bases), nil
}

func aplicarPercentualClima(bases []relatorioMensalBase) {
	totaisPorClima := make(map[string]int)
	for _, base := range bases {
		totaisPorClima[base.Relatorio.ClimaPredominante]++
	}

	totalMeses := float64(len(bases))
	if totalMeses == 0 {
		return
	}

	for i := range bases {
		clima := bases[i].Relatorio.ClimaPredominante
		bases[i].Relatorio.ClimaPredominantePercentual = (float64(totaisPorClima[clima]) / totalMeses) * 100
	}
}

func ordenarRelatoriosDesc(bases []relatorioMensalBase) []models.RelatorioMensal {
	sort.Slice(bases, func(i, j int) bool {
		return bases[i].Relatorio.Mes.After(bases[j].Relatorio.Mes)
	})

	result := make([]models.RelatorioMensal, 0, len(bases))
	for index, base := range bases {
		base.Relatorio.ID = index + 1
		result = append(result, base.Relatorio)
	}

	return result
}

func monthKeyParts(year, month int) string {
	return time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local).Format("2006-01")
}
