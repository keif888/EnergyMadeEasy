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
)

type JSONEnergyPlans struct {
	Data struct {
		Plans []struct {
			PlanID                string     `json:"planID"`
			EffectiveFrom         time.Time  `json:"effectiveFrom"`
			EffectiveTo           *time.Time `json:"effectiveTo"`
			LastUpdated           time.Time  `json:"lastUpdated"`
			DisplayName           string     `json:"displayName"`
			Description           string     `json:"description"`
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
			CustomerType string `json:"customerType"`
			Geography    *struct {
				ExcludedPostcodes *[]string `json:"excludedPostcodes"`
				IncludedPostcodes *[]string `json:"includedPostcodes"`
				Distributors      []string  `json:"distributors"`
			} `json:"geography"`
		} `json:"plans"`
	} `json:"data"`
	Meta struct {
		TotalRecords int `json:"totalRecords"`
		TotalPages   int `json:"totalPages"`
	} `json:"meta"`
	Links struct {
		Self  string  `json:"self"`
		First *string `json:"first"`
		Prev  *string `json:"prev"`
		Next  *string `json:"next"`
		Last  *string `json:"last"`
	} `json:"links"`
}

// LoadFile loads the json data from fileName into jep
func (jep *JSONEnergyPlans) LoadFile(fileName string) (err error) {
	planJson, err := os.ReadFile(fileName)
	if err != nil {
		logger.Log.Errorln("jsonenergyplan: unable to read file", fileName)
		return err
	}

	err = json.Unmarshal(planJson, jep)
	if err != nil {
		logger.Log.Errorln("jsonenergyplan: unable to unmarshal file", fileName)
		return err
	}
	return nil
}

func (jep *JSONEnergyPlans) PopulateEnergyPlans() (eps *EnergyPlans, err error) {
	if len(jep.Data.Plans) == 0 {
		return &EnergyPlans{}, nil
	}

	eplans := EnergyPlans{}

	for _, plan := range jep.Data.Plans {
		ep := EnergyPlan{}
		err = copier.Copy(&ep, &plan)
		if err != nil {
			logger.Log.Errorln("jsonenergyplan: unable to copier base from plan", plan.PlanID)
			return nil, err
		}

		if plan.AdditionalInformation != nil {
			err = copier.Copy(&ep, &plan.AdditionalInformation)
			if err != nil {
				logger.Log.Errorln("jsonenergyplan: unable to copier Distributors from plan", plan.PlanID)
				return nil, err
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

		eplans = append(eplans, ep)
	}

	return &eplans, nil
}

func GetPlans(provider string, page int) (plans JSONEnergyPlans, err error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	url := helpers.BuildEMEUrl(provider, true, page, 400, "")

	var req *http.Request
	req, err = http.NewRequest("GET", url, nil)
	if err != nil {
		logger.Log.Errorf("getplans: failed to setup request: %v\n", err)
		return
	}
	req.Header.Add("x-v", "1")
	req.Header.Add("x-min-v", "1")
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Accept-Encoding", "gzip")

	resp, err := client.Do(req)
	if err != nil {
		return plans, err
	}
	defer resp.Body.Close()

	logger.Log.Debugf("getplans: resp = %+v", resp)

	if resp.StatusCode != http.StatusOK {
		logger.Log.Errorf("getplans: received bad status code: %d\n", resp.StatusCode)
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Log.Errorf("getplans: failed to read response body: %v\n", err)
		return
	}

	if body == nil {
		logger.Log.Errorf("getplans: body was nil")
		return plans, fmt.Errorf("getplans: body was nil after get")
	}

	plans = JSONEnergyPlans{}
	err = json.Unmarshal(body, &plans)
	if err != nil {
		logger.Log.Errorf("getplans: failed to unmarshal body: %v\n", err)
		return
	}
	return
}
