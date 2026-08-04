package commands

import (
	"context"
	"os"
	"strings"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
	"github.com/shopspring/decimal"
	"github.com/urfave/cli/v3"
	"gorm.io/gorm"
)

// ReportRun generates a textual report on a specific analysis run that has been made by the system.
func ReportRun(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("reportrun: logging initiated with level", cmd.String("loglevel"))
	logger.Log.Debugln("reportrun: create database", cmd.String("database"))
	if err = entity.Init(cmd.String("database")); err != nil {
		logger.Log.Errorf("reportrun: database init failed with %v", err)
		return
	}

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Errorf("reportrun: database table migration failed with %v", err)
		return
	}

	report := gorm.G[entity.AnalysisResult](entity.DB()).Where("analysis_run_id = ?", cmd.IntArg("runnumber"))

	switch cmd.String("orderby") {
	case "TotalCostIE":
		report = report.Order("total_cost_ie")
	case "TotalCostCP":
		report = report.Order("total_cost_cp")
	default:
		logger.Log.Infof("reportrun: orderby %s is not recognised, using TotalCostIE, supported are TotalCostIE, TotalCostCP", cmd.String("orderby"))
	}

	runs := []ReportRunAnalysis{}
	if err = report.Scan(ctx, &runs); err != nil {
		logger.Log.Errorf("reportrun: get runs failed with %v", err)
		return
	}

	for i := range len(runs) {
		record := []string{}
		if len(runs[i].Discounts) != 0 {
			record = append(record, "Discounts:-")
			record = append(record, runs[i].Discounts)
		}
		if len(runs[i].Incentives) != 0 {
			record = append(record, "Incentives:-")
			record = append(record, runs[i].Incentives)
		}
		if len(runs[i].Eligibilty) != 0 {
			record = append(record, "Eligibilty:-")
			record = append(record, runs[i].Eligibilty)
		}
		runs[i].Discounts = strings.Join(record, "\n")
	}

	colWidths := map[int]int{0: 20, 1: 25, 2: 50, 3: 9, 4: 9, 5: 9, 6: 9, 7: 9, 8: 9, 9: 9, 10: 9, 11: 45, 14: 200}
	table := tablewriter.NewTable(os.Stdout,
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{
				Formatting:   tw.CellFormatting{AutoWrap: tw.WrapNormal},
				ColMaxWidths: tw.CellWidth{PerColumn: colWidths},
			},
			Row: tw.CellConfig{
				Formatting:   tw.CellFormatting{AutoWrap: tw.WrapBreak},
				ColMaxWidths: tw.CellWidth{PerColumn: colWidths},
			},
		}),
	)
	table.Header([]string{"BrandName", "PlanID", "PlanName", "DailyCharge",
		"DemandCharge", "TotalCostIE", "ImportChargeIE", "SolarFeedInIE", "TotalCostCP", "ImportChargeCP", "SolarFeedInCP",
		"DiscountsIncentivesEligibilty", "PlanURL",
	})
	if err = table.Bulk(runs); err != nil {
		logger.Log.Errorf("reportrun: bulk failed with %v", err)
		return
	}
	if err = table.Render(); err != nil {
		logger.Log.Errorf("reportrun: render failed with %v", err)
		return
	}
	return
}

// ReportRunAnalysis is the columns that are needed for this report, which excludes some from the base table.
type ReportRunAnalysis struct {
	BrandName    string
	PlanID       string
	PlanName     string
	DailyCharge  decimal.Decimal
	DemandCharge decimal.Decimal

	TotalCostIE    decimal.Decimal
	ImportChargeIE decimal.Decimal
	SolarFeedInIE  decimal.Decimal

	TotalCostCP    decimal.Decimal
	ImportChargeCP decimal.Decimal
	SolarFeedInCP  decimal.Decimal

	Discounts         string
	Incentives        string `json:"-"`
	Eligibilty        string `json:"-"`
	EnergyMadeEasyURL string
}

/*

	table.Header([]string{"NumberOfDays", "NetImported", "NetExported", "NetConsumed", "NetProduced", "BrandName", "PlanID", "PlanName", "DailyCharge",
		"DemandCharge", "TotalCostIE", "ImportChargeIE", "SolarFeedInIE", "TotalCostCP", "ImportChargeCP", "SolarFeedInCP", "Discounts", "Incentives",
		"Eligibilty", "BatterySize", "BatteryReserved", "BatteryMin", "BatteryMinNet", "BatteryContributed", "DynamicContributed", "DaysWithImportCost",
		"DaysWithImportCostNet", "FedFromGrid", "FedFromGridNet",
	})

*/
