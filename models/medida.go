package models

import "time"

type Medida struct {
	ID         int       `gorm:"primaryKey" json:"id"`
	InversorID int       `gorm:"not null;index" json:"inversor_id"`
	PotenciaKW float64   `gorm:"type:decimal(10,2);not null" json:"potencia_kw"`
	GeracaoKWH float64   `gorm:"type:decimal(12,2);not null" json:"geracao_kwh"`
	Data       time.Time `gorm:"not null;index;autoCreateTime" json:"data"`
}

func (Medida) TableName() string {
	return "medidas"
}
