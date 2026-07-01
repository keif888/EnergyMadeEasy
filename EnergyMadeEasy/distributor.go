package energymadeeasy

import (
	"gorm.io/gorm"
)

type Distributor struct {
	gorm.Model
	DistributorName string `gorm:"size:50;uniqueIndex;" deepcopier:"field:Distributors"`
}
