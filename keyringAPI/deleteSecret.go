package keyringAPI

import "github.com/zalando/go-keyring"

func DeleteSecret(label string) error {
	return keyring.Delete(KeyringService, label)
}
