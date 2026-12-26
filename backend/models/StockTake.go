package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type StockTakes struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"_id"`
	ActionName    string             `bson:"actionName" json:"actionName"`
	ActionPlaceId string             `bson:"actionPlaceId" json:"actionPlaceId"`
	Remark        string             `bson:"remark" json:"remark"`
	Status        int                `bson:"status" json:"status"`
	CreatedTime   string             `bson:"createdTime" json:"createdTime"`
	FinishTime    string             `bson:"finishTime" json:"finishTime"`
	CreatedBy     string             `bson:"createdBy" json:"createdBy"`
	FinishBy      string             `bson:"finishBy" json:"finishBy"`
}
