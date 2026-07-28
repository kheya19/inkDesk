package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Otp struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserID    uuid.UUID `gorm:"foreignKey:UserID;references:ID;not null" json:"user_id"`
	OtpCode   string    `gorm:"column:otp_code;not null" json:"otp_code"`
	ExpiresAt int64     `gorm:"not null" json:"expires_at"`
	Used      bool      `gorm:"default:false" json:"used"`
	CreatedAt time.Time `json:"created_at"`

	User User `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
}

func (o *Otp) BeforeCreate(tx *gorm.DB) (err error) {
	o.ID = uuid.New()
	return
}
