package energymadeeasy

import (
	"time"

	"gorm.io/gorm"
)

type EnergyPlanDetail struct {
	EnergyPlanID        uint                     `gorm:"primaryKey;autoIncrement:false"`
	MeteringCharges     []MeteringCharge         `gorm:"foreignKey:EnergyPlanID"`
	GasContract         []EnergyPlanContractFull `gorm:"foreignKey:EnergyPlanID"`
	ElectricityContract []EnergyPlanContractFull `gorm:"foreignKey:EnergyPlanID"`
	CreatedAt           time.Time
	UpdatedAt           time.Time
	DeletedAt           gorm.DeletedAt `gorm:"index"`
}
