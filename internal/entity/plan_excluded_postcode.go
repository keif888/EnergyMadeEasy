package entity

import (
	"time"
)

type PlanExcludedPostcode struct {
	EnergyPlanID string `gorm:"primaryKey;pk_pep"`
	PostcodeID   string `gorm:"primaryKey;pk_pep"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	// DeletedAt    gorm.DeletedAt `gorm:"index"`
}
