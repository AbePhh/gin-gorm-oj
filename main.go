package main

import (
	"github.com/AbePhh/gin-gorm-oj/models"
	"github.com/AbePhh/gin-gorm-oj/router"
)

func main() {
	router := router.Router()
	models.Init()
	models.InitRedisDB()

	router.Run(":9999")
}
