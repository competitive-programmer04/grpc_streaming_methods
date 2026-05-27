package main

import (
	"fmt"
	"io"
	"log"
	"net"
	pb "server/proto/gen"

	"google.golang.org/grpc"
)

type server struct{
	pb.UnimplementedNumberServer
}

func(s *server)SendNumber(stream pb.Number_SendNumberServer)error{
	var sum int32
	for {
		req,err:=stream.Recv()
		if err==io.EOF{
			return stream.SendAndClose(&pb.NumberResponse{Sum: sum})
		}
		if err!=nil{
			log.Fatal(err)
		}
		fmt.Printf("Number received %d\n",req.GetNumber())
		sum=sum+req.GetNumber()
	}
}

func main(){
	addr:="localhost:50051"
	lis,err:=net.Listen("tcp",addr)
	if err!=nil{
		log.Fatal("unbale to start the server due to the error",err)
	}
	fmt.Println("server started at ip address",addr)
	grpcServer:=grpc.NewServer()
	pb.RegisterNumberServer(grpcServer,&server{})

	ERR:=grpcServer.Serve(lis)
	if ERR!=nil{
		log.Fatal("unable to start the grpc server due to the error",ERR)
	}
}
