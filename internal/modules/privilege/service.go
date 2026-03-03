package privilege

import (
	"errors"

	"github.com/frankillin/accessra-api-go/internal/modules/resource"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct {
	resourceService *resource.Service
}

func NewService(resourceService *resource.Service) *Service {
	return &Service{
		resourceService: resourceService,
	}
}

func (s *Service) Create(db *gorm.DB, req CreatePrivilegeRequest) (*UserPrivilegeMatrix, error) {
	roleUUID, err := uuid.Parse(req.RoleID)
	if err != nil {
		return nil, errors.New("invalid role_id")
	}
	resourceUUID, err := uuid.Parse(req.ResourceID)
	if err != nil {
		return nil, errors.New("invalid resource_id")
	}

	// Check if exists
	var existing UserPrivilegeMatrix
	if err := db.Where("role_id = ? AND resource_id = ?", roleUUID, resourceUUID).First(&existing).Error; err == nil {
		return nil, errors.New("privilege matrix already exists for this role and resource")
	}

	matrix := &UserPrivilegeMatrix{
		RoleID:     roleUUID,
		ResourceID: resourceUUID,
		Create:     req.Create,
		Edit:       req.Edit,
		Update:     req.Update,
		Delete:     req.Delete,
	}

	if err := db.Create(matrix).Error; err != nil {
		return nil, err
	}
	
	// Hydrate Resource
	if res, err := s.resourceService.FindByID(req.ResourceID); err == nil {
		matrix.Resource = res
	}

	return matrix, nil
}

func (s *Service) FindAll(db *gorm.DB) ([]UserPrivilegeMatrix, error) {
	var matrices []UserPrivilegeMatrix
	if err := db.Find(&matrices).Error; err != nil {
		return nil, err
	}

	// Cross-DB Join: Fetch Resources from Management DB
	if len(matrices) > 0 {
		resourceIDs := make([]string, len(matrices))
		for i, m := range matrices {
			resourceIDs[i] = m.ResourceID.String()
		}

		resources, err := s.resourceService.FindByIDs(resourceIDs)
		if err == nil {
			resourceMap := make(map[uuid.UUID]*resource.Resource)
			for i := range resources {
				resourceMap[resources[i].ID] = &resources[i]
			}

			// Stitch
			for i := range matrices {
				if r, ok := resourceMap[matrices[i].ResourceID]; ok {
					matrices[i].Resource = r
				}
			}
		}
	}

	return matrices, nil
}

func (s *Service) FindOne(db *gorm.DB, roleID, resourceID string) (*UserPrivilegeMatrix, error) {
	var matrix UserPrivilegeMatrix
	if err := db.Where("role_id = ? AND resource_id = ?", roleID, resourceID).First(&matrix).Error; err != nil {
		return nil, err
	}

	// Hydrate Resource
	if res, err := s.resourceService.FindByID(matrix.ResourceID.String()); err == nil {
		matrix.Resource = res
	}

	return &matrix, nil
}

func (s *Service) Update(db *gorm.DB, roleID, resourceID string, req UpdatePrivilegeRequest) (*UserPrivilegeMatrix, error) {
	var matrix UserPrivilegeMatrix
	if err := db.Where("role_id = ? AND resource_id = ?", roleID, resourceID).First(&matrix).Error; err != nil {
		return nil, err
	}

	matrix.Create = req.Create
	matrix.Edit = req.Edit
	matrix.Update = req.Update
	matrix.Delete = req.Delete

	// Use Updates or Save. Save is easier if PK is set, but here PK is ID, but users define by Role/Resource composite
	if err := db.Save(&matrix).Error; err != nil {
		return nil, err
	}

	// Hydrate Resource
	if res, err := s.resourceService.FindByID(matrix.ResourceID.String()); err == nil {
		matrix.Resource = res
	}

	return &matrix, nil
}

func (s *Service) Delete(db *gorm.DB, roleID, resourceID string) error {
	return db.Where("role_id = ? AND resource_id = ?", roleID, resourceID).Delete(&UserPrivilegeMatrix{}).Error
}
