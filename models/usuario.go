package models

type Usuario struct {
	ID    int    `gorm:"primaryKey" json:"id"`
	Email string `gorm:"size:150;not null;unique" json:"email"`
	Senha string `gorm:"size:255;not null" json:"-"`
	Role  string `gorm:"type:enum('admin','user');not null;default:'user'" json:"role"`
}

func (Usuario) TableName() string {
	return "usuarios"
}
