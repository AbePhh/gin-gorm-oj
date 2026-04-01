package middlewares

import (
	"net/http"

	"github.com/AbePhh/gin-gorm-oj/helper"
	"github.com/gin-gonic/gin"
)

// 验证用户是否是管理员的中间件
func AuthAdminCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		UserClaim, err := helper.ParseWith(auth)

		if err != nil {
			c.Abort()
			c.JSON(http.StatusOK, gin.H{
				"code": http.StatusUnauthorized,
				"msg":  "请输入正确token！",
			})
			return
		}
		if UserClaim.IsAdmin != 1 {
			c.Abort()
			c.JSON(http.StatusOK, gin.H{
				"code": http.StatusUnauthorized,
				"msg":  "未授权！",
			})
			return
		}
		c.Next()
	}
}
