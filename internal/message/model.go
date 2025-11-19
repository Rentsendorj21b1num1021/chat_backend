package message

import "time"

type Message struct {
	ID          uint      `gorm:"primaryKey"`
	SenderID    uint      `gorm:"not null"`
	RecipientID uint      `gorm:"not null"`
	Content     string    `gorm:"not null"`
	Timestamp   time.Time `gorm:"autoCreateTime"`
}
