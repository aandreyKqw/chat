package verification

import (
	"database/sql"
	"fmt"
	"gin-project/internal/Model"

	"golang.org/x/crypto/bcrypt"
)

func checkHashAndPassword(pass string, dbPass string) bool {
	hashBytesFromDB := []byte(dbPass)
	passwordBytes := []byte(pass)

	err := bcrypt.CompareHashAndPassword(hashBytesFromDB, passwordBytes)
	fmt.Println(err)
	if err != nil {
		return false
	}

	return true
}

func VerificationOnService(email string, pass string, db *sql.DB) error {
	var a Model.AnswerFromDBForCheckUniqueAddres
	err := db.QueryRow("SELECT email,password FROM users WHERE email = ?", email).Scan(&a.Email, &a.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("Такого пользователя не существует %w", err)
		}
		return fmt.Errorf("Ошибка на стороне сервера %w", err)
	}

	checkPass := checkHashAndPassword(pass, a.Password)
	if checkPass != true {
		return fmt.Errorf("Пароли не совпадают")
	}
	return nil
}
