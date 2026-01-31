package app

import "time"

func (a *App) generateCodeWithTTL(secret string) (string, int) {
	code, err := a.GenerateCode(secret)
	if err != nil {
		return "------", 0
	}
	secondsRemaining := 30 - int(time.Now().Unix()%30)
	return code, secondsRemaining
}
