package app

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

type QRService struct {
}

func NewQRService() *QRService {
	return &QRService{}
}

func (q *QRService) DecodeQRCodeFromBase64(base64Str string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(base64Str)
	if err != nil {
		return "", errors.New(fmt.Sprintf("QR code base64 decode error: %v", err))
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", errors.New(fmt.Sprintf("QR decode error: %v", err))
	}

	bitmap, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return "", errors.New(fmt.Sprintf("gozxing NewBinaryBitmapFromImage error: %v", err))
	}

	qrReader := qrcode.NewQRCodeReader()
	result, err := qrReader.Decode(bitmap, nil)
	if err != nil {
		return "", errors.New(fmt.Sprintf("二维码识别错误：%v", err)) // 会返回 FormatException
	}

	return result.String(), nil
}
