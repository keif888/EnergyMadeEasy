package energymadeeasy

import (
	"gorm.io/gorm"
)

type EnergyPlanContractFull struct {
	gorm.Model
	EnergyPlanID             uint                `gorm:"index"`
	AdditionalFeeInformation *string             `json:"additionalFeeInformation"`
	PricingModel             string              `json:"pricingModel"`
	TimeZone                 *string             `json:"timeZone"`
	IsFixed                  bool                `json:"isFixed"`
	Variation                *string             `json:"variation"`
	OnExpiryDescription      *string             `json:"onExpiryDescription"`
	PaymentOptions           []PaymentOption     `gorm:"many2many:plancontract_payopts;"`
	GreenPercentage          *string             `json:"greenPercentage"`
	ControlledLoads          []ControlledLoad    `gorm:"foreignKey:EnergyPlanID"`
	Incentives               []Incentive         `gorm:"many2many:plancontract_incentives;"`
	Discounts                []Discount          `gorm:"many2many:plancontract_discounts;"`
	GreenPowerCharges        []GreenPowerCharge  `gorm:"foreignKey:EnergyPlanID"`
	Eligibility              []EligibilityRule   `gorm:"foreignKey:EnergyPlanID"`
	Fees                     []Fee               `gorm:"many2many:plancontract_fees;"`
	SolarFeedInTariffs       []SolarFeedInTariff `gorm:"many2many:plancontract_solartariffs;"`
	TariffPeriods            []TariffPeriod      `gorm:"many2many:plancontract_tariffperiods;"`
	TermType                 *string             `json:"termType"`
	BenefitPeriod            *string             `json:"benefitPeriod"`
	Terms                    string              `json:"terms"`
	MeterTypes               []MeterType         `gorm:"many2many:plancontract_metertypes;"`
	CoolingOffDays           int                 `json:"coolingOffDays"`
	BillFrequencies          []BillFrequency     `gorm:"many2many:plancontract_billfrequencies;"`
}

type MeterType struct {
	gorm.Model
	MeterTypeName string `gorm:"size:50;uniqueIndex;"`
}

type BillFrequency struct {
	gorm.Model
	BillFrequencyName string `gorm:"size:50;uniqueIndex;"`
}

type PaymentOption struct {
	gorm.Model
	PaymentOptionName string `gorm:"size:20;uniqueIndex;"`
}

type ControlledLoad struct {
	gorm.Model
	DisplayName    string           `json:"displayName"`
	RateBlockUType string           `json:"rateBlockUType"`
	StartDate      *string          `json:"startDate"`
	EndDate        *string          `json:"endDate"`
	SingleRate     SingleRate       `gorm:"foreignKey:RateSourceID"`
	TimeOfUseRates *[]TimeOfUseRate `gorm:"foreignKey:RateSourceID"`
	EnergyPlanID   uint
}

type SingleRate struct {
	gorm.Model
	DisplayName       string  `json:"displayName"`
	Description       *string `json:"description"`
	DailySupplyCharge *string `json:"dailySupplyCharge"`
	GeneralUnitPrice  *string `json:"generalUnitPrice"`
	Rates             []Rate  `gorm:"foreignKey:SourceID"`
	Period            *string `json:"period"`
	RateSourceID      uint
}

type TimeOfUseRate struct {
	gorm.Model
	DisplayName       string      `json:"displayName"`
	Description       *string     `json:"description"`
	DailySupplyCharge *string     `json:"dailySupplyCharge"`
	Rates             []Rate      `gorm:"foreignKey:SourceID"`
	Period            *string     `json:"period"`
	TimeOfUses        []TimeOfUse `gorm:"foreignKey:SourceID"`
	Type              string      `json:"type"`
	RateSourceID      uint
}

type TimeOfUse struct {
	gorm.Model
	Days              *[]Day  `gorm:"many2many:timeofuse_days;"`
	StartTime         *string `json:"startTime"`
	EndTime           *string `json:"endTime"`
	AdditionalInfo    *string `json:"additionalInfo"`
	AdditionalInfoUri *string `json:"additionalInfoUri"`
	SourceID          uint
}

type Rate struct {
	gorm.Model
	UnitPrice   string  `json:"unitPrice"`
	MeasureUnit *string `json:"measureUnit"`
	Volume      *int    `json:"volume"`
	SourceID    uint
}

type Day struct {
	gorm.Model
	DayName string `gorm:"uniqueIndex"`
}

type Incentive struct {
	gorm.Model
	IncentiveHash string  `gorm:"uniqueIndex"`
	DisplayName   string  `json:"displayName"`
	Description   string  `json:"description"`
	Category      string  `json:"category"`
	Eligibility   *string `json:"eligibility"`
}

type Discount struct {
	gorm.Model
	DiscountHash                    string  `gorm:"uniqueIndex"`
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

type GreenPowerCharge struct {
	gorm.Model
	DisplayName  string  `json:"displayName"`
	Description  *string `json:"description"`
	Scheme       string  `json:"scheme"`
	Type         string  `json:"type"`
	Tiers        []Tier
	EnergyPlanID uint
}

type Tier struct {
	gorm.Model
	PercentGreen       string  `json:"percentGreen"`
	Rate               *string `json:"rate"`
	Amount             *string `json:"amount"`
	GreenPowerChargeID uint
}

type EligibilityRule struct {
	gorm.Model
	Type         string `json:"type"`
	Description  string `json:"description"`
	Information  string `json:"information"`
	EnergyPlanID uint
}

type Fee struct {
	gorm.Model
	FeeHash     string  `gorm:"uniqueIndex"`
	Type        string  `json:"type"`
	Term        string  `json:"term"`
	Amount      *string `json:"amount"`
	Rate        *string `json:"rate"`
	Description *string `json:"description"`
}

type SolarFeedInTariff struct {
	gorm.Model
	SolarFeedInTariffHash string  `gorm:"uniqueIndex"`
	DisplayName           string  `json:"displayName"`
	Description           string  `json:"description"`
	StartDate             *string `json:"startDate"`
	EndDate               *string `json:"endDate"`
	Scheme                string  `json:"scheme"`
	PayerType             string  `json:"payerType"`
	TariffUType           string  `json:"tariffUType"`
	SingleTariffRates     []Rate  `gorm:"foreignKey:SourceID"`
	SingleTariffPeriod    string  `json:"period"`
	TimeVaryingTariffs    []TimeVaryingTariff
}

type TimeVaryingTariff struct {
	gorm.Model
	Type                string          `json:"type"`
	DisplayName         string          `json:"displayName"`
	Rates               []Rate          `gorm:"foreignKey:SourceID"`
	Period              string          `json:"period"`
	TimeVariations      []TimeVariation `gorm:"many2many:timevaryingtariff_timevariations;"`
	SolarFeedInTariffID uint
}

type TimeVariation struct {
	gorm.Model
	Days      string `json:"days"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
}

type TariffPeriod struct {
	gorm.Model
	TariffPeriodHash         string  `gorm:"uniqueIndex"`
	Type                     *string `json:"type"`
	DisplayName              string  `json:"displayName"`
	StartDate                string  `json:"startDate"`
	EndDate                  string  `json:"endDate"`
	DailySupplyChargeType    string  `json:"dailySupplyChargeType"`
	DailySupplyCharge        string  `json:"dailySupplyCharge"`
	BandedDailySupplyCharges []BandedDailySupplyCharge
	TimeZone                 *string         `json:"timeZone"`
	RateBlockUType           string          `json:"rateBlockUType"`
	SingleRate               SingleRate      `gorm:"foreignKey:RateSourceID"`
	TimeOfUseRates           []TimeOfUseRate `gorm:"foreignKey:RateSourceID"`
	DemandCharges            DemandCharge
}

type BandedDailySupplyCharge struct {
	gorm.Model
	UnitPrice      string `json:"unitPrice"`
	MeasureUnit    string `json:"measureUnit"`
	Volume         int    `json:"volume"`
	TariffPeriodID uint
}

type DemandCharge struct {
	gorm.Model
	DisplayName       string `json:"displayName"`
	Description       string `json:"description"`
	Amount            string `json:"amount"`
	MeasureUnit       string `json:"measureUnit"`
	StartTime         string `json:"startTime"`
	EndTime           string `json:"endTime"`
	Days              []Day  `gorm:"many2many:demandcharge_days;"`
	MinDemand         string `json:"minDemand"`
	MaxDemand         string `json:"maxDemand"`
	MeasurementPeriod string `json:"measurementPeriod"`
	ChargePeriod      string `json:"chargePeriod"`
	TariffPeriodID    uint
}
