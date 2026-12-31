package users

import "slices"

const (
	ClaimCSM           = "CSM"
	ClaimCSMSupervisor = "CSM Supervisor"
	ClaimDeveloper     = "Developer"
	ClaimDevOps        = "DevOps"
	ClaimCustomer      = "Customer"
)

// AllClaims lists every claim a user can hold.
var AllClaims = []string{ClaimCSM, ClaimCSMSupervisor, ClaimDeveloper, ClaimDevOps, ClaimCustomer}

type User struct {
	Username string
	Claims   []string
	// CustomerID is the customer that a user with the Customer claim belongs to.
	// It is empty for everyone else.
	CustomerID string
}

// Directory is placeholder data until a real user store is available.
var Directory = []User{
	{Username: "swiftfalcon", Claims: []string{ClaimCSM}},
	{Username: "bluebadger", Claims: []string{ClaimDeveloper, ClaimDevOps}},
	{Username: "quietotter", Claims: []string{ClaimCSM, ClaimCSMSupervisor}},
	{Username: "rustyrobin", Claims: []string{ClaimDevOps}},
	{Username: "mossyfox", Claims: []string{ClaimDeveloper}},
	{Username: "luckyheron", Claims: []string{ClaimCSMSupervisor}},
	{Username: "cosmicmole", Claims: []string{ClaimCSM, ClaimDeveloper}},
	{Username: "amberlynx", Claims: []string{ClaimCSM, ClaimCSMSupervisor, ClaimDeveloper, ClaimDevOps}},
	{Username: "nimblehare", Claims: []string{ClaimCSMSupervisor, ClaimDevOps}},
	{Username: "stormywren", Claims: []string{ClaimCSM, ClaimDevOps}},

	{Username: "acornbuyer", Claims: []string{ClaimCustomer}, CustomerID: "33ceac7d-e100-45a1-a948-096b2d09ad82"},  // Acorn Skincare
	{Username: "cobaltbuyer", Claims: []string{ClaimCustomer}, CustomerID: "14b7afb5-2803-4342-bb7c-27ca6059c467"}, // Cobalt Coffee
}

// HasClaim reports whether the user holds a claim.
func (u User) HasClaim(claim string) bool {
	return slices.Contains(u.Claims, claim)
}

// Find looks up a user by username.
func Find(username string) (User, bool) {
	i := slices.IndexFunc(Directory, func(u User) bool { return u.Username == username })
	if i < 0 {
		return User{}, false
	}
	return Directory[i], true
}

// Authorise reports whether the user exists and whether they hold every
// requested claim. Requesting no claims is never authorised.
func Authorise(username string, claims []string) (found, authorised bool) {
	user, found := Find(username)
	if !found || len(claims) == 0 {
		return found, false
	}
	for _, c := range claims {
		if !user.HasClaim(c) {
			return true, false
		}
	}
	return true, true
}
