package controllers

import (
	"golang-fixedasset-mongo-backend/backend/auth"
	"golang-fixedasset-mongo-backend/backend/models"
	"golang-fixedasset-mongo-backend/backend/services"
	"net/http"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

// @Summary      Create one Blacklist record
// @Description  Create one Blacklist record
// @Tags         Blacklist
// @Accept       json
// @Produce      json
// @Param        request  body      models.Blacklist  true  "Blacklist Request Body"
// @Success      200      {object}  dto.GeneralCreateResponseBody
// @Router      /base/budget/create [post]
func CreateBlacklistRecord(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if !user.SuperAdmin {
		c.JSON(403, gin.H{
			"error": "Access denied",
		})
	} else {
		var blackListsDto models.BlackLists
		if err := c.ShouldBindJSON(&blackListsDto); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := services.CreateBlacklistRecord(&blackListsDto)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

func RegisterBlacklistRoutes(rg *gin.RouterGroup, handle *jwt.GinJWTMiddleware) {
	BudgetGroup := rg.Group("/base/blacklist", handle.MiddlewareFunc())
	{
		BudgetGroup.POST("/create", CreateBlacklistRecord)
	}
}
