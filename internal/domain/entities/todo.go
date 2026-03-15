package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Todo struct {
	Id          uuid.UUID `json:"id" gorm:"type:uuid;primary_key;"`
	Title       string    `json:"title" gorm:"not null"`
	Description string    `json:"description" gorm:"not null"`
	IsComplete  bool      `json:"is_complete" gorm:"default:false"`
	CreatedAt   time.Time `json:"created_at" gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"default:CURRENT_TIMESTAMP"`
}

func (t *Todo) BeforeCreate(tx *gorm.DB) (err error) {
	t.Id = uuid.New()
	return
}
