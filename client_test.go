package civogo

import (
	"testing"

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
