package civogo

import (
	"errors"
	"net/url"
	"reflect"
	"testing"
)

func TestListObjectStoreCredentials(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/objectstore/credentials?page=2&per_page=40": `{"page": 2, "per_page": 40, "pages": 3, "items":[{"id": "12345", "name": "test-objectstore-cred"}]}`,
	})
	defer server.Close()

	got, err := client.ListObjectStoreCredentials(2, 40)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &PaginatedObjectStoreCredentials{
		Page:    2,
		PerPage: 40,
		Pages:   3,
		Items: []ObjectStoreCredential{
			{
				ID:   "12345",
				Name: "test-objectstore-cred",
			},
		},
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestFindObjectStoreCredential(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/objectstore/credentials": `{
			"page": 1,
			"per_page": 20,
			"pages": 1,
			"items": [
			  {
				"id": "12345",
				"name": "test-objectstore-cred"
			  }
			]
		  }`,
	})
	defer server.Close()

	got, _ := client.FindObjectStoreCredential("test-objectstore-cred")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}
}

func TestFindObjectStoreCredentialLongName(t *testing.T) {
	// Credentials auto-created alongside an object store whose name exceeds
	// 30 characters get a generated name: the first 29 characters of the
	// object store name plus a hash/uid suffix. Searching by the original
	// full-length name must still find them.
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/objectstore/credentials": `{
			"page": 1,
			"per_page": 20,
			"pages": 1,
			"items": [
			  {
				"id": "12345",
				"name": "k1-project-prod-project-bp-st-d6ca-160390"
			  }
			]
		  }`,
	})
	defer server.Close()

	got, err := client.FindObjectStoreCredential("k1-project-prod-project-bp-ste2")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}
}

func TestNewObjectStoreCredential(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/objectstore/credentials": `{
			"id": "12345",
			"name": "test-objectstore-cred",
			"max_size_gb": 500
		}`,
	})
	defer server.Close()

	cfg := &CreateObjectStoreCredentialRequest{
		Name:      "test-objectstore-cred",
		MaxSizeGB: intPtr(500),
	}
	got, err := client.NewObjectStoreCredential(cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &ObjectStoreCredential{
		ID:        "12345",
		Name:      "test-objectstore-cred",
		MaxSizeGB: 500,
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestUpdateObjecStoreCredential(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/objectstore/credentials/12345": `{
			"id": "12345",
			"name": "test-objectstore-cred",
			"max_size_gb": 1000
		}`,
	})
	defer server.Close()

	cfg := &UpdateObjectStoreCredentialRequest{
		MaxSizeGB: intPtr(1000),
	}
	got, err := client.UpdateObjectStoreCredential("12345", cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &ObjectStoreCredential{
		ID:        "12345",
		Name:      "test-objectstore-cred",
		MaxSizeGB: 1000,
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteObjectStoreCredential(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/objectstore/credentials/12345": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteObjectStoreCredential("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func intPtr(i int) *int {
	return &i
}

func TestListObjectStoreCredentialsQuery(t *testing.T) {
	tests := []struct {
		name          string
		page, perPage int
		query         url.Values
	}{
		{name: "paged", page: 2, perPage: 10, query: url.Values{"page": {"2"}, "per_page": {"10"}}},
		{name: "no page", perPage: 10},
		{name: "no page size", page: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, apiCall{
				Method:   "GET",
				Path:     "/v2/objectstore/credentials",
				Query:    tt.query,
				Response: `{"page":2,"per_page":10,"pages":3,"items":[{"id":"cred-1","name":"backup","access_key_id":"AK1","secret_access_key_id":"SK1","max_size_gb":500,"suspended":true,"status":"ready"}]}`,
			})
			got, err := client.ListObjectStoreCredentials(tt.page, tt.perPage)
			if err != nil {
				t.Fatal(err)
			}
			want := &PaginatedObjectStoreCredentials{Page: 2, PerPage: 10, Pages: 3, Items: []ObjectStoreCredential{
				{ID: "cred-1", Name: "backup", AccessKeyID: "AK1", SecretAccessKeyID: "SK1", MaxSizeGB: 500, Suspended: true, Status: "ready"},
			}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestGetObjectStoreCredential(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/objectstore/credentials/cred-1",
		Response: `{"id":"cred-1","name":"backup","access_key_id":"AK1","secret_access_key_id":"SK1","status":"ready"}`,
	})
	got, err := client.GetObjectStoreCredential("cred-1")
	if err != nil {
		t.Fatal(err)
	}
	want := &ObjectStoreCredential{ID: "cred-1", Name: "backup", AccessKeyID: "AK1", SecretAccessKeyID: "SK1", Status: "ready"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestFindObjectStoreCredentialPaginates(t *testing.T) {
	client := newTestClient(t,
		apiCall{Method: "GET", Path: "/v2/objectstore/credentials", Query: pagedListQuery(1), Response: `{"page":1,"pages":2,"items":[{"id":"cred-1","name":"first"}]}`},
		apiCall{Method: "GET", Path: "/v2/objectstore/credentials", Query: pagedListQuery(2), Response: `{"page":2,"pages":2,"items":[{"id":"cred-2","name":"second"}]}`},
	)
	got, err := client.FindObjectStoreCredential("second")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "cred-2" {
		t.Errorf("got credential %q, want %q", got.ID, "cred-2")
	}
}

func TestFindObjectStoreCredentialMatching(t *testing.T) {
	list := `{"page":1,"pages":1,"items":[
		{"id":"cred-1111","name":"backup-eu","access_key_id":"AKEU"},
		{"id":"cred-2222","name":"backup-us","access_key_id":"AKUS"},
		{"id":"cred-3333","name":"backup","access_key_id":"AKMAIN"},
		{"id":"cred-4444","name":"backup-apac","access_key_id":"AKAPAC"}
	]}`
	tests := []struct {
		search  string
		wantID  string
		wantErr error
	}{
		{search: "cred-2222", wantID: "cred-2222"},
		{search: "backup", wantID: "cred-3333"},
		{search: "AKUS", wantID: "cred-2222"},
		{search: "MAIN", wantID: "cred-3333"},
		{search: "-eu", wantID: "cred-1111"},
		{search: "1111", wantID: "cred-1111"},
		{search: "backup-", wantErr: MultipleMatchesError},
		{search: "BACKUP", wantErr: ZeroMatchesError},
	}
	for _, tt := range tests {
		t.Run(tt.search, func(t *testing.T) {
			client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/objectstore/credentials", Query: pagedListQuery(1), Response: list})
			got, err := client.FindObjectStoreCredential(tt.search)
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
				t.Errorf("got credential %q, want %q", got.ID, tt.wantID)
			}
		})
	}
}

func TestNewObjectStoreCredentialRequest(t *testing.T) {
	accessKey, secretKey := "AK1", "SK1"
	client := newTestClient(t, apiCall{
		Method:   "POST",
		Path:     "/v2/objectstore/credentials",
		Body:     `{"name":"backup","access_key_id":"AK1","secret_access_key_id":"SK1","max_size_gb":500,"region":"LON1"}`,
		Response: `{"id":"cred-1","name":"backup","access_key_id":"AK1","secret_access_key_id":"SK1","max_size_gb":500,"status":"creating"}`,
	})
	got, err := client.NewObjectStoreCredential(&CreateObjectStoreCredentialRequest{
		Name: "backup", AccessKeyID: &accessKey, SecretAccessKeyID: &secretKey, MaxSizeGB: intPtr(500), Region: "LON1",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &ObjectStoreCredential{ID: "cred-1", Name: "backup", AccessKeyID: "AK1", SecretAccessKeyID: "SK1", MaxSizeGB: 500, Status: "creating"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestUpdateObjectStoreCredentialRequest(t *testing.T) {
	accessKey, secretKey := "AK2", "SK2"
	client := newTestClient(t, apiCall{
		Method:   "PUT",
		Path:     "/v2/objectstore/credentials/cred-1",
		Body:     `{"access_key_id":"AK2","secret_access_key_id":"SK2","max_size_gb":1000,"region":"LON1"}`,
		Response: `{"id":"cred-1","name":"backup","access_key_id":"AK2","secret_access_key_id":"SK2","max_size_gb":1000,"status":"ready"}`,
	})
	got, err := client.UpdateObjectStoreCredential("cred-1", &UpdateObjectStoreCredentialRequest{
		AccessKeyID: &accessKey, SecretAccessKeyID: &secretKey, MaxSizeGB: intPtr(1000), Region: "LON1",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &ObjectStoreCredential{ID: "cred-1", Name: "backup", AccessKeyID: "AK2", SecretAccessKeyID: "SK2", MaxSizeGB: 1000, Status: "ready"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDeleteObjectStoreCredentialRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "DELETE", Path: "/v2/objectstore/credentials/cred-1", Response: `{"result":"success"}`})
	got, err := client.DeleteObjectStoreCredential("cred-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Result != ResultSuccess {
		t.Errorf("got result %q, want %q", got.Result, ResultSuccess)
	}
}

func TestObjectStoreCredentialFailures(t *testing.T) {
	assertCallFailures(t, internalErrorV2Body, InternalServerError, []failingCall{
		{
			name: "ListObjectStoreCredentials",
			call: apiCall{Method: "GET", Path: "/v2/objectstore/credentials"},
			run:  func(c *Client) error { _, err := c.ListObjectStoreCredentials(0, 0); return err },
		},
		{
			name: "FindObjectStoreCredential",
			call: apiCall{Method: "GET", Path: "/v2/objectstore/credentials", Query: pagedListQuery(1)},
			run:  func(c *Client) error { _, err := c.FindObjectStoreCredential("backup"); return err },
		},
		{
			name: "GetObjectStoreCredential",
			call: apiCall{Method: "GET", Path: "/v2/objectstore/credentials/cred-1"},
			run:  func(c *Client) error { _, err := c.GetObjectStoreCredential("cred-1"); return err },
		},
		{
			name: "NewObjectStoreCredential",
			call: apiCall{Method: "POST", Path: "/v2/objectstore/credentials", Body: `{"name":"backup","access_key_id":null,"secret_access_key_id":null}`},
			run: func(c *Client) error {
				_, err := c.NewObjectStoreCredential(&CreateObjectStoreCredentialRequest{Name: "backup"})
				return err
			},
		},
		{
			name: "UpdateObjectStoreCredential",
			call: apiCall{Method: "PUT", Path: "/v2/objectstore/credentials/cred-1", Body: `{"access_key_id":null,"secret_access_key_id":null,"max_size_gb":1000}`},
			run: func(c *Client) error {
				_, err := c.UpdateObjectStoreCredential("cred-1", &UpdateObjectStoreCredentialRequest{MaxSizeGB: intPtr(1000)})
				return err
			},
		},
		{
			name: "DeleteObjectStoreCredential",
			call: apiCall{Method: "DELETE", Path: "/v2/objectstore/credentials/cred-1"},
			run:  func(c *Client) error { _, err := c.DeleteObjectStoreCredential("cred-1"); return err },
		},
	})
}
