package entity

import (
	"time"
)

// HourlyMeterData is a calculated table that sums the consumed, produced, imported and exported values for an hour, and the peak Demand in that hour.
// Demand is a maximum of usage in each 1/2 hour period in an hour.
// eg. 1233, 1211, 1723, 0404 as the 15 minute interval usages, would produce a demand of 2444 * 2, which is the 1st 1/2 hour summed, and then converted to kWh.
type HourlyMeterData struct {
	RecordDate     time.Time `gorm:"primaryKey"`
	Hour           int       `gorm:"primaryKey"`
	Day            int       `gorm:"index"`
	Consumed       int       `gorm:"default:0"`
	Produced       int       `gorm:"default:0"`
	Imported       int       `gorm:"default:0"`
	Exported       int       `gorm:"default:0"`
	ControlledLoad int       `gorm:"default:0"`
	Demand         int       `gorm:"default:0"`
	CreatedAt      time.Time `json:"-"`
}
