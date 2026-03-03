package server

import (
	"errors"

	"github.com/frankillin/accessra-api-go/internal/config"
	"github.com/frankillin/accessra-api-go/internal/db"
	"gorm.io/gorm"
)

type Service struct {
	mgmtDB *gorm.DB
	config *config.Config
}

func NewService(cfg *config.Config) *Service {
	return &Service{
		mgmtDB: db.GetManagementDB(),
		config: cfg,
	}
}

func (s *Service) FindByID(id string) (*Server, error) {
	var server Server
	if err := s.mgmtDB.First(&server, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &server, nil
}

func (s *Service) FindDefault() (*Server, error) {
	var server Server
	// Logic for default: Maybe first one created? Or by name "Default"?
	// For now, let's pick the first one.
	if err := s.mgmtDB.Order("created_at asc").First(&server).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("no servers configured")
		}
		return nil, err
	}
	return &server, nil
}

func (s *Service) FindAll() ([]Server, error) {
	var servers []Server
	if err := s.mgmtDB.Find(&servers).Error; err != nil {
		return nil, err
	}
	return servers, nil
}
