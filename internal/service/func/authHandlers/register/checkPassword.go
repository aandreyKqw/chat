package register

import (
	"errors"
	"strings"
)

// проверка на хэш пароль украденый
func allNumbers(pass string) bool {
	for _, v := range pass {
		if v >= '0' && v <= '9' {
			continue
		} else {
			return false
		}
	}
	return true
}

func allLetter(pass string) bool {
	for _, v := range pass {
		if v >= 'a' && v <= 'z' || v >= 'A' && v <= 'Z' {
			continue
		} else {
			return false
		}
	}
	return true
}

func upAllLetters(pass string) bool {
	for _, v := range pass {
		if v >= 'A' && v <= 'Z' {
			continue
		} else {
			return false
		}
	}
	return true
}

func downAllLetters(pass string) bool {
	for _, v := range pass {
		if v >= 'a' && v <= 'z' {
			continue
		} else {
			return false
		}
	}
	return true
}

func isPassUnique(pass string) error {
	if downAllLetters(pass) || upAllLetters(pass) || allLetter(pass) || allNumbers(pass) {
		return errors.New("Символы в пароле должны быть разным регистром и содержать в себе цифры")
	}
	return nil
}

func isEasyPassword(pass string) error {
	easypass := []string{"123456", "password", "123456789", "12345", "12345678", "qwerty", "1234567890", "1234567", "111111", "123123",
		"000000", "1234", "12345678910", "123321", "666666", "1q2w3e4r", "7777777", "qwerty123", "123qwe", "1q2w3e", "123abc", "abc123",
		"654321", "12341234", "qwertyuiop", "987654321", "1111111", "123456789a", "1234567890q", "123456a", "1234567890qwe", "1qaz2wsx",
		"1qazxsw2", "qwerty12345", "123456789q", "admin", "admin123", "qwerty123456", "123456789!", "9876543210", "qwerty123!", "password123",
		"qwerty1", "1234567890!", "1234567890-", "11111111", "123456789.", "qwertyuiop123", "123123123", "12345678910!", "1234567890qwerty",
		"password1", "12345678!", "qwerty12", "1234567890qwe123", "1234567890qwe!", "12345qwert", "1234567890qwe123!", "1234567890qwe123456",
		"qazwsx", "qwerty123456789", "123456789qwerty", "1234567890qazwsx", "1q2w3e4r5t", "zaq12wsx", "qwerty1234567890", "1234567890qwertyuiop",
		"1qaz@WSX", "Qwerty123", "Qwerty123!", "Qwerty123456", "Password123", "Password123!", "Admin123", "Admin123!", "Qwerty1", "Qwerty12",
		"Qwerty12345", "Qwerty123456", "Qwerty1234567", "Qwerty12345678", "Qwerty123456789", "Qwerty1234567890", "Qwerty!", "Qwerty@123",
		"Qwerty@12345", "Qwerty@123456", "Qwerty@123456789", "Qwerty@1234567890", "Password1", "Password12", "Password12345", "Password123456",
		"Password1234567", "Password12345678", "Password123456789", "Password1234567890", "Password!", "Password@123"}

	for _, v := range easypass {
		if v == pass {
			return errors.New("Пароль слишком прост,реккомендуется замена")
		}
	}
	return nil
}

func lenghtPassword(pass string) int {
	lenPas := strings.Split(pass, "")
	return len(lenPas)
}

func isValidPassword(pass string) error {

	for _, v := range pass {
		if (v >= 'a' && v <= 'z') || (v >= 'A' && v <= 'Z') || (v >= '0' && v <= '9') ||
			(v >= 33 && v <= 47) || (v >= 58 && v <= 64) || (v >= 91 && v <= 96) || (v >= 123 && v <= 126) {
			continue
		} else {
			return errors.New("Пароль содержит недопустимые символы (необходимо от a-z, A-Z, 0-9, спецсимволы)")
		}
	}
	return nil
}

func checkPassword(passwordStr string) error {

	if lenPassword := lenghtPassword(passwordStr); lenPassword < 8 || lenPassword > 128 {
		return errors.New("Пароль должен быть больше 8 символов и меньше 128")
	}

	if err := isValidPassword(passwordStr); err != nil {
		return err
	}

	if err := isEasyPassword(passwordStr); err != nil {
		return err
	}

	if err := isPassUnique(passwordStr); err != nil {
		return err
	}

	return nil

}
