package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/joho/godotenv"
	"github.com/nawafswe/restaurants-service/internal/db"
	"github.com/nawafswe/restaurants-service/internal/logger"
	"github.com/nawafswe/restaurants-service/pkg/messaging"
	grpcServices "github.com/nawafswe/restaurants-service/pkg/v1/handler/grpc"
	repo "github.com/nawafswe/restaurants-service/pkg/v1/repository"
	"github.com/nawafswe/restaurants-service/pkg/v1/saga"
	"github.com/nawafswe/restaurants-service/pkg/v1/usecase"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"gopkg.in/DataDog/dd-trace-go.v1/ddtrace/tracer"
	"log"
	"net"
	"os"
	"strconv"
	"sync"
	"time"
)

var port = flag.Int("port", 9003, "grpc connection port")

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("failed to load .env file\n")
	}

	// enable tracing
	tracer.Start(
		tracer.WithEnv(os.Getenv("DD_ENV")),
		tracer.WithService(os.Getenv("SERVICE_NAME")),
		tracer.WithServiceVersion(os.Getenv("DD_VERSION")),
		tracer.WithAgentAddr(os.Getenv("DD_ADDR")),
	)
	defer tracer.Stop()

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen for addr: %v, err: %v\n", port, err)
	}

	isTLSEnabled, _ := strconv.ParseBool(os.Getenv("TLS_ENABLED"))
	log.Printf("isTLSEnabled: %v\n", isTLSEnabled)
	var srvOpts []grpc.ServerOption
	if isTLSEnabled {
		cred, err := credentials.NewServerTLSFromFile(os.Getenv("SERVER_CRT"), os.Getenv("SERVER_PEM"))
		if err != nil {
			log.Fatalf("failed to obtain server credentials\n")
		}
		srvOpts = append(srvOpts, grpc.Creds(cred))
	}
	//serverTrace := grpctrace.UnaryServerInterceptor(
	//	grpctrace.WithServiceName("RestaurantService"),
	//	grpctrace.WithStreamMessages(false),
	//)
	srvOpts = append(srvOpts, grpcServices.WithUnaryInterceptor())
	//srvOpts = append(srvOpts, grpc.UnaryInterceptor(serverTrace))
	s := grpc.NewServer(srvOpts...)

	ctx, cancel := context.WithCancel(context.Background())
	dbConn, err := db.InitDB()
	if err != nil {
		log.Fatalf("failed to connect to db, err: %v\n", err)
	}
	// inject dependencies
	ps := messaging.New(ctx, os.Getenv("GOOGLE_PROJECT_ID"))
	// on main exist make sure to prevent resources leaks and close the connection of pubsub client
	defer func(C messaging.MessageService) {
		if v, ok := ps.(messaging.MessageServiceImpl); ok {
			err := v.C.Close()
			if err != nil {
				log.Printf("failed to disconnect from google pubsub")
			}
			return
		}
		log.Printf("recieved message service is not kind of google pubsub")
	}(ps)
	l := logger.NewLogger()
	restaurantsRepo := repo.NewRestaurantRepo(dbConn)
	restaurantOrderRepo := repo.NewRestaurantOrderRepo(dbConn)
	menuItemsRepo := repo.NewMenuItemRepo(dbConn)
	restaurantsUseCase := usecase.NewRestaurantUseCase(restaurantsRepo, menuItemsRepo, ps)
	restaurantOrderUseCase := usecase.NewRestaurantOrderUseCase(ps, restaurantOrderRepo, restaurantsRepo, menuItemsRepo)
	restaurantSaga := saga.NewRestaurantOrderSaga(ps, restaurantOrderUseCase, l)
	grpcServices.NewRestaurantService(s, restaurantsUseCase, l)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		restaurantSaga.ReceiveNewOrdersHandler(ctx)
	}()
	go func() {
		// stop google pub sub listeners
		defer cancel()
		defer wg.Done()
		l.Info(map[string]any{
			"hostname": "localhost-1",
			"appname":  "restaurants-service",
		}, fmt.Sprintf("service startup at %v ", time.Now().GoString()))
		log.Printf("server is up and running at: %v\n", *port)
		if err := s.Serve(lis); err != nil {
			log.Fatalf("failed to start a grpc server, err: %v\n", err)
		}

	}()
	wg.Wait()

}
