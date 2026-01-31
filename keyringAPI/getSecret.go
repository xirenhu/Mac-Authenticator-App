package keyringAPI

import "github.com/zalando/go-keyring"

func GetSecret(label string) (string, error) {
	return keyring.Get(KeyringService, label)
}
