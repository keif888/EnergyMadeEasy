package entity

import (
	"gorm.io/gorm"
)

type Distributor struct {
	Model
	DistributorName string `gorm:"size:50;uniqueIndex;" copier:"field:Distributors"`
}

func (d *Distributor) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = d.DistributorName
	}
	return
}
