package app

import (
	"authenticator/keyringAPI"
	"errors"
)

func (a *App) VerifyPassword(pwd string) (bool, error) {
	saved, err := keyringAPI.GetSecret(passwordKey)
	if err != nil {
		return false, errors.New("未设置密码")
	}
	return pwd == saved, nil
}
