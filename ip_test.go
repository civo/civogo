package civogo

import (
	"net/url"
	"reflect"
	"testing"
)

func TestListIPs(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/ips": `{
			"page": 1,
			"per_page": 20,
			"pages": 1,
			"items": [
			  {
				"id": "7bb2c574-7b34-4de4-9111-4ac2b5653efa",
				"name": "test-ip",
				"ip": "127.0.0.1"
			  }
			]
		  }`,
	})
	defer server.Close()

	got, err := client.ListIPs()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	// The SDK auto-paginates: the merged response always reports
	// Page=1, Pages=1, PerPage=len(Items) — see paginateAll in pagination.go.
	expected := &PaginatedIPs{
		Page:    1,
		PerPage: 1,
		Pages:   1,
		Items: []IP{
			{
				ID:   "7bb2c574-7b34-4de4-9111-4ac2b5653efa",
				Name: "test-ip",
				IP:   "127.0.0.1",
			},
		},
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestFindIP(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/ips": `{
			"page": 1,
			"per_page": 20,
			"pages": 1,
			"items": [
			  {
				"id": "7bb2c574-7b34-4de4-9111-4ac2b5653efa",
				"name": "test-ip",
				"ip": "127.0.0.1"
			  }
			]
		  }`,
	})
	defer server.Close()

	got, _ := client.FindIP("7bb2c574")
	if got.ID != "7bb2c574-7b34-4de4-9111-4ac2b5653efa" {
		t.Errorf("Expected %s, got %s", "16549d23-1957-4dea-a3d5-6282d19a4c00", got.ID)
	}

	got, _ = client.FindIP("127.0.0.1")
	if got.ID != "7bb2c574-7b34-4de4-9111-4ac2b5653efa" {
		t.Errorf("Expected %s, got %s", "b421b075-ff18-48b4-a092-604bca968f49", got.ID)
	}

	_, err := client.FindIP("missing")
	if err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected %s, got %s", "unable to find missing, zero matches", err.Error())
	}
}

func TestCreateIP(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/ips": `{
			"id": "56dca3ae-ea3f-480f-9b25-abf90b439729",
			"name": "test-ip"		
		}`,
	})
	defer server.Close()

	cfg := &CreateIPRequest{
		Name: "test-ip",
	}
	got, err := client.NewIP(cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &IP{
		ID:   "56dca3ae-ea3f-480f-9b25-abf90b439729",
		Name: "test-ip",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestUpdateIP(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/ips/a1bd123c-b7e2-4d4f-9fda-7940c7e06b38": `{
			"id": "a1bd123c-b7e2-4d4f-9fda-7940c7e06b38",
			"name": "test-ip-updated"
		}`,
	})
	defer server.Close()

	cfg := &UpdateIPRequest{
		Name: "test-ip-updated",
	}
	got, err := client.UpdateIP("a1bd123c-b7e2-4d4f-9fda-7940c7e06b38", cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &IP{
		ID:   "a1bd123c-b7e2-4d4f-9fda-7940c7e06b38",
		Name: "test-ip-updated",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteIP(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/ips/12345": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteIP("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestAssignIP(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/ips/12345/actions": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.AssignIP("12345", "234567", "instance", "TEST")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestUnAssignIP(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/ips/12345/actions": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.UnassignIP("12345", "TEST")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

const netIPJSON = `{"id":"ip-1","name":"web-ip","ip":"74.220.1.1","assigned_to":{"id":"inst-1","type":"instance","name":"web"}}`

var netIP = IP{
	ID:         "ip-1",
	Name:       "web-ip",
	IP:         "74.220.1.1",
	AssignedTo: AssignedTo{ID: "inst-1", Type: "instance", Name: "web"},
}

// netPageQuery is the query ListIPs and ListVPCIPs send for a page.
func netPageQuery(page string) url.Values {
	return url.Values{"page": {page}, "per_page": {"100"}}
}

const netFindIPsJSON = `{"page":1,"per_page":100,"pages":1,"items":[
	{"id":"net-aaa111","name":"web-frontend","ip":"74.220.1.10"},
	{"id":"net-bbb222","name":"web","ip":"74.220.1.20"},
	{"id":"net-ccc333","name":"db","ip":"74.220.2.30"},
	{"id":"net-ddd444","name":"web-backend","ip":"74.220.1.40"}
]}`

var netFindIPCases = append([]netFindCase{
	{search: "74.220.2.30", wantID: "net-ccc333"},
	{search: "220.2.", wantID: "net-ccc333"},
	{search: "74.220.1.", wantErr: MultipleMatchesError},
}, netFindByIDOrName...)

func TestIPRequests(t *testing.T) {
	ip := netIP
	runNetCases(t, []netCase{
		{
			name:  "ListIPs",
			calls: []apiCall{{Method: "GET", Path: "/v2/ips", Query: netPageQuery("1"), Response: `{"page":1,"per_page":100,"pages":1,"items":[` + netIPJSON + `]}`}},
			run:   func(c *Client) (any, error) { return c.ListIPs() },
			want:  &PaginatedIPs{Page: 1, PerPage: 1, Pages: 1, Items: []IP{ip}},
		},
		{
			name: "ListIPs across pages",
			calls: []apiCall{
				{Method: "GET", Path: "/v2/ips", Query: netPageQuery("1"), Response: `{"page":1,"per_page":100,"pages":2,"items":[` + netIPJSON + `]}`},
				{Method: "GET", Path: "/v2/ips", Query: netPageQuery("2"), Response: `{"page":2,"per_page":100,"pages":2,"items":[{"id":"ip-2","ip":"74.220.1.2"}]}`},
			},
			run:  func(c *Client) (any, error) { return c.ListIPs() },
			want: &PaginatedIPs{Page: 1, PerPage: 2, Pages: 1, Items: []IP{ip, {ID: "ip-2", IP: "74.220.1.2"}}},
		},
		{
			name:  "GetIP",
			calls: []apiCall{{Method: "GET", Path: "/v2/ips/ip-1", Response: netIPJSON}},
			run:   func(c *Client) (any, error) { return c.GetIP("ip-1") },
			want:  &ip,
		},
		{
			name:  "FindIP",
			calls: []apiCall{{Method: "GET", Path: "/v2/ips", Query: netPageQuery("1"), Response: `{"page":1,"per_page":100,"pages":1,"items":[` + netIPJSON + `]}`}},
			run:   func(c *Client) (any, error) { return c.FindIP("74.220.1.1") },
			want:  &ip,
		},
		{
			name:  "NewIP",
			calls: []apiCall{{Method: "POST", Path: "/v2/ips", Body: `{"name":"web-ip","region":"TEST"}`, Response: netIPJSON}},
			run:   func(c *Client) (any, error) { return c.NewIP(&CreateIPRequest{Name: "web-ip", Region: "TEST"}) },
			want:  &ip,
		},
		{
			name:  "UpdateIP",
			calls: []apiCall{{Method: "PUT", Path: "/v2/ips/ip-1", Body: `{"name":"web-ip","region":"TEST"}`, Response: netIPJSON}},
			run: func(c *Client) (any, error) {
				return c.UpdateIP("ip-1", &UpdateIPRequest{Name: "web-ip", Region: "TEST"})
			},
			want: &ip,
		},
		{
			name: "AssignIP",
			calls: []apiCall{{
				Method:   "POST",
				Path:     "/v2/ips/ip-1/actions",
				Body:     `{"action":"assign","assign_to_id":"inst-1","assign_to_type":"instance","region":"TEST"}`,
				Response: `{"result":"success"}`,
			}},
			run:  func(c *Client) (any, error) { return c.AssignIP("ip-1", "inst-1", "instance", "TEST") },
			want: netSuccess,
		},
		{
			name: "UnassignIP",
			calls: []apiCall{{
				Method:   "POST",
				Path:     "/v2/ips/ip-1/actions",
				Body:     `{"action":"unassign","assign_to_id":"","assign_to_type":"","region":"TEST"}`,
				Response: `{"result":"success"}`,
			}},
			run:  func(c *Client) (any, error) { return c.UnassignIP("ip-1", "TEST") },
			want: netSuccess,
		},
		{
			name:  "DeleteIP",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/ips/ip-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteIP("ip-1") },
			want:  netSuccess,
		},
	})
}

func TestAssignIPRequiresResource(t *testing.T) {
	tests := []struct {
		name, resourceID, resourceType string
	}{
		{name: "no resource ID", resourceType: "instance"},
		{name: "no resource type", resourceID: "inst-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t)
			if _, err := client.AssignIP("ip-1", tt.resourceID, tt.resourceType, "TEST"); err == nil {
				t.Error("got nil error")
			}
		})
	}
}

func TestFindIPMatching(t *testing.T) {
	list := apiCall{Method: "GET", Path: "/v2/ips", Query: netPageQuery("1"), Response: netFindIPsJSON}
	runNetFindCases(t, list, func(c *Client, search string) (string, error) {
		ip, err := c.FindIP(search)
		if err != nil {
			return "", err
		}
		return ip.ID, nil
	}, netFindIPCases)
}
