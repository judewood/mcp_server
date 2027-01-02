package products

import (
	"errors"
	"slices"
	"sync"
)

const (
	ShampooID    = "315c2d1f-a5ae-414f-81a4-d3af15e2edec"
	SoapID       = "118d4f99-12f6-42e4-8341-bb6db3508ec7"
	LipstickID   = "03827874-984b-4175-9b9d-aa5ee18c08f1"
	ToothbrushID = "f2a95f1f-fe76-49ab-b6f2-b974236ed6e2"
	CandleID     = "66f261f3-2004-4521-afc9-2d660c72c2a5"
	CoffeeID     = "eaafb557-071f-47d9-bb69-35fc4cf0dd06"
	TeaID        = "a138a8a3-8200-43a2-b160-4d91aeebf14a"
	ChocolateID  = "8898c922-63ac-4db5-84b5-08a7c5b3f067"
	CookiesID    = "43b5d6a4-5f3a-4d6b-8905-7ab965b8d138"
	DogTreatsID  = "9b3ddfc5-90d8-4a11-ad9b-d6651c288d7a"
	SocksID      = "d30c041e-f084-499e-af6f-3c71fc70b6e2"
	FootballID   = "0be49371-084f-40d1-9ca3-8be95da78304"
)

type Product struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"` // pence
	Stock int    `json:"stock"` // 0 to 100
	Image string `json:"image"` // an emoji
	// ReturnUnopenedOnly is for food and products used in contact with the body.
	ReturnUnopenedOnly bool `json:"-"`
}

// ErrNotFound and ErrNotEnoughStock are the reasons TakeStock can fail.
var (
	ErrNotFound       = errors.New("product not found")
	ErrNotEnoughStock = errors.New("not enough stock")
)

// mu guards catalog, as tool calls run at the same time.
var mu sync.RWMutex

// catalog is placeholder data until products are moved to a database. Changes to
// it are lost when the server stops.
var catalog = []Product{
	{ID: ShampooID, Name: "Shampoo", Price: 850, Stock: 64, Image: "🧴", ReturnUnopenedOnly: true},
	{ID: SoapID, Name: "Soap Bar", Price: 399, Stock: 100, Image: "🧼", ReturnUnopenedOnly: true},
	{ID: LipstickID, Name: "Lipstick", Price: 1499, Stock: 23, Image: "💄", ReturnUnopenedOnly: true},
	{ID: ToothbrushID, Name: "Toothbrush", Price: 475, Stock: 81, Image: "🪥", ReturnUnopenedOnly: true},
	{ID: CandleID, Name: "Scented Candle", Price: 1800, Stock: 0, Image: "🕯️"},
	{ID: CoffeeID, Name: "Coffee Beans", Price: 1250, Stock: 47, Image: "☕", ReturnUnopenedOnly: true},
	{ID: TeaID, Name: "Tea Selection", Price: 925, Stock: 92, Image: "🍵", ReturnUnopenedOnly: true},
	{ID: ChocolateID, Name: "Chocolate Box", Price: 1399, Stock: 8, Image: "🍫", ReturnUnopenedOnly: true},
	{ID: CookiesID, Name: "Cookies", Price: 599, Stock: 35, Image: "🍪", ReturnUnopenedOnly: true},
	{ID: DogTreatsID, Name: "Dog Treats", Price: 725, Stock: 58, Image: "🦴", ReturnUnopenedOnly: true},
	{ID: SocksID, Name: "Sports Socks", Price: 1000, Stock: 3, Image: "🧦", ReturnUnopenedOnly: true},
	{ID: FootballID, Name: "Football", Price: 3500, Stock: 16, Image: "⚽"},
}

// All returns every product.
func All() []Product {
	mu.RLock()
	defer mu.RUnlock()
	return slices.Clone(catalog)
}

// FindByID looks up a product by GUID.
func FindByID(id string) (Product, bool) {
	mu.RLock()
	defer mu.RUnlock()
	i := index(id)
	if i < 0 {
		return Product{}, false
	}
	return catalog[i], true
}

// TakeStock reduces stock by the quantity given for each product ID. If any
// product is unknown or short, it changes nothing.
func TakeStock(quantities map[string]int) error {
	mu.Lock()
	defer mu.Unlock()
	for id, quantity := range quantities {
		i := index(id)
		if i < 0 {
			return ErrNotFound
		}
		if quantity > catalog[i].Stock {
			return ErrNotEnoughStock
		}
	}
	for id, quantity := range quantities {
		catalog[index(id)].Stock -= quantity
	}
	return nil
}

// maxStock is the most of one product that is held.
const maxStock = 100

// ReturnStock adds the quantity given for each product ID to stock, up to maxStock.
func ReturnStock(quantities map[string]int) {
	mu.Lock()
	defer mu.Unlock()
	for id, quantity := range quantities {
		if i := index(id); i >= 0 {
			catalog[i].Stock = min(catalog[i].Stock+quantity, maxStock)
		}
	}
}

func index(id string) int {
	return slices.IndexFunc(catalog, func(p Product) bool { return p.ID == id })
}
