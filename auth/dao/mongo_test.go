package dao

import (
	"context"
	mgo "coolcar/shared/mongo"
	mongotesting "coolcar/shared/mongo/testing"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var mongoURI string

func TestResolveAccountID(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI(mongoURI))
	if err != nil {
		t.Fatalf("cannot connect mongodb: %v", err)
	}
	defer func() {
		if err = client.Disconnect(ctx); err != nil {
			panic(err)
		}
	}()
	m := NewMongo(client.Database("coolcar"))
	_, err = m.col.InsertMany(ctx, []interface{}{
		bson.M{
			mgo.IDField: mustObjID("67d3adbe7df947a40e2d162b"),
			openIDField: "openid_1",
		},
		bson.M{
			mgo.IDField: mustObjID("67d3adbe7df947a40e2d163b"),
			openIDField: "openid_2",
		},
	})
	if err != nil {
		t.Fatalf("cannot insert initial values: %v", err)
	}
	m.newObjID = func() bson.ObjectID {
		return mustObjID("67d3adbe7df947a40e2d164b")
	}

	cases := []struct {
		name   string
		openID string
		want   string
	}{
		{
			name:   "existing_user",
			openID: "openid_1",
			want:   "67d3adbe7df947a40e2d162b",
		},
		{
			name:   "another_existing_user",
			openID: "openid_2",
			want:   "67d3adbe7df947a40e2d163b",
		},
		{
			name:   "new_user",
			openID: "openid_3",
			want:   "67d3adbe7df947a40e2d164b",
		},
	}

	for _, cc := range cases {
		t.Run(cc.name, func(t *testing.T) {
			id, err := m.ResolveAccountID(context.Background(), cc.openID)
			if err != nil {
				t.Errorf("faild resolve account id for %q: %v", cc.openID, err)
			}
			if id != cc.want {
				t.Errorf("resolve account id: want: %q, got: %q", cc.want, id)
			}
		})
	}
}

func mustObjID(hex string) bson.ObjectID {
	objID, err := bson.ObjectIDFromHex(hex)
	if err != nil {
		panic(err)
	}
	return objID
}

func TestMain(m *testing.M) {
	os.Exit(mongotesting.RunWithMongoInDocker(m, &mongoURI))
}
