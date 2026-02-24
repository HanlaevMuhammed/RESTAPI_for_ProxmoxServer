package domain

type VMAccess struct {
	ID              uint   `gorm:"primaryKey" json:"id"`
	VMID            int    `json:"vm_id" gorm:"not null;index"`
	VMName          string `json:"vm_name" gorm:"size:255"`
	UserID          string `json:"user_id" gorm:"size:100;index"`
	GroupName       string `json:"group_name" gorm:"size:100;index"`
	PermissionLevel int    `json:"permission_level" gorm:"default:1"`

	RAM int  `gorm:"default:0" json:"ram"`
	CPU int  `gorm:"default:0" json:"cpu"`     // количество ядер
	GPU bool `gorm:"default:false" json:"gpu"` // нужна ли GPU
}

func (VMAccess) TableName() string {
	return "vm_access"
}
