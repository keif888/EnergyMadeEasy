package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestJSONEnergyPlanDetailV3LoadFile(t *testing.T) {
	t.Run("InvalidFile", func(t *testing.T) {
		jep := &JSONEnergyPlanDetailV3{}
		err := jep.LoadFile("testdata/nofile.json")
		assert.Error(t, err)
	})
	t.Run("DetailResponse", func(t *testing.T) {
		jep := &JSONEnergyPlanDetailV3{}
		err := jep.LoadFile("testdata/energyplandetailresponse.json")
		if assert.NoError(t, err) {
			assert.Equal(t, "self", jep.Links.Self)
			assert.Equal(t, "planId", jep.Data.PlanID)
			assert.Equal(t, "RESIDENTIAL", *jep.Data.CustomerType)
			if assert.NotNil(t, jep.Data.Geography) {
				if !assert.NotNil(t, jep.Data.Geography.ExcludedPostcodes) {
				} else if assert.Len(t, *jep.Data.Geography.ExcludedPostcodes, 2) {
					assert.Contains(t, *jep.Data.Geography.ExcludedPostcodes, "excludedPostcodes2")
				}
				if !assert.NotNil(t, jep.Data.Geography.IncludedPostcodes) {
				} else if assert.Len(t, *jep.Data.Geography.IncludedPostcodes, 2) {
					assert.Contains(t, *jep.Data.Geography.IncludedPostcodes, "includedPostcodes1")
				}
				if assert.Len(t, jep.Data.Geography.Distributors, 2) {
					assert.Contains(t, jep.Data.Geography.Distributors, "distributors2")
				}

			}
		}
	})
}

func TestPopulateEnergyPlan(t *testing.T) {
	t.Run("EmptyJSONEnergyPlans", func(t *testing.T) {
		jep := &JSONEnergyPlanDetailV3{}
		ep, epd, err := jep.PopulateEnergyPlan()
		assert.NoError(t, err)
		assert.NotNil(t, ep)
		assert.NotNil(t, epd)
	})
	t.Run("DetailResponse", func(t *testing.T) {
		jep := &JSONEnergyPlanDetailV3{}
		err := jep.LoadFile("testdata/energyplandetailresponse.json")
		if assert.NoError(t, err) {
			ep, epd, err := jep.PopulateEnergyPlan()
			if assert.NoError(t, err) {
				assert.NotNil(t, ep)
				assert.NotNil(t, epd)
				assert.Equal(t, jep.Data.Brand, ep.Brand)
				assert.Equal(t, jep.Data.BrandName, ep.BrandName)
				assert.Equal(t, "distributors1", ep.Distributors[0].DistributorName)
				if assert.NotNil(t, epd.GasContract) {
					assert.Equal(t, "additionalFeeInformation", *epd.GasContract.AdditionalFeeInformation)
					assert.Equal(t, "onExpiryDescription", *epd.GasContract.OnExpiryDescription)
					assert.Equal(t, "greenPercentage", *epd.GasContract.GreenPercentage)
					if assert.NotNil(t, epd.GasContract.ControlledLoads) {
						assert.Equal(t, "displayName", epd.GasContract.ControlledLoads[0].DisplayName)
						if assert.NotNil(t, epd.GasContract.ControlledLoads[0].SingleRate) {
							assert.NotNil(t, epd.GasContract.ControlledLoads[0].SingleRate.Rates)
						}
						if assert.NotNil(t, epd.GasContract.ControlledLoads[0].TimeOfUseRates) {
							if assert.Len(t, *epd.GasContract.ControlledLoads[0].TimeOfUseRates, 1) {
								if assert.NotNil(t, (*epd.GasContract.ControlledLoads[0].TimeOfUseRates)[0].Rates) {
									if assert.Len(t, (*epd.GasContract.ControlledLoads[0].TimeOfUseRates)[0].Rates, 1) {
										assert.Equal(t, "unitPrice", (*epd.GasContract.ControlledLoads[0].TimeOfUseRates)[0].Rates[0].UnitPrice)
									}
								}
								if assert.NotNil(t, (*epd.GasContract.ControlledLoads[0].TimeOfUseRates)[0].TimeOfUses) {
									if assert.Len(t, (*epd.GasContract.ControlledLoads[0].TimeOfUseRates)[0].TimeOfUses, 1) {
										assert.Equal(t, "startTime", *(*epd.GasContract.ControlledLoads[0].TimeOfUseRates)[0].TimeOfUses[0].StartTime)
									}
								}

							}
						}

					}
				}
			}
		}
	})
}
