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
	"go.mongodb.org/mongo-driver/mongo/options"
)

func CreateExcelFieldMatch(data *models.ExcelFieldMatchs) (interface{}, error) {
	collection := config.GetCollection("excel_field_matchs")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	filter := bson.M{"status": 1, "functionCode": data.FunctionCode, "functionName": data.FunctionName, "functionType": data.FunctionType}

	count, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, err
	}

	if count == 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if data.Status == 0 {
			data.Status = 1
		}

		if data.CreatedAt.IsZero() {
			data.CreatedAt = time.Now()
		}

		if data.UpdatedAt.IsZero() {
			data.UpdatedAt = time.Now()
		}

		result, err := collection.InsertOne(ctx, data)
		if err != nil {
			return nil, err
		}

		CreateActionRecord("Excel Field Match Create", "POST", "Excel Field Match", data, "Success")

		return result, nil
	} else {
		CreateActionRecord("Excel Field Match Create", "POST", "Excel Field Match", data, "Failed")
		return gin.H{"error": "This record already exist!"}, nil
	}
}

func GetOneExcelFieldMatch(id string) (interface{}, error) {
	collection := config.GetCollection("excel_field_matchs")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	filter := bson.M{"_id": objectID}

	var excelFieldMatch models.ExcelFieldMatchs
	err = collection.FindOne(ctx, filter).Decode(&excelFieldMatch)
	if err != nil {
		return nil, err
	}

	if excelFieldMatch.Status == 0 {
		return gin.H{"error": "This Excel Field Match record is voided!"}, nil
	} else {
		return excelFieldMatch, nil
	}

}

func GetOneExcelFieldMatchByCode(code string) (interface{}, error) {
	collection := config.GetCollection("excel_field_matchs")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"functionCode": code, "status": 1}

	var excelFieldMatch models.ExcelFieldMatchs
	err := collection.FindOne(ctx, filter).Decode(&excelFieldMatch)
	if err != nil {
		return nil, err
	}

	if excelFieldMatch.Status == 0 {
		return gin.H{"error": "This Excel Field Match record is voided!"}, nil
	} else {
		return excelFieldMatch, nil
	}
}

func InactiveOneExcelFieldMatch(id string) (interface{}, error) {

	collection := config.GetCollection("excel_field_matchs")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		return nil, err
	}

	filter := bson.M{"_id": objectID}

	var excelFieldMatch models.ExcelFieldMatchs
	err = collection.FindOne(ctx, filter).Decode(&excelFieldMatch)
	if err != nil {
		return nil, err
	}

	if excelFieldMatch.Status == 0 {
		CreateActionRecord("Excel Field Match Inactive", "DELETE", "Excel Field Match", excelFieldMatch, "Failed")
		return gin.H{"error": "This Excel Field Match record already voided!"}, nil
	} else {
		excelFieldMatch.Status = 0
		excelFieldMatch.UpdatedAt = time.Now()

		result, err := collection.UpdateOne(ctx, filter, bson.M{"$set": excelFieldMatch})
		if err != nil {
			return gin.H{"error": "Voided failed"}, err
		}
		CreateActionRecord("Excel Field Match Inactive", "DELETE", "Excel Field Match", excelFieldMatch, "Success")
		return result, nil
	}
}

func UpdateOneExcelFieldMatch(data *models.ExcelFieldMatchs) (interface{}, error) {

	collection := config.GetCollection("excel_field_matchs")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": data.ID}

	var excelFieldMatch models.ExcelFieldMatchs
	err := collection.FindOne(ctx, filter).Decode(&excelFieldMatch)
	if err != nil {
		return nil, err
	}

	if excelFieldMatch.Status == 0 {
		CreateActionRecord("Excel Field Match Update", "POST", "Excel Field Match", data, "Failed")
		return gin.H{"error": "This Excel Field Match record was voided!"}, nil
	} else {
		data.Status = excelFieldMatch.Status
		data.UpdatedAt = time.Now()
		result, err := collection.UpdateOne(ctx, filter, bson.M{"$set": data})
		if err != nil {
			return gin.H{"error": "Update failed"}, err
		}
		CreateActionRecord("Excel Field Match Update", "POST", "Excel Field Match", data, "Success")
		return result, nil
	}
}

func ExcelFieldMatchListAndPage(pageDto dto.ExcelFieldMatchPageDto) (interface{}, error) {

	collection := config.GetCollection("excel_field_matchs")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if pageDto.Page < 1 {
		pageDto.Page = 1
	}
	if pageDto.Limit < 1 {
		pageDto.Limit = 10
	}

	skip := (pageDto.Page - 1) * pageDto.Limit
	limit := pageDto.Limit

	filter := bson.M{"status": 1}

	if pageDto.Name != "" {
		filter["functionName"] = bson.M{"$regex": pageDto.Name, "$options": "i"}
	}

	if pageDto.Type != "" {
		filter["functionType"] = bson.M{"$regex": pageDto.Type, "$options": "i"}
	}

	count, errCount := collection.CountDocuments(ctx, filter)
	if errCount != nil {
		return nil, errCount
	}

	findOptions := options.Find()
	findOptions.SetSkip(int64(skip))
	findOptions.SetLimit(int64(limit))
	findOptions.SetSort(bson.D{{Key: "createdAt", Value: -1}})
	cursor, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var excelFieldMatchs []models.ExcelFieldMatchs
	for cursor.Next(ctx) {
		var excelFieldMatch models.ExcelFieldMatchs
		err := cursor.Decode(&excelFieldMatch)
		if err != nil {
			return nil, err
		}
		excelFieldMatchs = append(excelFieldMatchs, excelFieldMatch)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return gin.H{"lists": excelFieldMatchs, "total": count, "page": pageDto.Page, "limit": pageDto.Limit}, nil
}
