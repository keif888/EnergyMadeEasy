package commands

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
	"github.com/urfave/cli/v3"
	"gorm.io/gorm"
)

func LoadPlanDetailWeb(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("loadplandetailweb: Logging initiated with level", cmd.String("loglevel"))

	logger.Log.Debugln("loadplandetailweb: Create Database", cmd.String("database"))
	if err = entity.Init(cmd.String("database")); err != nil {
		logger.Log.Errorf("loadplandetailweb: database init failed with %v", err)
		return
	}

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Errorf("loadplandetailweb: database table migration failed with %v", err)
		return
	}

	providerString := strings.ToLower(cmd.String("provider"))

	if len(providerString) == 0 {
		var providers []entity.Provider
		if providers, err = gorm.G[entity.Provider](entity.DB()).Where("provider_name <> ''").Find(ctx); err != nil {
			logger.Log.Errorf("loadplansweb: unable to get previously used providers with %v", err)
			return
		}
		for _, provider := range providers {
			if err = loadPlanDetailForProvider(ctx, provider.ProviderBrand, provider.CRDBrand, cmd); err != nil {
				logger.Log.Errorf("loadplansweb: unable to get plans for provider %s with %v", provider.ID, err)
				return
			}
		}
	} else {
		if err = loadPlanDetailForProvider(ctx, providerString, providerString, cmd); err != nil {
			logger.Log.Errorf("loadplansweb: unable to get plans for provider %s with %v", providerString, err)
			return
		}
	}

	return nil
}

func loadPlanDetailForProvider(ctx context.Context, brand string, providerString string, cmd *cli.Command) (err error) {
	if !slices.Contains(entity.ProviderList, providerString) {
		logger.Log.Errorf("loadplandetailweb: Provider %s was not found in the provider list", cmd.String("provider"))
		return
	}

	logger.Log.Infof("loadplandetailweb: fetching plan details for provider %s", providerString)

	customerType := "RESIDENTIAL"
	if cmd.Bool("business") {
		customerType = "BUSINESS"
	}
	// Gorm joins just don't work for joined tables with many child records.
	// This is the workaround.
	var plans []entity.EnergyPlan
	if plans, err = gorm.G[entity.EnergyPlan](entity.DB()).
		Where("id in (?)", entity.DB().Model(&entity.IncludedPostcode{}).
			Select("energy_plan_id").
			Where("postcode = ?", cmd.String("postcode"))).
		Where("brand = ?", brand).
		Where("customer_type = ?", customerType).
		Where("effective_to IS NULL OR effective_to > ?", time.Now()).
		Find(ctx); err != nil {
		logger.Log.Errorf("loadplandetailweb: selecting plans failed with %v", err)
		return
	}

	logger.Log.Infof("loadplandetailweb: has found %d plans for %s", len(plans), providerString)

	for _, plan := range plans {
		logger.Log.Infof("loadplandetailweb: loading %s %s", plan.PlanID, *plan.DisplayName)
		var planDetail entity.JSONEnergyPlanDetailV3
		if planDetail, err = entity.GetPlan(providerString, plan.PlanID, ""); err != nil {
			logger.Log.Errorf("loadplandetailweb: getting plans failed with %v", err)
			continue
		}

		var energyPlan *entity.EnergyPlan
		var energyPlanDetail *entity.EnergyPlanDetail
		energyPlan, energyPlanDetail, err = planDetail.PopulateEnergyPlan()
		if err != nil {
			logger.Log.Errorf("loadplandetailweb: unable to populate plan details with %v", err)
			return
		}

		var provider entity.Provider
		provider, err = entity.ProviderFirstOrCreate(energyPlan.Brand, energyPlan.BrandName, providerString)
		if err != nil {
			logger.Log.Errorf("loadplandetailweb: unable to create provider with %v", err)
			return
		}
		energyPlan.ProviderID = provider.ID
		if err = energyPlan.Save(); err != nil {
			logger.Log.Errorf("loadplandetailweb: unable to save energy plan with %v", err)
			return
		}

		energyPlanDetail.EnergyPlanID = energyPlan.ID
		energyPlanDetail.LastUpdated = energyPlan.LastUpdated
		if err = energyPlanDetail.Save(); err != nil {
			logger.Log.Errorf("loadplandetailweb: unable to save energy plan detail with %v", err)
			return
		}
	}
	return nil
}
