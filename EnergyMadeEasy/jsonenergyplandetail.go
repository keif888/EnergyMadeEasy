package energymadeeasy

import "time"

type JSONEnergyPlanDetailV3 struct {
	Data struct {
		PlanID                string     `json:"planID"`
		EffectiveFrom         *time.Time `json:"effectiveFrom"`
		EffectiveTo           *time.Time `json:"effectiveTo"`
		LastUpdated           time.Time  `json:"lastUpdated"`
		DisplayName           *string    `json:"displayName"`
		Description           *string    `json:"description"`
		Type                  string     `json:"type"`
		FuelType              string     `json:"fuelType"`
		Brand                 string     `json:"brand"`
		BrandName             string     `json:"brandName"`
		ApplicationUri        *string    `json:"applicationUri"`
		AdditionalInformation *struct {
			OverviewUri    *string `json:"overviewUri"`
			TermsUri       *string `json:"termsUri"`
			EligibilityUri *string `json:"eligibilityUri"`
			PricingUri     *string `json:"pricingUri"`
			BundleUri      *string `json:"bundleUri"`
		}
		CustomerType *string `json:"customerType"`
		Geography    *struct {
			ExcludedPostcodes *[]string `json:"excludedPostcodes"`
			IncludedPostcodes *[]string `json:"includedPostcodes"`
			Distributors      []string  `json:"distributors"`
		} `json:"geography"`
		MeteringCharges *[]struct {
			DisplayName  string  `json:"displayName"`
			Description  *string `json:"description"`
			MinimumValue string  `json:"minimumValue"`
			MaximumValue *string `json:"maximumValue"`
			Period       *string `json:"period"`
		} `json:"meteringCharges"`
		GasContract *struct {
			AdditionalFeeInformation *string  `json:"additionalFeeInformation"`
			PricingModel             string   `json:"pricingModel"`
			TimeZone                 *string  `json:"timeZone"`
			IsFixed                  bool     `json:"isFixed"`
			Variation                *string  `json:"variation"`
			OnExpiryDescription      *string  `json:"onExpiryDescription"`
			PaymentOption            []string `json:"paymentOption"`
			IntrinsicGreenPower      *struct {
				GreenPercentage string `json:"greenPercentage"`
			} `json:"intrinsicGreenPower"`
			ControlledLoad []struct {
				DisplayName    string  `json:"displayName"`
				RateBlockUType string  `json:"rateBlockUType"`
				StartDate      *string `json:"startDate"`
				EndDate        *string `json:"endDate"`
				SingleRate     struct {
					DisplayName       string  `json:"displayName"`
					Description       *string `json:"description"`
					DailySupplyCharge *string `json:"dailySupplyCharge"`
					Rates             []struct {
						UnitPrice   string  `json:"unitPrice"`
						MeasureUnit *string `json:"measureUnit"`
						Volume      *int    `json:"volume"`
					} `json:"rates"`
					Period *string `json:"period"`
				} `json:"singleRate"`
				TimeOfUseRates *[]struct {
					DisplayName       string  `json:"displayName"`
					Description       *string `json:"description"`
					DailySupplyCharge *string `json:"dailySupplyCharge"`
					Rates             []struct {
						UnitPrice   string  `json:"unitPrice"`
						MeasureUnit *string `json:"measureUnit"`
						Volume      *int    `json:"volume"`
					} `json:"rates"`
					Period    *string `json:"period"`
					TimeOfUse []struct {
						Days              *[]string `json:"days"`
						StartTime         *string   `json:"startTime"`
						EndTime           *string   `json:"endTime"`
						AdditionalInfo    *string   `json:"additionalInfo"`
						AdditionalInfoUri *string   `json:"additionalInfoUri"`
					} `json:"timeOfUse"`
					Type string `json:"type"`
				} `json:"timeOfUseRates"`
			} `json:"controlledLoad"`
			Incentives *[]struct {
				DisplayName string  `json:"displayName"`
				Description string  `json:"description"`
				Category    string  `json:"category"`
				Eligibility *string `json:"eligibility"`
			} `json:"incentives"`
			Discounts *[]struct {
				DisplayName   string  `json:"displayName"`
				Description   string  `json:"description"`
				Type          string  `json:"type"`
				Category      string  `json:"category"`
				EndDate       *string `json:"endDate"`
				MethodUType   string  `json:"methodUType"`
				PercentOfBill *struct {
					Rate string `json:"rate"`
				} `json:"percentOfBill"`
				PercentOfUse *struct {
					Rate string `json:"rate"`
				} `json:"percentOfUse"`
				FixedAmount *struct {
					Amount string `json:"amount"`
				} `json:"fixedAmount"`
				PercentOverThreshold *struct {
					Rate        string `json:"rate"`
					UsageAmount string `json:"usageAmount"`
				} `json:"percentOverThreshold"`
			}
			GreenPowerCharges *[]struct {
				DisplayName string  `json:"displayName"`
				Description *string `json:"description"`
				Scheme      string  `json:"scheme"`
				Type        string  `json:"type"`
				Tiers       []struct {
					PercentGreen string  `json:"percentGreen"`
					Rate         *string `json:"rate"`
					Amount       *string `json:"amount"`
				} `json:"tiers"`
			} `json:"greenPowerCharges"`
			Eligibility []struct {
				Type        string `json:"type"`
				Description string `json:"description"`
				Information string `json:"information"`
			} `json:"eligibility"`
			Fees []struct {
				Type        string  `json:"type"`
				Term        string  `json:"term"`
				Amount      *string `json:"amount"`
				Rate        *string `json:"rate"`
				Description *string `json:"description"`
			} `json:"fees"`
			SolarFeedInTariff []struct {
				DisplayName  string  `json:"displayName"`
				Description  string  `json:"description"`
				StartDate    *string `json:"startDate"`
				EndDate      *string `json:"endDate"`
				Scheme       string  `json:"scheme"`
				PayerType    string  `json:"payerType"`
				TariffUType  string  `json:"tariffUType"`
				SingleTariff struct {
					Rates []struct {
						UnitPrice   string `json:"unitPrice"`
						MeasureUnit string `json:"measureUnit"`
						Volume      int    `json:"volume"`
					} `json:"rates"`
					Period string `json:"period"`
				} `json:"singleTariff"`
				TimeVaryingTariffs struct {
					Type        string `json:"type"`
					DisplayName string `json:"displayName"`
					Rates       []struct {
						UnitPrice   string `json:"unitPrice"`
						MeasureUnit string `json:"measureUnit"`
						Volume      int    `json:"volume"`
					} `json:"rates"`
					Period         string `json:"period"`
					TimeVariations struct {
						Days      string `json:"days"`
						StartTime string `json:"startTime"`
						EndTime   string `json:"endTime"`
					}
				} `json:"timeVaryingTariffs"`
			} `json:"solarFeedInTariff"`
			TariffPeriod []struct {
				Type                     *string `json:"type"`
				DisplayName              string  `json:"displayName"`
				StartDate                string  `json:"startDate"`
				EndDate                  string  `json:"endDate"`
				DailySupplyChargeType    string  `json:"dailySupplyChargeType"`
				DailySupplyCharge        string  `json:"dailySupplyCharge"`
				BandedDailySupplyCharges *[]struct {
					UnitPrice   string `json:"unitPrice"`
					MeasureUnit string `json:"measureUnit"`
					Volume      int    `json:"volume"`
				} `json:"bandedDailySupplyCharges"`
				TimeZone       *string `json:"timeZone"`
				RateBlockUType string  `json:"rateBlockUType"`
				SingleRate     *struct {
					DisplayName      string  `json:"displayName"`
					Description      *string `json:"description"`
					GeneralUnitPrice *string `json:"generalUnitPrice"`
					Rates            []struct {
						UnitPrice   string `json:"unitPrice"`
						MeasureUnit string `json:"measureUnit"`
						Volume      *int   `json:"volume"`
					} `json:"rates"`
					Period string `json:"period"`
				} `json:"singleRate"`
				TimeOfUseRates []struct {
					DisplayName string `json:"displayName"`
					Description string `json:"description"`
					Rates       []struct {
						UnitPrice   string `json:"unitPrice"`
						MeasureUnit string `json:"measureUnit"`
						Volume      *int   `json:"volume"`
					} `json:"rates"`
					Period    string `json:"period"`
					TimeOfUse []struct {
						Days      []string `json:"days"`
						StartTime string   `json:"startTime"`
						EndTime   string   `json:"endTime"`
					} `json:"timeOfUse"`
					Type string `json:"type"`
				} `json:"timeOfUseRates"`
				DemandCharges *[]struct {
					DisplayName       string   `json:"displayName"`
					Description       string   `json:"description"`
					Amount            string   `json:"amount"`
					MeasureUnit       string   `json:"measureUnit"`
					StartTime         string   `json:"startTime"`
					EndTime           string   `json:"endTime"`
					Days              []string `json:"days"`
					MinDemand         string   `json:"minDemand"`
					MaxDemand         string   `json:"maxDemand"`
					MeasurementPeriod string   `json:"measurementPeriod"`
					ChargePeriod      string   `json:"chargePeriod"`
				} `json:"demandCharges"`
			} `json:"tariffPeriod"`
			TermType       *string  `json:"termType"`
			BenefitPeriod  *string  `json:"benefitPeriod"`
			Terms          string   `json:"terms"`
			MeterTypes     []string `json:"meterTypes"`
			CoolingOffDays int      `json:"coolingOffDays"`
			BillFrequency  []string `json:"billFrequency"`
		} `json:"gasContract"`
		ElectricityContract *struct {
			AdditionalFeeInformation *string  `json:"additionalFeeInformation"`
			PricingModel             string   `json:"pricingModel"`
			TimeZone                 *string  `json:"timeZone"`
			IsFixed                  bool     `json:"isFixed"`
			Variation                *string  `json:"variation"`
			OnExpiryDescription      *string  `json:"onExpiryDescription"`
			PaymentOption            []string `json:"paymentOption"`
			IntrinsicGreenPower      *struct {
				GreenPercentage string `json:"greenPercentage"`
			} `json:"intrinsicGreenPower"`
			ControlledLoad []struct {
				DisplayName    string  `json:"displayName"`
				RateBlockUType string  `json:"rateBlockUType"`
				StartDate      *string `json:"startDate"`
				EndDate        *string `json:"endDate"`
				SingleRate     struct {
					DisplayName       string  `json:"displayName"`
					Description       *string `json:"description"`
					DailySupplyCharge *string `json:"dailySupplyCharge"`
					Rates             []struct {
						UnitPrice   string  `json:"unitPrice"`
						MeasureUnit *string `json:"measureUnit"`
						Volume      *int    `json:"volume"`
					} `json:"rates"`
					Period *string `json:"period"`
				} `json:"singleRate"`
				TimeOfUseRates *[]struct {
					DisplayName       string  `json:"displayName"`
					Description       *string `json:"description"`
					DailySupplyCharge *string `json:"dailySupplyCharge"`
					Rates             []struct {
						UnitPrice   string  `json:"unitPrice"`
						MeasureUnit *string `json:"measureUnit"`
						Volume      *int    `json:"volume"`
					} `json:"rates"`
					Period    *string `json:"period"`
					TimeOfUse []struct {
						Days              *[]string `json:"days"`
						StartTime         *string   `json:"startTime"`
						EndTime           *string   `json:"endTime"`
						AdditionalInfo    *string   `json:"additionalInfo"`
						AdditionalInfoUri *string   `json:"additionalInfoUri"`
					} `json:"timeOfUse"`
					Type string `json:"type"`
				} `json:"timeOfUseRates"`
			} `json:"controlledLoad"`
			Incentives *[]struct {
				DisplayName string  `json:"displayName"`
				Description string  `json:"description"`
				Category    string  `json:"category"`
				Eligibility *string `json:"eligibility"`
			} `json:"incentives"`
			Discounts *[]struct {
				DisplayName   string  `json:"displayName"`
				Description   string  `json:"description"`
				Type          string  `json:"type"`
				Category      string  `json:"category"`
				EndDate       *string `json:"endDate"`
				MethodUType   string  `json:"methodUType"`
				PercentOfBill *struct {
					Rate string `json:"rate"`
				} `json:"percentOfBill"`
				PercentOfUse *struct {
					Rate string `json:"rate"`
				} `json:"percentOfUse"`
				FixedAmount *struct {
					Amount string `json:"amount"`
				} `json:"fixedAmount"`
				PercentOverThreshold *struct {
					Rate        string `json:"rate"`
					UsageAmount string `json:"usageAmount"`
				} `json:"percentOverThreshold"`
			}
			GreenPowerCharges *[]struct {
				DisplayName string  `json:"displayName"`
				Description *string `json:"description"`
				Scheme      string  `json:"scheme"`
				Type        string  `json:"type"`
				Tiers       []struct {
					PercentGreen string  `json:"percentGreen"`
					Rate         *string `json:"rate"`
					Amount       *string `json:"amount"`
				} `json:"tiers"`
			} `json:"greenPowerCharges"`
			Eligibility []struct {
				Type        string `json:"type"`
				Description string `json:"description"`
				Information string `json:"information"`
			} `json:"eligibility"`
			Fees []struct {
				Type        string  `json:"type"`
				Term        string  `json:"term"`
				Amount      *string `json:"amount"`
				Rate        *string `json:"rate"`
				Description *string `json:"description"`
			} `json:"fees"`
			SolarFeedInTariff []struct {
				DisplayName  string  `json:"displayName"`
				Description  string  `json:"description"`
				StartDate    *string `json:"startDate"`
				EndDate      *string `json:"endDate"`
				Scheme       string  `json:"scheme"`
				PayerType    string  `json:"payerType"`
				TariffUType  string  `json:"tariffUType"`
				SingleTariff struct {
					Rates []struct {
						UnitPrice   string `json:"unitPrice"`
						MeasureUnit string `json:"measureUnit"`
						Volume      int    `json:"volume"`
					} `json:"rates"`
					Period string `json:"period"`
				} `json:"singleTariff"`
				TimeVaryingTariffs struct {
					Type        string `json:"type"`
					DisplayName string `json:"displayName"`
					Rates       []struct {
						UnitPrice   string `json:"unitPrice"`
						MeasureUnit string `json:"measureUnit"`
						Volume      int    `json:"volume"`
					} `json:"rates"`
					Period         string `json:"period"`
					TimeVariations struct {
						Days      string `json:"days"`
						StartTime string `json:"startTime"`
						EndTime   string `json:"endTime"`
					}
				} `json:"timeVaryingTariffs"`
			} `json:"solarFeedInTariff"`
			TariffPeriod []struct {
				Type                     *string `json:"type"`
				DisplayName              string  `json:"displayName"`
				StartDate                string  `json:"startDate"`
				EndDate                  string  `json:"endDate"`
				DailySupplyChargeType    string  `json:"dailySupplyChargeType"`
				DailySupplyCharge        string  `json:"dailySupplyCharge"`
				BandedDailySupplyCharges *[]struct {
					UnitPrice   string `json:"unitPrice"`
					MeasureUnit string `json:"measureUnit"`
					Volume      int    `json:"volume"`
				} `json:"bandedDailySupplyCharges"`
				TimeZone       *string `json:"timeZone"`
				RateBlockUType string  `json:"rateBlockUType"`
				SingleRate     *struct {
					DisplayName      string  `json:"displayName"`
					Description      *string `json:"description"`
					GeneralUnitPrice *string `json:"generalUnitPrice"`
					Rates            []struct {
						UnitPrice   string `json:"unitPrice"`
						MeasureUnit string `json:"measureUnit"`
						Volume      *int   `json:"volume"`
					} `json:"rates"`
					Period string `json:"period"`
				} `json:"singleRate"`
				TimeOfUseRates []struct {
					DisplayName string `json:"displayName"`
					Description string `json:"description"`
					Rates       []struct {
						UnitPrice   string `json:"unitPrice"`
						MeasureUnit string `json:"measureUnit"`
						Volume      *int   `json:"volume"`
					} `json:"rates"`
					Period    string `json:"period"`
					TimeOfUse []struct {
						Days      []string `json:"days"`
						StartTime string   `json:"startTime"`
						EndTime   string   `json:"endTime"`
					} `json:"timeOfUse"`
					Type string `json:"type"`
				} `json:"timeOfUseRates"`
				DemandCharges *[]struct {
					DisplayName       string   `json:"displayName"`
					Description       string   `json:"description"`
					Amount            string   `json:"amount"`
					MeasureUnit       string   `json:"measureUnit"`
					StartTime         string   `json:"startTime"`
					EndTime           string   `json:"endTime"`
					Days              []string `json:"days"`
					MinDemand         string   `json:"minDemand"`
					MaxDemand         string   `json:"maxDemand"`
					MeasurementPeriod string   `json:"measurementPeriod"`
					ChargePeriod      string   `json:"chargePeriod"`
				} `json:"demandCharges"`
			} `json:"tariffPeriod"`
			TermType       *string  `json:"termType"`
			BenefitPeriod  *string  `json:"benefitPeriod"`
			Terms          string   `json:"terms"`
			MeterTypes     []string `json:"meterTypes"`
			CoolingOffDays int      `json:"coolingOffDays"`
			BillFrequency  []string `json:"billFrequency"`
		} `json:"electricityContract"`
	} `json:"data"`
	Meta struct {
	} `json:"meta"`
	Links struct {
		Self string `json:"self"`
	} `json:"links"`
}
