package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
	"github.com/urfave/cli/v3"
	"gorm.io/gorm"
)

// CalcPlanCost uses the rollup data, and loaded plans to calculate bill
func CalcPlanCost(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("calcplancost: logging initiated with level", cmd.String("loglevel"))
	logger.Log.Debugln("calcplancost: create database", cmd.String("database"))
	entity.Init(cmd.String("database"))

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Errorf("calcplancost: database table migration failed with %v", err)
		return
	}

	var startDate time.Time
	var endDate time.Time
	startDateStr := ""
	endDateStr := ""

	if err = gorm.G[entity.HourlyMeterData](entity.DB()).Select("MAX(record_time)").Row(context.Background()).Scan(&endDateStr); err != nil {
		logger.Log.Errorf("calcplancost: get max record time failed with %v", err)
		return
	}

	if endDate, err = time.Parse("2006-01-02 15:04", endDateStr); err != nil {
		logger.Log.Errorf("calcplancost: unable to parse date %s with %v", endDateStr, err)
		return
	}

	if err = gorm.G[entity.HourlyMeterData](entity.DB()).Select("MAX(record_time)").Where("record_time < ?", endDate.AddDate(-1, 0, 0)).Row(context.Background()).Scan(&startDateStr); err != nil {
		logger.Log.Errorf("calcplancost: get max record time failed with %v", err)
		return
	}

	if startDate, err = time.Parse("2006-01-02 15:04", startDateStr); err != nil {
		logger.Log.Errorf("calcplancost: unable to parse date %s with %v", startDateStr, err)
		return
	}

	logger.Log.Infof("use %s", startDate)

	customerType := "RESIDENTIAL"
	if cmd.Bool("business") {
		customerType = "BUSINESS"
	}

	// entity.SetDebug()

	// Gorm joins just don't work for joined tables with many child records.
	// This is the workaround.
	var plans []entity.EnergyPlan
	if plans, err = gorm.G[entity.EnergyPlan](entity.DB()).
		Where("id in (?)", entity.DB().Model(&entity.IncludedPostcode{}).
			Select("energy_plan_id").
			Where("postcode = ?", cmd.String("postcode"))).
		Where("customer_type = ? and fuel_type = ?", customerType, "ELECTRICITY").
		Where("id in (?)", entity.DB().Model(&entity.EnergyPlanDetail{}).
			Select("energy_plan_id")).
		Find(ctx); err != nil {
		logger.Log.Errorf("calcplancost: selecting plans failed with %v", err)
		return
	}

	logger.Log.Infof("calcplancost: has found %d plans for %s", len(plans), cmd.String("postcode"))

	for _, plan := range plans {
		var epd entity.EnergyPlanDetail
		if epd, err = gorm.G[entity.EnergyPlanDetail](entity.DB()).
			Preload("ElectricityContract", nil).
			// In my case I have no controlled loads, so ignore them
			// Preload("ElectricityContract.ControlledLoads", nil).
			// Preload("ElectricityContract.ControlledLoads.SingleRate", nil).
			// Preload("ElectricityContract.ControlledLoads.TimeOfUseRates", nil).
			// Preload("ElectricityContract.ControlledLoads.TimeOfUseRates.Rates", nil).
			// Preload("ElectricityContract.ControlledLoads.TimeOfUseRates.TimeOfUses", nil).
			// Preload("ElectricityContract.ControlledLoads.TimeOfUseRates.TimeOfUses.Days", nil).
			Preload("ElectricityContract.Discounts", nil).
			Preload("ElectricityContract.GreenPowerCharges", nil).
			Preload("ElectricityContract.GreenPowerCharges", nil).
			Preload("ElectricityContract.GreenPowerCharges.Tiers", nil).
			Preload("ElectricityContract.SolarFeedInTariffs", nil).
			Preload("ElectricityContract.SolarFeedInTariffs.SingleTariffRates", nil).
			Preload("ElectricityContract.SolarFeedInTariffs.TimeVaryingTariffs", nil).
			Preload("ElectricityContract.SolarFeedInTariffs.TimeVaryingTariffs.Rates", nil).
			Preload("ElectricityContract.SolarFeedInTariffs.TimeVaryingTariffs.TimeVariations", nil).
			Preload("ElectricityContract.SolarFeedInTariffs.TimeVaryingTariffs.TimeVariations.Days", nil).
			Preload("ElectricityContract.TariffPeriods", nil).
			Preload("ElectricityContract.TariffPeriods.BandedDailySupplyCharges", nil).
			Preload("ElectricityContract.TariffPeriods.TimeOfUseRates", nil).
			Preload("ElectricityContract.TariffPeriods.TimeOfUseRates.Rates", nil).
			Preload("ElectricityContract.TariffPeriods.TimeOfUseRates.TimeOfUses", nil).
			Preload("ElectricityContract.TariffPeriods.TimeOfUseRates.TimeOfUses.Days", nil).
			Preload("ElectricityContract.TariffPeriods.DemandCharges", nil).
			Preload("ElectricityContract.TariffPeriods.DemandCharges.Days", nil).
			Where("energy_plan_id = ?", plan.ID).
			First(context.Background()); err != nil {
			logger.Log.Warningf("calcplancost: selecting plan detail %s failed with %v", plan.PlanID, err)
			continue
		}
		if epd.MeteringCharges != nil {
			logger.Log.Warnf("calcplancost: plan %s %s has metering charges which are not handled", plan.PlanID, *plan.DisplayName)
		}
		if epd.ElectricityContract == nil {
			logger.Log.Errorf("calcplancost: electricty contract is nil for plan %s", plan.PlanID)
			err = fmt.Errorf("calcplancost: electricty contract is nil for plan %s", plan.PlanID)
			return
		}
		if epd.ElectricityContract.Discounts != nil {
			// How to handle discounts?
			for _, discount := range epd.ElectricityContract.Discounts {
				logger.Log.Warningf("calcplancost: plan %s has discount %s %s which is not handled in calculations", plan.PlanID, discount.DisplayName, discount.Description)
			}
		}

		if epd.ElectricityContract.GreenPowerCharges != nil && len(epd.ElectricityContract.GreenPowerCharges) > 0 {
			// In my case I don't want GreenPowerCharges added to my bill!
			logger.Log.Infof("calcplancost: plan %s has green power charges, skipping", plan.PlanID)
			continue
		}

		if epd.ElectricityContract.SolarFeedInTariffs != nil && len(epd.ElectricityContract.SolarFeedInTariffs) > 0 {
			// There are solar feed in tariffs, so calculate the solar feed in amount for the year.
			// Time Variations may flow over midnight, which SQL can't manage, without appropriate OR statements as shown.
			// time(record_time) between '23:00' AND '24:00' OR time(record_time) between '00:00' AND '15:59'	<-- start_time = 23:00 end_time = 15:59
			// time(record_time) between '16:00' AND '22:59'  													<-- start_time = 16:00 end_time = 22:59

		}

	}

	logger.Log.Infof("calcplancost: costed %d plans", len(plans))
	return nil
}
