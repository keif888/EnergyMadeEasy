package entity

import (
	"github.com/keif888/eme/internal/dbid"
	"gorm.io/gorm"
)

type MeteringCharge struct {
	Model
	EnergyPlanID string  `gorm:"index"`
	DisplayName  *string `gorm:"size:150;"`
	Description  *string `gorm:"size:150;"`
	MinimumValue string  `gorm:"size:25;"`
	MaximumValue *string `gorm:"size:25;"`
	Period       *string `gorm:"size:150;"`
}

func (d *MeteringCharge) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}
