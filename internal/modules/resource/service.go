package resource

import (
	"github.com/frankillin/accessra-api-go/internal/db"
	"gorm.io/gorm"
)

type Service struct {
	mgmtDB *gorm.DB
}

func NewService() *Service {
	return &Service{
		mgmtDB: db.GetManagementDB(),
	}
}

func (s *Service) Create(req CreateResourceRequest) (*Resource, error) {
	resource := &Resource{
		Name:        req.Name,
		Description: req.Description,
		Code:        req.Code,
	}
	if err := s.mgmtDB.Create(resource).Error; err != nil {
		return nil, err
	}
	return resource, nil
}

func (s *Service) FindAll() ([]Resource, error) {
	var resources []Resource
	if err := s.mgmtDB.Find(&resources).Error; err != nil {
		return nil, err
	}
	return resources, nil
}

func (s *Service) FindByID(id string) (*Resource, error) {
	var resource Resource
	if err := s.mgmtDB.First(&resource, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &resource, nil
}

func (s *Service) FindByIDs(ids []string) ([]Resource, error) {
	var resources []Resource
	if len(ids) == 0 {
		return resources, nil
	}
	if err := s.mgmtDB.Find(&resources, "id IN ?", ids).Error; err != nil {
		return nil, err
	}
	return resources, nil
}

func (s *Service) Update(id string, req UpdateResourceRequest) (*Resource, error) {
	var resource Resource
	if err := s.mgmtDB.First(&resource, "id = ?", id).Error; err != nil {
		return nil, err
	}

	if req.Name != "" {
		resource.Name = req.Name
	}
	if req.Description != "" {
		resource.Description = req.Description
	}
	if req.Code != "" {
		resource.Code = req.Code
	}

	if err := s.mgmtDB.Save(&resource).Error; err != nil {
		return nil, err
	}
	return &resource, nil
}

func (s *Service) Delete(id string) error {
	return s.mgmtDB.Delete(&Resource{}, "id = ?", id).Error
}
