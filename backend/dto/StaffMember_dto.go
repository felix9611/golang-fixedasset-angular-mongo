package dto

import "go.mongodb.org/mongo-driver/bson/primitive"

type StaffMemberPageDto struct {
	DeptIds  []primitive.ObjectID `json:"deptIds"`
	PlaceIds []primitive.ObjectID `json:"placeIds"`
	Name     string               `json:"name"`
	Number   string               `json:"number"`
	Page     int64                `json:"page"`
	Limit    int64                `json:"limit"`
}
