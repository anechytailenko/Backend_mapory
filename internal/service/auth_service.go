package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/2026-SE520-Typescript/coursework-anechytailenko/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtSecret = []byte("super-secret-key")
var ErrEmailAlreadyExists = errors.New("email already in use")

type AuthService struct {
	repo *repository.UserRepository
}

func NewAuthService(repo *repository.UserRepository) *AuthService {
	return &AuthService{repo: repo}
}


func (s *AuthService) Signup(name, email, password string) error {
	exists, err := s.repo.EmailExists(email)
	if err != nil {
		return err
	}
	if exists {
		return ErrEmailAlreadyExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repo.CreateUser(name, email, string(hash))
}

func (s *AuthService) Login(email, password string) (string, string, error) {
	id, name, hash, err := s.repo.GetUserByEmail(email)
	if err != nil {
		return "", "", fmt.Errorf("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return "", "", fmt.Errorf("invalid credentials")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": id,
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenStr, err := token.SignedString(jwtSecret)
	return tokenStr, name, err
}
