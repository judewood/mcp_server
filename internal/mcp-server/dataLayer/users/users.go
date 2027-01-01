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
	ID       string // GUID
	Username string
	Claims   []string
	// CustomerID is the customer that a user with the Customer claim belongs to.
	// It is empty for everyone else.
	CustomerID string
}

// Directory is placeholder data until a real user store is available.
var Directory = []User{
	{ID: "b196d957-a4f0-48d4-85fc-c0463d9f4e8f", Username: "swiftfalcon", Claims: []string{ClaimCSM}},
	{ID: "3aaf4e60-1fa2-4684-afa6-b97e44454cbb", Username: "bluebadger", Claims: []string{ClaimDeveloper, ClaimDevOps}},
	{ID: "831946ae-a8de-403d-97c7-a7b8bac82bfc", Username: "quietotter", Claims: []string{ClaimCSM, ClaimCSMSupervisor}},
	{ID: "304121ee-8838-426e-a838-4e31ae6f795c", Username: "rustyrobin", Claims: []string{ClaimDevOps}},
	{ID: "6ac1738d-053a-45ac-ad71-8a119ac7bbd6", Username: "mossyfox", Claims: []string{ClaimDeveloper}},
	{ID: "2ac2d814-e635-4f0f-b680-cb011e1cdd1c", Username: "luckyheron", Claims: []string{ClaimCSMSupervisor}},
	{ID: "b223a8ea-d6be-4062-b1fc-61ddacba901d", Username: "cosmicmole", Claims: []string{ClaimCSM, ClaimDeveloper}},
	{ID: "b7fa9b8c-cbf3-4126-b689-7ebd1019e18d", Username: "amberlynx", Claims: []string{ClaimCSM, ClaimCSMSupervisor, ClaimDeveloper, ClaimDevOps}},
	{ID: "118ead14-ca9d-47b1-a03b-01a08530cedc", Username: "nimblehare", Claims: []string{ClaimCSMSupervisor, ClaimDevOps}},
	{ID: "8259b18e-8f5b-4576-a6dd-302dea9f815c", Username: "stormywren", Claims: []string{ClaimCSM, ClaimDevOps}},

	{ID: "afc2e9c4-b77a-4280-bbb2-6f440df47dbb", Username: "acornbuyer", Claims: []string{ClaimCustomer}, CustomerID: "33ceac7d-e100-45a1-a948-096b2d09ad82"},  // Acorn Skincare
	{ID: "07527612-7b8e-4232-9b43-3bec425e5d27", Username: "cobaltbuyer", Claims: []string{ClaimCustomer}, CustomerID: "14b7afb5-2803-4342-bb7c-27ca6059c467"}, // Cobalt Coffee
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
