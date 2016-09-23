package user_store_postgres

import (
	"crypto/sha1"
	"errors"
	"fmt"
	"github.com/Sirupsen/logrus"
	"github.com/yezooz/null"
	"gitlab.com/epicglue/api/connection/database/postgres"
	"gitlab.com/epicglue/api/helpers"
	"gitlab.com/epicglue/api/model"
	"runtime/debug"
)

func (db UserStorePostgres) CreateUser(user *model.User) error {
	if err := db.validateCreateUserInput(user); err != nil {
		return err
	}

	return db.createUserEntries(user)
}

func (db UserStorePostgres) validateCreateUserInput(user *model.User) error {
	if user == nil {
		return errors.New("User cannot be null")
	}

	if !user.Password.Valid || len(user.Password.String) < 8 {
		return errors.New("Password must be at least 8 characters long")
	}

	//if db.emailExists(user.Email) {
	//	return errors.New("Email exists")
	//}

	return nil
}

func (db UserStorePostgres) emailExists(email string) bool {
	query := `
		SELECT
			COUNT(*)
		FROM
			"user"
		WHERE
			username = $1
	`

	var id int
	if err := postgres.NewPostgres().DB().QueryRow(query, email).Scan(&id); err != nil {
		log.WithFields(logrus.Fields{
			"stack": string(debug.Stack()),
		}).Error(err)

		return false
	}

	return id > 0
}

func (db UserStorePostgres) createUserEntries(user *model.User) error {
	db.saltUser(user)

	postgres.NewPostgres().Save(user)

	return nil
}

func (db UserStorePostgres) saltUser(user *model.User) {
	saltedPassword, salt := db.saltPassword(user.Password.String)
	user.Password = null.StringFrom(saltedPassword)
	user.Salt = null.StringFrom(salt)
}

// Takes password and returns SHA1'd password and salt
func (db UserStorePostgres) saltPassword(password string) (string, string) {
	salt := helpers.RandomString(8)

	h := sha1.New()
	h.Write([]byte(fmt.Sprintf("%s.%s", password, salt)))

	return fmt.Sprintf("%x", h.Sum(nil)), salt
}
