package models

import "gorm.io/gorm"

type Categorybasic struct {
	gorm.Model
	Identity string         `gorm:"column:identity;type:varchar(36);"json:"identity"`
	Name     string         `gorm:"column:name;type:varchar(100);"json:"name"`
	ParentId uint           `gorm:"column:parent_id" json:"parent_id"`
	Parent   *Categorybasic `gorm:"foreignKey:ParentId;references:ID" json:"parent"`
}

func (table *Categorybasic) TableName() string {
	return "category_basic"
}
