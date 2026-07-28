package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Name        string    `gorm:"not null" json:"name"`
	Email       string    `gorm:"uniqueIndex;not null" json:"email"`
	Countrycode string    `gorm:"not null" json:"countrycode"`
	Phone       string    `gorm:"not null" json:"phone"`
	CreatedAt   time.Time `json:"created_at"`

	Otps          []Otp          `gorm:"foreignKey:UserID;references:ID" json:"-"`
	RefreshTokens []RefreshToken `gorm:"foreignKey:UserID;references:ID" json:"-"`
}

// BeforeCreate is a GORM hook that is called before a new record is created in the database.
// It generates a new UUID for the User ID field.
func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	u.ID = uuid.New()
	return
}
