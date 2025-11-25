package password

import (
	"crypto/sha256"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string, cost int) (string, error) {
	hashed := sha256.Sum256([]byte(password))
	pass, err := bcrypt.GenerateFromPassword(hashed[:], cost)
	return string(pass), err
}

func ComparePassword(hashedPassword, password string) bool {
	hashed := sha256.Sum256([]byte(password))
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), hashed[:])
	return err == nil
}
