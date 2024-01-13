package external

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
