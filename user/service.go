package user

import (
	"todo-list-api/config"
	"todo-list-api/domain"
	"todo-list-api/util"
	"errors"
)

type service struct {
	usrRepo UserRepo
	cnf     *config.Config
}

func NewService(usrRepo UserRepo, cnf *config.Config) Service {
	return &service{
		usrRepo: usrRepo,
		cnf:     cnf,
	}
}

func (svc *service) Register(user domain.User) (string, error) {
	hashedPassword, err := util.HashPassword(user.Password)
	if err != nil {
		return "", err
	}
	user.Password = hashedPassword

	usr, err := svc.usrRepo.Create(user)
	if err != nil {
		return "", err
	}

	token, err := util.GenerateJWT(usr.ID, svc.cnf.JwtSecretKey)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (svc *service) Login(email, password string) (string, error) {
	usr, err := svc.usrRepo.FindByEmail(email)
	if err != nil {
		return "", err
	}

	if usr == nil || !util.CheckPasswordHash(password, usr.Password) {
		return "", errors.New("invalid email or password")
	}

	token, err := util.GenerateJWT(usr.ID, svc.cnf.JwtSecretKey)
	if err != nil {
		return "", err
	}

	return token, nil
}
