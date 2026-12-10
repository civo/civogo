package civogo

import (
	"errors"
	"reflect"
	"testing"
)

func TestListFirewalls(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/firewalls": `[{"id": "12345", "name": "instance-123456", "rules_count": 3, "instance_count": 10, "cluster_count": 2,	"loadbalancer_count": 1}, {"id": "67789", "name": "instance-7890", "rules_count": 1, "instance_count": 2, "cluster_count": 1, "loadbalancer_count": 0}]`,
	})
	defer server.Close()
	got, err := client.ListFirewalls()

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := []Firewall{{ID: "12345", Name: "instance-123456", RulesCount: 3, InstanceCount: 10, ClusterCount: 2, LoadBalancerCount: 1}, {ID: "67789", Name: "instance-7890", RulesCount: 1, InstanceCount: 2, ClusterCount: 1, LoadBalancerCount: 0}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestFindFirewall(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/firewalls": `[{"id": "12345", "name": "web-instance", "rules_count": 3, "instance_count": 10, "cluster_count": 2,	"loadbalancer_count": 1, "region": "lon1"}, {"id": "67789", "name": "web-node", "rules_count": 1, "instances_count": 2, "region": "lon1"}]`,
	})
	defer server.Close()

	got, _ := client.FindFirewall("45")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindFirewall("89")
	if got.ID != "67789" {
		t.Errorf("Expected %s, got %s", "67789", got.ID)
	}

	got, _ = client.FindFirewall("inst")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindFirewall("nod")
	if got.ID != "67789" {
		t.Errorf("Expected %s, got %s", "67789", got.ID)
	}

	_, err := client.FindFirewall("web")
	if err.Error() != "MultipleMatchesError: unable to find web because there were multiple matches" {
		t.Errorf("Expected %s, got %s", "unable to find web because there were multiple matches", err.Error())
	}

	_, err = client.FindFirewall("missing")
	if err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected %s, got %s", "unable to find missing, zero matches", err.Error())
	}
}

func TestNewFirewall(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "POST",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  `{"name":"fw-mail","region":"LON1","network_id":"1234-5698-9874-98","create_rules":true}`,
					URL:          "/v2/firewalls",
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
	got, err := client.NewFirewall(firewallConfig)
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

func TestNewFirewallWithRules(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "GET",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  ``,
					URL:          "/v2/firewalls",
					ResponseBody: `[{"id":"76cc107f-fbef-4e2b-b97f-f5d34f4075d3","name":"fw-mail","account_id":"eaef1dd6-1cec-4d9c-8480-96452bd94dea","rules_count": 3,"instance_count": 1,"cluster_count": 1,"loadbalancer_count": 0,"default":"false","label":"www","network_id":"ef7cf1ab-ecee-407a-b7ac-e134614647e2","rules":[{"id":"9e0745f9-3dbb-48e6-b510-4163e4b6722d","protocol":"tcp","start_port":"1","cidr":["0.0.0.0/0"],"direction":"ingress","label":"All TCP ports open","end_port":"65535","action":"allow","ports":"1-65535"}]}]`,
				},
			},
		},
	})
	defer server.Close()

	got, err := client.FindFirewall("76cc107f-fbef-4e2b-b97f-f5d34f4075d3")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := Firewall{
		ID:                "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
		Name:              "fw-mail",
		RulesCount:        3,
		InstanceCount:     1,
		ClusterCount:      1,
		LoadBalancerCount: 0,
		NetworkID:         "ef7cf1ab-ecee-407a-b7ac-e134614647e2",
		Rules: []FirewallRule{
			{
				ID:        "9e0745f9-3dbb-48e6-b510-4163e4b6722d",
				Protocol:  "tcp",
				StartPort: "1",
				EndPort:   "65535",
				Cidr:      []string{"0.0.0.0/0"},
				Direction: "ingress",
				Action:    "allow",
				Label:     "All TCP ports open",
				Ports:     "1-65535",
			},
		},
	}

	if expected.ID != got.ID {
		t.Errorf("Expected %s, got %s", expected.ID, got.ID)
	}

	if len(expected.Rules) != len(got.Rules) {
		t.Errorf("Expected %d, got %d", len(expected.Rules), len(got.Rules))
	}
}

func TestRenameFirewall(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/firewalls/12346": `{"result": "success"}`,
	})
	defer server.Close()
	rename := &FirewallConfig{
		Name: "new_name",
	}
	got, err := client.RenameFirewall("12346", rename)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteFirewall(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/firewalls/12346": `{"result": "success"}`,
	})
	defer server.Close()
	got, err := client.DeleteFirewall("12346")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestNewFirewallRule(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/firewalls/78901/rules": `{
		  "id": "123456",
		  "firewall_id": "78901",
		  "openstack_security_group_rule_id": null,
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
	got, err := client.NewFirewallRule(cfg)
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

	if expected.StartPort != got.StartPort {
		t.Errorf("Expected %s, got %s", expected.StartPort, got.StartPort)
	}

	if expected.EndPort != got.EndPort {
		t.Errorf("Expected %s, got %s", expected.EndPort, got.EndPort)
	}

	if !reflect.DeepEqual(expected.Cidr, got.Cidr) {
		t.Errorf("Expected %q, got %q", expected.Cidr, got.Cidr)
	}

	if expected.Direction != got.Direction {
		t.Errorf("Expected %s, got %s", expected.Direction, got.Direction)
	}

	if expected.Label != got.Label {
		t.Errorf("Expected %s, got %s", expected.Label, got.Label)
	}
}

func TestFindFirewallRule(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/firewalls/22/rules": `[{
			"id": "21",
			"firewall_id": "22",
			"openstack_security_group_rule_id": null,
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
			"openstack_security_group_rule_id": null,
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

	got, _ := client.FindFirewallRule("22", "21")
	if got.ID != "21" {
		t.Errorf("Expected %s, got %s", "1", got.ID)
	}

	got, _ = client.FindFirewallRule("22", "22")
	if got.ID != "22" {
		t.Errorf("Expected %s, got %s", "2", got.ID)
	}

	_, err := client.FindFirewallRule("22", "2")
	if err.Error() != "MultipleMatchesError: unable to find 2 because there were multiple matches" {
		t.Errorf("Expected %s, got %s", "unable to find 2 because there were multiple matches", err.Error())
	}

	_, err = client.FindFirewallRule("22", "missing")
	if err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected %s, got %s", "unable to find missing, zero matches", err.Error())
	}
}

func TestListFirewallRules(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/firewalls/22/rules": `[{
			"id": "1",
			"firewall_id": "22",
			"openstack_security_group_rule_id": null,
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
			"openstack_security_group_rule_id": null,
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
	got, err := client.ListFirewallRules("22")

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := []FirewallRule{{ID: "1", FirewallID: "22", Protocol: "tcp", StartPort: "443", EndPort: "443", Cidr: []string{"0.0.0.0/0"}, Direction: "ingress", Label: "My Rule", Action: "allow"}, {ID: "2", FirewallID: "22", Protocol: "tcp", StartPort: "80", EndPort: "80", Cidr: []string{"0.0.0.0/0"}, Direction: "ingress", Label: "My Rule", Action: "allow"}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteFirewallRule(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/firewalls/12346/rules/12345": `{"result": "success"}`,
	})
	defer server.Close()
	got, err := client.DeleteFirewallRule("12346", "12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

const netFirewallRuleJSON = `{"id":"rule-1","firewall_id":"fw-1","protocol":"tcp","start_port":"80","end_port":"80","cidr":["0.0.0.0/0"],"direction":"ingress","action":"allow","label":"http","ports":"80"}`

var netFirewallRule = FirewallRule{
	ID:         "rule-1",
	FirewallID: "fw-1",
	Protocol:   "tcp",
	StartPort:  "80",
	EndPort:    "80",
	Cidr:       []string{"0.0.0.0/0"},
	Direction:  "ingress",
	Action:     "allow",
	Label:      "http",
	Ports:      "80",
}

const netFirewallJSON = `{"id":"fw-1","name":"web","rules_count":1,"instance_count":2,"cluster_count":1,"loadbalancer_count":3,"network_id":"net-1","rules":[` + netFirewallRuleJSON + `]}`

var netFirewall = Firewall{
	ID:                "fw-1",
	Name:              "web",
	RulesCount:        1,
	InstanceCount:     2,
	ClusterCount:      1,
	LoadBalancerCount: 3,
	NetworkID:         "net-1",
	Rules:             []FirewallRule{netFirewallRule},
}

const netFirewallResultJSON = `{"id":"fw-1","name":"web","result":"success"}`

var netFirewallResult = &FirewallResult{ID: "fw-1", Name: "web", Result: "success"}

func netNewFirewallConfig() *FirewallConfig {
	createRules := false
	return &FirewallConfig{
		Name:        "web",
		Region:      "TEST",
		NetworkID:   "net-1",
		CreateRules: &createRules,
		Rules: []FirewallRule{{
			Protocol:  "tcp",
			StartPort: "443",
			EndPort:   "443",
			Cidr:      []string{"0.0.0.0/0"},
			Direction: "ingress",
			Action:    "allow",
			Label:     "https",
		}},
	}
}

const netNewFirewallBody = `{"name":"web","region":"TEST","network_id":"net-1","create_rules":false,"rules":[{"protocol":"tcp","start_port":"443","end_port":"443","cidr":["0.0.0.0/0"],"direction":"ingress","action":"allow","label":"https"}]}`

func netFirewallRuleConfig() *FirewallRuleConfig {
	return &FirewallRuleConfig{
		FirewallID: "fw-1",
		Protocol:   "tcp",
		StartPort:  "80",
		EndPort:    "80",
		Cidr:       []string{"0.0.0.0/0"},
		Direction:  "ingress",
		Action:     "allow",
		Label:      "http",
		Ports:      "80",
	}
}

// netFirewallRuleConfigBody includes the region the client fills in.
const netFirewallRuleConfigBody = `{"firewall_id":"fw-1","region":"TEST","protocol":"tcp","start_port":"80","end_port":"80","cidr":["0.0.0.0/0"],"direction":"ingress","action":"allow","label":"http","ports":"80"}`

const netFindRulesJSON = `[{"id":"rule-aaa111"},{"id":"rule-bbb2229"},{"id":"rule-bbb2228"},{"id":"rule-bbb222"}]`

var netFindRuleCases = []netFindCase{
	{search: "rule-bbb222", wantID: "rule-bbb222"},
	{search: "bbb", wantErr: MultipleMatchesError},
	{search: "aaa", wantID: "rule-aaa111"},
	{search: "rule-", wantErr: MultipleMatchesError},
	{search: "missing", wantErr: ZeroMatchesError},
}

const netFindFirewallsJSON = `[
	{"id":"net-aaa111","name":"web-frontend"},
	{"id":"net-bbb222","name":"web"},
	{"id":"net-ccc333","name":"db"},
	{"id":"net-ddd444","name":"web-backend"}
]`

func TestFirewallRequests(t *testing.T) {
	firewall := netFirewall
	rule := netFirewallRule
	runNetCases(t, []netCase{
		{
			name:  "ListFirewalls",
			calls: []apiCall{{Method: "GET", Path: "/v2/firewalls", Response: "[" + netFirewallJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.ListFirewalls() },
			want:  []Firewall{firewall},
		},
		{
			name:  "FindFirewall",
			calls: []apiCall{{Method: "GET", Path: "/v2/firewalls", Response: "[" + netFirewallJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.FindFirewall("web") },
			want:  &firewall,
		},
		{
			name:  "NewFirewall",
			calls: []apiCall{{Method: "POST", Path: "/v2/firewalls", Body: netNewFirewallBody, Response: netFirewallResultJSON}},
			run:   func(c *Client) (any, error) { return c.NewFirewall(netNewFirewallConfig()) },
			want:  netFirewallResult,
		},
		{
			name:  "RenameFirewall",
			calls: []apiCall{{Method: "PUT", Path: "/v2/firewalls/fw-1", Body: `{"name":"renamed","region":"TEST","network_id":""}`, Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.RenameFirewall("fw-1", &FirewallConfig{Name: "renamed"}) },
			want:  netSuccess,
		},
		{
			name:  "DeleteFirewall",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/firewalls/fw-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteFirewall("fw-1") },
			want:  netSuccess,
		},
		{
			name:  "NewFirewallRule",
			calls: []apiCall{{Method: "POST", Path: "/v2/firewalls/fw-1/rules", Body: netFirewallRuleConfigBody, Response: netFirewallRuleJSON}},
			run:   func(c *Client) (any, error) { return c.NewFirewallRule(netFirewallRuleConfig()) },
			want:  &rule,
		},
		{
			name:  "ListFirewallRules",
			calls: []apiCall{{Method: "GET", Path: "/v2/firewalls/fw-1/rules", Response: "[" + netFirewallRuleJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.ListFirewallRules("fw-1") },
			want:  []FirewallRule{rule},
		},
		{
			name:  "FindFirewallRule",
			calls: []apiCall{{Method: "GET", Path: "/v2/firewalls/fw-1/rules", Response: "[" + netFirewallRuleJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.FindFirewallRule("fw-1", "rule-1") },
			want:  &rule,
		},
		{
			name:  "DeleteFirewallRule",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/firewalls/fw-1/rules/rule-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteFirewallRule("fw-1", "rule-1") },
			want:  netSuccess,
		},
	})
}

func TestNewFirewallRuleRequiresFirewallID(t *testing.T) {
	client := newTestClient(t)
	_, err := client.NewFirewallRule(&FirewallRuleConfig{Protocol: "tcp"})
	if !errors.Is(err, IDisEmptyError) {
		t.Errorf("got error %v, want %v", err, IDisEmptyError)
	}
}

func TestFindFirewallMatching(t *testing.T) {
	list := apiCall{Method: "GET", Path: "/v2/firewalls", Response: netFindFirewallsJSON}
	runNetFindCases(t, list, func(c *Client, search string) (string, error) {
		f, err := c.FindFirewall(search)
		if err != nil {
			return "", err
		}
		return f.ID, nil
	}, netFindByIDOrName)
}

func TestFindFirewallRuleMatching(t *testing.T) {
	list := apiCall{Method: "GET", Path: "/v2/firewalls/fw-1/rules", Response: netFindRulesJSON}
	runNetFindCases(t, list, func(c *Client, search string) (string, error) {
		r, err := c.FindFirewallRule("fw-1", search)
		if err != nil {
			return "", err
		}
		return r.ID, nil
	}, netFindRuleCases)
}

func TestIsUsingDefaultRules(t *testing.T) {
	const (
		sshRule   = `{"protocol":"tcp","ports":"22","cidr":["0.0.0.0/0"],"direction":"ingress","action":"allow"}`
		httpRule  = `{"protocol":"tcp","ports":"80","cidr":["0.0.0.0/0"],"direction":"ingress","action":"allow"}`
		httpsRule = `{"protocol":"tcp","ports":"443","cidr":["0.0.0.0/0"],"direction":"ingress","action":"allow"}`
	)
	tests := []struct {
		name  string
		rules string
		want  bool
	}{
		{name: "default rules in any order", rules: "[" + httpsRule + "," + sshRule + "," + httpRule + "]", want: true},
		{name: "fewer rules", rules: "[" + sshRule + "," + httpRule + "]", want: false},
		{name: "no rules", rules: "[]", want: false},
		{name: "duplicated rule", rules: "[" + sshRule + "," + httpRule + "," + httpRule + "]", want: false},
		{name: "extra rule", rules: "[" + sshRule + "," + httpRule + "," + httpsRule + "," + httpsRule + "]", want: false},
		{name: "different port", rules: "[" + sshRule + "," + httpRule + `,{"protocol":"tcp","ports":"8443","cidr":["0.0.0.0/0"],"direction":"ingress","action":"allow"}]`, want: false},
		{name: "restricted cidr", rules: "[" + sshRule + "," + httpRule + `,{"protocol":"tcp","ports":"443","cidr":["10.0.0.0/8"],"direction":"ingress","action":"allow"}]`, want: false},
		{name: "rule without cidr", rules: "[" + sshRule + "," + httpRule + `,{"protocol":"tcp","ports":"443","direction":"ingress","action":"allow"}]`, want: false},
		{name: "egress rule", rules: "[" + sshRule + "," + httpRule + `,{"protocol":"tcp","ports":"443","cidr":["0.0.0.0/0"],"direction":"egress","action":"allow"}]`, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/firewalls/fw-1/rules", Response: tt.rules})
			got, err := client.IsUsingDefaultRules("fw-1")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsUsingDefaultRulesListError(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/firewalls/fw-1/rules", Status: 500, Response: `{"status":500}`})
	if _, err := client.IsUsingDefaultRules("fw-1"); !errors.Is(err, InternalServerError) {
		t.Errorf("got error %v, want %v", err, InternalServerError)
	}
}
