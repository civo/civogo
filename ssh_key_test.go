package civogo

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestNewSSHKey(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/sshkeys": `{
		  "result": "success",
		  "id": "730c960f-a51f-44e5-9c21-bd135d015d12"
		}`,
	})
	defer server.Close()
	got, err := client.NewSSHKey("test", "730c960f-a51f-44e5-9c21-bd135d015d12")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success", ID: "730c960f-a51f-44e5-9c21-bd135d015d12"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestListSSHKeys(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/sshkeys": `[
			{"id": "12345", "name": "RSA Key", "fingerprint": "SHA256:SS4+2d7Zl1Pt5Bc9af9NubyA0yI+fdopOUlEhUoEna0", "public_key": "ssh-rsa AAAA", "created_at": "2018-01-01T00:00:00Z"},
			{"id": "33567", "name": "RSA Key", "fingerprint": "SHA256:SS4+87asdf795Bc9af9NubyA0yI+fdopOUlEhUoEna0", "public_key": "ssh-rsa AABB", "created_at": "2018-01-01T00:00:00Z"}]`,
	})
	defer server.Close()

	got, err := client.ListSSHKeys()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got[0].ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got[0].ID)
	}
	if got[0].PublicKey != "ssh-rsa AAAA" {
		t.Errorf("Expected %s, got %s", "ssh-rsa AAAA", got[0].PublicKey)
	}
}

func TestFindSSHKey(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/sshkeys": `[
			{"id": "12345", "name": "RSA Key", "fingerprint": "SHA256:SS4+2d7Zl1Pt5Bc9af9NubyA0yI+fdopOUlEhUoEna0" },
			{"id": "233567", "name": "Test", "fingerprint": "SHA256:SS4+87asdf795Bc9af9NubyA0yI+fdopOUlEhUoEna0" }]`,
	})
	defer server.Close()

	got, _ := client.FindSSHKey("34")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindSSHKey("RSA")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	_, err := client.FindSSHKey("23")
	if err.Error() != "MultipleMatchesError: unable to find 23 because there were multiple matches" {
		t.Errorf("Expected %s, got %s", "unable to find 23 because there were multiple matches", err.Error())
	}

	_, err = client.FindSSHKey("missing")
	if err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected %s, got %s", "unable to find missing, zero matches", err.Error())
	}
}

const netSSHKeyJSON = `{"id":"key-1","name":"laptop","fingerprint":"SHA256:abc","public_key":"ssh-ed25519 AAAA","created_at":"2024-01-02T03:04:05Z"}`

var netSSHKey = SSHKey{
	ID:          "key-1",
	Name:        "laptop",
	Fingerprint: "SHA256:abc",
	PublicKey:   "ssh-ed25519 AAAA",
	CreatedAt:   time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
}

const netFindSSHKeysJSON = `[
	{"id":"net-aaa111","name":"web-frontend"},
	{"id":"net-bbb222","name":"web"},
	{"id":"net-ccc333","name":"db"},
	{"id":"net-ddd444","name":"web-backend"}
]`

func TestSSHKeyRequests(t *testing.T) {
	key := netSSHKey
	runNetCases(t, []netCase{
		{
			name:  "NewSSHKey",
			calls: []apiCall{{Method: "POST", Path: "/v2/sshkeys", Body: `{"name":"laptop","public_key":"ssh-ed25519 AAAA"}`, Response: `{"id":"key-1","result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.NewSSHKey("laptop", "ssh-ed25519 AAAA") },
			want:  &SimpleResponse{ID: "key-1", Result: "success"},
		},
		{
			name:  "UpdateSSHKey",
			calls: []apiCall{{Method: "PUT", Path: "/v2/sshkeys/key-1", Body: `{"name":"laptop"}`, Response: netSSHKeyJSON}},
			run:   func(c *Client) (any, error) { return c.UpdateSSHKey("laptop", "key-1") },
			want:  &key,
		},
		{
			name:  "FindSSHKey",
			calls: []apiCall{{Method: "GET", Path: "/v2/sshkeys", Response: "[" + netSSHKeyJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.FindSSHKey("lap") },
			want:  &key,
		},
		{
			name:  "DeleteSSHKey",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/sshkeys/key-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteSSHKey("key-1") },
			want:  netSuccess,
		},
	})
}

func TestListSSHKeysRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/sshkeys", Response: "[" + netSSHKeyJSON + "]"})
	got, err := client.ListSSHKeys()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []SSHKey{netSSHKey}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}

func TestListSSHKeysErrors(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/sshkeys", Status: 500, Response: `{"status":500}`})
	if _, err := client.ListSSHKeys(); !errors.Is(err, InternalServerError) {
		t.Errorf("got error %v, want %v", err, InternalServerError)
	}

	client = newTestClient(t, apiCall{Method: "GET", Path: "/v2/sshkeys", Response: `{`})
	if _, err := client.ListSSHKeys(); err == nil {
		t.Error("got nil error for a malformed response")
	}
}

func TestFindSSHKeyMatching(t *testing.T) {
	list := apiCall{Method: "GET", Path: "/v2/sshkeys", Response: netFindSSHKeysJSON}
	runNetFindCases(t, list, func(c *Client, search string) (string, error) {
		k, err := c.FindSSHKey(search)
		if err != nil {
			return "", err
		}
		return k.ID, nil
	}, netFindByIDOrName)
}
