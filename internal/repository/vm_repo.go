package repository

import (
	"Service/internal/domain"
	"encoding/json"
	"log/slog"

	"gorm.io/datatypes"
)

func (r *Repository) GetUsersVMs(userID string) ([]domain.VMAccess, error) {
	var vms []domain.VMAccess
	err := r.db.Where("user_id=?", userID).Find(&vms).Error
	return vms, err
}

func (r *Repository) CanUserAccessVM(userID string, vmID int) (bool, error) {
	var count int64
	slog.Info("Checking VM access", "user_id", userID, "vm_id", vmID)
	err := r.db.Model(&domain.VMAccess{}).Where("user_id=? AND vm_id=?", userID, vmID).Count(&count).Error
	slog.Info("VM access check result", "count", count, "error", err)
	return count > 0, err
}

func (r *Repository) VMPermissionLevel(userID string, vmID int) (int, error) {
	var vmAccess domain.VMAccess
	err := r.db.Where("user_id=? AND vm_id=?", userID, vmID).First(&vmAccess).Error
	if err != nil {
		return 0, err
	}
	return vmAccess.PermissionLevel, nil
}

func (r *Repository) LogAudit(userID, action, resourceType, resourceID string, details interface{}, ip, userAgent string) error {
	detailsBytes, err := json.Marshal(details)
	if err != nil {
		return err
	}

	auditlog := &domain.AuditLog{
		UserID:       userID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Details:      datatypes.JSON(detailsBytes),
		IPAddress:    ip,
		UserAgent:    userAgent,
	}

	return r.db.Create(auditlog).Error
}

func (r *Repository) CreateVMAccess(vm *domain.VMAccess) error {
	exists, err := r.CanUserAccessVM(vm.UserID, vm.VMID)
	if err != nil {
		return err
	}

	if !exists {
		return r.db.Create(vm).Error
	}

	return nil
}
