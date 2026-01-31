package app

import "authenticator/keyringAPI"

func (a *App) GetAccounts() []Account {
	for i, acc := range a.Accounts {
		secret, err := keyringAPI.GetSecret(acc.Label)
		if err != nil {
			a.Accounts[i].Code = "ERROR"
			a.Accounts[i].TTL = 0
			continue
		}

		code, ttl := a.generateCodeWithTTL(secret)
		a.Accounts[i].Code = code
		a.Accounts[i].TTL = ttl
	}
	return a.Accounts
}
