package models

import (
	"time"
)

type AnnouncementRead struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	AnnouncementID uint      `gorm:"not null;index" json:"announcement_id"`
	UserID         uint      `gorm:"not null;index" json:"user_id"`
	ReadAt         time.Time `json:"read_at"`

	Announcement Announcement `gorm:"foreignKey:AnnouncementID" json:"announcement,omitempty"`
	User         User         `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
