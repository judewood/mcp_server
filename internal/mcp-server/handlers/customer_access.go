package handlers

import (
	"context"

	"mcp-server-one/internal/logging"
	"mcp-server-one/internal/mcp-server/dataLayer/customers"
	"mcp-server-one/internal/mcp-server/dataLayer/orders"
	"mcp-server-one/internal/mcp-server/dataLayer/users"
)

// noAccess is the only explanation a refused caller gets, so that they can't work
// out which users and customers exist or who can see what.
const noAccess = "user does not have access"

// Why access was refused. These are for the logs only: see deny.
const (
	reasonUserNotFound     = "user not found"
	reasonClaimRequired    = "user does not hold the CSM, CSM Supervisor or Customer claim"
	reasonNotCustomer      = "user does not hold the Customer claim, which is needed to place, cancel and refund orders"
	reasonCustomerNotFound = "customer not found"
	reasonOrderNotFound    = "order not found"
	reasonNotTheirOrder    = "order belongs to another customer"
	reasonNotTheirCustomer = "user can't view this customer"
)

// deny logs why access was refused and returns the message for the caller, which
// doesn't say why.
func deny(ctx context.Context, tool, reason string) string {
	logging.From(ctx).Warn("access denied", "tool", tool, "reason", reason)
	return noAccess
}

// viewer looks up the user and checks that they hold a claim that allows viewing
// customers and products. When authorised is false, reason says why: pass it to
// deny, not to the caller.
func viewer(username string) (user users.User, authorised bool, reason string) {
	user, found := users.Find(username)
	if !found {
		return user, false, reasonUserNotFound
	}
	if !isStaffViewer(user) && !user.HasClaim(users.ClaimCustomer) {
		return user, false, reasonClaimRequired
	}
	return user, true, ""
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
	case user.HasClaim(users.ClaimCSM) && c.HasAccountManager(user.ID):
		return true
	default:
		return user.HasClaim(users.ClaimCustomer) && user.CustomerID == c.ID
	}
}

// canOrder reports whether the user may place, cancel and refund orders, for the
// customer they belong to.
func canOrder(user users.User) bool {
	return user.HasClaim(users.ClaimCustomer) && user.CustomerID != ""
}

// ownOrder finds an order that the user may cancel or refund. If they may not,
// denied says why: pass it to deny, not to the caller.
func ownOrder(username, orderID string) (order orders.Order, denied string) {
	user, found := users.Find(username)
	if !found {
		return orders.Order{}, reasonUserNotFound
	}
	if !canOrder(user) {
		return orders.Order{}, reasonNotCustomer
	}
	order, found = orders.FindByID(orderID)
	if !found {
		return orders.Order{}, reasonOrderNotFound
	}
	if order.CustomerID != user.CustomerID {
		return orders.Order{}, reasonNotTheirOrder
	}
	return order, ""
}
