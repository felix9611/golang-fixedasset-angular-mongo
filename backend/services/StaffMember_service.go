package services

import (
	"context"
	"golang-fixedasset-mongo-backend/backend/config"
	"golang-fixedasset-mongo-backend/backend/models"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func CreateStaffMember(staffMember models.StaffMembers) (interface{}, error) {
	filter := bson.M{"status": 1, "staffName": staffMember.StaffName}
	collection := config.GetCollection("staff_mmbers")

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
				return gin.H{"error": "Failed to create asset"}, errInsert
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
	collection := config.GetCollection("staff_mmbers")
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
