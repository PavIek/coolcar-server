package main

import (
	"context"
	blobpb "coolcar/blob/api/gen/v1"
	"coolcar/blob/blob"
	"coolcar/blob/cos"
	"coolcar/blob/dao"
	"coolcar/shared/server"
	"log"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func main() {
	logger, err := server.NewZapLogger()
	if err != nil {
		log.Fatalf("cannot create logger: %v", err)
	}

	mongoClient, err := mongo.Connect(options.Client().ApplyURI("mongodb://cool:12345678@localhost:27017/coolcar?readPreference=primary&replicaSet=rs0"))
	if err != nil {
		logger.Fatal("cannot connect mongodb", zap.Error(err))
	}
	defer func() {
		if err = mongoClient.Disconnect(context.Background()); err != nil {
			panic(err)
		}
	}()
	db := mongoClient.Database("coolcar")

	st, err := cos.NewService(
		"https://coolcar-1258036068.cos.ap-shanghai.myqcloud.com",
		"AKIDzlLgplT7appY2HRYWIq9F7mERREoAIH3",
		"aw5zg9PQEoAJDtLZaOyVvJYrzta3IJ6f")
	if err != nil {
		logger.Fatal("cannot create cos service", zap.Error(err))
	}
	logger.Sugar().Fatal(server.RunGRPCServer(&server.GRPCConfig{
		Name:   "blob",
		Addr:   ":8083",
		Logger: logger,
		RegisterFunc: func(s *grpc.Server) {
			blobpb.RegisterBlobServiceServer(s, &blob.Service{
				Storage: st,
				Mongo:   dao.NewMongo(db),
				Logger:  logger,
			})
		},
	}))
}
