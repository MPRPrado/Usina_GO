package models

type Inversor struct {
	ID          int      `gorm:"primaryKey" json:"id"`
	Nome        string   `gorm:"size:100;not null" json:"nome"`
	Localizacao string   `gorm:"size:150;not null" json:"localizacao"`
	Medidas     []Medida `gorm:"foreignKey:InversorID;constraint:OnDelete:CASCADE" json:"medidas,omitempty"`
}

func (Inversor) TableName() string {
	return "inversores"
}
