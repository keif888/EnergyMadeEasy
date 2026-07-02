package entity

type IncludedPostcode struct {
	Postcode     string `gorm:"size:4;primaryKey;"`
	EnergyPlanID string `gorm:"primaryKey;"`
}

type ExcludedPostcode struct {
	Postcode     string `gorm:"size:4;primaryKey;"`
	EnergyPlanID string `gorm:"primaryKey;"`
}
