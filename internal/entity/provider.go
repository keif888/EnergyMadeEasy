package entity

import (
	"context"
	"errors"
	"time"

	"github.com/keif888/eme/internal/dbid"
	"github.com/keif888/eme/internal/logger"
	"gorm.io/gorm"
)

type Provider struct {
	ID              string `gorm:"primaryKey"`
	ProviderBrandID string `gorm:"size:30;uniqueIndex;"`
	ProviderBrand   string `gorm:"size:50"`
	ProviderName    string `gorm:"size:250"`
	CRDBrand        string `gorm:"size:50"`
	Plans           []EnergyPlan

	CreatedAt time.Time
	UpdatedAt time.Time
	// DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (d *Provider) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}

// ProviderFirstOrCreate Retrieves the Provider record (or if not found, creates it)
func ProviderFirstOrCreate(brand string, brandName string, cdrBrand string) (provider Provider, err error) {
	ctx := context.Background()
	provider, err = gorm.G[Provider](DB()).Where("provider_brand_id = ?", brand).First(ctx)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Log.Errorf("provider: get %s failed with %v", brand, err)
		return
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		provider = Provider{
			ProviderBrandID: brand,
			ProviderBrand:   brand,
			ProviderName:    brandName,
			CRDBrand:        cdrBrand,
		}
		err = gorm.G[Provider](DB()).Create(ctx, &provider)
		if err != nil {
			logger.Log.Errorf("provider: insert to provider failed %v", err)
			return
		}
	}
	return
}
