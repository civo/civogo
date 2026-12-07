package civogo

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestListDatabases(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/databases": `{"page": 1, "per_page": 20, "pages": 1, "items":[{"id": "12345", "name": "test-db"}]}`,
	})
	defer server.Close()

	got, err := client.ListDatabases()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	// The SDK auto-paginates: the merged response always reports
	// Page=1, Pages=1, PerPage=len(Items) — see paginateAll in pagination.go.
	expected := &PaginatedDatabases{
		Page:    1,
		PerPage: 1,
		Pages:   1,
		Items: []Database{
			{
				ID:   "12345",
				Name: "test-db",
			},
		},
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestFindDatabase(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/databases": `{
			"page": 1,
			"per_page": 20,
			"pages": 1,
			"items": [
			  {
				"id": "12345",
				"name": "test-db"
			  },
			  {
				"id": "123456",
				"name": "testing-db"
			  }
			]
		  }`,
	})
	defer server.Close()

	// Exact match
	got, err := client.FindDatabase("test-db")
	if err != nil {
		t.Fatalf("Expected no error for an exact match, got %v", err)
	}
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	// Multiple matches: "test" partially matches both databases
	_, err = client.FindDatabase("test")
	if !errors.Is(err, MultipleMatchesError) {
		t.Errorf("Expected MultipleMatchesError when several databases match, got %v", err)
	}

	// Zero matches
	_, err = client.FindDatabase("missing")
	if !errors.Is(err, ZeroMatchesError) {
		t.Errorf("Expected ZeroMatchesError when no database matches, got %v", err)
	}
}

func TestNewDatabase(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/databases": `{
			"id": "12345",
			"name": "test-db",
			"size": "g3.db.xsmall",
			"software": "MySQL",
			"status" : "Ready"
		}`,
	})
	defer server.Close()

	cfg := &CreateDatabaseRequest{
		Name:     "test-db",
		Size:     "g3.db.xsmall",
		Software: "MySQL",
	}
	got, err := client.NewDatabase(cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &Database{
		ID:       "12345",
		Name:     "test-db",
		Size:     "g3.db.xsmall",
		Software: "MySQL",
		Status:   "Ready",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteDatabase(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/databases/12345": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteDatabase("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestListDatabasesPaginates(t *testing.T) {
	client := newTestClient(t,
		apiCall{Method: "GET", Path: "/v2/databases", Query: pagedListQuery(1), Response: `{"page":1,"per_page":100,"pages":2,"items":[{"id":"db-1","name":"first"}]}`},
		apiCall{Method: "GET", Path: "/v2/databases", Query: pagedListQuery(2), Response: `{"page":2,"per_page":100,"pages":2,"items":[{"id":"db-2","name":"second"}]}`},
	)
	got, err := client.ListDatabases()
	if err != nil {
		t.Fatal(err)
	}
	want := &PaginatedDatabases{Page: 1, Pages: 1, PerPage: 2, Items: []Database{{ID: "db-1", Name: "first"}, {ID: "db-2", Name: "second"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestGetDatabase(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method: "GET",
		Path:   "/v2/databases/db-1",
		Response: `{"id":"db-1","name":"orders","nodes":3,"size":"g3.db.small","software":"PostgreSQL","software_version":"17",
			"public_ipv4":"1.2.3.4","private_ipv4":"10.0.0.4","network_id":"net-1","firewall_id":"fw-1","port":5432,
			"username":"civo","password":"pw","database_user_info":[{"username":"civo","password":"pw","port":5432}],
			"dns_entry":"db-1.db.civo.com","status":"Ready","region":"LON1","backup_configured":true,"created_at":"2026-10-20T08:55:00Z"}`,
	})
	got, err := client.GetDatabase("db-1")
	if err != nil {
		t.Fatal(err)
	}
	created := time.Date(2026, 10, 20, 8, 55, 0, 0, time.UTC)
	want := &Database{
		ID: "db-1", Name: "orders", Nodes: 3, Size: "g3.db.small", Software: "PostgreSQL", SoftwareVersion: "17",
		PublicIPv4: "1.2.3.4", PrivateIPv4: "10.0.0.4", NetworkID: "net-1", FirewallID: "fw-1", Port: 5432,
		Username: "civo", Password: "pw", DatabaseUserInfo: []DatabaseUserInfo{{Username: "civo", Password: "pw", Port: 5432}},
		DNSEntry: "db-1.db.civo.com", Status: "Ready", Region: "LON1", BackupConfigured: true, CreatedAt: &created,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestNewDatabaseRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "POST",
		Path:     "/v2/databases",
		Body:     `{"name":"orders","size":"g3.db.small","software":"PostgreSQL","software_version":"17","network_id":"net-1","nodes":3,"firewall_id":"fw-1","firewall_rule":"5432","region":"LON1"}`,
		Response: `{"id":"db-1","name":"orders","nodes":3,"status":"Pending"}`,
	})
	got, err := client.NewDatabase(&CreateDatabaseRequest{
		Name: "orders", Size: "g3.db.small", Software: "PostgreSQL", SoftwareVersion: "17",
		NetworkID: "net-1", Nodes: 3, FirewallID: "fw-1", FirewallRules: "5432", Region: "LON1",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &Database{ID: "db-1", Name: "orders", Nodes: 3, Status: "Pending"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestUpdateDatabase(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "PUT",
		Path:     "/v2/databases/db-1",
		Body:     `{"name":"orders-2","nodes":5,"firewall_id":"fw-2","region":"LON1"}`,
		Response: `{"id":"db-1","name":"orders-2","nodes":5,"firewall_id":"fw-2"}`,
	})
	got, err := client.UpdateDatabase("db-1", &UpdateDatabaseRequest{Name: "orders-2", Nodes: intPtr(5), FirewallID: "fw-2", Region: "LON1"})
	if err != nil {
		t.Fatal(err)
	}
	want := &Database{ID: "db-1", Name: "orders-2", Nodes: 5, FirewallID: "fw-2"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDeleteDatabaseRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "DELETE", Path: "/v2/databases/db-1", Response: `{"result":"success"}`})
	got, err := client.DeleteDatabase("db-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Result != ResultSuccess {
		t.Errorf("got result %q, want %q", got.Result, ResultSuccess)
	}
}

func TestFindDatabaseMatching(t *testing.T) {
	list := `{"page":1,"per_page":100,"pages":1,"items":[
		{"id":"db-1111","name":"orders-eu"},
		{"id":"db-2222","name":"orders-us"},
		{"id":"db-3333","name":"Orders"},
		{"id":"db-4444","name":"orders-apac"}
	]}`
	tests := []struct {
		search  string
		wantID  string
		wantErr error
	}{
		{search: "db-2222", wantID: "db-2222"},
		{search: "orders", wantID: "db-3333"},
		{search: "EU", wantID: "db-1111"},
		{search: "3333", wantID: "db-3333"},
		{search: "orders-", wantErr: MultipleMatchesError},
		{search: "invoices", wantErr: ZeroMatchesError},
	}
	for _, tt := range tests {
		t.Run(tt.search, func(t *testing.T) {
			client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/databases", Query: pagedListQuery(1), Response: list})
			got, err := client.FindDatabase(tt.search)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("got error %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.ID != tt.wantID {
				t.Errorf("got database %q, want %q", got.ID, tt.wantID)
			}
		})
	}
}

func TestListDBVersions(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/databases/versions",
		Response: `{"PostgreSQL":[{"software_version":"16","default":false},{"software_version":"17","default":true}],"MySQL":[{"software_version":"8.0","default":true}]}`,
	})
	got, err := client.ListDBVersions()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]SupportedSoftwareVersion{
		"PostgreSQL": {{SoftwareVersion: "16"}, {SoftwareVersion: "17", Default: true}},
		"MySQL":      {{SoftwareVersion: "8.0", Default: true}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestRestoreDatabase(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "POST",
		Path:     "/v2/databases/db-1/restore",
		Body:     `{"name":"orders","backup":"b-1","region":"LON1"}`,
		Response: `{"id":"db-1","result":"success"}`,
	})
	got, err := client.RestoreDatabase("db-1", &RestoreDatabaseRequest{Name: "orders", Backup: "b-1", Region: "LON1"})
	if err != nil {
		t.Fatal(err)
	}
	want := &SimpleResponse{ID: "db-1", Result: ResultSuccess}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDatabaseFailures(t *testing.T) {
	assertCallFailures(t, internalErrorV2Body, InternalServerError, []failingCall{
		{
			name: "ListDatabases",
			call: apiCall{Method: "GET", Path: "/v2/databases", Query: pagedListQuery(1)},
			run:  func(c *Client) error { _, err := c.ListDatabases(); return err },
		},
		{
			name: "FindDatabase",
			call: apiCall{Method: "GET", Path: "/v2/databases", Query: pagedListQuery(1)},
			run:  func(c *Client) error { _, err := c.FindDatabase("orders"); return err },
		},
		{
			name: "GetDatabase",
			call: apiCall{Method: "GET", Path: "/v2/databases/db-1"},
			run:  func(c *Client) error { _, err := c.GetDatabase("db-1"); return err },
		},
		{
			name: "NewDatabase",
			call: apiCall{
				Method: "POST",
				Path:   "/v2/databases",
				Body:   `{"name":"orders","size":"","software":"","software_version":"","network_id":"","nodes":0,"firewall_id":"","firewall_rule":"","region":""}`,
			},
			run: func(c *Client) error { _, err := c.NewDatabase(&CreateDatabaseRequest{Name: "orders"}); return err },
		},
		{
			name: "UpdateDatabase",
			call: apiCall{Method: "PUT", Path: "/v2/databases/db-1", Body: `{"name":"orders","nodes":null,"firewall_id":"","region":""}`},
			run: func(c *Client) error {
				_, err := c.UpdateDatabase("db-1", &UpdateDatabaseRequest{Name: "orders"})
				return err
			},
		},
		{
			name: "DeleteDatabase",
			call: apiCall{Method: "DELETE", Path: "/v2/databases/db-1"},
			run:  func(c *Client) error { _, err := c.DeleteDatabase("db-1"); return err },
		},
		{
			name: "ListDBVersions",
			call: apiCall{Method: "GET", Path: "/v2/databases/versions"},
			run:  func(c *Client) error { _, err := c.ListDBVersions(); return err },
		},
		{
			name: "RestoreDatabase",
			call: apiCall{Method: "POST", Path: "/v2/databases/db-1/restore", Body: `{"name":"orders","backup":"b-1","region":""}`},
			run: func(c *Client) error {
				_, err := c.RestoreDatabase("db-1", &RestoreDatabaseRequest{Name: "orders", Backup: "b-1"})
				return err
			},
		},
	})
}
