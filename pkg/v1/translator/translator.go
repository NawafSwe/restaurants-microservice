package translator

import (
	"github.com/nawafswe/restaurants-service/internal/models"
	pb "github.com/nawafswe/restaurants-service/proto"
)

func ToDomainRestaurant(in *pb.Restaurant) models.Restaurant {
	var items []models.MenuItem
	for _, item := range in.MenuItems {
		i := models.MenuItem{
			Name:         item.Name,
			RestaurantId: uint(item.RestaurantId),
			IsAvailable:  item.IsAvailable,
			Price:        item.Price,
		}
		if item.Id != 0 {
			i.ID = uint(item.Id)
		}
		items = append(items, i)
	}

	r := models.Restaurant{
		Name:      in.Name,
		MenuItems: items,
	}
	if in.Id != 0 {
		r.ID = uint(in.Id)
	}
	return r
}

func FromDomainRestaurant(in models.Restaurant) *pb.Restaurant {
	var items []*pb.MenuItem
	for _, item := range in.MenuItems {
		i := &pb.MenuItem{
			Name:         item.Name,
			RestaurantId: int64(item.RestaurantId),
			IsAvailable:  item.IsAvailable,
			Price:        item.Price,
		}
		if item.ID != 0 {
			i.Id = int64(item.ID)
		}
		items = append(items, i)
	}

	r := &pb.Restaurant{
		Name:      in.Name,
		MenuItems: items,
	}
	if in.ID != 0 {
		r.Id = int64(in.ID)
	}
	return r
}

func FromDomainRestaurantItem(in models.MenuItem) *pb.MenuItem {
	return &pb.MenuItem{
		Id:           int64(in.ID),
		Name:         in.Name,
		RestaurantId: int64(in.RestaurantId),
		IsAvailable:  in.IsAvailable,
		Price:        in.Price,
	}
}

func ToDomainRestaurantItem(in *pb.MenuItem) models.MenuItem {
	m := models.MenuItem{
		Name:         in.Name,
		RestaurantId: uint(in.RestaurantId),
		IsAvailable:  in.IsAvailable,
		Price:        in.Price,
	}
	m.ID = uint(in.Id)
	return m
}
