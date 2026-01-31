package app

import (
	"authenticator/keyringAPI"
	"authenticator/storage"
)

func (a *App) DeleteAccount(label string) {
	_ = keyringAPI.DeleteSecret(label)

	filtered := make([]Account, 0)
	for _, acc := range a.Accounts {
		if acc.Label != label {
			filtered = append(filtered, acc)
		}
	}
	a.Accounts = filtered

	// 更新索引
	allLabels := make([]string, 0)
	for _, acc := range filtered {
		allLabels = append(allLabels, acc.Label)
	}
	_ = storage.SaveLabels(allLabels)
}
