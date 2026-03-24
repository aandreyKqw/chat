package register

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func generateHashPass(pass string) ([]byte, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("Пароль не захешировался %w", err)
	}

	return hash, nil
}
