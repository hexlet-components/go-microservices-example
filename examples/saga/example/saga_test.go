package saga

import "testing"

func TestCoordinator(t *testing.T) {
	for _, tc := range []struct {
		p     Payment
		state string
		stock int
	}{{Unknown, "awaiting confirmation", 0}, {Paid, "paid", 0}, {Declined, "cancelled", 1}} {
		i := Inventory{1, map[string]bool{}}
		result := Checkout("42", &i, func(string) Payment { return tc.p })
		if result != tc.state || i.Stock != tc.stock {
			t.Fatal(result, i)
		}
	}
}
func TestCompensateOnlyOnce(t *testing.T) {
	i := Inventory{1, map[string]bool{}}
	i.Reserve("42")
	if e := OnInventory(i.OnPayment(Event{"42", "PaymentTimeout"})); e.Name != "" || i.Stock != 0 {
		t.Fatal(e)
	}
	for range 2 {
		e := OnInventory(i.OnPayment(Event{"42", "PaymentDeclined"}))
		if e != (Event{"42", "OrderCancelled"}) || i.Stock != 1 {
			t.Fatal(e, i)
		}
	}
}
