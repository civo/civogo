package civogo

import (
	"reflect"
	"testing"
	"time"
)

func TestListRoles(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/roles": `[{"id":"12345","name":"admin","permissions":"*.*","built_in":true}]`,
	})
	defer server.Close()

	got, err := client.ListRoles()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got[0].ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got[0].ID)
	}
	if got[0].Name != "admin" {
		t.Errorf("Expected %s, got %s", "admin", got[0].Name)
	}
	if got[0].Permissions != "*.*" {
		t.Errorf("Expected %s, got %s", "*.*", got[0].Permissions)
	}
	if got[0].BuiltIn != true {
		t.Errorf("Expected %t, got %t", true, got[0].BuiltIn)
	}
}

func TestCreateRole(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/roles": `{"id":"12345","name":"Org Admin","permissions":"organisation.*","built_in":false}`,
	})
	defer server.Close()

	got, err := client.CreateRole("Org Admin", "organisation.*")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}
	if got.Name != "Org Admin" {
		t.Errorf("Expected %s, got %s", "admin", got.Name)
	}
	if got.Permissions != "organisation.*" {
		t.Errorf("Expected %s, got %s", "*.*", got.Permissions)
	}
	if got.BuiltIn != false {
		t.Errorf("Expected %t, got %t", false, got.BuiltIn)
	}
}

func TestDeleteRole(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/roles/12345": `{"result":"success"}`,
	})
	defer server.Close()

	got, err := client.DeleteRole("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.Result != "success" {
		t.Errorf("Expected %s, got %s", "success", got.Result)
	}
}

func TestListRolesRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/roles",
		Response: `[{"id":"role-1","name":"Owner","permissions":"*.*","built_in":true,"created_at":"2023-01-01T00:00:00Z","updated_at":"2023-01-02T00:00:00Z"}]`,
	})

	got, err := client.ListRoles()
	if err != nil {
		t.Fatal(err)
	}
	want := []Role{{
		ID:          "role-1",
		Name:        "Owner",
		Permissions: "*.*",
		BuiltIn:     true,
		CreatedAt:   time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC),
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestCreateRoleRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "POST",
		Path:     "/v2/roles",
		Body:     `{"name":"Readers","permissions":"instance.read,volume.read"}`,
		Response: `{"id":"role-2","name":"Readers","permissions":"instance.read,volume.read"}`,
	})

	got, err := client.CreateRole("Readers", "instance.read,volume.read")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "role-2" || got.Name != "Readers" || got.Permissions != "instance.read,volume.read" || got.BuiltIn {
		t.Errorf("got %+v", got)
	}
}

func TestDeleteRoleRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "DELETE", Path: "/v2/roles/role-2", Response: `{"result":"success"}`})

	got, err := client.DeleteRole("role-2")
	if err != nil {
		t.Fatal(err)
	}
	if got.Result != ResultSuccess {
		t.Errorf("got result %q, want success", got.Result)
	}
}

func TestRoleErrors(t *testing.T) {
	checkMethodErrors(t, []methodErrorCase{
		{
			name: "ListRoles",
			call: apiCall{Method: "GET", Path: "/v2/roles"},
			run:  func(c *Client) error { _, err := c.ListRoles(); return err },
		},
		{
			name: "CreateRole",
			call: apiCall{Method: "POST", Path: "/v2/roles", Body: `{"name":"Readers","permissions":"instance.read"}`},
			run:  func(c *Client) error { _, err := c.CreateRole("Readers", "instance.read"); return err },
		},
		{
			name: "DeleteRole",
			call: apiCall{Method: "DELETE", Path: "/v2/roles/role-2"},
			run:  func(c *Client) error { _, err := c.DeleteRole("role-2"); return err },
		},
	})
}
