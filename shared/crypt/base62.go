package crypt

import (
	"crypto/rand"
	"math/big"
)

func GenerateBaseg62(n int) string {
	stateBase62Charset := "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

	result := make([]byte, n)
	for i := range result {
		num, _ := rand.Int(rand.Reader, big.NewInt(int64(len(stateBase62Charset))))
		result[i] = stateBase62Charset[num.Int64()]
	}
	return string(result)
}
