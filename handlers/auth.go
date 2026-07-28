package handlers

import (
	"time"

	"inkDesk/config"
	"inkDesk/models"
	"inkDesk/utils"

	"github.com/gofiber/fiber/v2"
)

type RequestOTPInput struct {
	Email       string `json:"email"`
	Name        string `json:"name,omitempty"`
	Countrycode string `json:"countrycode,omitempty"`
	Phone       string `json:"phone,omitempty"`
}

// RequestOTP handles both signup (new user) and login (existing user)
func RequestOTP(c *fiber.Ctx) error {
	var input RequestOTPInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	if input.Email == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Email is required"})
	}

	var user models.User
	err := config.DB.Where("email = ?", input.Email).First(&user).Error

	isNewUser := false

	if err != nil {
		// User doesn't exist — need name & phone to create one
		if input.Name == "" || input.Phone == "" {
			return c.Status(200).JSON(fiber.Map{
				"message":     "New user detected, please provide name and phone",
				"is_new_user": true,
			})
		}

		user = models.User{
			Email:       input.Email,
			Name:        input.Name,
			Countrycode: input.Countrycode,
			Phone:       input.Phone,
		}
		if err := config.DB.Create(&user).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to create user"})
		}
		isNewUser = true
	}

	otpCode := utils.GenerateOtp()
	otp := models.Otp{
		UserID:    user.ID,
		OtpCode:   otpCode,
		ExpiresAt: time.Now().Add(10 * time.Minute).Unix(),
	}
	if err := config.DB.Create(&otp).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create OTP"})
	}

	if err := utils.SendOTPEmail(input.Email, otpCode); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to send OTP"})
	}

	return c.JSON(fiber.Map{
		"message":     "OTP sent to your email",
		"is_new_user": isNewUser,
	})
}

type VerifyLoginInput struct {
	Email string `json:"email"`
	OTP   string `json:"otp"`
}

// VerifyLogin verifies OTP and logs the user in (issues tokens)
func VerifyLogin(c *fiber.Ctx) error {
	var input VerifyLoginInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	var user models.User
	if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	var otp models.Otp
	err := config.DB.Where("user_id = ? AND otp_code = ? AND used = ?", user.ID, input.OTP, false).
		Order("created_at desc").
		First(&otp).Error
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid OTP"})
	}

	if time.Now().Unix() > otp.ExpiresAt {
		return c.Status(400).JSON(fiber.Map{"error": "OTP expired"})
	}

	otp.Used = true
	config.DB.Save(&otp)

	accessToken, err := utils.GenerateAccessToken(user.ID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate access token"})
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate refresh token"})
	}

	tokenRecord := models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour).Unix(),
	}
	config.DB.Create(&tokenRecord)

	return c.JSON(fiber.Map{
		"message":       "Login successful",
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"user":          user,
	})
}
