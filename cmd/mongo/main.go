package main

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://cool:12345678@localhost:27017/coolcar?readPreference=primary&replicaSet=rs0"))
	if err != nil {
		panic(err)
	}
	defer func() {
		if err = client.Disconnect(context.TODO()); err != nil {
			panic(err)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	coll := client.Database("coolcar").Collection("account")
	//insertRows(ctx, coll)
	findRows(ctx, coll)
}

type Row struct {
	ID     bson.ObjectID `bson:"_id"`
	OpenID string        `bson:"open_id"`
}

func findRows(c context.Context, coll *mongo.Collection) {
	cursor, err := coll.Find(c, bson.M{})
	if err != nil {
		panic(err)
	}

	var results []Row

	fmt.Printf("%+v\n", cursor)
	if err = cursor.All(c, &results); err != nil {
		panic(err)
	}
	fmt.Println(results)
}

func insertRows(ctx context.Context, coll *mongo.Collection) {

	res, err := coll.InsertMany(ctx, []interface{}{
		bson.M{
			"open_id": "12333333",
		},
		bson.M{
			"open_id": "4562222222",
		},
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v", res)
}
