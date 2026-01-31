package app

import "authenticator/keyringAPI"

const passwordKey = "Authenticator_unlock_password"

func (a *App) SetPassword(pwd string) error {
	return keyringAPI.SaveSecret(passwordKey, pwd)
}

// HasPassword 检查是否设置了密码
func (a *App) HasPassword() (bool, error) {
	_, err := keyringAPI.GetSecret(passwordKey)
	if err != nil {
		return false, nil // 未设置密码
	}
	return true, nil
}
