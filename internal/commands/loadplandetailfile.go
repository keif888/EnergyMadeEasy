package commands

import (
	"context"
	"strings"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
	"github.com/urfave/cli/v3"
)

func LoadPlanDetailFile(ctx context.Context, cmd *cli.Command) (err error) {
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

	plan := entity.JSONEnergyPlanDetailV3{}
	err = plan.LoadFile(cmd.String("input"))
	if err != nil {
		logger.Log.Errorln("unable to read file", cmd.String("input"), err)
		return
	}

	logger.Log.Debugf("Parsed Plan: %s %s %s\n", plan.Data.PlanID, plan.Data.BrandName, *plan.Data.DisplayName)

	energyPlan, energyPlanDetail, err := plan.PopulateEnergyPlan()
	if err != nil {
		logger.Log.Errorln("unable to populate plan details", err)
		return
	}

	provider, err := entity.ProviderFirstOrCreate(energyPlan.Brand, energyPlan.BrandName)
	energyPlan.ProviderID = provider.ID
	if err = energyPlan.Save(); err != nil {
		logger.Log.Error(err)
		return
	}
	logger.Log.Infof("plan for %s loaded successfully", energyPlan.PlanID)

	energyPlanDetail.EnergyPlanID = energyPlan.ID
	energyPlanDetail.LastUpdated = energyPlan.LastUpdated
	if err = energyPlanDetail.Save(); err != nil {
		logger.Log.Error(err)
		return
	}

	logger.Log.Infof("plan detail for %s loaded successfully", energyPlan.PlanID)
	return nil
}
