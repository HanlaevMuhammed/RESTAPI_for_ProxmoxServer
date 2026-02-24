package repository

import (
	"Service/internal/domain"
	"encoding/json"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

func (r *Repository) GetUserByID(id string) (*domain.User, error) {
	var user domain.User
	err := r.db.First(&user, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// Возвращаем пустого пользователя, чтобы не падать
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *Repository) CreateOrUpdateUser(user *domain.User) error {
	user.LastSync = time.Now()
	if err := r.db.Save(user).Error; err != nil {
		slog.Error("Failed to save user", "userID", user.ID, "error", err)
		return err
	}
	return nil
}

func (r *Repository) UpdateTimeLastLogin(userID string) error {
	if err := r.db.Model(&domain.User{}).Where("id=?", userID).Update("last_login", time.Now()).Error; err != nil {
		slog.Error("Failed to update last_login", "userID", userID, "error", err)
		return err
	}
	return nil
}

func (r *Repository) GetUsersGroups(userID string) ([]string, error) {
	var user domain.User
	if err := r.db.Select("groups").First(&user, "id=?", userID).Error; err != nil {
		return nil, err
	}

	var groups []string
	if err := json.Unmarshal(user.Groups, &groups); err != nil {
		return nil, err
	}

	return groups, nil
}
