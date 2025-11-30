package aesx

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
)

type AesAlg string

type Aesx interface {
	Encrypt(plainText string) ([]byte, error)
	Decrypt(cipherText []byte) ([]byte, error)
}

const (
	AESCBC AesAlg = "CBC"
	AESGCM AesAlg = "GCM"
	AESCFB AesAlg = "CFB"
)

func PKCS5Padding(plainText []byte) []byte {
	padding := (aes.BlockSize - len(plainText)%aes.BlockSize)
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(plainText, padtext...)
}

func PKCS5UnPadding(src []byte) ([]byte, error) {
	length := len(src)
	unpadding := int(src[length-1])
	unpadding = length - unpadding
	if unpadding < 0 {
		return nil, errors.New("invalid encrypted data or key")
	}
	return src[:unpadding], nil
}

func GenerateRandomIV(b []byte) error {
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return err
	}

	return nil
}

type aesx struct {
	alg AesAlg
	key []byte
}

func (a *aesx) Decrypt(cipherText []byte) ([]byte, error) {
	encryptedDataOut := make([]byte, hex.DecodedLen(len(cipherText)))
	encryptedDataOutN, err := hex.Decode(encryptedDataOut, cipherText)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(a.key)
	if err != nil {
		return nil, err
	}

	switch a.alg {
	case AESCBC:
		if len(encryptedDataOut) < aes.BlockSize {
			return nil, errors.New("encrypted data too short")
		}

		cipherDataBytes := encryptedDataOut[:encryptedDataOutN][aes.BlockSize:]
		if len(cipherDataBytes)%aes.BlockSize != 0 {
			return nil, errors.New("invalid padding: encrypted data is not a multiple of the block size")
		}

		nonceBytes := encryptedDataOut[:encryptedDataOutN][:aes.BlockSize]

		mode := cipher.NewCBCDecrypter(block, nonceBytes)
		mode.CryptBlocks(cipherDataBytes, cipherDataBytes)

		cipherDataBytes, err = PKCS5UnPadding(cipherDataBytes)
		if err != nil {
			return nil, errors.New("invalid encrypted data or key")
		}
		return cipherDataBytes, nil
	case AESCFB:
		cipherDataBytes := encryptedDataOut[:encryptedDataOutN][aes.BlockSize:]
		nonceBytes := encryptedDataOut[:encryptedDataOutN][:aes.BlockSize]

		stream := cipher.NewCFBDecrypter(block, nonceBytes)
		stream.XORKeyStream(cipherDataBytes, cipherDataBytes)
		return cipherDataBytes, nil
	case AESGCM:
		aesGCM, err := cipher.NewGCM(block)
		if err != nil {
			return nil, err
		}

		cipherDataBytes := encryptedDataOut[:encryptedDataOutN][aesGCM.NonceSize():]
		nonceBytes := encryptedDataOut[:encryptedDataOutN][:aesGCM.NonceSize()]

		plainDataBytes, err := aesGCM.Open(nil, nonceBytes, cipherDataBytes, nil)
		if err != nil {
			return nil, err
		}

		return plainDataBytes, nil
	}

	return nil, errors.New("decrypt process failed")
}

func (a *aesx) Encrypt(plainText string) ([]byte, error) {
	block, err := aes.NewCipher(a.key)
	if err != nil {
		return nil, err
	}

	switch a.alg {
	case AESCBC:
		plainDataPadded := PKCS5Padding([]byte(plainText))
		cipherDataBytes := make([]byte, len(plainDataPadded)+aes.BlockSize)

		err = GenerateRandomIV(cipherDataBytes[:aes.BlockSize])
		if err != nil {
			return nil, err
		}

		mode := cipher.NewCBCEncrypter(block, cipherDataBytes[:aes.BlockSize])
		mode.CryptBlocks(cipherDataBytes[aes.BlockSize:], plainDataPadded)

		dst := make([]byte, hex.EncodedLen(len(cipherDataBytes)))
		hex.Encode(dst, cipherDataBytes)
		return dst, nil
	case AESGCM:
		aesGCM, err := cipher.NewGCM(block)
		if err != nil {
			return nil, err
		}

		cipherDataBytes := make([]byte, len([]byte(plainText))+aesGCM.NonceSize())

		err = GenerateRandomIV(cipherDataBytes[:aesGCM.NonceSize()])
		if err != nil {
			return nil, err
		}

		res := aesGCM.Seal(nil, cipherDataBytes[:aesGCM.NonceSize()], []byte(plainText), nil)
		cipherDataBytes = append(cipherDataBytes[:aesGCM.NonceSize()], res...)

		dst := make([]byte, hex.EncodedLen(len(cipherDataBytes)))
		hex.Encode(dst, cipherDataBytes)
		return dst, nil
	case AESCFB:
		cipherDataBytes := make([]byte, len([]byte(plainText))+block.BlockSize())

		err = GenerateRandomIV(cipherDataBytes[:block.BlockSize()])
		if err != nil {
			return nil, err
		}

		stream := cipher.NewCFBEncrypter(block, cipherDataBytes[:block.BlockSize()])
		stream.XORKeyStream(cipherDataBytes[block.BlockSize():], []byte(plainText))

		dst := make([]byte, hex.EncodedLen(len(cipherDataBytes)))
		hex.Encode(dst, cipherDataBytes)
		return dst, nil
	}

	return nil, errors.New("unsupported aes algorithm")
}

func NewAesx(alg AesAlg, key []byte) Aesx {
	return &aesx{
		alg: alg,
		key: key,
	}
}
