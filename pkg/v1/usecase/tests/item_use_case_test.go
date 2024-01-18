package use_case_tests

import (
	"context"
	"errors"
	"github.com/nawafswe/warehouse-service/internal/models"
	messagingMocks "github.com/nawafswe/warehouse-service/mocks/github.com/nawafswe/warehouse-service/pkg/messaging"
	itemsMocks "github.com/nawafswe/warehouse-service/mocks/github.com/nawafswe/warehouse-service/pkg/v1"
	useCases "github.com/nawafswe/warehouse-service/pkg/v1/usecase"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
	"testing"
)

// test use cases

//ReserveItemStock(ctx context.Context, itemId int64, quantity int64) (models.Item, error)
//ListItems(ctx context.Context) ([]models.Item, error)
//ReleaseItemStock(ctx context.Context, itemId int64, quantity int64) (bool, error)
//CreateItem(ctx context.Context, i models.Item) (models.Item, error)
//GetItemById(ctx context.Context, id int64) (models.Item, error)
//DeleteItemById(ctx context.Context, id int64) error
//GetItemsByIds(ctx context.Context, ids []int64) ([]models.Item, error)
//HandleOrderCreatedEvent(ctx context.Context, order external.Order) error
//ReserveStockForOrderHandler(ctx context.Context)

func TestCreateItemsUseCase(t *testing.T) {
	tests := map[string]struct {
		Description    string
		Input          models.Item
		ExpectedResult models.Item
		ExpectedErr    error
		MockSetup      func(repo *itemsMocks.MockItemsRepo, in models.Item)
		MockAssertions func(t *testing.T, repo *itemsMocks.MockItemsRepo, in models.Item)
	}{
		"SuccessfullyCreateSingleItem": {
			Description:    "Should Create an item in the warehouse successfully",
			Input:          models.Item{Price: 2.50, Sku: "Pepsi", Quantity: 1000},
			ExpectedResult: models.Item{Model: gorm.Model{ID: 1}, Price: 2.50, Sku: "Pepsi", Quantity: 1000},
			MockSetup: func(repo *itemsMocks.MockItemsRepo, in models.Item) {
				newItem := in
				newItem.ID = 1
				repo.On("Create", mock.Anything, in).Return(newItem, nil)
			},
			MockAssertions: func(t *testing.T, repo *itemsMocks.MockItemsRepo, in models.Item) {
				repo.AssertNumberOfCalls(t, "Create", 1)
				repo.AssertCalled(t, "Create", mock.Anything, in)
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {

			t.Logf("running %s", name)
			repoMock := itemsMocks.NewMockItemsRepo(t)
			messagingMock := messagingMocks.NewMockMessageService(t)
			useCase := useCases.NewItemUseCase(repoMock, messagingMock)
			test.MockSetup(repoMock, test.Input)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			item, err := useCase.CreateItem(ctx, test.Input)

			repoMock.AssertExpectations(t)

			if !errors.Is(err, test.ExpectedErr) {
				t.Errorf("expected err with %v, but got %v", test.ExpectedErr, err)
			}
			if item != test.ExpectedResult {
				t.Errorf("expected item %v, but got %v", test.ExpectedResult, item)
			}
		})
	}
}

func TestReserveItemStockUseCase(t *testing.T) {
	tests := map[string]struct {
		Description    string
		Input          models.Item
		ExpectedResult models.Item
		ExpectedErr    error
		MockSetup      func(repo *itemsMocks.MockItemsRepo, pubSub *messagingMocks.MockMessageService, in models.Item)
		MockAssertions func(t *testing.T, repo *itemsMocks.MockItemsRepo, pubSub *messagingMocks.MockMessageService, in models.Item)
	}{
		"SuccessfullyReserveItemStock": {
			Description:    "Should reserve item stock successfully",
			Input:          models.Item{Model: gorm.Model{ID: 1}, Quantity: 10},
			ExpectedResult: models.Item{Model: gorm.Model{ID: 1}, Quantity: 90},
			MockSetup: func(repo *itemsMocks.MockItemsRepo, pubSub *messagingMocks.MockMessageService, in models.Item) {
				newItem := in
				newItem.Quantity = 100
				repo.On("Get", mock.Anything, int64(in.ID)).Return(newItem, nil)
				newItem.Quantity -= in.Quantity
				repo.On("Update", mock.Anything, int64(in.ID), models.Item{Quantity: newItem.Quantity}).Return(newItem, nil)
			},

			MockAssertions: func(t *testing.T, repo *itemsMocks.MockItemsRepo, pubSub *messagingMocks.MockMessageService, in models.Item) {
				newItem := in
				newItem.Quantity = 100
				newItem.Quantity -= in.Quantity
				repo.AssertCalled(t, "Get", mock.Anything, int64(in.ID))
				repo.AssertNumberOfCalls(t, "Get", 1)
				// change the signature of update to accept id and quantity instead of id and item struct
				repo.AssertCalled(t, "Update", mock.Anything, int64(in.ID), models.Item{Quantity: newItem.Quantity})
				repo.AssertExpectations(t)
			},
		},
		// TODO: ReserveStockForOrderHandler by mocking the pub sub
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {

			t.Logf("running %s", name)
			repoMock := itemsMocks.NewMockItemsRepo(t)
			messagingMock := messagingMocks.NewMockMessageService(t)
			useCase := useCases.NewItemUseCase(repoMock, messagingMock)
			test.MockSetup(repoMock, messagingMock, test.Input)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			item, err := useCase.ReserveItemStock(ctx, int64(test.Input.ID), test.Input.Quantity)
			test.MockAssertions(t, repoMock, messagingMock, test.Input)
			if !errors.Is(err, test.ExpectedErr) {
				t.Errorf("expected err with %v, but got %v", test.ExpectedErr, err)
			}
			if item != test.ExpectedResult {
				t.Errorf("expected item %v, but got %v", test.ExpectedResult, item)
			}
		})
	}
}
