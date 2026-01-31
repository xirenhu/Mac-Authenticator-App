package app

import "authenticator/storage"

// ImportFromMigrationURI 通过google authenticator二维码批量导入
func (a *App) ImportFromMigrationURI(uri string) error {
	accounts, labels, err := a.ParseMigrationURI(uri)
	if err != nil {
		return err
	}

	a.Accounts = append(a.Accounts, accounts...)
	return storage.SaveLabels(labels)
}
