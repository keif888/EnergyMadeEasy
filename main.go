package main

import (
	"context"

	"os"

	"github.com/keif888/eme/internal/commands"
	"github.com/keif888/eme/internal/logger"
	"github.com/urfave/cli/v3"
)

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
			{
				Name: "get",
				Commands: []*cli.Command{
					{
						Name:  "plan",
						Usage: "Loads plan details from Energy Made Easy with filtering",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "provider",
								Usage:    "The name of the provider to get, if not provided then all previously used providers will be retrieved",
								Required: false,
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
						Action: commands.LoadPlanDetailWeb,
					},
					{
						Name:  "plans",
						Usage: "Loads plans for a specific provider from Energy Made Easy",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "provider",
								Usage:    "The name of the provider to get, if not provided then all previously used providers will be retrieved",
								Required: false,
							},
						},
						Action: commands.LoadPlansWeb,
					},
				},
			},
			{
				Name: "load",
				Commands: []*cli.Command{
					{
						Name:  "plan",
						Usage: "Loads individual plan detail files into the database",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "input",
								Usage:    "The json file containing a EnergyPlanDetail to load",
								Required: true,
							},
						},
						Action: commands.LoadPlanDetailFile,
					},
					{
						Name:  "plans",
						Usage: "Loads individual provider plans files into the database",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "input",
								Usage:    "The json file containing a set of EnergyPlans to load",
								Required: true,
							},
						},
						Action: commands.LoadPlansFile,
					},
					{
						Name:  "consumption",
						Usage: "Loads consumption csv report data into the database",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "input",
								Usage:    "The csv file containing consumption and usage information from your source",
								Required: true,
							},
							&cli.BoolFlag{
								Name:     "replace",
								Usage:    "Will replace consumption data in the database",
								Required: false,
								Value:    false,
							},
							&cli.BoolFlag{
								Name:     "noheader",
								Usage:    "Set if the data is missing the header record",
								Required: false,
								Value:    false,
							},
							&cli.IntFlag{
								Name:     "maxerrors",
								Usage:    "The maximum number of csv parsing errors allowed",
								Required: false,
								Value:    10,
							},
						},
						Action: commands.LoadConsumptionFile,
					},
					{
						Name:  "nem",
						Usage: "Loads nem12 csv report data into the database",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "input",
								Usage:    "The csv file containing usage information from energy company in nem12 format",
								Required: true,
							},
							&cli.BoolFlag{
								Name:     "replace",
								Usage:    "Will replace consumption data in the database",
								Required: false,
								Value:    false,
							},
						},
						Action: commands.LoadNem12File,
					},
				},
			},
			{
				Name: "save",
				Commands: []*cli.Command{
					{
						Name:  "plan",
						Usage: "Saves specific plan details from Energy Made Easy",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "provider",
								Usage:    "The name of the provider that the plan belongs to",
								Required: true,
							},
							&cli.StringFlag{
								Name:     "planid",
								Usage:    "The planid for the plan to save",
								Required: true,
							},
							&cli.StringFlag{
								Name:     "output",
								Usage:    "The file name to write the json plan details to",
								Required: true,
							},
						},
						Action: commands.SavePlanDetailWeb,
					},
				},
			},
			{
				Name: "analyse",
				Commands: []*cli.Command{
					{
						Name:  "rollup",
						Usage: "Rolls raw meter data up to hourly interval records",
						Flags: []cli.Flag{
							&cli.IntFlag{
								Name:     "days",
								Usage:    "The maximum period of days of data to rollup from the newest record backwards",
								Required: false,
								Value:    365,
							},
						},
						Action: commands.RollupRawMeterData,
					},
					{
						Name:  "plancost",
						Usage: "Calculates what the bill would be for matching plans based on last 12 months data in rollup",
						Flags: []cli.Flag{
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
							&cli.StringFlag{
								Name:     "plan",
								Usage:    "Filter for a single planid",
								Required: false,
							},
							&cli.BoolFlag{
								Name:     "cl",
								Usage:    "Filter for to include controlled load plans",
								Required: false,
								Value:    false,
							},
							&cli.BoolFlag{
								Name:     "demand",
								Usage:    "Filter for to include demand plans",
								Required: false,
								Value:    false,
							},
							&cli.BoolFlag{
								Name:     "single",
								Usage:    "Filter for to include single rate plans",
								Required: false,
								Value:    false,
							},
							&cli.StringFlag{
								Name:     "distributor",
								Usage:    "Filter for a single distributor",
								Required: false,
							},
						},
						Action: commands.CalcPlanCost,
					},
					{
						Name:  "batterycost",
						Usage: "Calculates what the bill would be for matching plans based on last 12 months data in rollup, after applying battery usage",
						Flags: []cli.Flag{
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
							&cli.StringFlag{
								Name:     "plan",
								Usage:    "Filter for a single planid",
								Required: false,
							},
							&cli.BoolFlag{
								Name:     "cl",
								Usage:    "Filter for to include controlled load plans",
								Required: false,
								Value:    false,
							},
							&cli.BoolFlag{
								Name:     "demand",
								Usage:    "Filter for to include demand plans",
								Required: false,
								Value:    false,
							},
							&cli.BoolFlag{
								Name:     "single",
								Usage:    "Filter for to include single rate plans",
								Required: false,
								Value:    false,
							},
							&cli.StringFlag{
								Name:     "distributor",
								Usage:    "Filter for a single distributor",
								Required: false,
							},
							&cli.Int64Flag{
								Name:     "batcap",
								Usage:    "The maximum capacity of the battery to model in kWh",
								Required: false,
								Value:    10,
							},
							&cli.Int64Flag{
								Name:     "batres",
								Usage:    "The reserved capacity % of the battery to model",
								Required: false,
								Value:    20,
							},
							&cli.BoolFlag{
								Name:     "batgrid",
								Usage:    "Flag that the battery should topup from grid.  Will use the cheapest rate, and max import to 10kWh draw on grid",
								Required: false,
								Value:    false,
							},
							&cli.Int64Flag{
								Name:     "batchg",
								Usage:    "The charge efficiency % from AC of the battery to model",
								Required: false,
								Value:    90,
							},
							&cli.Int64Flag{
								Name:     "batdsg",
								Usage:    "The discharge efficiency % to AC of the battery to model",
								Required: false,
								Value:    95,
							},
							// &cli.BoolFlag{
							// 	Name:     "usemove",
							// 	Usage:    "Flag to utilise the movement in move",
							// 	Required: false,
							// 	Value:    false,
							// },
							// &cli.StringSliceFlag{
							// 	Name:     "move",
							// 	Usage:    "Movement of load from hour to a different hour in Wh.  hh-rem-HH, hh = hour from, rem = amount left, HH = hour to",
							// 	Required: false,
							// 	Value: []string{
							// 		"10-550-11", "11-550-12", "12-980-13", "14-700-10", //  This is the Solar Saver String  Globird is "10-550-12", "11-550-13", "12-980-14", "13-980-10", "14-700-11",
							// 	},
							// },
							&cli.Int64Flag{
								Name:     "maxgrid",
								Usage:    "Maximum W to draw from the grid per hour, 10000 is 10kWh and the max allowed on 1 phase",
								Required: false,
								Value:    9500,
							},
							&cli.Int64Flag{
								Name:     "maxexport",
								Usage:    "Maximum W to send tp the grid per hour, 5000 is 5kWh and the max allowed on 1 phase",
								Required: false,
								Value:    5000,
							},
							&cli.Int64Flag{
								Name:     "fc",
								Usage:    "Contribute back to the grid leaving the specified % in the battery.  fc overrides pc.",
								Required: false,
								Value:    100,
							},
							&cli.Int64Flag{
								Name:     "pc",
								Usage:    "Contribute back to the grid in the peak solar export rate predicting usage based on yesterdays usage + pc%.   fc overrides pc.",
								Required: false,
								Value:    -1,
							},
						},
						Action: commands.ModelPlanCost,
					},
				},
			},
			{
				Name: "report",
				Commands: []*cli.Command{
					{
						Name:   "runs",
						Usage:  "Returns a list of all the previous analysis runs",
						Action: commands.ReportRuns,
					},
					{
						Name:  "run",
						Usage: "Returns the list of results for a specific run",
						Arguments: []cli.Argument{
							&cli.IntArg{
								Name:      "runnumber",
								UsageText: "The run number to return the details for",
							},
						},
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "orderby",
								Usage:    "The column to order by",
								Required: false,
								Value:    "TotalCostIE",
							},
						},
						Action: commands.ReportRun,
					},
					{
						Name:  "top",
						Usage: "Returns the list of top n results for one or more runs",
						Arguments: []cli.Argument{
							&cli.IntArg{
								Name:      "results",
								UsageText: "The top number of results to return the details for",
							},
						},
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "orderby",
								Usage:    "The column to order by",
								Required: false,
								Value:    "TotalCostIE",
							},
							&cli.IntSliceFlag{
								Name:     "run",
								Usage:    "The runs to process",
								Required: false,
							},
						},
						Action: commands.ReportTop,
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
