package controllers

import (
	"golang-fixedasset-mongo-backend/backend/auth"
	"golang-fixedasset-mongo-backend/backend/dto"
	"golang-fixedasset-mongo-backend/backend/models"
	"golang-fixedasset-mongo-backend/backend/services"
	"net/http"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

// @Summary      Create one Staff Member record
// @Description  Create one Staff Member record
// @Tags         Staff Member
// @Accept       json
// @Produce      json
// @Param        request  body      models.StaffMembers  true  "Staff Member Request Body"
// @Success      200      {object}  dto.GeneralCreateResponseBody
// @Router      base/staff-member/create [post]
func CreateStaffMember(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if !(user.SuperAdmin || user.Manager) {
		c.JSON(403, gin.H{
			"error": "Access denied",
		})
	} else {
		var StaffMember models.StaffMembers
		if err := c.ShouldBindJSON(&StaffMember); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := services.CreateStaffMember(StaffMember)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

// @Summary      List Staff Member
// @Description  List Staff Member
// @Tags         Staff Member
// @Accept       json
// @Produce      json
// @Param        request  body      dto.LocationPageDto  true  "List Location Request Body"
// @Success      200      {object}  dto.LocationList
// @Router       /base/staff-member/list [post]
func ListStaffMembers(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if !(user.SuperAdmin || user.Manager) {
		c.JSON(403, gin.H{
			"error": "Access denied",
		})
	} else {
		var pageDto dto.StaffMemberPageDto
		if err := c.ShouldBindJSON(&pageDto); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := services.ListStaffMemberWithPage(&pageDto)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

func GetOneStaffMembers(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if !(user.SuperAdmin || user.Manager) {
		c.JSON(403, gin.H{
			"error": "Access denied",
		})
	} else {
		id := c.Param("id")
		result, err := services.GetOneStaffMember(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

func UpdateStaffMemberById(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if !(user.SuperAdmin || user.Manager) {
		c.JSON(403, gin.H{
			"error": "Access denied",
		})
	} else {
		var staffMember models.StaffMembers
		if err := c.ShouldBindJSON(&staffMember); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := services.UpdateStaffMember(staffMember)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

func VoidStaffMemberById(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if !(user.SuperAdmin || user.Manager) {
		c.JSON(403, gin.H{
			"error": "Access denied",
		})
	} else {
		id := c.Param("id")
		result, err := services.VoidStaffMemberById(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to deactivate staff member"})
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

func RegisterStaffMemberRoutes(rg *gin.RouterGroup, handle *jwt.GinJWTMiddleware) {
	StaffMemberGroup := rg.Group("/base/staff-member", handle.MiddlewareFunc())
	{
		StaffMemberGroup.POST("/create", CreateStaffMember)
		StaffMemberGroup.POST("/update", UpdateStaffMemberById)
		StaffMemberGroup.POST("/list", ListStaffMembers)
		StaffMemberGroup.GET("/one/:id", GetOneStaffMembers)
		StaffMemberGroup.DELETE("/remove/:id", VoidStaffMemberById)
	}
}
