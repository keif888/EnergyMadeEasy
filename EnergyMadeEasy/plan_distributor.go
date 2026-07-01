package energymadeeasy

import (
	"time"

	"gorm.io/gorm"
)

type PlanDistributor struct {
	EnergyPlanID  uint `gorm:"primaryKey;pk_pd"`
	DistributorID uint `gorm:"primaryKey;pk_pd"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index"`
}
