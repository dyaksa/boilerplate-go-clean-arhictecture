package helpers

import (
	"fmt"
	"os"
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/shared/crypt"
)

func GenerateSSOState(secret, id string) string {
	timestampHex := fmt.Sprintf("%x", time.Now().Unix())
	randomPart := crypt.GenerateBaseg62(10)
	payload := fmt.Sprintf("%s-%s-%s", timestampHex, randomPart, id)
	signature := crypt.HmacSHA256(secret, payload)

	return fmt.Sprintf("%s-%s.%s", timestampHex, payload, signature)
}

func GenarateAuthCode(secret, id string) string {
	timestampHex := fmt.Sprintf("%x", time.Now().Unix())
	randomPart := crypt.GenerateBaseg62(12)
	payload := fmt.Sprintf("%s-%s-%s", timestampHex, randomPart, id)
	signature := crypt.HmacSHA256(secret, payload)

	return fmt.Sprintf("%s-%s.%s", timestampHex, payload, signature)
}

func GenerateClientSecret() string {
	secret := os.Getenv("CLIENT_SECRET_HMAC_KEY")
	timestampHex := fmt.Sprintf("%x", time.Now().Unix())
	randomPart := crypt.GenerateBaseg62(32)
	payload := fmt.Sprintf("%s-%s", timestampHex, randomPart)
	signature := crypt.HmacSHA256(secret, payload)

	return fmt.Sprintf("%s-%s", timestampHex, signature)
}

func GenerateClientID() string {
	timestampHex := fmt.Sprintf("%x", time.Now().Unix())
	randomPart := crypt.GenerateBaseg62(16)

	return fmt.Sprintf("%s-%s", timestampHex, randomPart)
}
