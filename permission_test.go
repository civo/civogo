package civogo

import (
	"reflect"
	"testing"
)

func TestListPermissions(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/permissions": `[{"name":"instance.create","description":"Create Compute instances"},{"name":"billing.update","description":"Update billing details"}]`,
	})
	defer server.Close()

	got, err := client.ListPermissions()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got[0].Name != "instance.create" {
		t.Errorf("Expected %s, got %s", "instance.create", got[0].Name)
	}
	if got[0].Description != "Create Compute instances" {
		t.Errorf("Expected %s, got %s", "Create Compute instances", got[0].Description)
	}
}

func TestListPermissionsRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/permissions",
		Response: `[{"code":"*.*","name":"Owner","description":"Full access"},{"code":"instance.read"}]`,
	})

	got, err := client.ListPermissions()
	if err != nil {
		t.Fatal(err)
	}
	want := []Permission{{Code: "*.*", Name: "Owner", Description: "Full access"}, {Code: "instance.read"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListPermissionsErrors(t *testing.T) {
	checkMethodErrors(t, []methodErrorCase{{
		name: "ListPermissions",
		call: apiCall{Method: "GET", Path: "/v2/permissions"},
		run:  func(c *Client) error { _, err := c.ListPermissions(); return err },
	}})
}
