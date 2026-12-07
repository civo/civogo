package civogo

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

// =============================================================================
// VPC Networks Tests
// =============================================================================

func TestGetDefaultVPCNetwork(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/networks": `[{"id": "12345", "default": true, "name": "Default Network", "status": "Active"}]`,
	})
	defer server.Close()

	got, err := client.GetDefaultVPCNetwork()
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

func TestGetVPCNetwork(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/networks/12345": `{"id": "12345", "name": "test-network"}`,
	})
	defer server.Close()

	got, err := client.GetVPCNetwork("12345")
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

func TestNewVPCNetwork(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/networks": `{
			"id": "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
			"label": "private-net",
			"result": "success"
		}`,
	})
	defer server.Close()

	got, err := client.NewVPCNetwork("private-net")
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

func TestCreateVPCNetwork(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/networks": `{
			"id": "41e4b4f5-5be0-4ac1-8c62-7e58f14f9155",
			"result": "success",
			"label": "private-net"
		}`,
	})
	defer server.Close()

	configs := NetworkConfig{
		Label: "private-net",
	}
	got, err := client.CreateVPCNetwork(configs)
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

func TestListVPCNetworks(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/networks": `[{
			"id": "12345",
			"name": "my-net",
			"default": false,
			"cidr": "0.0.0.0/0",
			"label": "development",
			"status": "Deleting"
		  }]`,
	})
	defer server.Close()
	got, err := client.ListVPCNetworks()

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := []Network{{ID: "12345", Name: "my-net", Default: false, CIDR: "0.0.0.0/0", Label: "development", Status: "Deleting"}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestFindVPCNetwork(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/networks": `[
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

	got, _ := client.FindVPCNetwork("34")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindVPCNetwork("89")
	if got.ID != "67890" {
		t.Errorf("Expected %s, got %s", "67890", got.ID)
	}

	got, _ = client.FindVPCNetwork("my")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindVPCNetwork("other")
	if got.ID != "67890" {
		t.Errorf("Expected %s, got %s", "67890", got.ID)
	}

	got, _ = client.FindVPCNetwork("production")
	if got.ID != "67890" {
		t.Errorf("Expected %s, got %s", "67890", got.ID)
	}

	_, err := client.FindVPCNetwork("net")
	if err.Error() != "MultipleMatchesError: unable to find net because there were multiple matches" {
		t.Errorf("Expected %s, got %s", "unable to find net because there were multiple matches", err.Error())
	}

	_, err = client.FindVPCNetwork("missing")
	if err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected %s, got %s", "ZeroMatchesError: unable to find missing, zero matches", err.Error())
	}
}

func TestRenameVPCNetwork(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/networks/76cc107f-fbef-4e2b-b97f-f5d34f4075d3": `{
			"id": "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
			"label": "private-net",
			"result": "success"
		}`,
	})
	defer server.Close()

	got, err := client.RenameVPCNetwork("private-net", "76cc107f-fbef-4e2b-b97f-f5d34f4075d3")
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

func TestUpdateVPCNetwork(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/networks/76cc107f-fbef-4e2b-b97f-f5d34f4075d3": `{
			"id": "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
			"label": "updated-net",
			"result": "success"
		}`,
	})
	defer server.Close()

	configs := NetworkConfig{
		Label: "updated-net",
	}
	got, err := client.UpdateVPCNetwork("76cc107f-fbef-4e2b-b97f-f5d34f4075d3", configs)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &NetworkResult{
		ID:     "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
		Label:  "updated-net",
		Result: "success",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteVPCNetwork(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/networks/12345": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteVPCNetwork("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

// =============================================================================
// VPC Subnets Tests
// =============================================================================

func TestGetVPCSubnet(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/networks/12345/subnets/6789": `{"network_id": "12345", "id": "6789", "name": "test-subnet"}`,
	})
	defer server.Close()

	got, err := client.GetVPCSubnet("12345", "6789")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.Name != "test-subnet" {
		t.Errorf("Expected %s, got %s", "test-subnet", got.Name)
	}
}

func TestFindVPCSubnet(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/networks/12345/subnets": `[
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

	got, _ := client.FindVPCSubnet("6789", "12345")
	if got.ID != "6789" {
		t.Errorf("Expected %s, got %s", "6789", got.ID)
	}

	got, _ = client.FindVPCSubnet("test-subnet-2", "12345")
	if got.ID != "67890" {
		t.Errorf("Expected %s, got %s", "67890", got.ID)
	}
}

func TestCreateVPCSubnet(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/networks/12345/subnets": `{"id": "76cc107f-fbef-4e2b-b97f-f5d34f4075d3","network_id": "12345","name": "test-subnet","status": "success"}`,
	})
	defer server.Close()

	subnet := SubnetConfig{
		Name: "test-subnet",
	}

	got, err := client.CreateVPCSubnet("12345", subnet)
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

func TestListVPCSubnets(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/networks/12345/subnets": `[{
			"id": "6789",
			"name": "test-subnet",
			"network_id": "12345"
		  }]`,
	})
	defer server.Close()
	got, err := client.ListVPCSubnets("12345")

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := []Subnet{{ID: "6789", Name: "test-subnet", NetworkID: "12345"}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteVPCSubnet(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/networks/12345/subnets/6789": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteVPCSubnet("12345", "6789")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

// =============================================================================
// VPC Firewalls Tests
// =============================================================================

func TestListVPCFirewalls(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/firewalls": `[{"id": "12345", "name": "instance-123456", "rules_count": 3, "instance_count": 10, "cluster_count": 2, "loadbalancer_count": 1}, {"id": "67789", "name": "instance-7890", "rules_count": 1, "instance_count": 2, "cluster_count": 1, "loadbalancer_count": 0}]`,
	})
	defer server.Close()
	got, err := client.ListVPCFirewalls()

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := []Firewall{{ID: "12345", Name: "instance-123456", RulesCount: 3, InstanceCount: 10, ClusterCount: 2, LoadBalancerCount: 1}, {ID: "67789", Name: "instance-7890", RulesCount: 1, InstanceCount: 2, ClusterCount: 1, LoadBalancerCount: 0}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestFindVPCFirewall(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/firewalls": `[{"id": "12345", "name": "web-instance", "rules_count": 3, "instance_count": 10, "cluster_count": 2, "loadbalancer_count": 1, "region": "lon1"}, {"id": "67789", "name": "web-node", "rules_count": 1, "instances_count": 2, "region": "lon1"}]`,
	})
	defer server.Close()

	got, _ := client.FindVPCFirewall("45")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindVPCFirewall("89")
	if got.ID != "67789" {
		t.Errorf("Expected %s, got %s", "67789", got.ID)
	}

	got, _ = client.FindVPCFirewall("inst")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindVPCFirewall("nod")
	if got.ID != "67789" {
		t.Errorf("Expected %s, got %s", "67789", got.ID)
	}

	_, err := client.FindVPCFirewall("web")
	if err.Error() != "MultipleMatchesError: unable to find web because there were multiple matches" {
		t.Errorf("Expected %s, got %s", "unable to find web because there were multiple matches", err.Error())
	}

	_, err = client.FindVPCFirewall("missing")
	if err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected %s, got %s", "unable to find missing, zero matches", err.Error())
	}
}

func TestNewVPCFirewall(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "POST",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  `{"name":"fw-mail","region":"LON1","network_id":"1234-5698-9874-98","create_rules":true}`,
					URL:          "/v2/vpc/firewalls",
					ResponseBody: `{"id": "76cc107f-fbef-4e2b-b97f-f5d34f4075d3","name": "fw-mail","result": "success"}`,
				},
			},
		},
	})
	defer server.Close()

	CreateRules := true
	firewallConfig := &FirewallConfig{
		Name:        "fw-mail",
		NetworkID:   "1234-5698-9874-98",
		Region:      "LON1",
		CreateRules: &CreateRules,
	}
	got, err := client.NewVPCFirewall(firewallConfig)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &FirewallResult{
		ID:     "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
		Name:   "fw-mail",
		Result: "success",
	}

	if expected.ID != got.ID {
		t.Errorf("Expected %s, got %s", expected.ID, got.ID)
	}

	if expected.Name != got.Name {
		t.Errorf("Expected %s, got %s", expected.Name, got.Name)
	}

	if expected.Result != got.Result {
		t.Errorf("Expected %s, got %s", expected.Result, got.Result)
	}
}

func TestRenameVPCFirewall(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/firewalls/12346": `{"result": "success"}`,
	})
	defer server.Close()
	rename := &FirewallConfig{
		Name: "new_name",
	}
	got, err := client.RenameVPCFirewall("12346", rename)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteVPCFirewall(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/firewalls/12346": `{"result": "success"}`,
	})
	defer server.Close()
	got, err := client.DeleteVPCFirewall("12346")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

// =============================================================================
// VPC Firewall Rules Tests
// =============================================================================

func TestNewVPCFirewallRule(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/firewalls/78901/rules": `{
		  "id": "123456",
		  "firewall_id": "78901",
		  "protocol": "tcp",
		  "start_port": "443",
		  "end_port": "443",
		  "cidr": [
			"0.0.0.0/0"
		  ],
		  "direction": "ingress",
		  "action": "allow",
		  "label": null
		}`,
	})
	defer server.Close()

	cfg := &FirewallRuleConfig{FirewallID: "78901", Protocol: "tcp", StartPort: "443", EndPort: "443", Cidr: []string{"0.0.0.0/0"}, Direction: "inbound", Label: "", Action: "allow"}
	got, err := client.NewVPCFirewallRule(cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &FirewallRule{
		ID:         "123456",
		FirewallID: "78901",
		Protocol:   "tcp",
		StartPort:  "443",
		EndPort:    "443",
		Cidr:       []string{"0.0.0.0/0"},
		Direction:  "ingress",
		Action:     "allow",
		Label:      "",
	}

	if expected.ID != got.ID {
		t.Errorf("Expected %s, got %s", expected.ID, got.ID)
	}

	if expected.FirewallID != got.FirewallID {
		t.Errorf("Expected %s, got %s", expected.FirewallID, got.FirewallID)
	}

	if expected.Protocol != got.Protocol {
		t.Errorf("Expected %s, got %s", expected.Protocol, got.Protocol)
	}

	if !reflect.DeepEqual(expected.Cidr, got.Cidr) {
		t.Errorf("Expected %q, got %q", expected.Cidr, got.Cidr)
	}
}

func TestFindVPCFirewallRule(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/firewalls/22/rules": `[{
			"id": "21",
			"firewall_id": "22",
			"protocol": "tcp",
			"start_port": "443",
			"end_port": "443",
			"cidr": [
			  "0.0.0.0/0"
			],
			"direction": "ingress",
			"action": "allow",
			"label": "My Rule"
		  },{
			"id": "22",
			"firewall_id": "22",
			"protocol": "tcp",
			"start_port": "80",
			"end_port": "80",
			"cidr": [
			  "0.0.0.0/0"
			],
			"direction": "ingress",
			"action": "allow",
			"label": "My Rule"
		  }]`,
	})
	defer server.Close()

	got, _ := client.FindVPCFirewallRule("22", "21")
	if got.ID != "21" {
		t.Errorf("Expected %s, got %s", "21", got.ID)
	}

	got, _ = client.FindVPCFirewallRule("22", "22")
	if got.ID != "22" {
		t.Errorf("Expected %s, got %s", "22", got.ID)
	}

	_, err := client.FindVPCFirewallRule("22", "2")
	if err.Error() != "MultipleMatchesError: unable to find 2 because there were multiple matches" {
		t.Errorf("Expected %s, got %s", "unable to find 2 because there were multiple matches", err.Error())
	}

	_, err = client.FindVPCFirewallRule("22", "missing")
	if err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected %s, got %s", "unable to find missing, zero matches", err.Error())
	}
}

func TestListVPCFirewallRules(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/firewalls/22/rules": `[{
			"id": "1",
			"firewall_id": "22",
			"protocol": "tcp",
			"start_port": "443",
			"end_port": "443",
			"cidr": [
			  "0.0.0.0/0"
			],
			"direction": "ingress",
			"action": "allow",
			"label": "My Rule"
		  },{
			"id": "2",
			"firewall_id": "22",
			"protocol": "tcp",
			"start_port": "80",
			"end_port": "80",
			"cidr": [
			  "0.0.0.0/0"
			],
			"direction": "ingress",
			"action": "allow",
			"label": "My Rule"
		  }]`,
	})
	defer server.Close()
	got, err := client.ListVPCFirewallRules("22")

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := []FirewallRule{{ID: "1", FirewallID: "22", Protocol: "tcp", StartPort: "443", EndPort: "443", Cidr: []string{"0.0.0.0/0"}, Direction: "ingress", Label: "My Rule", Action: "allow"}, {ID: "2", FirewallID: "22", Protocol: "tcp", StartPort: "80", EndPort: "80", Cidr: []string{"0.0.0.0/0"}, Direction: "ingress", Label: "My Rule", Action: "allow"}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteVPCFirewallRule(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/firewalls/12346/rules/12345": `{"result": "success"}`,
	})
	defer server.Close()
	got, err := client.DeleteVPCFirewallRule("12346", "12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

// =============================================================================
// VPC Load Balancers Tests
// =============================================================================

func TestListVPCLoadBalancers(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/loadbalancers": `[{"id": "12345", "name": "my-lb", "algorithm": "round_robin", "public_ip": "1.2.3.4", "state": "available"}]`,
	})
	defer server.Close()

	got, err := client.ListVPCLoadBalancers()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	if len(got) != 1 {
		t.Errorf("Expected 1 load balancer, got %d", len(got))
		return
	}

	if got[0].Name != "my-lb" {
		t.Errorf("Expected %s, got %s", "my-lb", got[0].Name)
	}
}

func TestGetVPCLoadBalancer(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/loadbalancers/12345": `{"id": "12345", "name": "my-lb", "algorithm": "round_robin", "public_ip": "1.2.3.4", "state": "available"}`,
	})
	defer server.Close()

	got, err := client.GetVPCLoadBalancer("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}
}

func TestFindVPCLoadBalancer(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/loadbalancers": `[{"id": "12345", "name": "my-lb", "algorithm": "round_robin", "public_ip": "1.2.3.4", "state": "available"}, {"id": "67890", "name": "other-lb", "algorithm": "round_robin", "public_ip": "5.6.7.8", "state": "available"}]`,
	})
	defer server.Close()

	got, _ := client.FindVPCLoadBalancer("my")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	_, err := client.FindVPCLoadBalancer("lb")
	if err.Error() != "MultipleMatchesError: unable to find lb because there were multiple matches" {
		t.Errorf("Expected multiple matches error, got %s", err.Error())
	}

	_, err = client.FindVPCLoadBalancer("missing")
	if err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected zero matches error, got %s", err.Error())
	}
}

func TestCreateVPCLoadBalancer(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/loadbalancers": `{"id": "12345", "name": "my-lb", "algorithm": "round_robin", "public_ip": "1.2.3.4", "state": "available"}`,
	})
	defer server.Close()

	cfg := &LoadBalancerConfig{Name: "my-lb", Region: "LON1"}
	got, err := client.CreateVPCLoadBalancer(cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	if got.Name != "my-lb" {
		t.Errorf("Expected %s, got %s", "my-lb", got.Name)
	}
}

func TestUpdateVPCLoadBalancer(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/loadbalancers/12345": `{"id": "12345", "name": "updated-lb", "algorithm": "round_robin", "public_ip": "1.2.3.4", "state": "available"}`,
	})
	defer server.Close()

	cfg := &LoadBalancerUpdateConfig{Name: "updated-lb", Region: "LON1"}
	got, err := client.UpdateVPCLoadBalancer("12345", cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	if got.Name != "updated-lb" {
		t.Errorf("Expected %s, got %s", "updated-lb", got.Name)
	}
}

func TestDeleteVPCLoadBalancer(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/loadbalancers/12345": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteVPCLoadBalancer("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

// =============================================================================
// VPC Reserved IPs Tests
// =============================================================================

func TestListVPCIPs(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/ips": `{"page": 1, "per_page": 20, "pages": 1, "items": [{"id": "12345", "name": "my-ip", "ip": "1.2.3.4"}]}`,
	})
	defer server.Close()

	got, err := client.ListVPCIPs()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	if len(got.Items) != 1 {
		t.Errorf("Expected 1 IP, got %d", len(got.Items))
		return
	}

	if got.Items[0].IP != "1.2.3.4" {
		t.Errorf("Expected %s, got %s", "1.2.3.4", got.Items[0].IP)
	}
}

func TestGetVPCIP(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/ips/12345": `{"id": "12345", "name": "my-ip", "ip": "1.2.3.4"}`,
	})
	defer server.Close()

	got, err := client.GetVPCIP("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}
}

func TestFindVPCIP(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/ips": `{"page": 1, "per_page": 20, "pages": 1, "items": [{"id": "12345", "name": "my-ip", "ip": "1.2.3.4"}, {"id": "67890", "name": "other-ip", "ip": "5.6.7.8"}]}`,
	})
	defer server.Close()

	got, _ := client.FindVPCIP("1.2.3.4")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	_, err := client.FindVPCIP("ip")
	if err.Error() != "MultipleMatchesError: unable to find ip because there were multiple matches" {
		t.Errorf("Expected multiple matches error, got %s", err.Error())
	}

	_, err = client.FindVPCIP("missing")
	if err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected zero matches error, got %s", err.Error())
	}
}

func TestNewVPCIP(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/ips": `{"id": "12345", "name": "my-ip", "ip": "1.2.3.4"}`,
	})
	defer server.Close()

	cfg := &CreateIPRequest{Name: "my-ip", Region: "LON1"}
	got, err := client.NewVPCIP(cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	if got.Name != "my-ip" {
		t.Errorf("Expected %s, got %s", "my-ip", got.Name)
	}
}

func TestUpdateVPCIP(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/ips/12345": `{"id": "12345", "name": "updated-ip", "ip": "1.2.3.4"}`,
	})
	defer server.Close()

	cfg := &UpdateIPRequest{Name: "updated-ip", Region: "LON1"}
	got, err := client.UpdateVPCIP("12345", cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	if got.Name != "updated-ip" {
		t.Errorf("Expected %s, got %s", "updated-ip", got.Name)
	}
}

func TestDeleteVPCIP(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/vpc/ips/12345": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteVPCIP("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

// TestListVPCIPs_IteratesAllPages verifies that ListVPCIPs auto-paginates
// across the /v2/vpc/ips endpoint when the account owns more than the
// server-side default per_page. Prior to this fix, the SDK sent a single
// request without pagination params and silently truncated.
//
// Uses the multi-page mock server from pagination_test.go (same package),
// which serves itemsPerPage entries on each page up to totalItems.
func TestListVPCIPs_IteratesAllPages(t *testing.T) {
	const total = paginationPerPage + 5 // forces a 2nd page
	client, server := newMultiPageServer(t, "/v2/vpc/ips", total, paginationPerPage, func(i int) string {
		return fmt.Sprintf(`{"id":"ip-%d","name":"ip-%d","ip":"10.0.0.%d"}`, i, i, i)
	})
	defer server.Close()

	got, err := client.ListVPCIPs()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	if len(got.Items) != total {
		t.Errorf("Expected %d items across all pages, got %d", total, len(got.Items))
	}

	// Verify the alphabetically-last item (the one historically dropped by
	// the api-go off-by-one before deployment) is present.
	wantLastID := fmt.Sprintf("ip-%d", total-1)
	if got.Items[total-1].ID != wantLastID {
		t.Errorf("Expected last item ID %s, got %s", wantLastID, got.Items[total-1].ID)
	}
}

// TestFindVPCIP_OnSecondPage exercises the customer-visible terraform-provider
// path: data "civo_reserved_ip" with an ID that sits past page 1 of /v2/vpc/ips.
// Before this fix FindVPCIP returned a ZeroMatchesError for any such ID.
func TestFindVPCIP_OnSecondPage(t *testing.T) {
	const total = paginationPerPage + 1
	const targetIdx = paginationPerPage // exclusively on page 2 (0-indexed)
	client, server := newMultiPageServer(t, "/v2/vpc/ips", total, paginationPerPage, func(i int) string {
		return fmt.Sprintf(`{"id":"ip-%d","name":"ip-%d","ip":"10.0.0.%d"}`, i, i, i)
	})
	defer server.Close()

	wantID := fmt.Sprintf("ip-%d", targetIdx)
	got, err := client.FindVPCIP(wantID)
	if err != nil {
		t.Errorf("Expected to find %s on page 2, got error: %s", wantID, err)
		return
	}
	if got.ID != wantID {
		t.Errorf("Expected ID %s, got %s", wantID, got.ID)
	}
}

func TestVPCRequests(t *testing.T) {
	network := netNetwork
	firewall := netFirewall
	rule := netFirewallRule
	lb := netLoadBalancer
	ip := netIP
	runNetCases(t, []netCase{
		{
			name:  "GetDefaultVPCNetwork",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/networks", Response: `[{"id":"net-0","default":false},` + netNetworkJSON + `]`}},
			run:   func(c *Client) (any, error) { return c.GetDefaultVPCNetwork() },
			want:  &network,
		},
		{
			name:  "GetVPCNetwork",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/networks/net-1", Response: netNetworkJSON}},
			run:   func(c *Client) (any, error) { return c.GetVPCNetwork("net-1") },
			want:  &network,
		},
		{
			name:  "NewVPCNetwork",
			calls: []apiCall{{Method: "POST", Path: "/v2/vpc/networks", Body: netLabelOnlyBody, Response: netNetworkResultJSON}},
			run:   func(c *Client) (any, error) { return c.NewVPCNetwork("private") },
			want:  netNetworkResult,
		},
		{
			name:  "ListVPCNetworks",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/networks", Response: "[" + netNetworkJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.ListVPCNetworks() },
			want:  []Network{network},
		},
		{
			name:  "FindVPCNetwork",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/networks", Response: "[" + netNetworkJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.FindVPCNetwork("Default") },
			want:  &network,
		},
		{
			name:  "RenameVPCNetwork",
			calls: []apiCall{{Method: "PUT", Path: "/v2/vpc/networks/net-2", Body: netLabelOnlyBody, Response: netNetworkResultJSON}},
			run:   func(c *Client) (any, error) { return c.RenameVPCNetwork("private", "net-2") },
			want:  netNetworkResult,
		},
		{
			name:  "DeleteVPCNetwork",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/vpc/networks/net-2", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteVPCNetwork("net-2") },
			want:  netSuccess,
		},
		{
			name:  "CreateVPCNetwork",
			calls: []apiCall{{Method: "POST", Path: "/v2/vpc/networks", Body: netFullNetworkConfigBody, Response: netNetworkResultJSON}},
			run:   func(c *Client) (any, error) { return c.CreateVPCNetwork(netFullNetworkConfig()) },
			want:  netNetworkResult,
		},
		{
			name:  "UpdateVPCNetwork",
			calls: []apiCall{{Method: "PUT", Path: "/v2/vpc/networks/net-2", Body: netFullNetworkConfigBody, Response: netNetworkResultJSON}},
			run:   func(c *Client) (any, error) { return c.UpdateVPCNetwork("net-2", netFullNetworkConfig()) },
			want:  netNetworkResult,
		},
		{
			name:  "GetVPCSubnet",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/networks/net-1/subnets/sub-1", Response: netSubnetJSON}},
			run:   func(c *Client) (any, error) { return c.GetVPCSubnet("net-1", "sub-1") },
			want:  netSubnet,
		},
		{
			name:  "ListVPCSubnets",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/networks/net-1/subnets", Response: "[" + netSubnetJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.ListVPCSubnets("net-1") },
			want:  []Subnet{*netSubnet},
		},
		{
			name:  "CreateVPCSubnet",
			calls: []apiCall{{Method: "POST", Path: "/v2/vpc/networks/net-1/subnets", Body: `{"name":"backend"}`, Response: netSubnetJSON}},
			run:   func(c *Client) (any, error) { return c.CreateVPCSubnet("net-1", SubnetConfig{Name: "backend"}) },
			want:  netSubnet,
		},
		{
			name:  "FindVPCSubnet",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/networks/net-1/subnets", Response: "[" + netSubnetJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.FindVPCSubnet("sub-1", "net-1") },
			want:  netSubnet,
		},
		{
			name: "AttachVPCSubnetToInstance",
			calls: []apiCall{{
				Method:   "POST",
				Path:     "/v2/vpc/networks/net-1/subnets/sub-1/routes",
				Body:     `{"resource_id":"inst-1","resource_type":"instance"}`,
				Response: netRouteJSON,
			}},
			run: func(c *Client) (any, error) {
				return c.AttachVPCSubnetToInstance("net-1", "sub-1", &CreateRoute{ResourceID: "inst-1", ResourceType: "instance"})
			},
			want: netRoute,
		},
		{
			name:  "DetachVPCSubnetFromInstance",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/vpc/networks/net-1/subnets/sub-1/routes", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DetachVPCSubnetFromInstance("net-1", "sub-1") },
			want:  netSuccess,
		},
		{
			name:  "DeleteVPCSubnet",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/vpc/networks/net-1/subnets/sub-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteVPCSubnet("net-1", "sub-1") },
			want:  netSuccess,
		},
		{
			name:  "ListVPCFirewalls",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/firewalls", Response: "[" + netFirewallJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.ListVPCFirewalls() },
			want:  []Firewall{firewall},
		},
		{
			name:  "FindVPCFirewall",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/firewalls", Response: "[" + netFirewallJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.FindVPCFirewall("fw-1") },
			want:  &firewall,
		},
		{
			name:  "NewVPCFirewall",
			calls: []apiCall{{Method: "POST", Path: "/v2/vpc/firewalls", Body: netNewFirewallBody, Response: netFirewallResultJSON}},
			run:   func(c *Client) (any, error) { return c.NewVPCFirewall(netNewFirewallConfig()) },
			want:  netFirewallResult,
		},
		{
			name:  "RenameVPCFirewall",
			calls: []apiCall{{Method: "PUT", Path: "/v2/vpc/firewalls/fw-1", Body: `{"name":"renamed","region":"TEST","network_id":""}`, Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.RenameVPCFirewall("fw-1", &FirewallConfig{Name: "renamed"}) },
			want:  netSuccess,
		},
		{
			name:  "DeleteVPCFirewall",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/vpc/firewalls/fw-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteVPCFirewall("fw-1") },
			want:  netSuccess,
		},
		{
			name:  "NewVPCFirewallRule",
			calls: []apiCall{{Method: "POST", Path: "/v2/vpc/firewalls/fw-1/rules", Body: netFirewallRuleConfigBody, Response: netFirewallRuleJSON}},
			run:   func(c *Client) (any, error) { return c.NewVPCFirewallRule(netFirewallRuleConfig()) },
			want:  &rule,
		},
		{
			name:  "ListVPCFirewallRules",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/firewalls/fw-1/rules", Response: "[" + netFirewallRuleJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.ListVPCFirewallRules("fw-1") },
			want:  []FirewallRule{rule},
		},
		{
			name:  "FindVPCFirewallRule",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/firewalls/fw-1/rules", Response: "[" + netFirewallRuleJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.FindVPCFirewallRule("fw-1", "rule-1") },
			want:  &rule,
		},
		{
			name:  "DeleteVPCFirewallRule",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/vpc/firewalls/fw-1/rules/rule-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteVPCFirewallRule("fw-1", "rule-1") },
			want:  netSuccess,
		},
		{
			name:  "ListVPCLoadBalancers",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/loadbalancers", Response: "[" + netLoadBalancerJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.ListVPCLoadBalancers() },
			want:  []LoadBalancer{lb},
		},
		{
			name:  "GetVPCLoadBalancer",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/loadbalancers/lb-1", Response: netLoadBalancerJSON}},
			run:   func(c *Client) (any, error) { return c.GetVPCLoadBalancer("lb-1") },
			want:  &lb,
		},
		{
			name:  "FindVPCLoadBalancer",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/loadbalancers", Response: "[" + netLoadBalancerJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.FindVPCLoadBalancer("lb-1") },
			want:  &lb,
		},
		{
			name:  "CreateVPCLoadBalancer",
			calls: []apiCall{{Method: "POST", Path: "/v2/vpc/loadbalancers", Body: netLoadBalancerConfigBody, Response: netLoadBalancerJSON}},
			run:   func(c *Client) (any, error) { return c.CreateVPCLoadBalancer(netLoadBalancerConfig()) },
			want:  &lb,
		},
		{
			name:  "UpdateVPCLoadBalancer",
			calls: []apiCall{{Method: "PUT", Path: "/v2/vpc/loadbalancers/lb-1", Body: netLoadBalancerUpdateBody, Response: netLoadBalancerJSON}},
			run:   func(c *Client) (any, error) { return c.UpdateVPCLoadBalancer("lb-1", netLoadBalancerUpdateConfig()) },
			want:  &lb,
		},
		{
			name:  "DeleteVPCLoadBalancer",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/vpc/loadbalancers/lb-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteVPCLoadBalancer("lb-1") },
			want:  netSuccess,
		},
		{
			name:  "ListVPCIPs",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/ips", Query: netPageQuery("1"), Response: `{"page":1,"per_page":100,"pages":1,"items":[` + netIPJSON + `]}`}},
			run:   func(c *Client) (any, error) { return c.ListVPCIPs() },
			want:  &PaginatedIPs{Page: 1, PerPage: 1, Pages: 1, Items: []IP{ip}},
		},
		{
			name: "ListVPCIPs across pages",
			calls: []apiCall{
				{Method: "GET", Path: "/v2/vpc/ips", Query: netPageQuery("1"), Response: `{"page":1,"per_page":100,"pages":2,"items":[` + netIPJSON + `]}`},
				{Method: "GET", Path: "/v2/vpc/ips", Query: netPageQuery("2"), Response: `{"page":2,"per_page":100,"pages":2,"items":[{"id":"ip-2","ip":"74.220.1.2"}]}`},
			},
			run:  func(c *Client) (any, error) { return c.ListVPCIPs() },
			want: &PaginatedIPs{Page: 1, PerPage: 2, Pages: 1, Items: []IP{ip, {ID: "ip-2", IP: "74.220.1.2"}}},
		},
		{
			name:  "GetVPCIP",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/ips/ip-1", Response: netIPJSON}},
			run:   func(c *Client) (any, error) { return c.GetVPCIP("ip-1") },
			want:  &ip,
		},
		{
			name:  "FindVPCIP",
			calls: []apiCall{{Method: "GET", Path: "/v2/vpc/ips", Query: netPageQuery("1"), Response: `{"page":1,"per_page":100,"pages":1,"items":[` + netIPJSON + `]}`}},
			run:   func(c *Client) (any, error) { return c.FindVPCIP("web-ip") },
			want:  &ip,
		},
		{
			name:  "NewVPCIP",
			calls: []apiCall{{Method: "POST", Path: "/v2/vpc/ips", Body: `{"name":"web-ip","region":"TEST"}`, Response: netIPJSON}},
			run:   func(c *Client) (any, error) { return c.NewVPCIP(&CreateIPRequest{Name: "web-ip", Region: "TEST"}) },
			want:  &ip,
		},
		{
			name:  "UpdateVPCIP",
			calls: []apiCall{{Method: "PUT", Path: "/v2/vpc/ips/ip-1", Body: `{"name":"web-ip","region":"TEST"}`, Response: netIPJSON}},
			run: func(c *Client) (any, error) {
				return c.UpdateVPCIP("ip-1", &UpdateIPRequest{Name: "web-ip", Region: "TEST"})
			},
			want: &ip,
		},
		{
			name: "AssignVPCIP",
			calls: []apiCall{{
				Method:   "POST",
				Path:     "/v2/vpc/ips/ip-1/actions",
				Body:     `{"action":"assign","assign_to_id":"lb-1","assign_to_type":"loadbalancer","region":"TEST"}`,
				Response: `{"result":"success"}`,
			}},
			run:  func(c *Client) (any, error) { return c.AssignVPCIP("ip-1", "lb-1", "loadbalancer", "TEST") },
			want: netSuccess,
		},
		{
			name: "UnassignVPCIP",
			calls: []apiCall{{
				Method:   "POST",
				Path:     "/v2/vpc/ips/ip-1/actions",
				Body:     `{"action":"unassign","assign_to_id":"","assign_to_type":"","region":"TEST"}`,
				Response: `{"result":"success"}`,
			}},
			run:  func(c *Client) (any, error) { return c.UnassignVPCIP("ip-1", "TEST") },
			want: netSuccess,
		},
		{
			name:  "DeleteVPCIP",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/vpc/ips/ip-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteVPCIP("ip-1") },
			want:  netSuccess,
		},
	})
}

func TestGetDefaultVPCNetworkWithoutDefault(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/vpc/networks", Response: `[{"id":"net-0","default":false}]`})
	if _, err := client.GetDefaultVPCNetwork(); err == nil {
		t.Error("got nil error when no network is the default")
	}
}

func TestNewVPCFirewallRuleRequiresFirewallID(t *testing.T) {
	client := newTestClient(t)
	_, err := client.NewVPCFirewallRule(&FirewallRuleConfig{Protocol: "tcp"})
	if !errors.Is(err, IDisEmptyError) {
		t.Errorf("got error %v, want %v", err, IDisEmptyError)
	}
}

func TestAssignVPCIPRequiresResource(t *testing.T) {
	tests := []struct {
		name, resourceID, resourceType string
	}{
		{name: "no resource ID", resourceType: "instance"},
		{name: "no resource type", resourceID: "inst-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t)
			if _, err := client.AssignVPCIP("ip-1", tt.resourceID, tt.resourceType, "TEST"); err == nil {
				t.Error("got nil error")
			}
		})
	}
}

func TestFindVPCResourceMatching(t *testing.T) {
	t.Run("FindVPCNetwork", func(t *testing.T) {
		list := apiCall{Method: "GET", Path: "/v2/vpc/networks", Response: netFindNetworksJSON}
		runNetFindCases(t, list, func(c *Client, search string) (string, error) {
			n, err := c.FindVPCNetwork(search)
			if err != nil {
				return "", err
			}
			return n.ID, nil
		}, netFindNetworkCases)
	})
	t.Run("FindVPCSubnet", func(t *testing.T) {
		list := apiCall{Method: "GET", Path: "/v2/vpc/networks/net-1/subnets", Response: netFindSubnetsJSON}
		runNetFindCases(t, list, func(c *Client, search string) (string, error) {
			s, err := c.FindVPCSubnet(search, "net-1")
			if err != nil {
				return "", err
			}
			return s.ID, nil
		}, netFindByIDOrName)
	})
	t.Run("FindVPCFirewall", func(t *testing.T) {
		list := apiCall{Method: "GET", Path: "/v2/vpc/firewalls", Response: netFindFirewallsJSON}
		runNetFindCases(t, list, func(c *Client, search string) (string, error) {
			f, err := c.FindVPCFirewall(search)
			if err != nil {
				return "", err
			}
			return f.ID, nil
		}, netFindByIDOrName)
	})
	t.Run("FindVPCFirewallRule", func(t *testing.T) {
		list := apiCall{Method: "GET", Path: "/v2/vpc/firewalls/fw-1/rules", Response: netFindRulesJSON}
		runNetFindCases(t, list, func(c *Client, search string) (string, error) {
			r, err := c.FindVPCFirewallRule("fw-1", search)
			if err != nil {
				return "", err
			}
			return r.ID, nil
		}, netFindRuleCases)
	})
	t.Run("FindVPCLoadBalancer", func(t *testing.T) {
		list := apiCall{Method: "GET", Path: "/v2/vpc/loadbalancers", Response: netFindLoadBalancersJSON}
		runNetFindCases(t, list, func(c *Client, search string) (string, error) {
			lb, err := c.FindVPCLoadBalancer(search)
			if err != nil {
				return "", err
			}
			return lb.ID, nil
		}, netFindByIDOrName)
	})
	t.Run("FindVPCIP", func(t *testing.T) {
		list := apiCall{Method: "GET", Path: "/v2/vpc/ips", Query: netPageQuery("1"), Response: netFindIPsJSON}
		runNetFindCases(t, list, func(c *Client, search string) (string, error) {
			ip, err := c.FindVPCIP(search)
			if err != nil {
				return "", err
			}
			return ip.ID, nil
		}, netFindIPCases)
	})
}
