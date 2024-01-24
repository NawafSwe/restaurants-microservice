package grpc

import (
	"context"
	"github.com/nawafswe/restaurants-service/contextWrapper"

	"github.com/nawafswe/restaurants-service/internal/models"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
	pb "github.com/nawafswe/restaurants-service/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type MenuItemService struct {
	pb.UnimplementedMenuItemServiceServer
	UseCase interfaces.ItemsUseCase
}

func NewItemService(s grpc.ServiceRegistrar, u interfaces.ItemsUseCase) {
	srv := MenuItemService{UseCase: u}
	pb.RegisterMenuItemServiceServer(s, &srv)

}

func (s *MenuItemService) List(ctx context.Context, in *pb.MenuItemId) (*pb.MenuItemList, error) {
	ctx = contextWrapper.CorrelationId(ctx)
	items, err := s.UseCase.ListItems(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	pbItems := &pb.MenuItemList{}

	for _, i := range items {
		pbItems.MenuItems = append(pbItems.MenuItems, getItemFromItemModel(i))
	}

	return pbItems, nil
}
func (s *MenuItemService) Create(ctx context.Context, in *pb.MenuItem) (*pb.MenuItem, error) {
	ctx = contextWrapper.CorrelationId(ctx)
	item, err := s.UseCase.CreateItem(ctx, getItemFromGrpcRequest(in))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return getItemFromItemModel(item), nil
}
func (s *MenuItemService) Update(ctx context.Context, in *pb.MenuItem) (*pb.MenuItem, error) {
	ctx = contextWrapper.CorrelationId(ctx)
	//i, err := s.UseCase.ReserveItemStock(ctx, in.Id, in.Quantity)
	//if err != nil {
	//	return nil, status.Error(codes.Internal, err.Error())
	//}
	return &pb.MenuItem{}, nil
}
func (s *MenuItemService) Delete(ctx context.Context, in *pb.MenuItemId) (*emptypb.Empty, error) {
	ctx = contextWrapper.CorrelationId(ctx)
	err := s.UseCase.DeleteItemById(ctx, in.Id)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}
func (s *MenuItemService) Get(ctx context.Context, in *pb.MenuItemId) (*pb.MenuItem, error) {
	ctx = contextWrapper.CorrelationId(ctx)
	item, err := s.UseCase.GetItemById(ctx, in.Id)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return getItemFromItemModel(item), nil
}

func getItemFromGrpcRequest(in *pb.MenuItem) models.MenuItem {
	i := models.MenuItem{Price: in.Price}
	i.ID = uint(in.Id)
	return i
}
func getItemFromItemModel(in models.MenuItem) *pb.MenuItem {

	return &pb.MenuItem{
		Id:    int64(in.ID),
		Price: in.Price,
	}
}
