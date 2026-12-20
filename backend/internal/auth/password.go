package auth

import (
	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 10

// dummyHash is verified when a username doesn't exist to avoid timing side channels.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-constant-time-secret"), bcryptCost)

func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func VerifyPassword(hash, plain string) bool {
	if hash == "" {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(plain))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
