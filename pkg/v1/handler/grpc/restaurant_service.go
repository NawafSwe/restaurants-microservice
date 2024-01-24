package grpc

import (
	"context"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
	pb "github.com/nawafswe/restaurants-service/proto"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type RestaurantService struct {
	pb.UnimplementedRestaurantServiceServer
	UseCase interfaces.RestaurantUseCase
}

func NewRestaurantService(s grpc.ServiceRegistrar, useCase interfaces.RestaurantUseCase) {
	srv := RestaurantService{UseCase: useCase}
	pb.RegisterRestaurantServiceServer(s, &srv)
}

func (r *RestaurantService) List(context.Context, *emptypb.Empty) (*pb.RestaurantList, error) {
	return &pb.RestaurantList{}, nil
}

func (r *RestaurantService) Create(context.Context, *pb.Restaurant) (*pb.Restaurant, error) {
	return &pb.Restaurant{}, nil
}

func (r *RestaurantService) Update(context.Context, *pb.Restaurant) (*pb.Restaurant, error) {
	return &pb.Restaurant{}, nil
}

func (r *RestaurantService) Delete(context.Context, *pb.RestaurantId) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (r *RestaurantService) Get(context.Context, *pb.RestaurantId) (*pb.Restaurant, error) {
	return &pb.Restaurant{}, nil
}
