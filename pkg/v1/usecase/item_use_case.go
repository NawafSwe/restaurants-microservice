package usecase

import (
	"cloud.google.com/go/pubsub"
	"context"
	"errors"
	"fmt"
	"github.com/nawafswe/warehouse-service/internal/models"
	"github.com/nawafswe/warehouse-service/pkg/messaging"
	interfaces "github.com/nawafswe/warehouse-service/pkg/v1"
	pb "github.com/nawafswe/warehouse-service/proto"
	"google.golang.org/protobuf/proto"
	"log"
)

type ItemUseCaseImpl struct {
	repo         interfaces.ItemsRepo
	pubSubClient messaging.PUBSUB
}

func NewItemUseCase(r interfaces.ItemsRepo, pubSubClient messaging.PUBSUB) interfaces.ItemsUseCase {
	return &ItemUseCaseImpl{repo: r, pubSubClient: pubSubClient}
}

func (u ItemUseCaseImpl) ReserveItemStock(itemId int64, quantity int64) (models.Item, error) {

	if quantity < 0 {
		return models.Item{}, errors.New("supplied quantity should be greater than zero")
	}

	foundItem, err := u.GetItemById(itemId)
	if err != nil {
		return models.Item{}, err
	}

	if quantity > foundItem.Quantity || foundItem.Quantity-quantity < 0 {
		return models.Item{}, fmt.Errorf("given quantity : %v, cannot be reserved, current stock is: %v", quantity, foundItem.Quantity)
	}

	i, err := u.repo.Update(itemId, models.Item{Quantity: foundItem.Quantity - quantity})

	if err != nil {
		return i, err
	}
	return i, nil
}
func (u ItemUseCaseImpl) ListItems() ([]models.Item, error) {
	items, err := u.repo.List()
	if err != nil {
		return items, err
	}
	return items, nil
}
func (u ItemUseCaseImpl) ReleaseItemStock(itemId int64, quantity int64) (bool, error) {

	if quantity < 0 {
		return false, errors.New("supplied quantity should be greater than zero")
	}
	i, err := u.GetItemById(itemId)
	if err != nil {
		return false, err
	}

	if _, err := u.repo.Update(itemId, models.Item{Quantity: i.Quantity + quantity}); err != nil {
		return false, err
	}
	return true, nil
}

func (u ItemUseCaseImpl) CreateItem(i models.Item) (models.Item, error) {

	createdItem, err := u.repo.Create(i)
	if err != nil {
		return i, err
	}
	return createdItem, nil
}
func (u ItemUseCaseImpl) GetItemById(id int64) (models.Item, error) {
	item, err := u.repo.Get(id)

	if err != nil {
		return item, err
	}

	return item, nil
}

func (u ItemUseCaseImpl) DeleteItemById(id int64) error {
	return u.repo.Delete(id)
}

func (u ItemUseCaseImpl) GetItemsByIds(ids []int64) ([]models.Item, error) {
	items, err := u.repo.GetItemsByIds(ids)
	if err != nil {
		return items, err
	}
	return items, nil
}

func (u ItemUseCaseImpl) HandleOrderCreatedEvent(order *pb.Order) error {
	translator := OrderTranslator{}
	o := translator.ToDomain(order)
	var ids []int64
	for _, i := range o.Items {
		log.Printf("orderedItemId: %v \n", i.OrderedItemId)
		ids = append(ids, i.OrderedItemId)
	}

	items, err := u.GetItemsByIds(ids)

	if err != nil {
		log.Printf("err occurred while fetching items by skus, err: %v\n", err)
		return err
	}
	log.Printf("items ---> %v\n", items)
	if len(items) != len(order.Items) {
		return errors.New("invalid item id were provided, make sure items ids are valid")
	}

	orderedQuantitiesMap := make(map[int64]int64)
	for _, i := range order.Items {
		orderedQuantitiesMap[i.OrderedItemId] = int64(i.OrderedQuantity)
	}
	for _, i := range items {
		if v, ok := orderedQuantitiesMap[int64(i.ID)]; v > i.Quantity || !ok {
			return fmt.Errorf("ordered quantity for item with id: %v, and sku: %v, cannot be supplied, avialibale quantity is %v", i.ID, i.Sku, i.Quantity)
		}

	}
	// reserving stocks next
	for k, v := range orderedQuantitiesMap {
		_, err := u.ReserveItemStock(k, v)
		if err != nil {
			return fmt.Errorf("err occured while reserving stock for itemId:%v, %w", k, err)
		}
	}
	return nil

}

func (u ItemUseCaseImpl) ReserveStockForOrderHandler(ctx context.Context) {
	// building context from parent
	subId := "reserveItemStock"
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	itemStockReservedTopic, err := u.pubSubClient.GetTopic(ctx, "itemStockReserved")
	if err != nil {
		log.Fatalf(err.Error())
	}
	itemOutOfStockTopic, err := u.pubSubClient.GetTopic(ctx, "itemOutOfStock")
	if err != nil {
		log.Fatalf(err.Error())
	}
	s := u.pubSubClient.C.Subscription(subId)
	if b, err := s.Exists(ctx); err != nil {
		log.Printf("failed to get subscriber: %v, err: %v\n", subId, err)
	} else if !b {
		log.Printf("subscriber with id: %v is not found\n", subId)
	} else {
		log.Printf("Awaiting for messages for subId: %v\n", subId)
		err := s.Receive(ctx, func(_ context.Context, msg *pubsub.Message) {
			var order pb.Order
			err := proto.Unmarshal(msg.Data, &order)
			if err != nil {
				log.Printf("error ocurred while converting message to order message, err: %v\n", err)
				msg.Nack()
				return
			}
			log.Printf("order ---> %v\n", &order)
			// execute use case to reserve item stock, passing items or sku
			// update order status if succeed
			log.Printf("Message received from subscriber: %v, msgId: %v\n, handling stocks...", subId, msg.ID)
			// checking the type of the error, if out of stock, then ack
			if err := u.HandleOrderCreatedEvent(&order); err != nil {
				log.Printf("failed to handle order created event and reserve stocks, err: %v\n", err)
				data, err := proto.Marshal(&pb.OrderStatus{OrderId: order.OrderId, Status: "Rejected"})
				if err != nil {
					log.Printf("faild to marshal order status message, err: %v\n", err)
				}
				itemOutOfStockTopic.Publish(ctx, &pubsub.Message{
					Data: data,
				})
			} else {
				log.Printf("order approved, all items can be supplied for order: %v \n", order.OrderId)
				data, err := proto.Marshal(&pb.OrderStatus{OrderId: order.OrderId, Status: "Approved"})
				if err != nil {
					log.Printf("faild to marshal order status message, err: %v\n", err)
				}
				itemStockReservedTopic.Publish(ctx,
					&pubsub.Message{
						Data: data,
					})
			}
			msg.Ack()

		})
		if err != nil {
			// this will cancel the go routine
			log.Printf("failed to receive messages on sub: %v, err: %v\n", subId, err)
			return
		}
	}
}

//Translation layer section, this could be moved into separate package called translator acting as an anti-corruption layer

type OrderedItem struct {
	ItemId          int64
	OrderedItemId   int64
	Sku             string
	OrderedQuantity int32
	Price           float64
}
type Order struct {
	Id         int64
	CustomerId int64
	Items      []OrderedItem
	Status     string
	GrandTotal float64
}

type OrderTranslator struct{}

func (t OrderTranslator) ToDomain(order *pb.Order) Order {
	// Translate from pb.Order to models.Order
	var items []OrderedItem
	for _, i := range order.Items {
		items = append(items,
			OrderedItem{
				Sku:             i.Sku,
				OrderedQuantity: i.OrderedQuantity,
				ItemId:          i.ItemId,
				OrderedItemId:   i.OrderedItemId,
				Price:           i.Price,
			})
	}
	return Order{
		Id:         order.OrderId,
		CustomerId: order.CustomerId,
		Items:      items,
		Status:     order.Status,
		GrandTotal: order.GrandTotal,
	}
}

func (t OrderTranslator) FromDomain(order Order) *pb.Order {
	// Translate from models.Order to pb.Order
	var items []*pb.OrderedItem
	for _, i := range order.Items {
		items = append(items, &pb.OrderedItem{
			Sku:             i.Sku,
			OrderedQuantity: i.OrderedQuantity,
			ItemId:          i.ItemId,
			OrderedItemId:   i.OrderedItemId,
			Price:           i.Price,
		})
	}
	return &pb.Order{
		OrderId:    order.Id,
		CustomerId: order.CustomerId,
		Status:     order.Status,
		Items:      items,
		GrandTotal: order.GrandTotal,
	}
}
