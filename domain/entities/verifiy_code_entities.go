package entities

import (
	"time"

	"gorm.io/gorm"
)

type VerifyCode struct {
	ID        uint           `gorm:"primaryKey;autoIncrement"`
	UserID    uint           `gorm:"not null;index"`
	Code      string         `gorm:"type:varchar(10);not null"`
	Type      string         `gorm:"type:varchar(20);not null"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index"`

	User User `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

const (
	CodeTypeRegister       = "register"
	CodeTypeForgotPassword = "forgot_password"
)
