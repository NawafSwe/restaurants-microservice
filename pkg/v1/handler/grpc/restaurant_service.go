package grpc

import (
	"context"
	"github.com/nawafswe/restaurants-service/pkg/logger"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
	"github.com/nawafswe/restaurants-service/pkg/v1/translator"
	pb "github.com/nawafswe/restaurants-service/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"time"
)

type RestaurantService struct {
	pb.UnimplementedRestaurantServiceServer
	UseCase interfaces.RestaurantUseCase
	logger  logger.Logger
}

func NewRestaurantService(s grpc.ServiceRegistrar, useCase interfaces.RestaurantUseCase, logger logger.Logger) {
	srv := RestaurantService{UseCase: useCase, logger: logger}
	pb.RegisterRestaurantServiceServer(s, &srv)
}

func (r *RestaurantService) ListRestaurants(ctx context.Context, _ *emptypb.Empty) (*pb.RestaurantList, error) {
	restaurants, err := r.UseCase.List(ctx)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	res := pb.RestaurantList{}
	for _, restaurant := range restaurants {
		res.Restaurants = append(res.Restaurants, translator.FromDomainRestaurant(restaurant))
	}
	return &res, nil
}

func (r *RestaurantService) CreateRestaurant(ctx context.Context, in *pb.Restaurant) (*pb.Restaurant, error) {
	start := time.Now()
	r.logger.Info(map[string]any{
		"process":        "CreateRestaurant",
		"time":           start,
		"correlation-id": ctx.Value("correlation-id"),
	}, "Executing CreateRestaurant RPC")
	createdRestaurant, err := r.UseCase.Create(ctx, translator.ToDomainRestaurant(in))
	if err != nil {
		r.logger.Error(map[string]any{"process": "CreateRestaurant", "error": err.Error(), "correlation-id": ctx.Value("correlation-id"), "time": time.Since(start)}, "failed create new restaurant")
		return nil, status.Errorf(codes.InvalidArgument, "failed to create a new restaurant, err: %v", err)
	}
	r.logger.Info(map[string]any{
		"process":        "CreateRestaurant",
		"time":           time.Since(start),
		"correlation-id": ctx.Value("correlation-id"),
	}, "Finished Executing CreateRestaurant RPC")
	return translator.FromDomainRestaurant(createdRestaurant), nil
}

// UpdateRestaurantGeneralInfo
// function updates restaurant info, for simplicity this rpc service will be only for updating
// restaurant name, and others info
// regarding menu items should have their own rpc services (remove, update, add, get) for specific restaurant
func (r *RestaurantService) UpdateRestaurantGeneralInfo(ctx context.Context, in *pb.Restaurant) (*pb.Restaurant, error) {
	res, err := r.UseCase.UpdateGeneralInfo(ctx, in.Id, translator.ToDomainRestaurant(in))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return translator.FromDomainRestaurant(res), nil
}

func (r *RestaurantService) DeleteRestaurant(ctx context.Context, in *pb.RestaurantId) (*emptypb.Empty, error) {
	err := r.UseCase.Delete(ctx, in.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &emptypb.Empty{}, nil
}
func (r *RestaurantService) GetRestaurant(ctx context.Context, in *pb.RestaurantId) (*pb.Restaurant, error) {
	restaurant, err := r.UseCase.Get(ctx, in.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return translator.FromDomainRestaurant(restaurant), nil
}

func (r *RestaurantService) AddMenuItem(ctx context.Context, in *pb.MenuItem) (*pb.MenuItem, error) {
	i, err := r.UseCase.AddMenuItem(ctx, translator.ToDomainRestaurantItem(in))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return translator.FromDomainRestaurantItem(i), nil
}

func (r *RestaurantService) ListMenuItems(ctx context.Context, in *pb.RestaurantId) (*pb.MenuItemList, error) {
	i, err := r.UseCase.ListMenuItems(ctx, in.Id)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	r.logger.Info(map[string]any{"items": i}, "")
	var items pb.MenuItemList
	for _, item := range i {
		items.MenuItems = append(items.MenuItems, translator.FromDomainRestaurantItem(item))
	}
	return &items, nil
}

func (r *RestaurantService) DeleteMenuItem(ctx context.Context, in *pb.MenuItem) (*emptypb.Empty, error) {
	if err := r.UseCase.DeleteMenuItem(ctx, translator.ToDomainRestaurantItem(in)); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil

}

func (r *RestaurantService) UpdateMenuItem(ctx context.Context, in *pb.MenuItem) (*pb.MenuItem, error) {
	i, err := r.UseCase.UpdateMenuItem(ctx, translator.ToDomainRestaurantItem(in))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return translator.FromDomainRestaurantItem(i), nil
}
