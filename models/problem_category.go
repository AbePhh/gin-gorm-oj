package models

import "gorm.io/gorm"

type ProblemCategory struct {
	gorm.Model
	CategoryId    uint           `gorm:"column:category_id;type:varchar(36);"json:"category_id"`
	ProblemId     uint           `gorm:"column:problem_id;type:varchar(36);"json:"problem_id"`
	Categorybasic *Categorybasic `gorm:"foreignKey:CategoryId;references:ID"`
}

func (this *ProblemCategory) TableName() string {
	return "problem_category"
}
