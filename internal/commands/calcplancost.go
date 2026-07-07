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
	"gorm.io/gorm/clause"
)

var onethousand = decimal.NewFromInt(1000)

// CalcPlanCost uses the rollup data, and loaded plans to calculate bill
func CalcPlanCost(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("calcplancost: logging initiated with level", cmd.String("loglevel"))
	logger.Log.Debugln("calcplancost: create database", cmd.String("database"))
	entity.Init(cmd.String("database"))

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

	if endDate, err = time.Parse("2006-01-02", endDateStr); err != nil {
		logger.Log.Errorf("calcplancost: unable to parse date %s with %v", endDateStr, err)
		return
	}

	if err = gorm.G[entity.HourlyMeterData](entity.DB()).Select("MIN(record_date)").Row(context.Background()).Scan(&startDateStr); err != nil {
		logger.Log.Errorf("calcplancost: get max record time for start date failed with %v", err)
		return
	}

	if startDate, err = time.Parse("2006-01-02", startDateStr); err != nil {
		logger.Log.Errorf("calcplancost: unable to parse date %s with %v", startDateStr, err)
		return
	}

	if endDate.AddDate(-1, 0, 0).After(startDate) {
		if err = gorm.G[entity.HourlyMeterData](entity.DB()).Select("MAX(record_date)").Where("record_date < ?", endDate.AddDate(-1, 0, 0)).Row(context.Background()).Scan(&startDateStr); err != nil {
			logger.Log.Errorf("calcplancost: get max record time for start date failed with %v", err)
			return
		}

		if startDate, err = time.Parse("2006-01-02", startDateStr); err != nil {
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

	var run int

	if err = gorm.G[entity.AnalysisResult](entity.DB()).Select("COALESCE(MAX(analysis_run), 0) as run").Scan(ctx, &run); err != nil {
		logger.Log.Errorf("calcplancost: retrieve max analysis_run failed with %v", err)
		return
	}

	logger.Log.Infof("calcplancost: using start date of %s and end date of %s found %d records", startDate, endDate, len(usage))

	customerType := "RESIDENTIAL"
	if cmd.Bool("business") {
		customerType = "BUSINESS"
	}

	// entity.SetDebug()

	var plans []entity.EnergyPlan

	query := gorm.G[entity.EnergyPlan](entity.DB()).
		Table("energy_plans AS ep"). // Alias the table
		Where("ep.customer_type = ?", customerType).
		Where("ep.fuel_type = ?", "ELECTRICITY").
		Joins(clause.InnerJoin.Association("IncludedPostcodes").As("ip"), func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
			db.Omit("*") // Don't return any columns from the join
			return nil
		}).Where("ip.postcode = ?", cmd.String("postcode"))

	if len(cmd.String("plan")) > 0 {
		planFilter := cmd.String("plan") + "%"
		query = query.Where("ep.plan_id like ?", planFilter)
	}

	if cmd.Bool("cl") {
		query = query.Joins(clause.InnerJoin.Association("PlanDetail"), func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
			db.Omit("*")
			return nil
		})

		query = query.Joins(clause.InnerJoin.Association("PlanDetail.ElectricityContract"), func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
			db.Omit("*")
			return nil
		})

		query = query.Joins(clause.InnerJoin.Association("PlanDetail.ElectricityContract.ControlledLoads").As("cl"), func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
			db.Omit("*")
			return nil
		})
	} else {
		query = query.Joins(clause.InnerJoin.Association("PlanDetail"), func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
			db.Omit("*")
			return nil
		})

		query = query.Joins(clause.InnerJoin.Association("PlanDetail.ElectricityContract"), func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
			db.Omit("*")
			return nil
		})

		query = query.Joins(clause.LeftJoin.Association("PlanDetail.ElectricityContract.ControlledLoads").As("cl"), func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
			db.Omit("*")
			return nil
		}).Where("cl.id IS NULL")
	}

	if len(cmd.String("distributor")) > 0 {
		query = query.
			Where("ep.id in (?)", entity.DB().Model(&entity.Distributor{}).
				Joins("INNER JOIN plan_distributors as pd ON pd.distributor_id = distributors.id").
				Select("pd.energy_plan_id").
				Where("distributors.id = ?", cmd.String("distributor")))

		// This doesn't work, doesn't generate valid SQL
		// query = query.Joins(clause.InnerJoin.AssociationFrom("Distributors",
		// 	gorm.G[any](entity.DB()).Table("plan_distributors").Joins(clause.InnerJoin.AssociationFrom("Distributors", gorm.G[any](entity.DB()).Table("distributors")), nil)).
		// 	As("d"),
		// 	func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
		// 		db.Omit("*")
		// 		return nil
		// 	}).Where("d.id = ?", cmd.String("distributor"))

		// This doesn't work, doesn't generate the intermediate table join which is required. :-(
		// query = query.Joins(clause.InnerJoin.Association("Distributors").As("d"), func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
		// 	// db.Omit("*")
		// 	return nil
		// }).Where("d.id = ?", cmd.String("distributor"))
	}

	if plans, err = query.
		Find(ctx); err != nil {
		logger.Log.Errorf("calcplancost: selecting plans failed with %v", err)
		return
	}

	// entity.ClearDebug()

	logger.Log.Infof("calcplancost: has found %d plans for %s", len(plans), cmd.String("postcode"))

	gst, _ := decimal.NewFromString("1.10")

	for _, plan := range plans {
		solarFeedIn := decimal.Zero
		importCost := decimal.Zero
		productionFeedIn := decimal.Zero
		consumptionCost := decimal.Zero
		dailyCost := decimal.Zero
		demandCost := decimal.Zero
		discounts := []string{}
		incentives := []string{}
		eligibility := []string{}
		solarTariffArray := [7][24]entity.EnergyCalculator{}
		solarPositiveRate := false
		importTariffArray := [7][24]entity.EnergyCalculator{}
		demandTariffArray := [7][24]entity.EnergyCalculator{}
		importPositiveRate := false
		demandPositiveRate := false
		dailySupplyCharge := []SupplyCharge{}

		var epd entity.EnergyPlanDetail
		if epd, err = gorm.G[entity.EnergyPlanDetail](entity.DB()).
			Preload("ElectricityContract", nil).
			// In my case I have no controlled loads, so ignore them
			// Preload("ElectricityContract.ControlledLoads", nil).
			// Preload("ElectricityContract.ControlledLoads.SingleRate", nil).
			// Preload("ElectricityContract.ControlledLoads.TimeOfUseRates", nil).
			// Preload("ElectricityContract.ControlledLoads.TimeOfUseRates.Rates", nil).
			// Preload("ElectricityContract.ControlledLoads.TimeOfUseRates.TimeOfUses", nil).
			// Preload("ElectricityContract.ControlledLoads.TimeOfUseRates.TimeOfUses.Days", nil).
			Preload("ElectricityContract.Discounts", nil).
			Preload("ElectricityContract.Incentives", nil).
			Preload("ElectricityContract.Eligibility", nil).
			Preload("ElectricityContract.GreenPowerCharges", nil).
			Preload("ElectricityContract.GreenPowerCharges", nil).
			Preload("ElectricityContract.GreenPowerCharges.Tiers", nil).
			Preload("ElectricityContract.SolarFeedInTariffs", nil).
			Preload("ElectricityContract.SolarFeedInTariffs.SingleTariffRates", nil).
			Preload("ElectricityContract.SolarFeedInTariffs.TimeVaryingTariffs", nil).
			Preload("ElectricityContract.SolarFeedInTariffs.TimeVaryingTariffs.Rates", nil).
			Preload("ElectricityContract.SolarFeedInTariffs.TimeVaryingTariffs.TimeVariations", nil).
			Preload("ElectricityContract.SolarFeedInTariffs.TimeVaryingTariffs.TimeVariations.Days", nil).
			Preload("ElectricityContract.TariffPeriods", nil).
			Preload("ElectricityContract.TariffPeriods.BandedDailySupplyCharges", nil).
			Preload("ElectricityContract.TariffPeriods.TimeOfUseRates", nil).
			Preload("ElectricityContract.TariffPeriods.TimeOfUseRates.Rates", nil).
			Preload("ElectricityContract.TariffPeriods.TimeOfUseRates.TimeOfUses", nil).
			Preload("ElectricityContract.TariffPeriods.TimeOfUseRates.TimeOfUses.Days", nil).
			Preload("ElectricityContract.TariffPeriods.DemandCharges", nil).
			Preload("ElectricityContract.TariffPeriods.DemandCharges.Days", nil).
			Preload("ElectricityContract.TariffPeriods.SingleRate", nil).
			Preload("ElectricityContract.TariffPeriods.SingleRate.Rates", nil).
			Where("energy_plan_id = ?", plan.ID).
			First(context.Background()); err != nil {
			logger.Log.Warningf("calcplancost: selecting plan detail %s failed with %v", plan.PlanID, err)
			continue
		}
		if epd.MeteringCharges != nil {
			logger.Log.Warnf("calcplancost: plan %s %s has metering charges which are not handled", plan.PlanID, *plan.DisplayName)
		}
		if epd.ElectricityContract == nil {
			logger.Log.Errorf("calcplancost: electricty contract is nil for plan %s", plan.PlanID)
			err = fmt.Errorf("calcplancost: electricty contract is nil for plan %s", plan.PlanID)
			return
		}
		if epd.ElectricityContract.Discounts != nil {
			for _, discount := range epd.ElectricityContract.Discounts {
				discounts = append(discounts, fmt.Sprintf("%s [%s]", discount.DisplayName, discount.Description))
			}
		}
		if epd.ElectricityContract.Incentives != nil {
			for _, incentive := range epd.ElectricityContract.Incentives {
				incentives = append(incentives, fmt.Sprintf("%s [%s]", incentive.DisplayName, incentive.Description))
			}
		}
		if epd.ElectricityContract.Eligibility != nil {
			for _, eligible := range epd.ElectricityContract.Eligibility {
				eligibility = append(eligibility, fmt.Sprintf("%s [%s] (%s)", eligible.Type, eligible.Description, eligible.Information))
			}
		}

		/*
			// Green Power is an add on option, and as it is a users choice if they want it, it's excluded from the price comparison
			if epd.ElectricityContract.GreenPowerCharges != nil && len(epd.ElectricityContract.GreenPowerCharges) > 0 {
				minRate := decimal.Zero
				minAmount := decimal.Zero
				for _, gc := range epd.ElectricityContract.GreenPowerCharges {
					for _, gct := range gc.Tiers {
						if gct.Rate != nil {
							if gctr, err := decimal.NewFromString(*gct.Rate); err != nil {
								logger.Log.Errorf("calcplancost: unable to convert green power rate from %s with %v", *gct.Rate, err)
								minRate = decimal.NewFromInt(math.MaxInt32)
							} else if minRate.LessThan(gctr) {
								minRate = gctr
							}
						} else if gct.Amount != nil {
							if gctr, err := decimal.NewFromString(*gct.Amount); err != nil {
								logger.Log.Errorf("calcplancost: unable to convert green power amount from %s with %v", *gct.Amount, err)
								minAmount = decimal.NewFromInt(math.MaxInt32)
							} else if minAmount.LessThan(gctr) {
								minAmount = gctr
							}
						} else {
							logger.Log.Errorf("calcplancost: green power rate and amount missing from %s with %v", plan.PlanID, err)
							continue
						}
					}
				}

				if minRate.GreaterThan(decimal.Zero) {
					// In my case I don't want GreenPowerCharges added to my bill!
					logger.Log.Infof("calcplancost: plan %s has green power charges, skipping", plan.PlanID)
					continue
				}
			}
		*/

		if epd.ElectricityContract.SolarFeedInTariffs != nil && len(epd.ElectricityContract.SolarFeedInTariffs) > 0 {
			rateArray := [7][24][]entity.Rate{}

			for _, sfit := range epd.ElectricityContract.SolarFeedInTariffs {
				if sfit.PayerType == "RETAILER" {
					if sfit.TariffUType == "singleTariff" {
						// Warn about unhandled measurement unit not kWh, as otherwise this is all to difficult
						for _, rate := range *sfit.SingleTariffRates {
							if rate.MeasureUnit != nil && *rate.MeasureUnit != "KWH" {
								logger.Log.Warningf("calcplancost: plan %s has unrecognised MeasureUnit %s", plan.PlanID, *rate.MeasureUnit)
							}
							for day := range 7 {
								for hour := range 24 {
									rateArray[day][hour] = append(rateArray[day][hour], rate)
								}
							}
						}
					} else {
						for _, tvt := range *sfit.TimeVaryingTariffs {
							for _, tv := range tvt.TimeVariations {
								startTime := time.Now()
								endTime := time.Now()
								if startTime, err = time.Parse("15:04", tv.StartTime); err != nil {
									logger.Log.Warningf("calcplancost: plan %s has unparsable start time %s with %v", plan.PlanID, tv.StartTime, err)
								}
								if endTime, err = time.Parse("15:04", tv.EndTime); err != nil {
									logger.Log.Warningf("calcplancost: plan %s has unparsable end time %s with %v", plan.PlanID, tv.EndTime, err)
								}

								if startTime.After(endTime) {
									for hour := startTime.Hour(); hour <= 23; hour++ {
										for _, d := range tv.Days {
											day := dayStringToDayInt(d, plan.PlanID)
											rateArray[day][hour] = append(rateArray[day][hour], tvt.Rates...)
										}
									}
									for hour := 0; hour <= endTime.Hour(); hour++ {
										for _, d := range tv.Days {
											day := dayStringToDayInt(d, plan.PlanID)
											rateArray[day][hour] = append(rateArray[day][hour], tvt.Rates...)
										}
									}
								} else {
									for hour := startTime.Hour(); hour <= endTime.Hour(); hour++ {
										for _, d := range tv.Days {
											day := dayStringToDayInt(d, plan.PlanID)
											rateArray[day][hour] = append(rateArray[day][hour], tvt.Rates...)
										}
									}
								}
							}
						}
					}
				}
			}

			for day := range 7 {
				for hour := range 24 {
					solarTariffArray[day][hour] = entity.NewEnergyCalculator(rateArray[day][hour], false)
					if !solarPositiveRate {
						for _, r := range solarTariffArray[day][hour].Rates {
							if r.UnitPrice.GreaterThan(decimal.Zero) {
								solarPositiveRate = true
								break
							}
						}
					}
				}
			}

			logger.Log.Debugf("calcplancost: Plan %s Day 0 Hour 0 tariffArray %+v", *plan.DisplayName, solarTariffArray[0][0])
			logger.Log.Debugf("calcplancost: Plan %s Day 0 Hour 17 tariffArray %+v", *plan.DisplayName, solarTariffArray[0][17])
			logger.Log.Debugf("calcplancost: Plan %s Day 0 Hour 19 tariffArray %+v", *plan.DisplayName, solarTariffArray[0][19])
		}

		if epd.ElectricityContract.TariffPeriods != nil && len(epd.ElectricityContract.TariffPeriods) > 0 {
			rateArray := [7][24][]entity.Rate{}
			demandArray := [7][24][]entity.Rate{}
			importPositiveRate = true
			for _, tps := range epd.ElectricityContract.TariffPeriods {
				if tps.BandedDailySupplyCharges != nil && len(*tps.BandedDailySupplyCharges) > 0 {
					// No idea if this is right.  Will only know if a plan that uses it shows up.
					logger.Log.Warningf("calcplancost: plan %s has banded daily supply charges.  Check how it works in reality!", plan.PlanID)
					runningDate := time.Date(0, 0, 0, 0, 0, 0, 0, time.UTC)
					for _, bdsc := range *tps.BandedDailySupplyCharges {
						if amount, err := decimal.NewFromString(bdsc.UnitPrice); err != nil {
							logger.Log.Errorf("calcplancost: uable to convert %s to decimal with %v", *tps.DailySupplyCharge, err)
							dailySupplyCharge = append(dailySupplyCharge, SupplyCharge{Amount: decimal.Zero, StartMonth: 1, EndMonth: 12})
						} else {
							amount = amount.Mul(gst)
							dailySupplyCharge = append(dailySupplyCharge, SupplyCharge{Amount: amount, StartMonth: int(runningDate.Month()), EndMonth: int(runningDate.AddDate(0, 0, bdsc.Volume).Month())})
						}
						runningDate = runningDate.AddDate(0, 0, bdsc.Volume)
					}
				} else {
					if amount, err := decimal.NewFromString(*tps.DailySupplyCharge); err != nil {
						logger.Log.Errorf("calcplancost: uable to convert %s to decimal with %v", *tps.DailySupplyCharge, err)
						dailySupplyCharge = append(dailySupplyCharge, SupplyCharge{Amount: decimal.Zero, StartMonth: 1, EndMonth: 12})
					} else {
						amount = amount.Mul(gst)
						dailySupplyCharge = append(dailySupplyCharge, SupplyCharge{Amount: amount, StartMonth: 1, EndMonth: 12})
					}
				}
				switch tps.RateBlockUType {
				case "singleRate":
					if tps.SingleRate != nil {
						for _, rate := range tps.SingleRate.Rates {
							if rate.MeasureUnit != nil && *rate.MeasureUnit != "KWH" {
								logger.Log.Warningf("calcplancost: plan %s has unrecognised MeasureUnit %s", plan.PlanID, *rate.MeasureUnit)
							}
							for day := range 7 {
								for hour := range 24 {
									rateArray[day][hour] = append(rateArray[day][hour], rate)
								}
							}
						}
					} else {
						logger.Log.Errorf("calcplancost: plan %s has missing SingleRate", plan.PlanID)
					}
				case "timeOfUseRates":
					for _, tour := range *tps.TimeOfUseRates {
						for _, tou := range tour.TimeOfUses {
							// There is no nil checking as the json schema defines these as all mandatory in a TimeOfUseRates scenario.
							startTime := time.Now()
							endTime := time.Now()
							if startTime, err = time.Parse("15:04", *tou.StartTime); err != nil {
								logger.Log.Warningf("calcplancost: plan %s has unparsable start time %s with %v", plan.PlanID, *tou.StartTime, err)
							}
							if endTime, err = time.Parse("15:04", *tou.EndTime); err != nil {
								logger.Log.Warningf("calcplancost: plan %s has unparsable end time %s with %v", plan.PlanID, *tou.EndTime, err)
							}

							if startTime.After(endTime) {
								for hour := startTime.Hour(); hour <= 23; hour++ {
									for _, d := range *tou.Days {
										day := dayStringToDayInt(d, plan.PlanID)
										rateArray[day][hour] = append(rateArray[day][hour], tour.Rates...)
									}
								}
								for hour := 0; hour <= endTime.Hour(); hour++ {
									for _, d := range *tou.Days {
										day := dayStringToDayInt(d, plan.PlanID)
										rateArray[day][hour] = append(rateArray[day][hour], tour.Rates...)
									}
								}
							} else {
								for hour := startTime.Hour(); hour <= endTime.Hour(); hour++ {
									for _, d := range *tou.Days {
										day := dayStringToDayInt(d, plan.PlanID)
										rateArray[day][hour] = append(rateArray[day][hour], tour.Rates...)
									}
								}
							}
						}
					}
				}
				if tps.DemandCharges != nil && len(*tps.DemandCharges) > 0 {
					logger.Log.Debugf("calcplancost: plan %s has demand charges", plan.PlanID)
					demandPositiveRate = true
					for _, dc := range *tps.DemandCharges {
						startTime := time.Now()
						endTime := time.Now()
						if startTime, err = time.Parse("15:04", dc.StartTime); err != nil {
							logger.Log.Warningf("calcplancost: plan %s has unparsable start time %s with %v", plan.PlanID, dc.StartTime, err)
						}
						if endTime, err = time.Parse("15:04", dc.EndTime); err != nil {
							logger.Log.Warningf("calcplancost: plan %s has unparsable end time %s with %v", plan.PlanID, dc.EndTime, err)
						}

						minDemand := 0
						maxDemand := 0
						if dc.MinDemand != nil && len(*dc.MinDemand) > 0 {
							if value, err := decimal.NewFromString(*dc.MinDemand); err != nil {
								logger.Log.Errorf("calcplancost: plan %s has unparsable min demand %s with %v", plan.PlanID, *dc.MinDemand, err)
							} else {
								minDemand = int(value.Mul(onethousand).IntPart())
							}
						}
						if dc.MaxDemand != nil && len(*dc.MaxDemand) > 0 {
							if value, err := decimal.NewFromString(*dc.MaxDemand); err != nil {
								logger.Log.Errorf("calcplancost: plan %s has unparsable max demand %s with %v", plan.PlanID, *dc.MaxDemand, err)
							} else {
								maxDemand = int(value.Mul(onethousand).IntPart())
							}
						}
						volume := maxDemand - 1
						rate := entity.Rate{UnitPrice: dc.Amount, Volume: &minDemand}
						zeroRate := entity.Rate{UnitPrice: "0.00", Volume: &volume}

						if startTime.After(endTime) {
							for hour := startTime.Hour(); hour <= 23; hour++ {
								if dc.Days == nil {
									for day := range 7 {
										if len(demandArray[day][hour]) == 0 {
											demandArray[day][hour] = append(demandArray[day][hour], zeroRate)
										}
										demandArray[day][hour] = append(demandArray[day][hour], rate)
									}
								} else {
									for _, d := range *dc.Days {
										day := dayStringToDayInt(d, plan.PlanID)
										if len(demandArray[day][hour]) == 0 {
											demandArray[day][hour] = append(demandArray[day][hour], zeroRate)
										}
										demandArray[day][hour] = append(demandArray[day][hour], rate)
									}
								}
							}
							for hour := 0; hour <= endTime.Hour(); hour++ {
								if dc.Days == nil {
									for day := range 7 {
										if len(demandArray[day][hour]) == 0 {
											demandArray[day][hour] = append(demandArray[day][hour], zeroRate)
										}
										demandArray[day][hour] = append(demandArray[day][hour], rate)
									}
								} else {
									for _, d := range *dc.Days {
										day := dayStringToDayInt(d, plan.PlanID)
										if len(demandArray[day][hour]) == 0 {
											demandArray[day][hour] = append(demandArray[day][hour], zeroRate)
										}
										demandArray[day][hour] = append(demandArray[day][hour], rate)
									}
								}
							}
						} else {
							for hour := startTime.Hour(); hour <= endTime.Hour(); hour++ {
								if dc.Days == nil {
									for day := range 7 {
										if len(demandArray[day][hour]) == 0 {
											demandArray[day][hour] = append(demandArray[day][hour], zeroRate)
										}
										demandArray[day][hour] = append(demandArray[day][hour], rate)
									}
								} else {
									for _, d := range *dc.Days {
										day := dayStringToDayInt(d, plan.PlanID)
										if len(demandArray[day][hour]) == 0 {
											demandArray[day][hour] = append(demandArray[day][hour], zeroRate)
										}
										demandArray[day][hour] = append(demandArray[day][hour], rate)
									}
								}
							}
						}
					}
				}
			}

			for day := range 7 {
				for hour := range 24 {
					importTariffArray[day][hour] = entity.NewEnergyCalculator(rateArray[day][hour], true)
					if demandPositiveRate {
						demandTariffArray[day][hour] = entity.NewEnergyCalculator(demandArray[day][hour], true)
					}
				}
			}

			logger.Log.Debugf("calcplancost: Plan %s Day 0 Hour 0 tariffArray %+v", *plan.DisplayName, importTariffArray[0][0])
			logger.Log.Debugf("calcplancost: Plan %s Day 0 Hour 17 tariffArray %+v", *plan.DisplayName, importTariffArray[0][17])
			logger.Log.Debugf("calcplancost: Plan %s Day 0 Hour 19 tariffArray %+v", *plan.DisplayName, importTariffArray[0][19])
			if demandPositiveRate {
				logger.Log.Debugf("calcplancost: Plan %s Day 0 Hour 0 demandArray %+v", *plan.DisplayName, demandArray[0][0])
				logger.Log.Debugf("calcplancost: Plan %s Day 0 Hour 17 demandArray %+v", *plan.DisplayName, demandArray[0][17])
				logger.Log.Debugf("calcplancost: Plan %s Day 0 Hour 19 demandArray %+v", *plan.DisplayName, demandArray[0][19])
			}
		}

		/*
			type SolarFiTResult struct {
				RecordDate time.Time
				Value      decimal.Decimal
			}
			solarResults := []SolarFiTResult{}

			var exports []entity.HourlyMeterData
			if exports, err = gorm.G[entity.HourlyMeterData](entity.DB()).Select("record_date, SUM(exported) as exported, SUM(CASE WHEN produced > consumed THEN produced - consumed ELSE 0 END) as produced").Group("record_date").Where("record_date BETWEEN ? and ?", startDate, endDate).Find(ctx); err != nil {
				logger.Log.Errorf("calcplancost: unable to sum hourly meter data for singleTariff with %v", err)
				return
			}
			for _, export := range exports {
				value := decimal.NewFromInt(0)
				for _, rate := range *sfit.SingleTariffRates {
					value = value.Add(decimal.RequireFromString(rate.UnitPrice).Mul((decimal.NewFromInt(int64(export.Exported)).Div(onethousand))))
				}
				solarResults = append(solarResults, SolarFiTResult{RecordDate: export.RecordDate, Value: value})
			}

		*/
		// There are solar feed in tariffs, so calculate the solar feed in amount for the year.
		// Time Variations may flow over midnight, which SQL can't manage, without appropriate OR statements as shown.
		// time(record_time) between '23:00' AND '24:00' OR time(record_time) between '00:00' AND '15:59'	<-- start_time = 23:00 end_time = 15:59
		// time(record_time) between '16:00' AND '22:59'  													<-- start_time = 16:00 end_time = 22:59
		// (*epd.ElectricityContract.SolarFeedInTariffs[0].TimeVaryingTariffs)[0].Rates[0].UnitPrice
		// (*epd.ElectricityContract.SolarFeedInTariffs[0].TimeVaryingTariffs)[0].TimeVariations[0].Days[0].DayName

		/*

			SELECT
				record_date, day
				, CASE
					WHEN day IN ('MON', 'TUE', 'WED','THU','FRI','SAT','SUN') AND hour BETWEEN '23:00' AND '24:00' THEN 'OFF_PEAK'
					WHEN day IN ('MON', 'TUE', 'WED','THU','FRI','SAT','SUN') AND hour BETWEEN '00:00' AND '15:59' THEN 'OFF_PEAK'
					WHEN day IN ('MON', 'TUE', 'WED','THU','FRI','SAT','SUN') AND hour BETWEEN '16:00' AND '17:59' THEN 'SHOULDER'
					WHEN day IN ('MON', 'TUE', 'WED','THU','FRI','SAT','SUN') AND hour BETWEEN '21:00' AND '22:59' THEN 'SHOULDER'
					WHEN day IN ('MON', 'TUE', 'WED','THU','FRI','SAT','SUN') AND hour BETWEEN '18:00' AND '20:59' THEN 'PEAK'
				END as tariff
				, sum(export) as exports
				, sum(produced) as production
			FROM hourly_meter_data
			GROUP BY record_date, day, tariff

			SELECT CASE
					WHEN day = 'MON' AND hour BETWEEN ? AND ? THEN SUM(export) * ?
					WHEN day = 'TUE' AND hour BETWEEN ? AND ? THEN SUM(export) * ?
					WHEN day = 'WED' AND hour BETWEEN ? AND ? THEN SUM(export) * ?
					WHEN day = 'THU' AND hour BETWEEN ? AND ? THEN SUM(export) * ?
					WHEN day = 'FRI' AND hour BETWEEN ? AND ? THEN SUM(export) * ?
					WHEN day = 'SAT' AND hour BETWEEN ? AND ? THEN SUM(export) * ?
					WHEN day = 'SUN' AND hour BETWEEN ? AND ? THEN SUM(export) * ?
					ELSE 0
				END AS peak
			FROM hourly_meter_data
		*/

		totalExported := 0
		totalProduced := 0
		totalImported := 0
		totalConsumed := 0
		totalNetProduced := 0
		totalNetConsumed := 0
		totalDays := 0
		lastDate := time.Now()
		daySolarFeedIn := decimal.Zero
		daySolarProduction := decimal.Zero
		dayImported := decimal.Zero
		dayConsumed := decimal.Zero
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
			totalProduced += md.Produced
			totalImported += md.Imported
			totalConsumed += md.Consumed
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
			AnalysisRun:      run + 1,
			AnalysisDateTime: time.Now(),
			NumberOfDays:     totalDays,
			Imported:         convertKWHFormatted(decimal.NewFromInt(int64(totalImported))),
			Exported:         convertKWHFormatted(decimal.NewFromInt(int64(totalExported))),
			Consumed:         convertKWHFormatted(decimal.NewFromInt(int64(totalConsumed))),
			Produced:         convertKWHFormatted(decimal.NewFromInt(int64(totalProduced))),
			NetConsumed:      convertKWHFormatted(decimal.NewFromInt(int64(totalNetConsumed))),
			NetProduced:      convertKWHFormatted(decimal.NewFromInt(int64(totalNetProduced))),
			BrandName:        plan.BrandName,
			PlanID:           plan.PlanID,
			PlanName:         *plan.DisplayName,
			TotalCost:        importCost.Add(dailyCost).Sub(solarFeedIn).Add(demandCost).RoundBank(2), // .StringFixedBank(2),
			DailyCharge:      dailyCost.RoundBank(2),                                                  // StringFixedBank(2),
			DemandCharge:     demandCost.RoundBank(2),                                                 // StringFixedBank(2),
			ImportCharge:     importCost.RoundBank(2),                                                 // StringFixedBank(2),
			SolarFeedIn:      solarFeedIn.RoundBank(2),                                                // StringFixedBank(2),

			TotalCostNet:    consumptionCost.Add(dailyCost).Sub(productionFeedIn).Add(demandCost).RoundBank(2),
			ImportChargeNet: consumptionCost.RoundBank(2),
			SolarFeedInNet:  productionFeedIn.RoundBank(2),

			Discounts:  strings.Join(discounts, "\r\n"),
			Incentives: strings.Join(incentives, "\r\n"),
			Eligibilty: strings.Join(eligibility, "\r\n"),
		}
		if err = gorm.G[entity.AnalysisResult](entity.DB()).Create(ctx, &analysisResult); err != nil {
			logger.Log.Errorf("calcplancost: create analysis result failed with %v", err)
			return
		}
	}

	logger.Log.Infof("calcplancost: costed %d plans", len(plans))
	return nil
}

func dayStringToDayInt(d entity.Day, id string) int {
	day := 0
	switch d.ID {
	case `SUN`:
		day = 0
	case `MON`:
		day = 1
	case `TUE`:
		day = 2
	case `WED`:
		day = 3
	case `THU`:
		day = 4
	case `FRI`:
		day = 5
	case `SAT`:
		day = 6
	case `PUBLIC_HOLIDAY`:
		logger.Log.Warningf("calcplancost: plan %s has PUBLIC_HOLIDAY which is not handled. SUN rate overridden!", id)
	}
	return day
}

type SupplyCharge struct {
	Amount     decimal.Decimal
	StartMonth int
	EndMonth   int
}

func convertKWHFormatted(d decimal.Decimal) decimal.Decimal {
	return d.Div(onethousand) // .StringFixed(4)
}
