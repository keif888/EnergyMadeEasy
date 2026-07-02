package entity

import (
	"time"

	"gorm.io/gorm"
)

type PlanIncludedPostcode struct {
	EnergyPlanID string `gorm:"primaryKey;pk_pip"`
	PostcodeID   string `gorm:"primaryKey;pk_pip"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}
