package commands

import (
	"context"
	"slices"
	"strings"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
	"github.com/urfave/cli/v3"
)

func LoadPlansWeb(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("loadplansweb: Logging initiated with level", cmd.String("loglevel"))
	providerString := strings.ToLower(cmd.String("provider"))
	if !slices.Contains(entity.ProviderList, providerString) {
		logger.Log.Errorf("loadplansweb: Provider %s was not found in the provider list", cmd.String("provider"))
		return
	}

	logger.Log.Debugln("loadplansweb: Create Database", cmd.String("database"))
	entity.Init(cmd.String("database"))

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Errorf("loadplansweb: database table migration failed with %v", err)
		return
	}

	plans := entity.JSONEnergyPlans{}
	totalPages := 100
	currentPage := 1
	records := 0

	for currentPage <= totalPages {
		plans, err = entity.GetPlans(providerString, currentPage)
		if err != nil {
			logger.Log.Errorf("loadplansweb: failed to getplans %v", err)
			return
		}
		totalPages = plans.Meta.TotalPages

		energyPlans := &entity.EnergyPlans{}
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
			provider, err = entity.ProviderFirstOrCreate(plan.Brand, plan.BrandName)
			plan.ProviderID = provider.ID
			if err = plan.Save(); err != nil {
				logger.Log.Errorln("loadplansweb: unable to save plan", err)
				return
			}
			records++
		}
		logger.Log.Infof("loadplansweb: meta total records %d and processed %d records", plans.Meta.TotalRecords, records)
		currentPage++
	}

	return nil
}
