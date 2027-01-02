package users_test

import (
	"testing"

	"mcp-server-one/internal/mcp-server/dataLayer/customers"
	"mcp-server-one/internal/mcp-server/dataLayer/users"

	"github.com/google/uuid"
)

func TestUsersAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, u := range users.Directory {
		if uuid.Validate(u.ID) != nil {
			t.Errorf("%s: ID %q is not a GUID", u.Username, u.ID)
		}
		if seen[u.ID] || seen[u.Username] {
			t.Errorf("%s: ID or username is used twice", u.Username)
		}
		seen[u.ID], seen[u.Username] = true, true
	}
}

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

func TestAccountManagersAreUsers(t *testing.T) {
	for _, c := range customers.All() {
		if len(c.AccountManagers) == 0 {
			t.Errorf("%s has no account manager", c.Name)
		}
		for _, id := range c.AccountManagers {
			if _, ok := users.FindByID(id); !ok {
				t.Errorf("%s: account manager %q is not a user ID", c.Name, id)
			}
		}
	}
}
