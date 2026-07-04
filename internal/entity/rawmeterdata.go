package entity

import (
	"time"
)

// RawMeterData holds the information about consumption and production.
// Consumed and Produced are in Wh (Watt Hours)
// Where available you should load the true consumption and production numbers in, as they can then be used for accurate
// analysis of energy plans.
// If only import and export numbers are available, then true analysis is not possible.
type RawMeterData struct {
	RecordTime time.Time `gorm:"primaryKey"`
	Interval   int       `gorm:"default:15"`
	Consumed   int       `gorm:"default:0"`
	Produced   int       `gorm:"default:0"`
	CreatedAt  time.Time `json:"-"`
	UpdatedAt  time.Time `json:"-"`
}
