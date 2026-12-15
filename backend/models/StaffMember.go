package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type StaffMembers struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"_id"`
	DeptId      primitive.ObjectID `bson:"deptId" json:"deptId"`
	SysUserId   primitive.ObjectID `bson:"sysUserId" json:"sysUserId"`
	StaffNumber string             `bson:"staffNumber" json:"staffNumber"  binding:"required"`
	StaffName   string             `bson:"staffName" json:"staffName"`
	Avatar      string             `bson:"avatar" json:"avatar"`
	Remark      string             `bson:"remark" json:"remark"`
	Status      int                `bson:"status" json:"status"`
	CreatedAt   time.Time          `bson:"createdAt,omitempty" json:"createdAt"`
	UpdatedAt   time.Time          `bson:"updatedAt,omitempty" json:"updatedAt"`
}
