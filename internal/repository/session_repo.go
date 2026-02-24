package repository

import (
	"Service/internal/domain"
	"errors"
	"time"

	"gorm.io/gorm"
)

func (r *Repository) CreateSession(session *domain.Session) error {
	if session == nil {
		return errors.New("session is nil")
	}

	if session.ExpiresAt == nil {
		exp := session.StartTime.Add(2 * time.Hour)
		session.ExpiresAt = &exp
	}

	return r.db.Create(session).Error
}

func (r *Repository) GetSessionByID(sessionID string) (*domain.Session, error) {
	var session domain.Session

	err := r.db.Where("id = ? AND status = ?", sessionID, "active").First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("session not found")
		}
		return nil, err
	}

	if session.ExpiresAt != nil && time.Now().After(*session.ExpiresAt) {
		r.RevokeSession(sessionID)
		return nil, errors.New("session expired")
	}

	return &session, nil
}

func (r *Repository) RevokeSession(sessionID string) error {
	return r.db.Model(&domain.Session{}).Where("id = ?", sessionID).Update("status", "revoked").Error
}

func (r *Repository) RevokeAllUserSessions(userID string) error {
	return r.db.Model(&domain.Session{}).Where("user_id = ? AND status = ?", userID, "active").Update("status", "revoked").Error
}
