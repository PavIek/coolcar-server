package dao

import (
	"context"
	"coolcar/shared/id"
	mgutil "coolcar/shared/mongo"
	"coolcar/shared/mongo/objid"
	mongotesting "coolcar/shared/mongo/testing"
	"os"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestResolveAccountID(t *testing.T) {
	ctx := context.Background()
	client, err := mongotesting.NewClient()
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
			mgutil.IDFieldName: objid.MustFromID(id.AccountID("67d3adbe7df947a40e2d162b")),
			openIDField:        "openid_1",
		},
		bson.M{
			mgutil.IDFieldName: objid.MustFromID(id.AccountID("67d3adbe7df947a40e2d163b")),
			openIDField:        "openid_2",
		},
	})
	if err != nil {
		t.Fatalf("cannot insert initial values: %v", err)
	}
	mgutil.NewObjIDWithValue(id.AccountID("67d3adbe7df947a40e2d164b"))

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
			if id.String() != cc.want {
				t.Errorf("resolve account id: want: %q, got: %q", cc.want, id)
			}
		})
	}
}

func TestMain(m *testing.M) {
	os.Exit(mongotesting.RunWithMongoInDocker(m))
}
