package handlers

import (
	"mcp-server-one/internal/mcp-server/customers"
	"mcp-server-one/internal/mcp-server/users"
	"slices"
)

const reasonVerificationFailed = "user verification failed"
const reasonClaimRequired = "viewing customers requires the CSM or CSM Supervisor claim"

// checkCustomerAccess runs the same check as verify_user, then requires a claim
// that allows viewing customers. When authorised is false, reason says why.
func checkCustomerAccess(username string, claims []string) (found, authorised bool, reason string) {
	found, authorised = users.Authorise(username, claims)
	if !authorised {
		return found, false, reasonVerificationFailed
	}
	if !slices.Contains(claims, users.ClaimCSM) && !slices.Contains(claims, users.ClaimCSMSupervisor) {
		return true, false, reasonClaimRequired
	}
	return true, true, ""
}

// canViewCustomer reports whether the user may view this customer: supervisors
// can view every customer, others only those they are an account manager for.
// Call it only after checkCustomerAccess has verified the claims.
func canViewCustomer(username string, claims []string, c customers.Customer) bool {
	return slices.Contains(claims, users.ClaimCSMSupervisor) || c.HasAccountManager(username)
}
