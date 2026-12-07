package civogo

import (
	"reflect"
	"testing"
	"time"
)

func TestGetOrganisation(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/organisation": `{"id":"12345", "name":"Some Org Ltd"}`,
	})
	defer server.Close()

	got, err := client.GetOrganisation()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.Name != "Some Org Ltd" {
		t.Errorf("Expected %s, got %s", "Some Org Ltd", got.Name)
	}
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}
}

func TestCreateOrganisation(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/organisation": `{"id":"12345", "name":"Some Org Ltd"}`,
	})
	defer server.Close()

	got, err := client.CreateOrganisation("Some Org Ltd")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.Name != "Some Org Ltd" {
		t.Errorf("Expected %s, got %s", "Some Org Ltd", got.Name)
	}
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}
}

func TestRenameOrganisation(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/organisation": `{"id":"12345", "name":"Some Org Ltd"}`,
	})
	defer server.Close()

	got, err := client.RenameOrganisation("Some Org Ltd")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.Name != "Some Org Ltd" {
		t.Errorf("Expected %s, got %s", "Some Org Ltd", got.Name)
	}
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}
}

func TestAddAccountToOrganisation(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/organisation/accounts": `[{"id":"abcde", "token":"fghij"}]`,
	})
	defer server.Close()

	got, err := client.AddAccountToOrganisation("abcde", "fghij")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got[0].ID != "abcde" {
		t.Errorf("Expected %s, got %s", "abcde", got[0].ID)
	}
}

func TestListAccountsInOrganisation(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/organisation/accounts": `[{"id":"abcde"}]`,
	})
	defer server.Close()

	got, err := client.ListAccountsInOrganisation()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got[0].ID != "abcde" {
		t.Errorf("Expected %s, got %s", "abcde", got[0].ID)
	}
}

const organisationJSON = `{"id":"org-1","name":"Example Inc","token":"org-token","created_at":"2023-01-01T00:00:00Z","updated_at":"2023-01-02T00:00:00Z"}`

var wantOrganisation = Organisation{
	ID:        "org-1",
	Name:      "Example Inc",
	Token:     "org-token",
	CreatedAt: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
	UpdatedAt: time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC),
}

const organisationAccountsJSON = `[{"id":"acc-1","created_at":"2023-01-01T00:00:00Z","updated_at":"2023-01-02T00:00:00Z","label":"Main","email_address":"a@example.com","api_key":"key","token":"tok","flags":"beta","timezone":"Europe/London","partner":"p","default_user_id":"user-1","status":"active","email_confirmed":true,"credit_card_added":true,"enabled":true}]`

var wantOrganisationAccounts = []Account{{
	ID:              "acc-1",
	CreatedAt:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
	UpdatedAt:       time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC),
	Label:           "Main",
	EmailAddress:    "a@example.com",
	APIKey:          "key",
	Token:           "tok",
	Flags:           "beta",
	Timezone:        "Europe/London",
	Partner:         "p",
	DefaultUserID:   "user-1",
	Status:          "active",
	EmailConfirmed:  true,
	CreditCardAdded: true,
	Enabled:         true,
}}

func TestOrganisationRequests(t *testing.T) {
	tests := []struct {
		name string
		call apiCall
		run  func(c *Client) (*Organisation, error)
	}{
		{
			name: "GetOrganisation",
			call: apiCall{Method: "GET", Path: "/v2/organisation", Response: organisationJSON},
			run:  func(c *Client) (*Organisation, error) { return c.GetOrganisation() },
		},
		{
			name: "CreateOrganisation",
			call: apiCall{Method: "POST", Path: "/v2/organisation", Body: `{"name":"Example Inc"}`, Response: organisationJSON},
			run:  func(c *Client) (*Organisation, error) { return c.CreateOrganisation("Example Inc") },
		},
		{
			name: "RenameOrganisation",
			call: apiCall{Method: "PUT", Path: "/v2/organisation", Body: `{"name":"Example Inc"}`, Response: organisationJSON},
			run:  func(c *Client) (*Organisation, error) { return c.RenameOrganisation("Example Inc") },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.run(newTestClient(t, tt.call))
			if err != nil {
				t.Fatal(err)
			}
			if *got != wantOrganisation {
				t.Errorf("got %+v, want %+v", *got, wantOrganisation)
			}
		})
	}
}

func TestOrganisationAccountRequests(t *testing.T) {
	tests := []struct {
		name string
		call apiCall
		run  func(c *Client) ([]Account, error)
	}{
		{
			name: "AddAccountToOrganisation",
			call: apiCall{Method: "POST", Path: "/v2/organisation/accounts", Body: `{"organisation_id":"org-1","organisation_token":"org-token"}`, Response: organisationAccountsJSON},
			run:  func(c *Client) ([]Account, error) { return c.AddAccountToOrganisation("org-1", "org-token") },
		},
		{
			name: "ListAccountsInOrganisation",
			call: apiCall{Method: "GET", Path: "/v2/organisation/accounts", Response: organisationAccountsJSON},
			run:  func(c *Client) ([]Account, error) { return c.ListAccountsInOrganisation() },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.run(newTestClient(t, tt.call))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, wantOrganisationAccounts) {
				t.Errorf("got %+v, want %+v", got, wantOrganisationAccounts)
			}
		})
	}
}

func TestOrganisationErrors(t *testing.T) {
	checkMethodErrors(t, []methodErrorCase{
		{
			name: "GetOrganisation",
			call: apiCall{Method: "GET", Path: "/v2/organisation"},
			run:  func(c *Client) error { _, err := c.GetOrganisation(); return err },
		},
		{
			name: "CreateOrganisation",
			call: apiCall{Method: "POST", Path: "/v2/organisation", Body: `{"name":"Example Inc"}`},
			run:  func(c *Client) error { _, err := c.CreateOrganisation("Example Inc"); return err },
		},
		{
			name: "RenameOrganisation",
			call: apiCall{Method: "PUT", Path: "/v2/organisation", Body: `{"name":"Example Inc"}`},
			run:  func(c *Client) error { _, err := c.RenameOrganisation("Example Inc"); return err },
		},
		{
			name: "AddAccountToOrganisation",
			call: apiCall{Method: "POST", Path: "/v2/organisation/accounts", Body: `{"organisation_id":"org-1","organisation_token":"org-token"}`},
			run:  func(c *Client) error { _, err := c.AddAccountToOrganisation("org-1", "org-token"); return err },
		},
		{
			name: "ListAccountsInOrganisation",
			call: apiCall{Method: "GET", Path: "/v2/organisation/accounts"},
			run:  func(c *Client) error { _, err := c.ListAccountsInOrganisation(); return err },
		},
	})
}
