package use_case_tests

import (
	"context"
	"github.com/nawafswe/restaurants-service/internal/models"
	messagingMocks "github.com/nawafswe/restaurants-service/mocks/github.com/nawafswe/restaurants-service/pkg/messaging"
	repoMocks "github.com/nawafswe/restaurants-service/mocks/github.com/nawafswe/restaurants-service/pkg/v1"
	useCases "github.com/nawafswe/restaurants-service/pkg/v1/usecase"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
	"reflect"
	"testing"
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
