package auth

import (
	"chat_backend/internal/user"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
	"github.com/golang-jwt/jwt/v5"
)

type AuthService struct {
	UserService *user.Service
	JWTSecret   string
}

func NewService(u *user.Service, secret string) *AuthService {
	return &AuthService{
		UserService: u,
		JWTSecret:   secret,
	}
}

// Register хэрэглэгчийг бүртгэх
func (s *AuthService) Register(username, email, password string) (*user.User, error) {
    return s.UserService.CreateUser(username, email, password)
}

// Login хэрэглэгчийн email/password-ийг шалгаж JWT буцаах
func (s *AuthService) Login(email, password string) (*user.User, string, error) {
	u, err := s.UserService.GetUserByEmail(email)
	if err != nil {
		return nil, "", errors.New("Хэрэглэгч олдсонгүй")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return nil, "", errors.New("Password буруу байна")
	}

	// JWT үүсгэх
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": u.ID,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	})

	tokenString, err := token.SignedString([]byte(s.JWTSecret))
	if err != nil {
		return nil, "", err
	}

	return u, tokenString, nil
}