package models

import (
	"time"
)

type RequestComment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	RequestID uint      `gorm:"not null;index" json:"request_id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	CreatedAt time.Time `json:"created_at"`

	Request ServiceRequest `gorm:"foreignKey:RequestID" json:"request,omitempty"`
	User    User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
