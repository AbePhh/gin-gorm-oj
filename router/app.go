package router

import (
	_ "github.com/AbePhh/gin-gorm-oj/docs"
	"github.com/AbePhh/gin-gorm-oj/middlewares"

	"github.com/AbePhh/gin-gorm-oj/service"
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Router() *gin.Engine {
	r := gin.Default()
	//Swagger配置
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	//路由规则

	//公共接口
	//问题相关接口
	r.GET("/problem_list", service.GetProblemList)
	r.GET("/problem_detail", service.GetProblemDetail)

	//用户相关接口
	r.GET("/user_detail", service.GetUserDetail)
	r.POST("/user_login", service.UserLogin)
	r.POST("/user_register", service.UserRegister)
	r.POST("/send_code", service.SendCode)

	//排行榜功能
	r.GET("/rank_list", service.GetRankList)

	//提交相关接口
	r.GET("/submit_list", service.GetSubmitList)

	authadmin := r.Group("/admin", middlewares.AuthAdminCheck())
	//私有接口
	authadmin.POST("/create_problem", service.ProblemCreate)
	authadmin.GET("/category_list", service.GetCategoryList)
	//分类创建
	authadmin.POST("/category_create", service.CategoryCreate)

	//分类修改
	authadmin.POST("/category_modify", service.CategoryModify)
	//分类删除
	authadmin.DELETE("/category_delete", service.CategoryDelete)

	//修改题目
	authadmin.PUT("/problem_modify", service.ProblemModify)

	// 用户私有方法
	authUser := r.Group("/user", middlewares.AuthUserCheck())
	// 代码提交
	authUser.POST("/submit", service.Submit)

	return r
}
