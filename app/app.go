package app

import "authenticator/storage"

type Account struct {
	Label string `json:"label"`
	//Secret string `json:"secret"`
	Code string `json:"code"`
	TTL  int    `json:"ttl"`
}

type App struct {
	Accounts []Account
	QR       *QRService
}

func NewApp() *App {
	labels, err := storage.LoadLabels()
	if err != nil {
		// 加载失败，可选择记录日志
		labels = []string{}
	}

	accounts := make([]Account, 0)
	for _, label := range labels {
		accounts = append(accounts, Account{Label: label})
	}

	return &App{
		Accounts: accounts,
		QR:       NewQRService(),
	}
}
