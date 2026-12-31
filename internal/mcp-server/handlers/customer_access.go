package handlers

import (
	"mcp-server-one/internal/mcp-server/dataLayer/customers"
	"mcp-server-one/internal/mcp-server/dataLayer/users"
)

const (
	reasonUserNotFound  = "user not found"
	reasonClaimRequired = "this requires the CSM, CSM Supervisor or Customer claim"
	reasonNotCustomer   = "only users with the Customer claim can place orders"
)

// viewer looks up the user and checks that they hold a claim that allows viewing
// customers and products. When authorised is false, reason says why.
func viewer(username string) (user users.User, found, authorised bool, reason string) {
	user, found = users.Find(username)
	if !found {
		return user, false, false, reasonUserNotFound
	}
	if !isStaffViewer(user) && !user.HasClaim(users.ClaimCustomer) {
		return user, true, false, reasonClaimRequired
	}
	return user, true, true, ""
}

// isStaffViewer reports whether the user is staff who can view customers.
func isStaffViewer(user users.User) bool {
	return user.HasClaim(users.ClaimCSM) || user.HasClaim(users.ClaimCSMSupervisor)
}

// canViewCustomer reports whether the user may view this customer:
//   - a CSM Supervisor can view every customer
//   - a CSM can view those they are an account manager for
//   - a Customer can view only the one they belong to
func canViewCustomer(user users.User, c customers.Customer) bool {
	switch {
	case user.HasClaim(users.ClaimCSMSupervisor):
		return true
	case user.HasClaim(users.ClaimCSM) && c.HasAccountManager(user.Username):
		return true
	default:
		return user.HasClaim(users.ClaimCustomer) && user.CustomerID == c.ID
	}
}

// canOrder reports whether the user may place orders, for the customer they
// belong to.
func canOrder(user users.User) bool {
	return user.HasClaim(users.ClaimCustomer) && user.CustomerID != ""
}
