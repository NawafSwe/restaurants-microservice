package use_case_tests

//
//import (
//	"context"
//	"errors"
//	"github.com/nawafswe/restaurants-service/internal/models"
//	messagingMocks "github.com/nawafswe/restaurants-service/mocks/github.com/nawafswe/warehouse-service/pkg/messaging"
//	itemsMocks "github.com/nawafswe/restaurants-service/mocks/github.com/nawafswe/warehouse-service/pkg/v1"
//	"github.com/nawafswe/restaurants-service/pkg/v1/external"
//	useCases "github.com/nawafswe/restaurants-service/pkg/v1/usecase"
//	"github.com/stretchr/testify/mock"
//	"gorm.io/gorm"
//	"testing"
//)
//
//// test use cases
//// TODO: I will integrate with order service to pull items info.
////ReserveItemStock(ctx context.Context, itemId int64, quantity int64) (models.MenuItem, error)
////ListItems(ctx context.Context) ([]models.MenuItem, error)
////ReleaseItemStock(ctx context.Context, itemId int64, quantity int64) (bool, error)
////GetItemById(ctx context.Context, id int64) (models.MenuItem, error)
////DeleteItemById(ctx context.Context, id int64) error
////GetItemsByIds(ctx context.Context, ids []int64) ([]models.MenuItem, error)
//
//func TestCreateItemsUseCase(t *testing.T) {
//	tests := map[string]struct {
//		Description    string
//		Input          models.MenuItem
//		ExpectedResult models.MenuItem
//		ExpectedErr    error
//		MockSetup      func(repo *itemsMocks.MockItemsRepo, in models.MenuItem)
//		MockAssertions func(t *testing.T, repo *itemsMocks.MockItemsRepo, in models.MenuItem)
//	}{
//		"SuccessfullyCreateSingleItem": {
//			Description:    "Should Create an item in the warehouse successfully",
//			Input:          models.MenuItem{Price: 2.50},
//			ExpectedResult: models.MenuItem{Model: gorm.Model{ID: 1}, Price: 2.50},
//			MockSetup: func(repo *itemsMocks.MockItemsRepo, in models.MenuItem) {
//				newItem := in
//				newItem.ID = 1
//				repo.On("Create", mock.Anything, in).Return(newItem, nil)
//			},
//			MockAssertions: func(t *testing.T, repo *itemsMocks.MockItemsRepo, in models.MenuItem) {
//				repo.AssertNumberOfCalls(t, "Create", 1)
//				repo.AssertCalled(t, "Create", mock.Anything, in)
//			},
//		},
//	}
//
//	for name, test := range tests {
//		t.Run(name, func(t *testing.T) {
//
//			t.Logf("running %s", name)
//			repoMock := itemsMocks.NewMockItemsRepo(t)
//			messagingMock := messagingMocks.NewMockMessageService(t)
//			useCase := useCases.NewItemUseCase(repoMock, messagingMock)
//			test.MockSetup(repoMock, test.Input)
//			ctx, cancel := context.WithCancel(context.Background())
//			defer cancel()
//			item, err := useCase.CreateItem(ctx, test.Input)
//
//			repoMock.AssertExpectations(t)
//
//			if !errors.Is(err, test.ExpectedErr) {
//				t.Errorf("expected err with %v, but got %v", test.ExpectedErr, err)
//			}
//			if item != test.ExpectedResult {
//				t.Errorf("expected item %v, but got %v", test.ExpectedResult, item)
//			}
//		})
//	}
//}
//
//func TestReserveItemStockUseCase(t *testing.T) {
//	tests := map[string]struct {
//		Description    string
//		Input          models.MenuItem
//		ExpectedResult models.MenuItem
//		ExpectedErr    error
//		MockSetup      func(repo *itemsMocks.MockItemsRepo, pubSub *messagingMocks.MockMessageService, in models.MenuItem)
//		MockAssertions func(t *testing.T, repo *itemsMocks.MockItemsRepo, pubSub *messagingMocks.MockMessageService, in models.MenuItem)
//	}{
//		"SuccessfullyReserveItemStock": {
//			Description:    "Should reserve item stock successfully",
//			Input:          models.MenuItem{Model: gorm.Model{ID: 1}},
//			ExpectedResult: models.MenuItem{Model: gorm.Model{ID: 1}},
//			MockSetup: func(repo *itemsMocks.MockItemsRepo, pubSub *messagingMocks.MockMessageService, in models.MenuItem) {
//				newItem := in
//				repo.On("Get", mock.Anything, int64(in.ID)).Return(newItem, nil)
//				repo.On("Update", mock.Anything, int64(in.ID), models.MenuItem{}).Return(newItem, nil)
//			},
//
//			MockAssertions: func(t *testing.T, repo *itemsMocks.MockItemsRepo, pubSub *messagingMocks.MockMessageService, in models.MenuItem) {
//				repo.AssertCalled(t, "Get", mock.Anything, int64(in.ID))
//				repo.AssertNumberOfCalls(t, "Get", 1)
//				// change the signature of update to accept id and quantity instead of id and item struct
//				repo.AssertCalled(t, "Update", mock.Anything, int64(in.ID), models.MenuItem{})
//				repo.AssertExpectations(t)
//			},
//		},
//		// TODO: ReserveStockForOrderHandler by mocking the pub sub
//	}
//	for name, test := range tests {
//		t.Run(name, func(t *testing.T) {
//
//			t.Logf("running %s", name)
//			repoMock := itemsMocks.NewMockItemsRepo(t)
//			messagingMock := messagingMocks.NewMockMessageService(t)
//			useCase := useCases.NewItemUseCase(repoMock, messagingMock)
//			test.MockSetup(repoMock, messagingMock, test.Input)
//			ctx, cancel := context.WithCancel(context.Background())
//			defer cancel()
//			item, err := useCase.ReserveItemStock(ctx, int64(test.Input.ID), 0)
//			test.MockAssertions(t, repoMock, messagingMock, test.Input)
//			if !errors.Is(err, test.ExpectedErr) {
//				t.Errorf("expected err with %v, but got %v", test.ExpectedErr, err)
//			}
//			if item != test.ExpectedResult {
//				t.Errorf("expected item %v, but got %v", test.ExpectedResult, item)
//			}
//		})
//	}
//}
//
//func TestHandleOrderCreatedUseCase(t *testing.T) {
//	tests := map[string]struct {
//		Description string
//		Input       external.Order
//		ExpectedErr error
//	}{
//		"SuccessfullyReserveStocksAndApproveOrder": {
//			Description: "Should approve order and reserve item stocks",
//			Input: external.Order{
//				Id:         int64(1),
//				CustomerId: int64(1),
//				Status:     "New",
//				GrandTotal: 10,
//				Items: []external.OrderedItem{
//					{
//						OrderedItemId:   1,
//						Price:           10,
//						OrderedQuantity: 1,
//						Sku:             "pepsi",
//					},
//				},
//			},
//		},
//	}
//
//	for name, test := range tests {
//		t.Run(name, func(t *testing.T) {
//			itemsRepoMock := itemsMocks.NewMockItemsRepo(t)
//			messageMocks := messagingMocks.NewMockMessageService(t)
//			itemsUseCase := useCases.NewItemUseCase(itemsRepoMock, messageMocks)
//			if test.ExpectedErr == nil {
//				item := models.MenuItem{Model: gorm.Model{ID: 1}}
//				itemsRepoMock.On("GetItemsByIds", mock.Anything, []int64{1}).Return([]models.MenuItem{item}, nil)
//				itemsRepoMock.On("Get", mock.Anything, int64(1)).Return(item, nil)
//				messageMocks.On("PublishAsync", mock.Anything, "orderApproved", mock.Anything).Return(nil)
//				updatedItem := item
//				itemsRepoMock.On("Update", mock.Anything, int64(1), models.MenuItem{}).Return(updatedItem, nil)
//			}
//			ctx, cancel := context.WithCancel(context.Background())
//			defer cancel()
//			err := itemsUseCase.HandleOrderCreatedEvent(ctx, test.Input)
//			if !errors.Is(err, test.ExpectedErr) {
//				t.Errorf("expected err is %v, but got %v", test.ExpectedErr, err)
//			}
//
//		})
//	}
//}
