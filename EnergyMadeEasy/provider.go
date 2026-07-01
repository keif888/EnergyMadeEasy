package energymadeeasy

import (
	"time"

	"gorm.io/gorm"
)

type Provider struct {
	ID              uint   `gorm:"primaryKey"`
	ProviderBrandID string `gorm:"size:30;uniqueIndex;"`
	ProviderBrand   string `gorm:"size:50"`
	ProviderName    string `gorm:"size:250"`
	Plans           []EnergyPlan

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
