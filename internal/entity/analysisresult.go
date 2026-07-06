package entity

import "time"

type AnalysisResult struct {
	AnalysisRun        int       `gorm:"primaryKey"`
	AnalysisDateTime   time.Time `gorm:"primaryKey"`
	NumberOfDays       int
	Imported           string
	Exported           string
	Consumed           string
	Produced           string
	NetConsumed        string
	NetProduced        string
	BrandName          string
	PlanID             string
	PlanName           string
	TotalCost          string
	DailyCharge        string
	DemandCharge       string
	ImportCharge       string
	SolarFeedIn        string
	UnhandledDiscounts string
}
