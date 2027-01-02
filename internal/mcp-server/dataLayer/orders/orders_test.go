package orders

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"mcp-server-one/internal/mcp-server/dataLayer/customers"
	"mcp-server-one/internal/mcp-server/dataLayer/products"
)

func TestTotal(t *testing.T) {
	o := Order{Items: []Item{{products.ShampooID, 2}, {products.FootballID, 3}}}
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
	unpaid, undispatched := 0, 0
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
		if o.DispatchDate == nil {
			undispatched++
		} else if sent, err := time.Parse(time.DateOnly, *o.DispatchDate); err != nil || sent.Before(ordered) {
			t.Errorf("order %s: ordered %s, dispatched %s, %v", o.ID, o.OrderDate, *o.DispatchDate, err)
		}
		if total, err := o.Total(); err != nil || total <= 0 {
			t.Errorf("order %s: total %d, %v", o.ID, total, err)
		}
	}
	if unpaid == 0 || unpaid == len(all) {
		t.Errorf("%d of %d orders are unpaid, want a mix", unpaid, len(all))
	}
	if undispatched == 0 || undispatched == len(all) {
		t.Errorf("%d of %d orders are not dispatched, want a mix", undispatched, len(all))
	}
}

const acorn = "33ceac7d-e100-45a1-a948-096b2d09ad82"

func keepOrders(t *testing.T) {
	original := slices.Clone(all)
	t.Cleanup(func() { all = original })
}

func TestCreate(t *testing.T) {
	keepOrders(t)
	before := len(ForCustomer(acorn))
	order, err := Create(acorn, []Item{{products.CookiesID, 1}, {products.ShampooID, 1}, {products.CookiesID, 2}})
	if err != nil {
		t.Fatal(err)
	}
	if want := []Item{{products.CookiesID, 3}, {products.ShampooID, 1}}; !slices.Equal(order.Items, want) {
		t.Errorf("got items %v, want %v", order.Items, want)
	}
	if order.PaymentDate != nil || order.DispatchDate != nil || order.OrderDate != time.Now().Format(time.DateOnly) {
		t.Errorf("got dates %s, %v, %v", order.OrderDate, order.DispatchDate, order.PaymentDate)
	}
	second, err := Create(acorn, []Item{{products.CookiesID, 1}})
	if err != nil {
		t.Fatal(err)
	}
	got := ForCustomer(acorn)
	if len(got) != before+2 || got[0].ID != second.ID || got[1].ID != order.ID {
		t.Errorf("new orders are not first: %v", got)
	}
}

func TestCancel(t *testing.T) {
	keepOrders(t)
	before, _ := products.FindByID(products.LipstickID)
	order, err := Create(acorn, []Item{{products.LipstickID, 2}})
	if err != nil {
		t.Fatal(err)
	}
	if err := Cancel(order.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := FindByID(order.ID)
	if got.CancelledDate == nil || *got.CancelledDate != time.Now().Format(time.DateOnly) {
		t.Errorf("got cancelled date %v", got.CancelledDate)
	}
	if after, _ := products.FindByID(products.LipstickID); after.Stock != before.Stock {
		t.Errorf("stock is %d, want %d", after.Stock, before.Stock)
	}
	if err := Cancel(order.ID); !errors.Is(err, ErrCannotCancel) {
		t.Errorf("cancelled twice: %v", err)
	}
	if err := Cancel("01eaa039-aa21-46ff-a199-d305698758aa"); !errors.Is(err, ErrCannotCancel) {
		t.Errorf("cancelled a dispatched order: %v", err)
	}
	if Cancel("nope") == nil {
		t.Error("cancelled an unknown order")
	}
}

func TestCreateInvalid(t *testing.T) {
	keepOrders(t)
	before := len(all)
	tests := map[string]struct {
		items []Item
		want  error
	}{
		"none":            {nil, ErrInvalidItems},
		"zero":            {[]Item{{products.SoapID, 0}}, ErrInvalidItems},
		"negative":        {[]Item{{products.SoapID, -5}}, ErrInvalidItems},
		"too many":        {[]Item{{products.SoapID, 101}}, ErrInvalidItems},
		"too many merged": {[]Item{{products.SoapID, 60}, {products.SoapID, 60}}, ErrInvalidItems},
		"unknown product": {[]Item{{"nope", 1}}, products.ErrNotFound},
		"out of stock":    {[]Item{{products.CandleID, 1}}, products.ErrNotEnoughStock},
	}
	for name, tt := range tests {
		if _, err := Create(acorn, tt.items); !errors.Is(err, tt.want) {
			t.Errorf("%s: got %v, want %v", name, err, tt.want)
		}
	}
	if len(all) != before {
		t.Error("a failed call added an order")
	}
}

func TestCreateAtTheSameTimeDoesNotOversell(t *testing.T) {
	keepOrders(t)
	p, _ := products.FindByID(products.FootballID)
	var wg sync.WaitGroup
	results := make(chan error, 50)
	for range 50 {
		wg.Go(func() {
			_, err := Create(acorn, []Item{{products.FootballID, 1}})
			ForCustomer(acorn)
			results <- err
		})
	}
	wg.Wait()
	close(results)
	made := 0
	for err := range results {
		if err == nil {
			made++
		}
	}
	if after, _ := products.FindByID(products.FootballID); made != p.Stock || after.Stock != 0 {
		t.Errorf("made %d orders from stock of %d, leaving %d", made, p.Stock, after.Stock)
	}
}
