package service

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/AbePhh/gin-gorm-oj/define"
	"github.com/AbePhh/gin-gorm-oj/helper"
	"github.com/AbePhh/gin-gorm-oj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetUserDetail
// @Tags 公共方法
// @Summary 用户详情
// @Param identity query string false "identity"
// @Success 200 {string} json "{"code":"200","msg":""}"
// @Router /user_detail [get]
func GetUserDetail(c *gin.Context) {
	identity := c.Query("identity")
	if identity == "" {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "用户唯一标识不能为空",
		})
		return
	}
	data := models.UserBasic{}
	err := models.DB.Where("identity = ?", identity).
		Omit("password").
		First(&data).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusOK, gin.H{
				"code": -1,
				"msg":  "查找的用户不存在",
			})
		} else {
			c.JSON(http.StatusOK, gin.H{
				"code": -1,
				"msg":  "查找用户详情错误",
			})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": http.StatusOK,
		"msg":  "成功查找到用户",
		"data": &data,
	})
}

// UserLogin
// @Tags 公共方法
// @Summary 用户登录
// @Param username formData string false "username"
// @Param password formData string false "password"
// @Success 200 {string} json "{"code":"200","token":""}"
// @Router /user_login [post]
func UserLogin(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	if username == "" || password == "" {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msh":  "用户名或密码为空",
		})
		return
	}
	password = helper.GetMd5(password)
	data := new(models.UserBasic)
	err := models.DB.Where("name = ? AND password = ?", username, password).First(&data).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusOK, gin.H{
				"code": -1,
				"msg":  "用户名或密码错误",
			})
			return
		} else {
			c.JSON(http.StatusOK, gin.H{
				"code": -1,
				"msg":  "用户登录错误： " + err.Error(),
			})
			return
		}
	}
	token, err := helper.GenerateToken(data.Identity, data.Name, data.IsAdmin)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "Generate Token Error: " + err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": http.StatusOK,
		"data": map[string]interface{}{
			"token": token,
		},
	})
}

// UserRegister
// @Tags 公共方法
// @Summary 用户注册
// @Param name formData string true "name"
// @Param password formData string true "password"
// @Param phone formData string false "phone"
// @Param mail formData string true "mail"
// @Param auth_code formData string true "auth_code"
// @Success 200 {string} json "{"code":"200","token":""}"
// @Router /user_register [post]
func UserRegister(c *gin.Context) {
	name := c.PostForm("name")
	password := c.PostForm("password")
	phone := c.PostForm("phone")
	mail := c.PostForm("mail")
	auto_code := c.PostForm("auth_code")

	if name == "" || password == "" || mail == "" || auto_code == "" || phone == "" {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "用户注册参数有误，不得为空！",
		})
	}

	//验证验证码是否正确
	code, err := helper.GetCode(mail)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "获取验证码出错",
		})
		return
	}
	if code != auto_code {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "验证码错误",
		})
		return
	}

	//插入数据
	var count int64
	models.DB.Model(&models.UserBasic{}).Where("mail = ?", mail).Count(&count)
	if count > 0 {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "邮箱已被注册，请换一个",
		})
		return
	}
	data := &models.UserBasic{
		Identity: helper.GetUUID(),
		Name:     name,
		Password: helper.GetMd5(password),
		Phone:    phone,
		Mail:     mail,
	}
	err = models.DB.Create(data).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "创建用户失败" + err.Error(),
		})
		return
	}
	//生成token
	token, e := helper.GenerateToken(data.Identity, name, data.IsAdmin)
	if e != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "请重新获取验证码",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":  http.StatusOK,
		"token": token,
		"msg":   "注册成功",
	})
}

// SendCode
// @Tags 公共方法
// @Summary 发送验证码
// @Param email formData string false "email"
// @Success 200 {string} json "{"code":"200","token":""}"
// @Router /send_code [post]
func SendCode(c *gin.Context) {
	email := c.PostForm("email")
	if email == "" {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "邮箱不允许为空！",
		})
	}
	//验证码生成
	auth_code := helper.GenerateRandom()
	err := helper.SendMessage(email, auth_code)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "验证码发送错误",
		})
		fmt.Println("验证码发送错误： " + err.Error())
		return
	}
	//auto_code 放入Redis缓存
	models.RDB.Set(email, auth_code, time.Second*300)

	c.JSON(http.StatusOK, gin.H{
		"code": http.StatusOK,
		"msg":  "验证码发送成功，请查收！",
	})

}

// GetRankList
// @Tags 公共方法
// @Summary 获取排行榜
// @Param page query int false "page"
// @Param size query int false "size"
// @Success 200 {string} json "{"code":"200","data":""}"
// @Router /rank_list [get]
func GetRankList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", define.DefaultPage))
	if page < 0 {
		page = 1
	}

	size, _ := strconv.Atoi(c.DefaultQuery("size", define.DefaultSize))
	if size < 0 {
		size = 1
	}
	page = size * (page - 1)
	var count int64

	list := make([]models.UserBasic, 0)
	err := models.DB.Model(&models.UserBasic{}).Count(&count).Order("pass_num DESC ,submit_num ASC").
		Find(&list).Offset(page).Limit(size).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "获取排行榜失败： " + err.Error(),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": map[string]interface{}{
			"list":  list,
			"count": count,
		},
	})
}
