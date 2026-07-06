package entity

import (
	"math"
	"slices"

	"github.com/keif888/eme/internal/logger"
	"github.com/shopspring/decimal"
)

// EnergyCalculator stores the base set of information needed to calculate the value for a solar feed in, or am import tariff
type EnergyCalculator struct {
	Amount decimal.Decimal
	Rates  []CalculatorRate
	sorted bool
}

type CalculatorRate struct {
	UnitPrice decimal.Decimal
	Volume    decimal.Decimal
}

// Value calculates the $ value
func (e EnergyCalculator) Value(cumulative decimal.Decimal) (v decimal.Decimal) {
	v = decimal.Zero
	if e.Amount.Equal(v) {
		return
	}

	a := e.Amount.Add(cumulative)

	if !e.sorted {
		slices.SortFunc(e.Rates, func(a CalculatorRate, b CalculatorRate) int {
			return a.Volume.Compare(b.Volume)
		})
		e.sorted = true
	}

	for _, rate := range e.Rates {
		if a.GreaterThan(rate.Volume) && cumulative.LessThan(rate.Volume) {
			//logger.Log.Infof("value: Exceeded Volume a = %s, Volume = %s, cumulative = %s, v = %s", a, rate.Volume, cumulative, v)
			v = v.Add(rate.UnitPrice.Mul(rate.Volume.Sub(cumulative)))
			a = a.Sub(rate.Volume.Sub(cumulative))
			cumulative = rate.Volume
		} else if cumulative.LessThan(rate.Volume) {
			v = v.Add(e.Amount.Mul(rate.UnitPrice))
			a = decimal.Zero
			break
		}
	}

	return
}

// NewEnergyCalculator creates an EnergyCalculator with the Rates array loaded from an energy contract rate, with GST applied if needed (imports)
func NewEnergyCalculator(rs []Rate, addGST bool) (e EnergyCalculator) {
	crs := []CalculatorRate{}
	gst, _ := decimal.NewFromString("1.10")

	var err error
	for _, r := range rs {
		cr := CalculatorRate{}
		if r.Volume != nil {
			if *r.Volume == 0 {
				cr.Volume = decimal.NewFromInt(math.MaxInt32)
			} else {
				cr.Volume = decimal.NewFromInt(int64(*r.Volume))
			}
		} else {
			cr.Volume = decimal.NewFromInt(math.MaxInt32)
		}
		if cr.UnitPrice, err = decimal.NewFromString(r.UnitPrice); err != nil {
			logger.Log.Errorf("newenergycalculator: uable to convert %s to decimal with %v", r.UnitPrice, err)
			cr.UnitPrice = decimal.NewFromInt(9999)
		}
		if addGST {
			cr.UnitPrice = cr.UnitPrice.Mul(gst)
		}
		crs = append(crs, cr)
	}

	slices.SortFunc(crs, func(a CalculatorRate, b CalculatorRate) int {
		return a.Volume.Compare(b.Volume)
	})

	e = EnergyCalculator{
		Amount: decimal.Zero,
		Rates:  crs,
		sorted: true,
	}
	return
}
