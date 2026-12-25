package civogo

import (
	"errors"
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// FakeClient is a temporary storage structure for use when you don't want to communicate with a real Civo API server.
//
// Its methods are safe for concurrent use by multiple goroutines. Direct access
// to the exported fields (for example seeding slices in tests) is not
// synchronized and must happen before concurrent method calls begin.
type FakeClient struct {
	mu                      sync.RWMutex
	LastID                  int64
	Charges                 []Charge
	Domains                 []DNSDomain
	DomainRecords           []DNSRecord
	Firewalls               []Firewall
	FirewallRules           []FirewallRule
	InstanceSizes           []InstanceSize
	Instances               []Instance
	Clusters                []KubernetesCluster
	IP                      []IP
	Networks                []Network
	Volumes                 []Volume
	VolumeSnapshots         []VolumeSnapshot
	SSHKeys                 []SSHKey
	Webhooks                []Webhook
	DiskImage               []DiskImage
	Quota                   Quota
	Organisation            Organisation
	OrganisationAccounts    []Account
	OrganisationRoles       []Role
	OrganisationTeams       []Team
	OrganisationTeamMembers map[string][]TeamMember
	LoadBalancers           []LoadBalancer
	Pools                   []KubernetesPool
	PingErr                 error
	// Snapshots            []Snapshot
	// Templates            []Template
}

// Clienter is the interface the real civogo.Client and civogo.FakeClient implement
type Clienter interface {
	// Charges
	ListCharges(from, to time.Time) ([]Charge, error)

	// DNS
	ListDNSDomains() ([]DNSDomain, error)
	FindDNSDomain(search string) (*DNSDomain, error)
	CreateDNSDomain(name string) (*DNSDomain, error)
	GetDNSDomain(name string) (*DNSDomain, error)
	UpdateDNSDomain(d *DNSDomain, name string) (*DNSDomain, error)
	VerifyDNSDomain(d *DNSDomain) (*DNSDomain, error)
	DeleteDNSDomain(d *DNSDomain) (*SimpleResponse, error)
	CreateDNSRecord(domainID string, r *DNSRecordConfig) (*DNSRecord, error)
	ListDNSRecords(dnsDomainID string) ([]DNSRecord, error)
	GetDNSRecord(domainID, domainRecordID string) (*DNSRecord, error)
	UpdateDNSRecord(r *DNSRecord, rc *DNSRecordConfig) (*DNSRecord, error)
	DeleteDNSRecord(r *DNSRecord) (*SimpleResponse, error)

	// Firewalls
	ListFirewalls() ([]Firewall, error)
	FindFirewall(search string) (*Firewall, error)
	NewFirewall(*FirewallConfig) (*FirewallResult, error)
	RenameFirewall(id string, f *FirewallConfig) (*SimpleResponse, error)
	DeleteFirewall(id string) (*SimpleResponse, error)
	NewFirewallRule(r *FirewallRuleConfig) (*FirewallRule, error)
	ListFirewallRules(id string) ([]FirewallRule, error)
	FindFirewallRule(firewallID string, search string) (*FirewallRule, error)
	DeleteFirewallRule(id string, ruleID string) (*SimpleResponse, error)

	// Instances
	ListInstances(page int, perPage int) (*PaginatedInstanceList, error)
	ListAllInstances() ([]Instance, error)
	FindInstance(search string) (*Instance, error)
	GetInstance(id string) (*Instance, error)
	NewInstanceConfig() (*InstanceConfig, error)
	CreateInstance(config *InstanceConfig) (*Instance, error)
	SetInstanceTags(i *Instance, tags string) (*SimpleResponse, error)
	UpdateInstance(i *Instance) (*SimpleResponse, error)
	DeleteInstance(id string) (*SimpleResponse, error)
	RebootInstance(id string) (*SimpleResponse, error)
	HardRebootInstance(id string) (*SimpleResponse, error)
	SoftRebootInstance(id string) (*SimpleResponse, error)
	StopInstance(id string) (*SimpleResponse, error)
	StartInstance(id string) (*SimpleResponse, error)
	UpgradeInstance(id, newSize string) (*SimpleResponse, error)
	MovePublicIPToInstance(id, ipAddress string) (*SimpleResponse, error)
	SetInstanceFirewall(id, firewallID string) (*SimpleResponse, error)

	// Instance sizes
	ListInstanceSizes() ([]InstanceSize, error)
	FindInstanceSizes(search string) (*InstanceSize, error)

	// Clusters
	ListKubernetesClusters() (*PaginatedKubernetesClusters, error)
	FindKubernetesCluster(search string) (*KubernetesCluster, error)
	NewKubernetesClusters(kc *KubernetesClusterConfig) (*KubernetesCluster, error)
	GetKubernetesCluster(id string) (*KubernetesCluster, error)
	UpdateKubernetesCluster(id string, i *KubernetesClusterConfig) (*KubernetesCluster, error)
	ListKubernetesMarketplaceApplications() ([]KubernetesMarketplaceApplication, error)
	DeleteKubernetesCluster(id string) (*SimpleResponse, error)
	RecycleKubernetesCluster(id string, hostname string) (*SimpleResponse, error)
	ListAvailableKubernetesVersions() ([]KubernetesVersion, error)
	ListKubernetesClusterInstances(id string) ([]Instance, error)
	FindKubernetesClusterInstance(clusterID, search string) (*Instance, error)

	//Pools
	ListKubernetesClusterPools(cid string) ([]KubernetesPool, error)
	GetKubernetesClusterPool(cid, pid string) (*KubernetesPool, error)
	FindKubernetesClusterPool(cid, search string) (*KubernetesPool, error)
	DeleteKubernetesClusterPoolInstance(cid, pid, id string) (*SimpleResponse, error)
	UpdateKubernetesClusterPool(cid, pid string, config *KubernetesClusterPoolUpdateConfig) (*KubernetesPool, error)

	// Networks
	GetDefaultNetwork() (*Network, error)
	NewNetwork(label string) (*NetworkResult, error)
	CreateNetwork(configs NetworkConfig) (*NetworkResult, error)
	ListNetworks() ([]Network, error)
	FindNetwork(search string) (*Network, error)
	RenameNetwork(label, id string) (*NetworkResult, error)
	DeleteNetwork(id string) (*SimpleResponse, error)

	// Quota
	GetQuota() (*Quota, error)

	// Regions
	ListRegions() ([]Region, error)
	CreateRegion(r *CreateRegionRequest) (*Region, error)
	ConnectRegion(r *ConnectRegionRequest) error
	DisconnectRegion(r *DisconnectRegionRequest) error

	// Snapshots
	// CreateSnapshot(name string, r *SnapshotConfig) (*Snapshot, error)
	// ListSnapshots() ([]Snapshot, error)
	// FindSnapshot(search string) (*Snapshot, error)
	// DeleteSnapshot(name string) (*SimpleResponse, error)

	// SSHKeys
	ListSSHKeys() ([]SSHKey, error)
	NewSSHKey(name string, publicKey string) (*SimpleResponse, error)
	UpdateSSHKey(name string, sshKeyID string) (*SSHKey, error)
	FindSSHKey(search string) (*SSHKey, error)
	DeleteSSHKey(id string) (*SimpleResponse, error)

	// Templates
	// ListTemplates() ([]Template, error)
	// NewTemplate(conf *Template) (*SimpleResponse, error)
	// UpdateTemplate(id string, conf *Template) (*Template, error)
	// GetTemplateByCode(code string) (*Template, error)
	// FindTemplate(search string) (*Template, error)
	// DeleteTemplate(id string) (*SimpleResponse, error)

	// DiskImages
	ListDiskImages(includeCustom ...bool) ([]DiskImage, error)
	GetDiskImage(id string) (*DiskImage, error)
	FindDiskImage(search string) (*DiskImage, error)

	// Volumes
	ListVolumes() ([]Volume, error)
	GetVolume(id string) (*Volume, error)
	FindVolume(search string) (*Volume, error)
	NewVolume(v *VolumeConfig) (*VolumeResult, error)
	ResizeVolume(id string, size int) (*SimpleResponse, error)
	AttachVolume(id string, cfg VolumeAttachConfig) (*SimpleResponse, error)
	DetachVolume(id string) (*SimpleResponse, error)
	DeleteVolume(id string) (*SimpleResponse, error)

	// VolumeSnapshot
	GetVolumeSnapshotByVolumeID(volumeID, snapshotID string) (*VolumeSnapshot, error)
	ListVolumeSnapshotsByVolumeID(volumeID string) ([]VolumeSnapshot, error)
	CreateVolumeSnapshot(volumeID string, config *VolumeSnapshotConfig) (*VolumeSnapshot, error)
	DeleteVolumeAndAllSnapshot(volumeID string) (*SimpleResponse, error)
	ListVolumeSnapshots() ([]VolumeSnapshot, error)
	GetVolumeSnapshot(id string) (*VolumeSnapshot, error)
	DeleteVolumeSnapshot(id string) (*SimpleResponse, error)

	// Webhooks
	CreateWebhook(r *WebhookConfig) (*Webhook, error)
	ListWebhooks() ([]Webhook, error)
	FindWebhook(search string) (*Webhook, error)
	UpdateWebhook(id string, r *WebhookConfig) (*Webhook, error)
	DeleteWebhook(id string) (*SimpleResponse, error)

	// Reserved IPs
	ListIPs() (*PaginatedIPs, error)
	FindIP(search string) (*IP, error)
	GetIP(id string) (*IP, error)
	NewIP(v *CreateIPRequest) (*IP, error)
	UpdateIP(id string, v *UpdateIPRequest) (*IP, error)
	DeleteIP(id string) (*SimpleResponse, error)
	AssignIP(id, resourceID, resourceType, region string) (*SimpleResponse, error)
	UnassignIP(id, region string) (*SimpleResponse, error)

	// LoadBalancer
	ListLoadBalancers() ([]LoadBalancer, error)
	GetLoadBalancer(id string) (*LoadBalancer, error)
	FindLoadBalancer(search string) (*LoadBalancer, error)
	CreateLoadBalancer(r *LoadBalancerConfig) (*LoadBalancer, error)
	UpdateLoadBalancer(id string, r *LoadBalancerUpdateConfig) (*LoadBalancer, error)
	DeleteLoadBalancer(id string) (*SimpleResponse, error)

	// Ping
	Ping() error

	ListMemberships() (*MembershipResponse, error)
}

// NewFakeClient initializes a Client that doesn't attach to a
func NewFakeClient() (*FakeClient, error) {
	return &FakeClient{
		Quota: Quota{
			CPUCoreLimit:           10,
			InstanceCountLimit:     10,
			RAMMegabytesLimit:      100,
			DiskGigabytesLimit:     100,
			DiskVolumeCountLimit:   10,
			DiskSnapshotCountLimit: 10,
			PublicIPAddressLimit:   10,
			NetworkCountLimit:      10,
			SecurityGroupLimit:     10,
			SecurityGroupRuleLimit: 10,
		},
		InstanceSizes: []InstanceSize{
			{
				Name:          "g3.xsmall",
				CPUCores:      1,
				RAMMegabytes:  1024,
				DiskGigabytes: 10,
			},
			{
				Name:          "g3.small",
				CPUCores:      2,
				RAMMegabytes:  2048,
				DiskGigabytes: 20,
			},
			{
				Name:          "g3.medium",
				CPUCores:      4,
				RAMMegabytes:  4096,
				DiskGigabytes: 40,
			},
		},
		DiskImage: []DiskImage{
			{
				ID:           "b82168fe-66f6-4b38-a3b8-5283542d5475",
				Name:         "centos-7",
				Version:      "7",
				State:        "available",
				Distribution: "centos",
				Description:  "",
				Label:        "",
			},
			{
				ID:           "b82168fe-66f6-4b38-a3b8-52835425895",
				Name:         "debian-9",
				Version:      "9",
				State:        "available",
				Distribution: "debian",
				Description:  "",
				Label:        "",
			},
			{
				ID:           "b82168fe-66f6-4b38-a3b8-52835428965",
				Name:         "debian-10",
				Version:      "10",
				State:        "available",
				Distribution: "debian",
				Description:  "",
				Label:        "",
			},
			{
				ID:           "b82168fe-66f6-4b38-a3b8-528354282548",
				Name:         "ubuntu-20-4",
				Version:      "20.4",
				State:        "available",
				Distribution: "ubuntu",
				Description:  "",
				Label:        "",
			},
		},
	}, nil
}

// ListMemberships implemented in a fake way for automated tests
func (c *FakeClient) ListMemberships() (*MembershipResponse, error) {
	return &MembershipResponse{}, nil
}

// Ping implemented in a fake way for automated tests
func (c *FakeClient) Ping() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.PingErr != nil {
		return c.PingErr
	}
	return nil
}

func (c *FakeClient) generateID() string {
	c.LastID++
	return strconv.FormatInt(c.LastID, 10)
}

func (c *FakeClient) generatePublicIP() string {
	return fmt.Sprintf("%v.%v.%v.%v", rand.Intn(256), rand.Intn(256), rand.Intn(256), rand.Intn(256))
}

// notFound reports that no stored item has the given id, as kind.
func notFound(kind constError, id string) error {
	return kind.wrap(fmt.Errorf("unable to find %s", id))
}

type matchKind int

const (
	noMatch matchKind = iota
	partialMatch
	exactMatch
)

// matchFields reports how search matches the best of fields.
func matchFields(search string, fields ...string) matchKind {
	best := noMatch
	for _, f := range fields {
		if f == search {
			return exactMatch
		}
		if strings.Contains(f, search) {
			best = partialMatch
		}
	}
	return best
}

// matchFold is matchFields ignoring case, as the real Client compares Kubernetes names.
func matchFold(search, field string) matchKind {
	return matchFields(strings.ToLower(search), strings.ToLower(field))
}

// findOne selects items the way the real Client's Find* methods do: an exact
// match wins, then a single partial match; otherwise MultipleMatchesError or
// ZeroMatchesError. It returns a copy so callers can't mutate the fake's state.
func findOne[T any](items []T, search string, match func(T) matchKind) (*T, error) {
	var found T
	partials := 0
	for _, item := range items {
		switch match(item) {
		case exactMatch:
			return &item, nil
		case partialMatch:
			found = item
			partials++
		}
	}

	switch partials {
	case 1:
		return &found, nil
	case 0:
		return nil, ZeroMatchesError.wrap(fmt.Errorf("unable to find %s, zero matches", search))
	default:
		return nil, MultipleMatchesError.wrap(fmt.Errorf("unable to find %s because there were multiple matches", search))
	}
}

// ListCharges implemented in a fake way for automated tests
func (c *FakeClient) ListCharges(from, to time.Time) ([]Charge, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return append([]Charge{}, c.Charges...), nil
}

// ListDNSDomains implemented in a fake way for automated tests
func (c *FakeClient) ListDNSDomains() ([]DNSDomain, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Clone(c.Domains), nil
}

// FindDNSDomain implemented in a fake way for automated tests
func (c *FakeClient) FindDNSDomain(search string) (*DNSDomain, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return findOne(c.Domains, search, func(d DNSDomain) matchKind { return matchFields(search, d.Name, d.ID) })
}

// CreateDNSDomain implemented in a fake way for automated tests
func (c *FakeClient) CreateDNSDomain(name string) (*DNSDomain, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	domain := DNSDomain{
		ID:   c.generateID(),
		Name: name,
	}
	c.Domains = append(c.Domains, domain)
	return &domain, nil
}

// GetDNSDomain implemented in a fake way for automated tests
func (c *FakeClient) GetDNSDomain(name string) (*DNSDomain, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, domain := range c.Domains {
		if domain.Name == name {
			return &domain, nil
		}
	}

	return nil, ErrDNSDomainNotFound
}

// UpdateDNSDomain implemented in a fake way for automated tests
func (c *FakeClient) UpdateDNSDomain(d *DNSDomain, name string) (*DNSDomain, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, domain := range c.Domains {
		if domain.ID == d.ID {
			c.Domains[i].Name = name
			updated := c.Domains[i]
			return &updated, nil
		}
	}

	return nil, ErrDNSDomainNotFound
}

// VerifyDNSDomain implemented in a fake way for automated tests
func (c *FakeClient) VerifyDNSDomain(d *DNSDomain) (*DNSDomain, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, domain := range c.Domains {
		if domain.ID == d.ID {
			now := time.Now().UTC()
			c.Domains[i].Verified = true
			c.Domains[i].VerifiedAt = &now
			c.Domains[i].VerificationRecordName = ""
			c.Domains[i].VerificationRecordValue = ""
			verified := c.Domains[i]
			return &verified, nil
		}
	}

	return nil, ErrDNSDomainNotFound
}

// DeleteDNSDomain implemented in a fake way for automated tests
func (c *FakeClient) DeleteDNSDomain(d *DNSDomain) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, domain := range c.Domains {
		if domain.ID == d.ID {
			c.Domains[len(c.Domains)-1], c.Domains[i] = c.Domains[i], c.Domains[len(c.Domains)-1]
			c.Domains = c.Domains[:len(c.Domains)-1]
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, ErrDNSDomainNotFound
}

// CreateDNSRecord implemented in a fake way for automated tests
func (c *FakeClient) CreateDNSRecord(domainID string, r *DNSRecordConfig) (*DNSRecord, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	record := DNSRecord{
		ID:          c.generateID(),
		DNSDomainID: domainID,
		Name:        r.Name,
		Value:       r.Value,
		Type:        r.Type,
	}

	c.DomainRecords = append(c.DomainRecords, record)
	return &record, nil
}

// ListDNSRecords implemented in a fake way for automated tests
func (c *FakeClient) ListDNSRecords(dnsDomainID string) ([]DNSRecord, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	records := make([]DNSRecord, 0)
	for _, record := range c.DomainRecords {
		if record.DNSDomainID == dnsDomainID {
			records = append(records, record)
		}
	}
	return records, nil
}

// GetDNSRecord implemented in a fake way for automated tests
func (c *FakeClient) GetDNSRecord(domainID, domainRecordID string) (*DNSRecord, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, record := range c.DomainRecords {
		if record.ID == domainRecordID && record.DNSDomainID == domainID {
			return &record, nil
		}
	}

	return nil, ErrDNSRecordNotFound
}

// UpdateDNSRecord implemented in a fake way for automated tests
func (c *FakeClient) UpdateDNSRecord(r *DNSRecord, rc *DNSRecordConfig) (*DNSRecord, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, record := range c.DomainRecords {
		if record.ID == r.ID && record.DNSDomainID == r.DNSDomainID {
			record.Name = rc.Name
			record.Value = rc.Value
			record.Type = rc.Type
			c.DomainRecords[i] = record
			return &record, nil
		}
	}

	return nil, ErrDNSRecordNotFound
}

// DeleteDNSRecord implemented in a fake way for automated tests
func (c *FakeClient) DeleteDNSRecord(r *DNSRecord) (*SimpleResponse, error) {
	if r.ID == "" {
		return nil, IDisEmptyError.wrap(errors.New("ID is empty"))
	}
	if r.DNSDomainID == "" {
		return nil, IDisEmptyError.wrap(errors.New("DNSDomainID is empty"))
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	for i, record := range c.DomainRecords {
		if record.ID == r.ID && record.DNSDomainID == r.DNSDomainID {
			c.DomainRecords[len(c.DomainRecords)-1], c.DomainRecords[i] = c.DomainRecords[i], c.DomainRecords[len(c.DomainRecords)-1]
			c.DomainRecords = c.DomainRecords[:len(c.DomainRecords)-1]
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, ErrDNSRecordNotFound
}

// ListFirewalls implemented in a fake way for automated tests
func (c *FakeClient) ListFirewalls() ([]Firewall, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Clone(c.Firewalls), nil
}

// FindFirewall implemented in a fake way for automated tests
func (c *FakeClient) FindFirewall(search string) (*Firewall, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return findOne(c.Firewalls, search, func(f Firewall) matchKind { return matchFields(search, f.Name, f.ID) })
}

// NewFirewall implemented in a fake way for automated tests
func (c *FakeClient) NewFirewall(config *FirewallConfig) (*FirewallResult, error) {
	if config == nil {
		config = &FirewallConfig{}
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	firewall := Firewall{
		ID:        c.generateID(),
		Name:      config.Name,
		NetworkID: config.NetworkID,
	}
	c.Firewalls = append(c.Firewalls, firewall)

	return &FirewallResult{
		ID:     firewall.ID,
		Name:   firewall.Name,
		Result: "success",
	}, nil
}

// RenameFirewall implemented in a fake way for automated tests
func (c *FakeClient) RenameFirewall(id string, f *FirewallConfig) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, firewall := range c.Firewalls {
		if firewall.ID == id {
			c.Firewalls[i].Name = f.Name
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseFirewallNotFoundError, id)
}

// DeleteFirewall implemented in a fake way for automated tests
func (c *FakeClient) DeleteFirewall(id string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, firewall := range c.Firewalls {
		if firewall.ID == id {
			c.Firewalls[len(c.Firewalls)-1], c.Firewalls[i] = c.Firewalls[i], c.Firewalls[len(c.Firewalls)-1]
			c.Firewalls = c.Firewalls[:len(c.Firewalls)-1]
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseFirewallNotFoundError, id)
}

// NewFirewallRule implemented in a fake way for automated tests
func (c *FakeClient) NewFirewallRule(r *FirewallRuleConfig) (*FirewallRule, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	rule := FirewallRule{
		ID:         c.generateID(),
		FirewallID: r.FirewallID,
		Protocol:   r.Protocol,
		StartPort:  r.StartPort,
		EndPort:    r.EndPort,
		Cidr:       r.Cidr,
		Direction:  r.Direction,
		Action:     r.Action,
		Label:      r.Label,
		Ports:      r.Ports,
	}
	c.FirewallRules = append(c.FirewallRules, rule)
	return &rule, nil
}

// ListFirewallRules implemented in a fake way for automated tests
func (c *FakeClient) ListFirewallRules(id string) ([]FirewallRule, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.firewallRules(id), nil
}

func (c *FakeClient) firewallRules(firewallID string) []FirewallRule {
	rules := make([]FirewallRule, 0)
	for _, rule := range c.FirewallRules {
		if rule.FirewallID == firewallID {
			rules = append(rules, rule)
		}
	}
	return rules
}

// FindFirewallRule implemented in a fake way for automated tests
func (c *FakeClient) FindFirewallRule(firewallID string, search string) (*FirewallRule, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return findOne(c.firewallRules(firewallID), search, func(r FirewallRule) matchKind { return matchFields(search, r.ID) })
}

// DeleteFirewallRule implemented in a fake way for automated tests
func (c *FakeClient) DeleteFirewallRule(id string, ruleID string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, rule := range c.FirewallRules {
		if rule.ID == ruleID && rule.FirewallID == id {
			c.FirewallRules[len(c.FirewallRules)-1], c.FirewallRules[i] = c.FirewallRules[i], c.FirewallRules[len(c.FirewallRules)-1]
			c.FirewallRules = c.FirewallRules[:len(c.FirewallRules)-1]
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(ZeroMatchesError, ruleID)
}

// ListInstances implemented in a fake way for automated tests
func (c *FakeClient) ListInstances(page int, perPage int) (*PaginatedInstanceList, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return &PaginatedInstanceList{
		Items:   slices.Clone(c.Instances),
		Page:    page,
		PerPage: perPage,
		Pages:   page,
	}, nil
}

// ListAllInstances implemented in a fake way for automated tests
func (c *FakeClient) ListAllInstances() ([]Instance, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Clone(c.Instances), nil
}

// FindInstance implemented in a fake way for automated tests
func (c *FakeClient) FindInstance(search string) (*Instance, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return findOne(c.Instances, search, func(i Instance) matchKind { return matchFields(search, i.Hostname, i.ID) })
}

// GetInstance implemented in a fake way for automated tests
func (c *FakeClient) GetInstance(id string) (*Instance, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, instance := range c.Instances {
		if instance.ID == id {
			return &instance, nil
		}
	}

	return nil, notFound(DatabaseInstanceNotFoundError, id)
}

// NewInstanceConfig implemented in a fake way for automated tests
func (c *FakeClient) NewInstanceConfig() (*InstanceConfig, error) {
	return &InstanceConfig{}, nil
}

// CreateInstance implemented in a fake way for automated tests
func (c *FakeClient) CreateInstance(config *InstanceConfig) (*Instance, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	instance := Instance{
		ID:          c.generateID(),
		Hostname:    config.Hostname,
		Size:        config.Size,
		Region:      config.Region,
		TemplateID:  config.TemplateID,
		InitialUser: config.InitialUser,
		SSHKeyID:    config.SSHKeyID,
		Tags:        slices.Clone(config.Tags),
		PublicIP:    c.generatePublicIP(),
	}
	c.Instances = append(c.Instances, instance)
	return &instance, nil
}

// SetInstanceTags implemented in a fake way for automated tests
func (c *FakeClient) SetInstanceTags(i *Instance, tags string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for idx, instance := range c.Instances {
		if instance.ID == i.ID {
			c.Instances[idx].Tags = strings.Split(tags, " ")
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseInstanceNotFoundError, i.ID)
}

// UpdateInstance implemented in a fake way for automated tests
func (c *FakeClient) UpdateInstance(i *Instance) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for idx, instance := range c.Instances {
		if instance.ID == i.ID {
			updated := *i
			updated.Tags = slices.Clone(i.Tags)
			c.Instances[idx] = updated
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseInstanceNotFoundError, i.ID)
}

// DeleteInstance implemented in a fake way for automated tests
func (c *FakeClient) DeleteInstance(id string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, instance := range c.Instances {
		if instance.ID == id {
			c.Instances[len(c.Instances)-1], c.Instances[i] = c.Instances[i], c.Instances[len(c.Instances)-1]
			c.Instances = c.Instances[:len(c.Instances)-1]
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseInstanceNotFoundError, id)
}

// RebootInstance implemented in a fake way for automated tests
func (c *FakeClient) RebootInstance(id string) (*SimpleResponse, error) {
	return &SimpleResponse{Result: "success"}, nil
}

// HardRebootInstance implemented in a fake way for automated tests
func (c *FakeClient) HardRebootInstance(id string) (*SimpleResponse, error) {
	return &SimpleResponse{Result: "success"}, nil
}

// SoftRebootInstance implemented in a fake way for automated tests
func (c *FakeClient) SoftRebootInstance(id string) (*SimpleResponse, error) {
	return &SimpleResponse{Result: "success"}, nil
}

// StopInstance implemented in a fake way for automated tests
func (c *FakeClient) StopInstance(id string) (*SimpleResponse, error) {
	return &SimpleResponse{Result: "success"}, nil
}

// StartInstance implemented in a fake way for automated tests
func (c *FakeClient) StartInstance(id string) (*SimpleResponse, error) {
	return &SimpleResponse{Result: "success"}, nil
}

// GetInstanceConsoleURL implemented in a fake way for automated tests
func (c *FakeClient) GetInstanceConsoleURL(id string) (string, error) {
	return fmt.Sprintf("https://console.example.com/%s", id), nil
}

// UpgradeInstance implemented in a fake way for automated tests
func (c *FakeClient) UpgradeInstance(id, newSize string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for idx, instance := range c.Instances {
		if instance.ID == id {
			c.Instances[idx].Size = newSize
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseInstanceNotFoundError, id)
}

// MovePublicIPToInstance implemented in a fake way for automated tests
func (c *FakeClient) MovePublicIPToInstance(id, ipAddress string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	oldIndex := -1
	for idx, instance := range c.Instances {
		if instance.PublicIP == ipAddress {
			oldIndex = idx
		}
	}

	newIndex := -1
	for idx, instance := range c.Instances {
		if instance.ID == id {
			newIndex = idx
		}
	}

	if newIndex == -1 {
		return nil, notFound(DatabaseInstanceNotFoundError, id)
	}
	if oldIndex == -1 {
		return nil, notFound(ZeroMatchesError, ipAddress)
	}

	c.Instances[newIndex].PublicIP = c.Instances[oldIndex].PublicIP
	c.Instances[oldIndex].PublicIP = ""

	return &SimpleResponse{Result: "success"}, nil
}

// SetInstanceFirewall implemented in a fake way for automated tests
func (c *FakeClient) SetInstanceFirewall(id, firewallID string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for idx, instance := range c.Instances {
		if instance.ID == id {
			c.Instances[idx].FirewallID = firewallID
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseInstanceNotFoundError, id)
}

// ListInstanceSizes implemented in a fake way for automated tests
func (c *FakeClient) ListInstanceSizes() ([]InstanceSize, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Clone(c.InstanceSizes), nil
}

// FindInstanceSizes implemented in a fake way for automated tests
func (c *FakeClient) FindInstanceSizes(search string) (*InstanceSize, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return findOne(c.InstanceSizes, search, func(s InstanceSize) matchKind { return matchFields(search, s.Name) })
}

// ListKubernetesClusters implemented in a fake way for automated tests
func (c *FakeClient) ListKubernetesClusters() (*PaginatedKubernetesClusters, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return &PaginatedKubernetesClusters{
		Items:   cloneSlice(c.Clusters, cloneCluster),
		Page:    1,
		PerPage: 10,
		Pages:   1,
	}, nil
}

// FindKubernetesCluster implemented in a fake way for automated tests
func (c *FakeClient) FindKubernetesCluster(search string) (*KubernetesCluster, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	found, err := findOne(c.Clusters, search, func(k KubernetesCluster) matchKind {
		return max(matchFold(search, k.Name), matchFields(search, k.ID))
	})
	if err != nil {
		return nil, err
	}
	cluster := cloneCluster(*found)
	return &cluster, nil
}

// ListKubernetesClusterInstances implemented in a fake way for automated tests
func (c *FakeClient) ListKubernetesClusterInstances(id string) ([]Instance, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	cluster, err := c.cluster(id)
	if err != nil {
		return nil, err
	}

	instances := make([]Instance, 0)
	for _, kins := range cluster.Instances {
		for _, instance := range c.Instances {
			if instance.ID == kins.ID {
				instances = append(instances, instance)
			}
		}
	}
	return instances, nil
}

// FindKubernetesClusterInstance implemented in a fake way for automated tests
func (c *FakeClient) FindKubernetesClusterInstance(clusterID, search string) (*Instance, error) {
	instances, err := c.ListKubernetesClusterInstances(clusterID)
	if err != nil {
		return nil, err
	}

	return findOne(instances, search, func(i Instance) matchKind {
		return max(matchFold(search, i.Hostname), matchFields(search, i.ID))
	})
}

// NewKubernetesClusters implemented in a fake way for automated tests
func (c *FakeClient) NewKubernetesClusters(kc *KubernetesClusterConfig) (*KubernetesCluster, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	cluster := KubernetesCluster{
		ID:             c.generateID(),
		Name:           kc.Name,
		MasterIP:       c.generatePublicIP(),
		NumTargetNode:  kc.NumTargetNodes,
		TargetNodeSize: kc.TargetNodesSize,
		Ready:          true,
		Status:         "ACTIVE",
		Instances:      make([]KubernetesInstance, 0),
		Pools:          make([]KubernetesPool, 0),
	}
	pool := KubernetesPool{
		ID:        c.generateID(),
		Count:     kc.NumTargetNodes,
		Size:      kc.TargetNodesSize,
		Instances: make([]KubernetesInstance, 0),
	}
	for i := 0; i < kc.NumTargetNodes; i++ {
		pool.Instances = append(pool.Instances, KubernetesInstance{
			ID:       c.generateID(),
			Hostname: fmt.Sprintf("%s_pool_%d", kc.Name, i),
		})
	}

	cluster.Instances = slices.Clone(pool.Instances)
	cluster.Pools = append(cluster.Pools, pool)
	c.Clusters = append(c.Clusters, cluster)
	created := cloneCluster(cluster)
	return &created, nil
}

// GetKubernetesCluster implemented in a fake way for automated tests
func (c *FakeClient) GetKubernetesCluster(id string) (*KubernetesCluster, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	cluster, err := c.cluster(id)
	if err != nil {
		return nil, err
	}
	found := cloneCluster(*cluster)
	return &found, nil
}

// UpdateKubernetesCluster implemented in a fake way for automated tests
func (c *FakeClient) UpdateKubernetesCluster(id string, kc *KubernetesClusterConfig) (*KubernetesCluster, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	cluster, err := c.cluster(id)
	if err != nil {
		return nil, err
	}
	cluster.Name = kc.Name
	cluster.NumTargetNode = kc.NumTargetNodes
	cluster.TargetNodeSize = kc.TargetNodesSize
	updated := cloneCluster(*cluster)
	return &updated, nil
}

// ListKubernetesMarketplaceApplications implemented in a fake way for automated tests
func (c *FakeClient) ListKubernetesMarketplaceApplications() ([]KubernetesMarketplaceApplication, error) {
	return []KubernetesMarketplaceApplication{}, nil
}

// DeleteKubernetesCluster implemented in a fake way for automated tests
func (c *FakeClient) DeleteKubernetesCluster(id string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, cluster := range c.Clusters {
		if cluster.ID == id {
			c.Clusters[len(c.Clusters)-1], c.Clusters[i] = c.Clusters[i], c.Clusters[len(c.Clusters)-1]
			c.Clusters = c.Clusters[:len(c.Clusters)-1]
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseKubernetesClusterNotFoundError, id)
}

// RecycleKubernetesCluster implemented in a fake way for automated tests
func (c *FakeClient) RecycleKubernetesCluster(id string, hostname string) (*SimpleResponse, error) {
	return &SimpleResponse{Result: "success"}, nil
}

// ListAvailableKubernetesVersions implemented in a fake way for automated tests
func (c *FakeClient) ListAvailableKubernetesVersions() ([]KubernetesVersion, error) {
	return []KubernetesVersion{
		{
			Version: "1.20+k3s1",
			Type:    "stable",
		},
	}, nil
}

// GetDefaultNetwork implemented in a fake way for automated tests
func (c *FakeClient) GetDefaultNetwork() (*Network, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, network := range c.Networks {
		if network.Default {
			return &network, nil
		}
	}

	return nil, errors.New("no default network found")
}

// NewNetwork implemented in a fake way for automated tests
func (c *FakeClient) NewNetwork(label string) (*NetworkResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	network := Network{
		ID:    c.generateID(),
		Name:  label,
		Label: label,
	}
	c.Networks = append(c.Networks, network)

	return &NetworkResult{
		ID:     network.ID,
		Label:  network.Name,
		Result: "success",
	}, nil

}

// CreateNetwork creates a new network within the FakeClient, including VLAN configurations
func (c *FakeClient) CreateNetwork(config NetworkConfig) (*NetworkResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	networkID := c.generateID()

	// Prepare the new Network object
	newNetwork := Network{
		ID:          networkID,
		Name:        config.Label,
		Default:     config.Default == "true",
		CIDR:        config.CIDRv4,
		Label:       config.Label,
		IPv4Enabled: config.IPv4Enabled != nil && *config.IPv4Enabled,
	}

	// Handle VLAN configuration if present
	if config.VLanConfig != nil {
		newNetwork.VlanID = config.VLanConfig.VlanID
		newNetwork.PhysicalInterface = config.VLanConfig.PhysicalInterface
		newNetwork.GatewayIPv4 = config.VLanConfig.GatewayIPv4
		newNetwork.AllocationPoolV4Start = config.VLanConfig.AllocationPoolV4Start
		newNetwork.AllocationPoolV4End = config.VLanConfig.AllocationPoolV4End
	}

	// Append the newly created network to the networks slice
	c.Networks = append(c.Networks, newNetwork)

	// Return a success result
	return &NetworkResult{
		ID:     networkID,
		Label:  config.Label,
		Result: "success",
	}, nil
}

// ListNetworks implemented in a fake way for automated tests
func (c *FakeClient) ListNetworks() ([]Network, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Clone(c.Networks), nil
}

// FindNetwork implemented in a fake way for automated tests
func (c *FakeClient) FindNetwork(search string) (*Network, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return findOne(c.Networks, search, func(n Network) matchKind { return matchFields(search, n.Name, n.ID, n.Label) })
}

// RenameNetwork implemented in a fake way for automated tests
func (c *FakeClient) RenameNetwork(label, id string) (*NetworkResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, network := range c.Networks {
		if network.ID == id {
			c.Networks[i].Label = label
			return &NetworkResult{
				ID:     id,
				Label:  label,
				Result: "success",
			}, nil
		}
	}

	return nil, notFound(DatabaseNetworkNotFoundError, id)
}

// DeleteNetwork implemented in a fake way for automated tests
func (c *FakeClient) DeleteNetwork(id string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, network := range c.Networks {
		if network.ID == id {
			c.Networks[len(c.Networks)-1], c.Networks[i] = c.Networks[i], c.Networks[len(c.Networks)-1]
			c.Networks = c.Networks[:len(c.Networks)-1]
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseNetworkNotFoundError, id)
}

// GetQuota implemented in a fake way for automated tests
func (c *FakeClient) GetQuota() (*Quota, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	q := c.Quota
	return &q, nil
}

// ListRegions implemented in a fake way for automated tests
func (c *FakeClient) ListRegions() ([]Region, error) {
	return []Region{
		{
			Code:    "FAKE1",
			Name:    "Fake testing region",
			Default: true,
		},
	}, nil
}

// CreateRegion implemented in a fake way for automated tests
func (c *FakeClient) CreateRegion(r *CreateRegionRequest) (*Region, error) {
	region := Region{
		Code:          r.Code,
		Name:          r.Code,
		OutOfCapacity: false,
		Country:       r.CountryISOCode,
	}
	return &region, nil
}

// ConnectRegion implemented in a fake way for automated tests
func (c *FakeClient) ConnectRegion(r *ConnectRegionRequest) error {
	return nil
}

// DisconnectRegion implemented in a fake way for automated tests
func (c *FakeClient) DisconnectRegion(r *DisconnectRegionRequest) error {
	return nil
}

// CreateSnapshot implemented in a fake way for automated tests
// func (c *FakeClient) CreateSnapshot(name string, r *SnapshotConfig) (*Snapshot, error) {
// 	snapshot := Snapshot{
// 		ID:         c.generateID(),
// 		Name:       name,
// 		InstanceID: r.InstanceID,
// 		Cron:       r.Cron,
// 	}
// 	c.Snapshots = append(c.Snapshots, snapshot)

// 	return &snapshot, nil
// }

// ListSnapshots implemented in a fake way for automated tests
// func (c *FakeClient) ListSnapshots() ([]Snapshot, error) {
// 	return c.Snapshots, nil
// }

// FindSnapshot implemented in a fake way for automated tests
// func (c *FakeClient) FindSnapshot(search string) (*Snapshot, error) {
// 	for _, snapshot := range c.Snapshots {
// 		if strings.Contains(snapshot.Name, search) {
// 			return &snapshot, nil
// 		}
// 	}

// 	err := fmt.Errorf("unable to find %s, zero matches", search)
// 	return nil, ZeroMatchesError.wrap(err)
// }

// DeleteSnapshot implemented in a fake way for automated tests
// func (c *FakeClient) DeleteSnapshot(name string) (*SimpleResponse, error) {
// 	for i, snapshot := range c.Snapshots {
// 		if snapshot.Name == name {
// 			c.Snapshots[len(c.Snapshots)-1], c.Snapshots[i] = c.Snapshots[i], c.Snapshots[len(c.Snapshots)-1]
// 			c.Snapshots = c.Snapshots[:len(c.Snapshots)-1]
// 			return &SimpleResponse{Result: "success"}, nil
// 		}
// 	}

// 	return &SimpleResponse{Result: "failed"}, nil
// }

// ListSSHKeys implemented in a fake way for automated tests
func (c *FakeClient) ListSSHKeys() ([]SSHKey, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Clone(c.SSHKeys), nil
}

// NewSSHKey implemented in a fake way for automated tests
func (c *FakeClient) NewSSHKey(name string, publicKey string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	sshKey := SSHKey{
		ID:        c.generateID(),
		Name:      name,
		PublicKey: publicKey,
	}
	c.SSHKeys = append(c.SSHKeys, sshKey)
	return &SimpleResponse{ID: sshKey.ID, Result: "success"}, nil
}

// UpdateSSHKey implemented in a fake way for automated tests
func (c *FakeClient) UpdateSSHKey(name string, sshKeyID string) (*SSHKey, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, sshKey := range c.SSHKeys {
		if sshKey.ID == sshKeyID {
			sshKey.Name = name
			c.SSHKeys[i] = sshKey
			return &sshKey, nil
		}
	}

	return nil, notFound(DatabaseSSHKeyNotFoundError, sshKeyID)
}

// FindSSHKey implemented in a fake way for automated tests
func (c *FakeClient) FindSSHKey(search string) (*SSHKey, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return findOne(c.SSHKeys, search, func(k SSHKey) matchKind { return matchFields(search, k.Name, k.ID) })
}

// DeleteSSHKey implemented in a fake way for automated tests
func (c *FakeClient) DeleteSSHKey(id string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, sshKey := range c.SSHKeys {
		if sshKey.ID == id {
			c.SSHKeys[len(c.SSHKeys)-1], c.SSHKeys[i] = c.SSHKeys[i], c.SSHKeys[len(c.SSHKeys)-1]
			c.SSHKeys = c.SSHKeys[:len(c.SSHKeys)-1]
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseSSHKeyNotFoundError, id)
}

// ListTemplates implemented in a fake way for automated tests
// func (c *FakeClient) ListTemplates() ([]Template, error) {
// 	return c.Templates, nil
// }

// NewTemplate implemented in a fake way for automated tests
// func (c *FakeClient) NewTemplate(conf *Template) (*SimpleResponse, error) {
// 	template := Template{
// 		ID:          conf.ID,
// 		Name:        conf.Name,
// 		CloudConfig: conf.CloudConfig,
// 		ImageID:     conf.ImageID,
// 	}
// 	c.Templates = append(c.Templates, template)
// 	return &SimpleResponse{Result: "success"}, nil
// }

// UpdateTemplate implemented in a fake way for automated tests
// func (c *FakeClient) UpdateTemplate(id string, conf *Template) (*Template, error) {
// 	for i, template := range c.Templates {
// 		if template.ID == id {
// 			c.Templates[i].Name = conf.Name
// 			c.Templates[i].CloudConfig = conf.CloudConfig
// 			c.Templates[i].ImageID = conf.ImageID
// 			return &template, nil
// 		}
// 	}

// 	err := fmt.Errorf("unable to find SSH key %s, zero matches", id)
// 	return nil, ZeroMatchesError.wrap(err)
// }

// GetTemplateByCode implemented in a fake way for automated tests
// func (c *FakeClient) GetTemplateByCode(code string) (*Template, error) {
// 	for _, template := range c.Templates {
// 		if template.Code == code {
// 			return &template, nil
// 		}
// 	}

// 	err := fmt.Errorf("unable to find SSH key %s, zero matches", code)
// 	return nil, ZeroMatchesError.wrap(err)
// }

// FindTemplate implemented in a fake way for automated tests
// func (c *FakeClient) FindTemplate(search string) (*Template, error) {
// 	for _, template := range c.Templates {
// 		if strings.Contains(template.Name, search) {
// 			return &template, nil
// 		}
// 	}

// 	err := fmt.Errorf("unable to find template %s, zero matches", search)
// 	return nil, ZeroMatchesError.wrap(err)
// }

// DeleteTemplate implemented in a fake way for automated tests
// func (c *FakeClient) DeleteTemplate(id string) (*SimpleResponse, error) {
// 	for i, template := range c.Templates {
// 		if template.ID == id {
// 			c.Templates[len(c.Templates)-1], c.Templates[i] = c.Templates[i], c.Templates[len(c.Templates)-1]
// 			c.Templates = c.Templates[:len(c.Templates)-1]
// 			return &SimpleResponse{Result: "success"}, nil
// 		}
// 	}

// 	return &SimpleResponse{Result: "failed"}, nil
// }

// ListDiskImages implemented in a fake way for automated tests
func (c *FakeClient) ListDiskImages(includeCustom ...bool) ([]DiskImage, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Clone(c.DiskImage), nil
}

// GetDiskImage implemented in a fake way for automated tests
func (c *FakeClient) GetDiskImage(id string) (*DiskImage, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, image := range c.DiskImage {
		if image.ID == id {
			return &image, nil
		}
	}

	return nil, notFound(DatabaseDiskImageNotFoundError, id)
}

// FindDiskImage implemented in a fake way for automated tests
func (c *FakeClient) FindDiskImage(search string) (*DiskImage, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return findOne(c.DiskImage, search, func(d DiskImage) matchKind { return matchFields(search, d.Name, d.ID) })
}

// ListVolumes implemented in a fake way for automated tests
func (c *FakeClient) ListVolumes() ([]Volume, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Clone(c.Volumes), nil
}

// GetVolume implemented in a fake way for automated tests
func (c *FakeClient) GetVolume(id string) (*Volume, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, volume := range c.Volumes {
		if volume.ID == id {
			return &volume, nil
		}
	}

	return nil, notFound(DatabaseVolumeNotFoundError, id)
}

// FindVolume implemented in a fake way for automated tests
func (c *FakeClient) FindVolume(search string) (*Volume, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return findOne(c.Volumes, search, func(v Volume) matchKind { return matchFields(search, v.Name, v.ID) })
}

// NewVolume implemented in a fake way for automated tests
func (c *FakeClient) NewVolume(v *VolumeConfig) (*VolumeResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	volume := Volume{
		ID:            c.generateID(),
		Name:          v.Name,
		SizeGigabytes: v.SizeGigabytes,
		Status:        "available",
	}
	c.Volumes = append(c.Volumes, volume)

	return &VolumeResult{
		ID:     volume.ID,
		Name:   volume.Name,
		Result: "success",
	}, nil
}

// ResizeVolume implemented in a fake way for automated tests
func (c *FakeClient) ResizeVolume(id string, size int) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, volume := range c.Volumes {
		if volume.ID == id {
			c.Volumes[i].SizeGigabytes = size
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseVolumeNotFoundError, id)
}

// AttachVolume implemented in a fake way for automated tests
func (c *FakeClient) AttachVolume(id string, cfg VolumeAttachConfig) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, volume := range c.Volumes {
		if volume.ID == id {
			c.Volumes[i].InstanceID = cfg.InstanceID
			c.Volumes[i].Status = "attached"
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseVolumeNotFoundError, id)
}

// DetachVolume implemented in a fake way for automated tests
func (c *FakeClient) DetachVolume(id string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, volume := range c.Volumes {
		if volume.ID == id {
			c.Volumes[i].InstanceID = ""
			c.Volumes[i].Status = "available"
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseVolumeNotFoundError, id)
}

// DeleteVolume implemented in a fake way for automated tests
func (c *FakeClient) DeleteVolume(id string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.deleteVolume(id)
}

func (c *FakeClient) deleteVolume(id string) (*SimpleResponse, error) {
	for i, volume := range c.Volumes {
		if volume.ID == id {
			c.Volumes[len(c.Volumes)-1], c.Volumes[i] = c.Volumes[i], c.Volumes[len(c.Volumes)-1]
			c.Volumes = c.Volumes[:len(c.Volumes)-1]
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseVolumeNotFoundError, id)
}

// GetVolumeSnapshotByVolumeID implemented in a fake way for automated tests
func (c *FakeClient) GetVolumeSnapshotByVolumeID(volumeID, snapshotID string) (*VolumeSnapshot, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, snapshot := range c.VolumeSnapshots {
		if snapshot.VolumeID == volumeID && snapshot.SnapshotID == snapshotID {
			return &snapshot, nil
		}
	}

	err := fmt.Errorf("unable to find volume snapshot %s, zero matches", snapshotID)
	return nil, ZeroMatchesError.wrap(err)
}

// ListVolumeSnapshotsByVolumeID implemented in a fake way for automated tests
func (c *FakeClient) ListVolumeSnapshotsByVolumeID(volumeID string) ([]VolumeSnapshot, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	snapshots := make([]VolumeSnapshot, 0)
	for _, snapshot := range c.VolumeSnapshots {
		if snapshot.VolumeID == volumeID {
			snapshots = append(snapshots, snapshot)
		}
	}

	return snapshots, nil
}

// CreateVolumeSnapshot implemented in a fake way for automated tests
func (c *FakeClient) CreateVolumeSnapshot(volumeID string, config *VolumeSnapshotConfig) (*VolumeSnapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	snapshot := VolumeSnapshot{
		SnapshotID: c.generateID(),
		Name:       config.Name,
		VolumeID:   volumeID,
		State:      "Ready",
	}
	c.VolumeSnapshots = append(c.VolumeSnapshots, snapshot)

	return &snapshot, nil
}

// DeleteVolumeAndAllSnapshot implemented in a fake way for automated tests
func (c *FakeClient) DeleteVolumeAndAllSnapshot(volumeID string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, err := c.deleteVolume(volumeID); err != nil {
		return nil, err
	}

	for i := 0; i < len(c.VolumeSnapshots); i++ {
		if c.VolumeSnapshots[i].VolumeID == volumeID {
			c.VolumeSnapshots = append(c.VolumeSnapshots[:i], c.VolumeSnapshots[i+1:]...)
			i--
		}
	}

	return &SimpleResponse{Result: "success"}, nil
}

// ListVolumeSnapshots implemented in a fake way for automated tests
func (c *FakeClient) ListVolumeSnapshots() ([]VolumeSnapshot, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Clone(c.VolumeSnapshots), nil
}

// GetVolumeSnapshot implemented in a fake way for automated tests
func (c *FakeClient) GetVolumeSnapshot(snapshotID string) (*VolumeSnapshot, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, snapshot := range c.VolumeSnapshots {
		if snapshot.SnapshotID == snapshotID {
			return &snapshot, nil
		}
	}

	err := fmt.Errorf("unable to find volume snapshot %s, zero matches", snapshotID)
	return nil, ZeroMatchesError.wrap(err)
}

// DeleteVolumeSnapshot implemented in a fake way for automated tests
func (c *FakeClient) DeleteVolumeSnapshot(snapshotID string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, snapshot := range c.VolumeSnapshots {
		if snapshot.SnapshotID == snapshotID {
			c.VolumeSnapshots[len(c.VolumeSnapshots)-1], c.VolumeSnapshots[i] = c.VolumeSnapshots[i], c.VolumeSnapshots[len(c.VolumeSnapshots)-1]
			c.VolumeSnapshots = c.VolumeSnapshots[:len(c.VolumeSnapshots)-1]
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(ZeroMatchesError, snapshotID)
}

// CreateWebhook implemented in a fake way for automated tests
func (c *FakeClient) CreateWebhook(r *WebhookConfig) (*Webhook, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	webhook := Webhook{
		ID:     c.generateID(),
		Events: slices.Clone(r.Events),
		Secret: r.Secret,
		URL:    r.URL,
	}
	c.Webhooks = append(c.Webhooks, webhook)

	return &webhook, nil
}

// ListWebhooks implemented in a fake way for automated tests
func (c *FakeClient) ListWebhooks() ([]Webhook, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Clone(c.Webhooks), nil
}

// FindWebhook implemented in a fake way for automated tests
func (c *FakeClient) FindWebhook(search string) (*Webhook, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return findOne(c.Webhooks, search, func(w Webhook) matchKind { return matchFields(search, w.URL, w.ID) })
}

// UpdateWebhook implemented in a fake way for automated tests
func (c *FakeClient) UpdateWebhook(id string, r *WebhookConfig) (*Webhook, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, webhook := range c.Webhooks {
		if webhook.ID == id {
			webhook.Events = slices.Clone(r.Events)
			webhook.Secret = r.Secret
			webhook.URL = r.URL
			c.Webhooks[i] = webhook
			return &webhook, nil
		}
	}

	return nil, notFound(DatabaseWebhookNotFoundError, id)
}

// DeleteWebhook implemented in a fake way for automated tests
func (c *FakeClient) DeleteWebhook(id string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, webhook := range c.Webhooks {
		if webhook.ID == id {
			c.Webhooks[len(c.Webhooks)-1], c.Webhooks[i] = c.Webhooks[i], c.Webhooks[len(c.Webhooks)-1]
			c.Webhooks = c.Webhooks[:len(c.Webhooks)-1]
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseWebhookNotFoundError, id)
}

// ListPermissions implemented in a fake way for automated tests
func (c *FakeClient) ListPermissions() ([]Permission, error) {
	return []Permission{
		{
			Name:        "instance.create",
			Description: "Create Compute instances",
		},
		{
			Name:        "kubernetes.*",
			Description: "Manage Civo Kubernetes clusters",
		},
	}, nil
}

// GetOrganisation implemented in a fake way for automated tests
func (c *FakeClient) GetOrganisation() (*Organisation, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	org := c.Organisation
	return &org, nil
}

// CreateOrganisation implemented in a fake way for automated tests
func (c *FakeClient) CreateOrganisation(name string) (*Organisation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.Organisation.ID = c.generateID()
	c.Organisation.Name = name
	org := c.Organisation
	return &org, nil
}

// RenameOrganisation implemented in a fake way for automated tests
func (c *FakeClient) RenameOrganisation(name string) (*Organisation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.Organisation.Name = name
	org := c.Organisation
	return &org, nil
}

// AddAccountToOrganisation implemented in a fake way for automated tests
func (c *FakeClient) AddAccountToOrganisation(accountID string) ([]Account, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.OrganisationAccounts = append(c.OrganisationAccounts, Account{
		ID:        accountID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	return slices.Clone(c.OrganisationAccounts), nil
}

// ListAccountsInOrganisation implemented in a fake way for automated tests
func (c *FakeClient) ListAccountsInOrganisation() ([]Account, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Clone(c.OrganisationAccounts), nil
}

// ListRoles implemented in a fake way for automated tests
func (c *FakeClient) ListRoles() ([]Role, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Clone(c.OrganisationRoles), nil
}

// CreateRole implemented in a fake way for automated tests
func (c *FakeClient) CreateRole(name, permissions string) (*Role, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	role := Role{
		ID:          c.generateID(),
		Name:        name,
		Permissions: permissions,
	}
	c.OrganisationRoles = append(c.OrganisationRoles, role)
	return &role, nil
}

// DeleteRole implemented in a fake way for automated tests
func (c *FakeClient) DeleteRole(id string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, role := range c.OrganisationRoles {
		if role.ID == id {
			c.OrganisationRoles[len(c.OrganisationRoles)-1], c.OrganisationRoles[i] = c.OrganisationRoles[i], c.OrganisationRoles[len(c.OrganisationRoles)-1]
			c.OrganisationRoles = c.OrganisationRoles[:len(c.OrganisationRoles)-1]
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(ZeroMatchesError, id)
}

// ListTeams implemented in a fake way for automated tests
func (c *FakeClient) ListTeams() ([]Team, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Clone(c.OrganisationTeams), nil
}

// CreateTeam implemented in a fake way for automated tests
func (c *FakeClient) CreateTeam(name string) (*Team, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	team := Team{
		ID:        c.generateID(),
		Name:      name,
		CreatedAt: time.Time{},
		UpdatedAt: time.Time{},
	}
	c.OrganisationTeams = append(c.OrganisationTeams, team)
	return &team, nil
}

// RenameTeam implemented in a fake way for automated tests
func (c *FakeClient) RenameTeam(teamID, name string) (*Team, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, team := range c.OrganisationTeams {
		if team.ID == teamID {
			team.Name = name
			c.OrganisationTeams[i] = team
			return &team, nil
		}
	}

	return nil, notFound(DatabaseTeamNotFoundError, teamID)
}

// DeleteTeam implemented in a fake way for automated tests
func (c *FakeClient) DeleteTeam(id string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, team := range c.OrganisationTeams {
		if team.ID == id {
			c.OrganisationTeams[len(c.OrganisationTeams)-1], c.OrganisationTeams[i] = c.OrganisationTeams[i], c.OrganisationTeams[len(c.OrganisationTeams)-1]
			c.OrganisationTeams = c.OrganisationTeams[:len(c.OrganisationTeams)-1]
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseTeamNotFoundError, id)
}

// ListTeamMembers implemented in a fake way for automated tests
func (c *FakeClient) ListTeamMembers(teamID string) ([]TeamMember, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Clone(c.OrganisationTeamMembers[teamID]), nil
}

// AddTeamMember implemented in a fake way for automated tests
func (c *FakeClient) AddTeamMember(teamID, userID, permissions, roles string) ([]TeamMember, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.OrganisationTeamMembers == nil {
		c.OrganisationTeamMembers = map[string][]TeamMember{}
	}
	c.OrganisationTeamMembers[teamID] = append(c.OrganisationTeamMembers[teamID], TeamMember{
		ID:          c.generateID(),
		TeamID:      teamID,
		UserID:      userID,
		Permissions: permissions,
		Roles:       roles,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	})

	return slices.Clone(c.OrganisationTeamMembers[teamID]), nil
}

// UpdateTeamMember implemented in a fake way for automated tests
func (c *FakeClient) UpdateTeamMember(teamID, teamMemberID, permissions, roles string) (*TeamMember, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	members := c.OrganisationTeamMembers[teamID]
	for i, teamMember := range members {
		if teamMember.ID == teamMemberID {
			teamMember.Permissions = permissions
			teamMember.Roles = roles
			members[i] = teamMember
			return &teamMember, nil
		}
	}

	return nil, notFound(ZeroMatchesError, teamMemberID)
}

// RemoveTeamMember implemented in a fake way for automated tests
func (c *FakeClient) RemoveTeamMember(teamID, teamMemberID string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, teamMember := range c.OrganisationTeamMembers[teamID] {
		if teamMember.ID == teamMemberID {
			c.OrganisationTeamMembers[teamID][len(c.OrganisationTeamMembers[teamID])-1], c.OrganisationTeamMembers[teamID][i] = c.OrganisationTeamMembers[teamID][i], c.OrganisationTeamMembers[teamID][len(c.OrganisationTeamMembers[teamID])-1]
			c.OrganisationTeamMembers[teamID] = c.OrganisationTeamMembers[teamID][:len(c.OrganisationTeamMembers[teamID])-1]
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(ZeroMatchesError, teamMemberID)
}

// ListLoadBalancers implemented in a fake way for automated tests
func (c *FakeClient) ListLoadBalancers() ([]LoadBalancer, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return slices.Clone(c.LoadBalancers), nil
}

// GetLoadBalancer implemented in a fake way for automated tests
func (c *FakeClient) GetLoadBalancer(id string) (*LoadBalancer, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, lb := range c.LoadBalancers {
		if lb.ID == id {
			return &lb, nil
		}
	}

	err := fmt.Errorf("unable to get load balancer %s", id)
	return nil, DatabaseLoadBalancerNotFoundError.wrap(err)
}

// FindLoadBalancer implemented in a fake way for automated tests
func (c *FakeClient) FindLoadBalancer(search string) (*LoadBalancer, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return findOne(c.LoadBalancers, search, func(lb LoadBalancer) matchKind { return matchFields(search, lb.Name, lb.ID) })
}

// CreateLoadBalancer implemented in a fake way for automated tests
func (c *FakeClient) CreateLoadBalancer(r *LoadBalancerConfig) (*LoadBalancer, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	loadbalancer := LoadBalancer{
		ID:                           c.generateID(),
		Name:                         r.Name,
		Algorithm:                    r.Algorithm,
		ExternalTrafficPolicy:        r.ExternalTrafficPolicy,
		SessionAffinityConfigTimeout: r.SessionAffinityConfigTimeout,
		SessionAffinity:              r.SessionAffinity,
		EnableProxyProtocol:          r.EnableProxyProtocol,
		FirewallID:                   r.FirewallID,
		ClusterID:                    r.ClusterID,
	}

	if r.Algorithm == "" {
		loadbalancer.Algorithm = "round_robin"
	}
	if r.FirewallID == "" {
		loadbalancer.FirewallID = c.generateID()
	}
	if r.ExternalTrafficPolicy == "" {
		loadbalancer.ExternalTrafficPolicy = "Cluster"
	}

	loadbalancer.Backends = loadBalancerBackends(r.Backends)
	loadbalancer.PublicIP = c.generatePublicIP()
	loadbalancer.State = "available"

	c.LoadBalancers = append(c.LoadBalancers, loadbalancer)
	return &loadbalancer, nil
}

// UpdateLoadBalancer implemented in a fake way for automated tests
func (c *FakeClient) UpdateLoadBalancer(id string, r *LoadBalancerUpdateConfig) (*LoadBalancer, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, lb := range c.LoadBalancers {
		if lb.ID == id {
			// Fields left unset in the request keep their current value.
			if r.Name != "" {
				lb.Name = r.Name
			}
			if r.Algorithm != "" {
				lb.Algorithm = r.Algorithm
			}
			if r.EnableProxyProtocol != "" {
				lb.EnableProxyProtocol = r.EnableProxyProtocol
			}
			if r.ExternalTrafficPolicy != "" {
				lb.ExternalTrafficPolicy = r.ExternalTrafficPolicy
			}
			if r.SessionAffinity != "" {
				lb.SessionAffinity = r.SessionAffinity
			}
			if r.SessionAffinityConfigTimeout != 0 {
				lb.SessionAffinityConfigTimeout = r.SessionAffinityConfigTimeout
			}
			if r.FirewallID != "" {
				lb.FirewallID = r.FirewallID
			}
			if r.Backends != nil {
				lb.Backends = loadBalancerBackends(r.Backends)
			}

			c.LoadBalancers[i] = lb
			return &lb, nil
		}
	}

	err := fmt.Errorf("unable to find load balancer %s", id)
	return nil, DatabaseLoadBalancerNotFoundError.wrap(err)
}

func loadBalancerBackends(configs []LoadBalancerBackendConfig) []LoadBalancerBackend {
	backends := make([]LoadBalancerBackend, 0, len(configs))
	for _, b := range configs {
		backends = append(backends, LoadBalancerBackend{
			IP:         b.IP,
			Protocol:   b.Protocol,
			SourcePort: b.SourcePort,
			TargetPort: b.TargetPort,
		})
	}
	return backends
}

// DeleteLoadBalancer implemented in a fake way for automated tests
func (c *FakeClient) DeleteLoadBalancer(id string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, lb := range c.LoadBalancers {
		if lb.ID == id {
			c.LoadBalancers[len(c.LoadBalancers)-1], c.LoadBalancers[i] = c.LoadBalancers[i], c.LoadBalancers[len(c.LoadBalancers)-1]
			c.LoadBalancers = c.LoadBalancers[:len(c.LoadBalancers)-1]
			return &SimpleResponse{Result: "success"}, nil
		}
	}

	return nil, notFound(DatabaseLoadBalancerNotFoundError, id)
}

// ListKubernetesClusterPools implemented in a fake way for automated tests
func (c *FakeClient) ListKubernetesClusterPools(cid string) ([]KubernetesPool, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	cluster, err := c.cluster(cid)
	if err != nil {
		return nil, err
	}
	return cloneSlice(cluster.Pools, clonePool), nil
}

// GetKubernetesClusterPool implemented in a fake way for automated tests
func (c *FakeClient) GetKubernetesClusterPool(cid, pid string) (*KubernetesPool, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	pool, err := c.pool(cid, pid)
	if err != nil {
		return nil, err
	}
	found := clonePool(*pool)
	return &found, nil
}

// FindKubernetesClusterPool implemented in a fake way for automated tests
func (c *FakeClient) FindKubernetesClusterPool(cid, search string) (*KubernetesPool, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	cluster, err := c.cluster(cid)
	if err != nil {
		return nil, err
	}
	found, err := findOne(cluster.Pools, search, func(p KubernetesPool) matchKind { return matchFields(search, p.ID) })
	if err != nil {
		return nil, err
	}
	pool := clonePool(*found)
	return &pool, nil
}

// DeleteKubernetesClusterPoolInstance implemented in a fake way for automated tests
func (c *FakeClient) DeleteKubernetesClusterPoolInstance(cid, pid, id string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	pool, err := c.pool(cid, pid)
	if err != nil {
		return nil, err
	}

	i := slices.IndexFunc(pool.Instances, func(in KubernetesInstance) bool { return in.ID == id })
	if i == -1 {
		return nil, notFound(DatabaseClusterPoolInstanceNotFoundError, id)
	}
	pool.Instances = slices.Delete(pool.Instances, i, i+1)

	pool.InstanceNames = make([]string, 0, len(pool.Instances))
	for _, in := range pool.Instances {
		pool.InstanceNames = append(pool.InstanceNames, in.Hostname)
	}

	return &SimpleResponse{Result: "success"}, nil
}

// UpdateKubernetesClusterPool implemented in a fake way for automated tests
func (c *FakeClient) UpdateKubernetesClusterPool(cid, pid string, config *KubernetesClusterPoolUpdateConfig) (*KubernetesPool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	pool, err := c.pool(cid, pid)
	if err != nil {
		return nil, err
	}

	// Fields left unset in the request keep their current value.
	if config.Count != nil {
		pool.Count = *config.Count
	}
	if config.Size != "" {
		pool.Size = config.Size
	}
	if config.Labels != nil {
		pool.Labels = maps.Clone(config.Labels)
	}
	if config.Taints != nil {
		pool.Taints = slices.Clone(config.Taints)
	}

	updated := clonePool(*pool)
	return &updated, nil
}

// cloneSlice returns a copy of items with each item copied by clone.
func cloneSlice[T any](items []T, clone func(T) T) []T {
	if items == nil {
		return nil
	}
	cloned := make([]T, len(items))
	for i, item := range items {
		cloned[i] = clone(item)
	}
	return cloned
}

// cloneCluster copies k so that changes to the copy, including its pools and
// instances, don't reach the fake's stored cluster.
func cloneCluster(k KubernetesCluster) KubernetesCluster {
	k.Tags = slices.Clone(k.Tags)
	k.Instances = cloneSlice(k.Instances, cloneKubernetesInstance)
	k.Pools = cloneSlice(k.Pools, clonePool)
	k.RequiredPools = slices.Clone(k.RequiredPools)
	k.InstalledApplications = slices.Clone(k.InstalledApplications)
	k.Conditions = slices.Clone(k.Conditions)
	return k
}

// clonePool copies p so that changes to the copy don't reach the fake's stored pool.
func clonePool(p KubernetesPool) KubernetesPool {
	p.InstanceNames = slices.Clone(p.InstanceNames)
	p.Instances = cloneSlice(p.Instances, cloneKubernetesInstance)
	p.Labels = maps.Clone(p.Labels)
	p.Annotations = maps.Clone(p.Annotations)
	p.Taints = slices.Clone(p.Taints)
	return p
}

func cloneKubernetesInstance(i KubernetesInstance) KubernetesInstance {
	i.Tags = slices.Clone(i.Tags)
	return i
}

// cluster returns the stored cluster with the given ID, for in-place updates.
func (c *FakeClient) cluster(id string) (*KubernetesCluster, error) {
	i := slices.IndexFunc(c.Clusters, func(k KubernetesCluster) bool { return k.ID == id })
	if i == -1 {
		return nil, notFound(DatabaseKubernetesClusterNotFoundError, id)
	}
	return &c.Clusters[i], nil
}

// pool returns the stored pool pid of cluster cid, for in-place updates.
func (c *FakeClient) pool(cid, pid string) (*KubernetesPool, error) {
	cluster, err := c.cluster(cid)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(cluster.Pools, func(p KubernetesPool) bool { return p.ID == pid })
	if i == -1 {
		return nil, notFound(DatabaseClusterPoolNotFoundError, pid)
	}
	return &cluster.Pools[i], nil
}

// ListIPs implemented in a fake way for automated tests
func (c *FakeClient) ListIPs() (*PaginatedIPs, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return &PaginatedIPs{Page: 1, Pages: 1, PerPage: len(c.IP), Items: slices.Clone(c.IP)}, nil
}

// GetIP implemented in a fake way for automated tests
func (c *FakeClient) GetIP(id string) (*IP, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	ip, err := c.ip(id)
	if err != nil {
		return nil, err
	}
	found := *ip
	return &found, nil
}

// FindIP implemented in a fake way for automated tests
func (c *FakeClient) FindIP(search string) (*IP, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return findOne(c.IP, search, func(ip IP) matchKind { return matchFields(search, ip.IP, ip.Name, ip.ID) })
}

// NewIP implemented in a fake way for automated tests
func (c *FakeClient) NewIP(v *CreateIPRequest) (*IP, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	ip := IP{
		ID:   c.generateID(),
		Name: v.Name,
		IP:   c.generatePublicIP(),
	}
	if ip.Name == "" {
		ip.Name = ip.IP
	}
	c.IP = append(c.IP, ip)
	return &ip, nil
}

// UpdateIP implemented in a fake way for automated tests
func (c *FakeClient) UpdateIP(id string, v *UpdateIPRequest) (*IP, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	ip, err := c.ip(id)
	if err != nil {
		return nil, err
	}
	ip.Name = v.Name
	updated := *ip
	return &updated, nil
}

// DeleteIP implemented in a fake way for automated tests
func (c *FakeClient) DeleteIP(id string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	i := slices.IndexFunc(c.IP, func(ip IP) bool { return ip.ID == id })
	if i == -1 {
		return nil, notFound(ZeroMatchesError, id)
	}
	c.IP = slices.Delete(c.IP, i, i+1)
	return &SimpleResponse{Result: "success"}, nil
}

// AssignIP implemented in a fake way for automated tests
func (c *FakeClient) AssignIP(id, resourceID, resourceType, region string) (*SimpleResponse, error) {
	if resourceID == "" || resourceType == "" {
		return nil, fmt.Errorf("resource ID and type are required")
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	ip, err := c.ip(id)
	if err != nil {
		return nil, err
	}
	ip.AssignedTo = AssignedTo{ID: resourceID, Type: resourceType}
	return &SimpleResponse{Result: "success"}, nil
}

// UnassignIP implemented in a fake way for automated tests
func (c *FakeClient) UnassignIP(id, region string) (*SimpleResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	ip, err := c.ip(id)
	if err != nil {
		return nil, err
	}
	ip.AssignedTo = AssignedTo{}
	return &SimpleResponse{Result: "success"}, nil
}

// ip returns the stored reserved IP with the given ID, for in-place updates.
func (c *FakeClient) ip(id string) (*IP, error) {
	i := slices.IndexFunc(c.IP, func(ip IP) bool { return ip.ID == id })
	if i == -1 {
		return nil, notFound(ZeroMatchesError, id)
	}
	return &c.IP[i], nil
}
