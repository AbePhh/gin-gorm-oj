package models

import (
	"gorm.io/gorm"
)

type SubmitBasic struct {
	gorm.Model
	Identity        string        `gorm:"column:identity;type:varchar(36);" json:"identity"`                       // 唯一标识
	ProblemIdentity string        `gorm:"column:problem_identity;type:varchar(36);index;" json:"problem_identity"` // 加 index 索引
	ProblemBasic    *ProblemBasic `gorm:"foreignKey:ProblemIdentity;references:Identity;" json:"problem_basic"`    // 修正外键关联
	UserIdentity    string        `gorm:"column:user_identity;type:varchar(36);index;" json:"user_identity"`       // 加 index 索引
	UserBasic       *UserBasic    `gorm:"foreignKey:UserIdentity;references:Identity;" json:"user_basic"`          // 修正外键关联
	Path            string        `gorm:"column:path;type:varchar(255);" json:"path"`                              // 代码存放路径
	Status          int           `gorm:"column:status;type:tinyint(1);" json:"status"`                            // 提交状态
}

func (table *SubmitBasic) TableName() string {
	return "submit_basic"
}

func GetSubmitList(user_identity, problem_identity string, status int) *gorm.DB {
	tx := DB.Model(new(SubmitBasic)).
		Preload("ProblemBasic", func(db *gorm.DB) *gorm.DB {
			return db.Omit("content")
		}).Preload("UserBasic")
	if user_identity != "" {
		tx.Where("user_identity = ?", user_identity)
	}
	if problem_identity != "" {
		tx.Where("problem_identity = ?", problem_identity)
	}
	if status != 0 {
		tx.Where("status = ?", status)
	}
	return tx
}
