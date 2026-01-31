package main

//type Account struct {
//	Label string `json:"label"`
//	//Secret string `json:"secret"`
//	Code string `json:"code"`
//	TTL  int    `json:"ttl"`
//}
//
//type App struct {
//	Accounts []Account
//}

//func NewApp() *app.App {
//	labels, err := storage.LoadLabels()
//	if err != nil {
//		// 加载失败，可选择记录日志
//		labels = []string{}
//	}
//
//	accounts := make([]app.Account, 0)
//	for _, label := range labels {
//		accounts = append(accounts, app.Account{Label: label})
//	}
//
//	return &app.App{
//		Accounts: accounts,
//	}
//}

//func (a *App) AddAccount(label, secret string) {
//	a.Accounts = append(a.Accounts, Account{
//		Label:  label,
//		Secret: strings.ToUpper(secret),
//	})
//}
