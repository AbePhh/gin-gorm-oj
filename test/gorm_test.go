package test

import (
	"fmt"
	"log"
	"testing"

	"github.com/AbePhh/gin-gorm-oj/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestXxx(t *testing.T) {
	dsn := "root:655712@tcp(127.0.0.1:3306)/gin_gorm_oj?charset=utf8mb4&parseTime=True&loc=Local"
	db, e := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if e != nil {
		log.Fatal("database connet error : ", e)
	}
	data := make([]*models.ProblemBasic, 0)

	problem := models.ProblemBasic{
		Identity: "test-identity",
		Title:    "Test",
		Content:  "Test content",
	}
	db.Create(&problem)

	fmt.Println(problem.CreatedAt) // 自动填充
	fmt.Println(problem.UpdatedAt) // 自动填充

	err := db.Find(&data).Error
	if err != nil {
		fmt.Println("find problembasic error : ", err)
	}
	for _, v := range data {
		fmt.Println("problem :    \n", v)
	}
}
