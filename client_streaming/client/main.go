package main

import (
	pb "client/proto/gen"
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051",grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err!=nil{
		log.Fatal("unable to connect the client with the server due to error ",err)
	}
	defer conn.Close()
	ctx:=context.Background()
	client:=pb.NewNumberClient(conn)
	stream,ERR:=client.SendNumber(ctx)
	if ERR!=nil{
		log.Fatal("some error occured ",ERR)
	}
	var number int32
	fmt.Scanf("enter the range of number %d\n",&number)
	for num:=range number{
		fmt.Printf("number send to server %d\n",num)
		err:=stream.Send(&pb.NumberRequest{Number: int32(num)})
		if err!=nil{
			log.Fatal("the connection between client and server was unexpectdely closed due to error ",err)
		}
		time.Sleep(time.Second)
	}
	res,err:=stream.CloseAndRecv()
	if err!=nil{
		log.Fatal(err)
	}
	fmt.Printf("total sum is %d\n",res.Sum)
}