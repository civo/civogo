package civogo

import (
	"errors"
	"reflect"
	"testing"
)

func TestListVolumeTypes(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/volumetypes": `[{
			"name": "my-volume-type",
			"description": "a volume type",
			"enabled": true,
			"labels": ["label"]
		}]`,
	})
	defer server.Close()

	got, err := client.ListVolumeTypes()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := []VolumeType{{
		Name:        "my-volume-type",
		Description: "a volume type",
		Enabled:     true,
		Labels:      []string{"label"},
	}}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestListVolumeTypesRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/volumetypes",
		Response: `[{"name":"ms-xfs-2-replicas","description":"Two replicas","enabled":true,"labels":["default","xfs"]},{"name":"legacy","enabled":false}]`,
	})

	got, err := client.ListVolumeTypes()
	if err != nil {
		t.Fatal(err)
	}
	want := []VolumeType{
		{Name: "ms-xfs-2-replicas", Description: "Two replicas", Enabled: true, Labels: []string{"default", "xfs"}},
		{Name: "legacy"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListVolumeTypesErrors(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/volumetypes", Status: 500, Response: `{"status":500}`})
	if _, err := client.ListVolumeTypes(); !errors.Is(err, InternalServerError) {
		t.Errorf("got error %v, want %v", err, InternalServerError)
	}

	client = newTestClient(t, apiCall{Method: "GET", Path: "/v2/volumetypes", Response: `not json`})
	if _, err := client.ListVolumeTypes(); err == nil {
		t.Error("expected a decode error")
	}
}
