package civogo

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestHTTPErrorString(t *testing.T) {
	err := HTTPError{Code: 404, Status: "404 Not Found", Reason: `{"code":"not_found"}`}
	if got, want := err.Error(), `404: 404 Not Found, {"code":"not_found"}`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestNewClientWithURL(t *testing.T) {
	client, err := NewClientWithURL("my-key", "https://api.example.com", "LON1")
	if err != nil {
		t.Fatal(err)
	}
	if client.BaseURL.String() != "https://api.example.com" {
		t.Errorf("BaseURL = %q", client.BaseURL)
	}
	if client.APIKey != "my-key" || client.Region != "LON1" {
		t.Errorf("got APIKey %q, Region %q", client.APIKey, client.Region)
	}
	if !strings.HasPrefix(client.UserAgent, "civogo/") {
		t.Errorf("UserAgent = %q, want a civogo/ prefix", client.UserAgent)
	}
}

func TestNewClientWithURLErrors(t *testing.T) {
	if _, err := NewClientWithURL("", "https://api.example.com", "LON1"); !errors.Is(err, NoAPIKeySuppliedError) {
		t.Errorf("empty key: got %v, want NoAPIKeySuppliedError", err)
	}
	if _, err := NewClientWithURL("my-key", "http://[::1", "LON1"); err == nil {
		t.Error("invalid URL: expected an error")
	}
}

func TestNewClientUsesProductionAPI(t *testing.T) {
	client, err := NewClient("my-key", "NYC1")
	if err != nil {
		t.Fatal(err)
	}
	if client.BaseURL.String() != "https://api.civo.com" || client.Region != "NYC1" {
		t.Errorf("got BaseURL %q, Region %q", client.BaseURL, client.Region)
	}
}

func TestNewClientForTestingWithServerInvalidURL(t *testing.T) {
	if _, err := NewClientForTestingWithServer(&httptest.Server{URL: ":"}); err == nil {
		t.Error("expected an error for a server with an invalid URL")
	}
}

func TestSetUserAgent(t *testing.T) {
	tests := []struct {
		name      string
		component Component
		want      string
	}{
		{"without ID", Component{Name: "terraform", Version: "1.2.3"}, "terraform/1.2.3 civogo/test"},
		{"with ID", Component{ID: "abc", Name: "cli", Version: "2.0.0"}, "cli/2.0.0-abc civogo/test"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &Client{UserAgent: "civogo/test"}
			client.SetUserAgent(&tt.component)
			if client.UserAgent != tt.want {
				t.Errorf("got %q, want %q", client.UserAgent, tt.want)
			}
		})
	}
}

// recordedRequest is what the stub server in newRecordingClient saw.
type recordedRequest struct {
	method string
	path   string
	query  url.Values
	header http.Header
	body   string
}

// newRecordingClient returns a client whose server records the last request
// and answers every request with status and response.
func newRecordingClient(t *testing.T, status int, response string) (*Client, *recordedRequest) {
	t.Helper()
	got := &recordedRequest{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, _ := io.ReadAll(req.Body)
		*got = recordedRequest{
			method: req.Method,
			path:   req.URL.EscapedPath(),
			query:  req.URL.Query(),
			header: req.Header.Clone(),
			body:   string(body),
		}
		w.WriteHeader(status)
		if _, err := io.WriteString(w, response); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)

	client, err := NewClientForTestingWithServer(server)
	if err != nil {
		t.Fatal(err)
	}
	return client, got
}

func TestSendRequests(t *testing.T) {
	params := map[string]string{"name": "test"}
	tests := []struct {
		method string
		send   func(c *Client) ([]byte, error)
		body   string
	}{
		{"GET", func(c *Client) ([]byte, error) { return c.SendGetRequest("/v2/things") }, ""},
		{"POST", func(c *Client) ([]byte, error) { return c.SendPostRequest("/v2/things", params) }, `{"name":"test"}`},
		{"PUT", func(c *Client) ([]byte, error) { return c.SendPutRequest("/v2/things", params) }, `{"name":"test"}`},
		{"PATCH", func(c *Client) ([]byte, error) { return c.SendPatchRequest("/v2/things", params) }, `{"name":"test"}`},
		{"DELETE", func(c *Client) ([]byte, error) { return c.SendDeleteRequest("/v2/things") }, ""},
	}
	for _, tt := range tests {
		t.Run(tt.method, func(t *testing.T) {
			client, got := newRecordingClient(t, http.StatusOK, `{"result":"success"}`)
			client.UserAgent = "civogo/test"

			resp, err := tt.send(client)
			if err != nil {
				t.Fatal(err)
			}
			if string(resp) != `{"result":"success"}` {
				t.Errorf("got response %q", resp)
			}
			if client.LastJSONResponse != `{"result":"success"}` {
				t.Errorf("LastJSONResponse = %q", client.LastJSONResponse)
			}
			if got.method != tt.method || got.path != "/v2/things" {
				t.Errorf("got request %s %s, want %s /v2/things", got.method, got.path, tt.method)
			}
			if got.body != tt.body {
				t.Errorf("got body %q, want %q", got.body, tt.body)
			}
			if want := (url.Values{"region": {"TEST"}}); got.query.Encode() != want.Encode() {
				t.Errorf("got query %v, want %v", got.query, want)
			}
			wantHeaders := map[string]string{
				"Accept":        "application/json",
				"User-Agent":    "civogo/test",
				"Content-Type":  "application/json",
				"Authorization": "bearer TEST-API-KEY",
			}
			for name, want := range wantHeaders {
				if v := got.header.Get(name); v != want {
					t.Errorf("header %s = %q, want %q", name, v, want)
				}
			}
			if v := got.header.Get("Content-Encoding"); v != "" {
				t.Errorf("header Content-Encoding = %q for an uncompressed body", v)
			}
		})
	}
}

func TestSendRequestRegion(t *testing.T) {
	tests := []struct {
		name       string
		region     string
		requestURL string
		want       url.Values
	}{
		{"added from the client", "LON1", "/v2/things", url.Values{"region": {"LON1"}}},
		{"kept from the URL", "LON1", "/v2/things?region=NYC1&page=2", url.Values{"region": {"NYC1"}, "page": {"2"}}},
		{"lower-cased for v3alpha1", "LON1", "/v3alpha1/things", url.Values{"region": {"lon1"}}},
		{"omitted without a region", "", "/v2/things", url.Values{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, got := newRecordingClient(t, http.StatusOK, `{}`)
			client.Region = tt.region
			if _, err := client.SendGetRequest(tt.requestURL); err != nil {
				t.Fatal(err)
			}
			if got.query.Encode() != tt.want.Encode() {
				t.Errorf("got query %v, want %v", got.query, tt.want)
			}
		})
	}
}

func TestSendRequestHTTPError(t *testing.T) {
	for _, status := range []int{http.StatusMultipleChoices, http.StatusNotFound, http.StatusInternalServerError} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			body := `{"code":"database_network_not_found","reason":"no such network"}`
			client, _ := newRecordingClient(t, status, body)

			resp, err := client.SendGetRequest("/v2/networks/1")
			if resp != nil {
				t.Errorf("got response %q, want nil", resp)
			}
			var httpErr HTTPError
			if !errors.As(err, &httpErr) {
				t.Fatalf("got %T %v, want an HTTPError", err, err)
			}
			want := HTTPError{Code: status, Status: fmt.Sprintf("%d %s", status, http.StatusText(status)), Reason: body}
			if httpErr != want {
				t.Errorf("got %+v, want %+v", httpErr, want)
			}
			if client.LastJSONResponse != body {
				t.Errorf("LastJSONResponse = %q, want %q", client.LastJSONResponse, body)
			}
		})
	}
}

func TestSendRequestConnectionFailure(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	client, err := NewClientForTestingWithServer(server)
	if err != nil {
		t.Fatal(err)
	}
	server.Close()

	_, err = client.SendGetRequest("/v2/ping")
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		t.Fatalf("got %T %v, want a *url.Error", err, err)
	}
	if !errors.Is(decodeError(err), TimeoutError) {
		t.Errorf("decodeError(%v) = %v, want TimeoutError", err, decodeError(err))
	}
}

func TestDecodeSimpleResponseFields(t *testing.T) {
	client := &Client{}
	got, err := client.DecodeSimpleResponse([]byte(`{"id":"1","result":"failed","code":"c","reason":"r","details":"d"}`))
	if err != nil {
		t.Fatal(err)
	}
	want := SimpleResponse{ID: "1", Result: "failed", ErrorCode: "c", ErrorReason: "r", ErrorDetails: "d"}
	if *got != want {
		t.Errorf("got %+v, want %+v", *got, want)
	}
	if _, err := client.DecodeSimpleResponse([]byte(`{`)); err == nil {
		t.Error("expected an error for a malformed body")
	}
}

// methodErrorCase is one client method and the request it sends, for
// checkMethodErrors.
type methodErrorCase struct {
	name string
	call apiCall
	run  func(c *Client) error
	// noBody marks methods that ignore the response body, so only the
	// API error case applies.
	noBody bool
}

// checkMethodErrors runs each case against an API error, which must surface
// as InternalServerError, and against a 200 whose body is not JSON, which
// must fail to decode.
func checkMethodErrors(t *testing.T, cases []methodErrorCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name+"/api error", func(t *testing.T) {
			call := tc.call
			call.Status = http.StatusInternalServerError
			call.Response = `{"status":500,"error":"Internal Server Error"}`
			if err := tc.run(newTestClient(t, call)); !errors.Is(err, InternalServerError) {
				t.Errorf("got %v, want InternalServerError", err)
			}
		})
		if tc.noBody {
			continue
		}
		t.Run(tc.name+"/malformed body", func(t *testing.T) {
			call := tc.call
			call.Response = `not json`
			if err := tc.run(newTestClient(t, call)); err == nil {
				t.Error("expected a decode error")
			}
		})
	}
}

func TestSendRequestKeepsHTTPClientTransport(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	client, err := NewClientForTestingWithServer(server)
	if err != nil {
		t.Fatal(err)
	}
	transport := client.httpClient.Transport

	if _, err := client.SendGetRequest("/v2/things"); err != nil {
		t.Fatal(err)
	}

	if client.httpClient.Transport != transport {
		t.Error("sending a request replaced the HTTP client's transport")
	}
}

type wrappedTransport struct{ http.RoundTripper }

func TestNewClientWithURLTransport(t *testing.T) {
	tests := []struct {
		name             string
		defaultTransport http.RoundTripper
	}{
		{"default transport", http.DefaultTransport},
		{"wrapped default transport", wrappedTransport{http.DefaultTransport}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := http.DefaultTransport
			http.DefaultTransport = tc.defaultTransport
			t.Cleanup(func() { http.DefaultTransport = original })

			client, err := NewClientWithURL("key", "https://api.example.com", "LON1")
			if err != nil {
				t.Fatal(err)
			}
			transport, ok := client.httpClient.Transport.(*http.Transport)
			if !ok {
				t.Fatalf("got transport %T, want *http.Transport", client.httpClient.Transport)
			}
			if transport == original {
				t.Error("the client shares http.DefaultTransport instead of its own copy")
			}
			if transport.Proxy == nil {
				t.Error("the transport does not read the proxy from the environment")
			}
			if transport.DialContext == nil || transport.IdleConnTimeout == 0 || transport.TLSHandshakeTimeout == 0 {
				t.Errorf("got DialContext set %v, IdleConnTimeout %v, TLSHandshakeTimeout %v, want all set",
					transport.DialContext != nil, transport.IdleConnTimeout, transport.TLSHandshakeTimeout)
			}
		})
	}
}

func TestClientForTestingReportsEachUnmatchedRequest(t *testing.T) {
	const unmatched = `{"result": "failed to find a matching request"}`

	client, server, err := NewClientForTesting(map[string]string{"/v2/matched": `{"result":"success"}`})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	if _, err := client.SendGetRequest("/v2/matched"); err != nil {
		t.Fatal(err)
	}
	if resp, _ := client.SendGetRequest("/v2/other"); string(resp) != unmatched {
		t.Errorf("NewClientForTesting: unmatched request after a match got %q, want %q", resp, unmatched)
	}

	advanced, advancedServer, err := NewAdvancedClientForTesting([]ConfigAdvanceClientForTesting{
		{Method: "GET", Value: []ValueAdvanceClientForTesting{{URL: "/v2/matched", ResponseBody: `{"result":"success"}`}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer advancedServer.Close()
	if _, err := advanced.SendGetRequest("/v2/matched"); err != nil {
		t.Fatal(err)
	}
	if resp, _ := advanced.SendGetRequest("/v2/other"); string(resp) != unmatched {
		t.Errorf("NewAdvancedClientForTesting: unmatched request after a match got %q, want %q", resp, unmatched)
	}
}
