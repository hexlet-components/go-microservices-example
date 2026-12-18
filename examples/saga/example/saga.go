package saga

type Payment int

const (
	Unknown Payment = iota
	Paid
	Declined
)

type Inventory struct {
	Stock int
	Held  map[string]bool
}

func (i *Inventory) Reserve(id string) bool {
	if i.Held[id] {
		return true
	}
	if i.Stock == 0 {
		return false
	}
	i.Held[id] = true
	i.Stock--
	return true
}
func (i *Inventory) Release(id string) {
	if i.Held[id] {
		delete(i.Held, id)
		i.Stock++
	}
}

// In orchestration one coordinator decides when to compensate.
func Checkout(id string, i *Inventory, charge func(string) Payment) string {
	if !i.Reserve(id) {
		return "out of stock"
	}
	switch charge(id) {
	case Paid:
		return "paid"
	case Declined:
		i.Release(id)
		return "cancelled"
	default:
		return "awaiting confirmation"
	}
}

type Event struct{ OrderID, Name string }

// In choreography inventory reacts to a definitive refusal. Orders react
// to the release, so an unknown payment outcome cannot cancel the order.
func (i *Inventory) OnPayment(e Event) Event {
	if e.Name == "PaymentDeclined" {
		i.Release(e.OrderID)
		return Event{e.OrderID, "StockReleased"}
	}
	return Event{}
}
func OnInventory(e Event) Event {
	if e.Name == "StockReleased" {
		return Event{e.OrderID, "OrderCancelled"}
	}
	return Event{}
}
