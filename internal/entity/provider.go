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
func ProviderFirstOrCreate(brand string, brandName string) (provider Provider, err error) {
	ctx := context.Background()
	provider, err = gorm.G[Provider](DB()).Where("provider_brand_id = ?", brand).First(ctx)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Log.Errorf("get %s failed with %s", brand, err.Error())
		return
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		provider = Provider{
			ProviderBrandID: brand,
			ProviderBrand:   brand,
			ProviderName:    brandName,
		}
		err = gorm.G[Provider](DB()).Create(ctx, &provider)
		if err != nil {
			logger.Log.Errorln("insert to provider failed")
			logger.Log.Errorln(err.Error())
			return
		}
	}
	return
}
