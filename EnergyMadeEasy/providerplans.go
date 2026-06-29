package energymadeeasy

import "time"

type ProviderPlans struct {
	Data struct {
		Plans []struct {
			Type      string `json:"type"`
			Brand     string `json:"brand"`
			PlanID    string `json:"planId"`
			FuelType  string `json:"fuelType"`
			BrandName string `json:"brandName"`
			Geography struct {
				Distributors      []string `json:"distributors"`
				IncludedPostcodes []string `json:"includedPostcodes"`
			} `json:"geography"`
			DisplayName   string    `json:"displayName"`
			LastUpdated   time.Time `json:"lastUpdated"`
			CustomerType  string    `json:"customerType"`
			EffectiveFrom time.Time `json:"effectiveFrom"`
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
