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
	if err != nil {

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
		return result, nil
	}

	if count == 0 {
		return nil, err
	} else {
		CreateActionRecord("Asset Type Create", "POST", "Asset Type", blacklist, "Failed")
		return gin.H{"error": "This asset Type already exists"}, nil
	}
}
