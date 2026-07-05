package entity

import (
	"time"
)

// RawMeterData holds the information about consumption, production, importation and exports.
// Consumed, Produced, Imported and Exported are in Wh (Watt Hours)
type RawMeterData struct {
	RecordTime time.Time `gorm:"primaryKey"`
	Interval   int       `gorm:"default:15"`
	Consumed   int       `gorm:"default:0"`
	Produced   int       `gorm:"default:0"`
	Imported   int       `gorm:"default:0"`
	Exported   int       `gorm:"default:0"`
	CreatedAt  time.Time `json:"-"`
}
