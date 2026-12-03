package civogo

import (
	"errors"
	"reflect"
	"testing"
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
