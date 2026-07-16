package commands

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
	"github.com/shopspring/decimal"
	"github.com/urfave/cli/v3"
	"gorm.io/gorm"
)

// ModelPlanCost uses the rollup data, morphs it if requested, adds a battery and loaded plans to calculate bill
func ModelPlanCost(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("modelplancost: logging initiated with level", cmd.String("loglevel"))
	logger.Log.Debugln("modelplancost: create database", cmd.String("database"))
	entity.Init(cmd.String("database"))

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Errorf("modelplancost: database table migration failed with %v", err)
		return
	}

	var startDate time.Time
	var endDate time.Time
	startDateStr := ""
	endDateStr := ""

	if err = gorm.G[entity.HourlyMeterData](entity.DB()).Select("MAX(record_date)").Row(context.Background()).Scan(&endDateStr); err != nil {
		logger.Log.Errorf("modelplancost: get max record time for end date failed with %v", err)
		return
	}

	if endDate, err = time.Parse("2006-01-02", endDateStr); err != nil {
		logger.Log.Errorf("modelplancost: unable to parse date %s with %v", endDateStr, err)
		return
	}

	if err = gorm.G[entity.HourlyMeterData](entity.DB()).Select("MIN(record_date)").Row(context.Background()).Scan(&startDateStr); err != nil {
		logger.Log.Errorf("modelplancost: get max record time for start date failed with %v", err)
		return
	}

	if startDate, err = time.Parse("2006-01-02", startDateStr); err != nil {
		logger.Log.Errorf("modelplancost: unable to parse date %s with %v", startDateStr, err)
		return
	}

	if endDate.AddDate(-1, 0, 0).After(startDate) {
		if err = gorm.G[entity.HourlyMeterData](entity.DB()).Select("MAX(record_date)").Where("record_date < ?", endDate.AddDate(-1, 0, 0)).Row(context.Background()).Scan(&startDateStr); err != nil {
			logger.Log.Errorf("modelplancost: get max record time for start date failed with %v", err)
			return
		}

		if startDate, err = time.Parse("2006-01-02", startDateStr); err != nil {
			logger.Log.Errorf("modelplancost: unable to parse date %s with %v", startDateStr, err)
			return
		}
	}

	startDate = startDate.Add(-1 * time.Second)

	// Load the usage data
	var usage []entity.HourlyMeterData
	if usage, err = gorm.G[entity.HourlyMeterData](entity.DB()).Where("record_date BETWEEN ? AND ?", startDate, endDate).Order("record_date, hour").Find(ctx); err != nil {
		logger.Log.Errorf("modelplancost: unable to retrieve meter data %v", err)
		return
	}

	populateNet := true
	var maxConsumed int
	if err = gorm.G[entity.HourlyMeterData](entity.DB()).Select("MAX(consumed)").Row(context.Background()).Scan(&maxConsumed); err != nil {
		logger.Log.Errorf("modelplancost: get max consumed failed with %v", err)
		return
	}
	if maxConsumed == 0 {
		populateNet = false
	}

	/*
		if cmd.Bool("usemove") {
			moveRequest := cmd.StringSlice("move")
			moveAction := []MoveAction{}

			for _, request := range moveRequest {
				parts := strings.Split(request, "-")
				if len(parts) != 3 {
					logger.Log.Errorf("modelplancost: move request %s is not formatted properly hh-rem-HH, hh = hour from, rem = amount left, HH = hour to", request)
				} else {
					fromHour := 0
					watts := 0
					toHour := 0
					if fromHour, err = strconv.Atoi(parts[0]); err != nil {
						logger.Log.Errorf("modelplancost: move request %s is not formatted properly, hh (%s) is not numeric with error %v", request, parts[0], err)
						continue
					}
					if watts, err = strconv.Atoi(parts[1]); err != nil {
						logger.Log.Errorf("modelplancost: move request %s is not formatted properly, rem (%s) is not numeric with error %v", request, parts[1], err)
						continue
					}
					if toHour, err = strconv.Atoi(parts[2]); err != nil {
						logger.Log.Errorf("modelplancost: move request %s is not formatted properly, HH (%s) is not numeric with error %v", request, parts[2], err)
						continue
					}
					if fromHour < 0 || fromHour > 23 {
						logger.Log.Errorf("modelplancost: move request %s is not formatted properly, hh (%d) is not between 0 and 23 inclusive", request, fromHour)
						return fmt.Errorf("modelplancost: move request %s is not formatted properly, hh (%d) is not between 0 and 23 inclusive", request, fromHour)
					}
					if toHour < 0 || toHour > 23 {
						logger.Log.Errorf("modelplancost: move request %s is not formatted properly, HH (%d) is not between 0 and 23 inclusive", request, toHour)
						return fmt.Errorf("modelplancost: move request %s is not formatted properly, HH (%d) is not between 0 and 23 inclusive", request, toHour)
					}
					action := MoveAction{
						FromHour: fromHour,
						Watts:    watts,
						ToHour:   toHour,
					}
					moveAction = append(moveAction, action)
				}
			}
			if len(moveAction) == 0 {
				logger.Log.Errorf("modelplancost: move request %s parsing failed or not provided.  Exiting", strings.Join(moveRequest, ","))
				return
			}
			// ToDo: Implement movement code
		}
	*/
	gridTopup := cmd.Bool("batgrid")
	batteryCapacity := decimal.NewFromInt(cmd.Int64("batcap")) // .Mul(onethousand)
	batteryReserved := batteryCapacity.Div(onehundred).Mul(decimal.NewFromInt(cmd.Int64("batres")))
	batteryChargeEffiency := decimal.NewFromInt(cmd.Int64("batchg")).Div(onehundred)
	batteryDishargeEffiency := decimal.NewFromInt(cmd.Int64("batdsg")).Div(onehundred)
	maxGrid := decimal.NewFromInt(cmd.Int64("maxgrid")).Div(onethousand)
	maxExport := decimal.NewFromInt(cmd.Int64("maxexport")).Div(onethousand)
	fc := cmd.Int64("fc")
	contributeReserved := batteryCapacity //decimal.Zero
	dynamicContributed := onethousand
	useDynamic := false
	if cmd.Int64("pc") == -1 {
		contributeReserved = batteryCapacity.Div(onehundred).Mul(decimal.NewFromInt(fc))
	} else {
		dynamicContributed = decimal.NewFromInt(cmd.Int64("pc"))
		useDynamic = true
	}

	logger.Log.Debugf("modelplancost: Grid Topup %t, Battery Capacity %s, Battery Reserved %s, Max Grid %s, Max Export %s, Fixed Contrib %s, Predictive Contrib %s", gridTopup, batteryCapacity, batteryReserved, maxGrid, maxExport, contributeReserved, dynamicContributed)

	var run uint
	fixed := cmd.Int64("pc") == -1
	if run, err = entity.CreateAnalysisRun("CalcPlanCost", cmd.String("postcode"), cmd.Bool("business"), cmd.String("plan"), cmd.Bool("cl"), cmd.Bool("demand"),
		cmd.Bool("single"), cmd.String("distributor"), cmd.Int64("batcap"), cmd.Int64("batres"), cmd.Bool("batgrid"), cmd.Int64("batchg"), cmd.Int64("batdsg"),
		cmd.Int64("maxgrid"), cmd.Int64("maxexport"), fixed, cmd.Int64("fc"), cmd.Int64("pc")); err != nil {
		logger.Log.Errorf("calcplancost: create analysis run failed with %v", err)
		return
	}

	logger.Log.Infof("modelplancost: using start date of %s and end date of %s found %d records", startDate, endDate, len(usage))

	customerType := "RESIDENTIAL"
	if cmd.Bool("business") {
		customerType = "BUSINESS"
	}

	// entity.SetDebug()

	var plans []entity.EnergyPlan
	if plans, err = getPlans(customerType, cmd.String("postcode"), cmd.String("plan"), cmd.Bool("cl"), cmd.Bool("demand"), cmd.Bool("single"), cmd.String("distributor"), ctx); err != nil {
		logger.Log.Errorf("modelplancost: selecting plans failed with %v", err)
		return
	}

	// entity.ClearDebug()

	logger.Log.Infof("modelplancost: has found %d plans for %s", len(plans), cmd.String("postcode"))

	for _, plan := range plans {
		var discounts, incentives, eligibility []string
		var solarTariffArray, importTariffArray, demandTariffArray [7][24]entity.EnergyCalculator
		var solarPositiveRate, importPositiveRate, demandPositiveRate bool = false, false, false
		var dailySupplyCharge []SupplyCharge
		var cheapestRate [7]decimal.Decimal
		var bestRate [7]decimal.Decimal

		warning := false
		if discounts, incentives, eligibility, solarTariffArray, importTariffArray, demandTariffArray, dailySupplyCharge, solarPositiveRate, importPositiveRate, demandPositiveRate, cheapestRate, bestRate, warning, err = populateTariffsForPlan(plan); err != nil {
			logger.Log.Errorf("modelplancost: populateTariffsForPlan failed with %v", err)
			return
		} else if warning {
			continue
		}

		// Start with a 50% charged battery for analysis.
		batteryAvailableBase := batteryCapacity.Div(onehundred).Mul(decimal.NewFromInt(50))
		batteryAvailableNet := batteryCapacity.Div(onehundred).Mul(decimal.NewFromInt(50))
		batteryMinBase := decimal.NewFromInt(math.MaxInt32)
		batteryMinNet := decimal.NewFromInt(math.MaxInt32)
		batteryChargedBase := false
		batteryChargedNet := false
		daysWithImportCostBase := 0
		daysWithImportCostNet := 0

		solarFeedInBase, importCost, solarFeedInNet, consumptionCost, dailyCost, demandCost := decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero
		daySolarFeedInBase, daySolarFeedInNet, dayImported, dayConsumed := decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero
		totalExported, totalExportedNet, totalImported, totalNetProduced, totalNetConsumed, totalDays := 0, 0, 0, 0, 0, 0
		lastDate := time.Now()
		maxDemand := 0
		lastMonth := -1
		positiveImport := false
		importPaidBase, importPaidNet := false, false
		yesterdaysUsageBase := decimal.Zero
		todaysUsageBase := decimal.Zero
		yesterdaysUsageNet := decimal.Zero
		todaysUsageNet := decimal.Zero
		usageResetToday := false
		allowBatteryExport := false
		fedFromGrid, fedFromGridNet := false, false
		for i, br := range bestRate {
			if br.GreaterThan(cheapestRate[i]) {
				allowBatteryExport = true
			}
		}
		if !allowBatteryExport {
			logger.Log.Infof("modelplancost: plan %s does not allow solar export as it is price prohibitive", plan.PlanID)
		}

		// Now loop through each day and calculate the $.
		for _, md := range usage {
			// logger.Log.Debugf("tracking 01: %s, %d, %d, %d, %s, %s, %s, %s", md.RecordDate, md.Hour, totalImported, totalExported, dailyCost, solarFeedIn, productionFeedIn, batteryAvailableBase)

			if demandPositiveRate {
				// We have changed month.
				if int(md.RecordDate.Month()) != lastMonth {
					// A demand amount was detected in the month
					if maxDemand != 0 && positiveImport {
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

				if importPaidBase {
					daysWithImportCostBase++
				}
				if importPaidNet {
					daysWithImportCostNet++
				}

				daySolarFeedInBase = decimal.Zero
				daySolarFeedInNet = decimal.Zero
				dayImported = decimal.Zero
				dayConsumed = decimal.Zero
				positiveImport = false
				importPaidBase = false
				importPaidNet = false
				usageResetToday = false
				allowBatteryExport = bestRate[md.Day].GreaterThan(cheapestRate[md.Day])
			}
			netProduced := 0
			netConsumed := 0
			if populateNet {
				if md.Produced > md.Consumed {
					netProduced = md.Produced - md.Consumed
				} else {
					netConsumed = md.Consumed - md.Produced
				}
				totalNetProduced += netProduced
				totalNetConsumed += netConsumed
			}
			if solarPositiveRate {
				exported := decimal.NewFromInt(int64(md.Exported)).Div(onethousand) // To kWh
				processSolar(md, solarTariffArray, bestRate, maxExport, useDynamic, allowBatteryExport, batteryCapacity, batteryReserved, contributeReserved, batteryChargeEffiency, batteryDishargeEffiency, dynamicContributed, &exported, &batteryAvailableBase, yesterdaysUsageBase, &solarFeedInBase, &daySolarFeedInBase, &totalExported, &batteryChargedBase)
				if populateNet {
					exported = decimal.NewFromInt(int64(netProduced)).Div(onethousand)
					processSolar(md, solarTariffArray, bestRate, maxExport, useDynamic, allowBatteryExport, batteryCapacity, batteryReserved, contributeReserved, batteryChargeEffiency, batteryDishargeEffiency, dynamicContributed, &exported, &batteryAvailableNet, yesterdaysUsageNet, &solarFeedInNet, &daySolarFeedInNet, &totalExportedNet, &batteryChargedNet)
				}

				tariffAmount := solarTariffArray[md.Day][md.Hour].Value(decimal.Zero)
				if !usageResetToday && tariffAmount.Equal(bestRate[md.Day]) {
					yesterdaysUsageBase = todaysUsageBase
					todaysUsageBase = decimal.Zero
					yesterdaysUsageNet = todaysUsageNet
					todaysUsageNet = decimal.Zero
					usageResetToday = true
				}
			}

			if importPositiveRate {
				imported := decimal.NewFromInt(int64(md.Imported)).Div(onethousand) // To kWh
				var tariffAmount decimal.Decimal
				imported, batteryMinBase, tariffAmount, importCost = processImport(todaysUsageBase, imported, &batteryAvailableBase, batteryDishargeEffiency, batteryReserved, &batteryChargedBase, batteryMinBase, importTariffArray, md, gridTopup, batteryCapacity, cheapestRate, maxGrid, batteryChargeEffiency, importCost, &dayImported, &importPaidBase, &fedFromGrid)

				totalImported += int(imported.Mul(onethousand).IntPart()) // To Wh
				// logger.Log.Debugf("tracking 07: %s, %d, %d, %d, %s, %s, %s, %s", md.RecordDate, md.Hour, totalImported, totalExported, dailyCost, solarFeedIn, productionFeedIn, batteryAvailableBase)

				if !imported.Equal(decimal.Zero) {
					positiveImport = true
					// We have imported power, so check if this is a demand period?
					if demandPositiveRate {
						demandTariffArray[md.Day][md.Hour].Amount = decimal.NewFromInt(int64(1)).Div(onethousand)
						if demandTariffArray[md.Day][md.Hour].Value(decimal.Zero).GreaterThan(decimal.Zero) && imported.GreaterThan(decimal.NewFromInt(int64(maxDemand))) {
							maxDemand = int(imported.Mul(onethousand).IntPart()) // This is incorrect, as it is the total imported in an Hour, but we need the peak from the 2 1/2 hour periods.
							// But, that's just way to hard. And it's only likely to be an issue if the battery is to small.
							logger.Log.Infof("demand: %s, %s, %d, %d, %d, %s", plan.PlanID, md.RecordDate, md.Day, md.Hour, maxDemand, imported)
						}
					}
				}

				if populateNet {

					imported = decimal.NewFromInt(int64(netConsumed)).Div(onethousand)
					imported, batteryMinNet, tariffAmount, importCost = processImport(todaysUsageNet, imported, &batteryAvailableNet, batteryDishargeEffiency, batteryReserved, &batteryChargedNet, batteryMinNet, importTariffArray, md, gridTopup, batteryCapacity, cheapestRate, maxGrid, batteryChargeEffiency, importCost, &dayConsumed, &importPaidNet, &fedFromGridNet)

					importTariffArray[md.Day][md.Hour].Amount = imported
					consumptionCost = consumptionCost.Add(importTariffArray[md.Day][md.Hour].Value(dayConsumed))
					dayConsumed = dayConsumed.Add(importTariffArray[md.Day][md.Hour].Amount)
					if !tariffAmount.Equal(decimal.Zero) && !imported.Equal(decimal.Zero) {
						importPaidNet = true
					}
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

		// logger.Log.Debugf("modelplancost: Plan %s PlanID %s Daily Charge %s for %d days Solar Feed In %s from %d Wh Import Cost %s Production Feed In %s from net %d Wh Consumption Cost %s", *plan.DisplayName, plan.PlanID, dailyCost, totalDays, solarFeedIn, totalExported, importCost, productionFeedIn, totalProduced, consumptionCost)

		analysisResult := entity.AnalysisResult{
			AnalysisRunID: run,
			NumberOfDays:  totalDays,
			NetImported:   convertKWHFormatted(decimal.NewFromInt(int64(totalImported))),
			NetExported:   convertKWHFormatted(decimal.NewFromInt(int64(totalExported))),
			NetConsumed:   convertKWHFormatted(decimal.NewFromInt(int64(totalNetConsumed))),
			NetProduced:   convertKWHFormatted(decimal.NewFromInt(int64(totalNetProduced))),
			BrandName:     plan.BrandName,
			PlanID:        plan.PlanID,
			PlanName:      *plan.DisplayName,
			TotalCost:     importCost.Add(dailyCost).Sub(solarFeedInBase).Add(demandCost).RoundBank(2), // .StringFixedBank(2),
			DailyCharge:   dailyCost.RoundBank(2),                                                      // StringFixedBank(2),
			DemandCharge:  demandCost.RoundBank(2),                                                     // StringFixedBank(2),
			ImportCharge:  importCost.RoundBank(2),                                                     // StringFixedBank(2),
			SolarFeedIn:   solarFeedInBase.RoundBank(2),                                                // StringFixedBank(2),

			TotalCostNet:    consumptionCost.Add(dailyCost).Sub(solarFeedInNet).Add(demandCost).RoundBank(2),
			ImportChargeNet: consumptionCost.RoundBank(2),
			SolarFeedInNet:  solarFeedInNet.RoundBank(2),

			Discounts:             strings.Join(discounts, "\r\n"),
			Incentives:            strings.Join(incentives, "\r\n"),
			Eligibilty:            strings.Join(eligibility, "\r\n"),
			BatterySize:           batteryCapacity,
			BatteryReserved:       batteryReserved,
			BatteryMin:            batteryMinBase,
			BatteryMinNet:         batteryMinNet,
			BatteryContributed:    contributeReserved,
			DynamicContributed:    dynamicContributed,
			DaysWithImportCost:    daysWithImportCostBase,
			DaysWithImportCostNet: daysWithImportCostNet,
			FedFromGrid:           fedFromGrid,
			FedFromGridNet:        fedFromGridNet,
		}

		if totalNetConsumed == totalNetProduced && totalNetConsumed == 0 {
			analysisResult.TotalCostNet = decimal.Zero
			analysisResult.BatteryMinNet = decimal.Zero
		}

		if err = gorm.G[entity.AnalysisResult](entity.DB()).Create(ctx, &analysisResult); err != nil {
			logger.Log.Errorf("modelplancost: create analysis result failed with %v", err)
			return
		}
	}

	logger.Log.Infof("modelplancost: costed %d plans", len(plans))
	return nil
}

func processImport(todaysUsage decimal.Decimal, imported decimal.Decimal, batteryAvailable *decimal.Decimal, batteryDishargeEffiency decimal.Decimal,
	batteryReserved decimal.Decimal, batteryCharged *bool, batteryMin decimal.Decimal,
	importTariffArray [7][24]entity.EnergyCalculator, md entity.HourlyMeterData, gridTopup bool,
	batteryCapacity decimal.Decimal, cheapestRate [7]decimal.Decimal, maxGrid decimal.Decimal,
	batteryChargeEffiency decimal.Decimal, importCost decimal.Decimal, dayImported *decimal.Decimal, importPaid *bool, fedFromGrid *bool) (decimal.Decimal, decimal.Decimal, decimal.Decimal, decimal.Decimal) {
	todaysUsage = todaysUsage.Add(imported) // Grab all non battery charging imports
	if batteryAvailable.Sub(imported.Div(batteryDishargeEffiency)).GreaterThan(batteryReserved) {
		logger.Log.Debugf("battery: %s subtracted from battery", imported)
		*batteryAvailable = batteryAvailable.Sub(imported.Div(batteryDishargeEffiency))
		imported = decimal.Zero
	} else {
		logger.Log.Debugf("battery: %s subtracted from battery", batteryAvailable.Sub(batteryReserved))
		imported = imported.Sub(batteryAvailable.Sub(batteryReserved).Div(batteryDishargeEffiency))
		*batteryAvailable = batteryReserved
	}

	// ToDo: NTR1109341MRE1@EME doesn't appear to charge the battery.  Work out why.
	if *batteryCharged && batteryAvailable.LessThan(batteryMin) {
		batteryMin = *batteryAvailable
	}

	// ToDo: Cap the number of times a day the battery can charge to three charge attempts.
	importTariffArray[md.Day][md.Hour].Amount = decimal.NewFromInt(int64(1))
	tariffAmount := importTariffArray[md.Day][md.Hour].Value(decimal.Zero)
	if gridTopup && batteryAvailable.LessThan(batteryCapacity) && tariffAmount.Equal(cheapestRate[md.Day]) {
		logger.Log.Debugf("charge: battery at %s of capacity %s needs charging with cheapest %s and current %s at %d", batteryAvailable, batteryCapacity, cheapestRate[md.Day], importTariffArray[md.Day][md.Hour].Value(decimal.Zero), md.Hour)
		*fedFromGrid = true
		batCharge := maxGrid.Sub(imported)
		if batCharge.Add(*batteryAvailable).GreaterThan(batteryCapacity) {
			batCharge = batteryCapacity.Sub(*batteryAvailable)
			*batteryCharged = true
		}
		imported = imported.Add(batCharge)
		*batteryAvailable = batteryAvailable.Add(batCharge.Mul(batteryChargeEffiency))
		logger.Log.Debugf("charge: battery at %s of capacity %s after charging", batteryAvailable, batteryCapacity)
	}

	importTariffArray[md.Day][md.Hour].Amount = imported
	importCost = importCost.Add(importTariffArray[md.Day][md.Hour].Value(*dayImported))
	*dayImported = dayImported.Add(importTariffArray[md.Day][md.Hour].Amount)
	if !tariffAmount.Equal(decimal.Zero) && !imported.Equal(decimal.Zero) {
		*importPaid = true
	}
	return imported, batteryMin, tariffAmount, importCost
}

type MoveAction struct {
	FromHour int
	ToHour   int
	Watts    int
}

func processSolar(md entity.HourlyMeterData, solarTariffArray [7][24]entity.EnergyCalculator, bestRate [7]decimal.Decimal,
	maxExport decimal.Decimal, useDynamic bool, allowBatteryExport bool,
	batteryCapacity decimal.Decimal, batteryReserved decimal.Decimal,
	contributeReserved decimal.Decimal, batteryChargeEffiency decimal.Decimal, batteryDishargeEffiency decimal.Decimal, dynamicContributed decimal.Decimal,
	exported *decimal.Decimal, batteryAvailable *decimal.Decimal, yesterdaysUsage decimal.Decimal,
	solarFeedIn *decimal.Decimal, daySolarFeedIn *decimal.Decimal, totalExported *int,
	batteryCharged *bool) {
	logger.Log.Debugf("processSolar: RecordDate %s, RecordHour %d, Available %s, BatReserved %s, ContReserved %s", md.RecordDate, md.Hour, batteryAvailable, batteryReserved, contributeReserved)
	// Charge the battery from Solar
	if batteryAvailable.LessThan(batteryCapacity) && exported.GreaterThan(decimal.Zero) {
		if batteryAvailable.Add(exported.Mul(batteryChargeEffiency)).GreaterThan(batteryCapacity) {
			logger.Log.Debugf("processSolar: %s added to battery", batteryCapacity.Sub(*batteryAvailable))
			*exported = exported.Sub(batteryCapacity.Sub(*batteryAvailable).Div(batteryChargeEffiency))
			*batteryAvailable = batteryCapacity
			*batteryCharged = true
		} else {
			logger.Log.Debugf("processSolar: %s added to battery", exported)
			*batteryAvailable = batteryAvailable.Add(exported.Mul(batteryChargeEffiency))
			*exported = decimal.Zero
		}
	} else if exported.GreaterThan(decimal.Zero) {
		*batteryCharged = true
	}

	// Discharge the battery if economic, and enough charge, and best rate.
	solarTariffArray[md.Day][md.Hour].Amount = decimal.NewFromInt(int64(1))
	tariffAmount := solarTariffArray[md.Day][md.Hour].Value(decimal.Zero)
	dischargeLimit := contributeReserved
	if useDynamic {
		dischargeLimit = yesterdaysUsage.Mul(one.Add(dynamicContributed.Div(onehundred))).Add(batteryReserved)
	}
	if allowBatteryExport && batteryAvailable.GreaterThan(dischargeLimit) && tariffAmount.Equal(bestRate[md.Day]) {
		logger.Log.Debugf("processSolar: battery at %s of capacity %s needs discharging to %s with best %s and current %s at %d", batteryAvailable, batteryCapacity, dischargeLimit, bestRate[md.Day], solarTariffArray[md.Day][md.Hour].Value(decimal.Zero), md.Hour)
		batDischarge := maxExport.Sub(*exported)
		if batDischarge.LessThan(decimal.Zero) {
			batDischarge = decimal.Zero
		}
		if batteryAvailable.Sub(batDischarge.Div(batteryDishargeEffiency)).LessThan(dischargeLimit) {
			batDischarge = batteryAvailable.Sub(dischargeLimit).Mul(batteryDishargeEffiency)
		}
		*exported = exported.Add(batDischarge)
		*batteryAvailable = batteryAvailable.Sub(batDischarge.Div(batteryDishargeEffiency))
		logger.Log.Debugf("processSolar: battery at %s of capacity %s was discharged to %s with best %s and current %s at %d", batteryAvailable, batteryCapacity, dischargeLimit, bestRate[md.Day], solarTariffArray[md.Day][md.Hour].Value(decimal.Zero), md.Hour)
	}

	// Clip the export to the max that the grid allows.
	if exported.GreaterThan(maxExport) {
		*exported = maxExport
	}

	// Calculate the solar amount made
	solarTariffArray[md.Day][md.Hour].Amount = *exported
	*solarFeedIn = solarFeedIn.Add(solarTariffArray[md.Day][md.Hour].Value(*daySolarFeedIn))
	*daySolarFeedIn = daySolarFeedIn.Add(*exported)
	*totalExported += int(exported.Mul(onethousand).IntPart()) // To Wh
}
