package civogo

import (
	"errors"
	"reflect"
	"testing"
)

func TestListObjectStores(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/objectstores": `{"page": 1, "per_page": 20, "pages": 1, "items":[{"id": "12345", "name": "test-objectstore"}]}`,
	})
	defer server.Close()

	got, err := client.ListObjectStores()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	// The SDK auto-paginates: the merged response always reports
	// Page=1, Pages=1, PerPage=len(Items) — see paginateAll in pagination.go.
	expected := &PaginatedObjectstores{
		Page:    1,
		PerPage: 1,
		Pages:   1,
		Items: []ObjectStore{
			{
				ID:   "12345",
				Name: "test-objectstore",
			},
		},
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestFindObjectStore(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/objectstores": `{
			"page": 1,
			"per_page": 20,
			"pages": 1,
			"items": [
			  {
				"id": "12345",
				"name": "test-objectstore"
			  }
			]
		  }`,
	})
	defer server.Close()

	got, _ := client.FindObjectStore("test-objectstore")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}
}

func TestNewObjectStore(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/objectstores": `{
			"id": "12345",
			"name": "test-objectstore",
			"max_size": 500,
			"status" : "active"
		}`,
	})
	defer server.Close()

	cfg := &CreateObjectStoreRequest{
		Name:      "test-objectstore",
		MaxSizeGB: 500,
	}
	got, err := client.NewObjectStore(cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &ObjectStore{
		ID:      "12345",
		Name:    "test-objectstore",
		MaxSize: 500,
		Status:  "active",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestUpdateObjectStore(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/objectstores/12345": `{
			"id": "12345",
			"name": "test-objectstore",
			"max_size": 1000
		}`,
	})
	defer server.Close()

	cfg := &UpdateObjectStoreRequest{
		MaxSizeGB: 1000,
	}
	got, err := client.UpdateObjectStore("12345", cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &ObjectStore{
		ID:      "12345",
		Name:    "test-objectstore",
		MaxSize: 1000,
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteObjectStore(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/objectstores/12345": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteObjectStore("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestListObjectStoresPaginates(t *testing.T) {
	client := newTestClient(t,
		apiCall{Method: "GET", Path: "/v2/objectstores", Query: pagedListQuery(1), Response: `{"page":1,"per_page":100,"pages":2,"items":[{"id":"os-1","name":"first"}]}`},
		apiCall{Method: "GET", Path: "/v2/objectstores", Query: pagedListQuery(2), Response: `{"page":2,"per_page":100,"pages":2,"items":[{"id":"os-2","name":"second"}]}`},
	)
	got, err := client.ListObjectStores()
	if err != nil {
		t.Fatal(err)
	}
	want := &PaginatedObjectstores{Page: 1, Pages: 1, PerPage: 2, Items: []ObjectStore{{ID: "os-1", Name: "first"}, {ID: "os-2", Name: "second"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestGetObjectStore(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/objectstores/os-1",
		Response: `{"id":"os-1","name":"assets","max_size":500,"owner_info":{"access_key_id":"AK1","name":"assets-cred","credential_id":"cred-1"},"objectstore_endpoint":"objectstore.lon1.civo.com","status":"ready"}`,
	})
	got, err := client.GetObjectStore("os-1")
	if err != nil {
		t.Fatal(err)
	}
	want := &ObjectStore{
		ID: "os-1", Name: "assets", MaxSize: 500,
		OwnerInfo: BucketOwner{AccessKeyID: "AK1", Name: "assets-cred", CredentialID: "cred-1"},
		BucketURL: "objectstore.lon1.civo.com", Status: "ready",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestFindObjectStoreMatching(t *testing.T) {
	list := `{"page":1,"per_page":100,"pages":1,"items":[
		{"id":"os-1111","name":"assets-eu"},
		{"id":"os-2222","name":"assets-us"},
		{"id":"os-3333","name":"assets"},
		{"id":"os-4444","name":"assets-apac"}
	]}`
	tests := []struct {
		search  string
		wantID  string
		wantErr error
	}{
		{search: "os-2222", wantID: "os-2222"},
		{search: "assets", wantID: "os-3333"},
		{search: "-eu", wantID: "os-1111"},
		{search: "3333", wantID: "os-3333"},
		{search: "assets-", wantErr: MultipleMatchesError},
		{search: "ASSETS", wantErr: ZeroMatchesError},
	}
	for _, tt := range tests {
		t.Run(tt.search, func(t *testing.T) {
			client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/objectstores", Query: pagedListQuery(1), Response: list})
			got, err := client.FindObjectStore(tt.search)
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
				t.Errorf("got object store %q, want %q", got.ID, tt.wantID)
			}
		})
	}
}

func TestNewObjectStoreRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "POST",
		Path:     "/v2/objectstores",
		Body:     `{"name":"assets","max_size_gb":500,"access_key_id":"AK1","region":"LON1"}`,
		Response: `{"id":"os-1","name":"assets","max_size":500,"status":"creating"}`,
	})
	got, err := client.NewObjectStore(&CreateObjectStoreRequest{Name: "assets", MaxSizeGB: 500, AccessKeyID: "AK1", Region: "LON1"})
	if err != nil {
		t.Fatal(err)
	}
	want := &ObjectStore{ID: "os-1", Name: "assets", MaxSize: 500, Status: "creating"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestUpdateObjectStoreRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "PUT",
		Path:     "/v2/objectstores/os-1",
		Body:     `{"max_size_gb":1000,"region":"LON1"}`,
		Response: `{"id":"os-1","name":"assets","max_size":1000,"status":"ready"}`,
	})
	got, err := client.UpdateObjectStore("os-1", &UpdateObjectStoreRequest{MaxSizeGB: 1000, Region: "LON1"})
	if err != nil {
		t.Fatal(err)
	}
	want := &ObjectStore{ID: "os-1", Name: "assets", MaxSize: 1000, Status: "ready"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDeleteObjectStoreRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "DELETE", Path: "/v2/objectstores/os-1", Response: `{"result":"success"}`})
	got, err := client.DeleteObjectStore("os-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Result != ResultSuccess {
		t.Errorf("got result %q, want %q", got.Result, ResultSuccess)
	}
}

func TestGetObjectStoreStats(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/objectstores/os-1/stats",
		Response: `{"size_kb_utilised":2048,"max_size_kb":524288000,"num_objects":12}`,
	})
	got, err := client.GetObjectStoreStats("os-1")
	if err != nil {
		t.Fatal(err)
	}
	want := &ObjectStoreStats{SizeKBUtilised: 2048, MaxSizeKB: 524288000, NumObjects: 12}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestObjectStoreFailures(t *testing.T) {
	assertCallFailures(t, internalErrorV2Body, InternalServerError, []failingCall{
		{
			name: "ListObjectStores",
			call: apiCall{Method: "GET", Path: "/v2/objectstores", Query: pagedListQuery(1)},
			run:  func(c *Client) error { _, err := c.ListObjectStores(); return err },
		},
		{
			name: "FindObjectStore",
			call: apiCall{Method: "GET", Path: "/v2/objectstores", Query: pagedListQuery(1)},
			run:  func(c *Client) error { _, err := c.FindObjectStore("assets"); return err },
		},
		{
			name: "GetObjectStore",
			call: apiCall{Method: "GET", Path: "/v2/objectstores/os-1"},
			run:  func(c *Client) error { _, err := c.GetObjectStore("os-1"); return err },
		},
		{
			name: "NewObjectStore",
			call: apiCall{Method: "POST", Path: "/v2/objectstores", Body: `{"max_size_gb":500,"region":""}`},
			run: func(c *Client) error {
				_, err := c.NewObjectStore(&CreateObjectStoreRequest{MaxSizeGB: 500})
				return err
			},
		},
		{
			name: "UpdateObjectStore",
			call: apiCall{Method: "PUT", Path: "/v2/objectstores/os-1", Body: `{"max_size_gb":1000,"region":""}`},
			run: func(c *Client) error {
				_, err := c.UpdateObjectStore("os-1", &UpdateObjectStoreRequest{MaxSizeGB: 1000})
				return err
			},
		},
		{
			name: "DeleteObjectStore",
			call: apiCall{Method: "DELETE", Path: "/v2/objectstores/os-1"},
			run:  func(c *Client) error { _, err := c.DeleteObjectStore("os-1"); return err },
		},
		{
			name: "GetObjectStoreStats",
			call: apiCall{Method: "GET", Path: "/v2/objectstores/os-1/stats"},
			run:  func(c *Client) error { _, err := c.GetObjectStoreStats("os-1"); return err },
		},
	})
}
