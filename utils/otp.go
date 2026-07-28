package utils

import (
	"crypto/rand"
	"fmt"
)

func GenerateOtp() string {
	bytes := make([]byte, 3)
	rand.Read(bytes)
	num := (int(bytes[0])<<16 | int(bytes[1])<<8 | int(bytes[2])) % 1000000
	return fmt.Sprintf("%06d", num)

}
