package main

import (
	"context"
	coolenvpb "coolcar/shared/coolenv"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:18001", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}

	ac := coolenvpb.NewAIServiceClient(conn)
	c := context.Background()
	res, err := ac.MeasureDistance(c, &coolenvpb.MeasureDistanceRequest{
		From: &coolenvpb.Location{
			Latitude:  29.756825521115363,
			Longitude: 121.87222114786053,
		},
		To: &coolenvpb.Location{
			Latitude:  29.76075893022773,
			Longitude: 121.86845047746206,
		},
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v\n", res)
}
