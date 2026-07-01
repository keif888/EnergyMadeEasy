package energymadeeasy

import (
	"time"

	"gorm.io/gorm"
)

type PlanExcludedPostcode struct {
	EnergyPlanID uint `gorm:"primaryKey;pk_pep"`
	PostcodeID   uint `gorm:"primaryKey;pk_pep"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}
