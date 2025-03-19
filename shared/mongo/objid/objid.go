package objid

import (
	"coolcar/shared/id"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func FromID(id fmt.Stringer) (bson.ObjectID, error) {
	return bson.ObjectIDFromHex(id.String())
}

func MustFromID(id fmt.Stringer) bson.ObjectID {
	oid, err := FromID(id)
	if err != nil {
		panic(err)
	}
	return oid
}

func ToAccountID(oid bson.ObjectID) id.AccountID {
	return id.AccountID(oid.Hex())
}

func ToTripID(oid bson.ObjectID) id.TripID {
	return id.TripID(oid.Hex())
}
