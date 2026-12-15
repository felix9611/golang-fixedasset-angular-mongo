package services

import (
	"context"
	"golang-fixedasset-mongo-backend/backend/config"
	"golang-fixedasset-mongo-backend/backend/models"
	"time"

	"github.com/gin-gonic/gin"
)

func CreateAssignment(assignment *models.Assignments, username string) (interface{}, error) {
	collection := config.GetCollection("assignments")

	checkStaff, err := GetOneStaffMember(assignment.StaffId.Hex())
	if err != nil {
		return nil, err
	}

	if assignment.DeptId.IsZero() || assignment.AssetId.IsZero() {
		CreateActionRecord("Assignment Create", "POST", "Assignment", assignment, "Failed")
		return gin.H{"message": "Department and asset are required!"}, nil
	}

	if checkStaff != nil {
		checkDept, deptErr := GetOneDepartment(assignment.DeptId.Hex())
		checkAsset, assetErr := GetOneAssetItemByID(assignment.AssetId.Hex())

		if deptErr != nil || assetErr != nil || checkDept == nil || checkAsset == nil {
			CreateActionRecord("Assignment Create", "POST", "Assignment", assignment, "Failed")
			return gin.H{"message": "Not found department or asset data!"}, nil
		}

		assignment.AssignByUser = username
		assignment.CreatedAt = time.Now()
		assignment.UpdatedAt = time.Now()
		assignment.Status = 1

		res, errInsert := collection.InsertOne(context.Background(), assignment)
		if errInsert != nil {
			return gin.H{"error": "Failed to create asset"}, errInsert
		}

		CreateActionRecord("Assignment Create", "POST", "Assignment", assignment, "Success")

		return res, nil

	} else {
		CreateActionRecord("Assignment Create", "POST", "Assignment", assignment, "Failed")
		return gin.H{"message": "Cannot without user!"}, nil
	}

}
