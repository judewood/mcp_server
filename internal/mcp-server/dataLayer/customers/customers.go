package customers

import (
	"slices"
	"strings"
)

type Customer struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	ContactEmail    string   `json:"contactEmail"`
	AccountManagers []string `json:"accountManagers"` // user IDs
}

// HasAccountManager reports whether the user with this ID manages this customer.
func (c Customer) HasAccountManager(userID string) bool {
	return slices.Contains(c.AccountManagers, userID)
}

// catalog is placeholder data until customers are moved to a database.
var catalog = []Customer{
	{ID: "33ceac7d-e100-45a1-a948-096b2d09ad82", Name: "Acorn Skincare", ContactEmail: "hello@acorn-skincare.example", AccountManagers: []string{"b196d957-a4f0-48d4-85fc-c0463d9f4e8f"}},                                                                            // swiftfalcon
	{ID: "88a23c96-567e-4a03-962c-b9e85f21dbf3", Name: "Bramble Foods", ContactEmail: "contact@bramble-foods.example", AccountManagers: []string{"831946ae-a8de-403d-97c7-a7b8bac82bfc", "8259b18e-8f5b-4576-a6dd-302dea9f815c"}},                                    // quietotter, stormywren
	{ID: "14b7afb5-2803-4342-bb7c-27ca6059c467", Name: "Cobalt Coffee", ContactEmail: "team@cobalt-coffee.example", AccountManagers: []string{"b223a8ea-d6be-4062-b1fc-61ddacba901d"}},                                                                               // cosmicmole
	{ID: "d680e659-ee1a-4bc7-a3df-cc9e8831e49d", Name: "Driftwood Candles", ContactEmail: "info@driftwood-candles.example", AccountManagers: []string{"b7fa9b8c-cbf3-4126-b689-7ebd1019e18d"}},                                                                       // amberlynx
	{ID: "2e092d40-7c0e-485a-9961-e9b6ff1b0048", Name: "Ember Fragrances", ContactEmail: "hello@ember-fragrances.example", AccountManagers: []string{"b196d957-a4f0-48d4-85fc-c0463d9f4e8f", "2ac2d814-e635-4f0f-b680-cb011e1cdd1c"}},                                // swiftfalcon, luckyheron
	{ID: "b86992c3-cfa6-4045-a5c8-acea2c4eb413", Name: "Fernhill Teas", ContactEmail: "contact@fernhill-teas.example", AccountManagers: []string{"8259b18e-8f5b-4576-a6dd-302dea9f815c"}},                                                                            // stormywren
	{ID: "dfcffa2f-5877-4b71-a074-86686649baa3", Name: "Glimmer Cosmetics", ContactEmail: "team@glimmer-cosmetics.example", AccountManagers: []string{"831946ae-a8de-403d-97c7-a7b8bac82bfc"}},                                                                       // quietotter
	{ID: "e2ad07a9-d969-4f16-87f2-15b981e2f206", Name: "Harbour Petcare", ContactEmail: "info@harbour-petcare.example", AccountManagers: []string{"118ead14-ca9d-47b1-a03b-01a08530cedc", "b223a8ea-d6be-4062-b1fc-61ddacba901d"}},                                   // nimblehare, cosmicmole
	{ID: "73f3d5bc-80aa-4171-ba15-e756000d1a2e", Name: "Ivory Dental", ContactEmail: "hello@ivory-dental.example", AccountManagers: []string{"2ac2d814-e635-4f0f-b680-cb011e1cdd1c"}},                                                                                // luckyheron
	{ID: "1e331c87-099e-4896-9444-2271bed8dc07", Name: "Juniper Drinks", ContactEmail: "contact@juniper-drinks.example", AccountManagers: []string{"b196d957-a4f0-48d4-85fc-c0463d9f4e8f", "b7fa9b8c-cbf3-4126-b689-7ebd1019e18d"}},                                  // swiftfalcon, amberlynx
	{ID: "ab56bde9-653d-4ea8-9f92-016becf75980", Name: "Kestrel Sports", ContactEmail: "team@kestrel-sports.example", AccountManagers: []string{"8259b18e-8f5b-4576-a6dd-302dea9f815c"}},                                                                             // stormywren
	{ID: "6cb71d83-3096-4fcb-9d91-1aea506a6523", Name: "Lavender Lane", ContactEmail: "info@lavender-lane.example", AccountManagers: []string{"831946ae-a8de-403d-97c7-a7b8bac82bfc", "2ac2d814-e635-4f0f-b680-cb011e1cdd1c"}},                                       // quietotter, luckyheron
	{ID: "97ff8a42-6f25-4cc5-af5f-d5d8ea45052b", Name: "Maple Snacks", ContactEmail: "hello@maple-snacks.example", AccountManagers: []string{"b223a8ea-d6be-4062-b1fc-61ddacba901d"}},                                                                                // cosmicmole
	{ID: "180a03eb-4685-4993-a71b-a80c33174311", Name: "Nimbus Haircare", ContactEmail: "contact@nimbus-haircare.example", AccountManagers: []string{"118ead14-ca9d-47b1-a03b-01a08530cedc"}},                                                                        // nimblehare
	{ID: "5094e6ee-fff7-462d-9894-389cb467b793", Name: "Orchard Baby", ContactEmail: "team@orchard-baby.example", AccountManagers: []string{"b196d957-a4f0-48d4-85fc-c0463d9f4e8f", "831946ae-a8de-403d-97c7-a7b8bac82bfc", "8259b18e-8f5b-4576-a6dd-302dea9f815c"}}, // swiftfalcon, quietotter, stormywren
	{ID: "9a3af607-ecc4-45c3-a185-d09286f10393", Name: "Pebble Homeware", ContactEmail: "info@pebble-homeware.example", AccountManagers: []string{"b7fa9b8c-cbf3-4126-b689-7ebd1019e18d"}},                                                                           // amberlynx
	{ID: "e642a65e-7820-457b-a602-fdd77fd62715", Name: "Quartz Wellness", ContactEmail: "hello@quartz-wellness.example", AccountManagers: []string{"2ac2d814-e635-4f0f-b680-cb011e1cdd1c", "118ead14-ca9d-47b1-a03b-01a08530cedc"}},                                  // luckyheron, nimblehare
	{ID: "9c71f0b9-d00c-499f-8ae4-b2dc7cd82864", Name: "Rosewood Spirits", ContactEmail: "contact@rosewood-spirits.example", AccountManagers: []string{"b223a8ea-d6be-4062-b1fc-61ddacba901d", "b7fa9b8c-cbf3-4126-b689-7ebd1019e18d"}},                              // cosmicmole, amberlynx
	{ID: "3614d4ac-b87d-4ad5-8ecc-f5c7e9fa1559", Name: "Saffron Kitchen", ContactEmail: "team@saffron-kitchen.example", AccountManagers: []string{"8259b18e-8f5b-4576-a6dd-302dea9f815c"}},                                                                           // stormywren
	{ID: "ddc17417-e7a7-4944-b321-dae9b067cb3d", Name: "Thistle Laundry", ContactEmail: "info@thistle-laundry.example", AccountManagers: []string{"b196d957-a4f0-48d4-85fc-c0463d9f4e8f"}},                                                                           // swiftfalcon
}

// All returns every customer.
func All() []Customer {
	return slices.Clone(catalog)
}

// FindByID looks up a customer by GUID, ignoring case.
func FindByID(id string) (Customer, bool) {
	i := slices.IndexFunc(catalog, func(c Customer) bool { return strings.EqualFold(c.ID, id) })
	if i < 0 {
		return Customer{}, false
	}
	return catalog[i], true
}
