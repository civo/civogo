package civogo

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sync"
	"testing"
)

// apiCall is one request a test expects the client to send, and the
// response the stub API gives it.
type apiCall struct {
	Method string
	// Path is compared with the request's escaped path.
	Path string
	// Query is compared with the request's query. The region parameter the
	// client adds to every request is ignored unless Query sets it.
	Query url.Values
	// Body is the expected JSON request body, compared semantically. Leave
	// it empty for a request without a body.
	Body string

	// Status defaults to 200.
	Status   int
	Response string
}

// newTestClient returns a Client whose API expects exactly calls, in order,
// and fails t on any other request or on calls left unmade.
func newTestClient(t *testing.T, calls ...apiCall) *Client {
	t.Helper()

	var (
		mu   sync.Mutex
		next int
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		if next >= len(calls) {
			t.Errorf("unexpected request %s %s", req.Method, req.URL.RequestURI())
			w.WriteHeader(http.StatusTeapot)
			return
		}
		call := calls[next]
		next++

		checkAPICall(t, call, req)

		status := call.Status
		if status == 0 {
			status = http.StatusOK
		}
		w.WriteHeader(status)
		if _, err := io.WriteString(w, call.Response); err != nil {
			t.Errorf("writing response: %v", err)
		}
	}))
	t.Cleanup(func() {
		server.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, call := range calls[next:] {
			t.Errorf("expected request %s %s was not made", call.Method, call.Path)
		}
	})

	client, err := NewClientForTestingWithServer(server)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func checkAPICall(t *testing.T, call apiCall, req *http.Request) {
	t.Helper()

	if req.Method != call.Method || req.URL.EscapedPath() != call.Path {
		t.Errorf("got request %s %s, want %s %s", req.Method, req.URL.EscapedPath(), call.Method, call.Path)
	}

	query := req.URL.Query()
	want := call.Query
	if want == nil {
		want = url.Values{}
	}
	if _, ok := want["region"]; !ok {
		query.Del("region")
	}
	if !reflect.DeepEqual(query, want) {
		t.Errorf("%s %s: got query %v, want %v", call.Method, call.Path, query, want)
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		t.Errorf("%s %s: reading body: %v", call.Method, call.Path, err)
		return
	}
	if !jsonEqual(body, []byte(call.Body)) {
		t.Errorf("%s %s: got body %s, want %s", call.Method, call.Path, body, call.Body)
	}
}

// jsonEqual reports whether a and b hold the same JSON value, treating an
// empty body, null and {} alike, as the client sends them interchangeably
// for requests without parameters.
func jsonEqual(a, b []byte) bool {
	return reflect.DeepEqual(decodeJSON(a), decodeJSON(b))
}

func decodeJSON(data []byte) any {
	if len(data) == 0 {
		return nil
	}
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return string(data)
	}
	if m, ok := v.(map[string]any); ok && len(m) == 0 {
		return nil
	}
	return v
}
