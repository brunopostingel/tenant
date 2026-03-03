package contact

import "gorm.io/gorm"

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Create(tx *gorm.DB, contact *Contact) error {
	return tx.Create(contact).Error
}

func (s *Service) Update(tx *gorm.DB, contact *Contact) error {
	return tx.Save(contact).Error
}

func (s *Service) Delete(tx *gorm.DB, id string) error {
	return tx.Delete(&Contact{}, "id = ?", id).Error
}

func (s *Service) FindAll(tx *gorm.DB) ([]Contact, error) {
	var contacts []Contact
	if err := tx.Find(&contacts).Error; err != nil {
		return nil, err
	}
	return contacts, nil
}

func (s *Service) FindByID(tx *gorm.DB, id string) (*Contact, error) {
	var contact Contact
	if err := tx.First(&contact, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &contact, nil
}
