package commands_test

import (
	"context"
	"testing"

	"github.com/keif888/eme/internal/commands"
	"github.com/keif888/eme/internal/entity"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
	"gorm.io/gorm"
)

func TestModelPlanCost(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		cmd             *cli.Command
		wantErr         bool
		wantTotalCost   decimal.Decimal
		wantDailyCharge decimal.Decimal
		wantBatterySize decimal.Decimal
		wantBatteryMin  decimal.Decimal
		wantImported    decimal.Decimal
	}{
		struct {
			name            string
			cmd             *cli.Command
			wantErr         bool
			wantTotalCost   decimal.Decimal
			wantDailyCharge decimal.Decimal
			wantBatterySize decimal.Decimal
			wantBatteryMin  decimal.Decimal
			wantImported    decimal.Decimal
		}{
			name: "Bat21Res20GridFC75",
			cmd: &cli.Command{
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "database",
						Value: testDBName,
					},
					&cli.StringFlag{
						Name:  "loglevel",
						Value: "info",
					},
					&cli.StringFlag{
						Name:  "postcode",
						Value: "4157",
					},
					&cli.StringFlag{
						Name:  "plan",
						Value: "GLO1127668MRE2@EME",
					},
					&cli.Int64Flag{
						Name:  "batcap",
						Value: 21,
					},
					&cli.BoolFlag{
						Name:  "batgrid",
						Value: true,
					},
					&cli.Int64Flag{
						Name:  "fc",
						Value: 75,
					},
					&cli.Int64Flag{
						Name:  "pc",
						Value: -1,
					},
					&cli.Int64Flag{
						Name:  "batres",
						Value: 20,
					},
					&cli.Int64Flag{
						Name:  "maxgrid",
						Value: 9500,
					},
					&cli.Int64Flag{
						Name:  "maxexport",
						Value: 5000,
					},
					&cli.Int64Flag{
						Name:  "batchg",
						Value: 100,
					},
					&cli.Int64Flag{
						Name:  "batdsg",
						Value: 100,
					},
				},
			},
			wantErr:         false,
			wantTotalCost:   decimal.RequireFromString("3.28"),
			wantDailyCharge: decimal.RequireFromString("3.96"),
			wantBatterySize: decimal.RequireFromString("21"),
			wantBatteryMin:  decimal.RequireFromString("9.683"),
			wantImported:    decimal.RequireFromString("13.788"),
		}, {
			name: "Bat24Res20GridFC85",
			cmd: &cli.Command{
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "database",
						Value: testDBName,
					},
					&cli.StringFlag{
						Name:  "loglevel",
						Value: "info",
					},
					&cli.StringFlag{
						Name:  "postcode",
						Value: "4157",
					},
					&cli.StringFlag{
						Name:  "plan",
						Value: "GLO1127668MRE2@EME",
					},
					&cli.Int64Flag{
						Name:  "batcap",
						Value: 24,
					},
					&cli.BoolFlag{
						Name:  "batgrid",
						Value: true,
					},
					&cli.Int64Flag{
						Name:  "fc",
						Value: 85,
					},
					&cli.Int64Flag{
						Name:  "pc",
						Value: -1,
					},
					&cli.Int64Flag{
						Name:  "batres",
						Value: 20,
					},
					&cli.Int64Flag{
						Name:  "maxgrid",
						Value: 9500,
					},
					&cli.Int64Flag{
						Name:  "maxexport",
						Value: 5000,
					},
					&cli.Int64Flag{
						Name:  "batchg",
						Value: 100,
					},
					&cli.Int64Flag{
						Name:  "batdsg",
						Value: 100,
					},
				},
			},
			wantErr:         false,
			wantTotalCost:   decimal.RequireFromString("3.61"),
			wantDailyCharge: decimal.RequireFromString("3.96"),
			wantBatterySize: decimal.RequireFromString("24"),
			wantBatteryMin:  decimal.RequireFromString("14.333"),
			wantImported:    decimal.RequireFromString("12.902"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := gorm.G[entity.AnalysisResult](entity.DB()).Where("1=1").Delete(ctx)
			assert.NoError(t, err)

			gotErr := commands.ModelPlanCost(context.Background(), tt.cmd)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ModelPlanCost() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ModelPlanCost() succeeded unexpectedly")
			}
			result, err := gorm.G[entity.AnalysisResult](entity.DB()).First(ctx)
			assert.NoError(t, err)
			assert.True(t, tt.wantTotalCost.Equal(result.TotalCostIE), "TotalCost expect %s got %s", tt.wantTotalCost, result.TotalCostIE)
			assert.True(t, tt.wantDailyCharge.Equal(result.DailyCharge), "DailyCharge expect %s got %s", tt.wantDailyCharge, result.DailyCharge)
			assert.True(t, tt.wantBatterySize.Equal(result.BatterySize), "BatterySize expect %s got %s", tt.wantBatterySize, result.BatterySize)
			assert.True(t, tt.wantBatteryMin.Equal(result.BatteryMin), "BatteryMin expect %s got %s", tt.wantBatteryMin, result.BatteryMin)
			assert.True(t, tt.wantImported.Equal(result.NetImported), "Imported expect %s got %s", tt.wantImported, result.NetImported)
		})
	}
}
