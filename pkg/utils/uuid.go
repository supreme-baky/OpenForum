package utils

import (
	"crypto/rand"
	"fmt"
	"io"
)

// GenerateUUID создает новый UUID v4
func GenerateUUID() (string, error) {
	uuid := make([]byte, 16)
	n, err := io.ReadFull(rand.Reader, uuid)
	if n != len(uuid) || err != nil {
		return "", err
	}

	// Set version (4) and variant bits
	uuid[8] = uuid[8]&^0xc0 | 0x80 // variant bits; see section 4.1.1
	uuid[6] = uuid[6]&^0xf0 | 0x40 // version 4

	return fmt.Sprintf("%x-%x-%x-%x-%x",
		uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:]), nil
}

// GenerateSessionToken создает токен для сессии
func GenerateSessionToken() (string, error) {
	return GenerateUUID()
}
