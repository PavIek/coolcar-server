package mgo

import "go.mongodb.org/mongo-driver/v2/bson"

const IDField = "_id"

type ObjectID struct {
	ID bson.ObjectID `bson:"_id"`
}

func Set(v interface{}) bson.M {
	return bson.M{
		"$set": v,
	}
}

func SetOnInsert(v interface{}) bson.M {
	return bson.M{
		"$setOnInsert": v,
	}
}
