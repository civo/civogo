package civogo

import (
	"errors"
	"net/http"
	"reflect"
	"testing"
)

// netCase is one client method call against a strict stub API. When calls
// holds a single request, runNetCases also checks that an API error and a
// malformed response body are both returned as errors.
type netCase struct {
	name  string
	calls []apiCall
	run   func(c *Client) (any, error)
	want  any
	// ignoresBody marks methods that never decode the response.
	ignoresBody bool
}

func runNetCases(t *testing.T, cases []netCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.run(newTestClient(t, tc.calls...))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %#v\nwant %#v", got, tc.want)
			}
		})
		if len(tc.calls) != 1 {
			continue
		}
		t.Run(tc.name+"/api error", func(t *testing.T) {
			call := tc.calls[0]
			call.Status = http.StatusInternalServerError
			call.Response = `{"status":500,"reason":"internal error"}`
			if _, err := tc.run(newTestClient(t, call)); !errors.Is(err, InternalServerError) {
				t.Errorf("got error %v, want %v", err, InternalServerError)
			}
		})
		if tc.ignoresBody {
			continue
		}
		t.Run(tc.name+"/malformed response", func(t *testing.T) {
			call := tc.calls[0]
			call.Response = `{`
			if _, err := tc.run(newTestClient(t, call)); err == nil {
				t.Error("got nil error for a malformed response")
			}
		})
	}
}

// netFindCase is one search against a fixed list response.
type netFindCase struct {
	search  string
	wantID  string
	wantErr error
}

func runNetFindCases(t *testing.T, list apiCall, find func(c *Client, search string) (string, error), cases []netFindCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.search, func(t *testing.T) {
			id, err := find(newTestClient(t, list), tc.search)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("got error %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if id != tc.wantID {
				t.Errorf("found %q, want %q", id, tc.wantID)
			}
		})
	}
}

// netFindByIDOrName covers Find* methods matching on id and name. The list
// response must hold ids net-aaa111 "web-frontend", net-bbb222 "web",
// net-ccc333 "db" and net-ddd444 "web-backend", in that order, so the exact
// match for "web" sits between two partial ones.
var netFindByIDOrName = []netFindCase{
	{search: "net-bbb222", wantID: "net-bbb222"},
	{search: "web", wantID: "net-bbb222"},
	{search: "front", wantID: "net-aaa111"},
	{search: "ccc", wantID: "net-ccc333"},
	{search: "net-", wantErr: MultipleMatchesError},
	{search: "we", wantErr: MultipleMatchesError},
	{search: "missing", wantErr: ZeroMatchesError},
}

func TestGetDefaultNetwork(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/networks": `[{"id": "12345", "default": true, "name": "Default Network", "status": "Active"}]`,
	})
	defer server.Close()

	got, err := client.GetDefaultNetwork()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}
	if got.Status != "Active" {
		t.Errorf("Expected %s, got %s", "Active", got.Status)
	}
}

func TestGetNetwork(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/networks/12345": `{"id": "12345", "name": "test-network"}`,
	})
	defer server.Close()

	got, err := client.GetNetwork("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}
	if got.Name != "test-network" {
		t.Errorf("Expected %s, got %s", "test-network", got.Name)
	}
}

func TestNewNetwork(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/networks": `{
			"id": "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
			"label": "private-net",
			"result": "success"
		}`,
	})
	defer server.Close()

	got, err := client.NewNetwork("private-net")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &NetworkResult{
		ID:     "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
		Label:  "private-net",
		Result: "success",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestCreateNetwork(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/networks": `{
			"id": "41e4b4f5-5be0-4ac1-8c62-7e58f14f9155",
			"result": "success",
			"label": "private-net"
		}`,
	})
	defer server.Close()

	configs := NetworkConfig{
		Label: "private-net",
	}
	got, err := client.CreateNetwork(configs)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &NetworkResult{
		ID:     "41e4b4f5-5be0-4ac1-8c62-7e58f14f9155",
		Label:  "private-net",
		Result: "success",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestCreateNetworkWithVLAN(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/networks": `{
			"id": "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
			"label": "private-net",
			"result": "success",
			"vlan_connect": {
				"vlan_id": 1,
				"hardware_addr": "ETH0",
				"cidr_v4": "10.0.0.0/24",
				"gateway_ipv4": "10.0.0.4",
				"allocation_pool_v4_start": "10.0.0.0",
				"allocation_pool_v4_end": "10.0.0.11"
			}
		}`,
	})
	defer server.Close()

	vlanConnectConfig := VLANConnectConfig{
		VlanID:                1,
		PhysicalInterface:     "ETH0",
		CIDRv4:                "10.0.0.0/24",
		GatewayIPv4:           "10.0.0.4",
		AllocationPoolV4Start: "10.0.0.0",
		AllocationPoolV4End:   "10.0.0.11",
	}

	nc := NetworkConfig{
		Label:      "private-net",
		VLanConfig: &vlanConnectConfig,
	}

	got, err := client.CreateNetwork(nc)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &NetworkResult{
		ID:     "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
		Label:  "private-net",
		Result: "success",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestListNetworks(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/networks": `[{
			"id": "12345",
			"name": "my-net",
			"default": false,
			"cidr": "0.0.0.0/0",
			"label": "development",
			"status": "Deleting"
		  }]`,
	})
	defer server.Close()
	got, err := client.ListNetworks()

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := []Network{{ID: "12345", Name: "my-net", Default: false, CIDR: "0.0.0.0/0", Label: "development", Status: "Deleting"}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestFindNetwork(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/networks": `[
			{
				"id": "12345",
				"name": "my-net",
				"region": "lon1",
				"default": false,
				"cidr": "0.0.0.0/0",
				"label": "development"
			},
			{
				"id": "67890",
				"name": "other-net",
				"region": "lon1",
				"default": false,
				"cidr": "0.0.0.0/0",
				"label": "production"
			}
			]`,
	})
	defer server.Close()

	got, _ := client.FindNetwork("34")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindNetwork("89")
	if got.ID != "67890" {
		t.Errorf("Expected %s, got %s", "67890", got.ID)
	}

	got, _ = client.FindNetwork("my")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindNetwork("other")
	if got.ID != "67890" {
		t.Errorf("Expected %s, got %s", "67890", got.ID)
	}

	got, _ = client.FindNetwork("production")
	if got.ID != "67890" {
		t.Errorf("Expected %s, got %s", "67890", got.ID)
	}

	_, err := client.FindNetwork("net")
	if err.Error() != "MultipleMatchesError: unable to find net because there were multiple matches" {
		t.Errorf("Expected %s, got %s", "unable to find net because there were multiple matches", err.Error())
	}

	_, err = client.FindNetwork("missing")
	if err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected %s, got %s", "ZeroMatchesError: unable to find missing, zero matches", err.Error())
	}
}

func TestRenameNetwork(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/networks/76cc107f-fbef-4e2b-b97f-f5d34f4075d3": `{
			"id": "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
			"label": "private-net",
			"result": "success"
		}`,
	})
	defer server.Close()

	got, err := client.RenameNetwork("private-net", "76cc107f-fbef-4e2b-b97f-f5d34f4075d3")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &NetworkResult{
		ID:     "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
		Label:  "private-net",
		Result: "success",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteNetwork(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/networks/12345": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteNetwork("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestGetSubnet(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/networks/12345/subnets/6789": `{"network_id": "12345", "subnetID": "6789", "name": "test-subnet"}`,
	})
	defer server.Close()

	got, err := client.GetSubnet("12345", "6789")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.Name != "test-subnet" {
		t.Errorf("Expected %s, got %s", "test-subnet", got.Name)
	}
}

func TestFindSubnet(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/networks/12345/subnets": `[
			{
				"id": "6789",
				"name": "test-subnet",
				"network_id": "12345"
			},
			{
				"id": "67890",
				"name": "test-subnet-2",
				"network_id": "12345"
			}
			]`,
	})
	defer server.Close()

	got, _ := client.FindSubnet("6789", "12345")
	if got.ID != "6789" {
		t.Errorf("Expected %s, got %s", "6789", got.ID)
	}

	got, _ = client.FindSubnet("test-subnet-2", "12345")
	if got.ID != "67890" {
		t.Errorf("Expected %s, got %s", "67890", got.ID)
	}
}

func TestCreateSubnet(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/networks/12345/subnets": `{"id": "76cc107f-fbef-4e2b-b97f-f5d34f4075d3","network_id": "12345","name": "test-subnet","status": "success"}`,
	})
	defer server.Close()

	subnet := SubnetConfig{
		Name: "test-subnet",
	}

	got, err := client.CreateSubnet("12345", subnet)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &Subnet{
		ID:        "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
		Name:      "test-subnet",
		NetworkID: "12345",
		Status:    "success",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestListSubnets(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/networks/12345/subnets": `[{
			"id": "6789",
			"name": "test-subnet",
			"network_id": "12345",
			"label": "test-subnet"
		  }]`,
	})
	defer server.Close()
	got, err := client.ListSubnets("12345")

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := []Subnet{{ID: "6789", Name: "test-subnet", NetworkID: "12345"}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteSubnet(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/networks/12345/subnets/6789": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteSubnet("12345", "6789")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

const netNetworkJSON = `{
	"id": "net-1",
	"name": "cust-default",
	"default": true,
	"cidr": "10.0.0.0/24",
	"cidr_v6": "fd00::/64",
	"label": "Default",
	"status": "Active",
	"ipv4_enabled": true,
	"ipv6_enabled": true,
	"nameservers_v4": ["8.8.8.8"],
	"nameservers_v6": ["2001:4860:4860::8888"],
	"vlan_id": 100,
	"physical_interface": "eth1",
	"gateway_ipv4": "10.0.0.1",
	"allocation_pool_v4_start": "10.0.0.10",
	"allocation_pool_v4_end": "10.0.0.200",
	"free_ip_count": 190
}`

var netNetwork = Network{
	ID:                    "net-1",
	Name:                  "cust-default",
	Default:               true,
	CIDR:                  "10.0.0.0/24",
	CIDRV6:                "fd00::/64",
	Label:                 "Default",
	Status:                "Active",
	IPv4Enabled:           true,
	IPv6Enabled:           true,
	NameserversV4:         []string{"8.8.8.8"},
	NameserversV6:         []string{"2001:4860:4860::8888"},
	VlanID:                100,
	PhysicalInterface:     "eth1",
	GatewayIPv4:           "10.0.0.1",
	AllocationPoolV4Start: "10.0.0.10",
	AllocationPoolV4End:   "10.0.0.200",
	FreeIPCount:           190,
}

const netNetworkResultJSON = `{"id":"net-2","label":"private","result":"success"}`

var netNetworkResult = &NetworkResult{ID: "net-2", Label: "private", Result: "success"}

// netLabelOnlyBody is the NetworkConfig body sent by NewNetwork and
// RenameNetwork, which set only the label and region.
const netLabelOnlyBody = `{"label":"private","default":"","ipv4_enabled":null,"nameservers_v4":null,"cidr_v4":"","ipv6_enabled":null,"nameservers_v6":null,"region":"TEST"}`

func netFullNetworkConfig() NetworkConfig {
	enabled := true
	return NetworkConfig{
		Label:         "private",
		Default:       "false",
		IPv4Enabled:   &enabled,
		NameserversV4: []string{"1.1.1.1"},
		CIDRv4:        "10.1.0.0/24",
		IPv6Enabled:   &enabled,
		NameserversV6: []string{"2606:4700:4700::1111"},
		Region:        "TEST",
		VLanConfig: &VLANConnectConfig{
			VlanID:                200,
			PhysicalInterface:     "eth2",
			CIDRv4:                "10.1.0.0/24",
			GatewayIPv4:           "10.1.0.1",
			AllocationPoolV4Start: "10.1.0.10",
			AllocationPoolV4End:   "10.1.0.100",
		},
	}
}

const netFullNetworkConfigBody = `{
	"label": "private",
	"default": "false",
	"ipv4_enabled": true,
	"nameservers_v4": ["1.1.1.1"],
	"cidr_v4": "10.1.0.0/24",
	"ipv6_enabled": true,
	"nameservers_v6": ["2606:4700:4700::1111"],
	"region": "TEST",
	"vlan_connect": {
		"vlan_id": 200,
		"physical_interface": "eth2",
		"cidr_v4": "10.1.0.0/24",
		"gateway_ipv4": "10.1.0.1",
		"allocation_pool_v4_start": "10.1.0.10",
		"allocation_pool_v4_end": "10.1.0.100"
	}
}`

const netSubnetJSON = `{"id":"sub-1","name":"backend","network_id":"net-1","subnet_size":"/24","status":"Active"}`

var netSubnet = &Subnet{ID: "sub-1", Name: "backend", NetworkID: "net-1", SubnetSize: "/24", Status: "Active"}

const netRouteJSON = `{"id":"route-1","subnet_id":"sub-1","network_id":"net-1","resource_id":"inst-1","resource_type":"instance"}`

var netRoute = &Route{ID: "route-1", SubnetID: "sub-1", NetworkID: "net-1", ResourceID: "inst-1", ResourceType: "instance"}

var netSuccess = &SimpleResponse{Result: "success"}

// netFindNetworksJSON is the list netFindByIDOrName expects, except that
// the third entry has a label instead of a name.
const netFindNetworksJSON = `[
	{"id":"net-aaa111","name":"web-frontend"},
	{"id":"net-bbb222","name":"web"},
	{"id":"net-ccc333","label":"database"},
	{"id":"net-ddd444","name":"web-backend"}
]`

const netFindSubnetsJSON = `[
	{"id":"net-aaa111","name":"web-frontend"},
	{"id":"net-bbb222","name":"web"},
	{"id":"net-ccc333","name":"db"},
	{"id":"net-ddd444","name":"web-backend"}
]`

func TestNetworkRequests(t *testing.T) {
	network := netNetwork
	runNetCases(t, []netCase{
		{
			name:  "GetDefaultNetwork",
			calls: []apiCall{{Method: "GET", Path: "/v2/networks", Response: `[{"id":"net-0","default":false},` + netNetworkJSON + `]`}},
			run:   func(c *Client) (any, error) { return c.GetDefaultNetwork() },
			want:  &network,
		},
		{
			name:  "GetNetwork",
			calls: []apiCall{{Method: "GET", Path: "/v2/networks/net-1", Response: netNetworkJSON}},
			run:   func(c *Client) (any, error) { return c.GetNetwork("net-1") },
			want:  &network,
		},
		{
			name:  "NewNetwork",
			calls: []apiCall{{Method: "POST", Path: "/v2/networks", Body: netLabelOnlyBody, Response: netNetworkResultJSON}},
			run:   func(c *Client) (any, error) { return c.NewNetwork("private") },
			want:  netNetworkResult,
		},
		{
			name:  "ListNetworks",
			calls: []apiCall{{Method: "GET", Path: "/v2/networks", Response: "[" + netNetworkJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.ListNetworks() },
			want:  []Network{network},
		},
		{
			name:  "FindNetwork",
			calls: []apiCall{{Method: "GET", Path: "/v2/networks", Response: "[" + netNetworkJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.FindNetwork("net-1") },
			want:  &network,
		},
		{
			name:  "RenameNetwork",
			calls: []apiCall{{Method: "PUT", Path: "/v2/networks/net-2", Body: netLabelOnlyBody, Response: netNetworkResultJSON}},
			run:   func(c *Client) (any, error) { return c.RenameNetwork("private", "net-2") },
			want:  netNetworkResult,
		},
		{
			name:  "DeleteNetwork",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/networks/net-2", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteNetwork("net-2") },
			want:  netSuccess,
		},
		{
			name:  "CreateNetwork",
			calls: []apiCall{{Method: "POST", Path: "/v2/networks", Body: netFullNetworkConfigBody, Response: netNetworkResultJSON}},
			run:   func(c *Client) (any, error) { return c.CreateNetwork(netFullNetworkConfig()) },
			want:  netNetworkResult,
		},
		{
			name:  "UpdateNetwork",
			calls: []apiCall{{Method: "PUT", Path: "/v2/networks/net-2", Body: netFullNetworkConfigBody, Response: netNetworkResultJSON}},
			run:   func(c *Client) (any, error) { return c.UpdateNetwork("net-2", netFullNetworkConfig()) },
			want:  netNetworkResult,
		},
		{
			name:  "GetSubnet",
			calls: []apiCall{{Method: "GET", Path: "/v2/networks/net-1/subnets/sub-1", Response: netSubnetJSON}},
			run:   func(c *Client) (any, error) { return c.GetSubnet("net-1", "sub-1") },
			want:  netSubnet,
		},
		{
			name:  "ListSubnets",
			calls: []apiCall{{Method: "GET", Path: "/v2/networks/net-1/subnets", Response: "[" + netSubnetJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.ListSubnets("net-1") },
			want:  []Subnet{*netSubnet},
		},
		{
			name:  "CreateSubnet",
			calls: []apiCall{{Method: "POST", Path: "/v2/networks/net-1/subnets", Body: `{"name":"backend"}`, Response: netSubnetJSON}},
			run:   func(c *Client) (any, error) { return c.CreateSubnet("net-1", SubnetConfig{Name: "backend"}) },
			want:  netSubnet,
		},
		{
			name:  "FindSubnet",
			calls: []apiCall{{Method: "GET", Path: "/v2/networks/net-1/subnets", Response: "[" + netSubnetJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.FindSubnet("backend", "net-1") },
			want:  netSubnet,
		},
		{
			name: "AttachSubnetToInstance",
			calls: []apiCall{{
				Method:   "POST",
				Path:     "/v2/networks/net-1/subnets/sub-1/routes",
				Body:     `{"resource_id":"inst-1","resource_type":"instance"}`,
				Response: netRouteJSON,
			}},
			run: func(c *Client) (any, error) {
				return c.AttachSubnetToInstance("net-1", "sub-1", &CreateRoute{ResourceID: "inst-1", ResourceType: "instance"})
			},
			want: netRoute,
		},
		{
			name:  "DetachSubnetFromInstance",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/networks/net-1/subnets/sub-1/routes", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DetachSubnetFromInstance("net-1", "sub-1") },
			want:  netSuccess,
		},
		{
			name:  "DeleteSubnet",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/networks/net-1/subnets/sub-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteSubnet("net-1", "sub-1") },
			want:  netSuccess,
		},
	})
}

func TestGetDefaultNetworkWithoutDefault(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/networks", Response: `[{"id":"net-0","default":false}]`})
	if _, err := client.GetDefaultNetwork(); err == nil {
		t.Error("got nil error when no network is the default")
	}
}

var netFindNetworkCases = append([]netFindCase{
	{search: "database", wantID: "net-ccc333"},
	{search: "datab", wantID: "net-ccc333"},
}, netFindByIDOrName...)

func TestFindNetworkMatching(t *testing.T) {
	list := apiCall{Method: "GET", Path: "/v2/networks", Response: netFindNetworksJSON}
	runNetFindCases(t, list, func(c *Client, search string) (string, error) {
		n, err := c.FindNetwork(search)
		if err != nil {
			return "", err
		}
		return n.ID, nil
	}, netFindNetworkCases)
}

func TestFindSubnetMatching(t *testing.T) {
	list := apiCall{Method: "GET", Path: "/v2/networks/net-1/subnets", Response: netFindSubnetsJSON}
	runNetFindCases(t, list, func(c *Client, search string) (string, error) {
		s, err := c.FindSubnet(search, "net-1")
		if err != nil {
			return "", err
		}
		return s.ID, nil
	}, netFindByIDOrName)
}
