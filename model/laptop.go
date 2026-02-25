// pc-book/repository/model/laptop.go
package model

import "gorm.io/datatypes"

type Laptop struct {
	ID   string         `gorm:"primaryKey;type:text"`
	Data datatypes.JSON `gorm:"type:jsonb;not null"`
}
