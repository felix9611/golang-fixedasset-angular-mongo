package services

import (
	"context"
	"golang-fixedasset-mongo-backend/backend/config"
	"golang-fixedasset-mongo-backend/backend/dto"
	"golang-fixedasset-mongo-backend/backend/models"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func CreateAssignment(assignment *models.Assignments, username string) (interface{}, error) {
	collection := config.GetCollection("assignments")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	checkStaff, err := GetOneStaffMember(assignment.StaffId.Hex())
	if err != nil {
		return nil, err
	}

	_, staffOk := checkStaff.(*models.StaffMembers)
	if !staffOk {
		CreateActionRecord("Assignment Create", "POST", "Assignment", assignment, "Failed")
		return gin.H{"message": "Not found staff data!"}, nil
	}

	if assignment.DeptId.IsZero() || assignment.AssetId.IsZero() {
		CreateActionRecord("Assignment Create", "POST", "Assignment", assignment, "Failed")
		return gin.H{"message": "Department and asset are required!"}, nil
	}

	if checkStaff != nil {
		checkDept, deptErr := GetOneDepartment(assignment.DeptId.Hex())
		checkAsset, assetErr := GetOneAssetItemByID(assignment.AssetId.Hex())

		_, deptOk := checkDept.(*models.Department)
		_, assetOk := checkAsset.(*models.AssetLists)

		if deptErr != nil || assetErr != nil || !deptOk || !assetOk {
			CreateActionRecord("Assignment Create", "POST", "Assignment", assignment, "Failed")
			return gin.H{"message": "Not found department or asset data!"}, nil
		}

		filter := bson.M{
			"assetId": assignment.AssetId,
			"deptId":  assignment.DeptId,
			"staffId": assignment.StaffId,
			"status":  1,
		}

		count, err := collection.CountDocuments(ctx, filter)
		if err != nil {
			return nil, err
		}
		if count > 0 {
			CreateActionRecord("Assignment Create", "POST", "Assignment", assignment, "Failed")
			return gin.H{"message": "Assignment already exists!"}, nil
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

func UpdateAssignment(assignment *models.Assignments) (interface{}, error) {
	collection := config.GetCollection("assignments")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	checkStaff, err := GetOneStaffMember(assignment.StaffId.Hex())
	if err != nil {
		return nil, err
	}

	_, staffOk := checkStaff.(*models.StaffMembers)
	if !staffOk {
		CreateActionRecord("Assignment Update", "POST", "Assignment", assignment, "Failed")
		return gin.H{"message": "Not found staff data!"}, nil
	}

	if assignment.DeptId.IsZero() || assignment.AssetId.IsZero() {
		CreateActionRecord("Assignment Update", "POST", "Assignment", assignment, "Failed")
		return gin.H{"message": "Department and asset are required!"}, nil
	}

	if checkStaff != nil {
		checkDept, deptErr := GetOneDepartment(assignment.DeptId.Hex())
		checkAsset, assetErr := GetOneAssetItemByID(assignment.AssetId.Hex())

		_, deptOk := checkDept.(*models.Department)
		_, assetOk := checkAsset.(*models.AssetLists)

		if deptErr != nil || assetErr != nil || !deptOk || !assetOk {
			CreateActionRecord("Assignment Update", "POST", "Assignment", assignment, "Failed")
			return gin.H{"message": "Not found department or asset data!"}, nil
		}

		filter := bson.M{"_id": assignment.ID, "status": 1}

		var oldData models.Assignments
		err = collection.FindOne(ctx, filter).Decode(&oldData)
		if err != nil || oldData.Status == 0 {
			CreateActionRecord("Assignment Update", "POST", "Assignment", assignment, "Failed")
			return gin.H{"message": "Assignment not found or already voided!"}, nil
		}

		assignment.Status = oldData.Status
		if assignment.AssignByUser == "" {
			assignment.AssignByUser = oldData.AssignByUser
		}
		assignment.UpdatedAt = time.Now()

		result, errUpdate := collection.UpdateOne(ctx, filter, bson.M{"$set": assignment})
		if errUpdate != nil {
			return gin.H{"error": "Failed to Update assignment"}, errUpdate
		}

		CreateActionRecord("Assignment Update", "POST", "Assignment", assignment, "Success")

		return result, nil

	} else {
		CreateActionRecord("Assignment Update", "POST", "Assignment", assignment, "Failed")
		return gin.H{"message": "Cannot without staff data!"}, nil
	}
}

func VoidOneAssignedAsset(id string) (interface{}, error) {
	collection := config.GetCollection("assignments")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	filter := bson.M{"_id": objectID}

	var assignment models.Assignments

	err = collection.FindOne(ctx, filter).Decode(&assignment)
	if err != nil {
		return nil, err
	}

	if assignment.Status == 0 {
		CreateActionRecord("Assignment Void", "DELETE", "Assignment", assignment, "Failed")
		return gin.H{"error": "This assignment is inactive", "void": false}, err
	} else {
		assignment.Status = 0
		assignment.UpdatedAt = time.Now()

		_, err := collection.UpdateOne(ctx, filter, bson.M{"$set": assignment})
		if err != nil {
			return gin.H{"error": "Void failed", "void": false}, err
		}
		CreateActionRecord("Assignment Void", "DELETE", "Assignment", assignment, "Success")
		return gin.H{"message": "Void success", "void": true}, nil
	}
}

func ListAssignedAsset(req dto.AssignedAssetReqDto, staffId string) (interface{}, error) {
	collection := config.GetCollection("assignments")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	staffIdObject, err := primitive.ObjectIDFromHex(staffId)
	if err != nil {
		return nil, err

	}

	filter := bson.M{
		"status":  1,
		"staffId": staffIdObject,
	}

	if req.Page < 1 {
		req.Page = 1
	}

	if req.Limit < 1 {
		req.Limit = 10
	}

	skip := (req.Page - 1) * req.Limit
	limit := req.Limit

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: filter}},

		// $lookup departments
		{{
			Key: "$lookup", Value: bson.D{
				{Key: "from", Value: "departments"},
				{Key: "let", Value: bson.D{
					{Key: "deptIdStr", Value: bson.D{
						{Key: "$convert", Value: bson.D{
							{Key: "input", Value: "$deptId"},
							{Key: "to", Value: "objectId"},
							{Key: "onError", Value: nil},
							{Key: "onNull", Value: nil},
						}},
					}},
				}},
				{Key: "pipeline", Value: mongo.Pipeline{
					{{Key: "$match", Value: bson.D{
						{Key: "$expr", Value: bson.D{
							{Key: "$eq", Value: bson.A{"$_id", "$$deptIdStr"}},
						}},
					}}},
				}},
				{Key: "as", Value: "department"},
			},
		}},

		// $lookup asset lists
		{{
			Key: "$lookup", Value: bson.D{
				{Key: "from", Value: "asset_lists"},
				{Key: "let", Value: bson.D{
					{Key: "assetIdStr", Value: bson.D{
						{Key: "$convert", Value: bson.D{
							{Key: "input", Value: "$assetId"},
							{Key: "to", Value: "objectId"},
							{Key: "onError", Value: nil},
							{Key: "onNull", Value: nil},
						}},
					}},
				}},
				{Key: "pipeline", Value: mongo.Pipeline{
					{{Key: "$match", Value: bson.D{
						{Key: "$expr", Value: bson.D{
							{Key: "$eq", Value: bson.A{"$_id", "$$assetIdStr"}},
						}},
					}}},
					{{Key: "$project", Value: bson.D{
						{Key: "_id", Value: 0},
						{Key: "assetCode", Value: 1},
						{Key: "assetName", Value: 1},
						{Key: "unit", Value: 1},
						{Key: "purchaseDate", Value: 1},
					}}},
				}},
				{Key: "as", Value: "assetlist"},
			},
		}},

		{{Key: "$unwind", Value: bson.D{{Key: "path", Value: "$assetlist"}, {Key: "preserveNullAndEmptyArrays", Value: true}}}},
		{{Key: "$unwind", Value: bson.D{{Key: "path", Value: "$department"}, {Key: "preserveNullAndEmptyArrays", Value: true}}}},

		{{Key: "$sort", Value: bson.D{{Key: "createdAt", Value: -1}}}},
		{{Key: "$skip", Value: skip}},
		{{Key: "$limit", Value: limit}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var FinalResults []bson.M
	if err := cursor.All(ctx, &FinalResults); err != nil {
		return nil, err
	}

	count, errCount := collection.CountDocuments(ctx, filter)
	if errCount != nil {
		return nil, errCount
	}

	return gin.H{"lists": FinalResults, "total": count, "page": req.Page, "limit": req.Limit}, nil
}
