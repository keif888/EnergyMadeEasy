package entity_test

import (
	"math"
	"testing"

	"github.com/keif888/eme/internal/entity"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestEnergyCalculator_Value(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		cumulative decimal.Decimal
		want       decimal.Decimal
		amount     decimal.Decimal
		rates      []entity.CalculatorRate
	}{
		struct {
			name       string
			cumulative decimal.Decimal
			want       decimal.Decimal
			amount     decimal.Decimal
			rates      []entity.CalculatorRate
		}{
			name:       "Zero",
			cumulative: decimal.Zero,
			want:       decimal.Zero,
			amount:     decimal.Zero,
			rates:      nil,
		},
		{
			name:       "One",
			cumulative: decimal.Zero,
			want:       decimal.NewFromInt(1),
			amount:     decimal.NewFromInt(1),
			rates: []entity.CalculatorRate{
				{UnitPrice: decimal.NewFromInt(1), Volume: decimal.NewFromInt(math.MaxInt32)},
			},
		},
		{
			name:       "OnePoint75",
			cumulative: decimal.Zero,
			want:       decimal.RequireFromString("1.75"),
			amount:     decimal.NewFromInt(2),
			rates: []entity.CalculatorRate{
				{UnitPrice: decimal.NewFromInt(1), Volume: decimal.NewFromInt(1)},
				{UnitPrice: decimal.RequireFromString("0.75"), Volume: decimal.NewFromInt(math.MaxInt32)},
			},
		},
		{
			name:       "Point75",
			cumulative: decimal.Zero,
			want:       decimal.RequireFromString("0.75"),
			amount:     decimal.NewFromInt(1),
			rates: []entity.CalculatorRate{
				{UnitPrice: decimal.RequireFromString("0.75"), Volume: decimal.NewFromInt(1)},
				{UnitPrice: decimal.RequireFromString("0.01"), Volume: decimal.NewFromInt(math.MaxInt32)},
			},
		},
		{
			name:       "Cumulative7Add2Limit8",
			cumulative: decimal.NewFromInt(7),
			want:       decimal.RequireFromString("0.12"),
			amount:     decimal.NewFromInt(2),
			rates: []entity.CalculatorRate{
				{UnitPrice: decimal.RequireFromString("0.1"), Volume: decimal.NewFromInt(8)},
				{UnitPrice: decimal.RequireFromString("0.02"), Volume: decimal.NewFromInt(math.MaxInt32)},
			},
		},
		{
			name:       "Cumulative5Add2Limit8",
			cumulative: decimal.NewFromInt(5),
			want:       decimal.RequireFromString("0.2"),
			amount:     decimal.NewFromInt(2),
			rates: []entity.CalculatorRate{
				{UnitPrice: decimal.RequireFromString("0.1"), Volume: decimal.NewFromInt(8)},
				{UnitPrice: decimal.RequireFromString("0.02"), Volume: decimal.NewFromInt(math.MaxInt32)},
			},
		},
		{
			name:       "Cumulative7Add5Limit8",
			cumulative: decimal.RequireFromString("7.296"),
			want:       decimal.RequireFromString("0.21336"),
			amount:     decimal.NewFromInt(5),
			rates: []entity.CalculatorRate{
				{UnitPrice: decimal.RequireFromString("0.12"), Volume: decimal.NewFromInt(8)},
				{UnitPrice: decimal.RequireFromString("0.03"), Volume: decimal.NewFromInt(math.MaxInt32)},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := entity.EnergyCalculator{
				Amount: tt.amount,
				Rates:  tt.rates,
			}
			got := e.Value(tt.cumulative)
			if !got.Equal(tt.want) {
				t.Errorf("Value() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewEnergyCalculator(t *testing.T) {
	var eightDecimal decimal.Decimal = decimal.NewFromInt(8)
	var tenDecimal decimal.Decimal = decimal.NewFromInt(10)
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		rs      []entity.Rate
		addGST  bool
		wantMin decimal.Decimal
		wantMax decimal.Decimal
		wantEC  entity.EnergyCalculator
	}{struct {
		name    string
		rs      []entity.Rate
		addGST  bool
		wantMin decimal.Decimal
		wantMax decimal.Decimal
		wantEC  entity.EnergyCalculator
	}{
		name:    "Nil",
		rs:      []entity.Rate{},
		addGST:  false,
		wantMin: decimal.NewFromInt(math.MaxInt32),
		wantMax: decimal.NewFromInt(math.MinInt32),
		wantEC: entity.EnergyCalculator{
			Amount: decimal.Zero,
			Rates:  []entity.CalculatorRate{},
		},
	},
		{
			name: "OneRate",
			rs: []entity.Rate{
				{
					UnitPrice: "0.15",
				},
			},
			addGST:  false,
			wantMin: decimal.RequireFromString("0.15"),
			wantMax: decimal.RequireFromString("0.15"),
			wantEC: entity.EnergyCalculator{
				Amount: decimal.Zero,
				Rates: []entity.CalculatorRate{
					{
						UnitPrice: decimal.RequireFromString("0.15"),
						Volume:    decimal.NewFromInt(math.MaxInt32),
					},
				},
			},
		},
		{
			name: "TwoRate",
			rs: []entity.Rate{
				{
					UnitPrice: "0.15",
					Volume:    &eightDecimal,
				},
				{
					UnitPrice: "0.05",
				},
			},
			addGST:  false,
			wantMin: decimal.RequireFromString("0.05"),
			wantMax: decimal.RequireFromString("0.15"),
			wantEC: entity.EnergyCalculator{
				Amount: decimal.Zero,
				Rates: []entity.CalculatorRate{
					{
						UnitPrice: decimal.RequireFromString("0.15"),
						Volume:    decimal.NewFromInt(8),
					},
					{
						UnitPrice: decimal.RequireFromString("0.05"),
						Volume:    decimal.NewFromInt(math.MaxInt32),
					},
				},
			},
		},
		{
			name: "ThreeRate",
			rs: []entity.Rate{
				{
					UnitPrice: "0.15",
					Volume:    &eightDecimal,
				},
				{
					UnitPrice: "0.01",
				},
				{
					UnitPrice: "0.05",
					Volume:    &tenDecimal,
				},
			},
			addGST:  false,
			wantMin: decimal.RequireFromString("0.01"),
			wantMax: decimal.RequireFromString("0.15"),
			wantEC: entity.EnergyCalculator{
				Amount: decimal.Zero,
				Rates: []entity.CalculatorRate{
					{
						UnitPrice: decimal.RequireFromString("0.15"),
						Volume:    decimal.NewFromInt(8),
					},
					{
						UnitPrice: decimal.RequireFromString("0.05"),
						Volume:    decimal.NewFromInt(10),
					},
					{
						UnitPrice: decimal.RequireFromString("0.01"),
						Volume:    decimal.NewFromInt(math.MaxInt32),
					},
				},
			},
		},
		{
			name: "ThreeRateGst",
			rs: []entity.Rate{
				{
					UnitPrice: "0.15",
					Volume:    &eightDecimal,
				},
				{
					UnitPrice: "0.01",
				},
				{
					UnitPrice: "0.05",
					Volume:    &tenDecimal,
				},
			},
			addGST:  true,
			wantMin: decimal.RequireFromString("0.011"),
			wantMax: decimal.RequireFromString("0.165"),
			wantEC: entity.EnergyCalculator{
				Amount: decimal.Zero,
				Rates: []entity.CalculatorRate{
					{
						UnitPrice: decimal.RequireFromString("0.165"),
						Volume:    decimal.NewFromInt(8),
					},
					{
						UnitPrice: decimal.RequireFromString("0.055"),
						Volume:    decimal.NewFromInt(10),
					},
					{
						UnitPrice: decimal.RequireFromString("0.011"),
						Volume:    decimal.NewFromInt(math.MaxInt32),
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotMin, gotMax, gotEC := entity.NewEnergyCalculator(tt.rs, tt.addGST)
			if !tt.wantMin.Equal(gotMin) {
				t.Errorf("NewEnergyCalculator() = %v, want %v", gotMin, tt.wantMin)
			}
			if !tt.wantMax.Equal(gotMax) {
				t.Errorf("NewEnergyCalculator() = %v, want %v", gotMax, tt.wantMax)
			}
			if !tt.wantEC.Amount.Equal(gotEC.Amount) {
				t.Errorf("NewEnergyCalculator() = %v, want %v", gotEC.Amount, tt.wantEC.Amount)
			}
			if assert.Len(t, gotEC.Rates, len(tt.wantEC.Rates)) {
				for i, r := range tt.wantEC.Rates {
					if !r.UnitPrice.Equal(gotEC.Rates[i].UnitPrice) {
						t.Errorf("NewEnergyCalculator() UnitPrice = %v, want %v", gotEC.Rates[i], r)
					}
					if !r.Volume.Equal(gotEC.Rates[i].Volume) {
						t.Errorf("NewEnergyCalculator() Volume = %v, want %v", gotEC.Rates[i], r)
					}
				}
			}
		})
	}
}
