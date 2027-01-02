package handlers

import (
	"strings"
	"testing"
	"time"

	"mcp-server-one/internal/mcp-server/dataLayer/orders"
	"mcp-server-one/internal/mcp-server/dataLayer/products"
)

func TestDecide(t *testing.T) {
	now := time.Date(2027, 1, 15, 23, 0, 0, 0, time.UTC)
	date := "2027-01-01" // 14 days before now
	late := "2026-12-31"
	contents := []orders.Item{{ProductID: products.SocksID, Quantity: 2}, {ProductID: products.CandleID, Quantity: 1}}
	undispatched := orders.Order{PaymentDate: &date, Items: contents}
	dispatched := orders.Order{PaymentDate: &date, DispatchDate: &date, Items: contents}

	socks := func(condition string) refundItem { return refundItem{products.SocksID, 2, condition} }
	candle := func(condition string) refundItem { return refundItem{products.CandleID, 1, condition} }
	all := []refundItem{socks(ConditionNotReceived), candle(ConditionNotReceived)}

	tests := []struct {
		name           string
		order          orders.Order
		items          []refundItem
		recommendation string
		decision       string
		message        string // part of it
	}{
		{"not dispatched", undispatched, all, RecommendAllow, DecisionCancelled, messageCancelled},
		{"part of an order", undispatched, all[:1], RecommendAllow, DecisionContactSupport, messageContactSupport},
		{"AI would refuse", undispatched, all, RecommendRefuse, DecisionContactSupport, messageContactSupport},
		{"AI is unsure", undispatched, all, RecommendUnsure, DecisionContactSupport, messageContactSupport},
		{"not paid", orders.Order{Items: contents}, all, RecommendAllow, DecisionContactSupport, messageContactSupport},
		{"already cancelled", orders.Order{PaymentDate: &date, CancelledDate: &date, Items: contents}, all, RecommendAllow, DecisionRefused, messageAlready},
		{"unopened", dispatched, []refundItem{socks(ConditionUnopened)}, RecommendAllow, DecisionReturnApproved, messagePayPostage},
		{"opened socks", dispatched, []refundItem{socks(ConditionOpened)}, RecommendAllow, DecisionRefused, "unopened: Sports Socks."},
		{"opened candle", dispatched, []refundItem{candle(ConditionOpened)}, RecommendAllow, DecisionReturnApproved, messagePayPostage},
		{"all faulty", dispatched, []refundItem{socks(ConditionNotFitForPurpose), candle(ConditionNotFitForPurpose)}, RecommendAllow, DecisionReturnApproved, messageFreePostage},
		{"some faulty", dispatched, []refundItem{socks(ConditionNotFitForPurpose), candle(ConditionUnopened)}, RecommendAllow, DecisionReturnApproved, messagePayPostage},
		{"return AI is unsure about", dispatched, []refundItem{candle(ConditionUnopened)}, RecommendUnsure, DecisionContactSupport, messageContactSupport},
		{"lost in the post", dispatched, []refundItem{candle(ConditionNotReceived)}, RecommendAllow, DecisionContactSupport, messageContactSupport},
		{"too late, even if faulty", orders.Order{PaymentDate: &date, DispatchDate: &late, Items: contents}, []refundItem{candle(ConditionNotFitForPurpose)}, RecommendAllow, DecisionRefused, messageTooLate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := checkItems(tt.order, tt.items); err != nil {
				t.Fatal(err)
			}
			decision, message, err := decide(tt.order, tt.items, tt.recommendation, now)
			if err != nil || decision != tt.decision || !strings.Contains(message, tt.message) {
				t.Errorf("got %s %q, %v, want %s %q", decision, message, err, tt.decision, tt.message)
			}
		})
	}
}

func TestCheckItems(t *testing.T) {
	order := orders.Order{Items: []orders.Item{{ProductID: products.SocksID, Quantity: 2}}}
	for name, items := range map[string][]refundItem{
		"none":              nil,
		"too many":          {{products.SocksID, 3, ConditionUnopened}},
		"too many in total": {{products.SocksID, 2, ConditionUnopened}, {products.SocksID, 1, ConditionOpened}},
		"negative":          {{products.SocksID, -1, ConditionUnopened}},
		"not in the order":  {{products.SoapID, 1, ConditionUnopened}},
		"unknown condition": {{products.SocksID, 1, "fine"}},
	} {
		if checkItems(order, items) == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
