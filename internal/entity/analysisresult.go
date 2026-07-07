package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

type AnalysisResult struct {
	AnalysisRun      int       `gorm:"primaryKey"`
	AnalysisDateTime time.Time `gorm:"primaryKey"`
	NumberOfDays     int
	Imported         decimal.Decimal `gorm:"type:NUMERIC"`
	Exported         decimal.Decimal `gorm:"type:NUMERIC"`
	Consumed         decimal.Decimal `gorm:"type:NUMERIC"`
	Produced         decimal.Decimal `gorm:"type:NUMERIC"`
	NetConsumed      decimal.Decimal `gorm:"type:NUMERIC"`
	NetProduced      decimal.Decimal `gorm:"type:NUMERIC"`
	BrandName        string
	PlanID           string
	PlanName         string
	TotalCost        decimal.Decimal `gorm:"type:NUMERIC"`
	DailyCharge      decimal.Decimal `gorm:"type:NUMERIC"`
	DemandCharge     decimal.Decimal `gorm:"type:NUMERIC"`
	ImportCharge     decimal.Decimal `gorm:"type:NUMERIC"`
	SolarFeedIn      decimal.Decimal `gorm:"type:NUMERIC"`
	TotalCostNet     decimal.Decimal `gorm:"type:NUMERIC"`
	ImportChargeNet  decimal.Decimal `gorm:"type:NUMERIC"`
	SolarFeedInNet   decimal.Decimal `gorm:"type:NUMERIC"`
	Discounts        string
	Incentives       string
	Eligibilty       string
}
