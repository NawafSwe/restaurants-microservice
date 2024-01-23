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

type ItemServer struct {
	pb.UnimplementedItemInventoryServiceServer
	UseCase interfaces.ItemsUseCase
}

func NewItemService(s grpc.ServiceRegistrar, u interfaces.ItemsUseCase) {
	srv := ItemServer{UseCase: u}
	pb.RegisterItemInventoryServiceServer(s, &srv)

}

func (s *ItemServer) List(ctx context.Context, _ *emptypb.Empty) (*pb.ItemList, error) {
	ctx = contextWrapper.CorrelationId(ctx)
	items, err := s.UseCase.ListItems(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	pbItems := &pb.ItemList{}

	for _, i := range items {
		pbItems.Items = append(pbItems.Items, getItemFromItemModel(i))
	}

	return pbItems, nil
}
func (s *ItemServer) Create(ctx context.Context, in *pb.Item) (*pb.Item, error) {
	ctx = contextWrapper.CorrelationId(ctx)
	item, err := s.UseCase.CreateItem(ctx, getItemFromGrpcRequest(in))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return getItemFromItemModel(item), nil
}
func (s *ItemServer) Update(ctx context.Context, in *pb.Item) (*pb.Item, error) {
	ctx = contextWrapper.CorrelationId(ctx)
	i, err := s.UseCase.ReserveItemStock(ctx, in.Id, in.Quantity)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return getItemFromItemModel(i), nil
}
func (s *ItemServer) Delete(ctx context.Context, in *pb.Item) (*emptypb.Empty, error) {
	ctx = contextWrapper.CorrelationId(ctx)
	err := s.UseCase.DeleteItemById(ctx, in.Id)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}
func (s *ItemServer) Get(ctx context.Context, in *pb.ItemId) (*pb.Item, error) {
	ctx = contextWrapper.CorrelationId(ctx)
	item, err := s.UseCase.GetItemById(ctx, in.Id)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return getItemFromItemModel(item), nil
}

func getItemFromGrpcRequest(in *pb.Item) models.Item {
	i := models.Item{Quantity: in.Quantity, Price: in.Price, Sku: in.Sku}
	i.ID = uint(in.Id)
	return i
}
func getItemFromItemModel(in models.Item) *pb.Item {

	return &pb.Item{
		Id:       int64(in.ID),
		Quantity: in.Quantity,
		Price:    in.Price,
		Sku:      in.Sku,
	}
}
