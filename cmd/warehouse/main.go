package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/nawafswe/warehouse-service/internal/db"
	"github.com/nawafswe/warehouse-service/pkg/messaging"
	itemsGrpc "github.com/nawafswe/warehouse-service/pkg/v1/handler/grpc"
	repo "github.com/nawafswe/warehouse-service/pkg/v1/repository"
	"github.com/nawafswe/warehouse-service/pkg/v1/usecase"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

var port = flag.Int("port", 9003, "grpc connection port")

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("failed to load .env file\n")
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen for addr: %v, err: %v\n", port, err)
	}

	isTLSEnabled, _ := strconv.ParseBool(os.Getenv("TLS_ENABLED"))
	log.Printf("isTLSEnabled: %v\n", isTLSEnabled)
	srvOpts := []grpc.ServerOption{}
	if isTLSEnabled {
		cred, err := credentials.NewServerTLSFromFile(os.Getenv("SERVER_CRT"), os.Getenv("SERVER_PEM"))
		if err != nil {
			log.Fatalf("failed to obtain server credentials\n")
		}
		srvOpts = append(srvOpts, grpc.Creds(cred))
	}
	s := grpc.NewServer(srvOpts...)

	dbConn, err := db.InitDB()
	if err != nil {
		log.Fatalf("failed to connect to db, err: %v\n", err)
	}
	// inject dependencies

	itemsRepo := repo.New(dbConn)
	itemsUseCase := usecase.New(itemsRepo)
	itemsGrpc.New(s, itemsUseCase)

	ps := messaging.New(os.Getenv("GOOGLE_PROJECT_ID"))
	defer ps.C.Close()
	// generate pub sub client
	messaging.SetUpPubSub(&ps)
	log.Printf("server is up and running at: %v\n", *port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to start a grpc server, err: %v\n", err)
	}

}
