package controllers

import (
	"golang-fixedasset-mongo-backend/backend/auth"
	"golang-fixedasset-mongo-backend/backend/dto"
	"golang-fixedasset-mongo-backend/backend/models"
	"golang-fixedasset-mongo-backend/backend/services"
	"net/http"
	"slices"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary      Create Asset Item record
// @Description  Create Asset Item record
// @Tags         AssetList
// @Accept       json
// @Produce      json
// @Param        request  body      []models.AssetLists true  "Asset List Request Body"
// @Success      200      {object}  []models.AssetLists
// @Router       /asset/asset-list/create [post]
func CreateAssetList(c *gin.Context) {
	var assetItem models.AssetLists
	if err := c.ShouldBindJSON(&assetItem); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if !user.SuperAdmin {
		placeID, err := primitive.ObjectIDFromHex(assetItem.PlaceId)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid placeId"})
			return
		}

		deptID, err := primitive.ObjectIDFromHex(assetItem.DeptId)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid deptId"})
			return
		}
		if !slices.Contains(user.PlaceIds, placeID) {
			c.JSON(403, gin.H{
				"error": "Location access denied",
			})
			return
		}
		if !slices.Contains(user.DeptIds, deptID) {
			c.JSON(403, gin.H{
				"error": "Department access denied",
			})
			return
		}
	}

	for i := range assetItem.UploadAssetListFiles {
		if len(assetItem.UploadAssetListFiles[i].Base64) > 7*1024*1024 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Image size exceeds 5MB limit"})
			return
		}
	}

	// Call the service to create the asset item
	createdAsset, err := services.CreateAssetItem(&assetItem)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, createdAsset)
}

// @Summary      List Asset Items With Filter
// @Description  List Asset Items With Filter
// @Tags         AssetList
// @Accept       json
// @Produce      json
// @Param        request  body      []dto.ListAssetReqDto true  "Asset List Request Body"
// @Success      200      {object}  []dto.AssetListsPureDetails
// @Router       /asset/asset-list/filter/list [post]
func ListAssetItemsWithFilter(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	var req dto.ListAssetReqDto
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if user.SuperAdmin == true || user.Manager == true {
		// Call the service to list the asset items
		assetItems, err := services.ListAsseetItemsWithFilter(&req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, assetItems)
	} else {
		allowedPlaceIds := user.PlaceIds
		allowedDeptIds := user.DeptIds

		if len(allowedPlaceIds) == 0 || len(allowedDeptIds) == 0 {
			c.JSON(http.StatusForbidden, gin.H{
				"message": "Access denied",
			})
			return
		}

		if len(req.PlaceIds) > 0 {
			for _, id := range req.PlaceIds {
				placeID, err := primitive.ObjectIDFromHex(id)
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Location ID"})
					return
				}
				if !slices.Contains(allowedPlaceIds, placeID) {
					c.JSON(http.StatusForbidden, gin.H{
						"message": "Location access denied",
					})
					return
				}
			}
		} else {
			req.PlaceIds = make([]string, len(user.PlaceIds))
			for i, placeID := range user.PlaceIds {
				req.PlaceIds[i] = placeID.Hex()
			}
		}

		if len(req.DeptIds) > 0 {
			for _, id := range req.DeptIds {
				deptId, err := primitive.ObjectIDFromHex(id)
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Location ID"})
					return
				}
				if !slices.Contains(allowedDeptIds, deptId) {
					c.JSON(http.StatusForbidden, gin.H{
						"message": "Department access denied",
					})
					return
				}
			}
		} else {
			req.DeptIds = make([]string, len(user.DeptIds))
			for i, deptId := range user.PlaceIds {
				req.DeptIds[i] = deptId.Hex()
			}
		}

		assetItems, err := services.ListAsseetItemsWithFilter(&req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, assetItems)
	}
}

// @Summary      List Asset Items
// @Description  List Asset Items
// @Tags         AssetList
// @Accept       json
// @Produce      json
// @Param        request  body      []dto.ListAssetReqDto true  "Asset List Request Body"
// @Success      200      {object}  []dto.AssetListList
// @Router       /asset/asset-list/list [post]

func ListAssetItems(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	var req dto.ListAssetReqDto
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if user.SuperAdmin == true || user.Manager == true {
		// Call the service to list the asset items
		assetItems, err := services.ListAssetItems(&req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, assetItems)
	} else {
		allowedPlaceIds := user.PlaceIds
		allowedDeptIds := user.DeptIds

		if len(allowedPlaceIds) == 0 || len(allowedDeptIds) == 0 {
			c.JSON(http.StatusForbidden, gin.H{
				"message": "Access denied",
			})
			return
		}

		if len(req.PlaceIds) > 0 {
			for _, id := range req.PlaceIds {
				placeID, err := primitive.ObjectIDFromHex(id)
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Location ID"})
					return
				}
				if !slices.Contains(allowedPlaceIds, placeID) {
					c.JSON(http.StatusForbidden, gin.H{
						"message": "Location access denied",
					})
					return
				}
			}
		} else {
			req.PlaceIds = make([]string, len(user.PlaceIds))
			for i, placeID := range user.PlaceIds {
				req.PlaceIds[i] = placeID.Hex()
			}
		}

		if len(req.DeptIds) > 0 {
			for _, id := range req.DeptIds {
				deptId, err := primitive.ObjectIDFromHex(id)
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Location ID"})
					return
				}
				if !slices.Contains(allowedDeptIds, deptId) {
					c.JSON(http.StatusForbidden, gin.H{
						"message": "Department access denied",
					})
					return
				}
			}
		} else {
			req.DeptIds = make([]string, len(user.DeptIds))
			for i, deptId := range user.PlaceIds {
				req.DeptIds[i] = deptId.Hex()
			}
		}

		assetItems, err := services.ListAssetItems(&req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, assetItems)
	}
}

// @Summary      List All Asset Items
// @Description  List All Asset Items
// @Tags         AssetList
// @Accept       json
// @Produce      json
// @Success      200      {object}  []models.AssetLists
// @Router       /asset/asset-list/list-all [get]
func ListAllAssetItems(c *gin.Context) {
	// Call the service to list the asset items
	assetItems, err := services.ListAllAssetItems()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, assetItems)
}

// @Summary      Get one asset record by id
// @Description  Get one asset record by id
// @Tags         AssetList
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "asset list ID"
// @Success      200      {object}  models.AssetLists
// @Router       /base/asset-list/one/{id} [get]
func GetOneAssetItem(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Must have id params!"})
		return
	}

	assetItem, err := services.GetOneAssetItemByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !user.SuperAdmin {
		assetData, ok := assetItem.(gin.H)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stock take form"})
			return
		}

		placeId, placeOk := assetData["placeId"].(string)
		deptId, deptOk := assetData["deptId"].(string)
		if !placeOk || !deptOk {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get asset data"})
			return
		}

		finalPlaceID, placeErr := primitive.ObjectIDFromHex(placeId)
		finalDeptID, deptErr := primitive.ObjectIDFromHex(deptId)

		if placeErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": placeErr.Error()})
			return
		}
		if deptErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": deptErr.Error()})
			return
		}
		if !slices.Contains(user.PlaceIds, finalPlaceID) {
			c.JSON(403, gin.H{
				"error": "Location access denied",
			})
			return
		}

		if !slices.Contains(user.DeptIds, finalDeptID) {
			c.JSON(403, gin.H{
				"error": "Department access denied",
			})
			return
		}
	}

	c.JSON(http.StatusOK, assetItem)

}

// @Summary      Get one asset record by code
// @Description  Get one asset record by code
// @Tags         AssetList
// @Accept       json
// @Produce      json
// @Param        code   path      string  true  "asset code"
// @Success      200      {object}  models.AssetLists
// @Router       /base/asset-list/code/{code} [get]
func GetOneAssetItemByAssetCode(c *gin.Context) {
	id := c.Param("code")
	assetItem, err := services.GetOneAssetItemByAssetCode(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, assetItem)
}

// @Summary      Update Asset Item record
// @Description  Update Asset Item record
// @Tags         AssetList
// @Accept       json
// @Produce      json
// @Param        request  body      models.AssetLists true  "Asset List Request Body"
// @Success      200      {object}  dto.GeneralUpdateResponse
// @Router       /asset/asset-list/update [post]
func UpdateAssetItem(c *gin.Context) {
	var updateData models.AssetLists
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if !user.SuperAdmin {
		placeID, err := primitive.ObjectIDFromHex(updateData.PlaceId)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid placeId"})
			return
		}

		deptID, err := primitive.ObjectIDFromHex(updateData.DeptId)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid deptId"})
			return
		}

		if !slices.Contains(user.PlaceIds, placeID) {
			c.JSON(403, gin.H{
				"error": "Location access denied",
			})
			return
		}
		if !slices.Contains(user.DeptIds, deptID) {
			c.JSON(403, gin.H{
				"error": "Department access denied",
			})
			return
		}
	}

	for i := range updateData.UploadAssetListFiles {
		if len(updateData.UploadAssetListFiles[i].Base64) > 7*1024*1024 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Image size exceeds 5MB limit"})
			return
		}
	}

	// Call the service to update the asset item
	updatedAsset, err := services.UpdateAssetItem(&updateData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updatedAsset)
}

// @Summary      Query Asset Data by Data Type
// @Description  Query Asset Data by Data Type
// @Tags         AssetList
// @Accept       json
// @Produce      json
// @Param        request  body      dto.DashboardReqDto true  "Dashboard Request Body"
// @Success      200      {object}	[]string
// @Router       /asset/asset-list/chart-query-date [post]
func QueryAssetDataByDataType(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if user.SuperAdmin == true || user.Manager == true {
		var req dto.DashboardReqDto
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Call the service to query asset data
		assetData, err := services.QueryMakerForData(&req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, assetData)
	} else {
		c.JSON(http.StatusForbidden, gin.H{
			"message": "Access denied",
		})
		return
	}
}

// @Summary      Get one asset file records by id
// @Description  Get one asset file records by id
// @Tags         AssetList
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "asset list ID"
// @Success      200  {object}  []models.AssetListFiles
// @Router       /base/asset-list/load-file/{id} [get]
func LoadFilesByAssetId(c *gin.Context) {
	id := c.Param("id")
	assetFiles, err := services.GetListAssetFiles(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, assetFiles)
}

// @Summary      Remove Asset File record
// @Description  Remove Asset File record
// @Tags         AssetList
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "asset file ID"
// @Success      200      {object}  dto.GeneralUpdateResponse
// @Router       /asset/asset-list/file-remove/{id} [delete]
func RemoveAssetFile(c *gin.Context) {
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
		id := c.Param("id")
		res, err := services.DeleteAssetFile(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, res)
	}
}

// @Summary      Batch upload Asset item record
// @Description  Batch upload Asset item record
// @Tags         AssetList
// @Accept       json
// @Produce      json
// @Param        request  body      []models.AssetTypes true  "Asset Type Request Body"
// @Success      200      string  "Batch upload Asset Type record"
// @Router       /asset/asset-list/batch-create [post]
func BatchUploadAssetList(c *gin.Context) {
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
		var codeTypes []dto.AssetListsPureDetails
		if err := c.ShouldBindJSON(&codeTypes); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := services.BatchCreateAssetItems(codeTypes)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

func RegisterAssetListRoutes(rg *gin.RouterGroup, handle *jwt.GinJWTMiddleware) {
	assetListGroup := rg.Group("/asset/asset-list", handle.MiddlewareFunc())
	{
		assetListGroup.POST("/create", CreateAssetList)
		assetListGroup.POST("/list", ListAssetItems)
		assetListGroup.GET("/list-all", ListAllAssetItems)
		assetListGroup.GET("/one/:id", GetOneAssetItem)
		assetListGroup.POST("/update", UpdateAssetItem)
		assetListGroup.GET("/load-file/:id", LoadFilesByAssetId)
		assetListGroup.GET("/code/:code", GetOneAssetItemByAssetCode)
		assetListGroup.DELETE("/file-remove/:id", RemoveAssetFile)
		assetListGroup.POST("/chart-query-date", QueryAssetDataByDataType)
		assetListGroup.POST("/filter/list", ListAssetItemsWithFilter)
		assetListGroup.POST("/batch-create", BatchUploadAssetList)
	}
}
