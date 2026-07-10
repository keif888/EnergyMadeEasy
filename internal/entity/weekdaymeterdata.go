package entity

import (
	"time"
)

// WeekdayMeterData is a calculated table that sums the consumed, produced, imported and exported values for a day and hour combination, and the peak Demand in that hour.
// This is useful for bulk analysis of plan cost.
// Demand is a maximum of usage in each 1/2 hour period in an hour.
// eg. 1233, 1211, 1723, 0404 as the 15 minute interval usages, would produce a demand of 2444 * 2, which is the 1st 1/2 hour summed, and then converted to kWh.
type WeekdayMeterData struct {
	Day            string    `gorm:"primaryKey"`
	Hour           string    `gorm:"primaryKey"`
	Consumed       int       `gorm:"default:0"`
	Produced       int       `gorm:"default:0"`
	Imported       int       `gorm:"default:0"`
	Exported       int       `gorm:"default:0"`
	ControlledLoad int       `gorm:"default:0"`
	Demand         int       `gorm:"default:0"`
	Days           int       `gorm:"default:0"` // This is the number of days data used to calculate the above
	CreatedAt      time.Time `json:"-"`
}
