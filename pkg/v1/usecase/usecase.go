package usecase

import (
	"github.com/nawafswe/warehouse-service/internal/models"
	interfaces "github.com/nawafswe/warehouse-service/pkg/v1"
)

type UseCase struct {
	repo interfaces.ItemsRepo
}

func New(r interfaces.ItemsRepo) interfaces.ItemsUseCase {
	return &UseCase{repo: r}
}

func (u *UseCase) ReserveItemStock(itemId int64, quantity int64) (models.Item, error) {

	i, err := u.repo.Update(itemId, models.Item{Quantity: quantity})
	if err != nil {
		return i, err
	}
	return i, nil
}
func (u *UseCase) ListItems() ([]models.Item, error) {
	items, err := u.repo.List()
	if err != nil {
		return items, err
	}
	return items, nil
}
func (u *UseCase) ReleaseItemStock(itemId int64, quantity int64) (bool, error) {
	return true, nil
}

func (u *UseCase) CreateItem(i models.Item) (models.Item, error) {

	createdItem, err := u.repo.Create(i)
	if err != nil {
		return i, err
	}
	return createdItem, nil
}
func (u *UseCase) GetItemById(id int64) (models.Item, error) {
	item, err := u.repo.Get(id)

	if err != nil {
		return item, err
	}

	return item, nil
}

func (u *UseCase) DeleteItemById(id int64) error {
	return u.repo.Delete(id)
}
