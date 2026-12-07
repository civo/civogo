package civogo

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestDNSListDomains(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/dns": `[{"id": "12345", "account_id": "1", "name": "example.com"}, {"id": "12346", "account_id": "1", "name": "example.net"}]`,
	})
	defer server.Close()
	got, err := client.ListDNSDomains()

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := []DNSDomain{{ID: "12345", AccountID: "1", Name: "example.com"}, {ID: "12346", AccountID: "1", Name: "example.net"}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDNSListDomainsVerification(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/dns": `[{"id": "12345", "account_id": "1", "name": "example.com", "verified": true, "verified_at": "2026-12-01T10:00:00Z"}, {"id": "12346", "account_id": "1", "name": "example.net", "verified": false, "verification_record_name": "_civo-challenge.example.net", "verification_record_value": "civo-domain-verification=abc"}]`,
	})
	defer server.Close()
	got, err := client.ListDNSDomains()

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	verifiedAt := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	expected := []DNSDomain{
		{ID: "12345", AccountID: "1", Name: "example.com", Verified: true, VerifiedAt: &verifiedAt},
		{ID: "12346", AccountID: "1", Name: "example.net", VerificationRecordName: "_civo-challenge.example.net", VerificationRecordValue: "civo-domain-verification=abc"},
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestVerifyDNSDomain(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/dns/12345/verify": `{"id": "12345", "account_id": "1", "name": "example.com", "verified": true, "verified_at": "2026-12-01T10:00:00Z"}`,
	})
	defer server.Close()
	got, err := client.VerifyDNSDomain(&DNSDomain{ID: "12345"})

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	verifiedAt := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	expected := &DNSDomain{ID: "12345", AccountID: "1", Name: "example.com", Verified: true, VerifiedAt: &verifiedAt}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestFindDNSDomain(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/dns": `[{"id": "12345", "account_id": "1", "name": "example.com"}, {"id": "12346", "account_id": "1", "name": "example.net"}]`,
	})
	defer server.Close()

	got, _ := client.FindDNSDomain("45")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindDNSDomain("46")
	if got.ID != "12346" {
		t.Errorf("Expected %s, got %s", "12346", got.ID)
	}

	got, _ = client.FindDNSDomain("com")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindDNSDomain("net")
	if got.ID != "12346" {
		t.Errorf("Expected %s, got %s", "12346", got.ID)
	}

	_, err := client.FindDNSDomain("example")
	if err.Error() != "MultipleMatchesError: unable to find example because there were multiple matches" {
		t.Errorf("Expected %s, got %s", "MultipleMatchesError: unable to find example because there were multiple matches", err.Error())
	}

	_, err = client.FindDNSDomain("missing")
	if err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected %s, got %s", "ZeroMatchesError: unable to find missing, zero matches", err.Error())
	}
}

func TestCreateDomain(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/dns": `{"id": "12345", "account_id": "1", "name": "example.com"}`,
	})
	defer server.Close()
	got, err := client.CreateDNSDomain("example.com")

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := &DNSDomain{ID: "12345", AccountID: "1", Name: "example.com"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestGetDNSDomain(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/dns": `[{"id": "12345", "account_id": "1", "name": "example.com"}, {"id": "12346", "account_id": "1", "name": "example.net"}]`,
	})
	defer server.Close()
	got, err := client.GetDNSDomain("example.net")

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := &DNSDomain{ID: "12346", AccountID: "1", Name: "example.net"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}

	got, err = client.GetDNSDomain("example.io")
	if err != ErrDNSDomainNotFound {
		t.Errorf("Expected %+v, got %+v", ErrDNSDomainNotFound, got)
	}
}

func TestUpdateDomain(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/dns/12345": `{"id": "12345", "account_id": "1", "name": "example.com"}`,
	})
	defer server.Close()
	d := &DNSDomain{ID: "12345", AccountID: "1", Name: "example.com"}
	got, err := client.UpdateDNSDomain(d, "example.net")

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &DNSDomain{ID: "12345", AccountID: "1", Name: "example.com"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteDomain(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/dns/12346": `{"result": "success"}`,
	})
	defer server.Close()
	got, err := client.DeleteDNSDomain(&DNSDomain{ID: "12346"})
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestNewRecord(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/dns/12346/records": `{
			"id": "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
			"created_at": "2019-04-11T12:47:56.000+01:00",
			"updated_at": "2019-04-11T12:47:56.000+01:00",
			"account_id": null,
			"domain_id": "12346",
			"name": "mail",
			"value": "10.0.0.1",
			"type": "MX",
			"priority": 10,
			"ttl": 600
		}`,
	})
	defer server.Close()

	cfg := &DNSRecordConfig{Name: "mail", Type: DNSRecordTypeMX, Value: "10.0.0.1", Priority: 10}
	got, err := client.CreateDNSRecord("12346", cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &DNSRecord{
		ID:          "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
		DNSDomainID: "12346",
		Name:        "mail",
		Value:       "10.0.0.1",
		Type:        "MX",
		Priority:    10,
		TTL:         600,
	}

	if expected.ID != got.ID {
		t.Errorf("Expected %s, got %s", expected.ID, got.ID)
	}

	if expected.Name != got.Name {
		t.Errorf("Expected %s, got %s", expected.Name, got.Name)
	}

	if expected.Value != got.Value {
		t.Errorf("Expected %s, got %s", expected.Value, got.Value)
	}

	if expected.Type != got.Type {
		t.Errorf("Expected %s, got %s", expected.Type, got.Type)
	}

	if expected.Priority != got.Priority {
		t.Errorf("Expected %d, got %d", expected.Priority, got.Priority)
	}

	if expected.TTL != got.TTL {
		t.Errorf("Expected %d, got %d", expected.TTL, got.TTL)
	}
}

func TestDeleteRecord(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/dns/12346/records/76cc107f-fbef-4e2b-b97f-f5d34f4075d3": `{"result": "success"}`,
	})
	defer server.Close()

	r := &DNSRecord{
		ID:          "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
		DNSDomainID: "12346",
		Name:        "mail",
		Value:       "10.0.0.1",
		Type:        "mx",
		Priority:    10,
		TTL:         600,
	}

	got, err := client.DeleteDNSRecord(r)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: ResultSuccess}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestListDNSRecords(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/dns/1111/records": `[{"id": "12345", "domain_id":"1111", "account_id": "1", "name": "www", "type": "CNAME", "value": "10.0.0.0", "ttl": 600}, {"id": "12346", "account_id": "1", "domain_id":"1111", "name": "mail", "type": "MX", "value": "10.0.0.1", "ttl": 600, "priority": 10}]`,
	})
	defer server.Close()
	got, err := client.ListDNSRecords("1111")

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := []DNSRecord{
		{ID: "12345", AccountID: "1", DNSDomainID: "1111", Name: "www", Value: "10.0.0.0", Type: DNSRecordTypeCName, TTL: 600},
		{ID: "12346", AccountID: "1", DNSDomainID: "1111", Name: "mail", Value: "10.0.0.1", Type: DNSRecordTypeMX, TTL: 600, Priority: 10},
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestUpdateDNSRecord(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/dns/edc5dacf-a2ad-4757-41ee-c12f06259c70/records/76cc107f-fbef-4e2b-b97f-f5d34f4075d3": `{
		  "id": "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
		  "created_at": "2019-04-11T12:47:56.000+01:00",
		  "updated_at": "2019-04-11T12:47:56.000+01:00",
		  "account_id": null,
		  "domain_id": "edc5dacf-a2ad-4757-41ee-c12f06259c70",
		  "name": "email",
		  "value": "10.0.0.1",
		  "type": "MX",
		  "priority": 10,
		  "ttl": 600
		}`,
	})
	defer server.Close()
	rc := &DNSRecordConfig{Name: "email"}
	r := &DNSRecord{ID: "76cc107f-fbef-4e2b-b97f-f5d34f4075d3", AccountID: "1", Name: "www", DNSDomainID: "edc5dacf-a2ad-4757-41ee-c12f06259c70"}
	got, err := client.UpdateDNSRecord(r, rc)

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	createdAt, _ := time.Parse(time.RFC3339, "2019-04-11T12:47:56.000+01:00")
	updateAt, _ := time.Parse(time.RFC3339, "2019-04-11T12:47:56.000+01:00")

	expected := &DNSRecord{
		ID:          "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
		DNSDomainID: "edc5dacf-a2ad-4757-41ee-c12f06259c70",
		Name:        "email",
		Value:       "10.0.0.1",
		Type:        "MX",
		Priority:    10,
		TTL:         600,
		CreatedAt:   createdAt,
		UpdatedAt:   updateAt,
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestGetRecord(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/dns/1111/records": `[{"id": "12345", "domain_id":"1111", "account_id": "1", "name": "www", "type": "CNAME", "value": "10.0.0.0", "ttl": 600}, {"id": "12346", "account_id": "1", "domain_id":"1111", "name": "mail", "type": "MX", "value": "10.0.0.1", "ttl": 600, "priority": 10}]`,
	})

	defer server.Close()
	got, err := client.GetDNSRecord("1111", "12346")

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := &DNSRecord{ID: "12346", AccountID: "1", DNSDomainID: "1111", Name: "mail", Value: "10.0.0.1", Type: DNSRecordTypeMX, TTL: 600, Priority: 10}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}

	got, err = client.GetDNSRecord("1111", "hello")
	if err != ErrDNSRecordNotFound {
		t.Errorf("Expected %+v, got %+v", ErrDNSDomainNotFound, got)
		return
	}
}

const netDNSDomainJSON = `{
	"id": "dom-1",
	"account_id": "acc-1",
	"name": "example.com",
	"verified": true,
	"verified_at": "2024-01-02T03:04:05Z",
	"verification_record_name": "_civo-verify",
	"verification_record_value": "token-1"
}`

func netDNSDomain() *DNSDomain {
	verifiedAt := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	return &DNSDomain{
		ID:                      "dom-1",
		AccountID:               "acc-1",
		Name:                    "example.com",
		Verified:                true,
		VerifiedAt:              &verifiedAt,
		VerificationRecordName:  "_civo-verify",
		VerificationRecordValue: "token-1",
	}
}

const netDNSRecordJSON = `{
	"id": "rec-1",
	"account_id": "acc-1",
	"domain_id": "dom-1",
	"name": "mail",
	"value": "mx.example.com",
	"type": "MX",
	"priority": 10,
	"ttl": 600,
	"created_at": "2024-01-02T03:04:05Z",
	"updated_at": "2024-01-03T03:04:05Z"
}`

var netDNSRecord = DNSRecord{
	ID:          "rec-1",
	AccountID:   "acc-1",
	DNSDomainID: "dom-1",
	Name:        "mail",
	Value:       "mx.example.com",
	Type:        DNSRecordTypeMX,
	Priority:    10,
	TTL:         600,
	CreatedAt:   time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
	UpdatedAt:   time.Date(2024, 1, 3, 3, 4, 5, 0, time.UTC),
}

var netDNSRecordConfig = &DNSRecordConfig{Type: DNSRecordTypeMX, Name: "mail", Value: "mx.example.com", Priority: 10, TTL: 600}

const netDNSRecordConfigBody = `{"type":"MX","name":"mail","value":"mx.example.com","priority":10,"ttl":600}`

const netFindDNSDomainsJSON = `[
	{"id":"net-aaa111","name":"web-frontend"},
	{"id":"net-bbb222","name":"web"},
	{"id":"net-ccc333","name":"db"},
	{"id":"net-ddd444","name":"web-backend"}
]`

func TestDNSRequests(t *testing.T) {
	record := netDNSRecord
	runNetCases(t, []netCase{
		{
			name:  "ListDNSDomains",
			calls: []apiCall{{Method: "GET", Path: "/v2/dns", Response: "[" + netDNSDomainJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.ListDNSDomains() },
			want:  []DNSDomain{*netDNSDomain()},
		},
		{
			name:  "FindDNSDomain",
			calls: []apiCall{{Method: "GET", Path: "/v2/dns", Response: "[" + netDNSDomainJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.FindDNSDomain("example") },
			want:  netDNSDomain(),
		},
		{
			name:  "CreateDNSDomain",
			calls: []apiCall{{Method: "POST", Path: "/v2/dns", Body: `{"name":"example.com"}`, Response: netDNSDomainJSON}},
			run:   func(c *Client) (any, error) { return c.CreateDNSDomain("example.com") },
			want:  netDNSDomain(),
		},
		{
			name:  "GetDNSDomain",
			calls: []apiCall{{Method: "GET", Path: "/v2/dns", Response: `[{"id":"dom-0","name":"example.org"},` + netDNSDomainJSON + `]`}},
			run:   func(c *Client) (any, error) { return c.GetDNSDomain("example.com") },
			want:  netDNSDomain(),
		},
		{
			name:  "UpdateDNSDomain",
			calls: []apiCall{{Method: "PUT", Path: "/v2/dns/dom-1", Body: `{"name":"example.com"}`, Response: netDNSDomainJSON}},
			run: func(c *Client) (any, error) {
				return c.UpdateDNSDomain(&DNSDomain{ID: "dom-1", Name: "old.example.com"}, "example.com")
			},
			want: netDNSDomain(),
		},
		{
			name:  "VerifyDNSDomain",
			calls: []apiCall{{Method: "POST", Path: "/v2/dns/dom-1/verify", Body: `{}`, Response: netDNSDomainJSON}},
			run:   func(c *Client) (any, error) { return c.VerifyDNSDomain(&DNSDomain{ID: "dom-1"}) },
			want:  netDNSDomain(),
		},
		{
			name:  "DeleteDNSDomain",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/dns/dom-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteDNSDomain(&DNSDomain{ID: "dom-1"}) },
			want:  netSuccess,
		},
		{
			name:  "CreateDNSRecord",
			calls: []apiCall{{Method: "POST", Path: "/v2/dns/dom-1/records", Body: netDNSRecordConfigBody, Response: netDNSRecordJSON}},
			run:   func(c *Client) (any, error) { return c.CreateDNSRecord("dom-1", netDNSRecordConfig) },
			want:  &record,
		},
		{
			name:  "ListDNSRecords",
			calls: []apiCall{{Method: "GET", Path: "/v2/dns/dom-1/records", Response: "[" + netDNSRecordJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.ListDNSRecords("dom-1") },
			want:  []DNSRecord{record},
		},
		{
			name:  "GetDNSRecord",
			calls: []apiCall{{Method: "GET", Path: "/v2/dns/dom-1/records", Response: `[{"id":"rec-0","name":"www"},` + netDNSRecordJSON + `]`}},
			run:   func(c *Client) (any, error) { return c.GetDNSRecord("dom-1", "rec-1") },
			want:  &record,
		},
		{
			name:  "UpdateDNSRecord",
			calls: []apiCall{{Method: "PUT", Path: "/v2/dns/dom-1/records/rec-1", Body: netDNSRecordConfigBody, Response: netDNSRecordJSON}},
			run: func(c *Client) (any, error) {
				return c.UpdateDNSRecord(&DNSRecord{ID: "rec-1", DNSDomainID: "dom-1"}, netDNSRecordConfig)
			},
			want: &record,
		},
		{
			name:  "DeleteDNSRecord",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/dns/dom-1/records/rec-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteDNSRecord(&DNSRecord{ID: "rec-1", DNSDomainID: "dom-1"}) },
			want:  netSuccess,
		},
	})
}

func TestGetDNSDomainNotFound(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/dns", Response: `[{"id":"dom-1","name":"www.example.com"}]`})
	if _, err := client.GetDNSDomain("example.com"); !errors.Is(err, ErrDNSDomainNotFound) {
		t.Errorf("got error %v, want %v", err, ErrDNSDomainNotFound)
	}
}

func TestGetDNSRecordNotFound(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/dns/dom-1/records", Response: `[{"id":"rec-10"}]`})
	if _, err := client.GetDNSRecord("dom-1", "rec-1"); !errors.Is(err, ErrDNSRecordNotFound) {
		t.Errorf("got error %v, want %v", err, ErrDNSRecordNotFound)
	}
}

func TestCreateDNSRecordRequiresDomainID(t *testing.T) {
	client := newTestClient(t)
	if _, err := client.CreateDNSRecord("", netDNSRecordConfig); err == nil {
		t.Error("got nil error")
	}
}

func TestDeleteDNSRecordRequiresIDs(t *testing.T) {
	tests := []struct {
		name   string
		record *DNSRecord
	}{
		{name: "no record ID", record: &DNSRecord{DNSDomainID: "dom-1"}},
		{name: "no domain ID", record: &DNSRecord{ID: "rec-1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t)
			if _, err := client.DeleteDNSRecord(tt.record); !errors.Is(err, IDisEmptyError) {
				t.Errorf("got error %v, want %v", err, IDisEmptyError)
			}
		})
	}
}

func TestFindDNSDomainMatching(t *testing.T) {
	list := apiCall{Method: "GET", Path: "/v2/dns", Response: netFindDNSDomainsJSON}
	runNetFindCases(t, list, func(c *Client, search string) (string, error) {
		d, err := c.FindDNSDomain(search)
		if err != nil {
			return "", err
		}
		return d.ID, nil
	}, netFindByIDOrName)
}
