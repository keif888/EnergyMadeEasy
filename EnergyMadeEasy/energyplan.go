package energymadeeasy

import (
	"time"

	"gorm.io/gorm"
)

type EnergyPlan struct {
	ID                uint   `gorm:"primaryKey"`
	ProviderID        uint   `gorm:"index:idx_plans_provider_id;"`
	PlanID            string `gorm:"size:30;uniqueIndex;"`
	EffectiveFrom     *time.Time
	EffectiveTo       *time.Time
	LastUpdated       time.Time
	DisplayName       *string       `gorm:"size:150;"`
	Description       *string       `gorm:"size:150;"`
	PlanType          string        `gorm:"size:10;"` // STANDING, MARKET, REGULATED
	FuelType          string        `gorm:"size:10;"` // ELECTRICITY, GAS, DUAL
	Brand             string        `gorm:"size:150;"`
	BrandName         string        `gorm:"size:150;"`
	ApplicationUri    *string       `gorm:"size:2000;"`
	OverviewUri       *string       `gorm:"size:2000;"`
	TermsUri          *string       `gorm:"size:2000;"`
	EligibilityUri    *string       `gorm:"size:2000;"`
	PricingUri        *string       `gorm:"size:2000;"`
	BundleUri         *string       `gorm:"size:2000;"`
	CustomerType      *string       `gorm:"size:12;"` // RESIDENTIAL, BUSINESS
	Distributors      []Distributor `gorm:"many2many:plans_distributors;foreignKey:ID;joinForeignKey:EnergyPlanID;References:ID;joinReferences:DistributorID"`
	IncludedPostcodes []Postcode    `gorm:"many2many:plans_included_postcodes;foreignKey:ID;joinForeignKey:EnergyPlanID;References:ID;joinReferences:PostcodeID"`
	ExcludedPostcodes []Postcode    `gorm:"many2many:plans_excluded_postcodes;foreignKey:ID;joinForeignKey:EnergyPlanID;References:ID;joinReferences:PostcodeID"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         gorm.DeletedAt `gorm:"index"`
}
