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

func CreateStaffMember(staffMember models.StaffMembers) (interface{}, error) {
	filter := bson.M{"status": 1, "staffName": staffMember.StaffName}
	collection := config.GetCollection("staff_members")

	var existingStaff models.StaffMembers
	err := collection.FindOne(context.Background(), filter).Decode(&existingStaff)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			newStaffNumber, err := CreateNewStaffNumber()
			if err != nil {
				return nil, err
			}

			staffMember.Status = 1
			staffMember.CreatedAt = time.Now()
			staffMember.UpdatedAt = time.Now()
			staffMember.StaffNumber = newStaffNumber

			res, errInsert := collection.InsertOne(context.Background(), staffMember)
			if errInsert != nil {
				return gin.H{"error": "Failed to create staff member"}, errInsert
			}

			CreateActionRecord("Staff Member Create", "POST", "Staff Member", staffMember, "Success")

			return res, nil
		} else {
			CreateActionRecord("Staff Member Create", "POST", "Staff Member", staffMember, "Failed")
			// Some other error
			return gin.H{"error": "Failed to create Staff Member"}, err
		}
	}
	CreateActionRecord("Staff Member Create", "POST", "Staff Member", staffMember, "Failed")
	// If we get here, staff already exists
	return gin.H{"error": "This staff member already exists! Please check again!"}, nil
}

func CreateNewStaffNumber() (string, error) {
	collection := config.GetCollection("staff_members")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pipeline := mongo.Pipeline{
		{{Key: "$addFields", Value: bson.D{
			{Key: "staffNumberInt", Value: bson.D{
				{Key: "$convert", Value: bson.D{
					{Key: "input", Value: "$staffNumber"},
					{Key: "to", Value: "int"},
					{Key: "onError", Value: 0},
					{Key: "onNull", Value: 0},
				}},
			}},
		}}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: nil},
			{Key: "maxNumber", Value: bson.D{{Key: "$max", Value: "$staffNumberInt"}}},
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return "", err
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		return "", err
	}

	var maxNumber int
	if len(results) > 0 {
		if val, ok := results[0]["maxNumber"]; ok {
			// BSON to Go int
			switch v := val.(type) {
			case int32:
				maxNumber = int(v)
			case int64:
				maxNumber = int(v)
			case float64:
				maxNumber = int(v)
			default:
				maxNumber = 0
			}
		}
	}

	return formatNumber(maxNumber, 6), nil
}

func GetOneStaffMember(id string) (interface{}, error) {
	collection := config.GetCollection("staff_members")

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	filter := bson.M{"_id": objectID}

	var staffMembers models.StaffMembers
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = collection.FindOne(ctx, filter).Decode(&staffMembers)
	if err != nil {
		return nil, err
	}

	if staffMembers.Status == 0 {
		return gin.H{"error": "This staff member is voided!"}, nil
	} else {
		return &staffMembers, nil
	}
}

func UpdateStaffMember(staffMember models.StaffMembers) (interface{}, error) {
	collection := config.GetCollection("staff_members")

	filter := bson.M{"_id": staffMember.ID}

	var checkStaffMembers models.StaffMembers
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := collection.FindOne(ctx, filter).Decode(&checkStaffMembers)
	if err != nil {
		return nil, err
	}

	if checkStaffMembers.Status == 1 {
		if staffMember.DeptId.IsZero() {
			CreateActionRecord("Staff Member Update", "POST", "Staff Membert", staffMember, "Failed")
			return gin.H{"message": "Department is required!"}, nil
		}

		staffMember.UpdatedAt = time.Now()
		result, err := collection.UpdateOne(ctx, filter, bson.M{
			"$set": staffMember,
		})
		if err != nil {
			return nil, err
		}

		CreateActionRecord("Staff Member Update", "POST", "Staff Member", staffMember, "Success")

		return result, nil
	} else {
		CreateActionRecord("Staff Member Update", "POST", "Staff Member", staffMember, "Failed")
		return gin.H{"error": "This staff member not exists! Please check again!"}, nil
	}
}

func VoidStaffMemberById(id string) (interface{}, error) {
	collection := config.GetCollection("staff_members")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	filter := bson.M{"_id": objectID}

	var assignment models.StaffMembers

	err = collection.FindOne(ctx, filter).Decode(&assignment)

	if err != nil {
		return nil, err
	}

	if assignment.Status == 1 {
		assignment.Status = 0
		assignment.UpdatedAt = time.Now()

		result, err := collection.UpdateOne(ctx, filter, bson.M{
			"$set": assignment,
		})

		if err != nil {
			return nil, err
		}

		if result.MatchedCount == 1 {
			CreateActionRecord("Staff Member Void", "DELETE", "Staff Member", assignment, "Success")
			return gin.H{"message": "Staff Member voided!", "void": true}, nil
		} else {
			CreateActionRecord("Staff Member Void", "DELETE", "Staff Member", assignment, "Failed")
			return gin.H{"message": "Fail to void staff member, please try again!", "void": false}, nil
		}
	} else {
		CreateActionRecord("Staff Member Void", "DELETE", "Staff Member", assignment, "Failed")
		return gin.H{"message": "Staff Member is voided", "void": false}, nil
	}
}

func ListStaffMemberWithPage(req *dto.StaffMemberPageDto) (interface{}, error) {
	collection := config.GetCollection("staff_members")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if req.Page < 1 {
		req.Page = 1
	}

	if req.Limit < 1 {
		req.Limit = 10
	}

	filters := bson.M{
		"status": 1,
	}

	if len(req.DeptIds) > 0 {
		filters["deptId"] = bson.M{"$in": req.DeptIds}
	}

	if req.Number != "" {
		filters["staffNumber"] = req.Number
	}

	if req.Name != "" {
		filters["staffName"] = bson.M{"$regex": req.Name, "$options": "i"}
	}

	skip := int64((req.Page - 1) * req.Limit)
	limit := int64(req.Limit)

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: filters}}, // filters must be bson.D or bson.M
		// $lookup department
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
		{{Key: "$unwind", Value: bson.D{{Key: "path", Value: "$department"}, {Key: "preserveNullAndEmptyArrays", Value: true}}}},
		// $addFields assetCodeInt
		{{
			Key: "$addFields", Value: bson.D{
				{Key: "staffNumberInt", Value: bson.D{
					{Key: "$convert", Value: bson.D{
						{Key: "input", Value: "$staffNumber"},
						{Key: "to", Value: "int"},
						{Key: "onError", Value: 0}, // 防止 "" 出錯
						{Key: "onNull", Value: 0},
					}},
				}},
			},
		}},

		// sort
		{{Key: "$sort", Value: bson.D{{Key: "staffNumberInt", Value: 1}}}},
		// pagination

		{{Key: "$skip", Value: skip}},
		{{Key: "$limit", Value: limit}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	count, errCount := collection.CountDocuments(ctx, filters)
	if errCount != nil {
		return nil, errCount
	}

	return gin.H{"lists": results, "total": count, "page": req.Page, "limit": req.Limit}, nil
}
