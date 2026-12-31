package users_test

import (
	"testing"

	"mcp-server-one/internal/mcp-server/dataLayer/customers"
	"mcp-server-one/internal/mcp-server/dataLayer/users"
)

func TestCustomerUsersBelongToOneCustomer(t *testing.T) {
	for _, u := range users.Directory {
		if !u.HasClaim(users.ClaimCustomer) {
			if u.CustomerID != "" {
				t.Errorf("%s has a customer but not the Customer claim", u.Username)
			}
			continue
		}
		if _, ok := customers.FindByID(u.CustomerID); !ok {
			t.Errorf("%s belongs to unknown customer %q", u.Username, u.CustomerID)
		}
	}
}
