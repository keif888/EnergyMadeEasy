package commands

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
	"github.com/urfave/cli/v3"
	"gorm.io/gorm"
)

// ReportRuns generates a textual report on the analysis runs that have been made by the system.
func ReportRuns(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("reportruns: logging initiated with level", cmd.String("loglevel"))
	logger.Log.Debugln("reportruns: create database", cmd.String("database"))
	if err = entity.Init(cmd.String("database")); err != nil {
		logger.Log.Errorf("reportruns: database init failed with %v", err)
		return
	}

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Errorf("reportruns: database table migration failed with %v", err)
		return
	}

	runs := []ReportRunDetail{}
	if err = gorm.G[entity.AnalysisRun](entity.DB()).Scan(ctx, &runs); err != nil {
		logger.Log.Errorf("reportruns: get runs failed with %v", err)
		return
	}

	table := tablewriter.NewTable(os.Stdout, tablewriter.WithHeaderConfig(tw.CellConfig{
		Formatting:   tw.CellFormatting{AutoWrap: tw.WrapNormal},
		ColMaxWidths: tw.CellWidth{Global: 5},
	}))
	table.Header([]string{"ID", "AnalysisDateTime", "Type", "Postcode", "Business", "Plan", "ControlledLoad", "Demand", "SingleRate", "Distributor", "BatteryCapacity",
		"BatteryReserve", "BatteryGrid", "BatteryChargeEffiency", "BatteryDishargeEffiency", "MaxGridDraw", "MaxGridExport", "FixedOrDynamic", "FixedContributionPercent", "DynamicContribution"})
	if err = table.Bulk(runs); err != nil {
		logger.Log.Errorf("reportruns: bulk failed with %v", err)
		return
	}
	if err = table.Render(); err != nil {
		logger.Log.Errorf("reportruns: render failed with %v", err)
		return
	}
	return
}

// ReportRun is the columns that are needed for this report, which excludes some from the base table.
type ReportRunDetail struct {
	ID                       uint
	AnalysisDateTime         time.Time
	Type                     string
	Postcode                 string
	Business                 bool
	Plan                     string
	ControlledLoad           bool
	Demand                   bool
	SingleRate               bool
	Distributor              string
	BatteryCapacity          int
	BatteryReserve           int
	BatteryGrid              bool
	BatteryChargeEffiency    int
	BatteryDishargeEffiency  int
	MaxGridDraw              int
	MaxGridExport            int
	FixedOrDynamic           bool
	FixedContributionPercent int
	DynamicContribution      int
}
