package civogo

import (
	"errors"
	"reflect"
	"testing"
)

func TestListApplications(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/applications": `{"page":1,"per_page":20,"pages":1,"items":[{
		  "id": "69a23478-a89e-41d2-97b1-6f4c341cee70",
		  "name": "your-app-name",
		  "status": "ACTIVE",
		  "account_id": "12345",
		  "network_id": "34567",
		  "description": "this is a test app",
		  "process_info": [
			  	{
					"processType": "web",
					"processCount": 1
				  }],
			"domains": [
				"your-app-name.example.com"
			],
			"ssh_key_ids": [
				"12345"
			],
			"config": [
				{
					"name": "PORT",
					"value": "80"
				}]
				}]}`,
	})

	defer server.Close()
	got, err := client.ListApplications()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	// The SDK auto-paginates: the merged response always reports
	// Page=1, Pages=1, PerPage=len(Items) — see paginateAll in pagination.go.
	expected := &PaginatedApplications{
		Page:    1,
		PerPage: 1,
		Pages:   1,
		Items: []Application{
			{
				ID:          "69a23478-a89e-41d2-97b1-6f4c341cee70",
				Name:        "your-app-name",
				Status:      "ACTIVE",
				NetworkID:   "34567",
				Description: "this is a test app",
				ProcessInfo: []ProcessInfo{
					{
						ProcessType:  "web",
						ProcessCount: 1,
					},
				},
				Domains:   []string{"your-app-name.example.com"},
				SSHKeyIDs: []string{"12345"},
				Config: []EnvVar{
					{
						Name:  "PORT",
						Value: "80",
					},
				},
			},
		},
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestCreateApplication(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/applications": `{"name":"test-app"}`,
	})
	defer server.Close()

	cfg := &ApplicationConfig{
		Name:        "test-app",
		Description: "test app",
		SSHKeyIDs:   []string{"12345"},
		Size:        "small",
	}

	got, err := client.CreateApplication(cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.Name != "test-app" {
		t.Errorf("Expected %s, got %s", "test-app", got.Name)
	}
}

func TestDeleteApplication(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/applications/12345": `{"result":"success"}`,
	})
	defer server.Close()

	got, err := client.DeleteApplication("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.Result != "success" {
		t.Errorf("Expected %s, got %s", "success", got.Result)
	}
}

func TestListApplicationsPaginates(t *testing.T) {
	client := newTestClient(t,
		apiCall{Method: "GET", Path: "/v2/applications", Query: pagedListQuery(1), Response: `{"page":1,"per_page":100,"pages":2,"items":[{"id":"app-1","name":"web"}]}`},
		apiCall{Method: "GET", Path: "/v2/applications", Query: pagedListQuery(2), Response: `{"page":2,"per_page":100,"pages":2,"items":[{"id":"app-2","name":"worker"}]}`},
	)
	got, err := client.ListApplications()
	if err != nil {
		t.Fatal(err)
	}
	want := &PaginatedApplications{Page: 1, Pages: 1, PerPage: 2, Items: []Application{{ID: "app-1", Name: "web"}, {ID: "app-2", Name: "worker"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestGetApplication(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/applications/app-1",
		Response: `{"id":"app-1","name":"web","network_id":"net-1","image":"nginx","size":"small","status":"ready","domains":["web.example.com"],"config":[{"name":"PORT","value":"80"}]}`,
	})
	got, err := client.GetApplication("app-1")
	if err != nil {
		t.Fatal(err)
	}
	want := &Application{
		ID: "app-1", Name: "web", NetworkID: "net-1", Image: "nginx", Size: "small", Status: "ready",
		Domains: []string{"web.example.com"}, Config: []EnvVar{{Name: "PORT", Value: "80"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestNewApplicationConfig(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/networks", Response: `[{"id":"net-0","default":false},{"id":"net-1","default":true}]`})
	got, err := client.NewApplicationConfig()
	if err != nil {
		t.Fatal(err)
	}
	if got.Name == "" {
		t.Error("got an empty name, want a generated one")
	}
	want := &ApplicationConfig{Name: got.Name, NetworkID: "net-1", Size: "small", SSHKeyIDs: []string{}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestNewApplicationConfigWithoutDefaultNetwork(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/networks", Response: `[{"id":"net-0","default":false}]`})
	if _, err := client.NewApplicationConfig(); err == nil {
		t.Error("got no error without a default network")
	}
}

func TestFindApplication(t *testing.T) {
	list := `{"page":1,"per_page":100,"pages":1,"items":[
		{"id":"app-1111","name":"web-frontend"},
		{"id":"app-2222","name":"web-backend"},
		{"id":"app-3333","name":"web"},
		{"id":"app-4444","name":"web-worker"}
	]}`
	tests := []struct {
		search  string
		wantID  string
		wantErr error
	}{
		{search: "app-2222", wantID: "app-2222"},
		{search: "web", wantID: "app-3333"},
		{search: "front", wantID: "app-1111"},
		{search: "1111", wantID: "app-1111"},
		{search: "web-", wantErr: MultipleMatchesError},
		{search: "WEB", wantErr: ZeroMatchesError},
	}
	for _, tt := range tests {
		t.Run(tt.search, func(t *testing.T) {
			client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/applications", Query: pagedListQuery(1), Response: list})
			got, err := client.FindApplication(tt.search)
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
				t.Errorf("got application %q, want %q", got.ID, tt.wantID)
			}
		})
	}
}

func TestCreateApplicationRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "POST",
		Path:     "/v2/applications",
		Body:     `{"name":"web","network_id":"net-1","description":"site","size":"small","ssh_key_ids":["key-1"]}`,
		Response: `{"id":"app-1","name":"web","network_id":"net-1","description":"site","size":"small","status":"building"}`,
	})
	got, err := client.CreateApplication(&ApplicationConfig{Name: "web", NetworkID: "net-1", Description: "site", Size: "small", SSHKeyIDs: []string{"key-1"}})
	if err != nil {
		t.Fatal(err)
	}
	want := &Application{ID: "app-1", Name: "web", NetworkID: "net-1", Description: "site", Size: "small", Status: "building"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestUpdateApplication(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method: "PUT",
		Path:   "/v2/applications/app-1",
		Body: `{"name":"web","advanced":true,"image":"nginx:1","description":"site","process_info":[{"processType":"web","processCount":2}],
			"size":"medium","ssh_key_ids":["key-1"],"config":[{"name":"PORT","value":"80"}],"domains":["web.example.com"]}`,
		Response: `{"id":"app-1","name":"web","image":"nginx:1","size":"medium","process_info":[{"processType":"web","processCount":2}],"status":"ready"}`,
	})
	got, err := client.UpdateApplication("app-1", &UpdateApplicationRequest{
		Name:        "web",
		Advanced:    true,
		Image:       "nginx:1",
		Description: "site",
		ProcessInfo: []ProcessInfo{{ProcessType: "web", ProcessCount: 2}},
		Size:        "medium",
		SSHKeyIDs:   []string{"key-1"},
		Config:      []EnvVar{{Name: "PORT", Value: "80"}},
		Domains:     []string{"web.example.com"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &Application{ID: "app-1", Name: "web", Image: "nginx:1", Size: "medium", ProcessInfo: []ProcessInfo{{ProcessType: "web", ProcessCount: 2}}, Status: "ready"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDeleteApplicationRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "DELETE", Path: "/v2/applications/app-1", Response: `{"result":"success"}`})
	got, err := client.DeleteApplication("app-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Result != ResultSuccess {
		t.Errorf("got result %q, want %q", got.Result, ResultSuccess)
	}
}

func TestGetApplicationLogAuth(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/applications/app-1/log_auth", Response: "token-123"})
	got, err := client.GetApplicationLogAuth("app-1")
	if err != nil {
		t.Fatal(err)
	}
	if got != "token-123" {
		t.Errorf("got %q, want %q", got, "token-123")
	}
}

func TestApplicationFailures(t *testing.T) {
	assertCallFailures(t, internalErrorV2Body, InternalServerError, []failingCall{
		{
			name: "ListApplications",
			call: apiCall{Method: "GET", Path: "/v2/applications", Query: pagedListQuery(1)},
			run:  func(c *Client) error { _, err := c.ListApplications(); return err },
		},
		{
			name: "FindApplication",
			call: apiCall{Method: "GET", Path: "/v2/applications", Query: pagedListQuery(1)},
			run:  func(c *Client) error { _, err := c.FindApplication("web"); return err },
		},
		{
			name: "GetApplication",
			call: apiCall{Method: "GET", Path: "/v2/applications/app-1"},
			run:  func(c *Client) error { _, err := c.GetApplication("app-1"); return err },
		},
		{
			name: "NewApplicationConfig",
			call: apiCall{Method: "GET", Path: "/v2/networks"},
			run:  func(c *Client) error { _, err := c.NewApplicationConfig(); return err },
		},
		{
			name: "CreateApplication",
			call: apiCall{Method: "POST", Path: "/v2/applications", Body: `{"name":"web","network_id":"net-1","description":"","size":""}`},
			run: func(c *Client) error {
				_, err := c.CreateApplication(&ApplicationConfig{Name: "web", NetworkID: "net-1"})
				return err
			},
		},
		{
			name: "UpdateApplication",
			call: apiCall{
				Method: "PUT",
				Path:   "/v2/applications/app-1",
				Body:   `{"name":"web","advanced":false,"image":"","description":"","process_info":null,"size":"","ssh_key_ids":null,"config":null,"domains":null}`,
			},
			run: func(c *Client) error {
				_, err := c.UpdateApplication("app-1", &UpdateApplicationRequest{Name: "web"})
				return err
			},
		},
		{
			name: "DeleteApplication",
			call: apiCall{Method: "DELETE", Path: "/v2/applications/app-1"},
			run:  func(c *Client) error { _, err := c.DeleteApplication("app-1"); return err },
		},
		{
			name:        "GetApplicationLogAuth",
			call:        apiCall{Method: "GET", Path: "/v2/applications/app-1/log_auth"},
			run:         func(c *Client) error { _, err := c.GetApplicationLogAuth("app-1"); return err },
			ignoresBody: true,
		},
	})
}
