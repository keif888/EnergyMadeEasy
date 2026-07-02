package entity

import (
	"github.com/keif888/eme/internal/dbid"
	"gorm.io/gorm"
)

type Distributor struct {
	Model
	DistributorName string `gorm:"size:50;uniqueIndex;" copier:"field:Distributors"`
}

func (d *Distributor) BeforeCreate(tx *gorm.DB) (err error) {
	if d.ID == "" {
		d.ID = dbid.DBID()
	}
	return
}
