package app

func (a *App) DecodeQRCode(base64Str string) (string, error) {
	return a.QR.DecodeQRCodeFromBase64(base64Str)
}
