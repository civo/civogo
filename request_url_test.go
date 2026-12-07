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
var callerValues = []string{"s/t?u=v&w#x", ".."}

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
// into extra query parameters or turned into a dot segment.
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

			func() {
				defer func() {
					if p := recover(); p != nil {
						t.Errorf("panicked: %v", p)
					}
				}()
				method.Func.Call(args)
			}()

			for _, uri := range recorder.take() {
				checkRequestURI(t, uri)
			}
		})
	}
}

// checkRequestURI fails the test if a caller value reached uri without being
// escaped.
func checkRequestURI(t *testing.T, uri string) {
	t.Helper()

	path, rawQuery, _ := strings.Cut(uri, "?")
	if strings.Contains(path, "s/t") {
		t.Errorf("request %q splits the caller's value across path segments", uri)
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == "." || segment == ".." {
			t.Errorf("request %q has a dot segment", uri)
		}
	}

	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		t.Errorf("request %q has an unparseable query: %v", uri, err)
		return
	}
	for _, key := range []string{"u", "w"} {
		if query.Has(key) {
			t.Errorf("request %q adds a %q query parameter from the caller's value", uri, key)
		}
	}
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
