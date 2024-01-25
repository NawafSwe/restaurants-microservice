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

func (r *RestaurantService) List(context.Context, *emptypb.Empty) (*pb.RestaurantList, error) {
	return &pb.RestaurantList{}, nil
}

func (r *RestaurantService) Create(ctx context.Context, in *pb.Restaurant) (*pb.Restaurant, error) {
	createdRestaurant, err := r.UseCase.Create(ctx, toDomain(in))
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "failed to create a new restaurant, err: %v", err)
	}
	return fromDomain(createdRestaurant), nil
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
