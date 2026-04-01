package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ServiceRequest struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	RequestNumber  string         `gorm:"uniqueIndex;not null;size:50" json:"request_number"`
	RequestType    string         `gorm:"not null;size:50" json:"request_type"`
	Title          string         `gorm:"not null;size:200" json:"title"`
	Description    string         `gorm:"type:text" json:"description"`
	FormData       datatypes.JSON `gorm:"type:text" json:"form_data"`
	RequesterID    uint           `gorm:"not null;index" json:"requester_id"`
	Status         string         `gorm:"not null;size:20;default:pending" json:"status"`
	ApproverID     *uint          `gorm:"index" json:"approver_id"`
	ApprovedAt     *time.Time    `json:"approved_at"`
	RejectionReason string         `gorm:"type:text" json:"rejection_reason"`
	ClosedAt       *time.Time    `json:"closed_at"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	Requester       User             `gorm:"foreignKey:RequesterID" json:"requester,omitempty"`
	Approver        *User            `gorm:"foreignKey:ApproverID" json:"approver,omitempty"`
	RequestComments []RequestComment `gorm:"foreignKey:RequestID" json:"request_comments,omitempty"`
}

const (
	RequestStatusPending  = "pending"
	RequestStatusApproved = "approved"
	RequestStatusRejected = "rejected"
	RequestStatusClosed   = "closed"
)
