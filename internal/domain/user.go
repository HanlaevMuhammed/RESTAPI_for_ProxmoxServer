package domain

import (
	"encoding/json"
	"time"

	"gorm.io/datatypes"
)

type User struct {
	ID        string         `gorm:"primaryKey;size:100" json:"id"`
	Username  string         `gorm:"size:100;uniqueIndex" json:"username"`
	Groups    datatypes.JSON `gorm:"type:jsonb" json:"groups"`
	LastLogin *time.Time     `json:"last_login,omitempty"`
	LastSync  time.Time      `gorm:"autoUpdateTime" json:"last_sync"`
}

func (User) TableName() string {
	return "users"
}

func (u *User) IsAdmin() bool {
	var groups []string
	if err := json.Unmarshal(u.Groups, &groups); err != nil {
		return false
	}

	for _, g := range groups {
		if g == "admins" {
			return true
		}
	}
	return false
}
