package energymadeeasy

import (
	"time"

	"gorm.io/gorm"
)

type PlanIncludedPostcode struct {
	EnergyPlanID uint `gorm:"primaryKey;pk_pip"`
	PostcodeID   uint `gorm:"primaryKey;pk_pip"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}
