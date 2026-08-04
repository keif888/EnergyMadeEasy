package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
	"github.com/shopspring/decimal"
	"github.com/urfave/cli/v3"
	"gorm.io/gorm"
)

// CalcPlanCost uses the rollup data, and loaded plans to calculate bill
func CalcPlanCost(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("calcplancost: logging initiated with level", cmd.String("loglevel"))
	logger.Log.Debugln("calcplancost: create database", cmd.String("database"))
	if err = entity.Init(cmd.String("database")); err != nil {
		logger.Log.Errorf("calcplancost: database initialisation failed with  %v", err)
		return
	}

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Errorf("calcplancost: database table migration failed with %v", err)
		return
	}

	var startDate time.Time
	var endDate time.Time
	startDateStr := ""
	endDateStr := ""

	if err = gorm.G[entity.HourlyMeterData](entity.DB()).Select("MAX(record_date)").Row(context.Background()).Scan(&endDateStr); err != nil {
		logger.Log.Errorf("calcplancost: get max record time for end date failed with %v", err)
		return
	}

	if endDate, err = time.Parse("2006-01-02T15:04:05Z", endDateStr); err != nil {
		logger.Log.Errorf("calcplancost: unable to parse date %s with %v", endDateStr, err)
		return
	}

	if err = gorm.G[entity.HourlyMeterData](entity.DB()).Select("MIN(record_date)").Row(context.Background()).Scan(&startDateStr); err != nil {
		logger.Log.Errorf("calcplancost: get max record time for start date failed with %v", err)
		return
	}

	if startDate, err = time.Parse("2006-01-02T15:04:05Z", startDateStr); err != nil {
		logger.Log.Errorf("calcplancost: unable to parse date %s with %v", startDateStr, err)
		return
	}

	if endDate.AddDate(-1, 0, 0).After(startDate) {
		if err = gorm.G[entity.HourlyMeterData](entity.DB()).Select("MAX(record_date)").Where("record_date < ?", endDate.AddDate(-1, 0, 0)).Row(context.Background()).Scan(&startDateStr); err != nil {
			logger.Log.Errorf("calcplancost: get max record time for start date failed with %v", err)
			return
		}

		if startDate, err = time.Parse("2006-01-02T15:04:05Z", startDateStr); err != nil {
			logger.Log.Errorf("calcplancost: unable to parse date %s with %v", startDateStr, err)
			return
		}
	}

	startDate = startDate.Add(-1 * time.Second)

	// Load the usage data
	var usage []entity.HourlyMeterData
	if usage, err = gorm.G[entity.HourlyMeterData](entity.DB()).Where("record_date BETWEEN ? AND ?", startDate, endDate).Order("record_date, hour").Find(ctx); err != nil {
		logger.Log.Errorf("calcplancost: unable to retrieve meter data %v", err)
		return
	}

	var run uint
	fixed := cmd.Int64("pc") == -1
	if run, err = entity.CreateAnalysisRun("CalcPlanCost", cmd.String("postcode"), cmd.Bool("business"), cmd.String("plan"), cmd.Bool("cl"), cmd.Bool("demand"),
		cmd.Bool("single"), cmd.String("distributor"), cmd.Int64("batcap"), cmd.Int64("batres"), cmd.Bool("batgrid"), cmd.Int64("batchg"), cmd.Int64("batdsg"),
		cmd.Int64("maxgrid"), cmd.Int64("maxexport"), fixed, cmd.Int64("fc"), cmd.Int64("pc")); err != nil {
		logger.Log.Errorf("calcplancost: create analysis run failed with %v", err)
		return
	}

	logger.Log.Infof("calcplancost: using start date of %s and end date of %s found %d records", startDate, endDate, len(usage))

	customerType := "RESIDENTIAL"
	if cmd.Bool("business") {
		customerType = "BUSINESS"
	}

	// entity.SetDebug()

	var plans []entity.EnergyPlan
	postcode := cmd.String("postcode")

	if plans, err = getPlans(customerType, postcode, cmd.String("plan"), cmd.Bool("cl"), cmd.Bool("demand"), cmd.Bool("single"), cmd.String("distributor"), ctx); err != nil {
		logger.Log.Errorf("calcplancost: selecting plans failed with %v", err)
		return
	}

	// entity.ClearDebug()

	logger.Log.Infof("calcplancost: has found %d plans for %s", len(plans), cmd.String("postcode"))

	// gst, _ := decimal.NewFromString("1.10")

	for _, plan := range plans {
		var discounts, incentives, eligibility []string
		var solarTariffArray, importTariffArray, demandTariffArray [7][24]entity.EnergyCalculator
		var solarPositiveRate, importPositiveRate, demandPositiveRate bool
		var dailySupplyCharge []SupplyCharge

		warning := false
		if discounts, incentives, eligibility, solarTariffArray, importTariffArray, demandTariffArray, dailySupplyCharge, solarPositiveRate, importPositiveRate, demandPositiveRate, _, _, warning, err = populateTariffsForPlan(plan); err != nil {
			logger.Log.Errorf("modelplancost: populateTariffsForPlan failed with %v", err)
			return
		} else if warning {
			continue
		}

		solarFeedIn, importCost, productionFeedIn, consumptionCost, dailyCost, demandCost, daySolarFeedIn, daySolarProduction, dayImported, dayConsumed := decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero
		totalExported, totalImported, totalNetProduced, totalNetConsumed, totalDays := 0, 0, 0, 0, 0
		lastDate := time.Now()
		maxDemand := 0
		lastMonth := -1
		// Now loop through each day and calculate the $.
		for _, md := range usage {
			if demandPositiveRate {
				// We have changed month.
				if int(md.RecordDate.Month()) != lastMonth {
					// A demand amount was detected in the month
					if maxDemand != 0 {
						endDemandDate := time.Date(md.RecordDate.Year(), time.Month(lastMonth+1), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
						for i := 1; i <= endDemandDate.Day(); i++ {
							workingDate := time.Date(md.RecordDate.Year(), time.Month(lastMonth), i, 0, 0, 0, 0, time.UTC)
							for j := range 24 {
								demandTariffArray[workingDate.Weekday()][j].Amount = decimal.NewFromInt(int64(maxDemand)).Div(onethousand)
								demandCost = demandCost.Add(demandTariffArray[workingDate.Weekday()][j].Value(decimal.Zero))
							}
						}
						// logger.Log.Debugf("demand: %s, %d, %s", md.RecordDate, maxDemand, demandCost)
					}
					lastMonth = int(md.RecordDate.Month())
					maxDemand = 0
				}
			}
			if md.RecordDate != lastDate {
				totalDays++
				lastDate = md.RecordDate
				for _, sc := range dailySupplyCharge {
					if int(md.RecordDate.Month()) >= sc.StartMonth && int(md.RecordDate.Month()) <= sc.EndMonth {
						dailyCost = dailyCost.Add(sc.Amount)
					}
				}
				daySolarFeedIn = decimal.Zero
				daySolarProduction = decimal.Zero
				dayImported = decimal.Zero
				dayConsumed = decimal.Zero
			}
			netProduced := 0
			netConsumed := 0
			if md.Produced > md.Consumed {
				netProduced = md.Produced - md.Consumed
			} else {
				netConsumed = md.Consumed - md.Produced
			}
			totalNetProduced += netProduced
			totalNetConsumed += netConsumed
			totalExported += md.Exported
			totalImported += md.Imported
			if solarPositiveRate {
				solarTariffArray[md.Day][md.Hour].Amount = decimal.NewFromInt(int64(md.Exported)).Div(onethousand)
				solarFeedIn = solarFeedIn.Add(solarTariffArray[md.Day][md.Hour].Value(daySolarFeedIn))
				daySolarFeedIn = daySolarFeedIn.Add(solarTariffArray[md.Day][md.Hour].Amount)
				//logger.Log.Debugf("solar: %s, %d, %d, %s, %s, %s", md.RecordDate, md.Day, md.Hour, solarTariffArray[md.Day][md.Hour].Amount, solarFeedIn, daySolarFeedIn)
				solarTariffArray[md.Day][md.Hour].Amount = decimal.NewFromInt(int64(netProduced)).Div(onethousand)
				productionFeedIn = productionFeedIn.Add(solarTariffArray[md.Day][md.Hour].Value(daySolarProduction))
				daySolarProduction = daySolarProduction.Add(solarTariffArray[md.Day][md.Hour].Amount)
			}
			if importPositiveRate {
				importTariffArray[md.Day][md.Hour].Amount = decimal.NewFromInt(int64(md.Imported)).Div(onethousand)
				importCost = importCost.Add(importTariffArray[md.Day][md.Hour].Value(dayImported))
				dayImported = dayImported.Add(importTariffArray[md.Day][md.Hour].Amount)
				importTariffArray[md.Day][md.Hour].Amount = decimal.NewFromInt(int64(netConsumed)).Div(onethousand)
				consumptionCost = consumptionCost.Add(importTariffArray[md.Day][md.Hour].Value(dayConsumed))
				dayConsumed = dayConsumed.Add(importTariffArray[md.Day][md.Hour].Amount)
			}
			if demandPositiveRate {
				demandTariffArray[md.Day][md.Hour].Amount = decimal.NewFromInt(int64(1)).Div(onethousand)
				if demandTariffArray[md.Day][md.Hour].Value(decimal.Zero).GreaterThan(decimal.Zero) && md.Demand > maxDemand {
					maxDemand = md.Demand
					logger.Log.Debugf("demand: %s, %d, %d, %d, %s", md.RecordDate, md.Day, md.Hour, maxDemand, demandCost)
				}
			}
		}

		if demandPositiveRate {
			// A demand amount was detected in the month
			if maxDemand != 0 {
				endDemandDate := time.Date(lastDate.Year(), time.Month(lastMonth+1), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
				for i := 1; i <= endDemandDate.Day(); i++ {
					workingDate := time.Date(lastDate.Year(), time.Month(lastMonth), i, 0, 0, 0, 0, time.UTC)
					for j := range 24 {
						demandTariffArray[workingDate.Weekday()][j].Amount = decimal.NewFromInt(int64(maxDemand)).Div(onethousand)
						demandCost = demandCost.Add(demandTariffArray[workingDate.Weekday()][j].Value(decimal.Zero))
					}
				}
				logger.Log.Debugf("demand: %s, %d, %s", lastDate, maxDemand, demandCost)
			}
		}

		// logger.Log.Debugf("calcplancost: Plan %s PlanID %s Daily Charge %s for %d days Solar Feed In %s from %d Wh Import Cost %s Production Feed In %s from net %d Wh Consumption Cost %s", *plan.DisplayName, plan.PlanID, dailyCost, totalDays, solarFeedIn, totalExported, importCost, productionFeedIn, totalProduced, consumptionCost)
		analysisResult := entity.AnalysisResult{
			AnalysisRunID:  run,
			NumberOfDays:   totalDays,
			NetImported:    convertKWHFormatted(decimal.NewFromInt(int64(totalImported))),
			NetExported:    convertKWHFormatted(decimal.NewFromInt(int64(totalExported))),
			NetConsumed:    convertKWHFormatted(decimal.NewFromInt(int64(totalNetConsumed))),
			NetProduced:    convertKWHFormatted(decimal.NewFromInt(int64(totalNetProduced))),
			BrandName:      plan.BrandName,
			PlanID:         plan.PlanID,
			PlanName:       *plan.DisplayName,
			TotalCostIE:    importCost.Add(dailyCost).Sub(solarFeedIn).Add(demandCost).RoundBank(2), // .StringFixedBank(2),
			DailyCharge:    dailyCost.RoundBank(2),                                                  // StringFixedBank(2),
			DemandCharge:   demandCost.RoundBank(2),                                                 // StringFixedBank(2),
			ImportChargeIE: importCost.RoundBank(2),                                                 // StringFixedBank(2),
			SolarFeedInIE:  solarFeedIn.RoundBank(2),                                                // StringFixedBank(2),

			TotalCostCP:    consumptionCost.Add(dailyCost).Sub(productionFeedIn).Add(demandCost).RoundBank(2),
			ImportChargeCP: consumptionCost.RoundBank(2),
			SolarFeedInCP:  productionFeedIn.RoundBank(2),

			Discounts:         strings.Join(discounts, "\n"),
			Incentives:        strings.Join(incentives, "\n"),
			Eligibilty:        strings.Join(eligibility, "\n"),
			EnergyMadeEasyURL: fmt.Sprintf("https://www.energymadeeasy.gov.au/plan?postcode=%s&id=%s", postcode, plan.PlanID[0:strings.Index(plan.PlanID, "@")-1]),
		}

		if totalNetConsumed == totalNetProduced && totalNetConsumed == 0 {
			analysisResult.TotalCostCP = decimal.Zero
			analysisResult.BatteryMinNet = decimal.Zero
		}

		if err = gorm.G[entity.AnalysisResult](entity.DB()).Create(ctx, &analysisResult); err != nil {
			logger.Log.Errorf("calcplancost: create analysis result failed with %v", err)
			return
		}
	}

	logger.Log.Infof("calcplancost: costed %d plans", len(plans))
	return nil
}
