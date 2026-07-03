package entity

import (
	"time"

	"github.com/keif888/eme/internal/dbid"
	"gorm.io/gorm"
)

type Provider struct {
	ID              string `gorm:"primaryKey"`
	ProviderBrandID string `gorm:"size:30;uniqueIndex;"`
	ProviderBrand   string `gorm:"size:50"`
	ProviderName    string `gorm:"size:250"`
	Plans           []EnergyPlan

	CreatedAt time.Time
	UpdatedAt time.Time
	// DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (d *Provider) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}
