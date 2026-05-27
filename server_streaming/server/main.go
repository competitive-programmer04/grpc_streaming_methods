package main

import (
	"fmt"
	"log"
	"net"
	pb "server/proto/gen"
	"time"

	"google.golang.org/grpc"
)

type server struct{
	pb.UnimplementedFibonacciServer
}

func(s *server)GenerateFibonacci(req *pb.FibonacciRequest,stream pb.Fibonacci_GenerateFibonacciServer) error{
	n:=req.N
	a,b:=1,1
	for i:=1;i<=int(n);i++{
		num:=a+b
		err:=stream.Send(&pb.FibonacciResponse{
			Number: int32(num),
		})
		if err!=nil{
			log.Fatal("the connection between client and server is closed unexpectedly due to the error",err)
		}
		a=b;b=num
		time.Sleep(time.Second)
	}
	return nil
}

func main(){
	addr:="localhost:50051"
	lis,err:=net.Listen("tcp",addr)
	if err!=nil{
		log.Fatal("unable to start the server")
	}
	fmt.Println("server started at ip address",addr)
	grpcServer:=grpc.NewServer()
	pb.RegisterFibonacciServer(grpcServer,&server{})

	ERR:=grpcServer.Serve(lis)
	if ERR!=nil{
		log.Fatal("unable to start the grpc server")
	}
}
