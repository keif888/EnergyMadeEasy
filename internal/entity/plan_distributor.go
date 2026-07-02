package entity

import (
	"time"

	"gorm.io/gorm"
)

type PlanDistributor struct {
	EnergyPlanID  string `gorm:"primaryKey;pk_pd"`
	DistributorID string `gorm:"primaryKey;pk_pd"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index"`
}
