package commands

import (
	"context"
	"strings"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
	"github.com/urfave/cli/v3"
)

func SavePlanDetailWeb(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("saveplandetailweb: Logging initiated with level", cmd.String("loglevel"))

	providerString := strings.ToLower(cmd.String("provider"))
	planString := cmd.String("planid")
	fileName := cmd.String("output")

	if _, err = entity.GetPlan(providerString, planString, fileName); err != nil {
		logger.Log.Errorf("saveplandetailweb: getting plan failed with %v", err)
		return
	}

	return nil
}
