package main

import (
	"context"
	"fmt"
	"io"
	"log"

	pb "client/proto/gen"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn,err:=grpc.NewClient("localhost:50051",grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err!=nil{
		log.Fatal("unable to connect client ot the server due to the error",err)
	}
	defer conn.Close()
	ctx:=context.Background()
	client:=pb.NewFibonacciClient(conn)
	req:=pb.FibonacciRequest{
		N:20,
	}
	stream,ERR:=client.GenerateFibonacci(ctx,&req)
	if ERR!=nil{
		log.Fatal("some error occured")
	}
	for {
		res,err:=stream.Recv()
		if err==io.EOF{
			fmt.Println("End of stream")
		}
		if err!=nil{
			log.Fatal(err)
		}
		fmt.Printf("Fibonacci Number %d\n",res.GetNumber())
	}
}