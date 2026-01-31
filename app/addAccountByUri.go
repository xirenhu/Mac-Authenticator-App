package app

import (
	"authenticator/keyringAPI"
	"authenticator/storage"
	"github.com/pquerna/otp"
)

// AddAccountByUri 添加账号（二维码 URI）
func (a *App) AddAccountByUri(uri string) error {
	key, err := otp.NewKeyFromURL(uri)
	if err != nil {
		return err
	}
	issuer := key.Issuer()
	label := key.AccountName()
	secret := key.Secret()
	fullLabel := ""
	if issuer != "" {
		fullLabel = issuer + ": " + label
	} else {
		fullLabel = label
	}
	
	//保存secret到keyring
	if err := keyringAPI.SaveSecret(fullLabel, secret); err != nil {
		//fmt.Printf("保存密钥失败，错误：%v\n", err)
		return err
	}

	a.Accounts = append(a.Accounts, Account{
		Label: fullLabel,
	})

	// 更新索引文件
	allLabels := make([]string, 0)
	for _, acc := range a.Accounts {
		allLabels = append(allLabels, acc.Label)
	}
	return storage.SaveLabels(allLabels)
}
