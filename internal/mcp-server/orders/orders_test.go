package orders

import (
	"testing"
	"time"

	"mcp-server-one/internal/mcp-server/customers"
	"mcp-server-one/internal/mcp-server/products"
)

func TestTotal(t *testing.T) {
	o := Order{Items: []Item{{products.ShampooID, 2}, {products.GiftBoxID, 3}}}
	if got, err := o.Total(); err != nil || got != 2*850+3*3500 {
		t.Errorf("got %d, %v, want 12200", got, err)
	}
	if _, err := (Order{Items: []Item{{"nope", 1}}}).Total(); err == nil {
		t.Error("an unknown product should be an error")
	}
}

func TestSampleData(t *testing.T) {
	seen := map[string]bool{}
	matched := 0
	for _, c := range customers.All() {
		found := ForCustomer(c.ID)
		if len(found) == 0 {
			t.Errorf("%s has no orders", c.Name)
		}
		matched += len(found)
	}
	if matched != len(all) {
		t.Errorf("%d orders belong to no customer", len(all)-matched)
	}
	unpaid := 0
	for _, o := range all {
		if seen[o.ID] {
			t.Errorf("order ID %s is used twice", o.ID)
		}
		seen[o.ID] = true
		ordered, err := time.Parse(time.DateOnly, o.OrderDate)
		if err != nil {
			t.Errorf("order %s: %v", o.ID, err)
		}
		if o.PaymentDate == nil {
			unpaid++
		} else if paid, err := time.Parse(time.DateOnly, *o.PaymentDate); err != nil || paid.Before(ordered) {
			t.Errorf("order %s: ordered %s, paid %s, %v", o.ID, o.OrderDate, *o.PaymentDate, err)
		}
		if total, err := o.Total(); err != nil || total <= 0 {
			t.Errorf("order %s: total %d, %v", o.ID, total, err)
		}
	}
	if unpaid == 0 || unpaid == len(all) {
		t.Errorf("%d of %d orders are unpaid, want a mix", unpaid, len(all))
	}
}
