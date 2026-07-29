package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type FrameData struct {
	DeviceID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"device_id"`
	WeatherTempC    float64        `gorm:"type:numeric(5,2)" json:"weather_temp_c"`
	WeatherHumidity int            `json:"weather_humidity"`
	WeatherCode     int            `json:"weather_code"`
	WeatherHighC    float64        `gorm:"type:numeric(5,2)" json:"weather_high_c"`
	WeatherLowC     float64        `gorm:"type:numeric(5,2)" json:"weather_low_c"`
	Forecast        datatypes.JSON `gorm:"type:jsonb" json:"forecast"`

	AQIValue int            `json:"aqi_value"`
	AQILabel string         `json:"aqi_label"`
	AQIChart datatypes.JSON `gorm:"type:jsonb" json:"aqi_chart"`

	LastUpdated time.Time `gorm:"not null;default:now()" json:"last_updated"`

	Quote datatypes.JSON `gorm:"type:jsonb" json:"quote"`

	Clock datatypes.JSON `gorm:"type:jsonb" json:"clock"`
}
