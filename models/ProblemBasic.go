package models

import (
	"gorm.io/gorm"
)

type ProblemBasic struct {
	gorm.Model

	Identity          string             `gorm:"column:identity;type:varchar(36);index;" json:"identity"`
	Title             string             `gorm:"column:title;type:varchar(255);"json:"title"`
	Content           string             `gorm:"column:content;type:text;"json:"content"`
	PassNum           int64              `gorm:"column:pass_num;type:int(11);"json:"pass_num"`
	SubmitNum         int64              `gorm:"column:submit_num;type:int(11);"json:"submit_num"`
	ProblemCategories []*ProblemCategory `gorm:"foreignKey:problem_id;references:id"`
	TestCases         []*TestCase        `gorm:"foreignKey:problem_identity;references:identity"`
	MaxRuntime        int                `gorm:"column:max_runtime;type:int(11);"json:"max_runtime"`
	MaxMem            int                `gorm:"column:max_mem;type:int(11);"json:"max_mem"`
}

func (table *ProblemBasic) TableName() string {
	return "problembasic"
}

func GetProblemList(keyword, catergory_identity string) *gorm.DB {
	tx := DB.Model(new(ProblemBasic)).Preload("ProblemCategories").Preload("ProblemCategories.Categorybasic").
		Where("title like ? OR content like ?", "%"+keyword+"%", "%"+keyword+"%")
	if catergory_identity != "" {
		tx.Joins("RIGHT JOIN problem_category pc on pc.problem_id = problembasic.id").
			Where("pc.category_id = (SELECT cb.id FROM category_basic cb WHERE cb.identity = ?)", catergory_identity)
	}
	return tx
}
