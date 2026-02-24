package utils

import "golang.org/x/crypto/bcrypt"

// password hashing
func Hash(password string) (string, error) {
	bcr, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bcr), err
}

func Verify(pass, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(pass), []byte(password)) == nil
}
