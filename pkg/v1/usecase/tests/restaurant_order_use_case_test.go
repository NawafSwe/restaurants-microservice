package use_case_tests

import (
	"context"
	"errors"
	"github.com/nawafswe/restaurants-service/internal/models"
	messagingMocks "github.com/nawafswe/restaurants-service/mocks/github.com/nawafswe/restaurants-service/pkg/messaging"
	repoMocks "github.com/nawafswe/restaurants-service/mocks/github.com/nawafswe/restaurants-service/pkg/v1"
	"github.com/nawafswe/restaurants-service/pkg/v1/usecase"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
	"reflect"
	"testing"
	"time"
)

func TestSuccessfullyCreateRestaurantOrder(t *testing.T) {
	tests := map[string]struct {
		Description    string
		Input          models.RestaurantOrder
		ExpectedResult models.RestaurantOrder
		ExpectedErr    error
	}{
		"SuccessfullyReceiveRestaurantOrder": {
			Description: "Should successfully receive restaurant order with one item",
			Input: models.RestaurantOrder{
				RestaurantId: 1,
				OrderId:      1,
				Status:       "New",
				OrderedItems: []models.OrderedItems{
					{
						OrderId:         1,
						MenuItemId:      1,
						Price:           2.5,
						OrderedQuantity: 1,
					},
				},
			},
			ExpectedResult: models.RestaurantOrder{
				Model:        gorm.Model{ID: 1},
				RestaurantId: 1,
				OrderId:      1,
				Status:       "New",
				OrderedItems: []models.OrderedItems{
					{
						Model:           gorm.Model{ID: 1},
						OrderId:         1,
						MenuItemId:      1,
						Price:           2.5,
						OrderedQuantity: 1,
					},
				},
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			messageBusMock := messagingMocks.NewMockMessageService(t)
			menuItemRepoMock := repoMocks.NewMockMenuItemRepo(t)
			restaurantRepoMock := repoMocks.NewMockRestaurantRepo(t)
			restaurantOrderRepoMock := repoMocks.NewMockRestaurantOrderRepo(t)
			restaurantOrderUseCase := usecase.NewRestaurantOrderUseCase(messageBusMock, restaurantOrderRepoMock, restaurantRepoMock, menuItemRepoMock)

			// setting up mocks
			restaurantRepoMock.On("Get", mock.Anything, int64(1)).Return(models.Restaurant{}, nil)
			menuItemRepoMock.On("ItemsAvailability", mock.Anything, []int64{1}).Return([]models.MenuItem{{RestaurantId: 1}}, nil)
			o := models.RestaurantOrder{
				Model:        gorm.Model{ID: 1},
				RestaurantId: 1,
				OrderId:      1,
				Status:       "New",
				OrderedItems: []models.OrderedItems{
					{
						Model:           gorm.Model{ID: 1},
						OrderId:         1,
						MenuItemId:      1,
						Price:           2.5,
						OrderedQuantity: 1,
					},
				},
			}
			restaurantOrderRepoMock.On("Create", mock.Anything, test.Input).Return(o, nil)
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Millisecond)
			defer cancel()
			result, err := restaurantOrderUseCase.CreateNewOrder(ctx, test.Input)
			if !errors.Is(err, test.ExpectedErr) {
				t.Errorf("expected err %v, got %v", test.ExpectedErr, err)
			}

			if !reflect.DeepEqual(result, test.ExpectedResult) {
				t.Errorf("expected result %v, got %v", test.ExpectedResult, result)
			}

			restaurantRepoMock.AssertNumberOfCalls(t, "Get", 1)
			restaurantOrderRepoMock.AssertNumberOfCalls(t, "Create", 1)
			menuItemRepoMock.AssertNumberOfCalls(t, "ItemsAvailability", 1)

		})
	}
}
