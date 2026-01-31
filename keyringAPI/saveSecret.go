package keyringAPI

import "github.com/zalando/go-keyring"

const KeyringService = "AuthenticatorApp"

func SaveSecret(label, secret string) error {
	return keyring.Set(KeyringService, label, secret)
}
