package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Assignments struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"_id"`
	DeptId       primitive.ObjectID `bson:"deptId" json:"deptId"`
	StaffId      primitive.ObjectID `bson:"staffId" json:"staffId"`
	AssetId      primitive.ObjectID `bson:"assetId" json:"assetId"  binding:"required"`
	ExpiryDate   string             `bson:"expiryDate" json:"expiryDate"`
	ReceiptDate  string             `bson:"receiptDate" json:"receiptDate"`
	AssignByUser string             `bson:"assignByUser" json:"assignByUser"`
	Remark       string             `bson:"remark" json:"remark"`
	Status       int                `bson:"status" json:"status"`
	CreatedAt    time.Time          `bson:"createdAt,omitempty" json:"createdAt"`
	UpdatedAt    time.Time          `bson:"updatedAt,omitempty" json:"updatedAt"`
}
