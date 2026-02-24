package services

import (
	"Service/internal/auth"
	"Service/internal/domain"
	"Service/internal/providers"
	"Service/internal/repository"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

type WorkspaceService struct {
	vmProvider providers.VMProvider
	jwt        *auth.JWTService
	repo       *repository.Repository
}

func NewWorkspaceService(
	vm providers.VMProvider,
	jwt *auth.JWTService,
	repo *repository.Repository,
) *WorkspaceService {
	return &WorkspaceService{
		vmProvider: vm,
		jwt:        jwt,
		repo:       repo,
	}
}

type LoginResponse struct {
	Token     string `json:"token"`
	ExpiresIn int    `json:"expires_in"`
}

func (s *WorkspaceService) Login(username, password string) (*LoginResponse, error) {
	authSession, err := s.vmProvider.Authenticate(username, password)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.GetUserByID(username)
	if err != nil {
		return nil, err
	}
	if user == nil || user.ID == "" {
		groupsJSON, _ := json.Marshal([]string{})

		user = &domain.User{
			ID:       username,
			Username: username,
			Groups:   groupsJSON, // позже можно заполнять из внешней системы
		}

		isAdmin := user.IsAdmin()

		if err := s.repo.CreateOrUpdateUser(user); err != nil {
			return nil, err
		}

		if err := s.repo.CreateOrUpdateQuota(user.ID, isAdmin); err != nil {
			return nil, err
		}
	}

	metaJSON, _ := json.Marshal(authSession.Meta)

	sessionID := uuid.NewString()
	dbSession := &domain.Session{
		ID:          sessionID,
		UserID:      username,
		SessionType: authSession.Provider,
		StartTime:   time.Now(),
		Status:      "active",
		Meta:        metaJSON,
		Token:       authSession.Token,
	}

	if err := s.repo.CreateSession(dbSession); err != nil {
		return nil, err
	}

	token, err := s.jwt.GenerateToken(username, sessionID, authSession.Provider)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token:     token,
		ExpiresIn: 7200,
	}, nil
}

func (s *WorkspaceService) GetUserVMs(token string) ([]providers.VM, error) {
	claims, err := s.jwt.ValidateToken(token)
	if err != nil {
		return nil, err
	}

	session, err := s.repo.GetSessionByID(claims.SessionID)
	if err != nil {
		return nil, err
	}

	if session.ExpiresAt != nil && time.Now().After(*session.ExpiresAt) {
		_ = s.repo.RevokeSession(session.ID)
		return nil, errors.New("session expired")
	}

	var metaMap map[string]string
	if err := json.Unmarshal(session.Meta, &metaMap); err != nil {
		return nil, err
	}

	authSession := &providers.AuthSession{
		Provider: session.SessionType,
		Token:    session.Token,
		Meta:     metaMap,
	}

	return s.vmProvider.GetVMs(authSession)
}

func (s *WorkspaceService) StartVM(token string, vmID int) error {
	claims, err := s.jwt.ValidateToken(token)
	if err != nil {
		return err
	}

	session, err := s.repo.GetSessionByID(claims.SessionID)
	if err != nil {
		return err
	}

	if session.ExpiresAt != nil && time.Now().After(*session.ExpiresAt) {
		_ = s.repo.RevokeSession(session.ID)
		return errors.New("session expired")
	}

	ok, err := s.repo.CanUserAccessVM(claims.UserID, vmID)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("access denied to VM")
	}

	var metaMap map[string]string
	if err := json.Unmarshal(session.Meta, &metaMap); err != nil {
		return err
	}

	// далее логика StartVM через vmProvider, как было
	return s.vmProvider.StartVM(&providers.AuthSession{
		Provider: session.SessionType,
		Token:    session.Token,
		Meta:     metaMap,
	}, vmID)
}

func (s *WorkspaceService) StopVM(token string, vmID int) error {
	claims, err := s.jwt.ValidateToken(token)
	if err != nil {
		return err
	}

	session, err := s.repo.GetSessionByID(claims.SessionID)
	if err != nil {
		return err
	}

	if session.ExpiresAt != nil && time.Now().After(*session.ExpiresAt) {
		_ = s.repo.RevokeSession(session.ID)
		return errors.New("session expired")
	}

	ok, err := s.repo.CanUserAccessVM(claims.UserID, vmID)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("access denied to VM")
	}

	var metaMap map[string]string
	if err := json.Unmarshal(session.Meta, &metaMap); err != nil {
		return err
	}

	return s.vmProvider.StopVM(&providers.AuthSession{
		Provider: session.SessionType,
		Token:    session.Token,
		Meta:     metaMap,
	}, vmID)
}

func (s *WorkspaceService) CreateVM(token string, name string, ramGB, cpuCores int, gpuRequired bool) error {
	claims, err := s.jwt.ValidateToken(token)
	if err != nil {
		return err
	}

	user, err := s.repo.GetUserByID(claims.UserID)
	if err != nil {
		return err
	}

	canCreate, msg := s.repo.CanCreateVM(user.ID, ramGB, cpuCores, gpuRequired, user.IsAdmin())
	if !canCreate {
		return errors.New(msg)
	}

	session, err := s.repo.GetSessionByID(claims.SessionID)
	if err != nil {
		return err
	}

	var metaMap map[string]string
	if err := json.Unmarshal(session.Meta, &metaMap); err != nil {
		return err
	}

	authSession := &providers.AuthSession{
		Provider: session.SessionType,
		Token:    session.Token,
		Meta:     metaMap,
	}

	vmID, err := s.vmProvider.CreateVM(authSession, name, ramGB, cpuCores)
	if err != nil {
		return err
	}

	if err := s.repo.ReserveVMResources(user.ID, ramGB, cpuCores, gpuRequired); err != nil {
		return err
	}

	vmAccess := &domain.VMAccess{
		VMID:            vmID,
		VMName:          name,
		UserID:          user.ID,
		PermissionLevel: 1, // по умолчанию
		RAM:             ramGB,
		CPU:             cpuCores,
		GPU:             gpuRequired,
	}

	exists, _ := s.repo.CanUserAccessVM(user.ID, vmID)
	if !exists {
		return s.repo.CreateVMAccess(vmAccess)
	}

	return nil
}

func (s *WorkspaceService) GetUserQuota(token string) (*domain.Quota, error) {
	claims, err := s.jwt.ValidateToken(token)
	if err != nil {
		return nil, err
	}

	return s.repo.GetUserQuota(claims.UserID)
}

func (s *WorkspaceService) HealthCheck() error {
	return s.vmProvider.Health()
}
