package grpc

import (
	"context"
	"github.com/nawafswe/restaurants-service/internal/models"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
	pb "github.com/nawafswe/restaurants-service/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

func (s *RestaurantService) ListRestaurants(ctx context.Context, _ *emptypb.Empty) (*pb.RestaurantList, error) {
	restaurants, err := s.UseCase.List(ctx)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	res := pb.RestaurantList{}
	for _, r := range restaurants {
		res.Restaurants = append(res.Restaurants, fromDomain(r))
	}
	return &res, nil
}

func (s *RestaurantService) CreateRestaurant(ctx context.Context, in *pb.Restaurant) (*pb.Restaurant, error) {
	createdRestaurant, err := s.UseCase.Create(ctx, toDomain(in))
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "failed to create a new restaurant, err: %v", err)
	}
	return fromDomain(createdRestaurant), nil
}

// UpdateRestaurantGeneralInfo
// function updates restaurant info, for simplicity this rpc service will be only for updating
// restaurant name, and others info
// regarding menu items should have their own rpc services (remove, update, add, get) for specific restaurant
func (s *RestaurantService) UpdateRestaurantGeneralInfo(ctx context.Context, in *pb.Restaurant) (*pb.Restaurant, error) {
	res, err := s.UseCase.UpdateGeneralInfo(ctx, in.Id, toDomain(in))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return fromDomain(res), nil
}

func (s *RestaurantService) DeleteRestaurant(ctx context.Context, in *pb.RestaurantId) (*emptypb.Empty, error) {
	err := s.UseCase.Delete(ctx, in.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &emptypb.Empty{}, nil
}
func (s *RestaurantService) GetRestaurant(ctx context.Context, in *pb.RestaurantId) (*pb.Restaurant, error) {
	restaurant, err := s.UseCase.Get(ctx, in.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return fromDomain(restaurant), nil
}

//

func toDomain(in *pb.Restaurant) models.Restaurant {
	var items []models.MenuItem
	for _, item := range in.MenuItems {
		i := models.MenuItem{
			Name:         item.Name,
			RestaurantId: uint(item.RestaurantId),
			IsAvailable:  item.IsAvailable,
			Price:        item.Price,
		}
		if item.Id != 0 {
			i.ID = uint(item.Id)
		}
		items = append(items, i)
	}

	r := models.Restaurant{
		Name:      in.Name,
		MenuItems: items,
	}
	if in.Id != 0 {
		r.ID = uint(in.Id)
	}
	return r
}

func fromDomain(in models.Restaurant) *pb.Restaurant {
	var items []*pb.MenuItem
	for _, item := range in.MenuItems {
		i := &pb.MenuItem{
			Name:         item.Name,
			RestaurantId: int64(item.RestaurantId),
			IsAvailable:  item.IsAvailable,
			Price:        item.Price,
		}
		if item.ID != 0 {
			i.Id = int64(item.ID)
		}
		items = append(items, i)
	}

	r := &pb.Restaurant{
		Name:      in.Name,
		MenuItems: items,
	}
	if in.ID != 0 {
		r.Id = int64(in.ID)
	}
	return r
}
