package entity

import (
	"context"
	"time"

	"github.com/keif888/eme/internal/logger"
	"gorm.io/gorm"
)

type AnalysisRun struct {
	gorm.Model
	AnalysisDateTime         time.Time
	Type                     string
	Postcode                 string
	Business                 bool
	Plan                     string
	ControlledLoad           bool
	Demand                   bool
	SingleRate               bool
	Distributor              string
	BatteryCapacity          int
	BatteryReserve           int
	BatteryGrid              bool
	BatteryChargeEffiency    int
	BatteryDishargeEffiency  int
	MaxGridDraw              int
	MaxGridExport            int
	FixedOrDynamic           bool
	FixedContributionPercent int
	DynamicContribution      int
	AnalysisResults          []AnalysisResult `gorm:"foreignKey:AnalysisRunID"`
}

func CreateAnalysisRun(analysisType string, postcode string, business bool, plan string, cl bool, demand bool, sr bool, distributor string, batcap int64, batres int64, batgrid bool,
	batcharge int64, batdischarge int64, maxgriddraw int64, maxgridexport int64, fixed bool, fc int64, dc int64) (runID uint, err error) {
	ar := AnalysisRun{
		AnalysisDateTime:         time.Now(),
		Type:                     analysisType,
		Postcode:                 postcode,
		Business:                 business,
		Plan:                     plan,
		ControlledLoad:           cl,
		Demand:                   demand,
		SingleRate:               sr,
		Distributor:              distributor,
		BatteryCapacity:          int(batcap),
		BatteryReserve:           int(batres),
		BatteryGrid:              batgrid,
		BatteryChargeEffiency:    int(batcharge),
		BatteryDishargeEffiency:  int(batdischarge),
		MaxGridDraw:              int(maxgriddraw),
		MaxGridExport:            int(maxgridexport),
		FixedOrDynamic:           fixed,
		FixedContributionPercent: int(fc),
		DynamicContribution:      int(dc),
	}
	if err = gorm.G[AnalysisRun](DB()).Create(context.Background(), &ar); err != nil {
		logger.Log.Errorf("CreateAnalysisRun: database record create failed with %v", err)
		return 0, err
	}
	return ar.ID, err
}
