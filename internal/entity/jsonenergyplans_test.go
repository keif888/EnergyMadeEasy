package entity

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestJSONEnergyPlanLoadFile(t *testing.T) {
	t.Run("InvalidFile", func(t *testing.T) {
		jep := &JSONEnergyPlans{}
		err := jep.LoadFile("testdata/nofile.json")
		assert.Error(t, err)
	})
	t.Run("DetailResponse", func(t *testing.T) {
		jep := &JSONEnergyPlans{}
		err := jep.LoadFile("testdata/energyplansresponse.json")
		if assert.NoError(t, err) {
			assert.Equal(t, "self", jep.Links.Self)
			assert.Equal(t, "first", *jep.Links.First)
			assert.Equal(t, "prev", *jep.Links.Prev)
			assert.Equal(t, "next", *jep.Links.Next)
			assert.Equal(t, "last", *jep.Links.Last)
			assert.Equal(t, 1, jep.Meta.TotalRecords)
			assert.Equal(t, 1, jep.Meta.TotalPages)
			if assert.Len(t, jep.Data.Plans, 1) {
				assert.Equal(t, "planId", jep.Data.Plans[0].PlanID)
				assert.Equal(t, "RESIDENTIAL", jep.Data.Plans[0].CustomerType)
				assert.Len(t, *jep.Data.Plans[0].Geography.ExcludedPostcodes, 1)
				assert.Len(t, *jep.Data.Plans[0].Geography.IncludedPostcodes, 1)
				assert.Len(t, jep.Data.Plans[0].Geography.Distributors, 1)
			}
		}
	})
	t.Run("AGLResponse", func(t *testing.T) {
		jep := &JSONEnergyPlans{}
		err := jep.LoadFile("testdata/agl_plans.json")
		if assert.NoError(t, err) {
			assert.Equal(t, "https://cdr.energymadeeasy.gov.au/agl/cds-au/v1/energy/plans?effective=CURRENT&fuelType=ELECTRICITY&type=ALL&page=1&page-size=1000", jep.Links.Self)
			assert.Nil(t, jep.Links.First)
			assert.Nil(t, jep.Links.Prev)
			assert.Equal(t, "https://cdr.energymadeeasy.gov.au/agl/cds-au/v1/energy/plans?effective=CURRENT&fuelType=ELECTRICITY&type=ALL&page=2&page-size=1000", *jep.Links.Next)
			assert.Equal(t, "https://cdr.energymadeeasy.gov.au/agl/cds-au/v1/energy/plans?effective=CURRENT&fuelType=ELECTRICITY&type=ALL&page=2&page-size=1000", *jep.Links.Last)
			assert.Equal(t, 1353, jep.Meta.TotalRecords)
			assert.Equal(t, 2, jep.Meta.TotalPages)
			if assert.Len(t, jep.Data.Plans, 1000) {
				assert.Equal(t, "AGL1055772MRE3@EME", jep.Data.Plans[0].PlanID)
				assert.Equal(t, "RESIDENTIAL", jep.Data.Plans[0].CustomerType)
				assert.Nil(t, jep.Data.Plans[0].Geography.ExcludedPostcodes)
				assert.Len(t, *jep.Data.Plans[0].Geography.IncludedPostcodes, 268)
				assert.Len(t, jep.Data.Plans[0].Geography.Distributors, 3)
			}
		}
	})
}

func TestPopulateEnergyPlans(t *testing.T) {
	t.Run("EmptyJSONEnergyPlans", func(t *testing.T) {
		jep := &JSONEnergyPlans{}
		eps, err := jep.PopulateEnergyPlans()
		assert.NoError(t, err)
		assert.NotNil(t, eps)
	})
	t.Run("DetailResponse", func(t *testing.T) {
		jep := &JSONEnergyPlans{}
		err := jep.LoadFile("testdata/energyplansresponse.json")
		if assert.NoError(t, err) {
			eps, err := jep.PopulateEnergyPlans()
			if assert.NoError(t, err) {
				assert.NotNil(t, eps)
				assert.Len(t, *eps, len(jep.Data.Plans))
				assert.Equal(t, "planId", (*eps)[0].PlanID)
				assert.Equal(t, "RESIDENTIAL", *(*eps)[0].CustomerType)
				assert.Len(t, (*eps)[0].ExcludedPostcodes, 1)
				assert.Equal(t, "string", (*eps)[0].ExcludedPostcodes[0].Postcode)
				assert.Len(t, (*eps)[0].IncludedPostcodes, 1)
				assert.Equal(t, "string", (*eps)[0].IncludedPostcodes[0].Postcode)
				assert.Len(t, (*eps)[0].Distributors, 1)
				assert.Equal(t, "string", (*eps)[0].Distributors[0].DistributorName)
				assert.Equal(t, "overviewUri", *(*eps)[0].OverviewUri)
			}
		}
	})
	t.Run("AGLResponse", func(t *testing.T) {
		jep := &JSONEnergyPlans{}
		err := jep.LoadFile("testdata/agl_plans.json")
		if assert.NoError(t, err) {
			eps, err := jep.PopulateEnergyPlans()
			if assert.NoError(t, err) {
				assert.NotNil(t, eps)
				assert.Len(t, *eps, len(jep.Data.Plans))
				if assert.Len(t, *eps, 1000) {
					assert.Equal(t, "AGL1055772MRE3@EME", (*eps)[0].PlanID)
					assert.Equal(t, "RESIDENTIAL", *(*eps)[0].CustomerType)
					assert.Equal(t, "Residential Smart Saver - Westpac New to AGL", *(*eps)[0].DisplayName)
					assert.Equal(t, time.Date(2026, time.June, 30, 23, 52, 57, 486000000, time.UTC), (*eps)[0].LastUpdated)
					assert.Nil(t, (*eps)[0].ExcludedPostcodes)
					assert.Len(t, (*eps)[0].IncludedPostcodes, 268)
					assert.Len(t, (*eps)[0].Distributors, 3)
				}
			}
		}
	})
}
