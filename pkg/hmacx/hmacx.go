package hmacx

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

type Hmacx interface {
	Sign(data []byte) (string, error)
}

type hmacx struct {
	Key []byte
}

func (h *hmacx) Sign(data []byte) (string, error) {
	hash := hmac.New(sha256.New, h.Key)
	hash.Write(data)

	hexData := hex.EncodeToString(hash.Sum(nil))
	return hexData, nil
}

func NewHMAC(key []byte) Hmacx {
	return &hmacx{
		Key: key,
	}
}
