package entity

import (
	"time"
)

// Model a basic GoLang struct which includes the following fields: ID, CreatedAt, UpdatedAt, DeletedAt
// DeletedAt has been removed as Soft Delete is not desired in this model
// It may be embedded into your model or you may build your own model without it
//
//	type User struct {
//	  entity.Model
//	}
type Model struct {
	ID        string    `gorm:"primarykey" json:"-"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
	// DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
