package domain

import (
	"time"

	"gorm.io/datatypes"
)

type Session struct {
	ID          string         `gorm:"primaryKey;size:36" json:"id"`
	UserID      string         `gorm:"size:100;index" json:"user_id"`
	SessionType string         `gorm:"size:50" json:"session_type"`
	Token       string         `gorm:"type:text" json:"-"`
	Meta        datatypes.JSON `gorm:"type:jsonb" json:"meta"`
	Status      string         `gorm:"size:20;default:'active'" json:"status"`
	StartTime   time.Time      `json:"start_time"`
	EndTime     *time.Time     `json:"end_time,omitempty"`
	ExpiresAt   *time.Time     `json:"expires_at,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

func (Session) TableName() string {
	return "session"
}
