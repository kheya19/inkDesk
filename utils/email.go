package utils

import (
	"fmt"
	"net/smtp"
	"os"
)

func SendOTPEmail(toEmail string, otp string) error {
	sender := os.Getenv("SMTP_EMAIL")
	appPassword := os.Getenv("SMTP_PASSWORD")
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")

	auth := smtp.PlainAuth("", sender, appPassword, smtpHost)

	subject := "Subject: Your OTP Code\n"
	body := fmt.Sprintf("Your OTP code is: %s\nIt expires in 10 minutes.", otp)
	msg := []byte(subject + "\n" + body)

	addr := fmt.Sprintf("%s:%s", smtpHost, smtpPort)
	return smtp.SendMail(addr, auth, sender, []string{toEmail}, msg)
}
