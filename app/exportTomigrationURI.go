package app

import (
	"authenticator/google_otp"
	"authenticator/keyringAPI"
	"encoding/base32"
	"encoding/base64"
	"errors"
	"github.com/golang/protobuf/proto"
	"strings"
)

func (a *App) ExportToMigrationURI(labels []string) (string, error) {
	if len(a.Accounts) == 0 {
		return "", errors.New("没有可导出的账号")
	}

	var otpParams []*google_otp.OTPParameters

	labelSet := make(map[string]struct{})
	for _, l := range labels {
		labelSet[l] = struct{}{}
	}

	for _, acc := range a.Accounts {
		if _, ok := labelSet[acc.Label]; !ok {
			continue // 跳过未选中的账号
		}
		secret, err := keyringAPI.GetSecret(acc.Label)
		if err != nil {
			continue //忽略读取失败的账号
		}

		//解析label，例如：Github: user@example.com
		parts := strings.SplitN(acc.Label, ": ", 2)
		issuer := ""
		account := acc.Label
		if len(parts) == 2 {
			issuer = parts[0]
			account = parts[1]
		}

		secretBytes, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
		if err != nil {
			continue
		}

		param := google_otp.OTPParameters{
			Secret:    secretBytes,
			Issuer:    issuer,
			Name:      account,
			Type:      google_otp.OTPType_OTP_TYPE_TOTP,
			Algorithm: google_otp.Algorithm_ALGO_SHA1,
			Digits:    google_otp.DigitCount_DIGIT_COUNT_SIX,
			Counter:   0,
		}
		otpParams = append(otpParams, &param)
	}

	if len(otpParams) == 0 {
		return "", errors.New("无有效账号导出")
	}

	payload := google_otp.MigrationPayload{
		OtpParameters: otpParams,
		Version:       1,
		BatchSize:     int32(len(otpParams)),
		BatchIndex:    0,
		BatchId:       0,
	}

	data, err := proto.Marshal(&payload)
	if err != nil {
		return "", err
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return "otpauth-migration://offline?data=" + b64, nil
}
