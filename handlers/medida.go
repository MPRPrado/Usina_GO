package handlers

import (
	"GoUsina/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type medidaPayload struct {
	InversorID int        `json:"inversor_id" binding:"required"`
	PotenciaKW float64    `json:"potencia_kw" binding:"required"`
	GeracaoKWH float64    `json:"geracao_kwh" binding:"required"`
	Data       *time.Time `json:"data"`
}

type medidaResponse struct {
	ID         int       `json:"id"`
	InversorID int       `json:"inversor_id"`
	PotenciaKW float64   `json:"potencia_kw"`
	GeracaoKWH float64   `json:"geracao_kwh"`
	Data       time.Time `json:"data"`
}

type medidaRow struct {
	ID            int      `json:"id"`
	InversorID    *int     `json:"inversor_id"`
	PotenciaKW    *float64 `json:"potencia_kw"`
	GeracaoKWH    *float64 `json:"geracao_kwh"`
	Data          *int64   `json:"data"`
	LocalColetaID *int     `json:"local_coleta_id"`
}

const (
	defaultMedidasPage  = 1
	defaultMedidasLimit = 25
	maxMedidasLimit     = 10000
)

func mapMedidaRow(row medidaRow) medidaResponse {
	inversorID := 0
	if row.InversorID != nil {
		inversorID = *row.InversorID
	}

	return medidaResponse{
		ID:         row.ID,
		InversorID: inversorID,
		PotenciaKW: valueOrZero(row.PotenciaKW),
		GeracaoKWH: valueOrZero(row.GeracaoKWH),
		Data:       unixToTime(normalizeUnix(row.Data)),
	}
}

func valueOrZero(value *float64) float64 {
	if value == nil {
		return 0
	}
	return *value
}

func parsePositiveInt(raw string, fallback int) int {
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func parseDateBounds(startRaw, endRaw string) (*int64, *int64, error) {
	var startUnix *int64
	var endUnix *int64

	if startRaw != "" {
		start, err := time.Parse("2006-01-02", startRaw)
		if err != nil {
			return nil, nil, err
		}
		value := start.UnixMilli()
		startUnix = &value
	}

	if endRaw != "" {
		end, err := time.Parse("2006-01-02", endRaw)
		if err != nil {
			return nil, nil, err
		}
		end = end.Add(23*time.Hour + 59*time.Minute + 59*time.Second + 999*time.Millisecond)
		value := end.UnixMilli()
		endUnix = &value
	}

	return startUnix, endUnix, nil
}

// @Summary     Lista todas as medidas
// @Tags        medidas
// @Produce     json
// @Success     200  {array}   models.Medida
// @Router      /medidas [get]
func ListarMedidas(c *gin.Context) {
	db := requestDB(c)
	localColetaID, err := scopedLocalColetaID(c, c.Query("local_coleta_id"))
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"erro": "usuario sem usina vinculada"})
		return
	}

	startUnix, endUnix, err := parseDateBounds(c.Query("data_inicio"), c.Query("data_fim"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "datas invalidas"})
		return
	}

	page := parsePositiveInt(c.DefaultQuery("page", strconv.Itoa(defaultMedidasPage)), defaultMedidasPage)
	limit := parsePositiveInt(c.DefaultQuery("limit", strconv.Itoa(defaultMedidasLimit)), defaultMedidasLimit)
	if limit > maxMedidasLimit {
		limit = maxMedidasLimit
	}
	offset := (page - 1) * limit

	query := db.Table("coletas c").
		Select("c.id, c.coletor_id AS inversor_id, COALESCE(c.maximo / 5.4, 0) AS potencia_kw, c.maximo AS geracao_kwh, c.data, col.local_coleta_id").
		Joins("LEFT JOIN coletores col ON col.id = c.coletor_id")
	if localColetaID != nil {
		query = query.Where("col.local_coleta_id = ?", *localColetaID)
	}
	if startUnix != nil {
		query = query.Where("c.data >= ?", *startUnix)
	}
	if endUnix != nil {
		query = query.Where("c.data <= ?", *endUnix)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao contar medidas"})
		return
	}

	var rows []medidaRow
	if err := query.Order("c.data DESC").Limit(limit).Offset(offset).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao listar medidas"})
		return
	}

	medidas := make([]medidaResponse, 0, len(rows))
	for _, row := range rows {
		medidas = append(medidas, mapMedidaRow(row))
	}

	c.Header("X-Total-Count", strconv.FormatInt(total, 10))
	c.Header("X-Page", strconv.Itoa(page))
	c.Header("X-Limit", strconv.Itoa(limit))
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
	db := requestDB(c)
	var row medidaRow
	if err := db.Table("coletas c").
		Select("c.id, c.coletor_id AS inversor_id, COALESCE(c.maximo / 5.4, 0) AS potencia_kw, c.maximo AS geracao_kwh, c.data, col.local_coleta_id").
		Joins("LEFT JOIN coletores col ON col.id = c.coletor_id").
		Where("c.id = ?", c.Param("id")).
		Scan(&row).Error; err != nil || row.ID == 0 || !canAccessLocalColeta(c, row.LocalColetaID) {
		c.JSON(http.StatusNotFound, gin.H{"erro": "medida nao encontrada"})
		return
	}

	c.JSON(http.StatusOK, mapMedidaRow(row))
}

// @Summary     Lista medidas por inversor
// @Tags        medidas
// @Produce     json
// @Param       inversor_id  path      int  true  "ID do Inversor"
// @Success     200          {array}   models.Medida
// @Router      /medidas/inversor/{inversor_id} [get]
func ListarMedidasPorInversor(c *gin.Context) {
	db := requestDB(c)
	var coletor models.SolarColetor
	if err := db.Select("id, local_coleta_id").First(&coletor, c.Param("inversor_id")).Error; err != nil || !canAccessLocalColeta(c, coletor.LocalColetaID) {
		c.JSON(http.StatusNotFound, gin.H{"erro": "inversor nao encontrado"})
		return
	}

	var rows []medidaRow
	if err := db.Table("coletas c").
		Select("c.id, c.coletor_id AS inversor_id, COALESCE(c.maximo / 5.4, 0) AS potencia_kw, c.maximo AS geracao_kwh, c.data, col.local_coleta_id").
		Joins("LEFT JOIN coletores col ON col.id = c.coletor_id").
		Where("c.coletor_id = ?", c.Param("inversor_id")).
		Order("c.data DESC").
		Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao listar medidas"})
		return
	}

	medidas := make([]medidaResponse, 0, len(rows))
	for _, row := range rows {
		medidas = append(medidas, mapMedidaRow(row))
	}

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
	db := requestDB(c)
	var payload medidaPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	var coletor models.SolarColetor
	if err := db.First(&coletor, payload.InversorID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "coletor/inversor nao encontrado"})
		return
	}

	tipo := 1
	dataUnix := unixMillisNow()
	if payload.Data != nil {
		dataUnix = payload.Data.UnixMilli()
	}

	coleta := models.SolarColeta{
		ColetorID: &payload.InversorID,
		Data:      &dataUnix,
		Maximo:    &payload.GeracaoKWH,
		Tipo:      &tipo,
	}

	if err := db.Create(&coleta).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao criar medida"})
		return
	}

	c.JSON(http.StatusCreated, medidaResponse{
		ID:         coleta.ID,
		InversorID: payload.InversorID,
		PotenciaKW: payload.PotenciaKW,
		GeracaoKWH: payload.GeracaoKWH,
		Data:       unixToTime(dataUnix),
	})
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
	db := requestDB(c)
	var payload medidaPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	var coleta models.SolarColeta
	if err := db.First(&coleta, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "medida nao encontrada"})
		return
	}

	dataUnix := normalizeUnix(coleta.Data)
	if payload.Data != nil {
		dataUnix = payload.Data.UnixMilli()
	}

	coleta.ColetorID = &payload.InversorID
	coleta.Maximo = &payload.GeracaoKWH
	coleta.Data = &dataUnix

	if err := db.Save(&coleta).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao atualizar medida"})
		return
	}

	c.JSON(http.StatusOK, medidaResponse{
		ID:         coleta.ID,
		InversorID: payload.InversorID,
		PotenciaKW: payload.PotenciaKW,
		GeracaoKWH: payload.GeracaoKWH,
		Data:       unixToTime(dataUnix),
	})
}

// @Summary     Deleta uma medida
// @Tags        medidas
// @Produce     json
// @Param       id   path      int  true  "ID da Medida"
// @Success     200  {object}  map[string]string
// @Failure     404  {object}  map[string]string
// @Router      /medidas/{id} [delete]
func DeletarMedida(c *gin.Context) {
	db := requestDB(c)
	var coleta models.SolarColeta
	if err := db.First(&coleta, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "medida nao encontrada"})
		return
	}

	if err := db.Delete(&coleta).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao deletar medida"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "medida deletada com sucesso"})
}
