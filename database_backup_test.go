package civogo

import (
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"testing"
	"time"
)

const (
	// internalErrorV2Body is how the /v2 API reports a server failure.
	internalErrorV2Body = `{"status":500}`
	// internalErrorV3alpha1Body is how the v3alpha1 gateway reports one.
	internalErrorV3alpha1Body = `{"error":{"code":500,"status":"INTERNAL","message":"internal error"}}`
)

// failingCall is a client method that sends exactly one request, call.
type failingCall struct {
	name string
	call apiCall
	run  func(*Client) error
	// ignoresBody marks methods that return the response without decoding it.
	ignoresBody bool
}

// assertCallFailures checks that each method returns want when the API answers
// with errorBody and a 500, and an error when it answers 200 with a body that
// is not JSON.
func assertCallFailures(t *testing.T, errorBody string, want error, cases []failingCall) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name+"/error status", func(t *testing.T) {
			call := tc.call
			call.Status = http.StatusInternalServerError
			call.Response = errorBody
			if err := tc.run(newTestClient(t, call)); !errors.Is(err, want) {
				t.Errorf("got error %v, want %v", err, want)
			}
		})
		if tc.ignoresBody {
			continue
		}
		t.Run(tc.name+"/malformed response", func(t *testing.T) {
			call := tc.call
			call.Response = "{"
			if err := tc.run(newTestClient(t, call)); err == nil {
				t.Error("got no error for a malformed response")
			}
		})
	}
}

// pagedListQuery is the query the auto-paginating List* methods send.
func pagedListQuery(page int) url.Values {
	return url.Values{"page": {strconv.Itoa(page)}, "per_page": {"100"}}
}

func TestDatabaseBackupRequests(t *testing.T) {
	created := time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC)
	backupJSON := `{"id":"b-1","name":"nightly","software":"PostgreSQL","status":"Ready","schedule":"0 0 * * *","database_name":"db","database_id":"db-1","is_scheduled":true,"created_at":"2026-10-20T09:00:00Z","region":"LON1","destination":{"object_store":{"region":"FRA1","object_store_id":"os-1"}}}`
	want := &DatabaseBackup{
		ID: "b-1", Name: "nightly", Software: "PostgreSQL", Status: "Ready", Schedule: "0 0 * * *",
		DatabaseName: "db", DatabaseID: "db-1", IsScheduled: true, CreatedAt: created, Region: "LON1",
		Destination: &DatabaseBackupDestination{ObjectStore: &DatabaseBackupObjectStoreDestination{Region: "FRA1", ObjectStoreID: "os-1"}},
	}

	t.Run("get", func(t *testing.T) {
		client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/databases/db-1/backups/b-1", Response: backupJSON})
		got, err := client.GetDatabaseBackup("db-1", "b-1")
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("create", func(t *testing.T) {
		client := newTestClient(t, apiCall{
			Method:   "POST",
			Path:     "/v2/databases/db-1/backups",
			Body:     `{"name":"nightly","schedule":"0 0 * * *","type":"scheduled","region":"LON1","destination":{"object_store":{"region":"FRA1"}}}`,
			Response: backupJSON,
		})
		got, err := client.CreateDatabaseBackup("db-1", &DatabaseBackupCreateRequest{
			Name:        "nightly",
			Schedule:    "0 0 * * *",
			Type:        "scheduled",
			Region:      "LON1",
			Destination: &DatabaseBackupDestination{ObjectStore: &DatabaseBackupObjectStoreDestination{Region: "FRA1"}},
		})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("update", func(t *testing.T) {
		client := newTestClient(t, apiCall{
			Method:   "PUT",
			Path:     "/v2/databases/db-1/backups",
			Body:     `{"name":"nightly","schedule":"0 0 * * *","region":"LON1"}`,
			Response: backupJSON,
		})
		got, err := client.UpdateDatabaseBackup("db-1", &DatabaseBackupUpdateRequest{Name: "nightly", Schedule: "0 0 * * *", Region: "LON1"})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("delete", func(t *testing.T) {
		client := newTestClient(t, apiCall{Method: "DELETE", Path: "/v2/databases/db-1/backups/b-1", Response: `{"result":"success"}`})
		got, err := client.DeleteDatabaseBackup("db-1", "b-1")
		if err != nil {
			t.Fatal(err)
		}
		if got.Result != ResultSuccess {
			t.Errorf("got result %q, want %q", got.Result, ResultSuccess)
		}
	})
}

func TestListDatabaseBackupPaginates(t *testing.T) {
	client := newTestClient(t,
		apiCall{Method: "GET", Path: "/v2/databases/db-1/backups", Query: pagedListQuery(1), Response: `{"page":1,"per_page":100,"pages":2,"items":[{"id":"b-1","name":"first","created_at":"2026-10-20T09:00:00Z"}]}`},
		apiCall{Method: "GET", Path: "/v2/databases/db-1/backups", Query: pagedListQuery(2), Response: `{"page":2,"per_page":100,"pages":2,"items":[{"id":"b-2","name":"second","created_at":"2026-10-21T09:00:00Z"}]}`},
	)
	got, err := client.ListDatabaseBackup("db-1")
	if err != nil {
		t.Fatal(err)
	}
	want := &PaginatedDatabaseBackup{Page: 1, Pages: 1, PerPage: 2, Items: []DatabaseBackup{
		{ID: "b-1", Name: "first", CreatedAt: time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC)},
		{ID: "b-2", Name: "second", CreatedAt: time.Date(2026, 10, 21, 9, 0, 0, 0, time.UTC)},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestFindDatabaseBackup(t *testing.T) {
	list := `{"page":1,"per_page":100,"pages":1,"items":[
		{"id":"b-1111","name":"nightly-eu"},
		{"id":"b-2222","name":"nightly-us"},
		{"id":"b-3333","name":"Nightly"},
		{"id":"b-4444","name":"nightly-apac"}
	]}`
	tests := []struct {
		search  string
		wantID  string
		wantErr error
	}{
		{search: "b-2222", wantID: "b-2222"},
		{search: "nightly", wantID: "b-3333"},
		{search: "EU", wantID: "b-1111"},
		{search: "3333", wantID: "b-3333"},
		{search: "nightly-", wantErr: MultipleMatchesError},
		{search: "weekly", wantErr: ZeroMatchesError},
	}
	for _, tt := range tests {
		t.Run(tt.search, func(t *testing.T) {
			client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/databases/db-1/backups", Query: pagedListQuery(1), Response: list})
			got, err := client.FindDatabaseBackup("db-1", tt.search)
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
				t.Errorf("got backup %q, want %q", got.ID, tt.wantID)
			}
		})
	}
}

func TestDatabaseBackupFailures(t *testing.T) {
	assertCallFailures(t, internalErrorV2Body, InternalServerError, []failingCall{
		{
			name: "ListDatabaseBackup",
			call: apiCall{Method: "GET", Path: "/v2/databases/db-1/backups", Query: pagedListQuery(1)},
			run:  func(c *Client) error { _, err := c.ListDatabaseBackup("db-1"); return err },
		},
		{
			name: "FindDatabaseBackup",
			call: apiCall{Method: "GET", Path: "/v2/databases/db-1/backups", Query: pagedListQuery(1)},
			run:  func(c *Client) error { _, err := c.FindDatabaseBackup("db-1", "b-1"); return err },
		},
		{
			name: "GetDatabaseBackup",
			call: apiCall{Method: "GET", Path: "/v2/databases/db-1/backups/b-1"},
			run:  func(c *Client) error { _, err := c.GetDatabaseBackup("db-1", "b-1"); return err },
		},
		{
			name: "CreateDatabaseBackup",
			call: apiCall{Method: "POST", Path: "/v2/databases/db-1/backups", Body: `{"name":"x","schedule":"","type":"manual","region":""}`},
			run: func(c *Client) error {
				_, err := c.CreateDatabaseBackup("db-1", &DatabaseBackupCreateRequest{Name: "x", Type: "manual"})
				return err
			},
		},
		{
			name: "UpdateDatabaseBackup",
			call: apiCall{Method: "PUT", Path: "/v2/databases/db-1/backups", Body: `{"name":"x","schedule":"","region":""}`},
			run: func(c *Client) error {
				_, err := c.UpdateDatabaseBackup("db-1", &DatabaseBackupUpdateRequest{Name: "x"})
				return err
			},
		},
		{
			name: "DeleteDatabaseBackup",
			call: apiCall{Method: "DELETE", Path: "/v2/databases/db-1/backups/b-1"},
			run:  func(c *Client) error { _, err := c.DeleteDatabaseBackup("db-1", "b-1"); return err },
		},
	})
}
