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

	a := e.Amount

	if !e.sorted {
		slices.SortFunc(e.Rates, func(cra CalculatorRate, crb CalculatorRate) int {
			return cra.Volume.Compare(crb.Volume)
		})
		e.sorted = true
	}

	for _, rate := range e.Rates {
		// logger.Log.Debugf("value: a = %s, Volume = %s, UnitPrice = %s, cumulative = %s, v = %s", a, rate.Volume, rate.UnitPrice, cumulative, v)
		if cumulative.Add(a).GreaterThan(rate.Volume) && cumulative.LessThan(rate.Volume) {
			// logger.Log.Debugf("value: Exceeded Volume a = %s, Volume = %s, UnitPrice = %s, cumulative = %s, v = %s", a, rate.Volume, rate.UnitPrice, cumulative, v)
			v = v.Add(rate.UnitPrice.Mul(rate.Volume.Sub(cumulative)))
			a = a.Sub(rate.Volume.Sub(cumulative))
			cumulative = rate.Volume
		} else if cumulative.LessThan(rate.Volume) {
			// logger.Log.Debugf("value: LessThan Volume a = %s, Volume = %s, UnitPrice = %s, cumulative = %s, v = %s", a, rate.Volume, rate.UnitPrice, cumulative, v)
			v = v.Add(a.Mul(rate.UnitPrice))
			a = decimal.Zero
			break
		}
	}
	// logger.Log.Debugf("value: a = %s, cumulative = %s, v = %s", a, cumulative, v)
	return
}

// NewEnergyCalculator creates an EnergyCalculator with the Rates array loaded from an energy contract rate, with GST applied if needed (imports)
func NewEnergyCalculator(rs []Rate, addGST bool) (min decimal.Decimal, max decimal.Decimal, e EnergyCalculator) {
	min = decimal.NewFromInt(math.MaxInt32)
	max = decimal.NewFromInt(math.MinInt32)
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
		max = decimal.Max(max, cr.UnitPrice)
		min = decimal.Min(min, cr.UnitPrice)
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
