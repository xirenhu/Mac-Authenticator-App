package app

import "encoding/json"

// ExportAccounts 导出账号为 JSON 字符串，仅导出label列表，不包含secret
func (a *App) ExportAccounts() (string, error) {
	exportList := make([]Account, 0)
	for _, acc := range a.Accounts {
		exportList = append(exportList, Account{Label: acc.Label})
	}
	bytes, err := json.MarshalIndent(exportList, "", "  ")
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
