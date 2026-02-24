package repository

import (
	"Service/internal/domain"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *Repository) GetUserQuota(userID string) (*domain.Quota, error) {
	var quota domain.Quota
	result := r.db.First(&quota, "user_id=?", userID)
	if result.Error != nil {
		return nil, result.Error
	}
	return &quota, nil
}

func (r *Repository) CreateOrUpdateQuota(userID string, isAdmin bool) error {
	quota := &domain.Quota{
		UserID:       userID,
		MaxVMs:       2,
		MaxCPUCores:  2,
		MaxRAMGB:     4,
		MaxStorageGB: 60,
		GPUAllowed:   false,
	}

	if isAdmin {
		quota.MaxVMs = 1000
		quota.MaxCPUCores = 32
		quota.MaxRAMGB = 128
		quota.MaxStorageGB = 2000
		quota.GPUAllowed = true
	}

	return r.db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(quota).Error
}

func (r *Repository) CanCreateVM(userID string, requiredRAM, requiredCPU int, gpuRequired bool, isAdmin bool) (bool, string) {
	if isAdmin {
		return true, ""
	}

	quota, err := r.GetUserQuota(userID)
	if err != nil {
		return false, "Квота пользователя не найдена"
	}

	// Проверяем текущие ресурсы, учитывая уже созданные VM
	if quota.CurrentVMs >= quota.MaxVMs {
		return false, "Достигнут лимит по количеству VM"
	}

	if quota.CurrentRAM+requiredRAM > quota.MaxRAMGB {
		return false, fmt.Sprintf("Недостаточно RAM: требуется %dGB, доступно %dGB", requiredRAM, quota.MaxRAMGB-quota.CurrentRAM)
	}

	if quota.CurrentCores+requiredCPU > quota.MaxCPUCores {
		return false, fmt.Sprintf("Недостаточно CPU: требуется %d, доступно %d", requiredCPU, quota.MaxCPUCores-quota.CurrentCores)
	}

	if gpuRequired && !quota.GPUAllowed {
		return false, "GPU недоступен для вашего профиля"
	}

	return true, ""
}

func (r *Repository) ReserveVMResources(userID string, ramGB, cpuCores int, gpu bool) error {
	updates := map[string]interface{}{
		"current_vms":   gorm.Expr("current_vms + ?", 1),
		"current_ram":   gorm.Expr("current_ram + ?", ramGB),
		"current_cores": gorm.Expr("current_cores + ?", cpuCores),
	}
	if gpu {
		updates["current_gpu"] = true
	}

	return r.db.Model(&domain.Quota{}).Where("user_id=?", userID).Updates(updates).Error
}

func (r *Repository) ReleaseVMResources(userID string, ramGB, cpuCores int, gpu bool) error {
	updates := map[string]interface{}{
		"current_vms":   gorm.Expr("GREATEST(current_vms - 1, 0)"),
		"current_ram":   gorm.Expr("GREATEST(current_ram - ?, 0)", ramGB),
		"current_cores": gorm.Expr("GREATEST(current_cores - ?, 0)", cpuCores),
	}
	if gpu {
		updates["current_gpu"] = false
	}

	return r.db.Model(&domain.Quota{}).Where("user_id=?", userID).Updates(updates).Error
}
