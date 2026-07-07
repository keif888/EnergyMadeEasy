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
						Action: commands.LoadPlanDetailWeb,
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
						Action: commands.LoadPlansWeb,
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
						Action: commands.LoadPlanDetailFile,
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
						Action: commands.LoadPlansFile,
					},
					&cli.Command{
						Name:  "enphase",
						Usage: "Loads enphase csv report data into the database",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "input",
								Usage:    "The csv file containing consumption and usage information from enphase enlighten reports",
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
						Action: commands.LoadEnphaseFile,
					},
				},
			},
			&cli.Command{
				Name: "analyse",
				Commands: []*cli.Command{
					&cli.Command{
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
					&cli.Command{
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
							&cli.StringFlag{
								Name:     "distributor",
								Usage:    "Filter for a single distributor",
								Required: false,
							},
						},
						Action: commands.CalcPlanCost,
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
