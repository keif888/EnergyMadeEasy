package entity

// EnergyPlans is a helper slice type for working with groups of EnergyPlans.
type EnergyPlansReceived []EnergyPlanReceived

// EnergyPlanReceived is a struct to hold just the PlanID that was received.
type EnergyPlanReceived struct {
	PlanID string `gorm:"size:30;primaryKey;"`
}
