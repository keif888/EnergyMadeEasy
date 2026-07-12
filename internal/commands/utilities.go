package commands

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var tenthousand = decimal.NewFromInt(10000)
var onethousand = decimal.NewFromInt(1000)
var onehundred = decimal.NewFromInt(100)

// var ten = decimal.NewFromInt(10)
var one = decimal.NewFromInt(1)
var gst, _ = decimal.NewFromString("1.10")

type SupplyCharge struct {
	Amount     decimal.Decimal
	StartMonth int
	EndMonth   int
}

func convertKWHFormatted(d decimal.Decimal) decimal.Decimal {
	return d.Div(onethousand) // .StringFixed(4)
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

func getPlans(customerType string, postcode string, plan string, controlledLoad bool, demand bool, singleRate bool, distributor string, ctx context.Context) (plans []entity.EnergyPlan, err error) {
	logger.Log.Infof("getPlans: type %s, postcode %s, plan %s, cl %t, demand %t, sr %t, dist %s", customerType, postcode, plan, controlledLoad, demand, singleRate, distributor)
	query := gorm.G[entity.EnergyPlan](entity.DB().Debug()).
		Table("energy_plans AS ep"). // Alias the table
		Where("ep.customer_type = ?", customerType).
		Where("ep.fuel_type = ?", "ELECTRICITY").
		Where("ep.effective_to IS NULL OR ep.effective_to > ?", time.Now()).
		Joins(clause.InnerJoin.Association("IncludedPostcodes").As("ip"), func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
			db.Omit("*") // Don't return any columns from the join
			return nil
		}).Where("ip.postcode = ?", postcode)

	if len(plan) > 0 {
		planFilter := plan + "%"
		query = query.Where("ep.plan_id like ?", planFilter)
	}

	query = query.Joins(clause.InnerJoin.Association("PlanDetail"), func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
		db.Omit("*")
		return nil
	})

	query = query.Joins(clause.InnerJoin.Association("PlanDetail.ElectricityContract"), func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
		db.Omit("*")
		return nil
	})

	query = query.Where("PlanDetail.has_controlled_load = ?", controlledLoad)
	query = query.Where("PlanDetail.has_demand = ?", demand)
	query = query.Where("PlanDetail.has_single_rate = ?", singleRate)

	// if controlledLoad {
	// 	query = query.Joins(clause.InnerJoin.Association("PlanDetail.ElectricityContract.ControlledLoads").As("cl"), func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
	// 		db.Omit("*")
	// 		return nil
	// 	})
	// } else {
	// 	query = query.Joins(clause.LeftJoin.Association("PlanDetail.ElectricityContract.ControlledLoads").As("cl"), func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
	// 		db.Omit("*")
	// 		return nil
	// 	}).Where("cl.id IS NULL")
	// }

	// if demand {
	// 	// Gorm Generics can't InnerJoin to many2many.  So fall back to traditional
	// 	query = query.
	// 		Where("ep.id IN (?)", entity.DB().Model(&entity.TariffPeriod{}).
	// 			Joins("INNER JOIN plancontract_tariffperiods AS pctp ON pctp.tariff_period_id = tariff_periods.id").
	// 			Joins("INNER JOIN demand_charges AS dc ON tariff_periods.id = dc.tariff_period_id").
	// 			Select("pctp.energy_plan_contract_full_id"))
	// } else {
	// 	// Gorm Generics can't InnerJoin to many2many.  So fall back to traditional
	// 	query = query.
	// 		Where("ep.id NOT IN (?)", entity.DB().Model(&entity.TariffPeriod{}).
	// 			Joins("INNER JOIN plancontract_tariffperiods AS pctp ON pctp.tariff_period_id = tariff_periods.id").
	// 			Joins("INNER JOIN demand_charges AS dc ON tariff_periods.id = dc.tariff_period_id").
	// 			Select("pctp.energy_plan_contract_full_id"))
	// }

	// if singleRate {
	// 	query = query.
	// 		Where("ep.id IN (?)", entity.DB().Model(&entity.TariffPeriod{}).
	// 			Joins("INNER JOIN plancontract_tariffperiods AS pctp ON pctp.tariff_period_id = tariff_periods.id").
	// 			Joins("INNER JOIN single_rates AS sr ON tariff_periods.id = sr.rate_source_id").
	// 			Select("pctp.energy_plan_contract_full_id"))
	// } else {
	// 	query = query.
	// 		Where("ep.id NOT IN (?)", entity.DB().Model(&entity.TariffPeriod{}).
	// 			Joins("INNER JOIN plancontract_tariffperiods AS pctp ON pctp.tariff_period_id = tariff_periods.id").
	// 			Joins("INNER JOIN single_rates AS sr ON tariff_periods.id = sr.rate_source_id").
	// 			Select("pctp.energy_plan_contract_full_id"))
	// }

	if len(distributor) > 0 {
		// Why aren't we using gorm generics here?  Because I can't get it to work for many2many joins.
		// It doesn't create the required intermediate joins between the three tables in many2many.
		// Creates a join between the 2 main tables, but uses the columns for the intersecting table.
		// So fall back to traditional gorm functionality
		query = query.
			Where("ep.id in (?)", entity.DB().Model(&entity.Distributor{}).
				Joins("INNER JOIN plan_distributors as pd ON pd.distributor_id = distributors.id").
				Select("pd.energy_plan_id").
				Where("distributors.id = ?", distributor))
	}

	if plans, err = query.
		Find(ctx); err != nil {
		logger.Log.Errorf("getplans: selecting plans failed with %v", err)
		return
	}
	return
}

func populateTariffsForPlan(plan entity.EnergyPlan) (discounts []string, incentives []string, eligibility []string, solarTariffArray [7][24]entity.EnergyCalculator, importTariffArray [7][24]entity.EnergyCalculator, demandTariffArray [7][24]entity.EnergyCalculator, dailySupplyCharge []SupplyCharge, solarPositiveRate bool, importPositiveRate bool, demandPositiveRate bool, cheapestRate [7]decimal.Decimal, bestRate [7]decimal.Decimal, warning bool, err error) {
	discounts = []string{}
	incentives = []string{}
	eligibility = []string{}
	solarTariffArray = [7][24]entity.EnergyCalculator{}
	importTariffArray = [7][24]entity.EnergyCalculator{}
	demandTariffArray = [7][24]entity.EnergyCalculator{}
	solarPositiveRate = false
	importPositiveRate = false
	demandPositiveRate = false
	dailySupplyCharge = []SupplyCharge{}
	cheapestRate = [7]decimal.Decimal{}
	bestRate = [7]decimal.Decimal{}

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
		logger.Log.Warningf("populatetariffsforplan: selecting plan detail %s failed with %v", plan.PlanID, err)
		warning = true
		return
	}
	if epd.MeteringCharges != nil {
		logger.Log.Warnf("populatetariffsforplan: plan %s %s has metering charges which are not handled", plan.PlanID, *plan.DisplayName)
	}
	if epd.ElectricityContract == nil {
		logger.Log.Errorf("populatetariffsforplan: electricty contract is nil for plan %s", plan.PlanID)
		err = fmt.Errorf("populatetariffsforplan: electricty contract is nil for plan %s", plan.PlanID)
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

	if len(epd.ElectricityContract.SolarFeedInTariffs) > 0 {
		rateArray := [7][24][]entity.Rate{}

		for _, sfit := range epd.ElectricityContract.SolarFeedInTariffs {
			if sfit.PayerType == "RETAILER" {
				if sfit.TariffUType == "singleTariff" {
					// Warn about unhandled measurement unit not kWh, as otherwise this is all to difficult
					for _, rate := range *sfit.SingleTariffRates {
						if rate.MeasureUnit != nil && *rate.MeasureUnit != "KWH" {
							logger.Log.Warningf("populatetariffsforplan: plan %s has unrecognised MeasureUnit %s", plan.PlanID, *rate.MeasureUnit)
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
								logger.Log.Warningf("populatetariffsforplan: plan %s has unparsable start time %s with %v", plan.PlanID, tv.StartTime, err)
							}
							if endTime, err = time.Parse("15:04", tv.EndTime); err != nil {
								logger.Log.Warningf("populatetariffsforplan: plan %s has unparsable end time %s with %v", plan.PlanID, tv.EndTime, err)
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
			bestRate[day] = decimal.NewFromInt(math.MinInt32)
			best := decimal.Zero
			for hour := range 24 {
				_, best, solarTariffArray[day][hour] = entity.NewEnergyCalculator(rateArray[day][hour], false)
				if !solarPositiveRate {
					for _, r := range solarTariffArray[day][hour].Rates {
						if r.UnitPrice.GreaterThan(decimal.Zero) {
							solarPositiveRate = true
							break
						}
					}
				}
				bestRate[day] = decimal.Max(bestRate[day], best)
			}
		}

		logger.Log.Debugf("populatetariffsforplan: Plan %s Day 0 Hour 0 tariffArray %+v", *plan.DisplayName, solarTariffArray[0][0])
		logger.Log.Debugf("populatetariffsforplan: Plan %s Day 0 Hour 17 tariffArray %+v", *plan.DisplayName, solarTariffArray[0][17])
		logger.Log.Debugf("populatetariffsforplan: Plan %s Day 0 Hour 19 tariffArray %+v", *plan.DisplayName, solarTariffArray[0][19])
	}

	if len(epd.ElectricityContract.TariffPeriods) > 0 {
		rateArray := [7][24][]entity.Rate{}
		demandArray := [7][24][]entity.Rate{}
		importPositiveRate = true
		for _, tps := range epd.ElectricityContract.TariffPeriods {
			if tps.BandedDailySupplyCharges != nil && len(*tps.BandedDailySupplyCharges) > 0 {
				// No idea if this is right.  Will only know if a plan that uses it shows up.
				logger.Log.Warningf("populatetariffsforplan: plan %s has banded daily supply charges.  Check how it works in reality!", plan.PlanID)
				runningDate := time.Date(0, 0, 0, 0, 0, 0, 0, time.UTC)
				for _, bdsc := range *tps.BandedDailySupplyCharges {
					if amount, err := decimal.NewFromString(bdsc.UnitPrice); err != nil {
						logger.Log.Errorf("populatetariffsforplan: uable to convert %s to decimal with %v", *tps.DailySupplyCharge, err)
						dailySupplyCharge = append(dailySupplyCharge, SupplyCharge{Amount: decimal.Zero, StartMonth: 1, EndMonth: 12})
					} else {
						amount = amount.Mul(gst)
						dailySupplyCharge = append(dailySupplyCharge, SupplyCharge{Amount: amount, StartMonth: int(runningDate.Month()), EndMonth: int(runningDate.AddDate(0, 0, bdsc.Volume).Month())})
					}
					runningDate = runningDate.AddDate(0, 0, bdsc.Volume)
				}
			} else {
				if amount, err := decimal.NewFromString(*tps.DailySupplyCharge); err != nil {
					logger.Log.Errorf("populatetariffsforplan: uable to convert %s to decimal with %v", *tps.DailySupplyCharge, err)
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
							logger.Log.Warningf("populatetariffsforplan: plan %s has unrecognised MeasureUnit %s", plan.PlanID, *rate.MeasureUnit)
						}
						for day := range 7 {
							for hour := range 24 {
								rateArray[day][hour] = append(rateArray[day][hour], rate)
							}
						}
					}
				} else {
					logger.Log.Errorf("populatetariffsforplan: plan %s has missing SingleRate", plan.PlanID)
				}
			case "timeOfUseRates":
				for _, tour := range *tps.TimeOfUseRates {
					for _, tou := range tour.TimeOfUses {
						// There is no nil checking as the json schema defines these as all mandatory in a TimeOfUseRates scenario.
						startTime := time.Now()
						endTime := time.Now()
						if startTime, err = time.Parse("15:04", *tou.StartTime); err != nil {
							logger.Log.Warningf("populatetariffsforplan: plan %s has unparsable start time %s with %v", plan.PlanID, *tou.StartTime, err)
						}
						if endTime, err = time.Parse("15:04", *tou.EndTime); err != nil {
							logger.Log.Warningf("populatetariffsforplan: plan %s has unparsable end time %s with %v", plan.PlanID, *tou.EndTime, err)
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
				logger.Log.Debugf("populatetariffsforplan: plan %s has demand charges", plan.PlanID)
				demandPositiveRate = true
				for _, dc := range *tps.DemandCharges {
					startTime := time.Now()
					endTime := time.Now()
					if startTime, err = time.Parse("15:04", dc.StartTime); err != nil {
						logger.Log.Warningf("populatetariffsforplan: plan %s has unparsable start time %s with %v", plan.PlanID, dc.StartTime, err)
					}
					if endTime, err = time.Parse("15:04", dc.EndTime); err != nil {
						logger.Log.Warningf("populatetariffsforplan: plan %s has unparsable end time %s with %v", plan.PlanID, dc.EndTime, err)
					}

					minDemand := 0
					maxDemand := 0
					if dc.MinDemand != nil && len(*dc.MinDemand) > 0 {
						if value, err := decimal.NewFromString(*dc.MinDemand); err != nil {
							logger.Log.Errorf("populatetariffsforplan: plan %s has unparsable min demand %s with %v", plan.PlanID, *dc.MinDemand, err)
						} else {
							minDemand = int(value.Mul(onethousand).IntPart())
						}
					}
					if dc.MaxDemand != nil && len(*dc.MaxDemand) > 0 {
						if value, err := decimal.NewFromString(*dc.MaxDemand); err != nil {
							logger.Log.Errorf("populatetariffsforplan: plan %s has unparsable max demand %s with %v", plan.PlanID, *dc.MaxDemand, err)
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
			cheapestRate[day] = decimal.NewFromInt(math.MaxInt32)
			cheapest := decimal.Zero
			for hour := range 24 {
				cheapest, _, importTariffArray[day][hour] = entity.NewEnergyCalculator(rateArray[day][hour], true)
				if demandPositiveRate {
					_, _, demandTariffArray[day][hour] = entity.NewEnergyCalculator(demandArray[day][hour], true)
				}
				cheapestRate[day] = decimal.Min(cheapestRate[day], cheapest)
			}
		}

		logger.Log.Debugf("populatetariffsforplan: Plan %s Day 0 Hour 0 tariffArray %+v", *plan.DisplayName, importTariffArray[0][0])
		logger.Log.Debugf("populatetariffsforplan: Plan %s Day 0 Hour 17 tariffArray %+v", *plan.DisplayName, importTariffArray[0][17])
		logger.Log.Debugf("populatetariffsforplan: Plan %s Day 0 Hour 19 tariffArray %+v", *plan.DisplayName, importTariffArray[0][19])
		if demandPositiveRate {
			logger.Log.Debugf("populatetariffsforplan: Plan %s Day 0 Hour 0 demandArray %+v", *plan.DisplayName, demandArray[0][0])
			logger.Log.Debugf("populatetariffsforplan: Plan %s Day 0 Hour 17 demandArray %+v", *plan.DisplayName, demandArray[0][17])
			logger.Log.Debugf("populatetariffsforplan: Plan %s Day 0 Hour 19 demandArray %+v", *plan.DisplayName, demandArray[0][19])
		}
	}
	return
}
