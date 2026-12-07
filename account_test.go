package civogo

import (
	"errors"
	"fmt"
	"net/url"
	"testing"
)

func accountsPage(page, pages int, ids ...string) apiCall {
	items := ""
	for i, id := range ids {
		if i > 0 {
			items += ","
		}
		items += fmt.Sprintf(`{"id":%q,"label":"label-%s"}`, id, id)
	}
	return apiCall{
		Method:   "GET",
		Path:     "/v2/accounts",
		Query:    url.Values{"page": {fmt.Sprint(page)}, "per_page": {"100"}},
		Response: fmt.Sprintf(`{"page":%d,"per_page":100,"pages":%d,"items":[%s]}`, page, pages, items),
	}
}

func TestListAccounts(t *testing.T) {
	client := newTestClient(t, accountsPage(1, 2, "a1", "a2"), accountsPage(2, 2, "a3"))

	got, err := client.ListAccounts()
	if err != nil {
		t.Fatal(err)
	}
	if got.Page != 1 || got.Pages != 1 || got.PerPage != 3 || len(got.Items) != 3 {
		t.Fatalf("got page %d, pages %d, per page %d, %d items", got.Page, got.Pages, got.PerPage, len(got.Items))
	}
	for i, id := range []string{"a1", "a2", "a3"} {
		if got.Items[i].ID != id || got.Items[i].Label != "label-"+id {
			t.Errorf("item %d = %+v, want ID %s", i, got.Items[i], id)
		}
	}
}

func TestListAccountsErrors(t *testing.T) {
	checkMethodErrors(t, []methodErrorCase{{
		name: "ListAccounts",
		call: accountsPage(1, 1),
		run: func(c *Client) error {
			_, err := c.ListAccounts()
			return err
		},
	}})
}

func TestGetAccountID(t *testing.T) {
	tests := []struct {
		name string
		call apiCall
		want string
	}{
		{"first account", accountsPage(1, 1, "a1", "a2"), "a1"},
		{"no accounts", accountsPage(1, 1), "No account found"},
		{"API error", apiCall{Method: "GET", Path: "/v2/accounts", Query: url.Values{"page": {"1"}, "per_page": {"100"}}, Status: 500, Response: `{"status":500}`}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, tt.call)
			if got := client.GetAccountID(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestListAccountsStopsOnPageError(t *testing.T) {
	failing := accountsPage(2, 2)
	failing.Status = 404
	failing.Response = `{"code":"database_account_not_found","reason":"gone"}`
	client := newTestClient(t, accountsPage(1, 2, "a1"), failing)

	if _, err := client.ListAccounts(); !errors.Is(err, DatabaseAccountNotFoundError) {
		t.Errorf("got %v, want DatabaseAccountNotFoundError", err)
	}
}
