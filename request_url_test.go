package civogo

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// callerValues are passed, one per run, as every string argument and string
// field. Each would change the request's meaning if it reached the URL
// unescaped: "/" adds a path segment, "?" starts a query, "&" and "=" add
// query parameters, "#" cuts the URL short, and ".." climbs out of the
// resource's path.
var callerValues = []string{"s/t?u=v&w#x", ".", ".."}

// requestURLExclusions lists the Client methods the sweep does not call,
// with the reason for each.
var requestURLExclusions = map[string]string{
	"SendGetRequest":       "takes a ready-made request URL by design",
	"SendPostRequest":      "takes a ready-made request URL by design",
	"SendPutRequest":       "takes a ready-made request URL by design",
	"SendPatchRequest":     "takes a ready-made request URL by design",
	"SendDeleteRequest":    "takes a ready-made request URL by design",
	"DecodeSimpleResponse": "sends no request",
	"SetUserAgent":         "sends no request",
}

// requestRecorder is an API stub that records the request URI of every
// request it receives and answers each with an empty JSON object.
type requestRecorder struct {
	mu   sync.Mutex
	uris []string
}

func (r *requestRecorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	r.uris = append(r.uris, req.RequestURI)
	r.mu.Unlock()
	w.Write([]byte(`{}`))
}

func (r *requestRecorder) take() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	uris := r.uris
	r.uris = nil
	return uris
}

// TestRequestURLsKeepCallerValuesIntact calls every Client method with each
// of callerValues in every string argument and string field, and checks that
// no request URI it sends has the value split across path segments, spilled
// into extra query parameters or turned into a dot segment. Every method must
// send a request, except that it may refuse a dot segment with an error.
func TestRequestURLsKeepCallerValuesIntact(t *testing.T) {
	for _, value := range callerValues {
		t.Run(value, func(t *testing.T) {
			sweepClientMethods(t, value)
		})
	}
}

func sweepClientMethods(t *testing.T, value string) {
	recorder := &requestRecorder{}
	server := httptest.NewServer(recorder)
	defer server.Close()

	client, err := NewClientForTestingWithServer(server)
	if err != nil {
		t.Fatal(err)
	}
	client.httpClient.Timeout = 5 * time.Second
	client.Region = value

	// url.PathEscape leaves "." and ".." as they are, so the client refuses
	// them instead of escaping them.
	refusable := value == "." || value == ".."

	clientType := reflect.TypeOf(client)
	for i := 0; i < clientType.NumMethod(); i++ {
		method := clientType.Method(i)
		if _, excluded := requestURLExclusions[method.Name]; excluded {
			continue
		}

		t.Run(method.Name, func(t *testing.T) {
			args := []reflect.Value{reflect.ValueOf(client)}
			for j := 1; j < method.Type.NumIn(); j++ {
				in := method.Type.In(j)
				if method.Type.IsVariadic() && j == method.Type.NumIn()-1 {
					in = in.Elem()
				}
				args = append(args, callerArgument(in, value))
			}

			var results []reflect.Value
			panicked := false
			func() {
				defer func() {
					if p := recover(); p != nil {
						panicked = true
						t.Errorf("panicked: %v", p)
					}
				}()
				results = method.Func.Call(args)
			}()

			uris := recorder.take()
			refused := refusable && returnedError(results)
			if len(uris) == 0 && !panicked && !refused {
				t.Errorf("sent no request, so the sweep checked nothing; returned %v", results)
			}
			for _, uri := range uris {
				checkRequestURI(t, uri, value)
			}
		})
	}
}

// returnedError reports whether a method's results end in a non-nil error.
func returnedError(results []reflect.Value) bool {
	if len(results) == 0 {
		return false
	}
	err, ok := results[len(results)-1].Interface().(error)
	return ok && err != nil
}

// checkRequestURI fails the test if uri has a dot segment, or if any of its
// path segments, query keys or query values is a fragment of value.
func checkRequestURI(t *testing.T, uri, value string) {
	t.Helper()

	path, rawQuery, _ := strings.Cut(uri, "?")
	for _, segment := range strings.Split(path, "/") {
		if segment == "." || segment == ".." {
			t.Errorf("request %q has a dot segment", uri)
		}
		unescaped, err := url.PathUnescape(segment)
		if err != nil {
			t.Errorf("request %q has an unparseable path segment %q: %v", uri, segment, err)
			continue
		}
		if isFragment(unescaped, value) {
			t.Errorf("request %q splits the caller's value across path segments", uri)
		}
	}

	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		t.Errorf("request %q has an unparseable query: %v", uri, err)
		return
	}
	for key, values := range query {
		for _, s := range append(values, key) {
			if isFragment(s, value) {
				t.Errorf("request %q splits the caller's value across query parameters", uri)
			}
		}
	}
}

// isFragment reports whether s is part of value but not all of it.
func isFragment(s, value string) bool {
	return s != "" && s != value && strings.Contains(value, s)
}

// callerArgument returns a value of type typ with value in every string it
// contains.
func callerArgument(typ reflect.Type, value string) reflect.Value {
	v := reflect.New(typ).Elem()
	fillStrings(v, value, 0)
	return v
}

func fillStrings(v reflect.Value, value string, depth int) {
	if depth > 4 || !v.CanSet() {
		return
	}

	switch v.Kind() {
	case reflect.String:
		v.SetString(value)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(1)
	case reflect.Struct:
		if v.Type() == reflect.TypeOf(time.Time{}) {
			v.Set(reflect.ValueOf(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)))
			return
		}
		for i := 0; i < v.NumField(); i++ {
			fillStrings(v.Field(i), value, depth+1)
		}
	case reflect.Pointer:
		elem := reflect.New(v.Type().Elem())
		fillStrings(elem.Elem(), value, depth+1)
		v.Set(elem)
	case reflect.Slice:
		slice := reflect.MakeSlice(v.Type(), 1, 1)
		fillStrings(slice.Index(0), value, depth+1)
		v.Set(slice)
	}
}
