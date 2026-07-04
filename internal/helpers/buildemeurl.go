package helpers

import (
	"fmt"
)

func BuildEMEUrl(provider string, plans bool, page int, pageSize int, plan string) (uri string) {
	if plans {
		return fmt.Sprintf("https://cdr.energymadeeasy.gov.au/%s/cds-au/v1/energy/plans?type=ALL&fuelType=ELECTRICITY&effective=CURRENT&page=%d&page-size=%d", provider, page, pageSize)
	} else {
		return fmt.Sprintf("https://cdr.energymadeeasy.gov.au/%s/cds-au/v1/energy/plans/%s", provider, plan)
	}
}
