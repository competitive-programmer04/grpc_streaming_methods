package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "server/proto/gen"

	"google.golang.org/grpc"
)

type server struct{
	pb.UnimplementedCalculatorServer
	pb.UnimplementedGreeterServer
}

func (s *server)Add(ctx context.Context,req *pb.AddRequest)(res *pb.AddResponse,err error){
	sum:=req.A+req.B
	fmt.Println("the sum of the numbers is ",sum)
	return &pb.AddResponse{
		Sum: sum,
	},nil
}

func(s *server)Greet(ctx context.Context,req *pb.HelloRequest)(res *pb.HelloResponse,err error){
	message:=fmt.Sprintf("hello %s",req.Name)
	fmt.Println(message)
	return &pb.HelloResponse{
		Message:message,
	},nil
}

func main() {
	port := "localhost:50051"
	lis, err := net.Listen("tcp",port)
	if err!=nil{
		log.Fatal("error in starting the server",err)
	}
	grpcServer:=grpc.NewServer()
	pb.RegisterCalculatorServer(grpcServer,&server{})
	pb.RegisterGreeterServer(grpcServer,&server{})

	fmt.Println("grpc server is started at ", port)
	ERR:=grpcServer.Serve(lis)
	if ERR!=nil{
		log.Fatal("failed to start grpc server",ERR)
	}
}