package main

import (
	"log"
	"net"

	"pr2/gen/studentpb"
	"pr2/internal/student"

	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	repo := student.NewRepository()
	service := student.NewService(repo)

	server := grpc.NewServer()

	studentpb.RegisterStudentServiceServer(server, service)

	log.Println("gRPC server started on :50051")

	if err := server.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
