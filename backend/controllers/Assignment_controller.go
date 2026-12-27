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

func CreateAssignmentRecord(c *gin.Context) {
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
		var assignmentsDto models.Assignments
		if err := c.ShouldBindJSON(&assignmentsDto); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := services.CreateAssignment(&assignmentsDto, user.Username)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

func UpdateAssignmentRecord(c *gin.Context) {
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
		var assignmentsDto models.Assignments
		if err := c.ShouldBindJSON(&assignmentsDto); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := services.UpdateAssignment(&assignmentsDto)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

func ListAssignedAsset(c *gin.Context) {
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
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Assignment Id"})
			return
		}
		var reqDto dto.AssignedAssetReqDto
		if err := c.ShouldBindJSON(&reqDto); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := services.ListAssignedAsset(reqDto, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

func VoidAssignedAsset(c *gin.Context) {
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
		result, err := services.VoidOneAssignedAsset(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to void assignment"})
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

func RegisterAssignmentRoutes(rg *gin.RouterGroup, handle *jwt.GinJWTMiddleware) {
	AssignmentGroup := rg.Group("/asset/assignment", handle.MiddlewareFunc())
	{
		AssignmentGroup.POST("/create", CreateAssignmentRecord)
		AssignmentGroup.POST("/update", UpdateAssignmentRecord)
		AssignmentGroup.POST("/list/:id", ListAssignedAsset)
		AssignmentGroup.DELETE("/remove/:id", VoidAssignedAsset)
	}
}
