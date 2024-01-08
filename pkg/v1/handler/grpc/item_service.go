package grpc

import (
	"context"

	interfaces "github.com/nawafswe/warehouse-service/pkg/v1"
	pb "github.com/nawafswe/warehouse-service/proto"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type ItemServer struct {
	pb.UnimplementedItemInventoryServiceServer
	UseCase interfaces.ItemsUseCase
}

func New(s grpc.ServiceRegistrar, u interfaces.ItemsUseCase) {
	srv := ItemServer{UseCase: u}
	pb.RegisterItemInventoryServiceServer(s, &srv)

}

func (s *ItemServer) List(ctx context.Context, _ *emptypb.Empty) (*pb.ItemList, error) {
	return &pb.ItemList{}, nil
}
func (s *ItemServer) Create(ctx context.Context, in *pb.Item) (*pb.Item, error) {
	return in, nil
}
func (s *ItemServer) Update(ctx context.Context, in *pb.Item) (*pb.Item, error) {
	return in, nil
}
func (s *ItemServer) Delete(ctx context.Context, in *pb.Item) (*emptypb.Empty, error) {
	return nil, nil
}
func (s *ItemServer) Get(ctx context.Context, in *pb.ItemId) (*pb.Item, error) {
	return &pb.Item{}, nil
}

// TODO: Implement transformers from rpc data to go structs
