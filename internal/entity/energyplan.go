package entity

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/keif888/eme/internal/dbid"
	"github.com/keif888/eme/internal/logger"
	"gorm.io/gorm"
)

// EnergyPlans is a helper slice type for working with groups of EnergyPlans.
type EnergyPlans []EnergyPlan

// EnergyPlan is a struct to hold the base details about an energy plan.
// It is based around https://consumerdatastandardsaustralia.github.io/standards/index.html#cdr-energy-api_schemas_tocSenergyplan
type EnergyPlan struct {
	ID                string `gorm:"primaryKey" deepcopier:"skip"`
	ProviderID        string `gorm:"index:idx_plans_provider_id;" deepcopier:"skip"`
	PlanID            string `gorm:"size:30;uniqueIndex;"`
	EffectiveFrom     *time.Time
	EffectiveTo       *time.Time
	LastUpdated       time.Time
	DisplayName       *string            `gorm:"size:150;"`
	Description       *string            `gorm:"size:150;"`
	PlanType          string             `gorm:"size:10;" copier:"Type"` // STANDING, MARKET, REGULATED
	FuelType          string             `gorm:"size:10;"`               // ELECTRICITY, GAS, DUAL
	Brand             string             `gorm:"size:150;"`
	BrandName         string             `gorm:"size:150;"`
	ApplicationUri    *string            `gorm:"size:2000;"`
	OverviewUri       *string            `gorm:"size:2000;"`
	TermsUri          *string            `gorm:"size:2000;"`
	EligibilityUri    *string            `gorm:"size:2000;"`
	PricingUri        *string            `gorm:"size:2000;"`
	BundleUri         *string            `gorm:"size:2000;"`
	CustomerType      *string            `gorm:"size:12;"` // RESIDENTIAL, BUSINESS
	Distributors      []Distributor      `gorm:"many2many:plans_distributors;foreignKey:ID;joinForeignKey:EnergyPlanID;References:ID;joinReferences:DistributorID"`
	IncludedPostcodes []IncludedPostcode `gorm:"foreignKey:EnergyPlanID"`
	ExcludedPostcodes []ExcludedPostcode `gorm:"foreignKey:EnergyPlanID"`
	CreatedAt         time.Time          `deepcopier:"skip"`
	UpdatedAt         time.Time          `deepcopier:"skip"`
	// DeletedAt         gorm.DeletedAt     `gorm:"index" deepcopier:"skip"`
}

func (d *EnergyPlan) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}

// Save will create if there is no record, or update if there is a record.
func (d *EnergyPlan) Save() (err error) {
	err = nil
	if d.PlanID == "" {
		return fmt.Errorf("energyplan: save missing planid")
	}
	ctx := context.Background()
	var ep EnergyPlan
	if ep, err = gorm.G[EnergyPlan](DB()).Where("plan_id = ?", d.PlanID).First(ctx); err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = gorm.G[EnergyPlan](DB()).Create(ctx, d)
		if err != nil {
			logger.Log.Errorln("unable to create plan", err)
			return
		}
	} else {
		if d.ID == "" {
			d.ID = ep.ID
		}
		if _, err = gorm.G[EnergyPlan](DB()).Updates(ctx, *d); err != nil {
			return err
		}
	}
	return err
}
