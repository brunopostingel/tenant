package message

import "gorm.io/gorm"

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Create(tx *gorm.DB, message *Message) error {
	return tx.Create(message).Error
}

func (s *Service) Update(tx *gorm.DB, message *Message) error {
	return tx.Save(message).Error
}

func (s *Service) Delete(tx *gorm.DB, id string) error {
	return tx.Delete(&Message{}, "id = ?", id).Error
}

func (s *Service) FindAll(tx *gorm.DB) ([]Message, error) {
	var messages []Message
	if err := tx.Find(&messages).Error; err != nil {
		return nil, err
	}
	return messages, nil
}

func (s *Service) FindByID(tx *gorm.DB, id string) (*Message, error) {
	var message Message
	if err := tx.First(&message, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &message, nil
}
