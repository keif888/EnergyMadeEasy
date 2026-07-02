package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"

	"gorm.io/gorm"
)

func main() {
	logger.Init("debug")
	logger.Log.Debugln("Create Database")
	entity.Init("eme.DB")
	if err := entity.MigrateDatabase(); err != nil {
		logger.Log.Error(err)
		return
	}

	// createStructure(DB, &entity.BandedDailySupplyCharge{})
	// createStructure(DB, &entity.ControlledLoad{})
	// createStructure(DB, &entity.Day{})
	// createStructure(DB, &entity.DemandCharge{})
	// createStructure(DB, &entity.Discount{})
	// createStructure(DB, &entity.Distributor{})
	// createStructure(DB, &entity.EligibilityRule{})
	// createStructure(DB, &entity.EnergyPlan{})
	// createStructure(DB, &entity.EnergyPlanContractFull{})
	// createStructure(DB, &entity.EnergyPlanDetail{})
	// createStructure(DB, &entity.Fee{})
	// createStructure(DB, &entity.GreenPowerCharge{})
	// createStructure(DB, &entity.Incentive{})
	// createStructure(DB, &entity.MeteringCharge{})
	// createStructure(DB, &entity.PaymentOption{})
	// createStructure(DB, &entity.PlanDistributor{})
	// createStructure(DB, &entity.IncludedPostcode{})
	// createStructure(DB, &entity.ExcludedPostcode{})
	// createStructure(DB, &entity.Provider{})
	// createStructure(DB, &entity.Rate{})
	// createStructure(DB, &entity.SingleRate{})
	// createStructure(DB, &entity.SolarFeedInTariff{})
	// createStructure(DB, &entity.TariffPeriod{})
	// createStructure(DB, &entity.Tier{})
	// createStructure(DB, &entity.TimeOfUse{})
	// createStructure(DB, &entity.TimeOfUseRate{})
	// createStructure(DB, &entity.TimeVariation{})
	// createStructure(DB, &entity.TimeVaryingTariff{})

	logger.Log.Debugln("Add Alinta")
	ctx := context.Background()
	// result := gorm.WithResult()
	provider, err := gorm.G[entity.Provider](entity.DB()).Where("provider_brand_id = ?", "alinta").First(ctx)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Log.Errorln("get alinta failed")
		logger.Log.Errorln(err.Error())
		return
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		alinta := entity.Provider{
			ProviderBrandID: "alinta",
			ProviderBrand:   "alinta",
			ProviderName:    "Alinta Energy",
		}
		err = gorm.G[entity.Provider](entity.DB()).Create(ctx, &alinta)
		if err != nil {
			logger.Log.Errorln("insert to provider failed")
			logger.Log.Errorln(err.Error())
			return
		}
		provider = alinta
	}

	logger.Log.Debugln(provider)

	plan := entity.JSONEnergyPlanDetailV3{}
	err = plan.LoadFile("internal/entity/testdata/alinta_tou_demand_cl.json")
	if err != nil {
		logger.Log.Errorln("unable to read file", err)
		return
	}

	fmt.Printf("Parsed Plan: %s %s %s\n", plan.Data.PlanID, plan.Data.BrandName, *plan.Data.DisplayName)

	energyPlan, energyPlanDetail, err := plan.PopulateEnergyPlan()
	if err != nil {
		logger.Log.Errorln("unable to populate plan details", err)
		return
	}

	energyPlan.ProviderID = provider.ID
	if err = energyPlan.Save(); err != nil {
		logger.Log.Error(err)
		return
	}
	entity.SetDebug()
	energyPlanDetail.EnergyPlanID = energyPlan.ID
	if err = energyPlanDetail.Save(); err != nil {
		logger.Log.Error(err)
		return
	}

	/*
		ep, err := gorm.G[entity.EnergyPlan](entity.DB()).Where("plan_id = ?", energyPlan.PlanID).First(ctx)
		if err != nil {
			logger.Log.Errorln("unable to find plan", err)
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = gorm.G[entity.EnergyPlan](entity.DB()).Create(ctx, energyPlan)
			if err != nil {
				logger.Log.Errorln("unable to create plan", err)
				return
			}
			energyPlanDetail.EnergyPlanID = energyPlan.ID
			err = gorm.G[entity.EnergyPlanDetail](entity.DB()).Create(ctx, energyPlanDetail)
			if err != nil {
				logger.Log.Errorln("unable to create plan detail", err)
				return
			}
		} else {
			energyPlan.ID = ep.ID
			energyPlanDetail.EnergyPlanID = energyPlan.ID
			rows, err := gorm.G[entity.EnergyPlan](entity.DB()).Updates(ctx, *energyPlan)
			if err != nil {
				logger.Log.Errorln("unable to update plan", err)
				return
			}
			logger.Log.Debugln("updated ", rows, " rows on update plan")
			rows, err = gorm.G[entity.EnergyPlanDetail](entity.DB()).Updates(ctx, *energyPlanDetail)
			if err != nil {
				logger.Log.Errorln("unable to update plan detail", err)
				return
			}
			logger.Log.Debugln("updated ", rows, " rows on update plan detail")
		}
	*/
}

// func createStructure(DB *gorm.DB, table interface{}) {
// 	if err := DB.AutoMigrate(table); err != nil {
// 		logger.Log.Errorln("create of table failed ", reflect.TypeOf(table).Name())
// 		logger.Log.Errorln(err.Error())
// 		os.Exit(1)
// 	}
// }

/*
func populateEnergyPlanFromJsonStruct(plan *entity.JSONEnergyPlanDetailV3, energyPlan *entity.EnergyPlan, energyPlanDetail *entity.EnergyPlanDetail) (existed bool, err error) {
	ctx := context.Background()
	existed = false

	err = deepcopier.Copy(plan.Data).To(&energyPlan)
	if err != nil {
		logger.Log.Errorln("unable to deepcopy plan", err)
		return existed, err
	}

	onDBPlan, err := gorm.G[entity.EnergyPlan](DB.Debug()).Where("plan_id = ?", energyPlan.PlanID).First(ctx)
	if err != nil {
		logger.Log.Errorln("unable to find plan", err)
		return existed, err
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		energyPlan.ID = onDBPlan.ID
		energyPlanDetail.EnergyPlanID = onDBPlan.ID
		existed = true
	}
	// Load up the distributors
	for _, distributor := range plan.Data.Geography.Distributors {
		DBDist, err := gorm.G[entity.Distributor](DB.Debug()).Where("distributor_name = ?", distributor).First(ctx)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			DBDist = entity.Distributor{DistributorName: distributor}
		}
		energyPlan.Distributors = append(energyPlan.Distributors, DBDist)
	}
	// Load up the Included Postcodes
	if plan.Data.Geography.IncludedPostcodes != nil {
		for _, postcode := range *plan.Data.Geography.IncludedPostcodes {
			energyPlan.IncludedPostcodes = append(energyPlan.IncludedPostcodes, entity.IncludedPostcode{Postcode: postcode})
		}
	}
	// Load up the Excluded Postcodes
	if plan.Data.Geography.ExcludedPostcodes != nil {
		for _, postcode := range *plan.Data.Geography.ExcludedPostcodes {
			energyPlan.ExcludedPostcodes = append(energyPlan.ExcludedPostcodes, entity.ExcludedPostcode{Postcode: postcode})
		}
	}

	// Load up everything else!

	return existed, nil
}
*/
