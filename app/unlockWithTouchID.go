package app

import (
	touchid "github.com/ansxuman/go-touchid"
)

func (a *App) UnlockWithTouchID() (bool, error) {
	ok, err := touchid.Auth(touchid.DeviceTypeBiometrics, "验证 Touch ID 解锁")
	return ok, err
}
