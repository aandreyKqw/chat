package register

import (
	"database/sql"
	"errors"
	"fmt"
	"gin-project/internal/Model"
	"strings"
)

func isValidMailAgentFromEmail(email string) error {
	emailSplit := strings.Split(email, "@")
	mailAgent := strings.Split(emailSplit[1], ".")

	approwAgent := []string{"gmail", "yandex", "icloud"}
	for _, v := range approwAgent {
		if mailAgent[0] == v {
			return nil
		}
	}
	x := mailAgent[0]
	return fmt.Errorf("указан невалидный агент '%s' (только гугл яндекс айклауд)", x)
}

func isValidDomenFromEmail(email string) error {
	emailSplit := strings.Split(email, ".")
	approwDomen := []string{"com", "ru"}
	for _, v := range approwDomen {
		if emailSplit[len(emailSplit)-1] == v {
			return nil
		}
	}
	x := emailSplit[len(emailSplit)-1]
	return fmt.Errorf("'указан невалидный домен '%s' (только com и ru)'", x)
}

func lenEmailandFindAT(email string) (lenghtStr int) {
	emailSpit := strings.Split(email, "")
	return len(emailSpit)
}

func isUniqueCheck(email string, db *sql.DB) error {
	var a Model.AnswerFromDBForCheckUniqueAddres
	err := db.QueryRow("SELECT email,password FROM users WHERE email = ?", email).Scan(&a.Email, &a.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}
	return errors.New("Такой пользователь существует")

}

func checkLogin(email string, db *sql.DB) error {

	email = strings.TrimSpace(email)
	fmt.Println(email)
	{
		len := lenEmailandFindAT(email)
		if len == 0 {
			return errors.New("'Почта пуста'")
		}
		if len > 200 {
			return errors.New("'Слишком длинная почта'")
		}

		if err := isValidDomenFromEmail(email); err != nil {
			return err
		}

		if err := isValidMailAgentFromEmail(email); err != nil {
			return err
		}

		if err := isUniqueCheck(email, db); err != nil {
			return err
		}

	}
	return nil

}
