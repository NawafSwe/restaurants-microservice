package use_case_tests

import (
	"context"
	"fmt"
	"github.com/google/go-cmp/cmp"
	"github.com/nawafswe/restaurants-service/internal/models"
	messagingMocks "github.com/nawafswe/restaurants-service/mocks/github.com/nawafswe/restaurants-service/pkg/messaging"
	repoMocks "github.com/nawafswe/restaurants-service/mocks/github.com/nawafswe/restaurants-service/pkg/v1"
	useCases "github.com/nawafswe/restaurants-service/pkg/v1/usecase"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
	"reflect"
	"testing"
	"time"
)

func TestSuccessCreateRestaurantUseCase(t *testing.T) {
	tests := map[string]struct {
		Description    string
		Input          models.Restaurant
		ExpectedResult models.Restaurant
		ExpectedErr    error
	}{
		"ShouldCreateRestaurantWithMenuItemsSuccessfully": {
			Description: "Test Should Create a New Restaurant with a Single Menu Item",
			Input: models.Restaurant{
				Name: "StarBucks",
				MenuItems: []models.MenuItem{
					{Name: "Medium Americano Coffee", Price: 18.00, IsAvailable: true},
				},
			},
			ExpectedResult: models.Restaurant{
				Model: gorm.Model{ID: 1},
				Name:  "StarBucks",
				MenuItems: []models.MenuItem{
					{Model: gorm.Model{ID: 1}, Name: "Medium Americano Coffee", Price: 18.00, IsAvailable: true},
				},
			},
		},
		"ShouldCreateRestaurantWithoutMenuItemsSuccessfully": {
			Description: "Test Should Create a New Restaurant with a Single Menu Item",
			Input: models.Restaurant{
				Name: "StarBucks",
			},
			ExpectedResult: models.Restaurant{
				Model: gorm.Model{ID: 1},
				Name:  "StarBucks",
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			menuItemsRepoMock := repoMocks.NewMockMenuItemRepo(t)
			restaurantRepoMock := repoMocks.NewMockRestaurantRepo(t)
			messageMock := messagingMocks.NewMockMessageService(t)
			useCase := useCases.NewRestaurantUseCase(restaurantRepoMock, menuItemsRepoMock, messageMock)
			restaurantRepoMock.On("Create", mock.Anything, test.Input).Return(test.ExpectedResult, nil)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			res, err := useCase.Create(ctx, test.Input)
			restaurantRepoMock.AssertCalled(t, "Create", mock.Anything, test.Input)
			restaurantRepoMock.AssertNumberOfCalls(t, "Create", 1)
			if err != nil {
				t.Errorf("expected err to be nil but got %v", err)
			}
			if !reflect.DeepEqual(res, test.ExpectedResult) {
				t.Errorf("expected response %v, but got %v", test.ExpectedResult, res)
			}
		})
	}
}

func TestAddMenuItems(t *testing.T) {
	tests := map[string]struct {
		Description    string
		Input          models.MenuItem
		ExpectedResult models.MenuItem
		ExpectedErr    error
	}{
		"TestAddAvailableMenuItemSuccessfully": {
			Description: "Should Add menu item successfully with status available to a restaurant",
			Input: models.MenuItem{
				RestaurantId: 1,
				Name:         "V60",
				Price:        24,
				IsAvailable:  true,
			},
			ExpectedResult: models.MenuItem{
				Model:        gorm.Model{ID: 1},
				RestaurantId: 1,
				Name:         "V60",
				Price:        24,
				IsAvailable:  true,
			},
			ExpectedErr: nil,
		},
		"TestFailureAddMenuItem": {
			Description: "Should fail add menu item due to invalid restaurant id",
			Input: models.MenuItem{
				RestaurantId: 33,
				Name:         "V60",
				Price:        24,
				IsAvailable:  true,
			},
			ExpectedResult: models.MenuItem{},
			ExpectedErr:    fmt.Errorf("given restaurant id 33 is invalid, err: not found"),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			restaurantRepoMock := repoMocks.NewMockRestaurantRepo(t)
			menuItemRepoMock := repoMocks.NewMockMenuItemRepo(t)
			messageBusMock := messagingMocks.NewMockMessageService(t)
			useCase := useCases.NewRestaurantUseCase(restaurantRepoMock, menuItemRepoMock, messageBusMock)

			if test.ExpectedErr == nil {
				restaurantRepoMock.On("Get", mock.Anything, int64(test.Input.RestaurantId)).Return(models.Restaurant{}, nil)
				newItem := test.Input
				newItem.ID = 1
				menuItemRepoMock.On("Create", mock.Anything, test.Input).Return(newItem, nil)
			} else {
				restaurantRepoMock.On("Get", mock.Anything, int64(test.Input.RestaurantId)).Return(models.Restaurant{}, fmt.Errorf("not found"))

			}
			ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
			defer cancel()
			res, err := useCase.AddMenuItem(ctx, test.Input)
			if err != nil && test.ExpectedErr == nil {
				t.Errorf("expected error %v, but got %v", test.ExpectedErr, err)
			}

			if !cmp.Equal(res, test.ExpectedResult) {
				t.Errorf(cmp.Diff(res, test.ExpectedResult))
			}
			// will be called either way
			restaurantRepoMock.AssertExpectations(t)
			if test.ExpectedErr == nil {
				menuItemRepoMock.AssertExpectations(t)
			}

		})
	}
}
