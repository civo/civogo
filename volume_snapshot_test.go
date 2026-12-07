package civogo

import (
	"net/url"
	"reflect"
	"testing"
)

func TestListVolumeSnapshots(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/snapshots?region=TEST&resource_type=volume": `[{
			"name": "test-snapshot",
			"snapshot_id": "12345",
			"snapshot_description": "snapshot for test",
			"volume_id": "12345",
			"source_volume_name": "test-volume",
			"instance_id": "ins1234",
			"restore_size": 20,
			"state": "Ready",
			"creation_time": "2020-01-01T00:00:00Z"
		}]`,
	})
	defer server.Close()

	got, err := client.ListVolumeSnapshots()

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := []VolumeSnapshot{
		{
			Name:                "test-snapshot",
			SnapshotID:          "12345",
			SnapshotDescription: "snapshot for test",
			VolumeID:            "12345",
			SourceVolumeName:    "test-volume",
			InstanceID:          "ins1234",
			RestoreSize:         20,
			State:               "Ready",
			CreationTime:        "2020-01-01T00:00:00Z",
		},
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestGetVolumeSnapshot(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/snapshots/snapshot-uuid?region=TEST&resource_type=volume": `{
			"name": "test-snapshot",
			"snapshot_id": "snapshot-uuid",
			"snapshot_description": "snapshot for testing",
			"volume_id": "12345",
			"source_volume_name": "test-volume",
			"instance_id": "ins1234",
			"restore_size": 20,
			"state": "Ready",
			"creation_time": "2020-01-01T00:00:00Z"
		}`,
	})
	defer server.Close()
	got, err := client.GetVolumeSnapshot("snapshot-uuid")

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &VolumeSnapshot{
		Name:                "test-snapshot",
		SnapshotID:          "snapshot-uuid",
		SnapshotDescription: "snapshot for testing",
		VolumeID:            "12345",
		SourceVolumeName:    "test-volume",
		InstanceID:          "ins1234",
		RestoreSize:         20,
		State:               "Ready",
		CreationTime:        "2020-01-01T00:00:00Z",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteVolumeSnapshot(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/snapshots/12346?region=TEST&resource_type=volume": `{"result": "success"}`,
	})
	defer server.Close()
	got, err := client.DeleteVolumeSnapshot("12346")

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

// volumeSnapshotQuery is the query every /v2/snapshots request for a volume
// snapshot carries.
var volumeSnapshotQuery = url.Values{"resource_type": {"volume"}}

func TestVolumeSnapshotRequests(t *testing.T) {
	t.Run("list", func(t *testing.T) {
		client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/snapshots", Query: volumeSnapshotQuery, Response: "[" + volumeSnapshotJSON + "]"})
		got, err := client.ListVolumeSnapshots()
		if err != nil {
			t.Fatal(err)
		}
		if want := []VolumeSnapshot{volumeSnapshotWant}; !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})
	t.Run("get", func(t *testing.T) {
		client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/snapshots/snap-1", Query: volumeSnapshotQuery, Response: volumeSnapshotJSON})
		got, err := client.GetVolumeSnapshot("snap-1")
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(*got, volumeSnapshotWant) {
			t.Errorf("got %+v, want %+v", *got, volumeSnapshotWant)
		}
	})
	t.Run("delete", func(t *testing.T) {
		client := newTestClient(t, apiCall{Method: "DELETE", Path: "/v2/snapshots/snap-1", Query: volumeSnapshotQuery, Response: `{"result":"success"}`})
		got, err := client.DeleteVolumeSnapshot("snap-1")
		if err != nil {
			t.Fatal(err)
		}
		if got.Result != ResultSuccess {
			t.Errorf("got result %q, want %q", got.Result, ResultSuccess)
		}
	})
}

func TestVolumeSnapshotFailures(t *testing.T) {
	assertCallFailures(t, internalErrorV2Body, InternalServerError, []failingCall{
		{
			name: "ListVolumeSnapshots",
			call: apiCall{Method: "GET", Path: "/v2/snapshots", Query: volumeSnapshotQuery},
			run:  func(c *Client) error { _, err := c.ListVolumeSnapshots(); return err },
		},
		{
			name: "GetVolumeSnapshot",
			call: apiCall{Method: "GET", Path: "/v2/snapshots/snap-1", Query: volumeSnapshotQuery},
			run:  func(c *Client) error { _, err := c.GetVolumeSnapshot("snap-1"); return err },
		},
		{
			name: "DeleteVolumeSnapshot",
			call: apiCall{Method: "DELETE", Path: "/v2/snapshots/snap-1", Query: volumeSnapshotQuery},
			run:  func(c *Client) error { _, err := c.DeleteVolumeSnapshot("snap-1"); return err },
		},
	})
}
