package orders

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"mcp-server-one/internal/mcp-server/dataLayer/products"

	"github.com/google/uuid"
)

type Item struct {
	ProductID string
	Quantity  int
}

// Order dates are in the form YYYY-MM-DD.
type Order struct {
	ID            string
	CustomerID    string
	OrderDate     string
	DispatchDate  *string // nil if the order hasn't been dispatched yet
	PaymentDate   *string // nil if the customer hasn't paid yet
	CancelledDate *string // nil unless the order has been cancelled
	Items         []Item
}

// Total works out the cost of the order, in pence, from the products'
// current prices.
func (o Order) Total() (int, error) {
	total := 0
	for _, item := range o.Items {
		p, ok := products.FindByID(item.ProductID)
		if !ok {
			return 0, fmt.Errorf("order %s: unknown product %s", o.ID, item.ProductID)
		}
		total += p.Price * item.Quantity
	}
	return total, nil
}

// mu guards all, as tool calls run at the same time.
var mu sync.RWMutex

// all is placeholder data until orders are moved to a database. New orders are
// added to it, and are lost when the server stops.
var all = []Order{
	// Acorn Skincare
	{ID: "2abdb0dc-d2b6-466f-b5fe-4ae479684fa9", CustomerID: "33ceac7d-e100-45a1-a948-096b2d09ad82", OrderDate: "2026-11-29", DispatchDate: nil, PaymentDate: new("2026-12-17"), Items: []Item{{products.TeaID, 20}}},
	{ID: "01eaa039-aa21-46ff-a199-d305698758aa", CustomerID: "33ceac7d-e100-45a1-a948-096b2d09ad82", OrderDate: "2026-07-15", DispatchDate: new("2026-07-20"), PaymentDate: new("2026-08-13"), Items: []Item{{products.SoapID, 10}}},
	// Bramble Foods
	{ID: "4d4f3b42-cd8f-436a-99b8-23d044570024", CustomerID: "88a23c96-567e-4a03-962c-b9e85f21dbf3", OrderDate: "2026-10-10", DispatchDate: new("2026-10-13"), PaymentDate: nil, Items: []Item{{products.DogTreatsID, 10}, {products.ShampooID, 2}}},
	{ID: "1d190f6b-e177-4124-871c-27c9701c5dac", CustomerID: "88a23c96-567e-4a03-962c-b9e85f21dbf3", OrderDate: "2026-08-30", DispatchDate: new("2026-09-02"), PaymentDate: new("2026-09-28"), Items: []Item{{products.SoapID, 5}}},
	// Cobalt Coffee
	{ID: "cd16c3fb-66df-442f-b9d0-49e8b261be0a", CustomerID: "14b7afb5-2803-4342-bb7c-27ca6059c467", OrderDate: "2026-11-26", DispatchDate: nil, PaymentDate: new("2026-12-13"), Items: []Item{{products.ToothbrushID, 1}}},
	{ID: "8be7995b-ab79-4a6a-8d45-1a5360d88535", CustomerID: "14b7afb5-2803-4342-bb7c-27ca6059c467", OrderDate: "2026-06-01", DispatchDate: new("2026-06-06"), PaymentDate: new("2026-06-16"), Items: []Item{{products.TeaID, 1}, {products.ShampooID, 2}, {products.DogTreatsID, 20}}},
	// Driftwood Candles
	{ID: "1d163629-8cb7-4801-8767-02bbc4e6a0f0", CustomerID: "d680e659-ee1a-4bc7-a3df-cc9e8831e49d", OrderDate: "2026-10-20", DispatchDate: new("2026-10-21"), PaymentDate: new("2026-11-04"), Items: []Item{{products.ShampooID, 5}, {products.DogTreatsID, 1}, {products.SocksID, 2}}},
	{ID: "e1a8d12b-ebdc-431f-80a8-27b062bd110e", CustomerID: "d680e659-ee1a-4bc7-a3df-cc9e8831e49d", OrderDate: "2026-05-13", DispatchDate: new("2026-05-17"), PaymentDate: new("2026-05-17"), Items: []Item{{products.CookiesID, 2}}},
	{ID: "08b65066-7e2b-4ffa-9aa4-c760f67921f4", CustomerID: "d680e659-ee1a-4bc7-a3df-cc9e8831e49d", OrderDate: "2026-04-14", DispatchDate: new("2026-04-16"), PaymentDate: new("2026-05-11"), Items: []Item{{products.TeaID, 10}, {products.LipstickID, 1}}},
	// Ember Fragrances
	{ID: "9347de34-33e8-4a06-bfd8-965dcabd8ad3", CustomerID: "2e092d40-7c0e-485a-9961-e9b6ff1b0048", OrderDate: "2026-11-10", DispatchDate: new("2026-11-11"), PaymentDate: nil, Items: []Item{{products.CookiesID, 2}, {products.SocksID, 1}}},
	{ID: "80aed250-bfc1-4a4b-b436-0387a5799e12", CustomerID: "2e092d40-7c0e-485a-9961-e9b6ff1b0048", OrderDate: "2026-05-24", DispatchDate: new("2026-05-26"), PaymentDate: new("2026-05-26"), Items: []Item{{products.DogTreatsID, 3}, {products.SocksID, 1}, {products.ToothbrushID, 10}}},
	{ID: "c71183ea-b900-4596-967c-5df3e8e6c2a5", CustomerID: "2e092d40-7c0e-485a-9961-e9b6ff1b0048", OrderDate: "2026-02-17", DispatchDate: new("2026-02-18"), PaymentDate: new("2026-02-18"), Items: []Item{{products.SoapID, 10}, {products.DogTreatsID, 2}, {products.ShampooID, 5}}},
	// Fernhill Teas
	{ID: "038f29a0-0a45-494b-a728-212507b45920", CustomerID: "b86992c3-cfa6-4045-a5c8-acea2c4eb413", OrderDate: "2026-12-26", DispatchDate: nil, PaymentDate: nil, Items: []Item{{products.TeaID, 10}, {products.CoffeeID, 5}, {products.ChocolateID, 3}}},
	{ID: "6741a287-bd8a-4ed2-87d4-3c85554ea9eb", CustomerID: "b86992c3-cfa6-4045-a5c8-acea2c4eb413", OrderDate: "2026-05-13", DispatchDate: new("2026-05-16"), PaymentDate: new("2026-05-21"), Items: []Item{{products.ToothbrushID, 20}, {products.LipstickID, 2}}},
	{ID: "15935df4-e25c-4efc-a075-da590f079687", CustomerID: "b86992c3-cfa6-4045-a5c8-acea2c4eb413", OrderDate: "2026-01-31", DispatchDate: new("2026-02-04"), PaymentDate: new("2026-03-01"), Items: []Item{{products.DogTreatsID, 3}}},
	// Glimmer Cosmetics
	{ID: "0188e9a7-6e32-4907-86ec-8241970854de", CustomerID: "dfcffa2f-5877-4b71-a074-86686649baa3", OrderDate: "2026-09-29", DispatchDate: new("2026-10-01"), PaymentDate: new("2026-10-24"), Items: []Item{{products.CoffeeID, 3}, {products.ChocolateID, 10}}},
	{ID: "0515e56c-a7b1-4220-bb97-b67352e66e27", CustomerID: "dfcffa2f-5877-4b71-a074-86686649baa3", OrderDate: "2026-07-12", DispatchDate: new("2026-07-16"), PaymentDate: new("2026-08-04"), Items: []Item{{products.SoapID, 10}}},
	{ID: "65dcab8a-e0b5-4fcd-af9d-5ef0e3a1faa4", CustomerID: "dfcffa2f-5877-4b71-a074-86686649baa3", OrderDate: "2026-03-08", DispatchDate: new("2026-03-13"), PaymentDate: new("2026-04-07"), Items: []Item{{products.LipstickID, 2}, {products.CoffeeID, 5}}},
	// Harbour Petcare
	{ID: "0b61fc42-d46d-47f6-82c5-6863c91ba24f", CustomerID: "e2ad07a9-d969-4f16-87f2-15b981e2f206", OrderDate: "2026-09-08", DispatchDate: new("2026-09-09"), PaymentDate: nil, Items: []Item{{products.SocksID, 1}}},
	{ID: "ff1296f3-5ee2-49b8-8f92-91b2d29f3761", CustomerID: "e2ad07a9-d969-4f16-87f2-15b981e2f206", OrderDate: "2026-08-14", DispatchDate: new("2026-08-19"), PaymentDate: new("2026-08-29"), Items: []Item{{products.DogTreatsID, 20}, {products.CoffeeID, 3}, {products.SocksID, 10}}},
	// Ivory Dental
	{ID: "1675954b-ca5a-4095-ba4d-8884b6b7531e", CustomerID: "73f3d5bc-80aa-4171-ba15-e756000d1a2e", OrderDate: "2026-10-04", DispatchDate: new("2026-10-06"), PaymentDate: new("2026-10-17"), Items: []Item{{products.ChocolateID, 3}, {products.SoapID, 5}, {products.SocksID, 20}}},
	{ID: "97b482d5-a15d-4c5f-95f9-5228d4c7eabd", CustomerID: "73f3d5bc-80aa-4171-ba15-e756000d1a2e", OrderDate: "2026-05-14", DispatchDate: new("2026-05-15"), PaymentDate: new("2026-05-23"), Items: []Item{{products.SoapID, 20}, {products.ShampooID, 10}, {products.CandleID, 20}}},
	// Juniper Drinks
	{ID: "d9fa89bc-c479-47bf-bc1a-f545bc60149b", CustomerID: "1e331c87-099e-4896-9444-2271bed8dc07", OrderDate: "2026-09-14", DispatchDate: new("2026-09-16"), PaymentDate: new("2026-09-26"), Items: []Item{{products.FootballID, 20}, {products.TeaID, 3}}},
	{ID: "4f82d77d-c494-40b3-8e5d-2257d131b979", CustomerID: "1e331c87-099e-4896-9444-2271bed8dc07", OrderDate: "2026-06-24", DispatchDate: new("2026-06-28"), PaymentDate: new("2026-07-12"), Items: []Item{{products.ChocolateID, 3}}},
	// Kestrel Sports
	{ID: "087872ec-2a18-4f27-aace-b689c0b3c4fb", CustomerID: "ab56bde9-653d-4ea8-9f92-016becf75980", OrderDate: "2026-11-30", DispatchDate: new("2026-12-03"), PaymentDate: new("2026-12-28"), Items: []Item{{products.SoapID, 2}, {products.ChocolateID, 3}, {products.ShampooID, 2}}},
	{ID: "00e6ef2e-9e9e-407e-ac8d-dd052249cc6b", CustomerID: "ab56bde9-653d-4ea8-9f92-016becf75980", OrderDate: "2026-05-06", DispatchDate: new("2026-05-08"), PaymentDate: nil, Items: []Item{{products.ToothbrushID, 5}, {products.TeaID, 1}, {products.SocksID, 2}}},
	// Lavender Lane
	{ID: "f0616680-2c81-4e29-b8fb-7371482ae9fd", CustomerID: "6cb71d83-3096-4fcb-9d91-1aea506a6523", OrderDate: "2026-11-24", DispatchDate: new("2026-11-28"), PaymentDate: new("2026-12-13"), Items: []Item{{products.CookiesID, 2}, {products.CandleID, 5}}},
	{ID: "9db84878-8a45-4dde-ae56-099240659bba", CustomerID: "6cb71d83-3096-4fcb-9d91-1aea506a6523", OrderDate: "2026-08-11", DispatchDate: new("2026-08-13"), PaymentDate: new("2026-09-02"), Items: []Item{{products.CandleID, 20}, {products.TeaID, 5}, {products.CoffeeID, 2}}},
	// Maple Snacks
	{ID: "78ece803-a978-4555-9900-e5dd8369d466", CustomerID: "97ff8a42-6f25-4cc5-af5f-d5d8ea45052b", OrderDate: "2026-10-21", DispatchDate: new("2026-10-22"), PaymentDate: new("2026-11-18"), Items: []Item{{products.LipstickID, 2}}},
	{ID: "149fd626-82f4-4504-b795-d4f22e0048b6", CustomerID: "97ff8a42-6f25-4cc5-af5f-d5d8ea45052b", OrderDate: "2026-08-18", DispatchDate: new("2026-08-20"), PaymentDate: new("2026-09-09"), Items: []Item{{products.SocksID, 2}}},
	// Nimbus Haircare
	{ID: "738a1773-680a-4e8e-b47c-615e12d36559", CustomerID: "180a03eb-4685-4993-a71b-a80c33174311", OrderDate: "2026-10-09", DispatchDate: new("2026-10-14"), PaymentDate: new("2026-11-04"), Items: []Item{{products.DogTreatsID, 3}, {products.LipstickID, 3}}},
	{ID: "69657d4b-4fb5-4783-91cd-4814e327d1e5", CustomerID: "180a03eb-4685-4993-a71b-a80c33174311", OrderDate: "2026-07-28", DispatchDate: new("2026-08-02"), PaymentDate: nil, Items: []Item{{products.LipstickID, 5}}},
	// Orchard Baby
	{ID: "c7630bc5-18d4-41e6-9284-b3f99ceeacb8", CustomerID: "5094e6ee-fff7-462d-9894-389cb467b793", OrderDate: "2026-10-29", DispatchDate: new("2026-11-02"), PaymentDate: new("2026-11-25"), Items: []Item{{products.DogTreatsID, 3}, {products.FootballID, 2}}},
	{ID: "1e2ab709-f428-45a3-83de-ea8c1714b233", CustomerID: "5094e6ee-fff7-462d-9894-389cb467b793", OrderDate: "2026-07-01", DispatchDate: new("2026-07-03"), PaymentDate: new("2026-07-03"), Items: []Item{{products.CookiesID, 5}, {products.DogTreatsID, 20}, {products.ShampooID, 10}}},
	{ID: "393c1de8-9864-4655-84f6-d0070f1a1882", CustomerID: "5094e6ee-fff7-462d-9894-389cb467b793", OrderDate: "2026-04-25", DispatchDate: new("2026-04-27"), PaymentDate: new("2026-05-08"), Items: []Item{{products.TeaID, 5}, {products.FootballID, 1}}},
	// Pebble Homeware
	{ID: "ecdc706a-24ee-4188-8471-665fcce810c5", CustomerID: "9a3af607-ecc4-45c3-a185-d09286f10393", OrderDate: "2026-12-27", DispatchDate: nil, PaymentDate: nil, Items: []Item{{products.TeaID, 1}, {products.ShampooID, 2}, {products.ToothbrushID, 5}}},
	{ID: "05a21705-dc79-4cd3-b261-49fa5a4bc092", CustomerID: "9a3af607-ecc4-45c3-a185-d09286f10393", OrderDate: "2026-07-08", DispatchDate: new("2026-07-09"), PaymentDate: new("2026-08-01"), Items: []Item{{products.SoapID, 3}}},
	// Quartz Wellness
	{ID: "d26b5a82-787e-4aa7-a49c-efdca097ccfc", CustomerID: "e642a65e-7820-457b-a602-fdd77fd62715", OrderDate: "2026-12-14", DispatchDate: nil, PaymentDate: new("2026-12-15"), Items: []Item{{products.SoapID, 1}}},
	{ID: "c6f12f57-6d77-4328-9511-15c81e72587d", CustomerID: "e642a65e-7820-457b-a602-fdd77fd62715", OrderDate: "2026-05-26", DispatchDate: new("2026-05-27"), PaymentDate: new("2026-05-27"), Items: []Item{{products.LipstickID, 3}, {products.CookiesID, 10}, {products.SoapID, 1}}},
	{ID: "18e56878-fd89-4b50-bc66-2f84f14dba52", CustomerID: "e642a65e-7820-457b-a602-fdd77fd62715", OrderDate: "2026-02-17", DispatchDate: new("2026-02-19"), PaymentDate: new("2026-02-27"), Items: []Item{{products.ToothbrushID, 10}}},
	// Rosewood Spirits
	{ID: "d8f64ae9-3d08-473a-8ed3-163c9f5f3f84", CustomerID: "9c71f0b9-d00c-499f-8ae4-b2dc7cd82864", OrderDate: "2026-09-02", DispatchDate: new("2026-09-04"), PaymentDate: new("2026-09-10"), Items: []Item{{products.SocksID, 3}}},
	{ID: "a33de9ff-7bd8-4e78-b2dd-8d38393d6f13", CustomerID: "9c71f0b9-d00c-499f-8ae4-b2dc7cd82864", OrderDate: "2026-08-27", DispatchDate: new("2026-08-29"), PaymentDate: nil, Items: []Item{{products.DogTreatsID, 5}, {products.CoffeeID, 1}}},
	// Saffron Kitchen
	{ID: "1a8095f5-1325-4674-aaa4-4fd007734912", CustomerID: "3614d4ac-b87d-4ad5-8ecc-f5c7e9fa1559", OrderDate: "2026-12-16", DispatchDate: nil, PaymentDate: nil, Items: []Item{{products.ChocolateID, 5}, {products.FootballID, 3}}},
	{ID: "836f1dfc-6e12-4dfc-bb14-769e3d20626a", CustomerID: "3614d4ac-b87d-4ad5-8ecc-f5c7e9fa1559", OrderDate: "2026-06-24", DispatchDate: new("2026-06-26"), PaymentDate: new("2026-06-25"), Items: []Item{{products.LipstickID, 1}}},
	// Thistle Laundry
	{ID: "b45f18ea-a793-4f66-b57e-c4e7fcbb4568", CustomerID: "ddc17417-e7a7-4944-b321-dae9b067cb3d", OrderDate: "2026-11-07", DispatchDate: new("2026-11-10"), PaymentDate: new("2026-11-16"), Items: []Item{{products.FootballID, 5}, {products.CandleID, 20}}},
	{ID: "2a6945a3-830c-46ca-99b1-9f0edaa38be8", CustomerID: "ddc17417-e7a7-4944-b321-dae9b067cb3d", OrderDate: "2026-08-12", DispatchDate: new("2026-08-15"), PaymentDate: nil, Items: []Item{{products.CookiesID, 1}}},
	{ID: "6c7c56c7-49f7-426b-83a5-0e5679c24101", CustomerID: "ddc17417-e7a7-4944-b321-dae9b067cb3d", OrderDate: "2026-01-12", DispatchDate: new("2026-01-14"), PaymentDate: new("2026-01-22"), Items: []Item{{products.CookiesID, 3}}},
}

// ForCustomer returns a customer's orders, newest first.
func ForCustomer(customerID string) []Order {
	mu.RLock()
	defer mu.RUnlock()
	var found []Order
	for _, o := range slices.Backward(all) { // of orders on one day, the last added is newest
		if o.CustomerID == customerID {
			found = append(found, o)
		}
	}
	slices.SortStableFunc(found, func(a, b Order) int { return cmp.Compare(b.OrderDate, a.OrderDate) })
	return found
}

// FindByID looks up an order by GUID.
func FindByID(id string) (Order, bool) {
	mu.RLock()
	defer mu.RUnlock()
	i := index(id)
	if i < 0 {
		return Order{}, false
	}
	return all[i], true
}

func index(id string) int {
	return slices.IndexFunc(all, func(o Order) bool { return o.ID == id })
}

// ErrCannotCancel means that an order has been dispatched or is already cancelled.
var ErrCannotCancel = errors.New("order can't be cancelled")

// Cancel marks an order as cancelled today and returns its items to stock.
func Cancel(id string) error {
	mu.Lock()
	defer mu.Unlock()
	i := index(id)
	if i < 0 {
		return fmt.Errorf("unknown order %s", id)
	}
	if all[i].DispatchDate != nil || all[i].CancelledDate != nil {
		return ErrCannotCancel
	}
	all[i].CancelledDate = new(time.Now().Format(time.DateOnly))
	quantities := map[string]int{}
	for _, item := range all[i].Items {
		quantities[item.ProductID] += item.Quantity
	}
	products.ReturnStock(quantities)
	return nil
}

// MaxQuantity is the most of one product that an order can include.
const MaxQuantity = 100

// ErrInvalidItems means that an order has no items or a quantity out of range.
var ErrInvalidItems = errors.New("an order needs at least one product, with a quantity from 1 to 100 each")

// Create takes the items from stock and adds an order dated today, not yet paid or dispatched. It can
// also fail with the errors of products.TakeStock.
func Create(customerID string, items []Item) (Order, error) {
	quantities := map[string]int{}
	merged := []Item{}
	for _, item := range items {
		if item.Quantity < 1 || item.Quantity > MaxQuantity {
			return Order{}, ErrInvalidItems
		}
		if quantities[item.ProductID] == 0 {
			merged = append(merged, Item{ProductID: item.ProductID})
		}
		quantities[item.ProductID] += item.Quantity
		if quantities[item.ProductID] > MaxQuantity {
			return Order{}, ErrInvalidItems
		}
	}
	if len(merged) == 0 {
		return Order{}, ErrInvalidItems
	}
	for i := range merged {
		merged[i].Quantity = quantities[merged[i].ProductID]
	}
	if err := products.TakeStock(quantities); err != nil {
		return Order{}, err
	}

	order := Order{
		ID:         uuid.NewString(),
		CustomerID: customerID,
		OrderDate:  time.Now().Format(time.DateOnly),
		Items:      merged,
	}
	mu.Lock()
	defer mu.Unlock()
	all = append(all, order)
	return order, nil
}
