package tenant

import (
	"github.com/frankillin/accessra-api-go/internal/config"
	"github.com/frankillin/accessra-api-go/internal/db"
	"github.com/frankillin/accessra-api-go/internal/modules/server"
	"gorm.io/gorm"
)

type Service struct {
	mgmtDB        *gorm.DB
	serverService *server.Service
	config        *config.Config
}

func NewService(cfg *config.Config, serverService *server.Service) *Service {
	return &Service{
		mgmtDB:        db.GetManagementDB(),
		serverService: serverService,
		config:        cfg,
	}
}

func (s *Service) FindAll() ([]Tenant, error) {
	var tenants []Tenant
	result := s.mgmtDB.Preload("Server").Find(&tenants)
	return tenants, result.Error
}

func (s *Service) FindByID(id string) (*Tenant, error) {
	var tenant Tenant
	result := s.mgmtDB.Preload("Server").First(&tenant, "id = ?", id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &tenant, nil
}
