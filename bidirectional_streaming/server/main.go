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
	pb.UnimplementedChattingServer
}

func(s *server)Chat(stream pb.Chatting_ChatServer)error{
	for {
		req,err:=stream.Recv()
		if err==io.EOF{
			fmt.Println("request sending finished")
			return nil
		}
		if err!=nil{
			log.Fatal("Connection has been closed by the client")
		}
		fmt.Println("Client send ",req.GetMessage())
		ERR:=stream.Send(&pb.ChatMessage{
			Message: fmt.Sprintf("Server said %s",req.GetMessage()),
		})
		if ERR!=nil{
			log.Fatal(ERR)
		}
	}
}

func main() {
	addr := "localhost:50051"
	lis, err := net.Listen("tcp",addr)
	if err!=nil{
		log.Fatal("unable to start the connection due to some error ",err)
	}
	fmt.Println("server started at ip address ",addr)
	grpcServer:=grpc.NewServer()
	pb.RegisterChattingServer(grpcServer,&server{})
	ERR:=grpcServer.Serve(lis)
	if ERR!=nil{
		log.Fatal("unable to start the grpc server due to some error ",ERR)
	}
}