package handlers

import (
	"encoding/json"
	"log"
	"time"

	"inkDesk/config"
	"inkDesk/models"
	"inkDesk/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type CreateDeviceInput struct {
	Name string `json:"name"`
}

func CreateDevice(c *fiber.Ctx) error {
	var input CreateDeviceInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	if input.Name == "" {
		return c.Status(400).JSON(fiber.Map{"error": "name is required"})
	}

	device := models.Device{
		Name: input.Name,
	}

	if err := config.DB.Create(&device).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create device"})
	}

	return c.Status(201).JSON(device)
}

type DeviceInput struct {
	Name           *string  `json:"name,omitempty"`
	AssignedUserID *string  `json:"assigned_user_id,omitempty"`
	TimeZone       *string  `json:"timezone,omitempty"`
	Latitude       *float64 `json:"latitude,omitempty"`
	Longitude      *float64 `json:"longitude,omitempty"`
	WifiSSID       *string  `json:"wifi_ssid,omitempty"`
	WifiPassword   *string  `json:"wifi_password,omitempty"`
}

type DeviceStatusInput struct {
	LastSeen   *string `json:"last_seen,omitempty"`
	BatteryPct *int    `json:"battery_pct,omitempty"`
	WifiRssi   *int    `json:"wifi_rssi,omitempty"`
	FwVersion  *string `json:"fw_version,omitempty"`
}

type DeviceConfigInput struct {
	PortfolioSymbols *[]string `json:"portfolio_symbols,omitempty"`
	QuoteCategory    *string   `json:"quote_category,omitempty"`
	ShowIndoor       *bool     `json:"show_indoor,omitempty"`
	ShowPortfolio    *bool     `json:"show_portfolio,omitempty"`
	ShowAqi          *bool     `json:"show_aqi,omitempty"`
	RefreshMinutes   *int      `json:"refresh_minutes,omitempty"`
}

type UpdateDeviceInput struct {
	Device *DeviceInput       `json:"device,omitempty"`
	Status *DeviceStatusInput `json:"status,omitempty"`
	Config *DeviceConfigInput `json:"config,omitempty"`
}

type ClockResponse struct {
	TimeZone    string `json:"timezone"`
	CurrentTime string `json:"current_time"`
}

func UpdateDevice(c *fiber.Ctx) error {

	deviceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid device ID"})
	}

	var device models.Device
	if err := config.DB.First(&device, "device_id = ?", deviceID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "device not found"})
	}

	var input UpdateDeviceInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	if input.Device == nil && input.Status == nil && input.Config == nil {
		return c.Status(400).JSON(fiber.Map{"error": "no fields to update"})
	}

	err = config.DB.Transaction(func(tx *gorm.DB) error {
		if input.Device != nil {
			updates := map[string]interface{}{}
			d := input.Device

			if d.Name != nil {
				updates["name"] = *d.Name
			}
			if d.AssignedUserID != nil {
				userID, err := uuid.Parse(*d.AssignedUserID)
				if err != nil {
					return fiber.NewError(400, "assigned_user_id must be a valid uuid")
				}
				var user models.User
				if err := tx.First(&user, "id = ?", userID).Error; err != nil {
					return fiber.NewError(400, "assigned_user_id does not reference an existing user")
				}
				updates["assigned_user_id"] = userID
			}
			if d.TimeZone != nil {
				updates["time_zone"] = *d.TimeZone
			}
			if d.Latitude != nil {
				updates["latitude"] = *d.Latitude
			}
			if d.Longitude != nil {
				updates["longitude"] = *d.Longitude
			}
			if d.WifiSSID != nil {
				updates["wifi_ss_id"] = *d.WifiSSID
			}
			if d.WifiPassword != nil {
				updates["wifi_password"] = *d.WifiPassword
			}

			if len(updates) > 0 {
				if err := tx.Model(&device).Updates(updates).Error; err != nil {
					return err
				}
			}
		}

		if input.Status != nil {
			s := input.Status
			var status models.DeviceStatus
			err := tx.Where("device_id = ?", deviceID).First(&status).Error
			if err != nil {
				status = models.DeviceStatus{DeviceID: deviceID}
			}
			if s.BatteryPct != nil {
				status.BatteryPct = *s.BatteryPct
			}
			if s.WifiRssi != nil {
				status.WifiRssi = *s.WifiRssi
			}
			if s.FwVersion != nil {
				status.FwVersion = *s.FwVersion
			}
			if err := tx.Save(&status).Error; err != nil {
				return err
			}
		}

		if input.Config != nil {
			cf := input.Config
			var cfg models.DeviceConfig
			err := tx.Where("device_id = ?", deviceID).First(&cfg).Error
			if err != nil {
				cfg = models.DeviceConfig{DeviceID: deviceID}
			}
			if cf.PortfolioSymbols != nil {
				cfg.PortfolioSymbols = pq.StringArray(*cf.PortfolioSymbols)
			}
			if cf.QuoteCategory != nil {
				cfg.QuoteCategory = *cf.QuoteCategory
			}
			if cf.ShowIndoor != nil {
				cfg.ShowIndoor = *cf.ShowIndoor
			}
			if cf.ShowPortfolio != nil {
				cfg.ShowPortfolio = *cf.ShowPortfolio
			}
			if cf.ShowAqi != nil {
				cfg.ShowAqi = *cf.ShowAqi
			}
			if cf.RefreshMinutes != nil {
				cfg.RefreshMinutes = *cf.RefreshMinutes
			}
			if err := tx.Save(&cfg).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	config.DB.Preload("Status").Preload("Config").First(&device, "device_id = ?", deviceID)
	return c.JSON(device)
}

func GetFrameData(c *fiber.Ctx) error {
	deviceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid device id",
		})
	}

	// Get Device
	var device models.Device
	if err := config.DB.First(&device, "device_id = ?", deviceID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "device not found",
		})
	}

	// Get Weather
	weather, err := utils.FetchWeather(device.Latitude, device.Longitude)
	if err != nil {
		return c.Status(502).JSON(fiber.Map{
			"error": "failed to fetch weather: " + err.Error(),
		})
	}

	// Get AQI
	aqi, err := utils.FetchAQI(device.Latitude, device.Longitude)
	if err != nil {
		return c.Status(502).JSON(fiber.Map{
			"error": "failed to fetch aqi: " + err.Error(),
		})
	}

	// Get Device Config
	var cfg models.DeviceConfig
	if err := config.DB.Where("device_id = ?", deviceID).First(&cfg).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "device config not found",
		})
	}

	// Get Quote
	quote, err := utils.FetchQuote(cfg.QuoteCategory)
	if err != nil {
		log.Println("Error fetching quote:", err)
		return c.Status(502).JSON(fiber.Map{
			"error": "failed to fetch quote: " + err.Error(),
		})
	}

	// Convert Forecast to JSON
	forecastJSON, err := json.Marshal(weather.Forecast)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "failed to encode forecast",
		})
	}

	// Convert AQI Chart to JSON
	aqiChartJSON, err := json.Marshal(aqi.Chart)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "failed to encode aqi chart",
		})
	}

	// Store only Quote and Author
	quoteData := fiber.Map{
		"quote":  quote.Quote,
		"author": quote.Author,
	}

	quoteJSON, err := json.Marshal(quoteData)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "failed to encode quote",
		})
	}

	// Clock Data
	location, err := time.LoadLocation(device.TimeZone)
	if err != nil {
		location = time.UTC
	}

	clockData := fiber.Map{
		"timezone":     device.TimeZone,
		"current_time": time.Now().In(location).Format(time.RFC3339),
	}

	clockJSON, err := json.Marshal(clockData)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "failed to encode clock",
		})
	}

	// Find existing frame data
	var frame models.FrameData
	err = config.DB.Where("device_id = ?", deviceID).First(&frame).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			frame = models.FrameData{
				DeviceID: deviceID,
			}
		} else {
			return c.Status(500).JSON(fiber.Map{
				"error": "failed to fetch frame data",
			})
		}
	}

	// Update frame data
	frame.WeatherTempC = weather.TempC
	frame.WeatherHumidity = weather.HumidityPct
	frame.WeatherCode = weather.Code
	frame.WeatherHighC = weather.HighC
	frame.WeatherLowC = weather.LowC

	frame.Forecast = datatypes.JSON(forecastJSON)

	frame.AQIValue = aqi.Value
	frame.AQILabel = aqi.Label
	frame.AQIChart = datatypes.JSON(aqiChartJSON)

	frame.Quote = datatypes.JSON(quoteJSON)
	frame.Clock = datatypes.JSON(clockJSON)

	frame.LastUpdated = time.Now()

	// Save
	if err := config.DB.Save(&frame).Error; err != nil {
		log.Println("Error saving frame data:", err)
		return c.Status(500).JSON(fiber.Map{
			"error": "failed to save frame data",
		})
	}
	// ---------------- Manual Events ----------------

	var events []models.FrameEvent

	if device.AssignedUserID != nil {

		if err := config.DB.
			Where("user_id = ?", *device.AssignedUserID).
			Order("event_date ASC").
			Find(&events).Error; err != nil {

			return c.Status(500).JSON(fiber.Map{
				"error": "failed to fetch events",
			})
		}
	}

	// ---------------- Response ----------------

	return c.JSON(fiber.Map{
		"frame_data": frame,
		"events":     events,
	})
}
