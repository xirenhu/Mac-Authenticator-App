package storage

import (
	"encoding/json"
	"errors"
	"os"
	"os/user"
	"path/filepath"
)

type AccountIndex struct {
	Labels []string `json:"labels"`
}

func getStoragePath() (string, error) {
	usr, err := user.Current()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(usr.HomeDir, ".AuthenticatorApp")
	err = os.MkdirAll(dir, 0700) // 确保目录存在
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "totp_accounts.json"), nil
}

func SaveLabels(labels []string) error {

	nowLabels, err := LoadLabels()
	if err != nil {
		return err
	}

	if len(nowLabels) <= 0 {
		path, err := getStoragePath()
		if err != nil {
			return err
		}
		data := AccountIndex{Labels: labels}
		bytes, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(path, bytes, 0600)
	} else {
		path, err := getStoragePath()
		newLabels := append(nowLabels, labels...)
		newLabels = UniqueStringList(newLabels)
		data := AccountIndex{Labels: newLabels}
		bytes, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(path, bytes, 0600)
	}

}

func LoadLabels() ([]string, error) {
	path, err := getStoragePath()
	if err != nil {
		return nil, err
	}

	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		// 如果文件不存在，创建一个空 JSON 文件
		empty := AccountIndex{Labels: []string{}}
		bytes, _ := json.MarshalIndent(empty, "", "  ")
		_ = os.WriteFile(path, bytes, 0600)
		return []string{}, nil // 文件不存在，返回空
	}

	bytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var data AccountIndex
	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return nil, err
	}
	return data.Labels, nil
}
