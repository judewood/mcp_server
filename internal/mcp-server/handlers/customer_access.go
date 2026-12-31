package handlers

import (
	"mcp-server-one/internal/mcp-server/customers"
	"mcp-server-one/internal/mcp-server/users"
)

const (
	reasonUserNotFound  = "user not found"
	reasonClaimRequired = "viewing customers requires the CSM or CSM Supervisor claim"
)

// customerViewer looks up the user and checks that they hold a claim that
// allows viewing customers. When authorised is false, reason says why.
func customerViewer(username string) (user users.User, found, authorised bool, reason string) {
	user, found = users.Find(username)
	if !found {
		return user, false, false, reasonUserNotFound
	}
	if !user.HasClaim(users.ClaimCSM) && !user.HasClaim(users.ClaimCSMSupervisor) {
		return user, true, false, reasonClaimRequired
	}
	return user, true, true, ""
}

// canViewCustomer reports whether a user returned by customerViewer may view
// this customer: supervisors can view every customer, others only those they
// are an account manager for.
func canViewCustomer(user users.User, c customers.Customer) bool {
	return user.HasClaim(users.ClaimCSMSupervisor) || c.HasAccountManager(user.Username)
}
