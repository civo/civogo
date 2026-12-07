package civogo

import (
	"errors"
	"testing"
)

func TestListRegions(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/regions": `[{"code":"NYC1","name":"New York 1","type":"civostack","out_of_capacity":false,"country":"us","country_name":"United States","features":{"iaas":false,"kubernetes":true}},{"code":"SVG1","name":"Stevenage 1","default":true,"type":"openstack","out_of_capacity":true,"country":"uk","country_name":"United Kingdom","features":{"iaas":true,"kubernetes":true}}]`,
	})
	defer server.Close()

	got, err := client.ListRegions()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got[0].Code != "NYC1" {
		t.Errorf("Expected %s, got %s", "NYC1", got[0].Code)
	}
	if got[0].Name != "New York 1" {
		t.Errorf("Expected %s, got %s", "New York 1", got[0].Name)
	}
}

func TestFindRegions(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/regions": `[{"code":"NYC1","name":"New York 1","type":"civostack","out_of_capacity":false,"country":"us","country_name":"United States","features":{"iaas":false,"kubernetes":true}},{"code":"SVG1","name":"Stevenage 1","default":true,"type":"openstack","out_of_capacity":true,"country":"uk","country_name":"United Kingdom","features":{"iaas":true,"kubernetes":true}}]`,
	})
	defer server.Close()

	got, err := client.FindRegion("nyc1")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.Code != "NYC1" {
		t.Errorf("Expected %s, got %s", "NYC1", got.Code)
	}
	if got.Name != "New York 1" {
		t.Errorf("Expected %s, got %s", "New York 1", got.Name)
	}
}

func TestCreateRegion(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/regions": `{
			"code": "TEST1",
			"country_iso_code": "US",
			"private": false,
			"account_ids": [],
			"kubeconfig": "",
			"compute_soft_deletion_hours": 24,
			"features": {
				"iaas": true,
				"kubernetes": true,
				"object_store": false,
				"loadbalancer": false,
				"dbaas": false,
				"volume": true,
				"paas": false,
				"public_ip_node_pools": false
			}
		}`,
	})
	defer server.Close()

	createRegionRequest := &CreateRegionRequest{
		Code:           "TEST1",
		CountryISOCode: "US",
		Private:        false,
		AccountIDs:     []string{},
		Kubeconfig:     "",
		// ComputeSoftDeletionHours: utils.IntPtr(24),
		Features: map[string]bool{
			"iaas":                 true,
			"kubernetes":           true,
			"object_store":         false,
			"loadbalancer":         false,
			"dbaas":                false,
			"volume":               true,
			"paas":                 false,
			"public_ip_node_pools": false,
		},
	}

	got, err := client.CreateRegion(createRegionRequest)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	if got.Code != "TEST1" {
		t.Errorf("Expected %s, got %s", "TEST1", got.Code)
	}

}

func TestConnectRegion(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/regions/connect": `{code: "TEST1"}`,
	})
	defer server.Close()

	connectRegionRequest := &ConnectRegionRequest{
		Code: "TEST1",
	}

	err := client.ConnectRegion(connectRegionRequest)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
	}
}

func TestDisconnectRegion(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/regions/disconnect": `{code: "TEST1"}`,
	})
	defer server.Close()

	disconnectRegionRequest := &DisconnectRegionRequest{
		Code: "TEST1",
	}

	err := client.DisconnectRegion(disconnectRegionRequest)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
	}
}

const regionsJSON = `[
	{"code":"LON1","name":"London 1","type":"civostack","out_of_capacity":false,"country":"uk","country_name":"United Kingdom","features":{"iaas":true,"kubernetes":true,"object_store":true,"loadbalancer":true,"gpu":false,"dbaas":true,"volume":true,"paas":false,"public_ip_node_pools":true},"default":true},
	{"code":"NYC1","name":"New York 1","type":"civostack","out_of_capacity":true,"country":"us","country_name":"United States","features":{"kubernetes":true},"default":false},
	{"code":"FRA1","name":"Frankfurt 1","type":"civostack","country":"de","country_name":"Germany","default":false}
]`

func TestListRegionsRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/regions", Response: regionsJSON})

	got, err := client.ListRegions()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d regions, want 3", len(got))
	}
	want := Region{
		Code:        "LON1",
		Name:        "London 1",
		Type:        "civostack",
		Country:     "uk",
		CountryName: "United Kingdom",
		Features: Feature{
			Iaas: true, Kubernetes: true, ObjectStore: true, LoadBalancer: true,
			DBaaS: true, Volume: true, PublicIPNodePools: true,
		},
		Default: true,
	}
	if got[0] != want {
		t.Errorf("got %+v, want %+v", got[0], want)
	}
	if !got[1].OutOfCapacity || got[1].Code != "NYC1" {
		t.Errorf("got %+v, want NYC1 out of capacity", got[1])
	}
}

func TestFindRegionMatching(t *testing.T) {
	tests := []struct {
		name    string
		search  string
		want    string
		wantErr error
	}{
		{"exact code, any case", "nyc1", "NYC1", nil},
		{"exact name", "frankfurt 1", "FRA1", nil},
		{"single partial match", "york", "NYC1", nil},
		{"multiple partial matches", "1", "", MultipleMatchesError},
		{"no match", "sydney", "", ZeroMatchesError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/regions", Response: regionsJSON})
			got, err := client.FindRegion(tt.search)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) || got != nil {
					t.Errorf("got %v, %v, want %v", got, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Code != tt.want {
				t.Errorf("got %s, want %s", got.Code, tt.want)
			}
		})
	}
}

func TestFindRegionExactAmongPartials(t *testing.T) {
	// "LON1" is an exact code match, while "LON10" and "LON11" only contain it.
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/regions", Response: `[{"code":"LON10"},{"code":"LON1"},{"code":"LON11"}]`})
	got, err := client.FindRegion("lon1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Code != "LON1" {
		t.Errorf("got %s, want LON1", got.Code)
	}
}

func TestGetDefaultRegion(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/regions", Response: regionsJSON})
	got, err := client.GetDefaultRegion()
	if err != nil {
		t.Fatal(err)
	}
	if got.Code != "LON1" {
		t.Errorf("got %s, want LON1", got.Code)
	}
}

func TestGetDefaultRegionNone(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/regions", Response: `[{"code":"NYC1"}]`})
	got, err := client.GetDefaultRegion()
	if err == nil || err.Error() != "no default region found" || got != nil {
		t.Errorf("got %v, %v, want no default region error", got, err)
	}
}

func TestCreateRegionRequest(t *testing.T) {
	hours := 48
	client := newTestClient(t, apiCall{
		Method:   "POST",
		Path:     "/v2/regions",
		Body:     `{"code":"PRIV1","country_iso_code":"GB","private":true,"account_ids":["acc-1"],"kubeconfig":"apiVersion: v1","compute_soft_deletion_hours":48,"features":{"kubernetes":true}}`,
		Response: `{"code":"PRIV1","name":"Private 1","country":"gb","features":{"kubernetes":true}}`,
	})

	got, err := client.CreateRegion(&CreateRegionRequest{
		Code:                     "PRIV1",
		CountryISOCode:           "GB",
		Private:                  true,
		AccountIDs:               []string{"acc-1"},
		Kubeconfig:               "apiVersion: v1",
		ComputeSoftDeletionHours: &hours,
		Features:                 map[string]bool{"kubernetes": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Code != "PRIV1" || got.Name != "Private 1" || got.Country != "gb" || !got.Features.Kubernetes {
		t.Errorf("got %+v", got)
	}
}

func TestConnectAndDisconnectRegionRequests(t *testing.T) {
	client := newTestClient(t,
		apiCall{Method: "POST", Path: "/v2/regions/connect", Body: `{"code":"PRIV1"}`, Response: `{"result":"success"}`},
		apiCall{Method: "POST", Path: "/v2/regions/disconnect", Body: `{"code":"PRIV1"}`, Response: `{"result":"success"}`},
	)
	if err := client.ConnectRegion(&ConnectRegionRequest{Code: "PRIV1"}); err != nil {
		t.Fatal(err)
	}
	if err := client.DisconnectRegion(&DisconnectRegionRequest{Code: "PRIV1"}); err != nil {
		t.Fatal(err)
	}
}

func TestRegionErrors(t *testing.T) {
	list := apiCall{Method: "GET", Path: "/v2/regions"}
	checkMethodErrors(t, []methodErrorCase{
		{name: "ListRegions", call: list, run: func(c *Client) error { _, err := c.ListRegions(); return err }},
		{name: "FindRegion", call: list, run: func(c *Client) error { _, err := c.FindRegion("lon1"); return err }},
		{name: "GetDefaultRegion", call: list, run: func(c *Client) error { _, err := c.GetDefaultRegion(); return err }},
		{
			name: "CreateRegion",
			call: apiCall{Method: "POST", Path: "/v2/regions", Body: `{"code":"PRIV1","country_iso_code":"","kubeconfig":"","compute_soft_deletion_hours":null,"features":null}`},
			run:  func(c *Client) error { _, err := c.CreateRegion(&CreateRegionRequest{Code: "PRIV1"}); return err },
		},
		{
			name:   "ConnectRegion",
			call:   apiCall{Method: "POST", Path: "/v2/regions/connect", Body: `{"code":"PRIV1"}`},
			run:    func(c *Client) error { return c.ConnectRegion(&ConnectRegionRequest{Code: "PRIV1"}) },
			noBody: true,
		},
		{
			name:   "DisconnectRegion",
			call:   apiCall{Method: "POST", Path: "/v2/regions/disconnect", Body: `{"code":"PRIV1"}`},
			run:    func(c *Client) error { return c.DisconnectRegion(&DisconnectRegionRequest{Code: "PRIV1"}) },
			noBody: true,
		},
	})
}
