package civogo

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	. "github.com/onsi/gomega"
)

func Test_AdvancedClientForTesting(t *testing.T) {
	g := NewGomegaWithT(t)

	serverValue := []ConfigAdvanceClientForTesting{
		{
			Method: "GET",
			Value: []ValueAdvanceClientForTesting{
				{
					RequestBody: "",
					URL:         "/v2/dns",
					ResponseBody: `[
						{"id": "12345", "account_id": "1", "name": "example.com"},
						{"id": "12346", "account_id": "1", "name": "example.net"}
						]`,
				},
				{
					RequestBody:  "",
					URL:          "/v2/dns/12345/records",
					ResponseBody: `[{"id": "1", "domain_id":"12345", "account_id": "1", "name": "txt", "type": "A", "value": "target", "ttl": 600}]`,
				},
			},
		},
	}

	client, server, _ := NewAdvancedClientForTesting(serverValue)
	defer server.Close()
	g.Expect(client.UserAgent).To(Equal("civogo/dev"))

	// Update the UserAgent
	clientAgent := &Component{
		ID:      "b4f0e794-1340-4e73-a0c1-09b020adf7ee",
		Name:    "civogo",
		Version: "test",
	}

	client.SetUserAgent(clientAgent)
	g.Expect(client.UserAgent).To(Equal("civogo/test-b4f0e794-1340-4e73-a0c1-09b020adf7ee civogo/dev"))

	// Check the records for the domain
	records, err := client.ListDNSRecords("12345")
	g.Expect(err).To(BeNil())
	g.Expect(len(records)).To(Equal(1))

	// Check the doamins
	domains, err := client.ListDNSDomains()
	g.Expect(err).To(BeNil())
	g.Expect(len(domains)).To(Equal(2))

}

func TestSendRequestRejectsUnparseableURL(t *testing.T) {
	client, server, err := NewClientForTesting(map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	send := map[string]func(string) ([]byte, error){
		"GET":    client.SendGetRequest,
		"DELETE": client.SendDeleteRequest,
		"POST":   func(u string) ([]byte, error) { return client.SendPostRequest(u, nil) },
		"PUT":    func(u string) ([]byte, error) { return client.SendPutRequest(u, nil) },
		"PATCH":  func(u string) ([]byte, error) { return client.SendPatchRequest(u, nil) },
	}

	for method, fn := range send {
		for _, path := range []string{"/v2/instances/bad\x7f", "/v2/instances/%zz"} {
			if _, err := fn(path); err == nil {
				t.Errorf("%s %q: expected an error", method, path)
			}
		}
	}
}

// recordingClient returns a client whose test server responds with body and
// records the last request URL it received.
func recordingClient(t *testing.T, body string) (*Client, *url.URL) {
	t.Helper()
	received := &url.URL{}
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		*received = *req.URL
		rw.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	client, err := NewClientForTestingWithServer(server)
	if err != nil {
		t.Fatal(err)
	}
	return client, received
}

func assertRegion(t *testing.T, got *url.URL, want string) {
	t.Helper()
	if regions := got.Query()["region"]; len(regions) != 1 || regions[0] != want {
		t.Errorf("region query = %q, want [%q]", regions, want)
	}
}

func TestRequestPathEscapesIDs(t *testing.T) {
	tests := []struct {
		id   string
		want string
	}{
		{id: "abc?region=fra1", want: "/v2/instances/abc%3Fregion=fra1"},
		{id: "%2E%2E", want: "/v2/instances/%252E%252E"},
		{id: "abc#fragment", want: "/v2/instances/abc%23fragment"},
		{id: "bad\x7f", want: "/v2/instances/bad%7F"},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			client, received := recordingClient(t, `{}`)

			if _, err := client.GetInstance(tt.id); err != nil {
				t.Fatal(err)
			}
			if got := received.EscapedPath(); got != tt.want {
				t.Errorf("path = %q, want %q", got, tt.want)
			}
			assertRegion(t, received, client.Region)
		})
	}
}

func TestRequestPathKeepsIPv6Address(t *testing.T) {
	client, received := recordingClient(t, `{}`)

	if _, err := client.MovePublicIPToInstance("abc", "2001:db8::1"); err != nil {
		t.Fatal(err)
	}
	if got, want := received.EscapedPath(), "/v2/instances/abc/ip/2001:db8::1"; got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
}

func TestRequestPathRejectsValuesThatChangeTheResource(t *testing.T) {
	client, received := recordingClient(t, `{}`)

	for _, id := range []string{"", ".", "..", "a/b", "../volumes/abc", "abc/../../networks"} {
		if _, err := client.GetVolumeSnapshotByVolumeID(id, "abc"); err == nil {
			t.Errorf("GetVolumeSnapshotByVolumeID(%q) expected an error", id)
		}
	}
	if received.Path != "" {
		t.Errorf("unexpected request to %q", received.Path)
	}
}

func TestSendRequestRejectsPathsThatChangeOnDecoding(t *testing.T) {
	client, received := recordingClient(t, `{}`)

	for _, path := range []string{
		"/v2/instances/",
		"/v2//instances",
		"/v2/instances/.",
		"/v2/instances/%2e%2e",
		"/v2/instances/abc%2F..%2F..%2Fnetworks",
		"//../v2/networks",
		"https://example.com/v2/networks",
	} {
		if _, err := client.SendGetRequest(path); err == nil {
			t.Errorf("SendGetRequest(%q) expected an error", path)
		}
	}
	if received.Path != "" {
		t.Errorf("unexpected request to %q", received.Path)
	}
}

func TestSendRequestAllowsEscapedValues(t *testing.T) {
	client, received := recordingClient(t, `{}`)

	if _, err := client.SendGetRequest("/v2/instances/a%3Fb%25c?page=1"); err != nil {
		t.Fatal(err)
	}
	if received.EscapedPath() != "/v2/instances/a%3Fb%25c" {
		t.Errorf("got path %q", received.EscapedPath())
	}
}

func TestGetInstanceVncEncodesDuration(t *testing.T) {
	client, received := recordingClient(t, `{}`)

	if _, err := client.GetInstanceVnc("abc", "30m&region=fra1"); err != nil {
		t.Fatal(err)
	}
	if got := received.Query().Get("duration"); got != "30m&region=fra1" {
		t.Errorf("duration = %q, want %q", got, "30m&region=fra1")
	}
	assertRegion(t, received, client.Region)
}

func TestListChargesEncodesTimes(t *testing.T) {
	client, received := recordingClient(t, `[]`)
	zone := time.FixedZone("", 3600)
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, zone)
	to := time.Date(2026, 2, 1, 0, 0, 0, 0, zone)

	if _, err := client.ListCharges(from, to); err != nil {
		t.Fatal(err)
	}
	if got := received.Query().Get("from"); got != from.Format(time.RFC3339) {
		t.Errorf("from = %q, want %q", got, from.Format(time.RFC3339))
	}
	if got := received.Query().Get("to"); got != to.Format(time.RFC3339) {
		t.Errorf("to = %q, want %q", got, to.Format(time.RFC3339))
	}
}
