package entity

import (
	"time"
)

// BatteryMeterData is a working table that holds the records that have been changed by the movement of some load.
type BatteryMeterData struct {
	RecordDate time.Time `gorm:"primaryKey"`
	Hour       int       `gorm:"primaryKey"`
	Day        int       `gorm:"index"`
	Consumed   int       `gorm:"default:0"`
	Produced   int       `gorm:"default:0"`
	Imported   int       `gorm:"default:0"`
	Exported   int       `gorm:"default:0"`
	Demand     int       `gorm:"default:0"`
	CreatedAt  time.Time `json:"-"`
}
