package service

import (
	"crypto/sha1"
	"fmt"

	todo "github.com/Iogamy/TODO-Project"
	"github.com/Iogamy/TODO-Project/pkg/repository"
)

const salt = "kjdsngjk142k3bn1k2j3879wqexc"

type AuthService struct {
	repo repository.Authorization
}

func NewAuthService(repo repository.Authorization) *AuthService {
	return &AuthService{repo: repo}
}

func (s *AuthService) CreateUser(user todo.User) (int, error) {
	user.Password = generatePasswordHash(user.Password)
	return s.repo.CreateUser(user)
}

func generatePasswordHash(password string) string {
	hash := sha1.New()
	hash.Write([]byte(password))

	return fmt.Sprintf("%x", hash.Sum([]byte(salt)))
}
