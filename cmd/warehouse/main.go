package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"

	"github.com/joho/godotenv"
	"github.com/nawafswe/warehouse-service/internal/db"
	itemsGrpc "github.com/nawafswe/warehouse-service/pkg/v1/handler/grpc"
	repo "github.com/nawafswe/warehouse-service/pkg/v1/repository"
	"github.com/nawafswe/warehouse-service/pkg/v1/usecase"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

var port = flag.Int("port", 90002, "grpc connection port")

func main() {

	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("failed to load .env file\n")
	}

	cred, err := credentials.NewServerTLSFromFile(os.Getenv("SERVER_CRT"), os.Getenv("SERVER_PEM"))

	if err != nil {
		log.Fatalf("failed to obtain server credentials\n")
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen for addr: %v, err: %v\n", port, err)
	}
	srvOpts := []grpc.ServerOption{grpc.Creds(cred)}
	s := grpc.NewServer(srvOpts...)

	dbConn, err := db.InitDB()
	if err != nil {
		log.Fatalf("failed to connect to db, err: %v\n", err)
	}
	// inject dependencies

	itemsRepo := repo.New(dbConn)
	itemsUseCase := usecase.New(itemsRepo)
	itemsGrpc.New(s, itemsUseCase)

	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to start a grpc server, err: %v\n", err)
	}

}
