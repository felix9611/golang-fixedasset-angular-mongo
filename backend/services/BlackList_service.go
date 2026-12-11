package services

import (
	"context"
	"golang-fixedasset-mongo-backend/backend/config"
	"golang-fixedasset-mongo-backend/backend/models"
	"net/netip"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func CreateBlacklistRecord(blacklist *models.BlackList) (interface{}, error) {
	collection := config.GetCollection("black_list")

	if blacklist.IpAddress == "" {
		CreateActionRecord("Asset Type Create", "POST", "Asset Type", blacklist, "Failed")
		return gin.H{"error": "Must have an ip address!"}, nil
	}

	blacklist.IpAddress = strings.TrimSpace(blacklist.IpAddress)
	ip, err := netip.ParseAddr(blacklist.IpAddress)
	if err != nil || !ip.Is4() {
		return gin.H{"error": "This ip address invalid!"}, nil
	}

	ipAddress := ip.String()

	filter := bson.M{
		"status":          1,
		"asn":             blacklist.ASN,
		"networkProvider": blacklist.NetworkProvider,
		"ipAddress":       ipAddress,
	}

	count, err := collection.CountDocuments(context.Background(), filter)

	if count == 0 {
		if blacklist.Status == 0 {
			blacklist.Status = 1
		}

		if blacklist.CreatedAt.IsZero() {
			blacklist.CreatedAt = time.Now()
		}

		if blacklist.UpdatedAt.IsZero() {
			blacklist.UpdatedAt = time.Now()
		}

		result, err := collection.InsertOne(context.Background(), blacklist)
		if err != nil {
			return nil, err
		}
		CreateActionRecord("Blacklist Create", "POST", "Blacklist", blacklist, "Failed")
		return result, nil
	} else {
		CreateActionRecord("Asset Type Create", "POST", "Asset Type", blacklist, "Failed")
		return gin.H{"error": "This asset Type already exists"}, nil
	}
}

func GetOneBlacklistRecord(id string) (interface{}, error) {
	collection := config.GetCollection("black_list")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err

	}
	filter := bson.M{"_id": objectID}

	var backListRecord models.BlackList
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = collection.FindOne(ctx, filter).Decode(&backListRecord)
	if err != nil {
		return nil, err
	}

	if backListRecord.Status == 0 {
		return gin.H{"error": "This Budget Record is voided!"}, nil
	} else {
		return &backListRecord, nil
	}
}

func VoidBlacklistRecord(id string) (interface{}, error) {
	collection := config.GetCollection("black_list")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err

	}
	filter := bson.M{"_id": objectID}

	var backListRecord models.BlackList
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = collection.FindOne(ctx, filter).Decode(&backListRecord)
	if err != nil {
		return nil, err
	}

	if backListRecord.Status == 0 {
		return gin.H{"error": "This Budget Record is voided!"}, nil
	} else {
		update := bson.M{
			"$set": bson.M{
				"status":    0,
				"updatedAt": time.Now(),
			},
		}
		_, err := collection.UpdateOne(ctx, filter, update)
		if err != nil {
			return nil, err
		}
		return gin.H{"message": "Blacklist Record voided successfully"}, nil
	}
}
