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

// ReportTop generates a textual report on one or more analysis runs that has been made by the system.
func ReportTop(ctx context.Context, cmd *cli.Command) (err error) {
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

	runIDs := cmd.IntSlice("run")
	topN := cmd.IntArg("results") + 1

	sql := `WITH ranked_rows AS (
SELECT analysis_run_id, brand_name, plan_id, plan_name, daily_charge, demand_charge, total_cost_ie, import_charge_ie, solar_feed_in_ie, total_cost_cp, import_charge_cp, solar_feed_in_cp, battery_size, battery_contributed, battery_reserved, days_with_import_cost_ie, days_with_import_cost_cp, discounts, incentives, eligibilty, energy_made_easy_url
, ROW_NUMBER() OVER (PARTITION BY brand_name ORDER BY total_cost_ie ASC) AS rn
FROM analysis_results
WHERE analysis_run_id in (?)
)
SELECT analysis_run_id, brand_name, plan_id, plan_name, daily_charge, demand_charge, total_cost_ie, import_charge_ie, solar_feed_in_ie, total_cost_cp, import_charge_cp, solar_feed_in_cp, battery_size, battery_contributed, battery_reserved, days_with_import_cost_ie, days_with_import_cost_cp, discounts, incentives, eligibilty, energy_made_easy_url
FROM ranked_rows
WHERE rn < ? `
	switch cmd.String("orderby") {
	case "TotalCostIE":
		sql += "order by total_cost_ie"
	case "TotalCostCP":
		sql += "order by total_cost_cp"
	default:
		logger.Log.Infof("reportrun: orderby %s is not recognised, using TotalCostIE, supported are TotalCostIE, TotalCostCP", cmd.String("orderby"))
	}

	runs := []ReportRunTop{}
	if err = gorm.G[entity.AnalysisResult](entity.DB()).Raw(sql, runIDs, topN).Scan(ctx, &runs); err != nil {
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

	colWidths := map[int]int{0: 20, 1: 25, 2: 50, 3: 9, 4: 9, 5: 9, 6: 9, 7: 9, 8: 9, 9: 9, 10: 9, 16: 45, 17: 200}
	table := tablewriter.NewTable(os.Stdout,
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{
				Formatting:   tw.CellFormatting{AutoWrap: tw.WrapNormal},
				ColMaxWidths: tw.CellWidth{PerColumn: colWidths, Global: 9},
			},
			Row: tw.CellConfig{
				Formatting:   tw.CellFormatting{AutoWrap: tw.WrapBreak},
				ColMaxWidths: tw.CellWidth{PerColumn: colWidths, Global: 9},
			},
		}),
	)
	table.Header([]string{"BrandName", "PlanID", "PlanName", "DailyCharge",
		"DemandCharge", "TotalCostIE", "ImportChargeIE", "SolarFeedInIE", "TotalCostCP", "ImportChargeCP", "SolarFeedInCP",
		"BatterySize", "BatteryReserved", "BatteryContributed", "DaysWithImportCostIE", "DaysWithImportCostCP",
		"DiscountsIncentivesEligibilty", "PlanURL",
	})
	if err = table.Bulk(runs); err != nil {
		logger.Log.Errorf("reporttop: bulk failed with %v", err)
		return
	}
	if err = table.Render(); err != nil {
		logger.Log.Errorf("reporttop: render failed with %v", err)
		return
	}
	return
}

// ReportRunTop is the columns that are needed for this report.
type ReportRunTop struct {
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

	BatterySize          decimal.Decimal
	BatteryReserved      decimal.Decimal
	BatteryContributed   decimal.Decimal
	DaysWithImportCostIE int
	DaysWithImportCostCP int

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
