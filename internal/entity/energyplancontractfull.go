package entity

import (
	"context"
	"errors"

	"github.com/keif888/eme/internal/dbid"
	"github.com/keif888/eme/internal/logger"
	"gorm.io/gorm"
)

type EnergyPlanContractFull struct {
	Model
	EnergyPlanID             string              `gorm:"index"`
	AdditionalFeeInformation *string             `json:"additionalFeeInformation"`
	PricingModel             string              `json:"pricingModel"`
	TimeZone                 *string             `json:"timeZone"`
	IsFixed                  bool                `json:"isFixed"`
	Variation                *string             `json:"variation"`
	OnExpiryDescription      *string             `json:"onExpiryDescription"`
	PaymentOptions           []PaymentOption     `gorm:"many2many:plancontract_payopts;"`
	GreenPercentage          *string             `json:"greenPercentage"`
	ControlledLoads          []ControlledLoad    `gorm:"foreignKey:EnergyPlanContractID" copier:"ControlledLoad"`
	Incentives               []Incentive         `gorm:"many2many:plancontract_incentives;"`
	Discounts                []Discount          `gorm:"many2many:plancontract_discounts;"`
	GreenPowerCharges        []GreenPowerCharge  `gorm:"foreignKey:EnergyPlanContractID"`
	Eligibility              []EligibilityRule   `gorm:"foreignKey:EnergyPlanContractID"`
	Fees                     []Fee               `gorm:"many2many:plancontract_fees;"`
	SolarFeedInTariffs       []SolarFeedInTariff `gorm:"many2many:plancontract_solartariffs;" copier:"SolarFeedInTariff"`
	TariffPeriods            []TariffPeriod      `gorm:"many2many:plancontract_tariffperiods;" copier:"TariffPeriod"`
	TermType                 *string             `json:"termType"`
	BenefitPeriod            *string             `json:"benefitPeriod"`
	Terms                    string              `json:"terms"`
	MeterTypes               []MeterType         `gorm:"many2many:plancontract_metertypes;"`
	CoolingOffDays           int                 `json:"coolingOffDays"`
	BillFrequencies          []BillFrequency     `gorm:"many2many:plancontract_billfrequencies;" copier:"BillFrequency"`
	ContractType             string              `gorm:"size:15;"`
}

func (d *EnergyPlanContractFull) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}

type MeterType struct {
	Model
	MeterTypeName string `gorm:"size:50;uniqueIndex;"`
}

func (d *MeterType) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = d.MeterTypeName
	}
	return
}

type BillFrequency struct {
	Model
	BillFrequencyName string `gorm:"size:50;uniqueIndex;"`
}

func (d *BillFrequency) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = d.BillFrequencyName
	}
	return
}

type PaymentOption struct {
	Model
	PaymentOptionName string `gorm:"size:20;uniqueIndex;"`
}

func (d *PaymentOption) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = d.PaymentOptionName
	}
	return
}

type ControlledLoad struct {
	Model
	DisplayName          string           `json:"displayName"`
	RateBlockUType       string           `json:"rateBlockUType"`
	StartDate            *string          `json:"startDate"`
	EndDate              *string          `json:"endDate"`
	SingleRate           *SingleRate      `gorm:"foreignKey:RateSourceID"`
	TimeOfUseRates       *[]TimeOfUseRate `gorm:"foreignKey:RateSourceID"`
	EnergyPlanContractID string
}

func (d *ControlledLoad) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}

type SingleRate struct {
	Model
	DisplayName       string  `json:"displayName"`
	Description       *string `json:"description"`
	DailySupplyCharge *string `json:"dailySupplyCharge"`
	GeneralUnitPrice  *string `json:"generalUnitPrice"`
	Rates             []Rate  `gorm:"polymorphicType:SourceField;polymorphicId:SourceID;polymorphicValue:SingleRate"`
	Period            *string `json:"period"`
	RateSourceID      string
}

func (d *SingleRate) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}

type TimeOfUseRate struct {
	Model
	DisplayName       string      `json:"displayName"`
	Description       *string     `json:"description"`
	DailySupplyCharge *string     `json:"dailySupplyCharge"`
	Rates             []Rate      `gorm:"polymorphicType:SourceField;polymorphicId:SourceID;polymorphicValue:TimeOfUseRate"`
	Period            *string     `json:"period"`
	TimeOfUses        []TimeOfUse `gorm:"foreignKey:SourceID" copier:"TimeOfUse"`
	Type              string      `json:"type"`
	RateSourceID      string
}

func (d *TimeOfUseRate) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}

type TimeOfUse struct {
	Model
	Days              *[]Day  `gorm:"many2many:timeofuse_days;"`
	StartTime         *string `json:"startTime"`
	EndTime           *string `json:"endTime"`
	AdditionalInfo    *string `json:"additionalInfo"`
	AdditionalInfoUri *string `json:"additionalInfoUri"`
	SourceID          string
}

func (d *TimeOfUse) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}

type Rate struct {
	Model
	UnitPrice   string  `json:"unitPrice"`
	MeasureUnit *string `gorm:"default:KWH;" json:"measureUnit"`
	Volume      *int    `json:"volume"`
	SourceID    string
	SourceField string
}

func (d *Rate) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}

type Day struct {
	Model
	DayName string `gorm:"uniqueIndex"`
}

func (d *Day) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = d.DayName
	}
	return
}

type Incentive struct {
	Model
	IncentiveHash string  `gorm:"uniqueIndex" json:"-"`
	DisplayName   string  `json:"displayName"`
	Description   string  `json:"description"`
	Category      string  `json:"category"`
	Eligibility   *string `json:"eligibility"`
}

func (d *Incentive) BeforeCreate(tx *gorm.DB) (err error) {
	if d.IncentiveHash == "" {
		d.IncentiveHash = dbid.DBHash(d)
	}
	if d.ID == "" {
		ctx := context.Background()
		if found, err := gorm.G[Incentive](DB()).Where("incentive_hash = ?", d.IncentiveHash).First(ctx); err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Log.Error("incentive: before create error ", err)
			return err
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			d.ID = dbid.DBID()
		} else {
			d.ID = found.ID
		}
	}
	return
}

type Discount struct {
	Model
	DiscountHash                    string  `gorm:"uniqueIndex" json:"-"`
	DisplayName                     string  `json:"displayName"`
	Description                     string  `json:"description"`
	Type                            string  `json:"type"`
	Category                        string  `json:"category"`
	EndDate                         *string `json:"endDate"`
	MethodUType                     string  `json:"methodUType"`
	PercentOfBillRate               string
	PercentOfUseRate                string
	FixedAmount                     string
	PercentOverThresholdRate        string
	PercentOverThresholdUsageAmount string
}

func (d *Discount) BeforeCreate(tx *gorm.DB) (err error) {
	if d.DiscountHash == "" {
		d.DiscountHash = dbid.DBHash(d)
	}
	if d.ID == "" {
		ctx := context.Background()
		if found, err := gorm.G[Discount](DB()).Where("discount_hash = ?", d.DiscountHash).First(ctx); err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Log.Error("discount: before create error ", err)
			return err
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			d.ID = dbid.DBID()
		} else {
			d.ID = found.ID
		}
	}
	return
}

type GreenPowerCharge struct {
	Model
	DisplayName          string  `json:"displayName"`
	Description          *string `json:"description"`
	Scheme               string  `json:"scheme"`
	Type                 string  `json:"type"`
	Tiers                []Tier
	EnergyPlanContractID string
}

func (d *GreenPowerCharge) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}

type Tier struct {
	Model
	PercentGreen       string  `json:"percentGreen"`
	Rate               *string `json:"rate"`
	Amount             *string `json:"amount"`
	GreenPowerChargeID string
}

func (d *Tier) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}

type EligibilityRule struct {
	Model
	Type                 string `json:"type"`
	Description          string `json:"description"`
	Information          string `json:"information"`
	EnergyPlanContractID string
}

func (d *EligibilityRule) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}

type Fee struct {
	Model
	FeeHash     string  `gorm:"uniqueIndex" json:"-"`
	Type        string  `json:"type"`
	Term        string  `json:"term"`
	Amount      *string `json:"amount"`
	Rate        *string `json:"rate"`
	Description *string `json:"description"`
}

func (d *Fee) BeforeCreate(tx *gorm.DB) (err error) {
	if d.FeeHash == "" {
		d.FeeHash = dbid.DBHash(d)
	}
	if d.ID == "" {
		ctx := context.Background()
		if found, err := gorm.G[Fee](DB()).Where("fee_hash = ?", d.FeeHash).First(ctx); err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Log.Error("fee: before create error ", err)
			return err
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			d.ID = dbid.DBID()
		} else {
			d.ID = found.ID
		}
	}
	return
}

type SolarFeedInTariff struct {
	Model
	SolarFeedInTariffHash string  `gorm:"uniqueIndex" json:"-"`
	DisplayName           string  `json:"displayName"`
	Description           string  `json:"description"`
	StartDate             *string `json:"startDate"`
	EndDate               *string `json:"endDate"`
	Scheme                string  `json:"scheme"`
	PayerType             string  `json:"payerType"`
	TariffUType           string  `json:"tariffUType"`
	SingleTariffRates     *[]Rate `gorm:"polymorphicType:SourceField;polymorphicId:SourceID;polymorphicValue:SolarFeedInTariff"`
	SingleTariffPeriod    *string `json:"period"`
	TimeVaryingTariffs    *[]TimeVaryingTariff
}

func (d *SolarFeedInTariff) BeforeCreate(tx *gorm.DB) (err error) {
	if d.SolarFeedInTariffHash == "" {
		d.SolarFeedInTariffHash = dbid.DBHash(d)
	}
	if d.ID == "" {
		ctx := context.Background()
		if found, err := gorm.G[SolarFeedInTariff](DB()).Where("solar_feed_in_tariff_hash = ?", d.SolarFeedInTariffHash).First(ctx); err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Log.Error("solarfeedintariff: before create error ", err)
			return err
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			d.ID = dbid.DBID()
		} else {
			d.ID = found.ID
		}
	}
	return
}

type TimeVaryingTariff struct {
	Model
	Type                string          `json:"type"`
	DisplayName         string          `json:"displayName"`
	Rates               []Rate          `gorm:"polymorphicType:SourceField;polymorphicId:SourceID;polymorphicValue:TimeVaryingTariff"`
	Period              string          `json:"period"`
	TimeVariations      []TimeVariation `gorm:"many2many:timevaryingtariff_timevariations;"`
	SolarFeedInTariffID string
}

func (d *TimeVaryingTariff) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}

type TimeVariation struct {
	Model
	Days      []Day  `gorm:"many2many:timevariation_days;"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
}

func (d *TimeVariation) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}

type TariffPeriod struct {
	Model
	TariffPeriodHash         string                     `gorm:"uniqueIndex" json:"-"`
	Type                     *string                    `gorm:"default:OTHER" json:"type"`
	DisplayName              string                     `json:"displayName"`
	StartDate                string                     `json:"startDate"`
	EndDate                  string                     `json:"endDate"`
	DailySupplyChargeType    *string                    `json:"dailySupplyChargeType"`
	DailySupplyCharge        *string                    `json:"dailySupplyCharge"`
	BandedDailySupplyCharges *[]BandedDailySupplyCharge `json:"bandedDailySupplyCharges"`
	TimeZone                 *string                    `json:"timeZone"`
	RateBlockUType           string                     `json:"rateBlockUType"`
	SingleRate               *SingleRate                `gorm:"foreignKey:RateSourceID"`
	TimeOfUseRates           *[]TimeOfUseRate           `gorm:"foreignKey:RateSourceID"`
	DemandCharges            *[]DemandCharge            `json:"demandCharges"`
}

func (d *TariffPeriod) BeforeCreate(tx *gorm.DB) (err error) {
	if d.TariffPeriodHash == "" {
		d.TariffPeriodHash = dbid.DBHash(d)
	}
	if d.ID == "" {
		ctx := context.Background()
		if found, err := gorm.G[TariffPeriod](DB()).Where("tariff_period_hash = ?", d.TariffPeriodHash).First(ctx); err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Log.Error("tariffperiod: before create error ", err)
			return err
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			d.ID = dbid.DBID()
		} else {
			d.ID = found.ID
		}
	}
	return
}

type BandedDailySupplyCharge struct {
	Model
	UnitPrice      string `json:"unitPrice"`
	MeasureUnit    string `gorm:"default:DAYS" json:"measureUnit"`
	Volume         int    `json:"volume"`
	TariffPeriodID string
}

func (d *BandedDailySupplyCharge) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}

type DemandCharge struct {
	Model
	DisplayName       string `json:"displayName"`
	Description       string `json:"description"`
	Amount            string `json:"amount"`
	MeasureUnit       string `gorm:"default:KWH" json:"measureUnit"`
	StartTime         string `json:"startTime"`
	EndTime           string `json:"endTime"`
	Days              []Day  `gorm:"many2many:demandcharge_days;"`
	MinDemand         string `json:"minDemand"`
	MaxDemand         string `json:"maxDemand"`
	MeasurementPeriod string `json:"measurementPeriod"`
	ChargePeriod      string `json:"chargePeriod"`
	TariffPeriodID    string
}

func (d *DemandCharge) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}
