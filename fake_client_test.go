package civogo

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
)

func TestClienter(t *testing.T) {
	var c Clienter

	c, err := NewClient("foo", "NYC1")
	if err != nil {
		t.Fail()
	}

	_ = c
}

// TestIPs is a test for the IPs method.
func TestIPs(t *testing.T) {
	g := NewWithT(t)

	client, err := NewFakeClient()
	g.Expect(err).To(BeNil())

	config := &CreateIPRequest{
		Name: "test-ip",
	}

	expected := &IP{
		Name: "test-ip",
	}

	ip, err := client.NewIP(config)
	g.Expect(err).To(BeNil())
	expected.ID = ip.ID
	g.Expect(ip.Name).To(Equal(expected.Name))

	ip, err = client.GetIP(ip.ID)
	g.Expect(err).To(BeNil())
	g.Expect(ip.Name).To(Equal(expected.Name))

	ips, err := client.ListIPs()
	g.Expect(err).To(BeNil())
	g.Expect(len(ips.Items)).To(Equal(1))

	ip, err = client.FindIP(ip.ID)
	g.Expect(err).To(BeNil())
	g.Expect(ip.Name).To(Equal(expected.Name))

	resp, err := client.DeleteIP(ip.ID)
	g.Expect(err).To(BeNil())
	g.Expect(resp).To(Equal(&SimpleResponse{Result: "success"}))
}

func TestInstances(t *testing.T) {
	client, _ := NewFakeClient()

	config := &InstanceConfig{
		Count:    1,
		Hostname: "foo.example.com",
	}
	_, err := client.CreateInstance(config)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	results, err := client.ListInstances(1, 10)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if results.Page != 1 {
		t.Errorf("Expected %+v, got %+v", 1, results.Page)
		return
	}
	if results.Pages != 1 {
		t.Errorf("Expected %+v, got %+v", 1, results.Pages)
		return
	}
	if results.PerPage != 10 {
		t.Errorf("Expected %+v, got %+v", 10, results.PerPage)
		return
	}
	if len(results.Items) != 1 {
		t.Errorf("Expected %+v, got %+v", 1, len(results.Items))
		return
	}
}

// TestLoadBalancers is a test for the LoadBalancers method.
func TestLoadBalancers(t *testing.T) {
	g := NewWithT(t)

	client, err := NewFakeClient()
	g.Expect(err).To(BeNil())

	backendConfig := []LoadBalancerBackendConfig{
		{
			IP:         "192.168.1.3",
			Protocol:   "TCP",
			SourcePort: 80,
			TargetPort: 31579,
		},
	}
	config := &LoadBalancerConfig{
		Name:      "foo",
		Algorithm: "round_robin",
		Backends:  backendConfig,
	}

	backends := []LoadBalancerBackend{
		{
			IP:         "192.168.1.3",
			Protocol:   "TCP",
			SourcePort: 80,
			TargetPort: 31579,
		},
	}

	expected := &LoadBalancer{
		Name:                  "foo",
		Algorithm:             "round_robin",
		Backends:              []LoadBalancerBackend(backends),
		ExternalTrafficPolicy: "Cluster",
	}

	loadbalancer, err := client.CreateLoadBalancer(config)
	g.Expect(err).To(BeNil())
	expected.ID = loadbalancer.ID
	g.Expect(loadbalancer.Name).To(Equal(expected.Name))
	g.Expect(loadbalancer.Algorithm).To(Equal(expected.Algorithm))
	g.Expect(loadbalancer.Backends).To(Equal(expected.Backends))
	g.Expect(loadbalancer.ExternalTrafficPolicy).To(Equal(expected.ExternalTrafficPolicy))

	loadbalancer, err = client.GetLoadBalancer(loadbalancer.ID)
	g.Expect(err).To(BeNil())
	g.Expect(loadbalancer.Name).To(Equal(expected.Name))
	g.Expect(loadbalancer.Algorithm).To(Equal(expected.Algorithm))
	g.Expect(loadbalancer.Backends).To(Equal(expected.Backends))
	g.Expect(loadbalancer.ExternalTrafficPolicy).To(Equal(expected.ExternalTrafficPolicy))

	loadbalancers, err := client.ListLoadBalancers()
	g.Expect(err).To(BeNil())
	g.Expect(len(loadbalancers)).To(Equal(1))

	loadbalancer, err = client.FindLoadBalancer(loadbalancer.ID)
	g.Expect(err).To(BeNil())
	g.Expect(loadbalancer.Name).To(Equal(expected.Name))
	g.Expect(loadbalancer.Algorithm).To(Equal(expected.Algorithm))
	g.Expect(loadbalancer.Backends).To(Equal(expected.Backends))
	g.Expect(loadbalancer.ExternalTrafficPolicy).To(Equal(expected.ExternalTrafficPolicy))

	resp, err := client.DeleteLoadBalancer(loadbalancer.ID)
	g.Expect(err).To(BeNil())
	g.Expect(resp).To(Equal(&SimpleResponse{Result: "success"}))
}

// TestKubernetesClustersInstances is a test for the KubernetesClustersInstances method.
func TestKubernetesClustersInstances(t *testing.T) {
	g := NewWithT(t)

	client, err := NewFakeClient()
	g.Expect(err).To(BeNil())

	client.Clusters = []KubernetesCluster{
		{
			ID:   "9c89d8b9-463d-45f2-8928-455eb3f3726",
			Name: "foo-cluster",
			Instances: []KubernetesInstance{
				{
					ID:       "ad0dbf3f-4036-47f5-b33b-6822cf90799c0",
					Hostname: "foo",
				},
			},
		},
	}
	client.Instances = []Instance{
		{
			ID:       "ad0dbf3f-4036-47f5-b33b-6822cf90799c0",
			Hostname: "foo",
		},
	}
	instances, err := client.ListKubernetesClusterInstances("9c89d8b9-463d-45f2-8928-455eb3f3726")
	g.Expect(err).To(BeNil())
	g.Expect(len(instances)).To(Equal(1))

	instance, err := client.FindKubernetesClusterInstance("9c89d8b9-463d-45f2-8928-455eb3f3726", "ad0dbf3f-4036-47f5-b33b-6822cf90799c0")
	g.Expect(err).To(BeNil())
	g.Expect(instance.ID).To(Equal("ad0dbf3f-4036-47f5-b33b-6822cf90799c0"))
	g.Expect(instance.Hostname).To(Equal("foo"))
}

// TestKubernetesClustersPools is a test for the KubernetesClustersPools method.
func TestKubernetesClustersPools(t *testing.T) {
	g := NewWithT(t)

	client, err := NewFakeClient()
	g.Expect(err).To(BeNil())

	client.Clusters = []KubernetesCluster{
		{
			ID:   "9c89d8b9-463d-45f2-8928-455eb3f3726",
			Name: "foo-cluster",
			Instances: []KubernetesInstance{
				{
					ID:       "ad0dbf3f-4036-47f5-b33b-6822cf90799c0",
					Hostname: "foo",
				},
				{
					ID:       "aa2de9f9-c26e-4faf-8af5-26d7c9e6facf",
					Hostname: "bar",
				},
			},
			Pools: []KubernetesPool{
				{
					ID:    "33de5de2-14fd-44ba-a621-f6efbeeb9639",
					Count: 2,
					Size:  "small",
					InstanceNames: []string{
						"foo",
						"bar",
					},
					Instances: []KubernetesInstance{
						{
							ID:       "ad0dbf3f-4036-47f5-b33b-6822cf90799c0",
							Hostname: "foo",
						},
						{
							ID:       "aa2de9f9-c26e-4faf-8af5-26d7c9e6facf",
							Hostname: "bar",
						},
					},
				},
			},
		},
	}

	pools, err := client.ListKubernetesClusterPools("9c89d8b9-463d-45f2-8928-455eb3f3726")
	g.Expect(err).To(BeNil())
	g.Expect(len(pools)).To(Equal(1))

	pool, err := client.GetKubernetesClusterPool("9c89d8b9-463d-45f2-8928-455eb3f3726", "33de5de2-14fd-44ba-a621-f6efbeeb9639")
	g.Expect(err).To(BeNil())
	g.Expect(pool.ID).To(Equal("33de5de2-14fd-44ba-a621-f6efbeeb9639"))
	g.Expect(len(pool.InstanceNames)).To(Equal(2))

	pool, err = client.FindKubernetesClusterPool("9c89d8b9-463d-45f2-8928-455eb3f3726", "33de5de2-14fd-44ba-a621-f6efbeeb9639")
	g.Expect(err).To(BeNil())
	g.Expect(pool.ID).To(Equal("33de5de2-14fd-44ba-a621-f6efbeeb9639"))
	g.Expect(len(pool.InstanceNames)).To(Equal(2))

	result, err := client.DeleteKubernetesClusterPoolInstance("9c89d8b9-463d-45f2-8928-455eb3f3726", "33de5de2-14fd-44ba-a621-f6efbeeb9639", "ad0dbf3f-4036-47f5-b33b-6822cf90799c0")
	g.Expect(err).To(BeNil())
	g.Expect(string(result.Result)).To(Equal("success"))

	pc := KubernetesClusterPoolUpdateConfig{
		Count: &[]int{4}[0],
	}
	pool, err = client.UpdateKubernetesClusterPool("9c89d8b9-463d-45f2-8928-455eb3f3726", "33de5de2-14fd-44ba-a621-f6efbeeb9639", &pc)
	g.Expect(err).To(BeNil())
	g.Expect(pool.Count).To(Equal(4))
}

func TestPing(t *testing.T) {
	// Create a new FakeClient with a non-nil PingErr
	client := &FakeClient{
		PingErr: errors.New("ping error"),
	}

	// Call the Ping method
	err := client.Ping()

	// Check if the error returned by Ping is the same as the one we set
	if err == nil || err.Error() != "ping error" {
		t.Errorf("Expected 'ping error', got '%v'", err)
	}

	// Reset PingErr to nil
	client.PingErr = nil

	// Call the Ping method again
	err = client.Ping()

	// Check if the error is nil this time
	if err != nil {
		t.Errorf("Expected nil, got '%v'", err)
	}
}

var _ Clienter = (*FakeClient)(nil)

func newFakeClientT(t *testing.T) *FakeClient {
	t.Helper()
	c, err := NewFakeClient()
	if err != nil {
		t.Fatalf("NewFakeClient: %v", err)
	}
	return c
}

func expectFakeErrIs(t *testing.T, err error, want constError) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %s, got nil", want)
	}
	if !want.Is(err) {
		t.Fatalf("expected %s, got %v", want, err)
	}
}

func expectFakeSuccess(t *testing.T, resp *SimpleResponse, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp == nil || resp.Result != "success" {
		t.Fatalf("expected success, got %+v", resp)
	}
}

func expectFakeMissing(t *testing.T, resp *SimpleResponse, err error, want constError) {
	t.Helper()
	if resp != nil {
		t.Errorf("expected no response for a missing item, got %+v", resp)
	}
	expectFakeErrIs(t, err, want)
}

func fakeClientNoErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFakeClientNewFakeClientDefaults(t *testing.T) {
	c := newFakeClientT(t)

	q, err := c.GetQuota()
	fakeClientNoErr(t, err)
	if q.CPUCoreLimit != 10 || q.InstanceCountLimit != 10 || q.RAMMegabytesLimit != 100 || q.DiskGigabytesLimit != 100 {
		t.Errorf("unexpected default quota: %+v", q)
	}

	c.Quota.CPUCoreLimit = 42
	q, err = c.GetQuota()
	fakeClientNoErr(t, err)
	if q.CPUCoreLimit != 42 {
		t.Errorf("GetQuota should reflect the stored quota, got %d", q.CPUCoreLimit)
	}

	sizes, err := c.ListInstanceSizes()
	fakeClientNoErr(t, err)
	if len(sizes) != 3 {
		t.Errorf("expected 3 default instance sizes, got %d", len(sizes))
	}

	images, err := c.ListDiskImages()
	fakeClientNoErr(t, err)
	if len(images) != 4 {
		t.Errorf("expected 4 default disk images, got %d", len(images))
	}
}

func TestFakeClientStubs(t *testing.T) {
	c := newFakeClientT(t)

	m, err := c.ListMemberships()
	fakeClientNoErr(t, err)
	if m == nil {
		t.Error("ListMemberships returned nil")
	}

	_, err = c.ListCharges(time.Now().Add(-time.Hour), time.Now())
	fakeClientNoErr(t, err)

	regions, err := c.ListRegions()
	fakeClientNoErr(t, err)
	if len(regions) != 1 || !regions[0].Default || regions[0].Code == "" {
		t.Errorf("expected a single default region, got %+v", regions)
	}

	region, err := c.CreateRegion(&CreateRegionRequest{Code: "TEST1", CountryISOCode: "GB"})
	fakeClientNoErr(t, err)
	if region.Code != "TEST1" || region.Country != "GB" {
		t.Errorf("unexpected region: %+v", region)
	}

	fakeClientNoErr(t, c.ConnectRegion(&ConnectRegionRequest{Code: "TEST1"}))
	fakeClientNoErr(t, c.DisconnectRegion(&DisconnectRegionRequest{Code: "TEST1"}))

	perms, err := c.ListPermissions()
	fakeClientNoErr(t, err)
	if len(perms) == 0 {
		t.Error("expected permissions")
	}

	versions, err := c.ListAvailableKubernetesVersions()
	fakeClientNoErr(t, err)
	if len(versions) == 0 || versions[0].Version == "" {
		t.Errorf("expected at least one Kubernetes version, got %+v", versions)
	}

	apps, err := c.ListKubernetesMarketplaceApplications()
	fakeClientNoErr(t, err)
	if apps == nil {
		t.Error("expected a non-nil application list")
	}

	resp, err := c.RecycleKubernetesCluster("1", "node-1")
	expectFakeSuccess(t, resp, err)
}

func TestFakeClientDNSDomains(t *testing.T) {
	c := newFakeClientT(t)

	created, err := c.CreateDNSDomain("example.com")
	fakeClientNoErr(t, err)
	if created.ID == "" || created.Name != "example.com" {
		t.Fatalf("unexpected domain: %+v", created)
	}

	got, err := c.GetDNSDomain("example.com")
	fakeClientNoErr(t, err)
	if got.ID != created.ID {
		t.Errorf("GetDNSDomain ID = %q, want %q", got.ID, created.ID)
	}

	list, err := c.ListDNSDomains()
	fakeClientNoErr(t, err)
	if len(list) != 1 || list[0].ID != created.ID {
		t.Errorf("ListDNSDomains = %+v", list)
	}

	found, err := c.FindDNSDomain("example")
	fakeClientNoErr(t, err)
	if found.ID != created.ID {
		t.Errorf("FindDNSDomain ID = %q, want %q", found.ID, created.ID)
	}

	_, err = c.FindDNSDomain("missing")
	expectFakeErrIs(t, err, ZeroMatchesError)

	_, err = c.GetDNSDomain("missing.com")
	if !errors.Is(err, ErrDNSDomainNotFound) {
		t.Errorf("GetDNSDomain missing: got %v, want ErrDNSDomainNotFound", err)
	}

	updated, err := c.UpdateDNSDomain(got, "example.org")
	fakeClientNoErr(t, err)
	if updated.ID != created.ID {
		t.Errorf("UpdateDNSDomain ID = %q, want %q", updated.ID, created.ID)
	}

	_, err = c.UpdateDNSDomain(&DNSDomain{ID: "x", Name: "missing.com"}, "other.com")
	if err == nil {
		t.Error("UpdateDNSDomain on a missing domain should fail")
	}

	got.VerificationRecordName = "_civo-verify"
	got.VerificationRecordValue = "token"
	c.Domains[0] = *got
	verified, err := c.VerifyDNSDomain(got)
	fakeClientNoErr(t, err)
	if !verified.Verified || verified.VerifiedAt == nil || verified.VerificationRecordName != "" || verified.VerificationRecordValue != "" {
		t.Errorf("unexpected verified domain: %+v", verified)
	}
	stored, err := c.GetDNSDomain(got.Name)
	fakeClientNoErr(t, err)
	if !stored.Verified {
		t.Error("verification was not persisted")
	}

	_, err = c.VerifyDNSDomain(&DNSDomain{ID: "missing"})
	if !errors.Is(err, ErrDNSDomainNotFound) {
		t.Errorf("VerifyDNSDomain missing: got %v, want ErrDNSDomainNotFound", err)
	}

	resp, err := c.DeleteDNSDomain(stored)
	expectFakeSuccess(t, resp, err)
	if _, err := c.GetDNSDomain(stored.Name); !errors.Is(err, ErrDNSDomainNotFound) {
		t.Errorf("domain still present after delete: %v", err)
	}

	_, err = c.DeleteDNSDomain(stored)
	if err == nil {
		t.Error("DeleteDNSDomain on a missing domain should fail")
	}
}

func TestFakeClientDNSRecords(t *testing.T) {
	c := newFakeClientT(t)

	cfg := &DNSRecordConfig{Type: DNSRecordTypeA, Name: "www", Value: "10.0.0.1"}
	record, err := c.CreateDNSRecord("dom-1", cfg)
	fakeClientNoErr(t, err)
	if record.ID == "" || record.DNSDomainID != "dom-1" || record.Name != "www" || record.Value != "10.0.0.1" || record.Type != DNSRecordTypeA {
		t.Fatalf("unexpected record: %+v", record)
	}

	got, err := c.GetDNSRecord("dom-1", record.ID)
	fakeClientNoErr(t, err)
	if got.Name != "www" {
		t.Errorf("GetDNSRecord Name = %q", got.Name)
	}

	list, err := c.ListDNSRecords("dom-1")
	fakeClientNoErr(t, err)
	if len(list) != 1 || list[0].ID != record.ID {
		t.Errorf("ListDNSRecords = %+v", list)
	}

	_, err = c.GetDNSRecord("dom-2", record.ID)
	if !errors.Is(err, ErrDNSRecordNotFound) {
		t.Errorf("GetDNSRecord with other domain: got %v, want ErrDNSRecordNotFound", err)
	}

	updated, err := c.UpdateDNSRecord(got, &DNSRecordConfig{Type: DNSRecordTypeCName, Name: "web", Value: "example.com"})
	fakeClientNoErr(t, err)
	if updated.DNSDomainID != "dom-1" || updated.Name != "web" || updated.Value != "example.com" || updated.Type != DNSRecordTypeCName {
		t.Errorf("unexpected updated record: %+v", updated)
	}
	stored, err := c.GetDNSRecord("dom-1", updated.ID)
	fakeClientNoErr(t, err)
	if stored.Name != "web" {
		t.Errorf("update not persisted: %+v", stored)
	}

	_, err = c.UpdateDNSRecord(&DNSRecord{ID: "missing"}, cfg)
	if !errors.Is(err, ErrDNSRecordNotFound) {
		t.Errorf("UpdateDNSRecord missing: got %v, want ErrDNSRecordNotFound", err)
	}

	resp, err := c.DeleteDNSRecord(stored)
	expectFakeSuccess(t, resp, err)
	if _, err := c.GetDNSRecord("dom-1", stored.ID); !errors.Is(err, ErrDNSRecordNotFound) {
		t.Errorf("record still present after delete: %v", err)
	}

	_, err = c.DeleteDNSRecord(stored)
	if !errors.Is(err, ErrDNSRecordNotFound) {
		t.Errorf("DeleteDNSRecord missing: got %v, want ErrDNSRecordNotFound", err)
	}
}

func TestFakeClientFirewalls(t *testing.T) {
	c := newFakeClientT(t)

	result, err := c.NewFirewall(&FirewallConfig{Name: "web"})
	fakeClientNoErr(t, err)
	if result.ID == "" || result.Result != "success" {
		t.Fatalf("unexpected firewall result: %+v", result)
	}

	resp, err := c.RenameFirewall(result.ID, &FirewallConfig{Name: "frontend"})
	expectFakeSuccess(t, resp, err)

	found, err := c.FindFirewall("front")
	fakeClientNoErr(t, err)
	if found.ID != result.ID || found.Name != "frontend" {
		t.Errorf("FindFirewall = %+v", found)
	}

	list, err := c.ListFirewalls()
	fakeClientNoErr(t, err)
	if len(list) != 1 {
		t.Errorf("ListFirewalls returned %d items", len(list))
	}

	_, err = c.FindFirewall("missing")
	expectFakeErrIs(t, err, ZeroMatchesError)

	_, err = c.RenameFirewall("missing", &FirewallConfig{Name: "x"})
	if err == nil {
		t.Error("RenameFirewall on a missing firewall should fail")
	}

	resp, err = c.DeleteFirewall("missing")
	expectFakeMissing(t, resp, err, DatabaseFirewallNotFoundError)
	if len(c.Firewalls) != 1 {
		t.Errorf("deleting a missing firewall changed the list: %+v", c.Firewalls)
	}

	resp, err = c.DeleteFirewall(result.ID)
	expectFakeSuccess(t, resp, err)
	if _, err := c.FindFirewall("frontend"); err == nil {
		t.Error("firewall still present after delete")
	}
}

func TestFakeClientFirewallRules(t *testing.T) {
	c := newFakeClientT(t)

	cfg := &FirewallRuleConfig{
		FirewallID: "fw-1",
		Protocol:   "tcp",
		StartPort:  "22",
		EndPort:    "22",
		Cidr:       []string{"0.0.0.0/0"},
		Label:      "ssh",
	}
	rule, err := c.NewFirewallRule(cfg)
	fakeClientNoErr(t, err)
	if rule.ID == "" || rule.Protocol != "tcp" || rule.StartPort != "22" || rule.EndPort != "22" || rule.Label != "ssh" || len(rule.Cidr) != 1 {
		t.Fatalf("unexpected rule: %+v", rule)
	}

	rules, err := c.ListFirewallRules("fw-1")
	fakeClientNoErr(t, err)
	if len(rules) != 1 || rules[0].ID != rule.ID {
		t.Errorf("ListFirewallRules = %+v", rules)
	}

	c.FirewallRules = append(c.FirewallRules, FirewallRule{ID: "rule-http", FirewallID: "fw-2", Label: "allow-http"})
	found, err := c.FindFirewallRule("fw-2", "rule-http")
	fakeClientNoErr(t, err)
	if found.ID != "rule-http" {
		t.Errorf("FindFirewallRule ID = %q", found.ID)
	}

	_, err = c.FindFirewallRule("fw-2", "allow-http")
	expectFakeErrIs(t, err, ZeroMatchesError)

	_, err = c.FindFirewallRule("fw-3", "rule-http")
	expectFakeErrIs(t, err, ZeroMatchesError)

	resp, err := c.DeleteFirewallRule("fw-1", "missing")
	expectFakeMissing(t, resp, err, ZeroMatchesError)
	if len(c.FirewallRules) != 2 {
		t.Errorf("deleting a missing rule changed the list: %+v", c.FirewallRules)
	}

	resp, err = c.DeleteFirewallRule("fw-1", rule.ID)
	expectFakeSuccess(t, resp, err)
	if len(c.FirewallRules) != 1 || c.FirewallRules[0].ID != "rule-http" {
		t.Errorf("rule not removed: %+v", c.FirewallRules)
	}
}

func TestFakeClientInstances(t *testing.T) {
	c := newFakeClientT(t)

	cfg := &InstanceConfig{
		Hostname:    "web-1.example.com",
		Size:        "g3.small",
		Region:      "LON1",
		TemplateID:  "tmpl",
		InitialUser: "civo",
		SSHKeyID:    "key-1",
		Tags:        []string{"a"},
	}
	created, err := c.CreateInstance(cfg)
	fakeClientNoErr(t, err)
	if created.ID == "" || created.Hostname != cfg.Hostname || created.Size != cfg.Size || created.Region != cfg.Region ||
		created.TemplateID != cfg.TemplateID || created.InitialUser != cfg.InitialUser ||
		len(created.Tags) != 1 || created.PublicIP == "" {
		t.Fatalf("unexpected instance: %+v", created)
	}

	got, err := c.GetInstance(created.ID)
	fakeClientNoErr(t, err)
	if got.Hostname != cfg.Hostname {
		t.Errorf("GetInstance Hostname = %q", got.Hostname)
	}

	_, err = c.GetInstance("missing")
	expectFakeErrIs(t, err, DatabaseInstanceNotFoundError)

	found, err := c.FindInstance("web-1")
	fakeClientNoErr(t, err)
	if found.ID != created.ID {
		t.Errorf("FindInstance ID = %q", found.ID)
	}

	_, err = c.FindInstance("missing")
	expectFakeErrIs(t, err, ZeroMatchesError)

	all, err := c.ListAllInstances()
	fakeClientNoErr(t, err)
	if len(all) != 1 {
		t.Errorf("ListAllInstances returned %d items", len(all))
	}

	newCfg, err := c.NewInstanceConfig()
	fakeClientNoErr(t, err)
	if newCfg == nil {
		t.Error("NewInstanceConfig returned nil")
	}

	consoleURL, err := c.GetInstanceConsoleURL(created.ID)
	fakeClientNoErr(t, err)
	if !strings.Contains(consoleURL, created.ID) {
		t.Errorf("console URL %q does not reference the instance", consoleURL)
	}
}

func TestFakeClientInstanceMutations(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(c *FakeClient, id string) (*SimpleResponse, error)
		check  func(t *testing.T, i *Instance)
	}{
		{
			name: "SetInstanceTags",
			mutate: func(c *FakeClient, id string) (*SimpleResponse, error) {
				return c.SetInstanceTags(&Instance{ID: id}, "prod web")
			},
			check: func(t *testing.T, i *Instance) {
				if strings.Join(i.Tags, ",") != "prod,web" {
					t.Errorf("Tags = %v", i.Tags)
				}
			},
		},
		{
			name: "UpdateInstance",
			mutate: func(c *FakeClient, id string) (*SimpleResponse, error) {
				return c.UpdateInstance(&Instance{ID: id, Hostname: "renamed"})
			},
			check: func(t *testing.T, i *Instance) {
				if i.Hostname != "renamed" {
					t.Errorf("Hostname = %q", i.Hostname)
				}
			},
		},
		{
			name: "UpgradeInstance",
			mutate: func(c *FakeClient, id string) (*SimpleResponse, error) {
				return c.UpgradeInstance(id, "g3.medium")
			},
			check: func(t *testing.T, i *Instance) {
				if i.Size != "g3.medium" {
					t.Errorf("Size = %q", i.Size)
				}
			},
		},
		{
			name: "SetInstanceFirewall",
			mutate: func(c *FakeClient, id string) (*SimpleResponse, error) {
				return c.SetInstanceFirewall(id, "fw-9")
			},
			check: func(t *testing.T, i *Instance) {
				if i.FirewallID != "fw-9" {
					t.Errorf("FirewallID = %q", i.FirewallID)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newFakeClientT(t)
			c.Instances = []Instance{{ID: "i-1", Hostname: "orig", Size: "g3.small"}}
			before := c.Instances[0]

			_, _ = tt.mutate(c, "missing")
			if !reflect.DeepEqual(c.Instances, []Instance{before}) {
				t.Errorf("mutating a missing instance changed state: %+v", c.Instances)
			}

			resp, err := tt.mutate(c, "i-1")
			expectFakeSuccess(t, resp, err)
			got, err := c.GetInstance("i-1")
			fakeClientNoErr(t, err)
			tt.check(t, got)
		})
	}
}

func TestFakeClientInstancePowerActions(t *testing.T) {
	c := newFakeClientT(t)
	actions := map[string]func(string) (*SimpleResponse, error){
		"RebootInstance":     c.RebootInstance,
		"HardRebootInstance": c.HardRebootInstance,
		"SoftRebootInstance": c.SoftRebootInstance,
		"StopInstance":       c.StopInstance,
		"StartInstance":      c.StartInstance,
	}
	for name, action := range actions {
		t.Run(name, func(t *testing.T) {
			resp, err := action("i-1")
			expectFakeSuccess(t, resp, err)
		})
	}
}

func TestFakeClientDeleteInstance(t *testing.T) {
	c := newFakeClientT(t)
	c.Instances = []Instance{{ID: "i-1"}, {ID: "i-2"}}

	resp, err := c.DeleteInstance("missing")
	expectFakeMissing(t, resp, err, DatabaseInstanceNotFoundError)
	if len(c.Instances) != 2 {
		t.Fatalf("deleting a missing instance changed the list: %+v", c.Instances)
	}

	resp, err = c.DeleteInstance("i-1")
	expectFakeSuccess(t, resp, err)
	if _, err := c.GetInstance("i-1"); err == nil {
		t.Error("instance still present after delete")
	}
	if _, err := c.GetInstance("i-2"); err != nil {
		t.Errorf("unrelated instance removed: %v", err)
	}
}

func TestFakeClientMovePublicIPToInstance(t *testing.T) {
	tests := []struct {
		name     string
		id       string
		ip       string
		wantFrom string
		wantTo   string
	}{
		{name: "moves the address", id: "i-2", ip: "1.2.3.4", wantFrom: "", wantTo: "1.2.3.4"},
		{name: "unknown address", id: "i-2", ip: "9.9.9.9", wantFrom: "1.2.3.4", wantTo: ""},
		{name: "unknown instance", id: "missing", ip: "1.2.3.4", wantFrom: "1.2.3.4", wantTo: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newFakeClientT(t)
			c.Instances = []Instance{{ID: "i-1", PublicIP: "1.2.3.4"}, {ID: "i-2"}}

			resp, err := c.MovePublicIPToInstance(tt.id, tt.ip)
			if tt.wantTo != "" {
				expectFakeSuccess(t, resp, err)
			}
			if c.Instances[0].PublicIP != tt.wantFrom || c.Instances[1].PublicIP != tt.wantTo {
				t.Errorf("PublicIPs = %q, %q; want %q, %q", c.Instances[0].PublicIP, c.Instances[1].PublicIP, tt.wantFrom, tt.wantTo)
			}
		})
	}
}

func TestFakeClientFindInstanceSizes(t *testing.T) {
	c := newFakeClientT(t)

	size, err := c.FindInstanceSizes("medium")
	fakeClientNoErr(t, err)
	if size.Name != "g3.medium" || size.CPUCores != 4 {
		t.Errorf("FindInstanceSizes = %+v", size)
	}

	_, err = c.FindInstanceSizes("missing")
	expectFakeErrIs(t, err, ZeroMatchesError)
}

func TestFakeClientKubernetesClusters(t *testing.T) {
	c := newFakeClientT(t)

	cluster, err := c.NewKubernetesClusters(&KubernetesClusterConfig{Name: "prod-cluster", NumTargetNodes: 2, TargetNodesSize: "g4s.kube.small"})
	fakeClientNoErr(t, err)
	if cluster.ID == "" || cluster.Name != "prod-cluster" || cluster.NumTargetNode != 2 || cluster.TargetNodeSize != "g4s.kube.small" ||
		!cluster.Ready || cluster.Status != "ACTIVE" || cluster.MasterIP == "" {
		t.Fatalf("unexpected cluster: %+v", cluster)
	}
	if len(cluster.Pools) != 1 || len(cluster.Pools[0].Instances) != 2 {
		t.Fatalf("expected one pool with two instances, got %+v", cluster.Pools)
	}

	got, err := c.GetKubernetesCluster(cluster.ID)
	fakeClientNoErr(t, err)
	if got.Name != "prod-cluster" {
		t.Errorf("GetKubernetesCluster Name = %q", got.Name)
	}

	_, err = c.GetKubernetesCluster("missing")
	expectFakeErrIs(t, err, DatabaseKubernetesClusterNotFoundError)

	list, err := c.ListKubernetesClusters()
	fakeClientNoErr(t, err)
	if len(list.Items) != 1 || list.Items[0].ID != cluster.ID {
		t.Errorf("ListKubernetesClusters = %+v", list)
	}

	for _, search := range []string{"prod", cluster.ID} {
		found, err := c.FindKubernetesCluster(search)
		fakeClientNoErr(t, err)
		if found.ID != cluster.ID {
			t.Errorf("FindKubernetesCluster(%q) ID = %q", search, found.ID)
		}
	}

	_, err = c.FindKubernetesCluster("missing")
	expectFakeErrIs(t, err, ZeroMatchesError)

	_, err = c.UpdateKubernetesCluster(cluster.ID, &KubernetesClusterConfig{Name: "renamed", NumTargetNodes: 3, TargetNodesSize: "g4s.kube.medium"})
	fakeClientNoErr(t, err)
	got, err = c.GetKubernetesCluster(cluster.ID)
	fakeClientNoErr(t, err)
	if got.Name != "renamed" || got.NumTargetNode != 3 || got.TargetNodeSize != "g4s.kube.medium" {
		t.Errorf("update not persisted: %+v", got)
	}

	_, err = c.UpdateKubernetesCluster("missing", &KubernetesClusterConfig{})
	if err == nil {
		t.Error("UpdateKubernetesCluster on a missing cluster should fail")
	}

	resp, err := c.DeleteKubernetesCluster("missing")
	expectFakeMissing(t, resp, err, DatabaseKubernetesClusterNotFoundError)
	if len(c.Clusters) != 1 {
		t.Fatalf("deleting a missing cluster changed the list: %+v", c.Clusters)
	}

	resp, err = c.DeleteKubernetesCluster(cluster.ID)
	expectFakeSuccess(t, resp, err)
	if _, err := c.GetKubernetesCluster(cluster.ID); err == nil {
		t.Error("cluster still present after delete")
	}
}

func TestFakeClientFindKubernetesClusterInstance(t *testing.T) {
	newClient := func(t *testing.T) *FakeClient {
		c := newFakeClientT(t)
		c.Clusters = []KubernetesCluster{{
			ID: "cluster-1",
			Instances: []KubernetesInstance{
				{ID: "aaa111", Hostname: "web-1"},
				{ID: "bbb222", Hostname: "web-2"},
				{ID: "ccc333", Hostname: "db-1"},
			},
		}}
		c.Instances = []Instance{
			{ID: "aaa111", Hostname: "web-1"},
			{ID: "bbb222", Hostname: "web-2"},
			{ID: "ccc333", Hostname: "db-1"},
			{ID: "zzz999", Hostname: "web-other"},
		}
		return c
	}

	tests := []struct {
		name       string
		cluster    string
		search     string
		wantID     string
		wantErr    constError
		wantAnyErr bool
	}{
		{name: "exact hostname", cluster: "cluster-1", search: "web-1", wantID: "aaa111"},
		{name: "exact ID", cluster: "cluster-1", search: "bbb222", wantID: "bbb222"},
		{name: "unique partial", cluster: "cluster-1", search: "db", wantID: "ccc333"},
		{name: "multiple partial", cluster: "cluster-1", search: "web", wantErr: MultipleMatchesError},
		{name: "no match", cluster: "cluster-1", search: "cache", wantErr: ZeroMatchesError},
		{name: "unknown cluster", cluster: "missing", search: "web-1", wantAnyErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newClient(t)
			got, err := c.FindKubernetesClusterInstance(tt.cluster, tt.search)
			if tt.wantAnyErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if tt.wantErr != "" {
				expectFakeErrIs(t, err, tt.wantErr)
				return
			}
			fakeClientNoErr(t, err)
			if got.ID != tt.wantID {
				t.Errorf("ID = %q, want %q", got.ID, tt.wantID)
			}
		})
	}
}

func TestFakeClientKubernetesPoolErrors(t *testing.T) {
	c := newFakeClientT(t)
	c.Clusters = []KubernetesCluster{{
		ID: "cluster-1",
		Pools: []KubernetesPool{{
			ID:            "pool-1",
			InstanceNames: []string{"foo", "bar"},
			Instances:     []KubernetesInstance{{ID: "i-foo", Hostname: "foo"}, {ID: "i-bar", Hostname: "bar"}},
		}},
	}}
	count := 3

	tests := []struct {
		name string
		call func() error
	}{
		{"ListKubernetesClusterPools unknown cluster", func() error { _, err := c.ListKubernetesClusterPools("missing"); return err }},
		{"GetKubernetesClusterPool unknown cluster", func() error { _, err := c.GetKubernetesClusterPool("missing", "pool-1"); return err }},
		{"GetKubernetesClusterPool unknown pool", func() error { _, err := c.GetKubernetesClusterPool("cluster-1", "missing"); return err }},
		{"FindKubernetesClusterPool unknown cluster", func() error { _, err := c.FindKubernetesClusterPool("missing", "pool"); return err }},
		{"FindKubernetesClusterPool unknown pool", func() error { _, err := c.FindKubernetesClusterPool("cluster-1", "missing"); return err }},
		{"DeleteKubernetesClusterPoolInstance unknown cluster", func() error {
			_, err := c.DeleteKubernetesClusterPoolInstance("missing", "pool-1", "i-foo")
			return err
		}},
		{"DeleteKubernetesClusterPoolInstance unknown pool", func() error {
			_, err := c.DeleteKubernetesClusterPoolInstance("cluster-1", "missing", "i-foo")
			return err
		}},
		{"DeleteKubernetesClusterPoolInstance unknown instance", func() error {
			_, err := c.DeleteKubernetesClusterPoolInstance("cluster-1", "pool-1", "missing")
			return err
		}},
		{"UpdateKubernetesClusterPool unknown cluster", func() error {
			_, err := c.UpdateKubernetesClusterPool("missing", "pool-1", &KubernetesClusterPoolUpdateConfig{Count: &count})
			return err
		}},
		{"UpdateKubernetesClusterPool unknown pool", func() error {
			_, err := c.UpdateKubernetesClusterPool("cluster-1", "missing", &KubernetesClusterPoolUpdateConfig{Count: &count})
			return err
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); err == nil {
				t.Error("expected an error")
			}
		})
	}

	found, err := c.FindKubernetesClusterPool("cluster-1", "pool")
	fakeClientNoErr(t, err)
	if found.ID != "pool-1" {
		t.Errorf("FindKubernetesClusterPool partial ID = %q", found.ID)
	}

	resp, err := c.DeleteKubernetesClusterPoolInstance("cluster-1", "pool-1", "i-foo")
	expectFakeSuccess(t, resp, err)
	pool, err := c.GetKubernetesClusterPool("cluster-1", "pool-1")
	fakeClientNoErr(t, err)
	if len(pool.Instances) != 1 || pool.Instances[0].ID != "i-bar" || !reflect.DeepEqual(pool.InstanceNames, []string{"bar"}) {
		t.Errorf("instance not removed from pool: %+v", pool)
	}
}

func TestFakeClientNetworks(t *testing.T) {
	c := newFakeClientT(t)

	_, err := c.GetDefaultNetwork()
	if err == nil {
		t.Error("GetDefaultNetwork with no default network should fail")
	}

	result, err := c.NewNetwork("backend")
	fakeClientNoErr(t, err)
	if result.ID == "" || result.Label != "backend" || result.Result != "success" {
		t.Fatalf("unexpected network result: %+v", result)
	}

	found, err := c.FindNetwork("back")
	fakeClientNoErr(t, err)
	if found.ID != result.ID {
		t.Errorf("FindNetwork ID = %q", found.ID)
	}

	_, err = c.FindNetwork("missing")
	expectFakeErrIs(t, err, ZeroMatchesError)

	enabled := true
	created, err := c.CreateNetwork(NetworkConfig{
		Label:       "default-net",
		Default:     "true",
		CIDRv4:      "10.0.0.0/24",
		IPv4Enabled: &enabled,
		VLanConfig: &VLANConnectConfig{
			VlanID:            100,
			PhysicalInterface: "eth1",
			GatewayIPv4:       "10.0.0.1",
		},
	})
	fakeClientNoErr(t, err)
	if created.ID == "" || created.Label != "default-net" || created.Result != "success" {
		t.Fatalf("unexpected network result: %+v", created)
	}

	def, err := c.GetDefaultNetwork()
	fakeClientNoErr(t, err)
	if def.ID != created.ID || def.Name != "default-net" || def.Label != "default-net" || def.CIDR != "10.0.0.0/24" || !def.IPv4Enabled ||
		def.VlanID != 100 || def.PhysicalInterface != "eth1" || def.GatewayIPv4 != "10.0.0.1" {
		t.Errorf("unexpected default network: %+v", def)
	}

	plain, err := c.CreateNetwork(NetworkConfig{Label: "plain"})
	fakeClientNoErr(t, err)
	stored, err := c.FindNetwork("plain")
	fakeClientNoErr(t, err)
	if stored.ID != plain.ID || stored.Default || stored.IPv4Enabled || stored.VlanID != 0 {
		t.Errorf("unexpected plain network: %+v", stored)
	}

	list, err := c.ListNetworks()
	fakeClientNoErr(t, err)
	if len(list) != 3 {
		t.Errorf("ListNetworks returned %d items", len(list))
	}

	renamed, err := c.RenameNetwork("frontend", result.ID)
	fakeClientNoErr(t, err)
	if renamed.ID != result.ID || renamed.Result != "success" {
		t.Errorf("unexpected rename result: %+v", renamed)
	}

	_, err = c.RenameNetwork("x", "missing")
	if err == nil {
		t.Error("RenameNetwork on a missing network should fail")
	}

	resp, err := c.DeleteNetwork("missing")
	expectFakeMissing(t, resp, err, DatabaseNetworkNotFoundError)
	if len(c.Networks) != 3 {
		t.Fatalf("deleting a missing network changed the list: %+v", c.Networks)
	}

	resp, err = c.DeleteNetwork(plain.ID)
	expectFakeSuccess(t, resp, err)
	if _, err := c.FindNetwork("plain"); err == nil {
		t.Error("network still present after delete")
	}
}

func TestFakeClientSSHKeys(t *testing.T) {
	c := newFakeClientT(t)

	resp, err := c.NewSSHKey("laptop", "ssh-ed25519 AAAA")
	expectFakeSuccess(t, resp, err)

	found, err := c.FindSSHKey("lap")
	fakeClientNoErr(t, err)
	if found.Name != "laptop" {
		t.Errorf("FindSSHKey Name = %q", found.Name)
	}

	_, err = c.FindSSHKey("missing")
	expectFakeErrIs(t, err, ZeroMatchesError)

	c.SSHKeys = []SSHKey{{ID: "key-1", Name: "laptop"}, {ID: "key-2", Name: "desktop"}}

	_, err = c.UpdateSSHKey("workstation", "key-2")
	fakeClientNoErr(t, err)
	if _, err := c.FindSSHKey("workstation"); err != nil {
		t.Errorf("rename not persisted: %v", err)
	}

	_, err = c.UpdateSSHKey("x", "missing")
	if err == nil {
		t.Error("expected an error for a missing item")
	}

	resp, err = c.DeleteSSHKey("missing")
	expectFakeMissing(t, resp, err, DatabaseSSHKeyNotFoundError)
	if len(c.SSHKeys) != 2 {
		t.Fatalf("deleting a missing key changed the list: %+v", c.SSHKeys)
	}

	resp, err = c.DeleteSSHKey("key-1")
	expectFakeSuccess(t, resp, err)
	keys, err := c.ListSSHKeys()
	fakeClientNoErr(t, err)
	if len(keys) != 1 || keys[0].ID != "key-2" {
		t.Errorf("ListSSHKeys after delete = %+v", keys)
	}
}

func TestFakeClientDiskImages(t *testing.T) {
	c := newFakeClientT(t)
	const ubuntuID = "b82168fe-66f6-4b38-a3b8-528354282548"

	img, err := c.GetDiskImage(ubuntuID)
	fakeClientNoErr(t, err)
	if img.Name != "ubuntu-20-4" {
		t.Errorf("GetDiskImage Name = %q", img.Name)
	}

	_, err = c.GetDiskImage("missing")
	if err == nil {
		t.Error("GetDiskImage on a missing image should fail")
	}

	for _, search := range []string{"ubuntu", ubuntuID} {
		found, err := c.FindDiskImage(search)
		fakeClientNoErr(t, err)
		if found.ID != ubuntuID {
			t.Errorf("FindDiskImage(%q) ID = %q", search, found.ID)
		}
	}

	_, err = c.FindDiskImage("windows")
	expectFakeErrIs(t, err, ZeroMatchesError)
}

func TestFakeClientVolumes(t *testing.T) {
	c := newFakeClientT(t)

	result, err := c.NewVolume(&VolumeConfig{Name: "data", SizeGigabytes: 20})
	fakeClientNoErr(t, err)
	if result.ID == "" || result.Name != "data" || result.Result != "success" {
		t.Fatalf("unexpected volume result: %+v", result)
	}

	vol, err := c.GetVolume(result.ID)
	fakeClientNoErr(t, err)
	if vol.Name != "data" || vol.SizeGigabytes != 20 || vol.Status != "available" {
		t.Errorf("unexpected volume: %+v", vol)
	}

	_, err = c.GetVolume("missing")
	if err == nil {
		t.Error("GetVolume on a missing volume should fail")
	}

	for _, search := range []string{"dat", result.ID} {
		found, err := c.FindVolume(search)
		fakeClientNoErr(t, err)
		if found.ID != result.ID {
			t.Errorf("FindVolume(%q) ID = %q", search, found.ID)
		}
	}

	_, err = c.FindVolume("missing")
	expectFakeErrIs(t, err, ZeroMatchesError)

	resp, err := c.ResizeVolume(result.ID, 50)
	expectFakeSuccess(t, resp, err)
	vol, err = c.GetVolume(result.ID)
	fakeClientNoErr(t, err)
	if vol.SizeGigabytes != 50 {
		t.Errorf("resize not persisted: %d", vol.SizeGigabytes)
	}

	resp, err = c.AttachVolume(result.ID, VolumeAttachConfig{InstanceID: "i-1"})
	expectFakeSuccess(t, resp, err)
	vol, err = c.GetVolume(result.ID)
	fakeClientNoErr(t, err)
	if vol.InstanceID != "i-1" || vol.Status != "attached" {
		t.Errorf("attach not persisted: %+v", vol)
	}

	resp, err = c.DetachVolume(result.ID)
	expectFakeSuccess(t, resp, err)
	vol, err = c.GetVolume(result.ID)
	fakeClientNoErr(t, err)
	if vol.InstanceID != "" || vol.Status != "available" {
		t.Errorf("detach not persisted: %+v", vol)
	}

	missing := []struct {
		name string
		call func() error
	}{
		{"ResizeVolume", func() error { _, err := c.ResizeVolume("missing", 1); return err }},
		{"AttachVolume", func() error { _, err := c.AttachVolume("missing", VolumeAttachConfig{}); return err }},
		{"DetachVolume", func() error { _, err := c.DetachVolume("missing"); return err }},
	}
	for _, tt := range missing {
		t.Run(tt.name+" unknown volume", func(t *testing.T) {
			if err := tt.call(); err == nil {
				t.Error("expected an error")
			}
		})
	}

	list, err := c.ListVolumes()
	fakeClientNoErr(t, err)
	if len(list) != 1 {
		t.Errorf("ListVolumes returned %d items", len(list))
	}

	resp, err = c.DeleteVolume("missing")
	expectFakeMissing(t, resp, err, DatabaseVolumeNotFoundError)
	if len(c.Volumes) != 1 {
		t.Fatalf("deleting a missing volume changed the list: %+v", c.Volumes)
	}

	resp, err = c.DeleteVolume(result.ID)
	expectFakeSuccess(t, resp, err)
	if _, err := c.GetVolume(result.ID); err == nil {
		t.Error("volume still present after delete")
	}
}

func TestFakeClientVolumeSnapshots(t *testing.T) {
	c := newFakeClientT(t)
	c.Volumes = []Volume{{ID: "vol-1"}, {ID: "vol-2"}}

	snap, err := c.CreateVolumeSnapshot("vol-1", &VolumeSnapshotConfig{Name: "nightly"})
	fakeClientNoErr(t, err)
	if snap.SnapshotID == "" || snap.Name != "nightly" || snap.VolumeID != "vol-1" || snap.State != "Ready" {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}
	other, err := c.CreateVolumeSnapshot("vol-2", &VolumeSnapshotConfig{Name: "other"})
	fakeClientNoErr(t, err)

	got, err := c.GetVolumeSnapshot(snap.SnapshotID)
	fakeClientNoErr(t, err)
	if got.Name != "nightly" {
		t.Errorf("GetVolumeSnapshot Name = %q", got.Name)
	}

	_, err = c.GetVolumeSnapshot("missing")
	if err == nil {
		t.Error("expected an error for a missing item")
	}

	got, err = c.GetVolumeSnapshotByVolumeID("vol-1", snap.SnapshotID)
	fakeClientNoErr(t, err)
	if got.SnapshotID != snap.SnapshotID {
		t.Errorf("GetVolumeSnapshotByVolumeID ID = %q", got.SnapshotID)
	}

	_, err = c.GetVolumeSnapshotByVolumeID("vol-2", snap.SnapshotID)
	if err == nil {
		t.Error("expected an error for a missing item")
	}

	byVol, err := c.ListVolumeSnapshotsByVolumeID("vol-1")
	fakeClientNoErr(t, err)
	if len(byVol) != 1 || byVol[0].SnapshotID != snap.SnapshotID {
		t.Errorf("ListVolumeSnapshotsByVolumeID = %+v", byVol)
	}

	all, err := c.ListVolumeSnapshots()
	fakeClientNoErr(t, err)
	if len(all) != 2 {
		t.Errorf("ListVolumeSnapshots returned %d items", len(all))
	}

	resp, err := c.DeleteVolumeSnapshot("missing")
	expectFakeMissing(t, resp, err, ZeroMatchesError)
	if len(c.VolumeSnapshots) != 2 {
		t.Fatalf("deleting a missing snapshot changed the list: %+v", c.VolumeSnapshots)
	}

	resp, err = c.DeleteVolumeSnapshot(other.SnapshotID)
	expectFakeSuccess(t, resp, err)
	if _, err := c.GetVolumeSnapshot(other.SnapshotID); err == nil {
		t.Error("snapshot still present after delete")
	}
}

func TestFakeClientDeleteVolumeAndAllSnapshot(t *testing.T) {
	c := newFakeClientT(t)
	c.Volumes = []Volume{{ID: "vol-1"}, {ID: "vol-2"}}
	c.VolumeSnapshots = []VolumeSnapshot{
		{SnapshotID: "s1", VolumeID: "vol-1"},
		{SnapshotID: "s2", VolumeID: "vol-1"},
		{SnapshotID: "s3", VolumeID: "vol-2"},
		{SnapshotID: "s4", VolumeID: "vol-1"},
	}

	resp, err := c.DeleteVolumeAndAllSnapshot("vol-1")
	expectFakeSuccess(t, resp, err)

	if len(c.Volumes) != 1 || c.Volumes[0].ID != "vol-2" {
		t.Errorf("Volumes = %+v", c.Volumes)
	}
	if len(c.VolumeSnapshots) != 1 || c.VolumeSnapshots[0].SnapshotID != "s3" {
		t.Errorf("VolumeSnapshots = %+v", c.VolumeSnapshots)
	}
}

func TestFakeClientWebhooks(t *testing.T) {
	c := newFakeClientT(t)

	hook, err := c.CreateWebhook(&WebhookConfig{Events: []string{"instance.created"}, URL: "https://hooks.example.com/a", Secret: "s3cret"})
	fakeClientNoErr(t, err)
	if hook.ID == "" || hook.URL != "https://hooks.example.com/a" || hook.Secret != "s3cret" || len(hook.Events) != 1 {
		t.Fatalf("unexpected webhook: %+v", hook)
	}

	found, err := c.FindWebhook("hooks.example.com")
	fakeClientNoErr(t, err)
	if found.ID != hook.ID {
		t.Errorf("FindWebhook ID = %q", found.ID)
	}

	_, err = c.FindWebhook("missing")
	expectFakeErrIs(t, err, ZeroMatchesError)

	_, err = c.UpdateWebhook(hook.ID, &WebhookConfig{Events: []string{"a", "b"}, URL: "https://other.example.com", Secret: "new"})
	fakeClientNoErr(t, err)
	list, err := c.ListWebhooks()
	fakeClientNoErr(t, err)
	if len(list) != 1 || list[0].URL != "https://other.example.com" || list[0].Secret != "new" || len(list[0].Events) != 2 {
		t.Errorf("update not persisted: %+v", list)
	}

	_, err = c.UpdateWebhook("missing", &WebhookConfig{})
	if err == nil {
		t.Error("expected an error for a missing item")
	}

	resp, err := c.DeleteWebhook("missing")
	expectFakeMissing(t, resp, err, DatabaseWebhookNotFoundError)
	if len(c.Webhooks) != 1 {
		t.Fatalf("deleting a missing webhook changed the list: %+v", c.Webhooks)
	}

	resp, err = c.DeleteWebhook(hook.ID)
	expectFakeSuccess(t, resp, err)
	if len(c.Webhooks) != 0 {
		t.Errorf("webhook still present after delete: %+v", c.Webhooks)
	}
}

func TestFakeClientOrganisation(t *testing.T) {
	c := newFakeClientT(t)

	org, err := c.CreateOrganisation("Acme")
	fakeClientNoErr(t, err)
	if org.ID == "" || org.Name != "Acme" {
		t.Fatalf("unexpected organisation: %+v", org)
	}

	_, err = c.RenameOrganisation("Acme Ltd")
	fakeClientNoErr(t, err)
	got, err := c.GetOrganisation()
	fakeClientNoErr(t, err)
	if got.ID != org.ID || got.Name != "Acme Ltd" {
		t.Errorf("GetOrganisation = %+v", got)
	}

	accounts, err := c.AddAccountToOrganisation("acc-1")
	fakeClientNoErr(t, err)
	if len(accounts) != 1 || accounts[0].ID != "acc-1" {
		t.Errorf("AddAccountToOrganisation = %+v", accounts)
	}
	accounts, err = c.ListAccountsInOrganisation()
	fakeClientNoErr(t, err)
	if len(accounts) != 1 {
		t.Errorf("ListAccountsInOrganisation returned %d items", len(accounts))
	}
}

func TestFakeClientRoles(t *testing.T) {
	c := newFakeClientT(t)

	role, err := c.CreateRole("ops", "instance.create")
	fakeClientNoErr(t, err)
	if role.ID == "" || role.Name != "ops" || role.Permissions != "instance.create" {
		t.Fatalf("unexpected role: %+v", role)
	}

	roles, err := c.ListRoles()
	fakeClientNoErr(t, err)
	if len(roles) != 1 || roles[0].ID != role.ID {
		t.Errorf("ListRoles = %+v", roles)
	}

	resp, err := c.DeleteRole(role.ID)
	expectFakeSuccess(t, resp, err)
	if roles, _ := c.ListRoles(); len(roles) != 0 {
		t.Errorf("role still present after delete: %+v", roles)
	}

	_, err = c.DeleteRole(role.ID)
	if err == nil {
		t.Error("DeleteRole on a missing role should fail")
	}
}

func TestFakeClientTeams(t *testing.T) {
	c := newFakeClientT(t)

	team, err := c.CreateTeam("platform")
	fakeClientNoErr(t, err)
	if team.ID == "" || team.Name != "platform" {
		t.Fatalf("unexpected team: %+v", team)
	}

	teams, err := c.ListTeams()
	fakeClientNoErr(t, err)
	if len(teams) != 1 || teams[0].ID != team.ID {
		t.Errorf("ListTeams = %+v", teams)
	}

	renamed, err := c.RenameTeam(team.ID, "infra")
	fakeClientNoErr(t, err)
	if renamed.ID != team.ID || renamed.Name != "infra" {
		t.Errorf("RenameTeam = %+v", renamed)
	}

	_, err = c.RenameTeam("missing", "x")
	if err == nil {
		t.Error("RenameTeam on a missing team should fail")
	}

	resp, err := c.DeleteTeam(team.ID)
	expectFakeSuccess(t, resp, err)
	if teams, _ := c.ListTeams(); len(teams) != 0 {
		t.Errorf("team still present after delete: %+v", teams)
	}

	_, err = c.DeleteTeam(team.ID)
	if err == nil {
		t.Error("DeleteTeam on a missing team should fail")
	}
}

func TestFakeClientTeamMembers(t *testing.T) {
	c := newFakeClientT(t)

	members, err := c.AddTeamMember("team-1", "user-1", "instance.create", "role-1")
	fakeClientNoErr(t, err)
	if len(members) != 1 {
		t.Fatalf("AddTeamMember returned %d members", len(members))
	}
	member := members[0]
	if member.ID == "" || member.TeamID != "team-1" || member.UserID != "user-1" || member.Permissions != "instance.create" || member.Roles != "role-1" {
		t.Errorf("unexpected member: %+v", member)
	}

	listed, err := c.ListTeamMembers("team-1")
	fakeClientNoErr(t, err)
	if len(listed) != 1 || listed[0].ID != member.ID {
		t.Errorf("ListTeamMembers = %+v", listed)
	}
	if other, _ := c.ListTeamMembers("team-2"); len(other) != 0 {
		t.Errorf("members leaked into another team: %+v", other)
	}

	updated, err := c.UpdateTeamMember("team-1", member.ID, "*", "role-2")
	fakeClientNoErr(t, err)
	if updated.ID != member.ID || updated.Permissions != "*" || updated.Roles != "role-2" {
		t.Errorf("UpdateTeamMember = %+v", updated)
	}

	_, err = c.UpdateTeamMember("team-1", "missing", "", "")
	if err == nil {
		t.Error("UpdateTeamMember on a missing member should fail")
	}

	resp, err := c.RemoveTeamMember("team-1", member.ID)
	expectFakeSuccess(t, resp, err)
	if listed, _ := c.ListTeamMembers("team-1"); len(listed) != 0 {
		t.Errorf("member still present after removal: %+v", listed)
	}

	_, err = c.RemoveTeamMember("team-1", member.ID)
	if err == nil {
		t.Error("RemoveTeamMember on a missing member should fail")
	}
}

func TestFakeClientCreateLoadBalancerDefaults(t *testing.T) {
	tests := []struct {
		name       string
		cfg        LoadBalancerConfig
		wantAlgo   string
		wantPolicy string
		wantFW     string
	}{
		{
			name:       "defaults applied",
			cfg:        LoadBalancerConfig{Name: "lb"},
			wantAlgo:   "round_robin",
			wantPolicy: "Cluster",
		},
		{
			name:       "explicit values kept",
			cfg:        LoadBalancerConfig{Name: "lb", Algorithm: "least_connections", ExternalTrafficPolicy: "Local", FirewallID: "fw-1"},
			wantAlgo:   "least_connections",
			wantPolicy: "Local",
			wantFW:     "fw-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newFakeClientT(t)
			lb, err := c.CreateLoadBalancer(&tt.cfg)
			fakeClientNoErr(t, err)
			if lb.Algorithm != tt.wantAlgo || lb.ExternalTrafficPolicy != tt.wantPolicy {
				t.Errorf("Algorithm/ExternalTrafficPolicy = %q/%q", lb.Algorithm, lb.ExternalTrafficPolicy)
			}
			if tt.wantFW != "" && lb.FirewallID != tt.wantFW {
				t.Errorf("FirewallID = %q, want %q", lb.FirewallID, tt.wantFW)
			}
			if lb.FirewallID == "" || lb.PublicIP == "" || lb.State != "available" {
				t.Errorf("unexpected load balancer: %+v", lb)
			}
		})
	}
}

func TestFakeClientFindLoadBalancer(t *testing.T) {
	c := newFakeClientT(t)
	c.LoadBalancers = []LoadBalancer{
		{ID: "lb-aaa", Name: "web-1"},
		{ID: "lb-bbb", Name: "web-2"},
		{ID: "lb-ccc", Name: "db"},
	}

	tests := []struct {
		name    string
		search  string
		wantID  string
		wantErr constError
	}{
		{name: "exact name", search: "web-1", wantID: "lb-aaa"},
		{name: "exact ID", search: "lb-bbb", wantID: "lb-bbb"},
		{name: "unique partial", search: "ccc", wantID: "lb-ccc"},
		{name: "multiple partial", search: "web", wantErr: MultipleMatchesError},
		{name: "no match", search: "cache", wantErr: ZeroMatchesError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.FindLoadBalancer(tt.search)
			if tt.wantErr != "" {
				expectFakeErrIs(t, err, tt.wantErr)
				return
			}
			fakeClientNoErr(t, err)
			if got.ID != tt.wantID {
				t.Errorf("ID = %q, want %q", got.ID, tt.wantID)
			}
		})
	}
}

func TestFakeClientUpdateAndDeleteLoadBalancer(t *testing.T) {
	c := newFakeClientT(t)
	lb, err := c.CreateLoadBalancer(&LoadBalancerConfig{Name: "lb"})
	fakeClientNoErr(t, err)

	updated, err := c.UpdateLoadBalancer(lb.ID, &LoadBalancerUpdateConfig{
		Name:      "renamed",
		Algorithm: "least_connections",
		Backends:  []LoadBalancerBackendConfig{{IP: "10.0.0.1", SourcePort: 80, TargetPort: 8080}},
	})
	fakeClientNoErr(t, err)
	if updated.ID != lb.ID || updated.Name != "renamed" || updated.Algorithm != "least_connections" || updated.ExternalTrafficPolicy != "Cluster" {
		t.Errorf("unexpected update result: %+v", updated)
	}

	updated, err = c.UpdateLoadBalancer(lb.ID, &LoadBalancerUpdateConfig{Name: "renamed", ExternalTrafficPolicy: "Local"})
	fakeClientNoErr(t, err)
	if updated.ExternalTrafficPolicy != "Local" {
		t.Errorf("ExternalTrafficPolicy = %q", updated.ExternalTrafficPolicy)
	}

	_, err = c.UpdateLoadBalancer("missing", &LoadBalancerUpdateConfig{})
	if err == nil {
		t.Error("expected an error for a missing item")
	}

	_, err = c.GetLoadBalancer("missing")
	if err == nil {
		t.Error("expected an error for a missing item")
	}

	resp, err := c.DeleteLoadBalancer("missing")
	expectFakeMissing(t, resp, err, DatabaseLoadBalancerNotFoundError)
	if len(c.LoadBalancers) != 1 {
		t.Fatalf("deleting a missing load balancer changed the list: %+v", c.LoadBalancers)
	}
}

func TestFakeClientIPActions(t *testing.T) {
	c := newFakeClientT(t)
	created, err := c.NewIP(&CreateIPRequest{})
	fakeClientNoErr(t, err)
	if created.Name != created.IP {
		t.Errorf("NewIP without a name should default it to the address, got %+v", created)
	}

	ip, err := c.UpdateIP(created.ID, &UpdateIPRequest{Name: "renamed"})
	fakeClientNoErr(t, err)
	if ip.ID != created.ID || ip.IP != created.IP || ip.Name != "renamed" {
		t.Errorf("UpdateIP = %+v", ip)
	}
	if got, _ := c.GetIP(created.ID); got.Name != "renamed" {
		t.Errorf("rename not persisted: %+v", got)
	}

	_, err = c.AssignIP(created.ID, "", "instance", "LON1")
	if err == nil {
		t.Error("AssignIP without a resource ID should fail")
	}

	resp, err := c.AssignIP(created.ID, "i-1", "instance", "LON1")
	expectFakeSuccess(t, resp, err)
	if got, _ := c.GetIP(created.ID); got.AssignedTo.ID != "i-1" || got.AssignedTo.Type != "instance" {
		t.Errorf("assignment not persisted: %+v", got)
	}

	resp, err = c.UnassignIP(created.ID, "LON1")
	expectFakeSuccess(t, resp, err)
	if got, _ := c.GetIP(created.ID); got.AssignedTo != (AssignedTo{}) {
		t.Errorf("unassignment not persisted: %+v", got)
	}

	resp, err = c.DeleteIP(created.ID)
	expectFakeSuccess(t, resp, err)
	if ips, _ := c.ListIPs(); len(ips.Items) != 0 {
		t.Errorf("IP still present after delete: %+v", ips.Items)
	}

	missing := map[string]func() error{
		"GetIP":      func() error { _, err := c.GetIP(created.ID); return err },
		"UpdateIP":   func() error { _, err := c.UpdateIP(created.ID, &UpdateIPRequest{Name: "x"}); return err },
		"DeleteIP":   func() error { _, err := c.DeleteIP(created.ID); return err },
		"AssignIP":   func() error { _, err := c.AssignIP(created.ID, "i-1", "instance", "LON1"); return err },
		"UnassignIP": func() error { _, err := c.UnassignIP(created.ID, "LON1"); return err },
	}
	for name, call := range missing {
		t.Run(name+" unknown IP", func(t *testing.T) {
			expectFakeErrIs(t, call(), ZeroMatchesError)
		})
	}
}

func TestFakeClientAddTeamMemberOnZeroValueClient(t *testing.T) {
	c := &FakeClient{}
	members, err := c.AddTeamMember("team-1", "user-1", "", "")
	fakeClientNoErr(t, err)
	if len(members) != 1 {
		t.Errorf("AddTeamMember returned %d members", len(members))
	}
}

func TestFakeClientTeamUpdatesPersist(t *testing.T) {
	c := newFakeClientT(t)
	team, err := c.CreateTeam("platform")
	fakeClientNoErr(t, err)
	_, err = c.RenameTeam(team.ID, "infra")
	fakeClientNoErr(t, err)
	if teams, _ := c.ListTeams(); teams[0].Name != "infra" {
		t.Errorf("RenameTeam not persisted: %+v", teams)
	}
	_, err = c.RenameTeam("missing", "x")
	expectFakeErrIs(t, err, DatabaseTeamNotFoundError)
}

func TestFakeClientUpdateTeamMemberPersists(t *testing.T) {
	c := newFakeClientT(t)
	c.OrganisationTeamMembers = map[string][]TeamMember{"team-1": {{ID: "m-1", TeamID: "team-1", Permissions: "a", Roles: "r1"}}}

	_, err := c.UpdateTeamMember("team-1", "m-1", "*", "r2")
	fakeClientNoErr(t, err)
	if listed, _ := c.ListTeamMembers("team-1"); listed[0].Permissions != "*" || listed[0].Roles != "r2" {
		t.Errorf("UpdateTeamMember not persisted: %+v", listed)
	}
}

func TestFakeClientUpdateLoadBalancerPersists(t *testing.T) {
	c := newFakeClientT(t)
	lb, err := c.CreateLoadBalancer(&LoadBalancerConfig{Name: "lb", Algorithm: "least_connections"})
	fakeClientNoErr(t, err)

	updated, err := c.UpdateLoadBalancer(lb.ID, &LoadBalancerUpdateConfig{
		Name:     "renamed",
		Backends: []LoadBalancerBackendConfig{{IP: "10.0.0.1", Protocol: "TCP", SourcePort: 80, TargetPort: 8080}},
	})
	fakeClientNoErr(t, err)
	wantBackends := []LoadBalancerBackend{{IP: "10.0.0.1", Protocol: "TCP", SourcePort: 80, TargetPort: 8080}}
	if !reflect.DeepEqual(updated.Backends, wantBackends) {
		t.Errorf("returned Backends = %+v", updated.Backends)
	}

	stored, err := c.GetLoadBalancer(lb.ID)
	fakeClientNoErr(t, err)
	if stored.Name != "renamed" || !reflect.DeepEqual(stored.Backends, wantBackends) {
		t.Errorf("update not persisted: %+v", stored)
	}
	if stored.Algorithm != "least_connections" || stored.ExternalTrafficPolicy != "Cluster" || stored.PublicIP != lb.PublicIP {
		t.Errorf("fields left out of the update changed: %+v", stored)
	}

	_, err = c.UpdateLoadBalancer(lb.ID, &LoadBalancerUpdateConfig{
		EnableProxyProtocol:          "send-proxy",
		SessionAffinity:              "ClientIP",
		SessionAffinityConfigTimeout: 60,
		FirewallID:                   "fw-9",
	})
	fakeClientNoErr(t, err)
	stored, err = c.GetLoadBalancer(lb.ID)
	fakeClientNoErr(t, err)
	if stored.EnableProxyProtocol != "send-proxy" || stored.SessionAffinity != "ClientIP" || stored.SessionAffinityConfigTimeout != 60 ||
		stored.FirewallID != "fw-9" || stored.Name != "renamed" {
		t.Errorf("second update not applied: %+v", stored)
	}
}

func TestFakeClientUpdateKubernetesClusterPool(t *testing.T) {
	newClient := func(t *testing.T) *FakeClient {
		c := newFakeClientT(t)
		c.Clusters = []KubernetesCluster{{ID: "cluster-1", Pools: []KubernetesPool{{ID: "pool-1", Count: 2, Size: "small"}}}}
		return c
	}

	t.Run("persists the update", func(t *testing.T) {
		c := newClient(t)
		count := 5
		labels := map[string]string{"tier": "web"}
		taints := []corev1.Taint{{Key: "dedicated", Value: "web", Effect: corev1.TaintEffectNoSchedule}}
		updated, err := c.UpdateKubernetesClusterPool("cluster-1", "pool-1", &KubernetesClusterPoolUpdateConfig{Count: &count, Labels: labels, Taints: taints})
		fakeClientNoErr(t, err)
		if updated.Count != 5 || !reflect.DeepEqual(updated.Labels, labels) || !reflect.DeepEqual(updated.Taints, taints) {
			t.Errorf("returned pool = %+v", updated)
		}
		stored, err := c.GetKubernetesClusterPool("cluster-1", "pool-1")
		fakeClientNoErr(t, err)
		if stored.Count != 5 || stored.Size != "small" || !reflect.DeepEqual(stored.Labels, labels) || !reflect.DeepEqual(stored.Taints, taints) {
			t.Errorf("update not persisted: %+v", stored)
		}
	})

	t.Run("nil count keeps the current count", func(t *testing.T) {
		c := newClient(t)
		updated, err := c.UpdateKubernetesClusterPool("cluster-1", "pool-1", &KubernetesClusterPoolUpdateConfig{Size: "large"})
		fakeClientNoErr(t, err)
		if updated.Count != 2 || updated.Size != "large" {
			t.Errorf("returned pool = %+v", updated)
		}
	})
}

func TestFakeClientNewKubernetesClustersInstances(t *testing.T) {
	c := newFakeClientT(t)
	cluster, err := c.NewKubernetesClusters(&KubernetesClusterConfig{Name: "prod", NumTargetNodes: 3, TargetNodesSize: "g4s.kube.small"})
	fakeClientNoErr(t, err)

	if len(cluster.Instances) != 3 {
		t.Fatalf("cluster has %d instances, want 3", len(cluster.Instances))
	}
	seen := map[string]bool{}
	for _, in := range cluster.Instances {
		if seen[in.ID] {
			t.Errorf("duplicate instance %q", in.ID)
		}
		seen[in.ID] = true
	}
	if !reflect.DeepEqual(cluster.Instances, cluster.Pools[0].Instances) {
		t.Errorf("cluster and pool instances differ: %+v vs %+v", cluster.Instances, cluster.Pools[0].Instances)
	}

	cluster.Instances[0].Hostname = "changed"
	if cluster.Pools[0].Instances[0].Hostname == "changed" {
		t.Error("cluster instances share their backing array with the pool")
	}

	pool, err := c.GetKubernetesClusterPool(cluster.ID, cluster.Pools[0].ID)
	fakeClientNoErr(t, err)
	if pool.ID == "" || pool.Count != 3 || pool.Size != "g4s.kube.small" {
		t.Errorf("unexpected pool: %+v", pool)
	}
}

func TestFakeClientCreateNetworkAllocationPool(t *testing.T) {
	c := newFakeClientT(t)
	result, err := c.CreateNetwork(NetworkConfig{
		Label: "vlan",
		VLanConfig: &VLANConnectConfig{
			AllocationPoolV4Start: "10.0.0.10",
			AllocationPoolV4End:   "10.0.0.20",
		},
	})
	fakeClientNoErr(t, err)
	network, err := c.FindNetwork("vlan")
	fakeClientNoErr(t, err)
	if network.ID != result.ID || network.AllocationPoolV4Start != "10.0.0.10" || network.AllocationPoolV4End != "10.0.0.20" {
		t.Errorf("allocation pool = %q-%q", network.AllocationPoolV4Start, network.AllocationPoolV4End)
	}
}

func TestFakeClientRenameNetwork(t *testing.T) {
	c := newFakeClientT(t)
	created, err := c.NewNetwork("backend")
	fakeClientNoErr(t, err)

	renamed, err := c.RenameNetwork("frontend", created.ID)
	fakeClientNoErr(t, err)
	if renamed.Label != "frontend" {
		t.Errorf("RenameNetwork Label = %q", renamed.Label)
	}

	found, err := c.FindNetwork("frontend")
	fakeClientNoErr(t, err)
	if found.ID != created.ID || found.Label != "frontend" {
		t.Errorf("FindNetwork by new label = %+v", found)
	}

	_, err = c.RenameNetwork("x", "missing")
	expectFakeErrIs(t, err, DatabaseNetworkNotFoundError)
}

func TestFakeClientGetDefaultNetworkError(t *testing.T) {
	c := newFakeClientT(t)
	_, err := c.GetDefaultNetwork()
	if err == nil || err.Error() != "no default network found" || errors.Is(err, ZeroMatchesError) {
		t.Errorf("GetDefaultNetwork error = %v, want the real Client's plain error", err)
	}
}

func TestFakeClientUpdatesReturnUpdatedObject(t *testing.T) {
	c := newFakeClientT(t)

	cluster, err := c.NewKubernetesClusters(&KubernetesClusterConfig{Name: "old", NumTargetNodes: 1})
	fakeClientNoErr(t, err)
	updatedCluster, err := c.UpdateKubernetesCluster(cluster.ID, &KubernetesClusterConfig{Name: "new", NumTargetNodes: 2, TargetNodesSize: "large"})
	fakeClientNoErr(t, err)
	if updatedCluster.Name != "new" || updatedCluster.NumTargetNode != 2 || updatedCluster.TargetNodeSize != "large" {
		t.Errorf("UpdateKubernetesCluster returned %+v", updatedCluster)
	}

	c.SSHKeys = []SSHKey{{ID: "key-1", Name: "old"}}
	key, err := c.UpdateSSHKey("new", "key-1")
	fakeClientNoErr(t, err)
	if key.Name != "new" {
		t.Errorf("UpdateSSHKey returned %+v", key)
	}

	hook, err := c.CreateWebhook(&WebhookConfig{URL: "https://old.example.com"})
	fakeClientNoErr(t, err)
	updatedHook, err := c.UpdateWebhook(hook.ID, &WebhookConfig{URL: "https://new.example.com", Secret: "s", Events: []string{"a"}})
	fakeClientNoErr(t, err)
	if updatedHook.URL != "https://new.example.com" || updatedHook.Secret != "s" || len(updatedHook.Events) != 1 {
		t.Errorf("UpdateWebhook returned %+v", updatedHook)
	}
}

func TestFakeClientNewSSHKeyLifecycle(t *testing.T) {
	c := newFakeClientT(t)
	resp, err := c.NewSSHKey("laptop", "ssh-ed25519 AAAA")
	expectFakeSuccess(t, resp, err)
	if resp.ID == "" {
		t.Fatal("NewSSHKey returned no ID")
	}

	found, err := c.FindSSHKey(resp.ID)
	fakeClientNoErr(t, err)
	if found.Name != "laptop" || found.PublicKey != "ssh-ed25519 AAAA" {
		t.Errorf("stored key = %+v", found)
	}

	_, err = c.UpdateSSHKey("desktop", resp.ID)
	fakeClientNoErr(t, err)
	resp, err = c.DeleteSSHKey(resp.ID)
	expectFakeSuccess(t, resp, err)
	if len(c.SSHKeys) != 0 {
		t.Errorf("key still present after delete: %+v", c.SSHKeys)
	}
}

func TestFakeClientFirewallRulesScopedToFirewall(t *testing.T) {
	c := newFakeClientT(t)
	rule, err := c.NewFirewallRule(&FirewallRuleConfig{FirewallID: "fw-1", Protocol: "tcp", Direction: "ingress", Action: "allow", Ports: "80,443"})
	fakeClientNoErr(t, err)
	if rule.FirewallID != "fw-1" || rule.Direction != "ingress" || rule.Action != "allow" || rule.Ports != "80,443" {
		t.Errorf("NewFirewallRule = %+v", rule)
	}
	_, err = c.NewFirewallRule(&FirewallRuleConfig{FirewallID: "fw-2", Protocol: "udp"})
	fakeClientNoErr(t, err)

	rules, err := c.ListFirewallRules("fw-1")
	fakeClientNoErr(t, err)
	if len(rules) != 1 || rules[0].ID != rule.ID {
		t.Errorf("ListFirewallRules(fw-1) = %+v", rules)
	}

	found, err := c.FindFirewallRule("fw-1", rule.ID)
	fakeClientNoErr(t, err)
	if found.ID != rule.ID {
		t.Errorf("FindFirewallRule ID = %q", found.ID)
	}
}

func TestFakeClientFindFirewallRule(t *testing.T) {
	c := newFakeClientT(t)
	c.FirewallRules = []FirewallRule{
		{ID: "10", FirewallID: "fw-1"},
		{ID: "1", FirewallID: "fw-1"},
		{ID: "11", FirewallID: "fw-1"},
		{ID: "2", FirewallID: "fw-2"},
	}

	tests := []struct {
		name    string
		search  string
		wantID  string
		wantErr constError
	}{
		{name: "exact ID beats partial IDs", search: "1", wantID: "1"},
		{name: "unique partial ID", search: "0", wantID: "10"},
		{name: "rule of another firewall", search: "2", wantErr: ZeroMatchesError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.FindFirewallRule("fw-1", tt.search)
			if tt.wantErr != "" {
				expectFakeErrIs(t, err, tt.wantErr)
				return
			}
			fakeClientNoErr(t, err)
			if got.ID != tt.wantID {
				t.Errorf("ID = %q, want %q", got.ID, tt.wantID)
			}
		})
	}
}

func TestFakeClientNewFirewallUsesConfig(t *testing.T) {
	c := newFakeClientT(t)
	result, err := c.NewFirewall(&FirewallConfig{Name: "web", NetworkID: "net-1"})
	fakeClientNoErr(t, err)
	if result.Name != "web" {
		t.Errorf("NewFirewall Name = %q", result.Name)
	}
	found, err := c.FindFirewall("web")
	fakeClientNoErr(t, err)
	if found.ID != result.ID || found.NetworkID != "net-1" {
		t.Errorf("stored firewall = %+v", found)
	}
}

func TestFakeClientNewFirewallNilConfig(t *testing.T) {
	c := newFakeClientT(t)
	result, err := c.NewFirewall(nil)
	fakeClientNoErr(t, err)
	if result.ID == "" || len(c.Firewalls) != 1 {
		t.Errorf("NewFirewall(nil) = %+v, stored %+v", result, c.Firewalls)
	}
}

func TestFakeClientCreateInstanceSSHKeyID(t *testing.T) {
	c := newFakeClientT(t)
	instance, err := c.CreateInstance(&InstanceConfig{Hostname: "web", SSHKeyID: "key-1"})
	fakeClientNoErr(t, err)
	if instance.SSHKeyID != "key-1" || instance.SSHKey != "" {
		t.Errorf("SSHKeyID/SSHKey = %q/%q", instance.SSHKeyID, instance.SSHKey)
	}
}

func TestFakeClientIPsStored(t *testing.T) {
	c := newFakeClientT(t)
	first, err := c.NewIP(&CreateIPRequest{Name: "first"})
	fakeClientNoErr(t, err)
	if first.Name != "first" || first.IP == "" {
		t.Fatalf("NewIP = %+v", first)
	}
	second, err := c.NewIP(&CreateIPRequest{Name: "second"})
	fakeClientNoErr(t, err)

	got, err := c.GetIP(first.ID)
	fakeClientNoErr(t, err)
	if *got != *first {
		t.Errorf("GetIP = %+v, want %+v", got, first)
	}
	got.Name = "changed"
	if again, _ := c.GetIP(first.ID); again.Name != "first" {
		t.Errorf("changing GetIP's result changed the stored IP: %+v", again)
	}

	found, err := c.FindIP("second")
	fakeClientNoErr(t, err)
	if found.ID != second.ID {
		t.Errorf("FindIP ID = %q, want %q", found.ID, second.ID)
	}

	ips, err := c.ListIPs()
	fakeClientNoErr(t, err)
	if len(ips.Items) != 2 || ips.Page != 1 || ips.Pages != 1 || ips.PerPage != 2 {
		t.Errorf("ListIPs = %+v", ips)
	}
}

func TestFakeClientListChargesReturnsStored(t *testing.T) {
	c := newFakeClientT(t)
	c.Charges = []Charge{{Code: "instance", Label: "web", NumHours: 3}}
	charges, err := c.ListCharges(time.Now().Add(-time.Hour), time.Now())
	fakeClientNoErr(t, err)
	if !reflect.DeepEqual(charges, c.Charges) {
		t.Errorf("ListCharges = %+v", charges)
	}
}

func TestFakeClientUpdateDNSDomainRenames(t *testing.T) {
	c := newFakeClientT(t)
	created, err := c.CreateDNSDomain("example.com")
	fakeClientNoErr(t, err)
	other, err := c.CreateDNSDomain("other.com")
	fakeClientNoErr(t, err)

	updated, err := c.UpdateDNSDomain(&DNSDomain{ID: created.ID, Name: other.Name}, "example.org")
	fakeClientNoErr(t, err)
	if updated.ID != created.ID || updated.Name != "example.org" {
		t.Errorf("UpdateDNSDomain = %+v", updated)
	}
	if _, err := c.GetDNSDomain("example.org"); err != nil {
		t.Errorf("rename not persisted: %v", err)
	}
	if _, err := c.GetDNSDomain("other.com"); err != nil {
		t.Errorf("UpdateDNSDomain renamed the domain matching by name: %v", err)
	}
}

func TestFakeClientDeleteDNSDomainByID(t *testing.T) {
	c := newFakeClientT(t)
	created, err := c.CreateDNSDomain("example.com")
	fakeClientNoErr(t, err)

	resp, err := c.DeleteDNSDomain(&DNSDomain{ID: created.ID})
	expectFakeSuccess(t, resp, err)
	if len(c.Domains) != 0 {
		t.Errorf("domain not deleted: %+v", c.Domains)
	}

	if _, err := c.DeleteDNSDomain(&DNSDomain{Name: "example.com"}); !errors.Is(err, ErrDNSDomainNotFound) {
		t.Errorf("DeleteDNSDomain by name only = %v, want ErrDNSDomainNotFound", err)
	}
}

func TestFakeClientDNSRecordsMatchDomain(t *testing.T) {
	c := newFakeClientT(t)
	record, err := c.CreateDNSRecord("dom-1", &DNSRecordConfig{Type: DNSRecordTypeA, Name: "www", Value: "10.0.0.1"})
	fakeClientNoErr(t, err)
	elsewhere := &DNSRecord{ID: record.ID, DNSDomainID: "dom-2"}

	if _, err := c.UpdateDNSRecord(elsewhere, &DNSRecordConfig{Name: "web"}); !errors.Is(err, ErrDNSRecordNotFound) {
		t.Errorf("UpdateDNSRecord on another domain = %v, want ErrDNSRecordNotFound", err)
	}
	if _, err := c.DeleteDNSRecord(elsewhere); !errors.Is(err, ErrDNSRecordNotFound) {
		t.Errorf("DeleteDNSRecord on another domain = %v, want ErrDNSRecordNotFound", err)
	}

	_, err = c.DeleteDNSRecord(&DNSRecord{DNSDomainID: "dom-1"})
	expectFakeErrIs(t, err, IDisEmptyError)
	_, err = c.DeleteDNSRecord(&DNSRecord{ID: record.ID})
	expectFakeErrIs(t, err, IDisEmptyError)

	if len(c.DomainRecords) != 1 || c.DomainRecords[0].Name != "www" {
		t.Errorf("stored records changed: %+v", c.DomainRecords)
	}
}

func TestFakeClientUpdateDNSRecordKeepsID(t *testing.T) {
	c := newFakeClientT(t)
	record, err := c.CreateDNSRecord("dom-1", &DNSRecordConfig{Type: DNSRecordTypeA, Name: "www", Value: "10.0.0.1"})
	fakeClientNoErr(t, err)

	updated, err := c.UpdateDNSRecord(record, &DNSRecordConfig{Type: DNSRecordTypeA, Name: "web", Value: "10.0.0.2"})
	fakeClientNoErr(t, err)
	if updated.ID != record.ID {
		t.Errorf("UpdateDNSRecord changed the ID from %q to %q", record.ID, updated.ID)
	}
	if _, err := c.GetDNSRecord("dom-1", record.ID); err != nil {
		t.Errorf("record not found by its original ID: %v", err)
	}
}

func TestFakeClientListDNSRecordsScopedToDomain(t *testing.T) {
	c := newFakeClientT(t)
	record, err := c.CreateDNSRecord("dom-1", &DNSRecordConfig{Name: "www"})
	fakeClientNoErr(t, err)
	_, err = c.CreateDNSRecord("dom-2", &DNSRecordConfig{Name: "mail"})
	fakeClientNoErr(t, err)

	records, err := c.ListDNSRecords("dom-1")
	fakeClientNoErr(t, err)
	if len(records) != 1 || records[0].ID != record.ID {
		t.Errorf("ListDNSRecords(dom-1) = %+v", records)
	}
}

func TestFakeClientFindWebhookIgnoresSecret(t *testing.T) {
	c := newFakeClientT(t)
	hook, err := c.CreateWebhook(&WebhookConfig{URL: "https://hooks.example.com", Secret: "s3cret"})
	fakeClientNoErr(t, err)

	_, err = c.FindWebhook("s3cret")
	expectFakeErrIs(t, err, ZeroMatchesError)

	found, err := c.FindWebhook(hook.ID)
	fakeClientNoErr(t, err)
	if found.ID != hook.ID {
		t.Errorf("FindWebhook by ID = %+v", found)
	}
}

func TestFakeClientFindKubernetesClusterPoolMissing(t *testing.T) {
	c := newFakeClientT(t)
	c.Clusters = []KubernetesCluster{{ID: "cluster-1", Pools: []KubernetesPool{{ID: "pool-1"}}}}
	_, err := c.FindKubernetesClusterPool("cluster-1", "missing")
	expectFakeErrIs(t, err, ZeroMatchesError)
}

func TestFakeClientKubernetesPoolNotFoundErrors(t *testing.T) {
	c := newFakeClientT(t)
	c.Clusters = []KubernetesCluster{{ID: "cluster-1", Pools: []KubernetesPool{{ID: "pool-1", Instances: []KubernetesInstance{{ID: "i-1"}}}}}}
	count := 1

	_, err := c.GetKubernetesClusterPool("cluster-1", "missing")
	expectFakeErrIs(t, err, DatabaseClusterPoolNotFoundError)
	_, err = c.UpdateKubernetesClusterPool("cluster-1", "missing", &KubernetesClusterPoolUpdateConfig{Count: &count})
	expectFakeErrIs(t, err, DatabaseClusterPoolNotFoundError)
	_, err = c.DeleteKubernetesClusterPoolInstance("cluster-1", "missing", "i-1")
	expectFakeErrIs(t, err, DatabaseClusterPoolNotFoundError)
	_, err = c.DeleteKubernetesClusterPoolInstance("cluster-1", "pool-1", "missing")
	expectFakeErrIs(t, err, DatabaseClusterPoolInstanceNotFoundError)
}

// fakeFindItem is seeded into whichever FakeClient collection a Find* method searches.
type fakeFindItem struct{ id, name string }

func TestFakeClientFindMatchesLikeRealClient(t *testing.T) {
	items := []fakeFindItem{{"id-bbb", "web-2"}, {"id-aaa", "web"}, {"id-ccc", "db"}}

	finders := []struct {
		name string
		seed func(c *FakeClient)
		find func(c *FakeClient, search string) (string, error)
		// singleKey finders match on one field only, which is seeded with the item's name.
		singleKey bool
	}{
		{
			name: "FindDNSDomain",
			seed: func(c *FakeClient) {
				for _, it := range items {
					c.Domains = append(c.Domains, DNSDomain{ID: it.id, Name: it.name})
				}
			},
			find: func(c *FakeClient, s string) (string, error) {
				r, err := c.FindDNSDomain(s)
				return idOf(r, err, func(r *DNSDomain) string { return r.ID })
			},
		},
		{
			name: "FindFirewall",
			seed: func(c *FakeClient) {
				for _, it := range items {
					c.Firewalls = append(c.Firewalls, Firewall{ID: it.id, Name: it.name})
				}
			},
			find: func(c *FakeClient, s string) (string, error) {
				r, err := c.FindFirewall(s)
				return idOf(r, err, func(r *Firewall) string { return r.ID })
			},
		},
		{
			name: "FindInstance",
			seed: func(c *FakeClient) {
				for _, it := range items {
					c.Instances = append(c.Instances, Instance{ID: it.id, Hostname: it.name})
				}
			},
			find: func(c *FakeClient, s string) (string, error) {
				r, err := c.FindInstance(s)
				return idOf(r, err, func(r *Instance) string { return r.ID })
			},
		},
		{
			name: "FindInstanceSizes",
			seed: func(c *FakeClient) {
				c.InstanceSizes = nil
				for _, it := range items {
					c.InstanceSizes = append(c.InstanceSizes, InstanceSize{Name: it.name})
				}
			},
			find: func(c *FakeClient, s string) (string, error) {
				r, err := c.FindInstanceSizes(s)
				return idOf(r, err, func(r *InstanceSize) string { return r.Name })
			},
			singleKey: true,
		},
		{
			name: "FindKubernetesCluster",
			seed: func(c *FakeClient) {
				for _, it := range items {
					c.Clusters = append(c.Clusters, KubernetesCluster{ID: it.id, Name: it.name})
				}
			},
			find: func(c *FakeClient, s string) (string, error) {
				r, err := c.FindKubernetesCluster(s)
				return idOf(r, err, func(r *KubernetesCluster) string { return r.ID })
			},
		},
		{
			name: "FindKubernetesClusterInstance",
			seed: func(c *FakeClient) {
				cluster := KubernetesCluster{ID: "cluster-1"}
				for _, it := range items {
					cluster.Instances = append(cluster.Instances, KubernetesInstance{ID: it.id, Hostname: it.name})
					c.Instances = append(c.Instances, Instance{ID: it.id, Hostname: it.name})
				}
				c.Clusters = []KubernetesCluster{cluster}
			},
			find: func(c *FakeClient, s string) (string, error) {
				r, err := c.FindKubernetesClusterInstance("cluster-1", s)
				return idOf(r, err, func(r *Instance) string { return r.ID })
			},
		},
		{
			name: "FindKubernetesClusterPool",
			seed: func(c *FakeClient) {
				cluster := KubernetesCluster{ID: "cluster-1"}
				for _, it := range items {
					cluster.Pools = append(cluster.Pools, KubernetesPool{ID: it.name})
				}
				c.Clusters = []KubernetesCluster{cluster}
			},
			find: func(c *FakeClient, s string) (string, error) {
				r, err := c.FindKubernetesClusterPool("cluster-1", s)
				return idOf(r, err, func(r *KubernetesPool) string { return r.ID })
			},
			singleKey: true,
		},
		{
			name: "FindNetwork",
			seed: func(c *FakeClient) {
				for _, it := range items {
					c.Networks = append(c.Networks, Network{ID: it.id, Name: it.name})
				}
			},
			find: func(c *FakeClient, s string) (string, error) {
				r, err := c.FindNetwork(s)
				return idOf(r, err, func(r *Network) string { return r.ID })
			},
		},
		{
			name: "FindSSHKey",
			seed: func(c *FakeClient) {
				for _, it := range items {
					c.SSHKeys = append(c.SSHKeys, SSHKey{ID: it.id, Name: it.name})
				}
			},
			find: func(c *FakeClient, s string) (string, error) {
				r, err := c.FindSSHKey(s)
				return idOf(r, err, func(r *SSHKey) string { return r.ID })
			},
		},
		{
			name: "FindDiskImage",
			seed: func(c *FakeClient) {
				c.DiskImage = nil
				for _, it := range items {
					c.DiskImage = append(c.DiskImage, DiskImage{ID: it.id, Name: it.name})
				}
			},
			find: func(c *FakeClient, s string) (string, error) {
				r, err := c.FindDiskImage(s)
				return idOf(r, err, func(r *DiskImage) string { return r.ID })
			},
		},
		{
			name: "FindVolume",
			seed: func(c *FakeClient) {
				for _, it := range items {
					c.Volumes = append(c.Volumes, Volume{ID: it.id, Name: it.name})
				}
			},
			find: func(c *FakeClient, s string) (string, error) {
				r, err := c.FindVolume(s)
				return idOf(r, err, func(r *Volume) string { return r.ID })
			},
		},
		{
			name: "FindWebhook",
			seed: func(c *FakeClient) {
				for _, it := range items {
					c.Webhooks = append(c.Webhooks, Webhook{ID: it.id, URL: it.name})
				}
			},
			find: func(c *FakeClient, s string) (string, error) {
				r, err := c.FindWebhook(s)
				return idOf(r, err, func(r *Webhook) string { return r.ID })
			},
		},
		{
			name: "FindIP",
			seed: func(c *FakeClient) {
				for i, it := range items {
					c.IP = append(c.IP, IP{ID: it.id, Name: it.name, IP: "192.0.2." + string(rune('1'+i))})
				}
			},
			find: func(c *FakeClient, s string) (string, error) {
				r, err := c.FindIP(s)
				return idOf(r, err, func(r *IP) string { return r.ID })
			},
		},
		{
			name: "FindLoadBalancer",
			seed: func(c *FakeClient) {
				for _, it := range items {
					c.LoadBalancers = append(c.LoadBalancers, LoadBalancer{ID: it.id, Name: it.name})
				}
			},
			find: func(c *FakeClient, s string) (string, error) {
				r, err := c.FindLoadBalancer(s)
				return idOf(r, err, func(r *LoadBalancer) string { return r.ID })
			},
		},
	}

	cases := []struct {
		name      string
		search    string
		wantID    string
		wantName  string
		wantErr   constError
		needsIDAs bool
	}{
		{name: "exact match beats an earlier partial", search: "web", wantID: "id-aaa", wantName: "web"},
		{name: "unique partial", search: "db", wantID: "id-ccc", wantName: "db"},
		{name: "exact ID", search: "id-ccc", wantID: "id-ccc", needsIDAs: true},
		{name: "multiple partials", search: "we", wantErr: MultipleMatchesError},
		{name: "no match", search: "cache", wantErr: ZeroMatchesError},
	}

	for _, f := range finders {
		for _, tt := range cases {
			if tt.needsIDAs && f.singleKey {
				continue
			}
			t.Run(f.name+"/"+tt.name, func(t *testing.T) {
				c := newFakeClientT(t)
				f.seed(c)
				got, err := f.find(c, tt.search)
				if tt.wantErr != "" {
					expectFakeErrIs(t, err, tt.wantErr)
					return
				}
				fakeClientNoErr(t, err)
				want := tt.wantID
				if f.singleKey {
					want = tt.wantName
				}
				if got != want {
					t.Errorf("got %q, want %q", got, want)
				}
			})
		}
	}
}

func idOf[T any](r *T, err error, id func(*T) string) (string, error) {
	if err != nil {
		return "", err
	}
	return id(r), nil
}

func TestFakeClientFindKubernetesIgnoresNameCase(t *testing.T) {
	c := newFakeClientT(t)
	c.Clusters = []KubernetesCluster{{ID: "cluster-1", Name: "Prod", Instances: []KubernetesInstance{{ID: "i-1"}}}}
	c.Instances = []Instance{{ID: "i-1", Hostname: "Web-Node"}}

	for _, search := range []string{"prod", "PRO"} {
		cluster, err := c.FindKubernetesCluster(search)
		fakeClientNoErr(t, err)
		if cluster.ID != "cluster-1" {
			t.Errorf("FindKubernetesCluster(%q) ID = %q", search, cluster.ID)
		}
	}
	for _, search := range []string{"web-node", "NODE"} {
		instance, err := c.FindKubernetesClusterInstance("cluster-1", search)
		fakeClientNoErr(t, err)
		if instance.ID != "i-1" {
			t.Errorf("FindKubernetesClusterInstance(%q) ID = %q", search, instance.ID)
		}
	}
}

func TestFakeClientMissingItemsReturnNotFound(t *testing.T) {
	tests := []struct {
		name    string
		call    func(c *FakeClient) (*SimpleResponse, error)
		wantErr constError
	}{
		{"DeleteFirewall", func(c *FakeClient) (*SimpleResponse, error) { return c.DeleteFirewall("missing") }, DatabaseFirewallNotFoundError},
		{"DeleteFirewallRule", func(c *FakeClient) (*SimpleResponse, error) { return c.DeleteFirewallRule("fw-1", "missing") }, ZeroMatchesError},
		{"SetInstanceTags", func(c *FakeClient) (*SimpleResponse, error) { return c.SetInstanceTags(&Instance{ID: "missing"}, "a") }, DatabaseInstanceNotFoundError},
		{"UpdateInstance", func(c *FakeClient) (*SimpleResponse, error) { return c.UpdateInstance(&Instance{ID: "missing"}) }, DatabaseInstanceNotFoundError},
		{"DeleteInstance", func(c *FakeClient) (*SimpleResponse, error) { return c.DeleteInstance("missing") }, DatabaseInstanceNotFoundError},
		{"UpgradeInstance", func(c *FakeClient) (*SimpleResponse, error) { return c.UpgradeInstance("missing", "g3.large") }, DatabaseInstanceNotFoundError},
		{"MovePublicIPToInstance unknown instance", func(c *FakeClient) (*SimpleResponse, error) {
			return c.MovePublicIPToInstance("missing", "1.2.3.4")
		}, DatabaseInstanceNotFoundError},
		{"MovePublicIPToInstance unknown address", func(c *FakeClient) (*SimpleResponse, error) {
			return c.MovePublicIPToInstance("i-1", "9.9.9.9")
		}, ZeroMatchesError},
		{"SetInstanceFirewall", func(c *FakeClient) (*SimpleResponse, error) { return c.SetInstanceFirewall("missing", "fw-1") }, DatabaseInstanceNotFoundError},
		{"DeleteKubernetesCluster", func(c *FakeClient) (*SimpleResponse, error) { return c.DeleteKubernetesCluster("missing") }, DatabaseKubernetesClusterNotFoundError},
		{"DeleteNetwork", func(c *FakeClient) (*SimpleResponse, error) { return c.DeleteNetwork("missing") }, DatabaseNetworkNotFoundError},
		{"DeleteSSHKey", func(c *FakeClient) (*SimpleResponse, error) { return c.DeleteSSHKey("missing") }, DatabaseSSHKeyNotFoundError},
		{"DeleteVolume", func(c *FakeClient) (*SimpleResponse, error) { return c.DeleteVolume("missing") }, DatabaseVolumeNotFoundError},
		{"DeleteVolumeAndAllSnapshot", func(c *FakeClient) (*SimpleResponse, error) { return c.DeleteVolumeAndAllSnapshot("missing") }, DatabaseVolumeNotFoundError},
		{"DeleteVolumeSnapshot", func(c *FakeClient) (*SimpleResponse, error) { return c.DeleteVolumeSnapshot("missing") }, ZeroMatchesError},
		{"DeleteWebhook", func(c *FakeClient) (*SimpleResponse, error) { return c.DeleteWebhook("missing") }, DatabaseWebhookNotFoundError},
		{"DeleteLoadBalancer", func(c *FakeClient) (*SimpleResponse, error) { return c.DeleteLoadBalancer("missing") }, DatabaseLoadBalancerNotFoundError},
		{"DeleteFirewallRule on another firewall", func(c *FakeClient) (*SimpleResponse, error) {
			c.FirewallRules = []FirewallRule{{ID: "rule-1", FirewallID: "fw-1"}}
			return c.DeleteFirewallRule("fw-2", "rule-1")
		}, ZeroMatchesError},
		{"DeleteRole", func(c *FakeClient) (*SimpleResponse, error) { return c.DeleteRole("missing") }, ZeroMatchesError},
		{"DeleteTeam", func(c *FakeClient) (*SimpleResponse, error) { return c.DeleteTeam("missing") }, DatabaseTeamNotFoundError},
		{"RemoveTeamMember", func(c *FakeClient) (*SimpleResponse, error) { return c.RemoveTeamMember("team-1", "missing") }, ZeroMatchesError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newFakeClientT(t)
			c.Instances = []Instance{{ID: "i-1", PublicIP: "1.2.3.4"}}
			resp, err := tt.call(c)
			expectFakeErrIs(t, err, tt.wantErr)
			if resp != nil {
				t.Errorf("expected a nil response alongside the error, got %+v", resp)
			}
		})
	}
}

func TestFakeClientLookupsReturnNotFound(t *testing.T) {
	tests := []struct {
		name    string
		call    func(c *FakeClient) error
		wantErr constError
	}{
		{"GetInstance", func(c *FakeClient) error { _, err := c.GetInstance("missing"); return err }, DatabaseInstanceNotFoundError},
		{"GetKubernetesCluster", func(c *FakeClient) error { _, err := c.GetKubernetesCluster("missing"); return err }, DatabaseKubernetesClusterNotFoundError},
		{"UpdateKubernetesCluster", func(c *FakeClient) error {
			_, err := c.UpdateKubernetesCluster("missing", &KubernetesClusterConfig{})
			return err
		}, DatabaseKubernetesClusterNotFoundError},
		{"ListKubernetesClusterInstances", func(c *FakeClient) error { _, err := c.ListKubernetesClusterInstances("missing"); return err }, DatabaseKubernetesClusterNotFoundError},
		{"RenameFirewall", func(c *FakeClient) error { _, err := c.RenameFirewall("missing", &FirewallConfig{}); return err }, DatabaseFirewallNotFoundError},
		{"UpdateSSHKey", func(c *FakeClient) error { _, err := c.UpdateSSHKey("name", "missing"); return err }, DatabaseSSHKeyNotFoundError},
		{"UpdateWebhook", func(c *FakeClient) error { _, err := c.UpdateWebhook("missing", &WebhookConfig{}); return err }, DatabaseWebhookNotFoundError},
		{"GetDiskImage", func(c *FakeClient) error { _, err := c.GetDiskImage("missing"); return err }, DatabaseDiskImageNotFoundError},
		{"GetVolume", func(c *FakeClient) error { _, err := c.GetVolume("missing"); return err }, DatabaseVolumeNotFoundError},
		{"ResizeVolume", func(c *FakeClient) error { _, err := c.ResizeVolume("missing", 10); return err }, DatabaseVolumeNotFoundError},
		{"AttachVolume", func(c *FakeClient) error { _, err := c.AttachVolume("missing", VolumeAttachConfig{}); return err }, DatabaseVolumeNotFoundError},
		{"DetachVolume", func(c *FakeClient) error { _, err := c.DetachVolume("missing"); return err }, DatabaseVolumeNotFoundError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expectFakeErrIs(t, tt.call(newFakeClientT(t)), tt.wantErr)
		})
	}
}

func TestFakeClientDeleteWhileRangingOverList(t *testing.T) {
	c := newFakeClientT(t)
	for _, name := range []string{"a", "b", "c"} {
		_, err := c.NewVolume(&VolumeConfig{Name: name})
		fakeClientNoErr(t, err)
		_, err = c.NewIP(&CreateIPRequest{Name: name})
		fakeClientNoErr(t, err)
	}

	volumes, err := c.ListVolumes()
	fakeClientNoErr(t, err)
	for _, v := range volumes {
		resp, err := c.DeleteVolume(v.ID)
		expectFakeSuccess(t, resp, err)
	}

	ips, err := c.ListIPs()
	fakeClientNoErr(t, err)
	for _, ip := range ips.Items {
		resp, err := c.DeleteIP(ip.ID)
		expectFakeSuccess(t, resp, err)
	}

	if len(c.Volumes) != 0 || len(c.IP) != 0 {
		t.Errorf("left behind volumes %+v and IPs %+v", c.Volumes, c.IP)
	}
}

func TestFakeClientResultsDontShareState(t *testing.T) {
	c := newFakeClientT(t)
	created, err := c.NewKubernetesClusters(&KubernetesClusterConfig{Name: "prod", NumTargetNodes: 2, TargetNodesSize: "g4s.kube.small"})
	fakeClientNoErr(t, err)
	c.Clusters[0].Pools[0].Labels = map[string]string{"role": "web"}
	poolID := created.Pools[0].ID

	mutateCluster := func(k *KubernetesCluster) {
		k.Instances[0].Hostname = "changed"
		mutatePool(&k.Pools[0])
	}
	list, err := c.ListKubernetesClusters()
	fakeClientNoErr(t, err)
	got, err := c.GetKubernetesCluster(created.ID)
	fakeClientNoErr(t, err)
	found, err := c.FindKubernetesCluster("prod")
	fakeClientNoErr(t, err)
	updated, err := c.UpdateKubernetesCluster(created.ID, &KubernetesClusterConfig{Name: "prod", NumTargetNodes: 2, TargetNodesSize: "g4s.kube.small"})
	fakeClientNoErr(t, err)
	for _, k := range []*KubernetesCluster{created, &list.Items[0], got, found, updated} {
		mutateCluster(k)
	}

	pools, err := c.ListKubernetesClusterPools(created.ID)
	fakeClientNoErr(t, err)
	pool, err := c.GetKubernetesClusterPool(created.ID, poolID)
	fakeClientNoErr(t, err)
	foundPool, err := c.FindKubernetesClusterPool(created.ID, poolID)
	fakeClientNoErr(t, err)
	updatedPool, err := c.UpdateKubernetesClusterPool(created.ID, poolID, &KubernetesClusterPoolUpdateConfig{})
	fakeClientNoErr(t, err)
	for _, p := range []*KubernetesPool{&pools[0], pool, foundPool, updatedPool} {
		mutatePool(p)
	}

	stored := c.Clusters[0]
	if stored.Instances[0].Hostname == "changed" {
		t.Error("cluster instances are shared with the store")
	}
	if p := stored.Pools[0]; p.Count != 2 || p.Instances[0].Hostname == "changed" || p.Labels["role"] != "web" {
		t.Errorf("stored pool changed: %+v", p)
	}

	domain, err := c.CreateDNSDomain("example.com")
	fakeClientNoErr(t, err)
	verified, err := c.VerifyDNSDomain(domain)
	fakeClientNoErr(t, err)
	verified.Name = "changed"
	if c.Domains[0].Name != "example.com" {
		t.Error("VerifyDNSDomain's result is shared with the store")
	}

	image, err := c.GetDiskImage(c.DiskImage[0].ID)
	fakeClientNoErr(t, err)
	image.Name = "changed"
	if c.DiskImage[0].Name == "changed" {
		t.Error("GetDiskImage's result is shared with the store")
	}
}

func mutatePool(p *KubernetesPool) {
	p.Count = 99
	p.Instances[0].Hostname = "changed"
	if p.Labels != nil {
		p.Labels["role"] = "changed"
	}
}

func TestFakeClientConcurrentVolumes(t *testing.T) {
	c := newFakeClientT(t)
	const workers = 16
	var wg sync.WaitGroup
	ids := make([]string, workers)
	errs := make([]error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			res, err := c.NewVolume(&VolumeConfig{Name: fmt.Sprintf("vol-%d", i), SizeGigabytes: 10})
			if err != nil {
				errs[i] = err
				return
			}
			ids[i] = res.ID
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("worker %d NewVolume failed: %v", i, err)
		}
	}

	vols, err := c.ListVolumes()
	fakeClientNoErr(t, err)
	if len(vols) != workers {
		t.Fatalf("expected %d volumes, got %d", workers, len(vols))
	}

	seen := make(map[string]bool, workers)
	for _, id := range ids {
		if id == "" || seen[id] {
			t.Fatalf("expected unique non-empty volume IDs, duplicate or empty %q in %v", id, ids)
		}
		seen[id] = true
	}
}

func TestFakeClientConcurrentOperations(t *testing.T) {
	c := newFakeClientT(t)
	c.Charges = []Charge{{Code: "c1"}}

	const workers = 8
	var wg sync.WaitGroup

	// Volumes + snapshots (including DeleteVolumeAndAllSnapshot which deletes both).
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			v, err := c.NewVolume(&VolumeConfig{Name: fmt.Sprintf("v-%d", i), SizeGigabytes: 10})
			if err != nil {
				t.Errorf("NewVolume: %v", err)
				return
			}
			_, _ = c.ListVolumes()
			_, _ = c.GetVolume(v.ID)
			_, _ = c.FindVolume(v.ID)
			_, _ = c.ResizeVolume(v.ID, 20)
			_, _ = c.AttachVolume(v.ID, VolumeAttachConfig{InstanceID: "inst-1"})
			_, _ = c.DetachVolume(v.ID)
			snap, err := c.CreateVolumeSnapshot(v.ID, &VolumeSnapshotConfig{Name: fmt.Sprintf("s-%d", i)})
			if err == nil {
				_, _ = c.GetVolumeSnapshot(snap.SnapshotID)
				_, _ = c.GetVolumeSnapshotByVolumeID(v.ID, snap.SnapshotID)
				_, _ = c.ListVolumeSnapshots()
				_, _ = c.ListVolumeSnapshotsByVolumeID(v.ID)
			}
			if i%2 == 0 {
				_, _ = c.DeleteVolumeAndAllSnapshot(v.ID)
			} else {
				if snap != nil {
					_, _ = c.DeleteVolumeSnapshot(snap.SnapshotID)
				}
				_, _ = c.DeleteVolume(v.ID)
			}
		}(i)
	}

	// Instances, Firewalls, Networks, IPs, LoadBalancers, DNS, SSHKeys, Webhooks.
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			inst, err := c.CreateInstance(&InstanceConfig{Hostname: fmt.Sprintf("host-%d", i), Size: "g3.small"})
			if err == nil {
				_, _ = c.ListInstances(1, 10)
				_, _ = c.ListAllInstances()
				_, _ = c.GetInstance(inst.ID)
				_, _ = c.FindInstance(inst.ID)
				_, _ = c.SetInstanceTags(inst, "a b")
				_, _ = c.UpgradeInstance(inst.ID, "g3.medium")
				_, _ = c.SetInstanceFirewall(inst.ID, "fw-1")
				_, _ = c.MovePublicIPToInstance(inst.ID, inst.PublicIP)
				_, _ = c.UpdateInstance(inst)
				_, _ = c.DeleteInstance(inst.ID)
			}

			fw, err := c.NewFirewall(&FirewallConfig{Name: fmt.Sprintf("fw-%d", i)})
			if err == nil {
				_, _ = c.ListFirewalls()
				_, _ = c.FindFirewall(fw.ID)
				_, _ = c.RenameFirewall(fw.ID, &FirewallConfig{Name: fmt.Sprintf("fw-r-%d", i)})
				rule, rerr := c.NewFirewallRule(&FirewallRuleConfig{FirewallID: fw.ID, Protocol: "tcp"})
				if rerr == nil {
					_, _ = c.ListFirewallRules(fw.ID)
					_, _ = c.FindFirewallRule(fw.ID, rule.ID)
					_, _ = c.DeleteFirewallRule(fw.ID, rule.ID)
				}
				_, _ = c.DeleteFirewall(fw.ID)
			}

			netRes, err := c.CreateNetwork(NetworkConfig{Label: fmt.Sprintf("net-%d", i)})
			if err == nil {
				_, _ = c.ListNetworks()
				_, _ = c.FindNetwork(netRes.ID)
				_, _ = c.GetDefaultNetwork()
				_, _ = c.RenameNetwork(fmt.Sprintf("net-r-%d", i), netRes.ID)
				_, _ = c.DeleteNetwork(netRes.ID)
			}
			if simpleNet, serr := c.NewNetwork(fmt.Sprintf("snet-%d", i)); serr == nil {
				_, _ = c.DeleteNetwork(simpleNet.ID)
			}

			ip, err := c.NewIP(&CreateIPRequest{Name: fmt.Sprintf("ip-%d", i)})
			if err == nil {
				_, _ = c.ListIPs()
				_, _ = c.GetIP(ip.ID)
				_, _ = c.FindIP(ip.ID)
				_, _ = c.UpdateIP(ip.ID, &UpdateIPRequest{Name: fmt.Sprintf("ip-u-%d", i)})
				_, _ = c.AssignIP(ip.ID, "res-1", "instance", "FAKE1")
				_, _ = c.UnassignIP(ip.ID, "FAKE1")
				_, _ = c.DeleteIP(ip.ID)
			}

			lb, err := c.CreateLoadBalancer(&LoadBalancerConfig{Name: fmt.Sprintf("lb-%d", i)})
			if err == nil {
				_, _ = c.ListLoadBalancers()
				_, _ = c.GetLoadBalancer(lb.ID)
				_, _ = c.FindLoadBalancer(lb.ID)
				_, _ = c.UpdateLoadBalancer(lb.ID, &LoadBalancerUpdateConfig{Name: fmt.Sprintf("lb-u-%d", i)})
				_, _ = c.DeleteLoadBalancer(lb.ID)
			}

			dom, err := c.CreateDNSDomain(fmt.Sprintf("d-%d.example.com", i))
			if err == nil {
				_, _ = c.ListDNSDomains()
				_, _ = c.GetDNSDomain(dom.Name)
				_, _ = c.FindDNSDomain(dom.ID)
				_, _ = c.VerifyDNSDomain(dom)
				_, _ = c.UpdateDNSDomain(dom, fmt.Sprintf("u-%d.example.com", i))
				rec, rerr := c.CreateDNSRecord(dom.ID, &DNSRecordConfig{Name: "www", Value: "1.2.3.4", Type: DNSRecordTypeA})
				if rerr == nil {
					_, _ = c.ListDNSRecords(dom.ID)
					_, _ = c.GetDNSRecord(dom.ID, rec.ID)
					_, _ = c.UpdateDNSRecord(rec, &DNSRecordConfig{Name: "api", Value: "1.2.3.5", Type: DNSRecordTypeA})
					_, _ = c.DeleteDNSRecord(rec)
				}
				_, _ = c.DeleteDNSDomain(dom)
			}

			key, err := c.NewSSHKey(fmt.Sprintf("key-%d", i), "ssh-rsa AAAA")
			if err == nil {
				_, _ = c.ListSSHKeys()
				_, _ = c.FindSSHKey(key.ID)
				_, _ = c.UpdateSSHKey(fmt.Sprintf("key-u-%d", i), key.ID)
				_, _ = c.DeleteSSHKey(key.ID)
			}

			wh, err := c.CreateWebhook(&WebhookConfig{URL: fmt.Sprintf("https://example.com/%d", i), Events: []string{"*"}})
			if err == nil {
				_, _ = c.ListWebhooks()
				_, _ = c.FindWebhook(wh.ID)
				_, _ = c.UpdateWebhook(wh.ID, &WebhookConfig{URL: fmt.Sprintf("https://example.com/u/%d", i)})
				_, _ = c.DeleteWebhook(wh.ID)
			}
		}(i)
	}

	// Kubernetes clusters & pools.
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cl, err := c.NewKubernetesClusters(&KubernetesClusterConfig{
				Name:            fmt.Sprintf("cl-%d", i),
				NumTargetNodes:  2,
				TargetNodesSize: "g4s.kube.small",
			})
			if err != nil {
				t.Errorf("NewKubernetesClusters: %v", err)
				return
			}
			_, _ = c.ListKubernetesClusters()
			_, _ = c.GetKubernetesCluster(cl.ID)
			_, _ = c.FindKubernetesCluster(cl.ID)
			_, _ = c.UpdateKubernetesCluster(cl.ID, &KubernetesClusterConfig{Name: fmt.Sprintf("cl-u-%d", i), NumTargetNodes: 2, TargetNodesSize: "g4s.kube.small"})
			_, _ = c.ListKubernetesClusterInstances(cl.ID)
			_, _ = c.FindKubernetesClusterInstance(cl.ID, "pool_0")
			if len(cl.Pools) > 0 {
				pid := cl.Pools[0].ID
				_, _ = c.ListKubernetesClusterPools(cl.ID)
				_, _ = c.GetKubernetesClusterPool(cl.ID, pid)
				_, _ = c.FindKubernetesClusterPool(cl.ID, pid)
				count := 3
				_, _ = c.UpdateKubernetesClusterPool(cl.ID, pid, &KubernetesClusterPoolUpdateConfig{Count: &count, Labels: map[string]string{"env": "test"}})
				if len(cl.Pools[0].Instances) > 0 {
					_, _ = c.DeleteKubernetesClusterPoolInstance(cl.ID, pid, cl.Pools[0].Instances[0].ID)
				}
			}
			_, _ = c.DeleteKubernetesCluster(cl.ID)
		}(i)
	}

	// Organisation, Accounts, Roles, Teams, TeamMembers, Quota, Charges, DiskImages, InstanceSizes, Ping.
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			org, err := c.CreateOrganisation(fmt.Sprintf("org-%d", i))
			if err == nil {
				_ = org.Name
			}
			if got, err := c.GetOrganisation(); err == nil {
				_ = got.Name
			}
			if renamed, err := c.RenameOrganisation(fmt.Sprintf("org-r-%d", i)); err == nil {
				_ = renamed.Name
			}
			_, _ = c.AddAccountToOrganisation(fmt.Sprintf("acc-%d", i))
			_, _ = c.ListAccountsInOrganisation()

			role, err := c.CreateRole(fmt.Sprintf("role-%d", i), "*")
			if err == nil {
				_, _ = c.ListRoles()
				_, _ = c.DeleteRole(role.ID)
			}

			team, err := c.CreateTeam(fmt.Sprintf("team-%d", i))
			if err == nil {
				_, _ = c.ListTeams()
				_, _ = c.RenameTeam(team.ID, fmt.Sprintf("team-r-%d", i))
				members, merr := c.AddTeamMember(team.ID, fmt.Sprintf("user-%d", i), "*", "admin")
				if merr == nil && len(members) > 0 {
					_, _ = c.ListTeamMembers(team.ID)
					_, _ = c.UpdateTeamMember(team.ID, members[0].ID, "read", "viewer")
					_, _ = c.RemoveTeamMember(team.ID, members[0].ID)
				}
				_, _ = c.DeleteTeam(team.ID)
			}

			_, _ = c.GetQuota()
			_, _ = c.ListCharges(time.Now().Add(-time.Hour), time.Now())
			_, _ = c.ListInstanceSizes()
			_, _ = c.FindInstanceSizes("g3.small")
			images, _ := c.ListDiskImages()
			if len(images) > 0 {
				_, _ = c.GetDiskImage(images[0].ID)
			}
			_, _ = c.FindDiskImage("ubuntu")
			_ = c.Ping()
		}(i)
	}

	wg.Wait()
}
