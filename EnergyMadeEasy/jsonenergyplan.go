package energymadeeasy

import "time"

type JSONEnergyPlan struct {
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
			AdditionalInformation struct {
				OverviewUri    *string `json:"overviewUri"`
				TermsUri       *string `json:"termsUri"`
				EligibilityUri *string `json:"eligibilityUri"`
				PricingUri     *string `json:"pricingUri"`
				BundleUri      *string `json:"bundleUri"`
			}
			CustomerType string `json:"customerType"`
			Geography    struct {
				ExcludedPostcodes []string `json:"excludedPostcodes"`
				IncludedPostcodes []string `json:"includedPostcodes"`
				Distributors      []string `json:"distributors"`
			} `json:"geography"`
		} `json:"plans"`
	} `json:"data"`
	Meta struct {
		TotalRecords int `json:"totalRecords"`
		TotalPages   int `json:"totalPages"`
	} `json:"meta"`
	Links struct {
		Self  string `json:"self"`
		First string `json:"first"`
		Prev  string `json:"prev"`
		Next  string `json:"next"`
		Last  string `json:"last"`
	} `json:"links"`
}
