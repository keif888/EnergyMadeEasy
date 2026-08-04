package commands

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
	"github.com/urfave/cli/v3"
	"gorm.io/gorm"
)

func LoadPlansWeb(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("loadplansweb: Logging initiated with level", cmd.String("loglevel"))

	logger.Log.Debugln("loadplansweb: Create Database", cmd.String("database"))
	if err = entity.Init(cmd.String("database")); err != nil {
		logger.Log.Errorf("loadplansweb: database init failed with %v", err)
		return
	}

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Errorf("loadplansweb: database table migration failed with %v", err)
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
			if err = loadPlansForProvider(ctx, provider.ProviderBrand, provider.CRDBrand, cmd); err != nil {
				logger.Log.Errorf("loadplansweb: unable to get plans for provider %s with %v", provider.ID, err)
				return
			}
		}
	} else {
		err = loadPlansForProvider(ctx, providerString, providerString, cmd)
	}

	return
}

func loadPlansForProvider(ctx context.Context, brand string, providerString string, cmd *cli.Command) (err error) {
	if !slices.Contains(entity.ProviderList, providerString) {
		logger.Log.Errorf("loadplansweb: Provider %s was not found in the provider list", cmd.String("provider"))
		return fmt.Errorf("loadplansweb: Provider %s was not found in the provider list", cmd.String("provider"))
	}

	logger.Log.Infof("loadplansweb: fetching plans for provider %s", providerString)

	plans := entity.JSONEnergyPlans{}
	totalPages := 100
	currentPage := 1
	records := 0
	receivedPlans := make(map[string]entity.EnergyPlanReceived)

	for currentPage <= totalPages {
		plans, err = entity.GetPlans(providerString, currentPage)
		if err != nil {
			logger.Log.Errorf("loadplansweb: failed to getplans %v", err)
			return
		}
		totalPages = plans.Meta.TotalPages

		var energyPlans *entity.EnergyPlans
		energyPlans, err = plans.PopulateEnergyPlans()
		if err != nil {
			logger.Log.Errorln("loadplansweb: unable to populate plans", err)
			return
		}
		if energyPlans == nil {
			logger.Log.Infof("loadplansweb: meta total records %d and processed %d records", plans.Meta.TotalRecords, 0)
			return
		}

		provider := entity.Provider{}
		for _, plan := range *energyPlans {
			provider, err = entity.ProviderFirstOrCreate(plan.Brand, plan.BrandName, providerString)
			if err != nil {
				logger.Log.Errorf("loadplansweb: unable to create provider with %v", err)
				return
			}
			plan.ProviderID = provider.ID
			if err = plan.Save(); err != nil {
				logger.Log.Errorf("loadplansweb: unable to save plan with %v", err)
				return
			}
			receivedPlans[plan.PlanID] = entity.EnergyPlanReceived{PlanID: plan.PlanID}
			records++
		}
		logger.Log.Infof("loadplansweb: meta total records %d and processed %d records", plans.Meta.TotalRecords, records)
		currentPage++
	}

	// Now invalidate all the plans that were not returned.
	validToDate := time.Now()
	if _, err = gorm.G[entity.EnergyPlanReceived](entity.DB()).Where("plan_id IS NOT NULL").Delete(ctx); err != nil {
		logger.Log.Errorf("loadplansweb: unable to clear plans received with %v", err)
		return
	}

	epr := slices.Collect(maps.Values(receivedPlans))
	if err = gorm.G[entity.EnergyPlanReceived](entity.DB()).CreateInBatches(ctx, &epr, 400); err != nil {
		logger.Log.Errorf("loadplansweb: unable to populate plans received with %v", err)
		return
	}

	if _, err = gorm.G[entity.EnergyPlans](entity.DB()).
		Where("brand = ?", brand).
		Where("effective_to IS NULL").
		Where("plan_id NOT IN (SELECT plan_id FROM energy_plan_receiveds)").
		Update(ctx, "effective_to", validToDate); err != nil {
		logger.Log.Errorf("loadplansweb: unable to invalidate plans not received with %v", err)
		return
	}

	if _, err = gorm.G[entity.EnergyPlanReceived](entity.DB()).Where("plan_id IS NOT NULL").Delete(ctx); err != nil {
		logger.Log.Errorf("loadplansweb: unable to clear plans received with %v", err)
		return
	}
	return nil
}
