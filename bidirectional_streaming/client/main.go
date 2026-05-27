package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	pb "client/proto/gen"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051",grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err!=nil{
		log.Fatal("unable to connect client to the server due to some error ",err)
	}
	ctx:=context.Background()
	client:=pb.NewChattingClient(conn)
	stream,err:=client.Chat(ctx)
	if err!=nil{
		log.Fatal(err)
	}
	messages:=[]string{"Hi","How are you","GoodBye"}

	go func(){
		for {
			msg,err:=stream.Recv()
			if err==io.EOF{
				fmt.Println("response sending finished")
				return 
			}
			if err!=nil{
				log.Fatal(err)
			}
			fmt.Println(msg.GetMessage())
		}
	}()

	for _,msg:=range messages{
		err:=stream.Send(&pb.ChatMessage{Message: msg})
		if err!=nil{
			log.Fatal(err)
		}
		time.Sleep(time.Second)
	}
	stream.CloseSend()
}