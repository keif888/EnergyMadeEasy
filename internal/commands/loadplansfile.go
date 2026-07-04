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
	logger.Log.Infoln("Logging initiated with level", cmd.String("loglevel"))
	logger.Log.Debugln("Create Database", cmd.String("database"))
	entity.Init(cmd.String("database"))

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Error(err)
		return
	}

	plans := entity.JSONEnergyPlans{}
	err = plans.LoadFile(cmd.String("input"))
	if err != nil {
		logger.Log.Errorln("unable to read file", cmd.String("input"), err)
		return
	}

	logger.Log.Debugf("Parsed Plans: %d\n", plans.Meta.TotalRecords)

	energyPlans, err := plans.PopulateEnergyPlans()
	if err != nil {
		logger.Log.Errorln("unable to populate plans", err)
		return
	}
	if energyPlans == nil {
		logger.Log.Infof("loadplans: meta total records %d and processed %d records", plans.Meta.TotalRecords, 0)
		return
	}

	provider := entity.Provider{}
	records := 0
	for _, plan := range *energyPlans {
		provider, err = entity.ProviderFirstOrCreate(plan.Brand, plan.BrandName)
		plan.ProviderID = provider.ID
		if err = plan.Save(); err != nil {
			logger.Log.Error(err)
			return
		}
		records++
	}
	logger.Log.Infof("loadplans: meta total records %d and processed %d records", plans.Meta.TotalRecords, records)
	return nil
}
