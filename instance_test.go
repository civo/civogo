package civogo

import (
	"errors"
	"net/url"
	"strconv"
	"testing"
	"time"
)

func TestListInstances(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/instances": `{"page": 1, "per_page": 20, "pages": 1, "items":[{"id": "12345", "hostname": "foo.example.com"}]}`,
	})
	defer server.Close()

	items, err := client.ListAllInstances()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if items[0].ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", items[0].ID)
	}
}

func TestFindInstance(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/instances": `
		{
			"page": 1,
			"per_page": 20,
			"pages": 1,
			"items": [
				{
					"id": "12345",
					"hostname": "foo.example.com"
				}, 
				{
					"id": "67890",
					"hostname": "bar.zip.com"
				},
				{
					"id": "98765",
					"hostname": "baz.zip.com"
				},
				{
					"id": "43210",
					"hostname": "zip.com"
				}
			]
		}`,
	})
	defer server.Close()

	got, _ := client.FindInstance("45")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindInstance("89")
	if got.ID != "67890" {
		t.Errorf("Expected %s, got %s", "67890", got.ID)
	}

	got, _ = client.FindInstance("foo")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindInstance("bar")
	if got.ID != "67890" {
		t.Errorf("Expected %s, got %s", "67890", got.ID)
	}

	got, _ = client.FindInstance("baz.zip.com")
	if got.ID != "98765" {
		t.Errorf("Expected %s, got %s", "98765", got.ID)
	}

	_, err := client.FindInstance("com")
	if err.Error() != "MultipleMatchesError: unable to find com because there were multiple matches" {
		t.Errorf("Expected %s, got %s", "unable to find com because there were multiple matches", err.Error())
	}

	got, _ = client.FindInstance("zip.com")
	if got.ID != "43210" {
		t.Errorf("Expected %s, got %s", "43210", got.ID)
	}

	_, err = client.FindInstance("missing")
	if err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected %s, got %s", "unable to find missing, zero matches", err.Error())
	}
}

func TestListInstancesWithPage(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/instances?page=2&per_page=10": `{"page": 1, "per_page": 20, "pages": 2, "items":[{"id": "12345", "hostname": "foo.example.com"}]}`,
	})
	defer server.Close()

	got, err := client.ListInstances(2, 10)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	if got.Items[0].ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.Items[0].ID)
	}
	if got.Page != 1 {
		t.Errorf("Expected %d, got %d", 1, got.Page)
	}
	if got.Pages != 2 {
		t.Errorf("Expected %d, got %d", 2, got.Pages)
	}
	if got.PerPage != 20 {
		t.Errorf("Expected %d, got %d", 20, got.PerPage)
	}
}

func TestGetInstance(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/instances/12345": `{"id": "12345", "hostname": "foo.example.com", "ipv6":"::1234:5678:9abc:def0"}`,
	})
	defer server.Close()

	got, err := client.GetInstance("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}
	if got.Hostname != "foo.example.com" {
		t.Errorf("Expected %s, got %s", "foo.example.com", got.Hostname)
	}
	if got.IPv6 != "::1234:5678:9abc:def0" {
		t.Errorf("Expected %s, got %s", "::1234:5678:9abc:def0", got.IPv6)
	}
}

func TestNewInstanceConfig(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/networks":    `[{"id": "1", "default": true, "name": "Default Network"}]`,
		"/v2/disk_images": `[{ "ID": "77bea4dd-bfd4-492c-823d-f92eb6dd962d", "Name": "ubuntu-focal", "Version": "20.04", "State": "available", "Distribution": "ubuntu", "Description": "", "Label": "focal" }]`,
		"/v2/sshkeys":     `{"items":[{"id": "4", "name": "RSA Key", "default": true}]}`,
	})
	defer server.Close()

	got, err := client.NewInstanceConfig()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.Hostname == "" {
		t.Errorf("Expected hostname not to be blank, but it was")
	}
	if got.NetworkID != "1" {
		t.Errorf("Expected %s, got %s", "1", got.NetworkID)
	}
	if got.Count != 1 {
		t.Errorf("Expected %d, got %d", 1, got.Count)
	}
	if got.FirewallID != "" {
		t.Errorf("Expected firewall ID to be blank, but got %s", got.FirewallID)
	}
}

func TestCreateInstance(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/instances": `{
		  "id": "b177ae0e-60fa-11e5-be02-5cf9389be614",
		  "openstack_server_id": "369588f7-de40-4eca-bc8d-4c2dbc1cc7f3",
		  "hostname": "b177ae0e-60fa-11e5-be02-5cf9389be614.clients.civo.com",
		  "reverse_dns": null,
		  "size": "g2.xsmall",
		  "region": "lon1",
		  "network_id": "12345",
		  "private_ip": "10.0.0.4",
		  "public_ip": "31.28.66.181",
		  "pseudo_ip": "172.31.0.230",
		  "template_id": "2",
		  "snapshot_id": null,
		  "initial_user": "civo",
		  "initial_password": "password_here",
		  "ssh_key": "61f1b5c8-2c87-4cc7-b1af-6278f3050a28",
		  "ssh_key_id": "816014bd-55de-446a-aedd-2059ff12bb79",
		  "status": "ACTIVE",
		  "notes": null,
		  "firewall_id": "default",
		  "tags": [
			"web",
			"main",
			"linux"
		  ],
		  "civostatsd_token": "f84d920f-c74b-4b48-a21e-5ff7a671e5f9",
		  "civostatsd_stats": null,
		  "civostatsd_stats_per_minute": [],
		  "civostatsd_stats_per_hour": [],
		  "openstack_image_id": null,
		  "rescue_password": null,
		  "volume_backed": true,
		  "script": "#!/bin/bash\necho 'Hello world'",
		  "created_at": "2015-09-20T19:31:36+00:00"
		}`,
	})
	defer server.Close()

	config := &InstanceConfig{
		Hostname:   "b177ae0e-60fa-11e5-be02-5cf9389be614.clients.civo.com",
		Size:       "g2.xsmall",
		NetworkID:  "12345",
		TemplateID: "2",
		SSHKeyID:   "61f1b5c8-2c87-4cc7-b1af-6278f3050a28",
		TagsList:   "web main linux",
	}

	got, err := client.CreateInstance(config)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	if got.Hostname != "b177ae0e-60fa-11e5-be02-5cf9389be614.clients.civo.com" {
		t.Errorf("Expected %s, got %s", "b177ae0e-60fa-11e5-be02-5cf9389be614.clients.civo.com", got.NetworkID)
	}
	if got.NetworkID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.NetworkID)
	}
	if got.TemplateID != "2" {
		t.Errorf("Expected %s, got %s", "2", got.TemplateID)
	}
	if got.SSHKey != "61f1b5c8-2c87-4cc7-b1af-6278f3050a28" {
		t.Errorf("Expected %s, got %s", "61f1b5c8-2c87-4cc7-b1af-6278f3050a28", got.SSHKey)
	}
	if got.SSHKeyID != "816014bd-55de-446a-aedd-2059ff12bb79" {
		t.Errorf("Expected %s, got %s", "61f1b5c8-2c87-4cc7-b1af-6278f3050a28", got.SSHKey)
	}
}

func TestSetInstanceTags(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/instances/12345/tags": `{
			"result": "success"
		}`,
	})
	defer server.Close()

	got, err := client.SetInstanceTags(&Instance{ID: "12345"}, "prod lamp")
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestUpdateInstance(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "PUT",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  `{"hostname":"dummy.example.com","notes":"my notes","reverse_dns":"dummy-reverse.example.com", "subnets": ["test-subnet-1", "test-subnet-2"]}`,
					URL:          "/v2/instances/12345",
					ResponseBody: `{"result": "success"}`,
				},
			},
		},
	})
	defer server.Close()

	i := Instance{
		ID:         "12345",
		Hostname:   "dummy.example.com",
		ReverseDNS: "dummy-reverse.example.com",
		Notes:      "my notes",
	}
	got, err := client.UpdateInstance(&i)
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestDeleteInstance(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "DELETE",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  "",
					URL:          "/v2/instances/12345",
					ResponseBody: `{"result": "success"}`,
				},
			},
		},
	})
	defer server.Close()

	got, err := client.DeleteInstance("12345")
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestDeleteInstanceVncSession(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "DELETE",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  "",
					URL:          "/v2/instances/12345/vnc",
					ResponseBody: `{"result": "ok"}`,
				},
			},
		},
	})
	defer server.Close()

	got, err := client.DeleteInstanceVncSession("12345")
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestRebootInstance(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "POST",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  "",
					URL:          "/v2/instances/12345/hard_reboots",
					ResponseBody: `{"result": "success"}`,
				},
			},
		},
	})
	defer server.Close()

	got, err := client.RebootInstance("12345")
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestHardRebootInstance(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "POST",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  "",
					URL:          "/v2/instances/12345/hard_reboots",
					ResponseBody: `{"result": "success"}`,
				},
			},
		},
	})
	defer server.Close()

	got, err := client.HardRebootInstance("12345")
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestSoftRebootInstance(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "POST",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  "",
					URL:          "/v2/instances/12345/soft_reboots",
					ResponseBody: `{"result": "success"}`,
				},
			},
		},
	})
	defer server.Close()

	got, err := client.SoftRebootInstance("12345")
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestStopInstance(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "PUT",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  "",
					URL:          "/v2/instances/12345/stop",
					ResponseBody: `{"result": "success"}`,
				},
			},
		},
	})
	defer server.Close()

	got, err := client.StopInstance("12345")
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestStartInstance(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "PUT",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  "",
					URL:          "/v2/instances/12345/start",
					ResponseBody: `{"result": "success"}`,
				},
			},
		},
	})
	defer server.Close()

	got, err := client.StartInstance("12345")
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestUpgradeInstance(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "PUT",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  `{"size":"g99.huge"}`,
					URL:          "/v2/instances/12345/resize",
					ResponseBody: `{"result": "success"}`,
				},
			},
		},
	})
	defer server.Close()

	got, err := client.UpgradeInstance("12345", "g99.huge")
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestMovePublicIPToInstance(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "PUT",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  `""`,
					URL:          "/v2/instances/12345/ip/1.2.3.4",
					ResponseBody: `{"result": "success"}`,
				},
			},
		},
	})
	defer server.Close()

	got, err := client.MovePublicIPToInstance("12345", "1.2.3.4")
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestGetInstanceVncStatus(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "GET",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  `""`,
					URL:          "/v2/instances/12345/vnc",
					ResponseBody: `{"uri": "https://vnc.example.com/12345", "expiration": "2025-06-02T12:00:00Z"}`,
				},
			},
		},
	})
	defer server.Close()

	got, err := client.GetInstanceVncStatus("12345")

	if got.URI != "https://vnc.example.com/12345" {
		t.Errorf("Expected URI %s, got %s", "https://vnc.example.com/12345", got.URI)
	}

	if got.Expiration != "2025-06-02T12:00:00Z" {
		t.Errorf("Expected Expiration %s, got %s", "2025-06-02T12:00:00Z", got.Expiration)
	}

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
	}
}

func TestSetInstanceFirewall(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "PUT",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  `{"firewall_id":"67890"}`,
					URL:          "/v2/instances/12345/firewall",
					ResponseBody: `{"result": "success"}`,
				},
			},
		},
	})
	defer server.Close()

	got, err := client.SetInstanceFirewall("12345", "67890")
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestEnableRecoveryMode(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/instances/12345/recovery": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.EnableRecoveryMode("12345")
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestDisableRecoveryMode(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/instances/12345/recovery": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DisableRecoveryMode("12345")
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestGetRecoveryStatus(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/instances/12345/recovery": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.GetRecoveryStatus("12345")
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestUpdateInstanceAllowedIPs(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "PUT",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  `"{"allowed_ips": ["192.168.1.10", "192.168.1.11"]"`,
					URL:          "/v2/instances/12345/allowed_ips",
					ResponseBody: `{"result": "success"}`,
				},
			},
		},
	})
	defer server.Close()

	got, err := client.UpdateInstanceAllowedIPs("12345", []string{"192.168.1.10", "192.168.1.11"})
	EnsureSuccessfulSimpleResponse(t, got, err)
}

func TestUpdateInstanceBandwidth(t *testing.T) {
	client, server, _ := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{
			Method: "PUT",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody:  `"{"network_bandwidth_limit":"10"}"`,
					URL:          "/v2/instances/12345/network_bandwidth_limit",
					ResponseBody: `{"result": "success"}`,
				},
			},
		},
	})
	defer server.Close()

	got, err := client.UpdateInstanceBandwidth("12345", 10)
	EnsureSuccessfulSimpleResponse(t, got, err)
}

const netInstanceJSON = `{
	"id": "inst-1",
	"hostname": "web-1",
	"reverse_dns": "web-1.example.com",
	"size": "g3.small",
	"region": "TEST",
	"network_id": "net-1",
	"private_ip": "10.0.0.5",
	"public_ip": "74.220.1.1",
	"source_type": "diskimage",
	"source_id": "ubuntu-noble",
	"initial_user": "civo",
	"ssh_key_id": "key-1",
	"status": "ACTIVE",
	"notes": "frontend",
	"firewall_id": "fw-1",
	"tags": ["web", "prod"],
	"cpu_cores": 1,
	"ram_mb": 2048,
	"disk_gb": 25,
	"created_at": "2024-01-02T03:04:05Z",
	"subnets": [{"id": "sub-1", "name": "backend", "network_id": "net-1"}],
	"attached_volumes": [{"id": "vol-1"}],
	"placement_rule": {"affinity_rules": [{"type": "anti", "exclusive": true, "tags": ["web"]}], "node_selector": {"zone": "a"}},
	"network_bandwidth_limit": 100,
	"allowed_ips": ["10.0.0.0/24"],
	"volume_type": "ssd"
}`

var netInstance = Instance{
	ID:              "inst-1",
	Hostname:        "web-1",
	ReverseDNS:      "web-1.example.com",
	Size:            "g3.small",
	Region:          "TEST",
	NetworkID:       "net-1",
	PrivateIP:       "10.0.0.5",
	PublicIP:        "74.220.1.1",
	SourceType:      "diskimage",
	SourceID:        "ubuntu-noble",
	InitialUser:     "civo",
	SSHKeyID:        "key-1",
	Status:          "ACTIVE",
	Notes:           "frontend",
	FirewallID:      "fw-1",
	Tags:            []string{"web", "prod"},
	CPUCores:        1,
	RAMMegabytes:    2048,
	DiskGigabytes:   25,
	CreatedAt:       time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
	Subnets:         []Subnet{{ID: "sub-1", Name: "backend", NetworkID: "net-1"}},
	AttachedVolumes: []AttachedVolume{{ID: "vol-1"}},
	PlacementRule: PlacementRule{
		AffinityRules: []AffinityRule{{Type: "anti", Exclusive: true, Tags: []string{"web"}}},
		NodeSelector:  map[string]string{"zone": "a"},
	},
	NetworkBandwidthLimit: 100,
	AllowedIPs:            []string{"10.0.0.0/24"},
	VolumeType:            "ssd",
}

func netInstancePage(page, pages int, items string) string {
	return `{"page":` + strconv.Itoa(page) + `,"per_page":100,"pages":` + strconv.Itoa(pages) + `,"items":[` + items + `]}`
}

var netAllInstancesQuery = url.Values{"page": {"1"}, "per_page": {"100"}}

const netFindInstancesItems = `
	{"id":"net-aaa111","hostname":"web-frontend"},
	{"id":"net-bbb222","hostname":"web"},
	{"id":"net-ccc333","hostname":"db"},
	{"id":"net-ddd444","hostname":"web-backend"}`

func netInstanceConfig() *InstanceConfig {
	return &InstanceConfig{
		Count:            1,
		Hostname:         "web-1",
		ReverseDNS:       "web-1.example.com",
		Size:             "g3.small",
		Region:           "TEST",
		PublicIPRequired: "true",
		ReservedIPv4:     "74.220.1.1",
		PrivateIPv4:      "10.0.0.5",
		NetworkID:        "net-1",
		TemplateID:       "tmpl-1",
		SourceType:       "diskimage",
		SourceID:         "ubuntu-noble",
		SnapshotID:       "",
		Subnets:          []string{"sub-1"},
		InitialUser:      "civo",
		SSHKeyID:         "key-1",
		Script:           "#!/bin/sh",
		Tags:             []string{"web", "prod"},
		FirewallID:       "fw-1",
		VolumeType:       "ssd",
		AttachedVolumes:  []AttachedVolume{{ID: "vol-1"}},
		PlacementRule: PlacementRule{
			AffinityRules: []AffinityRule{{Type: "anti", Exclusive: true, Tags: []string{"web"}}},
		},
		NetworkBandwidthLimit: 100,
		AllowedIPs:            []string{"10.0.0.0/24"},
	}
}

// netCreateInstanceBody sends the tags joined into one string.
const netCreateInstanceBody = `{
	"count": 1,
	"hostname": "web-1",
	"reverse_dns": "web-1.example.com",
	"size": "g3.small",
	"region": "TEST",
	"public_ip": "true",
	"reserved_ipv4": "74.220.1.1",
	"private_ipv4": "10.0.0.5",
	"network_id": "net-1",
	"template_id": "tmpl-1",
	"source_type": "diskimage",
	"source_id": "ubuntu-noble",
	"snapshot_id": "",
	"subnets": ["sub-1"],
	"initial_user": "civo",
	"ssh_key_id": "key-1",
	"script": "#!/bin/sh",
	"tags": "web prod",
	"firewall_id": "fw-1",
	"volume_type": "ssd",
	"attached_volumes": [{"id": "vol-1"}],
	"placement_rule": {"affinity_rules": [{"type": "anti", "exclusive": true, "tags": ["web"]}]},
	"network_bandwidth_limit": 100,
	"allowed_ips": ["10.0.0.0/24"]
}`

func TestInstanceRequests(t *testing.T) {
	instance := netInstance
	runNetCases(t, []netCase{
		{
			name:  "ListInstances",
			calls: []apiCall{{Method: "GET", Path: "/v2/instances", Response: `{"page":1,"per_page":20,"pages":3,"items":[` + netInstanceJSON + `]}`}},
			run:   func(c *Client) (any, error) { return c.ListInstances(0, 0) },
			want:  &PaginatedInstanceList{Page: 1, PerPage: 20, Pages: 3, Items: []Instance{instance}},
		},
		{
			name:  "ListInstances with page",
			calls: []apiCall{{Method: "GET", Path: "/v2/instances", Query: url.Values{"page": {"2"}, "per_page": {"20"}}, Response: `{"page":2,"per_page":20,"pages":3,"items":[` + netInstanceJSON + `]}`}},
			run:   func(c *Client) (any, error) { return c.ListInstances(2, 20) },
			want:  &PaginatedInstanceList{Page: 2, PerPage: 20, Pages: 3, Items: []Instance{instance}},
		},
		{
			name:  "ListInstances with page but no page size",
			calls: []apiCall{{Method: "GET", Path: "/v2/instances", Response: `{"page":1,"per_page":20,"pages":1,"items":[]}`}},
			run:   func(c *Client) (any, error) { return c.ListInstances(2, 0) },
			want:  &PaginatedInstanceList{Page: 1, PerPage: 20, Pages: 1, Items: []Instance{}},
		},
		{
			name:  "ListAllInstances",
			calls: []apiCall{{Method: "GET", Path: "/v2/instances", Query: netAllInstancesQuery, Response: netInstancePage(1, 1, netInstanceJSON)}},
			run:   func(c *Client) (any, error) { return c.ListAllInstances() },
			want:  []Instance{instance},
		},
		{
			name: "ListAllInstances across pages",
			calls: []apiCall{
				{Method: "GET", Path: "/v2/instances", Query: netAllInstancesQuery, Response: netInstancePage(1, 2, netInstanceJSON)},
				{Method: "GET", Path: "/v2/instances", Query: url.Values{"page": {"2"}, "per_page": {"100"}}, Response: netInstancePage(2, 2, `{"id":"inst-2","hostname":"web-2"}`)},
			},
			run:  func(c *Client) (any, error) { return c.ListAllInstances() },
			want: []Instance{instance, {ID: "inst-2", Hostname: "web-2"}},
		},
		{
			name:  "FindInstance",
			calls: []apiCall{{Method: "GET", Path: "/v2/instances", Query: netAllInstancesQuery, Response: netInstancePage(1, 1, netInstanceJSON)}},
			run:   func(c *Client) (any, error) { return c.FindInstance("web-1") },
			want:  &instance,
		},
		{
			name:  "GetInstance",
			calls: []apiCall{{Method: "GET", Path: "/v2/instances/inst-1", Response: netInstanceJSON}},
			run:   func(c *Client) (any, error) { return c.GetInstance("inst-1") },
			want:  &instance,
		},
		{
			name:  "NewInstanceConfig",
			calls: []apiCall{{Method: "GET", Path: "/v2/networks", Response: `[{"id":"net-0"},{"id":"net-1","default":true}]`}},
			run: func(c *Client) (any, error) {
				config, err := c.NewInstanceConfig()
				if err != nil {
					return nil, err
				}
				if config.Hostname == "" {
					return nil, errors.New("hostname is blank")
				}
				config.Hostname = ""
				return config, nil
			},
			want: &InstanceConfig{
				Count:            1,
				Region:           "TEST",
				PublicIPRequired: "true",
				NetworkID:        "net-1",
				InitialUser:      DefaultInstanceUser,
				Tags:             []string{""},
			},
		},
		{
			name:  "CreateInstance",
			calls: []apiCall{{Method: "POST", Path: "/v2/instances", Body: netCreateInstanceBody, Response: netInstanceJSON}},
			run:   func(c *Client) (any, error) { return c.CreateInstance(netInstanceConfig()) },
			want:  &instance,
		},
		{
			name:  "SetInstanceTags",
			calls: []apiCall{{Method: "PUT", Path: "/v2/instances/inst-1/tags", Body: `{"tags":"web prod","region":"TEST"}`, Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.SetInstanceTags(&Instance{ID: "inst-1"}, "web prod") },
			want:  netSuccess,
		},
		{
			name: "UpdateInstance",
			calls: []apiCall{{
				Method:   "PUT",
				Path:     "/v2/instances/inst-1",
				Body:     `{"hostname":"web-1","reverse_dns":"web-1.example.com","notes":"frontend","region":"TEST","public_ip":"74.220.1.1","subnets":[{"id":"sub-1","network_id":"net-1"}]}`,
				Response: `{"result":"success"}`,
			}},
			run: func(c *Client) (any, error) {
				return c.UpdateInstance(&Instance{
					ID:         "inst-1",
					Hostname:   "web-1",
					ReverseDNS: "web-1.example.com",
					Notes:      "frontend",
					PublicIP:   "74.220.1.1",
					Subnets:    []Subnet{{ID: "sub-1", NetworkID: "net-1"}},
				})
			},
			want: netSuccess,
		},
		{
			name: "UpdateInstance without notes",
			calls: []apiCall{{
				Method:   "PUT",
				Path:     "/v2/instances/inst-1",
				Body:     `{"hostname":"web-1","reverse_dns":"","notes":"","notes_delete":"true","region":"TEST","public_ip":"","subnets":null}`,
				Response: `{"result":"success"}`,
			}},
			run:  func(c *Client) (any, error) { return c.UpdateInstance(&Instance{ID: "inst-1", Hostname: "web-1"}) },
			want: netSuccess,
		},
		{
			name:  "GetInstanceVnc",
			calls: []apiCall{{Method: "PUT", Path: "/v2/instances/inst-1/vnc", Body: `{"region":"TEST"}`, Response: `{"uri":"https://vnc.example.com/1","duration":"1h"}`}},
			run:   func(c *Client) (any, error) { return c.GetInstanceVnc("inst-1") },
			want:  CreateInstanceVncResp{URI: "https://vnc.example.com/1", Duration: "1h"},
		},
		{
			name: "GetInstanceVnc with duration",
			calls: []apiCall{{
				Method:   "PUT",
				Path:     "/v2/instances/inst-1/vnc",
				Query:    url.Values{"duration": {"30m"}},
				Body:     `{"region":"TEST"}`,
				Response: `{"uri":"https://vnc.example.com/1","duration":"30m"}`,
			}},
			run:  func(c *Client) (any, error) { return c.GetInstanceVnc("inst-1", "30m") },
			want: CreateInstanceVncResp{URI: "https://vnc.example.com/1", Duration: "30m"},
		},
		{
			name:  "GetInstanceVnc with empty duration",
			calls: []apiCall{{Method: "PUT", Path: "/v2/instances/inst-1/vnc", Body: `{"region":"TEST"}`, Response: `{"uri":"https://vnc.example.com/1","duration":"1h"}`}},
			run:   func(c *Client) (any, error) { return c.GetInstanceVnc("inst-1", "") },
			want:  CreateInstanceVncResp{URI: "https://vnc.example.com/1", Duration: "1h"},
		},
		{
			name:  "GetInstanceVncStatus",
			calls: []apiCall{{Method: "GET", Path: "/v2/instances/inst-1/vnc", Response: `{"uri":"https://vnc.example.com/1","expiration":"2024-01-02T04:04:05Z"}`}},
			run:   func(c *Client) (any, error) { return c.GetInstanceVncStatus("inst-1") },
			want:  &InstanceVnc{URI: "https://vnc.example.com/1", Expiration: "2024-01-02T04:04:05Z"},
		},
		{
			name:  "DeleteInstanceVncSession",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/instances/inst-1/vnc", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteInstanceVncSession("inst-1") },
			want:  netSuccess,
		},
		{
			name:  "DeleteInstance",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/instances/inst-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteInstance("inst-1") },
			want:  netSuccess,
		},
		{
			name:  "RebootInstance",
			calls: []apiCall{{Method: "POST", Path: "/v2/instances/inst-1/hard_reboots", Body: `{"region":"TEST"}`, Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.RebootInstance("inst-1") },
			want:  netSuccess,
		},
		{
			name:  "HardRebootInstance",
			calls: []apiCall{{Method: "POST", Path: "/v2/instances/inst-1/hard_reboots", Body: `{"region":"TEST"}`, Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.HardRebootInstance("inst-1") },
			want:  netSuccess,
		},
		{
			name:  "SoftRebootInstance",
			calls: []apiCall{{Method: "POST", Path: "/v2/instances/inst-1/soft_reboots", Body: `{"region":"TEST"}`, Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.SoftRebootInstance("inst-1") },
			want:  netSuccess,
		},
		{
			name:  "StopInstance",
			calls: []apiCall{{Method: "PUT", Path: "/v2/instances/inst-1/stop", Body: `{"region":"TEST"}`, Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.StopInstance("inst-1") },
			want:  netSuccess,
		},
		{
			name:  "StartInstance",
			calls: []apiCall{{Method: "PUT", Path: "/v2/instances/inst-1/start", Body: `{"region":"TEST"}`, Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.StartInstance("inst-1") },
			want:  netSuccess,
		},
		{
			name:  "UpgradeInstance",
			calls: []apiCall{{Method: "PUT", Path: "/v2/instances/inst-1/resize", Body: `{"size":"g3.large","region":"TEST"}`, Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.UpgradeInstance("inst-1", "g3.large") },
			want:  netSuccess,
		},
		{
			name:  "MovePublicIPToInstance",
			calls: []apiCall{{Method: "PUT", Path: "/v2/instances/inst-1/ip/74.220.1.1", Body: `""`, Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.MovePublicIPToInstance("inst-1", "74.220.1.1") },
			want:  netSuccess,
		},
		{
			name:  "SetInstanceFirewall",
			calls: []apiCall{{Method: "PUT", Path: "/v2/instances/inst-1/firewall", Body: `{"firewall_id":"fw-1","region":"TEST"}`, Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.SetInstanceFirewall("inst-1", "fw-1") },
			want:  netSuccess,
		},
		{
			name:  "EnableRecoveryMode",
			calls: []apiCall{{Method: "PUT", Path: "/v2/instances/inst-1/recovery", Query: url.Values{"region": {"TEST"}}, Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.EnableRecoveryMode("inst-1") },
			want:  netSuccess,
		},
		{
			name:  "DisableRecoveryMode",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/instances/inst-1/recovery", Query: url.Values{"region": {"TEST"}}, Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DisableRecoveryMode("inst-1") },
			want:  netSuccess,
		},
		{
			name:  "GetRecoveryStatus",
			calls: []apiCall{{Method: "GET", Path: "/v2/instances/inst-1/recovery", Response: `{"result":"enabled"}`}},
			run:   func(c *Client) (any, error) { return c.GetRecoveryStatus("inst-1") },
			want:  &SimpleResponse{Result: "enabled"},
		},
		{
			name:  "UpdateInstanceAllowedIPs",
			calls: []apiCall{{Method: "PUT", Path: "/v2/instances/inst-1/allowed_ips", Body: `{"allowed_ips":["10.0.0.0/24","10.1.0.5/32"]}`, Response: `{"result":"success"}`}},
			run: func(c *Client) (any, error) {
				return c.UpdateInstanceAllowedIPs("inst-1", []string{"10.0.0.0/24", "10.1.0.5/32"})
			},
			want: netSuccess,
		},
		{
			name:  "UpdateInstanceBandwidth",
			calls: []apiCall{{Method: "PUT", Path: "/v2/instances/inst-1/network_bandwidth_limit", Body: `{"network_bandwidth_limit":250}`, Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.UpdateInstanceBandwidth("inst-1", 250) },
			want:  netSuccess,
		},
	})
}

func TestNewInstanceConfigWithoutDefaultNetwork(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/networks", Response: `[{"id":"net-0"}]`})
	if _, err := client.NewInstanceConfig(); err == nil {
		t.Error("got nil error when no network is the default")
	}
}

func TestFindInstanceMatching(t *testing.T) {
	list := apiCall{Method: "GET", Path: "/v2/instances", Query: netAllInstancesQuery, Response: netInstancePage(1, 1, netFindInstancesItems)}
	runNetFindCases(t, list, func(c *Client, search string) (string, error) {
		i, err := c.FindInstance(search)
		if err != nil {
			return "", err
		}
		return i.ID, nil
	}, netFindByIDOrName)
}
