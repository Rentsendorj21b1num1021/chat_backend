package message

import (
	"chat_backend/internal/database"
)

type Service struct {
	DB *database.Database
}

func NewService(db *database.Database) *Service {
	return &Service{DB: db}
}

// SendMessage шинэ мессеж үүсгэх
func (s *Service) SendMessage(senderID, recipientID uint, content string) (*Message, error) {
	msg := &Message{
		SenderID:    senderID,
		RecipientID: recipientID,
		Content:     content,
	}
	if err := s.DB.Gorm.Create(msg).Error; err != nil {
		return nil, err
	}
	return msg, nil
}

// GetMessages хэрэглэгч хоорондын мессежүүдийг авах
func (s *Service) GetMessages(userID1, userID2 uint) ([]Message, error) {
	var messages []Message
	if err := s.DB.Gorm.Where(
		"(sender_id = ? AND recipient_id = ?) OR (sender_id = ? AND recipient_id = ?)",
		userID1, userID2, userID2, userID1,
	).Order("timestamp asc").Find(&messages).Error; err != nil {
		return nil, err
	}
	return messages, nil
}
