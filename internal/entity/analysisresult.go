package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

type AnalysisResult struct {
	AnalysisRun           int       `gorm:"primaryKey"`
	AnalysisDateTime      time.Time `gorm:"primaryKey"`
	NumberOfDays          int
	NetImported           decimal.Decimal `gorm:"type:NUMERIC"`
	NetExported           decimal.Decimal `gorm:"type:NUMERIC"`
	NetConsumed           decimal.Decimal `gorm:"type:NUMERIC"`
	NetProduced           decimal.Decimal `gorm:"type:NUMERIC"`
	BrandName             string
	PlanID                string
	PlanName              string
	TotalCost             decimal.Decimal `gorm:"type:NUMERIC"`
	DailyCharge           decimal.Decimal `gorm:"type:NUMERIC"`
	DemandCharge          decimal.Decimal `gorm:"type:NUMERIC"`
	ImportCharge          decimal.Decimal `gorm:"type:NUMERIC"`
	SolarFeedIn           decimal.Decimal `gorm:"type:NUMERIC"`
	TotalCostNet          decimal.Decimal `gorm:"type:NUMERIC"`
	ImportChargeNet       decimal.Decimal `gorm:"type:NUMERIC"`
	SolarFeedInNet        decimal.Decimal `gorm:"type:NUMERIC"`
	Discounts             string
	Incentives            string
	Eligibilty            string
	BatterySize           decimal.Decimal `gorm:"type:NUMERIC"`
	BatteryReserved       decimal.Decimal `gorm:"type:NUMERIC"`
	BatteryMin            decimal.Decimal `gorm:"type:NUMERIC"`
	BatteryMinNet         decimal.Decimal `gorm:"type:NUMERIC"`
	BatteryContributed    decimal.Decimal `gorm:"type:NUMERIC"`
	DynamicContributed    decimal.Decimal `gorm:"type:NUMERIC"`
	DaysWithImportCost    int
	DaysWithImportCostNet int
	FedFromGrid           bool
	FedFromGridNet        bool
}
