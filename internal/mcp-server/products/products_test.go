package products

import "testing"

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
