package domain

import "time"

type VM struct {
	ID        uint   `gorm:"primaryKey"`
	VMID      int    `gorm:"uniqueIndex;not null"` // ID в Proxmox
	Name      string `gorm:"size:255"`
	OwnerID   string `gorm:"size:100;index"`
	Node      string `gorm:"size:100"`
	Status    string `gorm:"size:50"`
	CPU       int
	RAM       int
	GPU       bool
	CreatedAt time.Time
}
