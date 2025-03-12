package main

import (
	"context"
	trippb "coolcar/proto/gen/go"
	"flag"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	addr = flag.String("addr", "localhost:8081", "the address to connect to")
)

func main() {
	flag.Parse()
	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	c := trippb.NewTripServiceClient(conn)

	// Contact the server and print out its response.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	r, err := c.GetTrip(ctx, &trippb.GetTripRequest{
		Id: "trip456",
	})
	if err != nil {
		log.Fatalf("could not get trip: %v", err)
	}
	fmt.Println("my trip is:", r)
}
