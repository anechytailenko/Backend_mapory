package service

import (
	"fmt"

	"github.com/2026-SE520-Typescript/coursework-anechytailenko/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetSidebarContext(userID int) (map[string]interface{}, error) {
	name, role, avatar, limit, used, err := s.repo.GetSidebarData(userID)
	if err != nil {
		return nil, err
	}

	percentage := 0.0
	if limit > 0 {
		percentage = (float64(used) / float64(limit)) * 100
	}

	return map[string]interface{}{
		"userName":          name,
		"userRole":          role,
		"userAvatar":        avatar,
		"storageUsed":       formatBytes(used),
		"storageTotal":      formatBytes(limit),
		"storagePercentage": percentage,
	}, nil
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func (s *UserService) GetAllUsers(excludeID int) ([]repository.CollaboratorDTO, error) {
	return s.repo.GetAllUsers(excludeID)
}
