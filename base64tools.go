package base64tools

import (
	"encoding/base64"
)

// Encode mengubah teks biasa menjadi string Base64
func Encode(input string) string {
	return base64.StdEncoding.EncodeToString([]byte(input))
}

// Decode mengubah string Base64 kembali ke teks biasa
func Decode(input string) (string, error) {
	decoded, err := base64.StdEncoding.DecodeString(input)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}
