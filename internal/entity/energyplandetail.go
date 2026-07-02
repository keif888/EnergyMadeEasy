package entity

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jinzhu/copier"
	"github.com/keif888/eme/internal/logger"
	"gorm.io/gorm"
)

type EnergyPlanDetail struct {
	EnergyPlanID        string                 `gorm:"primaryKey;autoIncrement:false"`
	MeteringCharges     []MeteringCharge       `gorm:"foreignKey:EnergyPlanID"`
	GasContract         EnergyPlanContractFull `gorm:"foreignKey:EnergyPlanID"` // ToDo: make sure the struct can tell these apart.
	ElectricityContract EnergyPlanContractFull `gorm:"foreignKey:EnergyPlanID"` // ToDo: make sure the struct can tell these apart.
	CreatedAt           time.Time
	UpdatedAt           time.Time
	DeletedAt           gorm.DeletedAt `gorm:"index"`
}

// Save will create if there is no record, or update if there is a record.
func (d *EnergyPlanDetail) Save() (err error) {
	err = nil
	if d.EnergyPlanID == "" {
		return fmt.Errorf("energyplandetail: save missing energyplanid")
	}
	ctx := context.Background()
	var epd EnergyPlanDetail
	if epd, err = gorm.G[EnergyPlanDetail](DB()).Where("energy_plan_id = ?", d.EnergyPlanID).First(ctx); err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = gorm.G[EnergyPlanDetail](DB()).Create(ctx, d)
		if err != nil {
			logger.Log.Errorln("unable to create energyplandetail", err)
			return
		}
	} else {
		logger.Log.Debugf("save: %+v", *d)
		logger.Log.Debugf("save: %+v", epd)
		copier.CopyWithOption(*d, epd, copier.Option{IgnoreEmpty: true, DeepCopy: true})
		if _, err = gorm.G[EnergyPlanDetail](DB()).Updates(ctx, *d); err != nil {
			return err
		}
	}
	return err
}
