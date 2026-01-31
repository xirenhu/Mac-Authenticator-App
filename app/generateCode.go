package app

import (
	"encoding/base32"
	"github.com/pquerna/otp/totp"
	"strings"
	"time"
)

func (a *App) GenerateCode(secret string) (string, error) {
	key := strings.ToUpper(secret)
	_, err := base32.StdEncoding.DecodeString(key)
	if err != nil {
		return "", err
	}
	code, err := totp.GenerateCode(key, time.Now())
	if err != nil {
		return "", err
	}
	return code, nil
}
