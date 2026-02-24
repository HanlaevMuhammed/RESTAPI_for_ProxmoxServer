package domain

import (
	"time"

	"gorm.io/datatypes"
)

type AuditLog struct {
	ID           int64          `gorm:"primaryKey" json:"id"`
	UserID       string         `json:"user_id" gorm:"size:100;index"`
	Action       string         `json:"action" gorm:"size:100"`
	ResourceType string         `json:"resource_type" gorm:"size:50"`
	ResourceID   string         `json:"resource_id" gorm:"size:255"`
	Details      datatypes.JSON `json:"details"`
	IPAddress    string         `json:"ip_address" gorm:"size:45"`
	UserAgent    string         `json:"user_agent" gorm:"type:text"`
	CreatedAt    time.Time      `json:"created_at"`
}

func (AuditLog) TableName() string {
	return "audit_log"
}
