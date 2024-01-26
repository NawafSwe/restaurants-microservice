package translator

import (
	"github.com/nawafswe/restaurants-service/internal/models"
	pb "github.com/nawafswe/restaurants-service/proto"
)

// ToDomainRestaurantOrder
// function to translate incoming proto messages into domain objects, this need to validated and fixed as it is not 100 accurate maybe
func ToDomainRestaurantOrder(in *pb.Order) models.RestaurantOrder {
	var items []models.OrderedItems
	for _, item := range in.Items {
		i := models.OrderedItems{
			Price:           item.Price,
			OrderedQuantity: int64(item.OrderedQuantity),
			MenuItemId:      uint(item.OrderedItemId),
		}
		i.ID = uint(item.ItemId)
		items = append(items, i)
	}

	return models.RestaurantOrder{
		RestaurantId: uint(in.RestaurantId),
		OrderId:      in.OrderId,
		Status:       in.Status,
		OrderedItems: items,
	}
}
