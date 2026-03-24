package register

import (
	"database/sql"
	"errors"
	"fmt"
)

func registerUser(pass string, email string, db *sql.DB) error {
	hash, err := generateHashPass(pass)
	if err != nil {
		return err
	}
	_, err = db.Exec("INSERT INTO users (email,password) values (?,?)", email, string(hash))
	if err != nil {
		return fmt.Errorf("Ошибка на стороне БД %w", err)
	}
	return nil
}

func CheckDataFromUser(pass string, pass2 string, email string, db *sql.DB) error {

	if answlog := checkLogin(email, db); answlog != nil {
		return answlog
	}

	if answpass := checkPassword(pass); answpass != nil {
		return answpass
	}

	if pass != pass2 {
		return errors.New("Пароли не совпадают")
	}

	if err := registerUser(pass, email, db); err != nil {
		return err
	}

	return nil
}
