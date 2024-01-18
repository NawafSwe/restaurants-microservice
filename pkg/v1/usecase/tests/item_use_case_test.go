package use_case_tests

import (
	"context"
	"errors"
	"github.com/nawafswe/warehouse-service/internal/models"
	itemsMocks "github.com/nawafswe/warehouse-service/mocks/github.com/nawafswe/warehouse-service/pkg/v1"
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

func TestItemsUseCase(t *testing.T) {
	singleItemsTests := map[string]struct {
		Description    string
		Input          models.Item
		ExpectedResult models.Item
		ExpectedErr    error
		MockSetup      func(t *testing.T, useCaseMock *itemsMocks.MockItemsUseCase, in models.Item)
		MockAssertions func(t *testing.T, useCaseMock *itemsMocks.MockItemsUseCase, in models.Item)
	}{
		"CreateSingleItemSuccessfully": {
			Description:    "Should Create an item in the warehouse successfully",
			Input:          models.Item{Price: 2.50, Sku: "Pepsi", Quantity: 1000},
			ExpectedResult: models.Item{Model: gorm.Model{ID: 1}, Price: 2.50, Sku: "Pepsi", Quantity: 1000},
			MockSetup: func(t *testing.T, useCaseMock *itemsMocks.MockItemsUseCase, in models.Item) {
				newItem := in
				newItem.ID = 1
				useCaseMock.On("CreateItem", mock.Anything, in).Return(newItem, nil)
			},
			MockAssertions: func(t *testing.T, useCaseMock *itemsMocks.MockItemsUseCase, in models.Item) {
				useCaseMock.AssertNumberOfCalls(t, "CreateItem", 1)
				useCaseMock.AssertCalled(t, "CreateItem", mock.Anything, in)
			},
		},
	}

	for name, test := range singleItemsTests {
		t.Run(name, func(t *testing.T) {

			t.Logf("running %s", name)
			useCase := itemsMocks.NewMockItemsUseCase(t)
			test.MockSetup(t, useCase, test.Input)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			item, err := useCase.CreateItem(ctx, test.Input)

			useCase.AssertExpectations(t)

			if !errors.Is(err, test.ExpectedErr) {
				t.Errorf("expected err with %v, but got %v", test.ExpectedErr, err)
			}
			if item != test.ExpectedResult {
				t.Errorf("expected item %v, but got %v", test.ExpectedResult, item)
			}
		})
	}
}
