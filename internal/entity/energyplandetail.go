package entity

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/keif888/eme/internal/logger"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type EnergyPlanDetail struct {
	EnergyPlanID        string                  `gorm:"primaryKey;autoIncrement:false"`
	MeteringCharges     []MeteringCharge        `gorm:"foreignKey:EnergyPlanID"`
	GasContract         *EnergyPlanContractFull `gorm:"polymorphicType:ContractType;polymorphicId:EnergyPlanID;polymorphicValue:Gas"`
	ElectricityContract *EnergyPlanContractFull `gorm:"polymorphicType:ContractType;polymorphicId:EnergyPlanID;polymorphicValue:Electricity"`
	LastUpdated         time.Time
	HasControlledLoad   bool
	HasDemand           bool
	HasSingleRate       bool
	CreatedAt           time.Time
	UpdatedAt           time.Time
	// DeletedAt           gorm.DeletedAt `gorm:"index"`
}

// Save will create if there is no record, or update if there is a record.
func (d *EnergyPlanDetail) Save() (err error) {
	err = nil
	if d.EnergyPlanID == "" {
		return fmt.Errorf("energyplandetail: save missing energyplanid")
	}

	if d.ElectricityContract != nil {
		d.HasControlledLoad = false
		d.HasDemand = false
		d.HasSingleRate = false
		if len(d.ElectricityContract.ControlledLoads) > 0 {
			d.HasControlledLoad = true
		}
		for _, tariff := range d.ElectricityContract.TariffPeriods {
			if tariff.DemandCharges != nil && len(*tariff.DemandCharges) > 0 {
				d.HasDemand = true
			}
			if tariff.SingleRate != nil {
				d.HasSingleRate = true
			}
		}
	} else {
		d.HasControlledLoad = false
		d.HasDemand = false
		d.HasSingleRate = false
	}

	ctx := context.Background()
	var epd EnergyPlanDetail
	if epd, err = gorm.G[EnergyPlanDetail](DB()).Where("energy_plan_id = ?", d.EnergyPlanID).First(ctx); err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = gorm.G[EnergyPlanDetail](DB()).Create(ctx, d)
		if err != nil {
			logger.Log.Errorln("save: unable to create energyplandetail", err)
			return
		}
	} else {
		if d.LastUpdated.Sub(epd.LastUpdated) > 0 {
			// We have an updated record and need to "save" it.  But update bombs out with reflect issue on a child table somewhere
			// So, delete the existing record and child records, then create it again
			if _, err = gorm.G[EnergyPlanDetail](DB()).Select(clause.Associations).Where("energy_plan_id = ?", d.EnergyPlanID).Delete(ctx); err != nil {
				logger.Log.Errorln("save: unable to delete existing energy_plan_detail", d.EnergyPlanID, err)
				return err
			} else if _, err = gorm.G[EnergyPlanContractFull](DB()).Select(clause.Associations).Where("energy_plan_id = ?", d.EnergyPlanID).Delete(ctx); err != nil {
				logger.Log.Errorln("save: unable to delete existing energy_plan_contract_full", d.EnergyPlanID, err)
				return err
			}
			if err = gorm.G[EnergyPlanDetail](DB()).Create(ctx, d); err != nil {
				logger.Log.Errorln("save: unable to create (as update) energyplandetail", err)
				return
			}

		} else {
			logger.Log.Debugf("save: no update performed as the LastUpdated was not later, %s not > %s", d.LastUpdated, epd.LastUpdated)
		}
	}
	return err
}
