package civogo

import (
	"reflect"
	"testing"
)

func TestListLoadBalancers(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/loadbalancers": `[
		  {
		     "id": "7bb2c574-7b34-4de4-9111-4ac2b5653efa",
		     "name": "test-lb",
		     "algorithm": "round_robin",
				 "external_traffic_policy": "Cluster",
		     "backends": [
		       {
		         "ip": "192.168.1.3",
		         "protocol": "TCP",
		         "source_port": 80,
		         "target_port": 31579
		       },
		       {
		         "ip": "192.168.1.4",
		         "protocol": "TCP",
		         "source_port": 80,
		         "target_port": 31579
		       }
		     ],
		     "public_ip": "10.90.100.37",
		     "private_ip": "192.168.1.2",
		     "firewall_id": "d8e8bae3-5a76-435e-b96d-24955deb8792",
		     "state": "available"
		  }
		]`,
	})
	defer server.Close()

	got, err := client.ListLoadBalancers()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := []LoadBalancer{
		{
			ID:                    "7bb2c574-7b34-4de4-9111-4ac2b5653efa",
			Name:                  "test-lb",
			Algorithm:             "round_robin",
			ExternalTrafficPolicy: "Cluster",
			Backends: []LoadBalancerBackend{
				{
					IP:         "192.168.1.3",
					Protocol:   "TCP",
					SourcePort: 80,
					TargetPort: 31579,
				},
				{
					IP:         "192.168.1.4",
					Protocol:   "TCP",
					SourcePort: 80,
					TargetPort: 31579,
				},
			},
			PublicIP:   "10.90.100.37",
			PrivateIP:  "192.168.1.2",
			FirewallID: "d8e8bae3-5a76-435e-b96d-24955deb8792",
			State:      "available",
		},
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestFindLoadBalancer(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/loadbalancers": `[
			{	"id": "16549d23-1957-4dea-a3d5-6282d19a4c00",	"name": "test1-lb",	"algorithm": "round_robin",	"external_traffic_policy": "Cluster",	"backends": [ {	"ip": "192.168.1.3", "protocol": "TCP",	"source_port": 80, "target_port": 31579	}, { "ip": "192.168.1.4", "protocol": "TCP", "source_port": 80,	"target_port": 31579}	],	"public_ip": "10.90.100.37",	"private_ip": "192.168.1.2",	"firewall_id": "73e6baab-a319-4ead-8286-19b796e08143",	"state": "available"},
			{	"id": "b421b075-ff18-48b4-a092-604bca968f49",	"name": "test2-lb",	"algorithm": "round_robin",	"external_traffic_policy": "Cluster",	"backends": [ {	"ip": "192.168.1.3", "protocol": "TCP",	"source_port": 80, "target_port": 31579	}, { "ip": "192.168.1.4", "protocol": "TCP", "source_port": 80,	"target_port": 31579}	],	"public_ip": "10.90.100.37",	"private_ip": "192.168.1.2",	"firewall_id": "85fc8018-71d7-4346-ae07-d964864b1569",	"state": "available"}
		]`,
	})
	defer server.Close()

	got, _ := client.FindLoadBalancer("16549d23")
	if got.ID != "16549d23-1957-4dea-a3d5-6282d19a4c00" {
		t.Errorf("Expected %s, got %s", "16549d23-1957-4dea-a3d5-6282d19a4c00", got.ID)
	}

	got, _ = client.FindLoadBalancer("a092")
	if got.ID != "b421b075-ff18-48b4-a092-604bca968f49" {
		t.Errorf("Expected %s, got %s", "b421b075-ff18-48b4-a092-604bca968f49", got.ID)
	}

	got, _ = client.FindLoadBalancer("test1")
	if got.ID != "16549d23-1957-4dea-a3d5-6282d19a4c00" {
		t.Errorf("Expected %s, got %s", "16549d23-1957-4dea-a3d5-6282d19a4c00", got.ID)
	}

	got, _ = client.FindLoadBalancer("test2")
	if got.ID != "b421b075-ff18-48b4-a092-604bca968f49" {
		t.Errorf("Expected %s, got %s", "b421b075-ff18-48b4-a092-604bca968f49", got.ID)
	}

	_, err := client.FindLoadBalancer("missing")
	if err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected %s, got %s", "unable to find missing, zero matches", err.Error())
	}
}

func TestCreateLoadBalancer(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/loadbalancers": `{
			"id": "56dca3ae-ea3f-480f-9b25-abf90b439729",
			"name": "test-default-lb",
			"service_name": "lb",
			"network_id": "b064d568-5869-427c-827a-77d48cde6a2e",
			"algorithm": "round_robin",
			"backends": [
				{
					"ip": "192.168.1.3",
					"protocol": "TCP",
					"source_port": 80,
					"target_port": 31579
				},
				{
					"ip": "192.168.1.4",
					"protocol": "TCP",
					"source_port": 80,
					"target_port": 31579
				}
			],
			"firewall_id": "9717fb32-dc0b-49e9-8265-5c84863e2164"
		}`,
	})
	defer server.Close()

	cfg := &LoadBalancerConfig{}
	got, err := client.CreateLoadBalancer(cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &LoadBalancer{
		ID:          "56dca3ae-ea3f-480f-9b25-abf90b439729",
		Name:        "test-default-lb",
		ServiceName: "lb",
		NetworkID:   "b064d568-5869-427c-827a-77d48cde6a2e",
		Algorithm:   "round_robin",
		Backends: []LoadBalancerBackend{
			{
				IP:         "192.168.1.3",
				Protocol:   "TCP",
				SourcePort: 80,
				TargetPort: 31579,
			},
			{
				IP:         "192.168.1.4",
				Protocol:   "TCP",
				SourcePort: 80,
				TargetPort: 31579,
			},
		},
		FirewallID: "9717fb32-dc0b-49e9-8265-5c84863e2164",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestUpdateLoadBalancer(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/loadbalancers/a1bd123c-b7e2-4d4f-9fda-7940c7e06b38": `{
			"id": "a1bd123c-b7e2-4d4f-9fda-7940c7e06b38",
			"name": "test-lb-updated",
			"service_name": "updated",
			"network_id": "b064d568-5869-427c-827a-77d48cde6a2e",
			"algorithm": "round_robin",
			"external_traffic_policy": "Cluster",
			"backends": [
				{
					"ip": "192.168.1.3",
					"protocol": "TCP",
					"source_port": 80,
					"target_port": 31579
				},
				{
					"ip": "192.168.1.4",
					"protocol": "TCP",
					"source_port": 80,
					"target_port": 31579
				}
			],
			"firewall_id": "9717fb32-dc0b-49e9-8265-5c84863e2164"
		}`,
	})
	defer server.Close()

	cfg := &LoadBalancerUpdateConfig{
		Name: "test-lb-updated",
	}
	got, err := client.UpdateLoadBalancer("a1bd123c-b7e2-4d4f-9fda-7940c7e06b38", cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &LoadBalancer{
		ID:                    "a1bd123c-b7e2-4d4f-9fda-7940c7e06b38",
		Name:                  "test-lb-updated",
		ServiceName:           "updated",
		NetworkID:             "b064d568-5869-427c-827a-77d48cde6a2e",
		Algorithm:             "round_robin",
		ExternalTrafficPolicy: "Cluster",
		Backends: []LoadBalancerBackend{
			{
				IP:         "192.168.1.3",
				Protocol:   "TCP",
				SourcePort: 80,
				TargetPort: 31579,
			},
			{
				IP:         "192.168.1.4",
				Protocol:   "TCP",
				SourcePort: 80,
				TargetPort: 31579,
			},
		},
		FirewallID: "9717fb32-dc0b-49e9-8265-5c84863e2164",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestGetLoadBalancer(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/loadbalancers/a1bd123c-b7e2-4d4f-9fda-7940c7e06b38": `{
			"id": "a1bd123c-b7e2-4d4f-9fda-7940c7e06b38",
			"name": "test-lb-updated",
			"service_name": "updated",
			"network_id": "b064d568-5869-427c-827a-77d48cde6a2e",
			"algorithm": "round_robin",
			"external_traffic_policy": "Cluster",
			"backends": [
				{
					"ip": "192.168.1.3",
					"protocol": "TCP",
					"source_port": 80,
					"target_port": 31579
				},
				{
					"ip": "192.168.1.4",
					"protocol": "TCP",
					"source_port": 80,
					"target_port": 31579
				}
			],
			"firewall_id": "9717fb32-dc0b-49e9-8265-5c84863e2164"
		}`,
	})
	defer server.Close()

	got, err := client.GetLoadBalancer("a1bd123c-b7e2-4d4f-9fda-7940c7e06b38")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &LoadBalancer{
		ID:                    "a1bd123c-b7e2-4d4f-9fda-7940c7e06b38",
		Name:                  "test-lb-updated",
		ServiceName:           "updated",
		NetworkID:             "b064d568-5869-427c-827a-77d48cde6a2e",
		Algorithm:             "round_robin",
		ExternalTrafficPolicy: "Cluster",
		Backends: []LoadBalancerBackend{
			{
				IP:         "192.168.1.3",
				Protocol:   "TCP",
				SourcePort: 80,
				TargetPort: 31579,
			},
			{
				IP:         "192.168.1.4",
				Protocol:   "TCP",
				SourcePort: 80,
				TargetPort: 31579,
			},
		},
		FirewallID: "9717fb32-dc0b-49e9-8265-5c84863e2164",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}
func TestDeleteLoadBalancer(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/loadbalancers/12345": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteLoadBalancer("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

const netLoadBalancerJSON = `{
	"id": "lb-1",
	"name": "web-lb",
	"service_name": "web",
	"network_id": "net-1",
	"algorithm": "round_robin",
	"backends": [{"ip": "10.0.0.5", "protocol": "TCP", "source_port": 80, "target_port": 8080, "health_check_port": 8081}],
	"instance_pools": [{"tags": ["web"], "names": ["web-1"], "protocol": "TCP", "source_port": 443, "target_port": 8443, "health_check": {"port": 8444, "path": "/healthz"}}],
	"external_traffic_policy": "Local",
	"session_affinity": "ClientIP",
	"session_affinity_config_timeout": 600,
	"enable_proxy_protocol": "send-proxy",
	"public_ip": "74.220.1.1",
	"private_ip": "10.0.0.2",
	"firewall_id": "fw-1",
	"cluster_id": "cluster-1",
	"state": "available",
	"reserved_ip_id": "ip-1",
	"reserved_ip_name": "web-ip",
	"reserved_ip": "74.220.1.1",
	"max_concurrent_requests": 10000,
	"options": {"server_timeout": "60s", "client_timeout": "30s"}
}`

var netLoadBalancer = LoadBalancer{
	ID:          "lb-1",
	Name:        "web-lb",
	ServiceName: "web",
	NetworkID:   "net-1",
	Algorithm:   "round_robin",
	Backends:    []LoadBalancerBackend{{IP: "10.0.0.5", Protocol: "TCP", SourcePort: 80, TargetPort: 8080, HealthCheckPort: 8081}},
	InstancePool: []InstancePool{{
		Tags:        []string{"web"},
		Names:       []string{"web-1"},
		Protocol:    "TCP",
		SourcePort:  443,
		TargetPort:  8443,
		HealthCheck: HealthCheck{Port: 8444, Path: "/healthz"},
	}},
	ExternalTrafficPolicy:        "Local",
	SessionAffinity:              "ClientIP",
	SessionAffinityConfigTimeout: 600,
	EnableProxyProtocol:          "send-proxy",
	PublicIP:                     "74.220.1.1",
	PrivateIP:                    "10.0.0.2",
	FirewallID:                   "fw-1",
	ClusterID:                    "cluster-1",
	State:                        "available",
	ReservedIPID:                 "ip-1",
	ReservedIPName:               "web-ip",
	ReservedIP:                   "74.220.1.1",
	MaxConcurrentRequests:        10000,
	Options:                      &LoadBalancerOptions{ServerTimeout: "60s", ClientTimeout: "30s"},
}

func netLoadBalancerConfig() *LoadBalancerConfig {
	maxRequests := 10000
	return &LoadBalancerConfig{
		Region:                       "TEST",
		Name:                         "web-lb",
		ServiceName:                  "web",
		NetworkID:                    "net-1",
		Algorithm:                    "round_robin",
		Backends:                     []LoadBalancerBackendConfig{{IP: "10.0.0.5", Protocol: "TCP", SourcePort: 80, TargetPort: 8080, HealthCheckPort: 8081}},
		InstancePools:                []LoadBalancerInstancePoolConfig{{Tags: []string{"web"}, Names: []string{"web-1"}, Protocol: "TCP", SourcePort: 443, TargetPort: 8443, HealthCheck: HealthCheck{Port: 8444, Path: "/healthz"}}},
		ExternalTrafficPolicy:        "Local",
		SessionAffinity:              "ClientIP",
		SessionAffinityConfigTimeout: 600,
		EnableProxyProtocol:          "send-proxy",
		ClusterID:                    "cluster-1",
		FirewallID:                   "fw-1",
		FirewallRules:                "80,443",
		MaxConcurrentRequests:        &maxRequests,
		LoadBalancerOptions:          &LoadBalancerOptions{ServerTimeout: "60s", ClientTimeout: "30s"},
	}
}

const netLoadBalancerConfigBody = `{
	"region": "TEST",
	"name": "web-lb",
	"service_name": "web",
	"network_id": "net-1",
	"algorithm": "round_robin",
	"backends": [{"ip": "10.0.0.5", "protocol": "TCP", "source_port": 80, "target_port": 8080, "health_check_port": 8081}],
	"instance_pools": [{"tags": ["web"], "names": ["web-1"], "protocol": "TCP", "source_port": 443, "target_port": 8443, "health_check": {"port": 8444, "path": "/healthz"}}],
	"external_traffic_policy": "Local",
	"session_affinity": "ClientIP",
	"session_affinity_config_timeout": 600,
	"enable_proxy_protocol": "send-proxy",
	"cluster_id": "cluster-1",
	"firewall_id": "fw-1",
	"firewall_rule": "80,443",
	"max_concurrent_requests": 10000,
	"options": {"server_timeout": "60s", "client_timeout": "30s"}
}`

func netLoadBalancerUpdateConfig() *LoadBalancerUpdateConfig {
	maxRequests := 500
	return &LoadBalancerUpdateConfig{
		Region:                "TEST",
		Name:                  "web-lb",
		Algorithm:             "least_connections",
		Backends:              []LoadBalancerBackendConfig{{IP: "10.0.0.6", SourcePort: 80, TargetPort: 8080}},
		ExternalTrafficPolicy: "Cluster",
		FirewallID:            "fw-2",
		MaxConcurrentRequests: &maxRequests,
		LoadBalancerOptions:   &LoadBalancerOptions{ServerTimeout: "90s"},
	}
}

const netLoadBalancerUpdateBody = `{
	"region": "TEST",
	"name": "web-lb",
	"algorithm": "least_connections",
	"backends": [{"ip": "10.0.0.6", "source_port": 80, "target_port": 8080}],
	"external_traffic_policy": "Cluster",
	"firewall_id": "fw-2",
	"max_concurrent_requests": 500,
	"options": {"server_timeout": "90s"}
}`

const netFindLoadBalancersJSON = `[
	{"id":"net-aaa111","name":"web-frontend"},
	{"id":"net-bbb222","name":"web"},
	{"id":"net-ccc333","name":"db"},
	{"id":"net-ddd444","name":"web-backend"}
]`

func TestLoadBalancerRequests(t *testing.T) {
	lb := netLoadBalancer
	runNetCases(t, []netCase{
		{
			name:  "ListLoadBalancers",
			calls: []apiCall{{Method: "GET", Path: "/v2/loadbalancers", Response: "[" + netLoadBalancerJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.ListLoadBalancers() },
			want:  []LoadBalancer{lb},
		},
		{
			name:  "GetLoadBalancer",
			calls: []apiCall{{Method: "GET", Path: "/v2/loadbalancers/lb-1", Response: netLoadBalancerJSON}},
			run:   func(c *Client) (any, error) { return c.GetLoadBalancer("lb-1") },
			want:  &lb,
		},
		{
			name:  "FindLoadBalancer",
			calls: []apiCall{{Method: "GET", Path: "/v2/loadbalancers", Response: "[" + netLoadBalancerJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.FindLoadBalancer("web-lb") },
			want:  &lb,
		},
		{
			name:  "CreateLoadBalancer",
			calls: []apiCall{{Method: "POST", Path: "/v2/loadbalancers", Body: netLoadBalancerConfigBody, Response: netLoadBalancerJSON}},
			run:   func(c *Client) (any, error) { return c.CreateLoadBalancer(netLoadBalancerConfig()) },
			want:  &lb,
		},
		{
			name:  "UpdateLoadBalancer",
			calls: []apiCall{{Method: "PUT", Path: "/v2/loadbalancers/lb-1", Body: netLoadBalancerUpdateBody, Response: netLoadBalancerJSON}},
			run:   func(c *Client) (any, error) { return c.UpdateLoadBalancer("lb-1", netLoadBalancerUpdateConfig()) },
			want:  &lb,
		},
		{
			name:  "DeleteLoadBalancer",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/loadbalancers/lb-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteLoadBalancer("lb-1") },
			want:  netSuccess,
		},
	})
}

func TestFindLoadBalancerMatching(t *testing.T) {
	list := apiCall{Method: "GET", Path: "/v2/loadbalancers", Response: netFindLoadBalancersJSON}
	runNetFindCases(t, list, func(c *Client, search string) (string, error) {
		lb, err := c.FindLoadBalancer(search)
		if err != nil {
			return "", err
		}
		return lb.ID, nil
	}, netFindByIDOrName)
}
