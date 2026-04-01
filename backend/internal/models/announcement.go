package models

import (
	"time"

	"gorm.io/gorm"
)

type Announcement struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Title       string         `gorm:"not null;size:200" json:"title"`
	Content     string         `gorm:"type:text;not null" json:"content"`
	AuthorID    uint           `gorm:"not null;index" json:"author_id"`
	Priority    string         `gorm:"size:20;default:normal" json:"priority"`
	IsPublished bool           `gorm:"default:false" json:"is_published"`
	PublishedAt *time.Time    `json:"published_at"`
	ValidFrom   *time.Time    `json:"valid_from"`
	ValidUntil  *time.Time    `json:"valid_until"`
	ViewCount   int            `gorm:"default:0" json:"view_count"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	Author            User                `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	AnnouncementReads []AnnouncementRead  `gorm:"foreignKey:AnnouncementID" json:"announcement_reads,omitempty"`
}

const (
	AnnouncementPriorityHigh    = "high"
	AnnouncementPriorityNormal  = "normal"
	AnnouncementPriorityLow     = "low"
)
