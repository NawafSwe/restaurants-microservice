package usecase

import (
	"cloud.google.com/go/pubsub"
	"context"
	"errors"
	"fmt"
	"github.com/nawafswe/restaurants-service/contextWrapper"
	"github.com/nawafswe/restaurants-service/internal/models"
	"github.com/nawafswe/restaurants-service/pkg/messaging"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
	"github.com/nawafswe/restaurants-service/pkg/v1/external"
	pb "github.com/nawafswe/restaurants-service/proto"
	"google.golang.org/protobuf/proto"
	"log"
)

type ItemUseCaseImpl struct {
	repo         interfaces.ItemsRepo
	pubSubClient messaging.MessageService
}

func NewItemUseCase(r interfaces.ItemsRepo, pubSubClient messaging.MessageService) interfaces.ItemsUseCase {
	return &ItemUseCaseImpl{repo: r, pubSubClient: pubSubClient}
}

func (u ItemUseCaseImpl) ReserveItemStock(ctx context.Context, itemId int64, quantity int64) (models.Item, error) {

	if quantity < 0 {
		return models.Item{}, errors.New("supplied quantity should be greater than zero")
	}

	foundItem, err := u.GetItemById(ctx, itemId)
	if err != nil {
		return models.Item{}, err
	}

	if quantity > foundItem.Quantity || foundItem.Quantity-quantity < 0 {
		return models.Item{}, fmt.Errorf("given quantity : %v, cannot be reserved, current stock is: %v", quantity, foundItem.Quantity)
	}

	i, err := u.repo.Update(ctx, itemId, models.Item{Quantity: foundItem.Quantity - quantity})

	if err != nil {
		return models.Item{}, err
	}
	return i, nil
}
func (u ItemUseCaseImpl) ListItems(ctx context.Context) ([]models.Item, error) {
	items, err := u.repo.List(ctx)
	if err != nil {
		return items, err
	}
	return items, nil
}
func (u ItemUseCaseImpl) ReleaseItemStock(ctx context.Context, itemId int64, quantity int64) (bool, error) {

	if quantity < 0 {
		return false, errors.New("supplied quantity should be greater than zero")
	}
	i, err := u.GetItemById(ctx, itemId)
	if err != nil {
		return false, err
	}

	if _, err := u.repo.Update(ctx, itemId, models.Item{Quantity: i.Quantity + quantity}); err != nil {
		return false, err
	}
	return true, nil
}

func (u ItemUseCaseImpl) CreateItem(ctx context.Context, i models.Item) (models.Item, error) {

	createdItem, err := u.repo.Create(ctx, i)
	if err != nil {
		return models.Item{}, err
	}
	return createdItem, nil
}
func (u ItemUseCaseImpl) GetItemById(ctx context.Context, id int64) (models.Item, error) {
	item, err := u.repo.Get(ctx, id)

	if err != nil {
		return models.Item{}, err
	}

	return item, nil
}

func (u ItemUseCaseImpl) DeleteItemById(ctx context.Context, id int64) error {
	return u.repo.Delete(ctx, id)
}

func (u ItemUseCaseImpl) GetItemsByIds(ctx context.Context, ids []int64) ([]models.Item, error) {
	items, err := u.repo.GetItemsByIds(ctx, ids)
	if err != nil {
		return []models.Item{}, err
	}
	return items, nil
}

func (u ItemUseCaseImpl) HandleOrderCreatedEvent(ctx context.Context, order external.Order) (err error) {
	// on exit of function, published the process
	defer func() {
		if err == nil {
			u.PublishOrderApproved(ctx, order)
		} else {
			u.PublishOrderRejected(ctx, order)
		}
	}()
	translator := OrderTranslator{}
	o := translator.FromDomain(order)
	var ids []int64
	for _, i := range o.Items {
		ids = append(ids, i.OrderedItemId)
	}

	items, err := u.GetItemsByIds(ctx, ids)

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
			err = fmt.Errorf("ordered quantity for item with id: %v, and sku: %v, cannot be supplied, avialibale quantity is %v", i.ID, i.Sku, i.Quantity)
			return err
		}

	}
	// reserving stocks next
	for k, v := range orderedQuantitiesMap {
		_, err := u.ReserveItemStock(ctx, k, v)
		if err != nil {
			err = fmt.Errorf("err occured while reserving stock for itemId:%v, %w", k, err)
			return err
		}
	}
	return nil

}
func (u ItemUseCaseImpl) PublishOrderApproved(ctx context.Context, order external.Order) {
	data, err := proto.Marshal(&pb.OrderStatus{OrderId: order.Id, Status: "Approved"})
	if err != nil {
		log.Printf("faild to marshal order status message, err: %v\n", err)
	}

	msgId, ok := ctx.Value("correlation-id").(string)
	if !ok {
		ctx = contextWrapper.CorrelationId(ctx)
		msgId = ctx.Value("correlation-id").(string)
	}
	u.pubSubClient.PublishAsync(ctx, "itemStockReserved", &pubsub.Message{
		Data: data,
		Attributes: map[string]string{
			"correlation-id": msgId,
			"service":        "restaurants",
			"host":           "localhost",
		},
	})
}

func (u ItemUseCaseImpl) PublishOrderRejected(ctx context.Context, order external.Order) {
	data, err := proto.Marshal(&pb.OrderStatus{OrderId: order.Id, Status: "Rejected"})
	if err != nil {
		log.Printf("faild to marshal order status message, err: %v\n", err)
	}
	// definitely need to create unwrap function to extract info from ctx such as correlation id
	msgId, ok := ctx.Value("correlation-id").(string)
	if !ok {
		// maybe logging what went wrong here
		ctx = contextWrapper.CorrelationId(ctx)
		msgId = ctx.Value("correlation-id").(string)
	}
	u.pubSubClient.PublishAsync(ctx, "itemOutOfStock", &pubsub.Message{
		Data: data,
		Attributes: map[string]string{
			"correlation-id": msgId,
			"service":        "restaurants",
			"host":           "localhost",
		},
	})
}
func (u ItemUseCaseImpl) ReserveStockForOrderHandler(ctx context.Context) {
	// building context from parent
	subId := "reserveItemStock"
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	s, err := u.pubSubClient.GetSubscription(ctx, subId)
	if err != nil {
		log.Printf("failed to get subscriber: %v, err: %v\n", subId, err)
		return
	}

	translator := OrderTranslator{}
	log.Printf("Awaiting for messages for subId: %v\n", subId)
	err = s.Receive(ctx, func(_ context.Context, msg *pubsub.Message) {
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
		log.Printf("Message received from subscriber: %v, msgId: %v\n, handling stocks...", subId, msg.Attributes["correlation-id"])
		if msgId, ok := msg.Attributes["correlation-id"]; ok {
			ctx = contextWrapper.WithCorrelationId(ctx, msgId)
		}
		// checking the type of the error, if out of stock, then ack
		if err := u.HandleOrderCreatedEvent(ctx, translator.ToDomain(&order)); err != nil {
			log.Printf("failed to handle order created event and reserve stocks, err: %v\n", err)
		} else {
			log.Printf("order approved, all items can be supplied for order: %v \n", order.OrderId)
		}
		msg.Ack()

	})
	if err != nil {
		// this will cancel the go routine
		log.Printf("failed to receive messages on sub: %v, err: %v\n", subId, err)
		return
	}

}

//Translation layer section, this could be moved into separate package called translator acting as an anti-corruption layer

type OrderTranslator struct{}

func (t OrderTranslator) ToDomain(order *pb.Order) external.Order {
	// Translate from pb.Order to models.Order
	var items []external.OrderedItem
	for _, i := range order.Items {
		items = append(items,
			external.OrderedItem{
				Sku:             i.Sku,
				OrderedQuantity: i.OrderedQuantity,
				ItemId:          i.ItemId,
				OrderedItemId:   i.OrderedItemId,
				Price:           i.Price,
			})
	}
	return external.Order{
		Id:         order.OrderId,
		CustomerId: order.CustomerId,
		Items:      items,
		Status:     order.Status,
		GrandTotal: order.GrandTotal,
	}
}

func (t OrderTranslator) FromDomain(order external.Order) *pb.Order {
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
