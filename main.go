package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
	"github.com/urfave/cli/v3"
	"gorm.io/gorm"
)

const EnergyMadeEasyURL = "https://cdr.energymadeeasy.gov.au/"

func main() {
	cmd := &cli.Command{
		Name:      "eme",
		Version:   "v0.0.1",
		Copyright: "(c) 2026 keif888",
		Usage:     "A cli to load/analyse Energy Made Easy plans against your energy usage data",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "loglevel",
				Usage: "The level of logging to show",
				Value: "info",
			},
			&cli.StringFlag{
				Name:  "database",
				Value: "eme.db",
				Usage: "The file name for the SQLite database",
			},
		},
		Commands: []*cli.Command{
			&cli.Command{
				Name: "get",
				Commands: []*cli.Command{
					&cli.Command{
						Name:  "plan",
						Usage: "Loads plan for a specific provider from Energy Made Easy with filtering",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "provider",
								Usage:    "The name of the provider to get",
								Required: true,
							},
							&cli.StringFlag{
								Name:     "postcode",
								Usage:    "The postcode to filter plans against",
								Required: true,
							},
							&cli.BoolFlag{
								Name:     "business",
								Usage:    "Filter for Business plan",
								Required: false,
								Value:    false,
							},
						},
						Action: loadPlanDetailWeb,
					},
					&cli.Command{
						Name:  "plans",
						Usage: "Loads plans for a specific provider from Energy Made Easy",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "provider",
								Usage:    "The name of the provider to get",
								Required: true,
							},
						},
						Action: loadPlansWeb,
					},
				},
			},
			&cli.Command{
				Name: "load",
				Commands: []*cli.Command{
					&cli.Command{
						Name:  "plan",
						Usage: "Loads individual plan detail files into the database",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "input",
								Usage:    "The json file containing a EnergyPlanDetail to load",
								Required: true,
							},
						},
						Action: loadPlanDetailFile,
					},
					&cli.Command{
						Name:  "plans",
						Usage: "Loads individual provider plans files into the database",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "input",
								Usage:    "The json file containing a set of EnergyPlans to load",
								Required: true,
							},
						},
						Action: loadPlansFile,
					},
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		logger.Init("error")
		logger.Log.Fatal(err)
	}
}

func loadPlanDetailFile(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("Logging initiated with level", cmd.String("loglevel"))
	logger.Log.Debugln("Create Database", cmd.String("database"))
	entity.Init(cmd.String("database"))

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Error(err)
		return
	}

	plan := entity.JSONEnergyPlanDetailV3{}
	err = plan.LoadFile(cmd.String("input"))
	if err != nil {
		logger.Log.Errorln("unable to read file", cmd.String("input"), err)
		return
	}

	logger.Log.Debugf("Parsed Plan: %s %s %s\n", plan.Data.PlanID, plan.Data.BrandName, *plan.Data.DisplayName)

	energyPlan, energyPlanDetail, err := plan.PopulateEnergyPlan()
	if err != nil {
		logger.Log.Errorln("unable to populate plan details", err)
		return
	}

	provider, err := entity.ProviderFirstOrCreate(energyPlan.Brand, energyPlan.BrandName)
	energyPlan.ProviderID = provider.ID
	if err = energyPlan.Save(); err != nil {
		logger.Log.Error(err)
		return
	}
	logger.Log.Infof("plan for %s loaded successfully", energyPlan.PlanID)

	energyPlanDetail.EnergyPlanID = energyPlan.ID
	energyPlanDetail.LastUpdated = energyPlan.LastUpdated
	if err = energyPlanDetail.Save(); err != nil {
		logger.Log.Error(err)
		return
	}

	logger.Log.Infof("plan detail for %s loaded successfully", energyPlan.PlanID)
	return nil
}

func loadPlansFile(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("Logging initiated with level", cmd.String("loglevel"))
	logger.Log.Debugln("Create Database", cmd.String("database"))
	entity.Init(cmd.String("database"))

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Error(err)
		return
	}

	plans := entity.JSONEnergyPlans{}
	err = plans.LoadFile(cmd.String("input"))
	if err != nil {
		logger.Log.Errorln("unable to read file", cmd.String("input"), err)
		return
	}

	logger.Log.Debugf("Parsed Plans: %d\n", plans.Meta.TotalRecords)

	energyPlans, err := plans.PopulateEnergyPlans()
	if err != nil {
		logger.Log.Errorln("unable to populate plans", err)
		return
	}
	if energyPlans == nil {
		logger.Log.Infof("loadplans: meta total records %d and processed %d records", plans.Meta.TotalRecords, 0)
		return
	}

	provider := entity.Provider{}
	records := 0
	for _, plan := range *energyPlans {
		provider, err = entity.ProviderFirstOrCreate(plan.Brand, plan.BrandName)
		plan.ProviderID = provider.ID
		if err = plan.Save(); err != nil {
			logger.Log.Error(err)
			return
		}
		records++
	}
	logger.Log.Infof("loadplans: meta total records %d and processed %d records", plans.Meta.TotalRecords, records)
	return nil
}

func loadPlansWeb(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("Logging initiated with level", cmd.String("loglevel"))
	providerString := strings.ToLower(cmd.String("provider"))
	if !slices.Contains(entity.ProviderList, providerString) {
		logger.Log.Errorf("Provider %s was not found in the provider list", cmd.String("provider"))
		return
	}

	logger.Log.Debugln("Create Database", cmd.String("database"))
	entity.Init(cmd.String("database"))

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Error(err)
		return
	}

	plans := entity.JSONEnergyPlans{}
	totalPages := 100
	currentPage := 1
	records := 0

	for currentPage <= totalPages {
		plans, err = getPlans(providerString, currentPage)
		if err != nil {
			logger.Log.Errorf("loadplansweb: failed to getplans %s", err)
			return
		}
		totalPages = plans.Meta.TotalPages

		energyPlans := &entity.EnergyPlans{}
		energyPlans, err = plans.PopulateEnergyPlans()
		if err != nil {
			logger.Log.Errorln("unable to populate plans", err)
			return
		}
		if energyPlans == nil {
			logger.Log.Infof("loadplans: meta total records %d and processed %d records", plans.Meta.TotalRecords, 0)
			return
		}

		provider := entity.Provider{}
		for _, plan := range *energyPlans {
			provider, err = entity.ProviderFirstOrCreate(plan.Brand, plan.BrandName)
			plan.ProviderID = provider.ID
			if err = plan.Save(); err != nil {
				logger.Log.Error(err)
				return
			}
			records++
		}
		logger.Log.Infof("loadplans: meta total records %d and processed %d records", plans.Meta.TotalRecords, records)
		currentPage++
	}

	return nil
}

func loadPlanDetailWeb(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("Logging initiated with level", cmd.String("loglevel"))
	providerString := strings.ToLower(cmd.String("provider"))
	if !slices.Contains(entity.ProviderList, providerString) {
		logger.Log.Errorf("Provider %s was not found in the provider list", cmd.String("provider"))
		return
	}

	logger.Log.Debugln("Create Database", cmd.String("database"))
	entity.Init(cmd.String("database"))

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Error(err)
		return
	}

	customerType := "RESIDENTIAL"
	if cmd.Bool("business") {
		customerType = "BUSINESS"
	}
	// Gorm joins just don't work for joined tables with many child records.
	// This is the workaround.
	var plans []entity.EnergyPlan
	if plans, err = gorm.G[entity.EnergyPlan](entity.DB().Debug()).
		Where("id in (?)", entity.DB().Debug().Model(&entity.IncludedPostcode{}).
			Select("energy_plan_id").
			Where("postcode = ?", cmd.String("postcode"))).
		Where("brand = ? and customer_type = ?", providerString, customerType).Find(ctx); err != nil {
		logger.Log.Errorf("loadplandetailweb: selecting plans failed with %v", err)
		return
	}

	logger.Log.Infof("loadplandetailweb: has found %d plans for %s", len(plans), providerString)

	for _, plan := range plans {
		logger.Log.Infof("loadplandetailweb: loading %s %s", plan.PlanID, *plan.DisplayName)
		var planDetail entity.JSONEnergyPlanDetailV3
		if planDetail, err = getPlan(providerString, plan.PlanID); err != nil {
			logger.Log.Errorf("loadplandetailweb: getting plans failed with %v", err)
			return
		}

		var energyPlan *entity.EnergyPlan
		var energyPlanDetail *entity.EnergyPlanDetail
		energyPlan, energyPlanDetail, err = planDetail.PopulateEnergyPlan()
		if err != nil {
			logger.Log.Errorf("loadplandetailweb: unable to populate plan details with %v", err)
			return
		}

		var provider entity.Provider
		provider, err = entity.ProviderFirstOrCreate(energyPlan.Brand, energyPlan.BrandName)
		energyPlan.ProviderID = provider.ID
		if err = energyPlan.Save(); err != nil {
			logger.Log.Errorf("loadplandetailweb: unable to save energy plan with %v", err)
			return
		}

		energyPlanDetail.EnergyPlanID = energyPlan.ID
		energyPlanDetail.LastUpdated = energyPlan.LastUpdated
		if err = energyPlanDetail.Save(); err != nil {
			logger.Log.Errorf("loadplandetailweb: unable to save energy plan detail with %v", err)
			return
		}
	}

	return nil
}

func buildEMEUrl(provider string, plans bool, page int, pageSize int, plan string) (uri string) {
	if plans {
		return fmt.Sprintf("https://cdr.energymadeeasy.gov.au/%s/cds-au/v1/energy/plans?type=ALL&fuelType=ELECTRICITY&effective=CURRENT&page=%d&page-size=%d", provider, page, pageSize)
	} else {
		return fmt.Sprintf("https://cdr.energymadeeasy.gov.au/%s/cds-au/v1/energy/plans/%s", provider, plan)
	}
}

func getPlans(provider string, page int) (plans entity.JSONEnergyPlans, err error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	url := buildEMEUrl(provider, true, page, 400, "")

	var req *http.Request
	req, err = http.NewRequest("GET", url, nil)
	if err != nil {
		logger.Log.Errorf("getplans: failed to setup request: %v\n", err)
		return
	}
	req.Header.Add("x-v", "1")
	req.Header.Add("x-min-v", "1")
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Accept-Encoding", "gzip")

	resp, err := client.Do(req)
	defer resp.Body.Close()

	logger.Log.Debugf("getplans: resp = %+v", resp)

	if resp.StatusCode != http.StatusOK {
		logger.Log.Errorf("getplans: received bad status code: %d\n", resp.StatusCode)
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Log.Errorf("getplans: failed to read response body: %v\n", err)
		return
	}

	if body == nil {
		logger.Log.Errorf("getplans: body was nil")
		return plans, fmt.Errorf("getplans: body was nil after get")
	}

	plans = entity.JSONEnergyPlans{}
	err = json.Unmarshal(body, &plans)
	if err != nil {
		logger.Log.Errorf("getplans: failed to unmarshal body: %v\n", err)
		return
	}
	return
}

func getPlan(provider string, planID string) (plan entity.JSONEnergyPlanDetailV3, err error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	url := buildEMEUrl(provider, false, 0, 0, planID)

	var req *http.Request
	req, err = http.NewRequest("GET", url, nil)
	if err != nil {
		logger.Log.Errorf("getplan: failed to setup request: %v\n", err)
		return
	}
	req.Header.Add("x-v", "3")
	req.Header.Add("x-min-v", "1")
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Accept-Encoding", "gzip")

	resp, err := client.Do(req)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		logger.Log.Errorf("getplan: received bad status code: %d\n", resp.StatusCode)
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Log.Errorf("getplan: failed to read response body: %v\n", err)
		return
	}

	plan = entity.JSONEnergyPlanDetailV3{}
	err = json.Unmarshal(body, &plan)
	if err != nil {
		logger.Log.Errorf("getplan: failed to unmarshal body: %v\n", err)
		return
	}
	return
}
