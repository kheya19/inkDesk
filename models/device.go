package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type Device struct {
	DeviceID       uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Name           string     `gorm:"not null" json:"name"`
	AssignedUserID *uuid.UUID `gorm:"type:uuid" json:"assigned_user_id,omitempty"`
	TimeZone       string     `gorm:"not null;default:'Asia/Kolkata'" json:"timezone"`
	Latitude       float64    `json:"latitude"`
	Longitude      float64    `json:"longitude"`
	WifiSSID       string     `json:"wifi_ssid"`
	WifiPassword   string     `json:"wifi_password"`
	CreatedAt      time.Time  `json:"created_at"`

	AssignedUser *User         `gorm:"foreignKey:AssignedUserID;references:ID" json:"assigned_user,omitempty"`
	Status       *DeviceStatus `gorm:"foreignKey:DeviceID;references:DeviceID" json:"status,omitempty"`
	Config       *DeviceConfig `gorm:"foreignKey:DeviceID;references:DeviceID" json:"config,omitempty"`
}

func (d *Device) BeforeCreate(tx *gorm.DB) (err error) {
	if d.DeviceID == uuid.Nil {
		d.DeviceID = uuid.New()
	}
	return
}

type DeviceStatus struct {
	DeviceID   uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	LastSeen   time.Time `json:"last_seen"`
	BatteryPct int       `json:"battery_pct"`
	WifiRssi   int       `json:"wifi_rssi"`
	FwVersion  string    `json:"fw_version"`
}

type DeviceConfig struct {
	DeviceID         uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	PortfolioSymbols pq.StringArray `gorm:"type:text[]" json:"portfolio_symbols"`
	QuoteCategory    string         `gorm:"not null;default:'general'" json:"quote_category"`
	ShowIndoor       bool           `gorm:"not null;default:true" json:"show_indoor"`
	ShowPortfolio    bool           `gorm:"not null;default:true" json:"show_portfolio"`
	ShowAqi          bool           `gorm:"not null;default:true" json:"show_aqi"`
	RefreshMinutes   int            `gorm:"not null;default:30" json:"refresh_minutes"`
}
