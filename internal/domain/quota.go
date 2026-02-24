package domain

type Quota struct {
	UserID       string `gorm:"primaryKey;size:100"`
	MaxVMs       int
	MaxCPUCores  int
	MaxRAMGB     int
	MaxStorageGB int
	GPUAllowed   bool

	CurrentVMs   int `gorm:"default:0"`
	CurrentRAM   int `gorm:"default:0"`
	CurrentCores int `gorm:"default:0"`
}

func (Quota) TableName() string {
	return "quotas"
}
