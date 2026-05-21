package models

import "time"

type RelatorioMensal struct {
	ID                          int       `gorm:"primaryKey" json:"id"`
	Mes                         time.Time `gorm:"type:date;not null;uniqueIndex" json:"mes"`
	Cliente                     string    `gorm:"size:120;not null" json:"cliente"`
	NumeroCliente               string    `gorm:"size:30;not null" json:"numero_cliente"`
	LocalColetaID               *int      `gorm:"-" json:"local_coleta_id,omitempty"`
	ColetorVirtualID            *int      `gorm:"-" json:"coletor_virtual_id,omitempty"`
	UsinaNome                   string    `gorm:"-" json:"usina_nome,omitempty"`
	GeracaoDiariaProjetada      float64   `gorm:"type:decimal(12,2);not null" json:"geracao_diaria_projetada"`
	GeracaoDiariaRealizada      float64   `gorm:"type:decimal(12,2);not null" json:"geracao_diaria_realizada"`
	GeracaoMensalProjetada      float64   `gorm:"type:decimal(12,2);not null" json:"geracao_mensal_projetada"`
	GeracaoMensalRealizada      float64   `gorm:"type:decimal(12,2);not null" json:"geracao_mensal_realizada"`
	EnergiaInjetada             float64   `gorm:"type:decimal(12,2);not null" json:"energia_injetada"`
	EnergiaInjetadaAcumulada    float64   `gorm:"type:decimal(14,2);not null" json:"energia_injetada_acumulada"`
	ConsumoForaPonta            float64   `gorm:"type:decimal(12,2);not null" json:"consumo_fora_ponta"`
	ConsumoPonta                float64   `gorm:"type:decimal(12,2);not null" json:"consumo_ponta"`
	ConsumoTotalTE              float64   `gorm:"type:decimal(12,2);not null" json:"consumo_total_te"`
	SaldoGeracao                float64   `gorm:"type:decimal(12,2);not null;default:0" json:"saldo_geracao"`
	FaturaComGeracao            float64   `gorm:"type:decimal(12,2);not null" json:"fatura_com_geracao"`
	FaturaSemGeracao            float64   `gorm:"type:decimal(12,2);not null" json:"fatura_sem_geracao"`
	Economia                    float64   `gorm:"type:decimal(12,2);not null" json:"economia"`
	EconomiaPrevisao            float64   `gorm:"type:decimal(12,2);not null" json:"economia_previsao"`
	EconomiaAcumulada           float64   `gorm:"type:decimal(14,2);not null" json:"economia_acumulada"`
	EconomiaAcumuladaPrevisao   float64   `gorm:"type:decimal(14,2);not null" json:"economia_acumulada_previsao"`
	DemandaComGeracao           float64   `gorm:"type:decimal(12,2);not null" json:"demanda_com_geracao"`
	DemandaSemGeracao           float64   `gorm:"type:decimal(12,2);not null" json:"demanda_sem_geracao"`
	DeficitDemanda              float64   `gorm:"type:decimal(12,2);not null" json:"deficit_demanda"`
	DeficitDemandaAcumulada     float64   `gorm:"type:decimal(14,2);not null" json:"deficit_demanda_acumulada"`
	ReducaoCO2                  float64   `gorm:"type:decimal(14,2);not null" json:"reducao_co2"`
	NumeroArvores               float64   `gorm:"type:decimal(12,2);not null" json:"numero_arvores"`
	ClimaPredominante           string    `gorm:"size:40;not null" json:"clima_predominante"`
	ClimaPredominantePercentual float64   `gorm:"type:decimal(5,2);not null" json:"clima_predominante_percentual"`
}

func (RelatorioMensal) TableName() string {
	return "relatorio_mensais"
}
