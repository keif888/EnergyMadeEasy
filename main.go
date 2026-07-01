package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"

	"github.com/keif888/eme/energymadeeasy"
	"github.com/libtnb/sqlite"
	"github.com/ulule/deepcopier"

	"gorm.io/gorm"
)

var DB *gorm.DB

func main() {
	fmt.Println("Create Database")
	var err error
	DB, err = gorm.Open(sqlite.Open("eme.DB"), &gorm.Config{})
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
	createStructure(DB, &energymadeeasy.BandedDailySupplyCharge{})
	createStructure(DB, &energymadeeasy.ControlledLoad{})
	createStructure(DB, &energymadeeasy.Day{})
	createStructure(DB, &energymadeeasy.DemandCharge{})
	createStructure(DB, &energymadeeasy.Discount{})
	createStructure(DB, &energymadeeasy.Distributor{})
	createStructure(DB, &energymadeeasy.EligibilityRule{})
	createStructure(DB, &energymadeeasy.EnergyPlan{})
	createStructure(DB, &energymadeeasy.EnergyPlanContractFull{})
	createStructure(DB, &energymadeeasy.EnergyPlanDetail{})
	createStructure(DB, &energymadeeasy.Fee{})
	createStructure(DB, &energymadeeasy.GreenPowerCharge{})
	createStructure(DB, &energymadeeasy.Incentive{})
	createStructure(DB, &energymadeeasy.MeteringCharge{})
	createStructure(DB, &energymadeeasy.PaymentOption{})
	createStructure(DB, &energymadeeasy.PlanDistributor{})
	createStructure(DB, &energymadeeasy.PlanExcludedPostcode{})
	createStructure(DB, &energymadeeasy.PlanIncludedPostcode{})
	createStructure(DB, &energymadeeasy.Postcode{})
	createStructure(DB, &energymadeeasy.Provider{})
	createStructure(DB, &energymadeeasy.Rate{})
	createStructure(DB, &energymadeeasy.SingleRate{})
	createStructure(DB, &energymadeeasy.SolarFeedInTariff{})
	createStructure(DB, &energymadeeasy.TariffPeriod{})
	createStructure(DB, &energymadeeasy.Tier{})
	createStructure(DB, &energymadeeasy.TimeOfUse{})
	createStructure(DB, &energymadeeasy.TimeOfUseRate{})
	createStructure(DB, &energymadeeasy.TimeVariation{})
	createStructure(DB, &energymadeeasy.TimeVaryingTariff{})

	fmt.Println("Add Alinta")
	ctx := context.Background()
	// result := gorm.WithResult()
	provider, err := gorm.G[energymadeeasy.Provider](DB.Debug()).Where("provider_brand_id = ?", "alinta").First(ctx)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		fmt.Println("get alinta failed")
		fmt.Println(err.Error())
		return
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		alinta := energymadeeasy.Provider{
			ProviderBrandID: "alinta",
			ProviderBrand:   "alinta",
			ProviderName:    "Alinta Energy",
		}
		err = gorm.G[energymadeeasy.Provider](DB.Debug()).Create(ctx, &alinta)
		if err != nil {
			fmt.Println("insert to provider failed")
			fmt.Println(err.Error())
			return
		}
		provider = alinta
	}

	fmt.Println(provider)

	planJson, err := os.ReadFile("EnergyMadeEasy/testdata/alinta_tou_demand_cl.json")
	if err != nil {
		fmt.Println("unable to read file", err)
		return
	}

	var plan energymadeeasy.JSONEnergyPlanDetailV3

	err = json.Unmarshal(planJson, &plan)
	if err != nil {
		fmt.Println("unable to unmarshal file", err)
		return
	}

	fmt.Printf("Parsed Plan: %s %s %s\n", plan.Data.PlanID, plan.Data.BrandName, *plan.Data.DisplayName)

	energyPlan := energymadeeasy.EnergyPlan{}
	// energyPlanDetail := &energymadeeasy.EnergyPlanDetail{}

	err = deepcopier.Copy(plan.Data).To(&energyPlan)
	if err != nil {
		fmt.Println("unable to deepcopy plan", err)
		return
	}

	fmt.Printf("Energy Plan: %s %s %+v\n", energyPlan.PlanID, energyPlan.BrandName, energyPlan.IncludedPostcodes)

	energyPlan.ProviderID = provider.ID
	for _, distributor := range plan.Data.Geography.Distributors {
		energyPlan.Distributors = append(energyPlan.Distributors, energymadeeasy.Distributor{DistributorName: distributor})
	}
	// energyPlan.Distributors = []energymadeeasy.Distributor{}

	energyPlan, err = gorm.G[energymadeeasy.EnergyPlan](DB.Debug()).Where("plan_id = ?", energyPlan.PlanID).First(ctx)
	if err != nil {
		fmt.Println("unable to find plan", err)
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = deepcopier.Copy(plan.Data).To(&energyPlan)
		if err != nil {
			fmt.Println("unable to deepcopy plan", err)
			return
		}
		energyPlan.ProviderID = provider.ID
		for _, distributor := range plan.Data.Geography.Distributors {
			DBDist, err := gorm.G[energymadeeasy.Distributor](DB.Debug()).Where("distributor_name = ?", distributor).First(ctx)
			if errors.Is(err, gorm.ErrRecordNotFound) {
				DBDist = energymadeeasy.Distributor{DistributorName: distributor}
			}
			energyPlan.Distributors = append(energyPlan.Distributors, DBDist)
		}
		if plan.Data.Geography.IncludedPostcodes != nil {
			for _, postcode := range *plan.Data.Geography.IncludedPostcodes {
				DBPostcode, err := gorm.G[energymadeeasy.Postcode](DB.Debug()).Where("postcode = ?", postcode).First(ctx)
				if errors.Is(err, gorm.ErrRecordNotFound) {
					DBPostcode = energymadeeasy.Postcode{Postcode: postcode}
				}
				energyPlan.IncludedPostcodes = append(energyPlan.IncludedPostcodes, DBPostcode)
			}
		}
		if plan.Data.Geography.ExcludedPostcodes != nil {
			for _, postcode := range *plan.Data.Geography.ExcludedPostcodes {
				DBPostcode, err := gorm.G[energymadeeasy.Postcode](DB.Debug()).Where("postcode = ?", postcode).First(ctx)
				if errors.Is(err, gorm.ErrRecordNotFound) {
					DBPostcode = energymadeeasy.Postcode{Postcode: postcode}
				}
				energyPlan.ExcludedPostcodes = append(energyPlan.ExcludedPostcodes, DBPostcode)
			}
		}
		err = gorm.G[energymadeeasy.EnergyPlan](DB.Debug()).Create(ctx, &energyPlan)
		if err != nil {
			fmt.Println("unable to create plan", err)
			return
		}
	} else {
		_ = deepcopier.Copy(plan.Data).To(&energyPlan)
		for _, distributor := range plan.Data.Geography.Distributors {
			DBDist, err := gorm.G[energymadeeasy.Distributor](DB.Debug()).Where("distributor_name = ?", distributor).First(ctx)
			if errors.Is(err, gorm.ErrRecordNotFound) {
				DBDist = energymadeeasy.Distributor{DistributorName: distributor}
			}
			energyPlan.Distributors = append(energyPlan.Distributors, DBDist)
		}
		if plan.Data.Geography.IncludedPostcodes != nil {
			for _, postcode := range *plan.Data.Geography.IncludedPostcodes {
				DBPostcode, err := gorm.G[energymadeeasy.Postcode](DB.Debug()).Where("postcode = ?", postcode).First(ctx)
				if errors.Is(err, gorm.ErrRecordNotFound) {
					DBPostcode = energymadeeasy.Postcode{Postcode: postcode}
				}
				energyPlan.IncludedPostcodes = append(energyPlan.IncludedPostcodes, DBPostcode)
			}
		}
		if plan.Data.Geography.ExcludedPostcodes != nil {
			for _, postcode := range *plan.Data.Geography.ExcludedPostcodes {
				DBPostcode, err := gorm.G[energymadeeasy.Postcode](DB.Debug()).Where("postcode = ?", postcode).First(ctx)
				if errors.Is(err, gorm.ErrRecordNotFound) {
					DBPostcode = energymadeeasy.Postcode{Postcode: postcode}
				}
				energyPlan.ExcludedPostcodes = append(energyPlan.ExcludedPostcodes, DBPostcode)
			}
		}
		rows, err := gorm.G[energymadeeasy.EnergyPlan](DB.Debug()).Updates(ctx, energyPlan)
		if err != nil {
			fmt.Println("unable to create plan", err)
			return
		}
		fmt.Println("updated ", rows, " rows")
	}
}

func createStructure(DB *gorm.DB, table interface{}) {
	if err := DB.AutoMigrate(table); err != nil {
		fmt.Println("create of table failed ", reflect.TypeOf(table).Name())
		fmt.Println(err.Error())
		os.Exit(1)
	}
}

func populateEnergyPlanFromJsonStruct(plan *energymadeeasy.JSONEnergyPlanDetailV3, energyPlan *energymadeeasy.EnergyPlan, energyPlanDetail *energymadeeasy.EnergyPlanDetail) (existed bool, err error) {
	ctx := context.Background()
	existed = false

	err = deepcopier.Copy(plan.Data).To(&energyPlan)
	if err != nil {
		fmt.Println("unable to deepcopy plan", err)
		return existed, err
	}

	onDBPlan, err := gorm.G[energymadeeasy.EnergyPlan](DB.Debug()).Where("plan_id = ?", energyPlan.PlanID).First(ctx)
	if err != nil {
		fmt.Println("unable to find plan", err)
		return existed, err
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		energyPlan.ID = onDBPlan.ID
		energyPlanDetail.EnergyPlanID = onDBPlan.ID
		existed = true
	}
	// Load up the distributors
	for _, distributor := range plan.Data.Geography.Distributors {
		DBDist, err := gorm.G[energymadeeasy.Distributor](DB.Debug()).Where("distributor_name = ?", distributor).First(ctx)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			DBDist = energymadeeasy.Distributor{DistributorName: distributor}
		}
		energyPlan.Distributors = append(energyPlan.Distributors, DBDist)
	}
	// Load up the Included Postcodes
	if plan.Data.Geography.IncludedPostcodes != nil {
		for _, postcode := range *plan.Data.Geography.IncludedPostcodes {
			DBPostcode, err := gorm.G[energymadeeasy.Postcode](DB.Debug()).Where("postcode = ?", postcode).First(ctx)
			if errors.Is(err, gorm.ErrRecordNotFound) {
				DBPostcode = energymadeeasy.Postcode{Postcode: postcode}
			}
			energyPlan.IncludedPostcodes = append(energyPlan.IncludedPostcodes, DBPostcode)
		}
	}
	// Load up the Excluded Postcodes
	if plan.Data.Geography.ExcludedPostcodes != nil {
		for _, postcode := range *plan.Data.Geography.ExcludedPostcodes {
			DBPostcode, err := gorm.G[energymadeeasy.Postcode](DB.Debug()).Where("postcode = ?", postcode).First(ctx)
			if errors.Is(err, gorm.ErrRecordNotFound) {
				DBPostcode = energymadeeasy.Postcode{Postcode: postcode}
			}
			energyPlan.ExcludedPostcodes = append(energyPlan.ExcludedPostcodes, DBPostcode)
		}
	}

	// Load up everything else!

	return existed, nil
}
