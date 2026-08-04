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
	logger.Log.Infoln("loadplandetailfile: Logging initiated with level", cmd.String("loglevel"))
	logger.Log.Debugln("loadplandetailfile: Create Database", cmd.String("database"))
	if err = entity.Init(cmd.String("database")); err != nil {
		logger.Log.Errorf("loadplandetailfile: database init failed with %v", err)
		return
	}

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Errorf("loadplandetailfile: database table migration failed with %v", err)
		return
	}

	plan := entity.JSONEnergyPlanDetailV3{}
	err = plan.LoadFile(cmd.String("input"))
	if err != nil {
		logger.Log.Errorln("loadplandetailfile: unable to read file", cmd.String("input"), err)
		return
	}

	energyPlan, energyPlanDetail, err := plan.PopulateEnergyPlan()
	if err != nil {
		logger.Log.Errorf("loadplandetailfile: unable to populate plan details with %v", err)
		return
	}

	provider, err := entity.ProviderFirstOrCreate(energyPlan.Brand, energyPlan.BrandName, energyPlan.Brand)
	if err != nil {
		logger.Log.Errorf("loadplandetailfile: unable to create energy provider with %v", err)
		return
	}
	energyPlan.ProviderID = provider.ID
	if err = energyPlan.Save(); err != nil {
		logger.Log.Errorf("loadplandetailfile: plan save failed with %v", err)
		return
	}
	logger.Log.Infof("loadplandetailfile: plan for %s loaded successfully", energyPlan.PlanID)

	energyPlanDetail.EnergyPlanID = energyPlan.ID
	energyPlanDetail.LastUpdated = energyPlan.LastUpdated
	if err = energyPlanDetail.Save(); err != nil {
		logger.Log.Errorf("loadplandetailfile: plan detail save failed with %v", err)
		return
	}

	logger.Log.Infof("loadplandetailfile: plan detail for %s loaded successfully", energyPlan.PlanID)
	return nil
}
