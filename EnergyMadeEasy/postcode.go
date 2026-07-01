package energymadeeasy

import (
	"time"

	"gorm.io/gorm"
)

type Postcode struct {
	ID        uint   `gorm:"primaryKey"`
	Postcode  string `gorm:"size:4;uniqueIndex;"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
