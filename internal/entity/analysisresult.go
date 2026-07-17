package entity

import (
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type AnalysisResult struct {
	gorm.Model
	AnalysisRunID uint `gorm:"index"`
	NumberOfDays  int
	NetImported   decimal.Decimal `gorm:"type:NUMERIC"`
	NetExported   decimal.Decimal `gorm:"type:NUMERIC"`
	NetConsumed   decimal.Decimal `gorm:"type:NUMERIC"`
	NetProduced   decimal.Decimal `gorm:"type:NUMERIC"`
	BrandName     string
	PlanID        string
	PlanName      string
	DailyCharge   decimal.Decimal `gorm:"type:NUMERIC"`
	DemandCharge  decimal.Decimal `gorm:"type:NUMERIC"`

	TotalCostIE    decimal.Decimal `gorm:"type:NUMERIC"`
	ImportChargeIE decimal.Decimal `gorm:"type:NUMERIC"`
	SolarFeedInIE  decimal.Decimal `gorm:"type:NUMERIC"`

	TotalCostCP    decimal.Decimal `gorm:"type:NUMERIC"`
	ImportChargeCP decimal.Decimal `gorm:"type:NUMERIC"`
	SolarFeedInCP  decimal.Decimal `gorm:"type:NUMERIC"`

	Discounts  string
	Incentives string
	Eligibilty string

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
	EnergyMadeEasyURL     string
}
