package app

import (
	"authenticator/google_otp"
	"authenticator/keyringAPI"
	"encoding/base32"
	"encoding/base64"
	"fmt"
	"github.com/golang/protobuf/proto"
	"net/url"
)

func (a *App) ParseMigrationURI(uri string) ([]Account, []string, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return nil, nil, err
	}

	dataParam := u.Query().Get("data")
	if dataParam == "" {
		return nil, nil, fmt.Errorf("缺少 data 参数")
	}

	data, err := base64.StdEncoding.DecodeString(dataParam)
	if err != nil {
		return nil, nil, err
	}

	var payload google_otp.MigrationPayload
	if err := proto.Unmarshal(data, &payload); err != nil {
		return nil, nil, err
	}

	accounts := make([]Account, 0)
	labels := make([]string, 0)
	for _, param := range payload.OtpParameters {
		label := ""
		if param.GetIssuer() == "" {
			label = param.GetName()
		} else {
			label = param.GetIssuer() + ": " + param.GetName()
		}

		labels = append(labels, label)
		secretBase32 := base32.StdEncoding.EncodeToString(param.GetSecret())
		accounts = append(accounts, Account{
			Label: label,
			// 保存 secret 到钥匙串
		})
		_ = keyringAPI.SaveSecret(label, secretBase32)
	}
	return accounts, labels, nil
}
