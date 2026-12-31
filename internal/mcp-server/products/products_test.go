package products

import (
	"errors"
	"slices"
	"testing"
)

func TestSampleData(t *testing.T) {
	for _, p := range catalog {
		if p.Stock < 0 || p.Stock > 100 {
			t.Errorf("%s: stock %d is not between 0 and 100", p.Name, p.Stock)
		}
		if p.Price <= 0 {
			t.Errorf("%s: price %d is not positive", p.Name, p.Price)
		}
	}
}

func TestTakeStock(t *testing.T) {
	original := slices.Clone(catalog)
	defer func() { catalog = original }()
	stock := func(id string) int { p, _ := FindByID(id); return p.Stock }
	soap, tea := stock(SoapID), stock(TeaID)

	if err := TakeStock(map[string]int{SoapID: 2, TeaID: tea}); err != nil {
		t.Fatal(err)
	}
	if stock(SoapID) != soap-2 || stock(TeaID) != 0 {
		t.Errorf("got soap %d, tea %d", stock(SoapID), stock(TeaID))
	}
	if err := TakeStock(map[string]int{SoapID: 1, TeaID: 1}); !errors.Is(err, ErrNotEnoughStock) {
		t.Errorf("got %v, want not enough stock", err)
	}
	if err := TakeStock(map[string]int{SoapID: 1, "nope": 1}); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v, want not found", err)
	}
	if stock(SoapID) != soap-2 {
		t.Error("a failed call changed the stock")
	}
}
