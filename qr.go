package main

import qrcode "github.com/skip2/go-qrcode"

// GenerateQR returns PNG bytes for the given text at the specified pixel size.
func GenerateQR(text string, size int) ([]byte, error) {
	return qrcode.Encode(text, qrcode.Medium, size)
}
