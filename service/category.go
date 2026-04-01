package service

import (
	"net/http"
	"strconv"

	"github.com/AbePhh/gin-gorm-oj/define"
	"github.com/AbePhh/gin-gorm-oj/helper"
	"github.com/AbePhh/gin-gorm-oj/models"
	"github.com/gin-gonic/gin"
)

// GetCategoryList
// @Tags 私有方法
// @Summary 分类列表
// @Param page query int false "page"
// @Param size query int false "size"
// @Param Authorization header string true "Authorization"
// @Param keyword query string false "keyword"
// @Success 200 {string} json "{"code":"200","data":""}"
// @Router /admin/category_list [get]
func GetCategoryList(c *gin.Context) {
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
	keyword := c.Query("keyword")

	categoryList := make([]*models.Categorybasic, 0)

	err := models.DB.Debug().Model(&models.Categorybasic{}).Where("name like ?", "%"+keyword+"%").
		Count(&count).Offset(page).Limit(size).Find(&categoryList).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "获取分类列表错误： " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": http.StatusOK,
		"data": map[string]interface{}{
			"list":  categoryList,
			"count": count,
		},
	})
}

// CategoryCreate
// @Tags 私有方法
// @Summary 创建分类
// @Param name formData string true "name"
// @Param parentId formData string false "parentId"
// @Param authorization header string true "authorization"
// @Success 200 {string} json "{"code":"200","data":""}"
// @Router /admin/category_create [post]
func CategoryCreate(c *gin.Context) {
	name := c.PostForm("name")
	parentId, _ := strconv.Atoi(c.PostForm("parentId"))
	if name == "" {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "分类的名称不能为空！",
		})
		return
	}

	categorybasic := &models.Categorybasic{
		Name:     name,
		Identity: helper.GetUUID(),
		ParentId: uint(parentId),
	}
	err := models.DB.Model(&models.Categorybasic{}).Create(categorybasic).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "分类创建失败： " + err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": -1,
		"msg":  "分类创建成功： ",
		"data": categorybasic,
	})
}

// CategoryModify
// @Tags 私有方法
// @Summary 修改分类
// @Param name formData string true "name"
// @Param identity formData string true "identity"
// @Param parentId formData string false "parentId"
// @Param authorization header string true "authorization"
// @Success 200 {string} json "{"code":"200","data":""}"
// @Router /admin/category_modify [post]
func CategoryModify(c *gin.Context) {
	name := c.PostForm("name")
	parentId, _ := strconv.Atoi(c.PostForm("parentId"))
	identity := c.PostForm("identity")
	if name == "" || identity == "" {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "参数不正确",
		})
	}
	category := &models.Categorybasic{
		Name:     name,
		Identity: identity,
		ParentId: uint(parentId),
	}

	err := models.DB.Model(&models.Categorybasic{}).Where("identity = ?", identity).Updates(category).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  " 修改分组失败： " + err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": http.StatusOK,
		"msg":  "修改分组成功",
	})

}

// CategoryDelete
// @Tags 私有方法
// @Summary 删除分类
// @Param identity query string true "identity"
// @Param authorization header string true "authorization"
// @Success 200 {string} json "{"code":"200","data":""}"
// @Router /admin/category_delete [delete]
func CategoryDelete(c *gin.Context) {
	identity := c.Query("identity")
	if identity == "" {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "参数不正确！",
		})
		return
	}

	var cnt int64
	err := models.DB.Model(&models.ProblemCategory{}).
		Where("category_id = (SELECT id FROM category_basic Where identity = ?)", identity).Count(&cnt).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "查找分类关联问题失败： " + err.Error(),
		})
		return
	}
	if cnt > 0 {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "该分类有关联问题，无法删除！",
		})
		return
	}
	err = models.DB.Where("identity = ?", identity).Delete(&models.Categorybasic{}).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "删除分类失败： " + err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": -1,
		"msg":  "删除分类成功： ",
	})
}
