package user

import (
	"chat_backend/internal/database" // database wrapper-ийг import
	"golang.org/x/crypto/bcrypt"     // password hash
)

type Service struct {
	DB *database.Database
}

func NewService(db *database.Database) *Service {
	return &Service{DB: db}
}

func (s *Service) CreateUser(username, email, password string) (*User, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

    user := &User{
        Username: username,
        Email:    email,
        Password: string(hashed),
    }

	if err := s.DB.Gorm.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

func (s *Service) GetUserByEmail(email string) (*User, error) {
	var user User
	if err := s.DB.Gorm.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *Service) GetUserByID(id uint) (*User, error) {
	var u User
	if err := s.DB.Gorm.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}