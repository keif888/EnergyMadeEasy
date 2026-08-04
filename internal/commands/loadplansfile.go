package commands

import (
	"context"
	"strings"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
	"github.com/urfave/cli/v3"
)

func LoadPlansFile(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("loadplansfile: Logging initiated with level", cmd.String("loglevel"))
	logger.Log.Debugln("loadplansfile: Create Database", cmd.String("database"))
	if err = entity.Init(cmd.String("database")); err != nil {
		logger.Log.Errorf("loadplansfile: database init failed with %v", err)
		return
	}

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Errorf("loadplansfile: database table migration failed with %v", err)
		return
	}

	plans := entity.JSONEnergyPlans{}
	err = plans.LoadFile(cmd.String("input"))
	if err != nil {
		logger.Log.Errorln("loadplansfile: unable to read file", cmd.String("input"), err)
		return
	}

	logger.Log.Debugf("loadplansfile: Parsed Plans: %d\n", plans.Meta.TotalRecords)

	energyPlans, err := plans.PopulateEnergyPlans()
	if err != nil {
		logger.Log.Errorln("loadplansfile: unable to populate plans", err)
		return
	}
	if energyPlans == nil {
		logger.Log.Infof("loadplansfile: meta total records %d and processed %d records", plans.Meta.TotalRecords, 0)
		return
	}

	provider := entity.Provider{}
	records := 0
	for _, plan := range *energyPlans {
		provider, err = entity.ProviderFirstOrCreate(plan.Brand, plan.BrandName, plan.BrandName)
		if err != nil {
			logger.Log.Errorf("loadplansfile: unable to create provider with %v", err)
			return
		}
		plan.ProviderID = provider.ID
		if err = plan.Save(); err != nil {
			logger.Log.Errorf("loadplansfile: unable to save plan with %v", err)
			return
		}
		records++
	}
	logger.Log.Infof("loadplansfile: meta total records %d and processed %d records", plans.Meta.TotalRecords, records)
	return nil
}
