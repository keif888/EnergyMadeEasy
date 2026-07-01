package energymadeeasy

import (
	"time"

	"gorm.io/gorm"
)

type MeteringCharge struct {
	ID           uint    `gorm:"primaryKey;"`
	EnergyPlanID uint    `gorm:"index"`
	DisplayName  *string `gorm:"size:150;"`
	Description  *string `gorm:"size:150;"`
	MinimumValue string  `gorm:"size:25;"`
	MaximumValue *string `gorm:"size:25;"`
	Period       *string `gorm:"size:150;"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}
