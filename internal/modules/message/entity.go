package message

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Message struct {
	ID        uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	ContactID uuid.UUID      `gorm:"type:uuid;not null" json:"contact_id"`
	Content   string         `gorm:"text;not null" json:"content"`
	Direction string         `gorm:"text;check:direction IN ('INBOUND','OUTBOUND')" json:"direction"`
	SentAt    time.Time      `json:"sent_at"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
// Defaults to "messages" within schema
