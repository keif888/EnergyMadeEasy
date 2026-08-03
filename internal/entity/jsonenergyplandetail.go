package entity

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/jinzhu/copier"
	"github.com/keif888/eme/internal/helpers"
	"github.com/keif888/eme/internal/logger"
	"github.com/shopspring/decimal"
)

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
		GasContract         *JSONEnergyPlanContractFull `json:"gasContract"`
		ElectricityContract *JSONEnergyPlanContractFull `json:"electricityContract"`
	} `json:"data"`
	Meta struct {
	} `json:"meta"`
	Links struct {
		Self string `json:"self"`
	} `json:"links"`
}

type JSONEnergyPlanContractFull struct {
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
	ControlledLoad *[]struct {
		DisplayName    string  `json:"displayName"`
		RateBlockUType string  `json:"rateBlockUType"`
		StartDate      *string `json:"startDate"`
		EndDate        *string `json:"endDate"`
		SingleRate     struct {
			DisplayName       string  `json:"displayName"`
			Description       *string `json:"description"`
			DailySupplyCharge *string `json:"dailySupplyCharge"`
			Rates             []struct {
				UnitPrice   string           `json:"unitPrice"`
				MeasureUnit *string          `json:"measureUnit"`
				Volume      *decimal.Decimal `json:"volume"`
			} `json:"rates"`
			Period *string `json:"period"`
		} `json:"singleRate"`
		TimeOfUseRates *[]struct {
			DisplayName       string  `json:"displayName"`
			Description       *string `json:"description"`
			DailySupplyCharge *string `json:"dailySupplyCharge"`
			Rates             []struct {
				UnitPrice   string           `json:"unitPrice"`
				MeasureUnit *string          `json:"measureUnit"`
				Volume      *decimal.Decimal `json:"volume"`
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
	SolarFeedInTariff *[]struct {
		DisplayName  string  `json:"displayName"`
		Description  string  `json:"description"`
		StartDate    *string `json:"startDate"`
		EndDate      *string `json:"endDate"`
		Scheme       string  `json:"scheme"`
		PayerType    string  `json:"payerType"`
		TariffUType  string  `json:"tariffUType"`
		SingleTariff *struct {
			Rates []struct {
				UnitPrice   string          `json:"unitPrice"`
				MeasureUnit *string         `json:"measureUnit"`
				Volume      decimal.Decimal `json:"volume"`
			} `json:"rates"`
			Period string `json:"period"`
		} `json:"singleTariff"`
		TimeVaryingTariffs *[]struct {
			Type        string `json:"type"`
			DisplayName string `json:"displayName"`
			Rates       []struct {
				UnitPrice   string          `json:"unitPrice"`
				MeasureUnit *string         `json:"measureUnit"`
				Volume      decimal.Decimal `json:"volume"`
			} `json:"rates"`
			Period         string `json:"period"`
			TimeVariations []struct {
				Days      []string `json:"days"`
				StartTime string   `json:"startTime"`
				EndTime   string   `json:"endTime"`
			} `json:"timeVariations"`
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
			UnitPrice   string          `json:"unitPrice"`
			MeasureUnit *string         `json:"measureUnit"`
			Volume      decimal.Decimal `json:"volume"`
		} `json:"bandedDailySupplyCharges"`
		TimeZone       *string `json:"timeZone"`
		RateBlockUType string  `json:"rateBlockUType"`
		SingleRate     *struct {
			DisplayName      string  `json:"displayName"`
			Description      *string `json:"description"`
			GeneralUnitPrice *string `json:"generalUnitPrice"`
			Rates            []struct {
				UnitPrice   string           `json:"unitPrice"`
				MeasureUnit *string          `json:"measureUnit"`
				Volume      *decimal.Decimal `json:"volume"` // ToDo: NEX1119449SRE1@EME has 27.4 in this field and errors out.
			} `json:"rates"`
			Period string `json:"period"`
		} `json:"singleRate"`
		TimeOfUseRates *[]struct {
			DisplayName string `json:"displayName"`
			Description string `json:"description"`
			Rates       []struct {
				UnitPrice   string           `json:"unitPrice"`
				MeasureUnit *string          `json:"measureUnit"`
				Volume      *decimal.Decimal `json:"volume"`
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
			MeasureUnit       *string  `json:"measureUnit"`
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
}

// LoadFile loads the json data from fileName into ep
func (ep *JSONEnergyPlanDetailV3) LoadFile(fileName string) (err error) {
	planJson, err := os.ReadFile(fileName)
	if err != nil {
		logger.Log.Errorln("jsonenergyplandetail: unable to read file", fileName)
		return err
	}

	err = json.Unmarshal(planJson, ep)
	if err != nil {
		logger.Log.Errorln("jsonenergyplandetail: unable to unmarshal file", fileName)
		return err
	}
	return nil
}

func (jep *JSONEnergyPlanDetailV3) PopulateEnergyPlan() (eplan *EnergyPlan, epdetail *EnergyPlanDetail, err error) {
	ep := EnergyPlan{}
	epd := EnergyPlanDetail{}

	plan := jep.Data

	err = copier.Copy(&ep, &plan)
	if err != nil {
		logger.Log.Errorln("jsonenergyplandetail: unable to copier base from plan", plan.PlanID)
		return nil, nil, err
	}

	if plan.AdditionalInformation != nil {
		err = copier.Copy(&ep, &plan.AdditionalInformation)
		if err != nil {
			logger.Log.Errorln("jsonenergyplandetail: unable to copier Distributors from plan", plan.PlanID)
			return nil, nil, err
		}
	}
	if plan.Geography != nil {
		ep.Distributors = []Distributor{}
		for _, distributor := range plan.Geography.Distributors {
			ep.Distributors = append(ep.Distributors, Distributor{DistributorName: distributor})
		}
		if plan.Geography.ExcludedPostcodes != nil {
			ep.ExcludedPostcodes = []ExcludedPostcode{}
			for _, postcode := range *plan.Geography.ExcludedPostcodes {
				ep.ExcludedPostcodes = append(ep.ExcludedPostcodes, ExcludedPostcode{Postcode: postcode})
			}
		}
		if plan.Geography.IncludedPostcodes != nil {
			ep.IncludedPostcodes = []IncludedPostcode{}
			for _, postcode := range *plan.Geography.IncludedPostcodes {
				ep.IncludedPostcodes = append(ep.IncludedPostcodes, IncludedPostcode{Postcode: postcode})
			}
		}
	}

	if plan.MeteringCharges != nil {
		err = copier.Copy(&epd.MeteringCharges, &plan.MeteringCharges)
		if err != nil {
			logger.Log.Errorln("jsonenergyplandetail: unable to copier IncludedPostcodes from plan", plan.PlanID)
			return nil, nil, err
		}
	}

	if plan.GasContract != nil {
		if epd.GasContract, err = PopulateEnergyPlanContract(plan.GasContract); err != nil {
			logger.Log.Errorln("jsonenergyplandetail: PopulateEnergyPlanContract failed")
			return
		}
	}
	if plan.ElectricityContract != nil {
		if epd.ElectricityContract, err = PopulateEnergyPlanContract(plan.ElectricityContract); err != nil {
			logger.Log.Errorln("jsonenergyplandetail: PopulateEnergyPlanContract failed")
			return
		}
	}
	return &ep, &epd, err
}

func PopulateEnergyPlanContract(jepcf *JSONEnergyPlanContractFull) (epcf *EnergyPlanContractFull, err error) {
	epcf = &EnergyPlanContractFull{}
	err = copier.Copy(&epcf, jepcf)
	if err != nil {
		logger.Log.Errorln("jsonenergyplandetail: unable to copier base from energy contract")
		return epcf, err
	}

	epcf.PaymentOptions = []PaymentOption{}
	for _, value := range jepcf.PaymentOption {
		epcf.PaymentOptions = append(epcf.PaymentOptions, PaymentOption{PaymentOptionName: value})
	}
	if jepcf.IntrinsicGreenPower != nil {
		epcf.GreenPercentage = &jepcf.IntrinsicGreenPower.GreenPercentage
	}
	// Fix ControlledLoad.TimeOfUseRates.TimeOfUse.Days
	// This assumes that the copier has put the required bits in place
	if jepcf.ControlledLoad != nil {
		for clnum, cl := range *jepcf.ControlledLoad {
			if cl.TimeOfUseRates != nil {
				for tournum, tour := range *cl.TimeOfUseRates {
					for tounum, tou := range tour.TimeOfUse {
						if tou.Days != nil {
							days := []Day{}
							for _, day := range *tou.Days {
								days = append(days, Day{DayName: day})
							}
							(*epcf.ControlledLoads[clnum].TimeOfUseRates)[tournum].TimeOfUses[tounum].Days = &days
						}
					}
				}
			}
		}
	}
	// Fix SolarFeedInTariff.TimeVaryingTariffs.TimeVariations.Days
	// This assumes that the copier has put the required bits in place
	if jepcf.SolarFeedInTariff != nil {
		for clnum, cl := range *jepcf.SolarFeedInTariff {
			if cl.SingleTariff != nil {
				epcf.SolarFeedInTariffs[clnum].SingleTariffRates = &[]Rate{}
				if err = copier.Copy(epcf.SolarFeedInTariffs[clnum].SingleTariffRates, &cl.SingleTariff.Rates); err != nil {
					logger.Log.Errorln("jsonenergyplandetail: unable to copier single tariff rates")
					return
				}
				epcf.SolarFeedInTariffs[clnum].SingleTariffPeriod = &cl.SingleTariff.Period
			}
			if cl.TimeVaryingTariffs != nil {
				for tournum, tour := range *cl.TimeVaryingTariffs {
					for tounum, tou := range tour.TimeVariations {
						if tou.Days != nil {
							days := []Day{}
							for _, day := range tou.Days {
								days = append(days, Day{DayName: day})
							}
							(*epcf.SolarFeedInTariffs[clnum].TimeVaryingTariffs)[tournum].TimeVariations[tounum].Days = days
						}
					}
				}
			}
		}
	}
	// Fix TariffPeriod.TimeOfUseRates.TimeOfUse.Days
	// This assumes that the copier has put the required bits in place
	for clnum, cl := range jepcf.TariffPeriod {
		if cl.TimeOfUseRates != nil {
			for tournum, tour := range *cl.TimeOfUseRates {
				for tounum, tou := range tour.TimeOfUse {
					if tou.Days != nil {
						days := []Day{}
						for _, day := range tou.Days {
							days = append(days, Day{DayName: day})
						}
						(*epcf.TariffPeriods[clnum].TimeOfUseRates)[tournum].TimeOfUses[tounum].Days = &days
					}
				}
			}
		}
		if cl.DemandCharges != nil {
			for tournum, tour := range *cl.DemandCharges {
				if tour.Days != nil {
					days := []Day{}
					for _, day := range tour.Days {
						days = append(days, Day{DayName: day})
					}
					(*epcf.TariffPeriods[clnum].DemandCharges)[tournum].Days = &days
				}
			}
		}
	}

	epcf.MeterTypes = []MeterType{}
	for _, value := range jepcf.MeterTypes {
		epcf.MeterTypes = append(epcf.MeterTypes, MeterType{MeterTypeName: value})
	}
	epcf.BillFrequencies = []BillFrequency{}
	for _, value := range jepcf.BillFrequency {
		epcf.BillFrequencies = append(epcf.BillFrequencies, BillFrequency{BillFrequencyName: value})
	}

	return epcf, nil
}

func GetPlan(provider string, planID string, outputFileName string) (plan JSONEnergyPlanDetailV3, err error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	url := helpers.BuildEMEUrl(provider, false, 0, 0, planID)

	var req *http.Request
	req, err = http.NewRequest("GET", url, nil)
	if err != nil {
		logger.Log.Errorf("getplan: failed to setup request: %v\n", err)
		return
	}
	req.Header.Add("x-v", "3")
	req.Header.Add("x-min-v", "1")
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Accept-Encoding", "gzip")

	resp, err := client.Do(req)
	if err != nil {
		return plan, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		logger.Log.Errorf("getplan: received bad status code: %d\n", resp.StatusCode)
		err = fmt.Errorf("getplan: received bad status code: %d\n", resp.StatusCode)
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Log.Errorf("getplan: failed to read response body: %v\n", err)
		return
	}

	plan = JSONEnergyPlanDetailV3{}
	if outputFileName != "" {
		if err = os.WriteFile(outputFileName, body, os.ModePerm); err != nil {
			logger.Log.Errorf("getplan: failed to write body to %s with %v", outputFileName, err)
			return
		}
	}
	err = json.Unmarshal(body, &plan)
	if err != nil {
		logger.Log.Errorf("getplan: failed to unmarshal body: %v\n", err)
		return
	}
	return
}
