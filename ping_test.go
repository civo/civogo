package civogo

import (
	"errors"
	"testing"
)

func TestPingRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/ping", Response: `{"result":"pong"}`})
	if err := client.Ping(); err != nil {
		t.Fatal(err)
	}
}

func TestPingErrors(t *testing.T) {
	checkMethodErrors(t, []methodErrorCase{{
		name:   "Ping",
		call:   apiCall{Method: "GET", Path: "/v2/ping"},
		run:    func(c *Client) error { return c.Ping() },
		noBody: true,
	}})

	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/ping", Status: 401, Response: `{"code":"authentication_failed","reason":"bad key"}`})
	if err := client.Ping(); !errors.Is(err, AuthenticationFailedError) {
		t.Errorf("got %v, want AuthenticationFailedError", err)
	}
}
