package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "client/proto/gen"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	addr:="localhost:50051"
	conn,err:=grpc.NewClient(addr,grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err!=nil{
		log.Fatal("some error occured",err)
	}
	defer conn.Close()
	ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second)
	defer cancel()
	addclient:=pb.NewCalculatorClient(conn)
	greetclient:=pb.NewGreeterClient(conn)

	addreq:=pb.AddRequest{
		A:50,
		B:100,
	}
	addres,ERR:=addclient.Add(ctx,&addreq)
	if ERR!=nil{
		log.Fatal("could not add ",ERR)
	}
	fmt.Println("result",addres.Sum)

	greetReq:=pb.HelloRequest{
		Name: "vaibhav",
	}
	greetres,err:=greetclient.Greet(ctx,&greetReq)
	if err!=nil{
		log.Fatal("some error occured",err)
	}
	fmt.Println(greetres.Message)
}