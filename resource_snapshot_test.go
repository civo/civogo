package civogo

import (
	"reflect"
	"testing"
	"time"
)

func TestListResourceSnapshots(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/resourcesnapshots": `[
			{
				"id": "12345",
				"name": "test-snapshot",
				"description": "Test snapshot",
				"resource_type": "instance",
				"created_at": "2023-01-01T12:00:00Z",
				"instance": {
					"id": "inst-12345",
					"name": "test-instance",
					"description": "Test instance",
					"status": {"state": "available"},
					"created_at": "2023-01-01T12:00:00Z"
				}
			}
		]`,
	})
	defer server.Close()

	got, err := client.ListResourceSnapshots()

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(got) != 1 {
		t.Errorf("Expected 1 snapshot, got %d", len(got))
	}

	if got[0].ID != "12345" {
		t.Errorf("Expected ID 12345, got %s", got[0].ID)
	}
}

func TestGetResourceSnapshot(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/resourcesnapshots/12345": `{
			"id": "12345",
			"name": "test-snapshot",
			"description": "Test snapshot",
			"resource_type": "instance",
			"created_at": "2023-01-01T12:00:00Z"
		}`,
	})
	defer server.Close()

	got, err := client.GetResourceSnapshot("12345")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	expectedTime, _ := time.Parse(time.RFC3339, "2023-01-01T12:00:00Z")
	expected := &ResourceSnapshot{
		ID:           "12345",
		Name:         "test-snapshot",
		Description:  "Test snapshot",
		ResourceType: "instance",
		CreatedAt:    expectedTime,
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestUpdateResourceSnapshot(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/resourcesnapshots/12345": `{
			"id": "12345",
			"name": "updated-snapshot",
			"description": "Updated description",
			"resource_type": "instance",
			"created_at": "2023-01-01T12:00:00Z"
		}`,
	})
	defer server.Close()

	req := &UpdateResourceSnapshotRequest{
		Name:        "updated-snapshot",
		Description: "Updated description",
	}

	got, err := client.UpdateResourceSnapshot("12345", req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if got.Name != "updated-snapshot" {
		t.Errorf("Expected name 'updated-snapshot', got %s", got.Name)
	}
}

func TestDeleteResourceSnapshot(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/resourcesnapshots/12345": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteResourceSnapshot("12345")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if got.Result != "success" {
		t.Errorf("Expected result 'success', got %s", got.Result)
	}
}

func TestRestoreResourceSnapshot(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/resourcesnapshots/12345/restore": `{
			"resource_type": "instance",
			"instance": {
				"id": "restore-op-67890",
				"name": "restored-snapshot-op-name",
				"hostname": "restored-instance",
				"description": "Restored snapshot",
				"from_snapshot": "12345",
				"private_ipv4": "10.0.0.5",
				"overwrite_existing": false,
				"status": {
					"state": "in_progress"
				},
				"created_at": "2023-01-01T12:00:00Z",
				"completed_at": null
			}
		}`,
	})
	defer server.Close()

	req := &RestoreResourceSnapshotRequest{
		Instance: &RestoreInstanceSnapshotRequest{
			Description:    "Restored snapshot",
			Hostname:       "restored-instance",
			IncludeVolumes: true,
		},
	}

	got, err := client.RestoreResourceSnapshot("12345", req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if got.Instance == nil {
		t.Fatalf("Expected Instance to be non-nil")
	}

	// Check a few fields from the new response structure
	if got.ResourceType != "instance" {
		t.Errorf("Expected ResourceType 'instance', got %s", got.ResourceType)
	}
	if got.Instance.Name != "restored-snapshot-op-name" {
		t.Errorf("Expected Instance.Name 'restored-snapshot-op-name', got %s", got.Instance.Name)
	}
	if got.Instance.Hostname != "restored-instance" {
		t.Errorf("Expected Instance.Hostname 'restored-instance', got %s", got.Instance.Hostname)
	}
	if got.Instance.FromSnapshot != "12345" {
		t.Errorf("Expected Instance.FromSnapshot '12345', got %s", got.Instance.FromSnapshot)
	}
}

const netResourceSnapshotJSON = `{
	"id": "rs-1",
	"name": "nightly",
	"description": "before upgrade",
	"resource_type": "instance",
	"created_at": "2024-01-02T03:04:05Z",
	"instance": {
		"id": "snap-1",
		"name": "nightly",
		"description": "before upgrade",
		"included_volumes": ["vol-1"],
		"status": {"state": "ready", "volumes": [{"id": "vol-1", "state": "ready"}]},
		"created_at": "2024-01-02T03:04:05Z"
	}
}`

func netResourceSnapshot() *ResourceSnapshot {
	created := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	info := &InstanceSnapshotInfo{
		ID:              "snap-1",
		Name:            "nightly",
		Description:     "before upgrade",
		IncludedVolumes: []string{"vol-1"},
		CreatedAt:       created,
	}
	info.Status.State = "ready"
	info.Status.Volumes = []VolumeStatus{{ID: "vol-1", State: "ready"}}
	return &ResourceSnapshot{
		ID:           "rs-1",
		Name:         "nightly",
		Description:  "before upgrade",
		ResourceType: "instance",
		CreatedAt:    created,
		Instance:     info,
	}
}

func TestResourceSnapshotRequests(t *testing.T) {
	restore := &InstanceRestoreInfo{
		ID:           "restore-1",
		Name:         "restored",
		Hostname:     "web-2",
		Description:  "rollback",
		FromSnapshot: "rs-1",
		PrivateIPv4:  "10.0.0.5",
		CreatedAt:    time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
	}
	restore.Status.State = "in_progress"

	runNetCases(t, []netCase{
		{
			name:  "ListResourceSnapshots",
			calls: []apiCall{{Method: "GET", Path: "/v2/resourcesnapshots", Response: "[" + netResourceSnapshotJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.ListResourceSnapshots() },
			want:  []ResourceSnapshot{*netResourceSnapshot()},
		},
		{
			name:  "GetResourceSnapshot",
			calls: []apiCall{{Method: "GET", Path: "/v2/resourcesnapshots/rs-1", Response: netResourceSnapshotJSON}},
			run:   func(c *Client) (any, error) { return c.GetResourceSnapshot("rs-1") },
			want:  netResourceSnapshot(),
		},
		{
			name:  "UpdateResourceSnapshot",
			calls: []apiCall{{Method: "PUT", Path: "/v2/resourcesnapshots/rs-1", Body: `{"name":"nightly","description":"before upgrade"}`, Response: netResourceSnapshotJSON}},
			run: func(c *Client) (any, error) {
				return c.UpdateResourceSnapshot("rs-1", &UpdateResourceSnapshotRequest{Name: "nightly", Description: "before upgrade"})
			},
			want: netResourceSnapshot(),
		},
		{
			name:  "DeleteResourceSnapshot",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/resourcesnapshots/rs-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteResourceSnapshot("rs-1") },
			want:  netSuccess,
		},
		{
			name: "RestoreResourceSnapshot",
			calls: []apiCall{{
				Method: "POST",
				Path:   "/v2/resourcesnapshots/rs-1/restore",
				Body:   `{"instance":{"description":"rollback","hostname":"web-2","private_ipv4":"10.0.0.5","include_volumes":true}}`,
				Response: `{
					"resource_type": "instance",
					"instance": {
						"id": "restore-1",
						"name": "restored",
						"hostname": "web-2",
						"description": "rollback",
						"from_snapshot": "rs-1",
						"private_ipv4": "10.0.0.5",
						"overwrite_existing": false,
						"status": {"state": "in_progress"},
						"created_at": "2024-01-02T03:04:05Z",
						"completed_at": null
					}
				}`,
			}},
			run: func(c *Client) (any, error) {
				return c.RestoreResourceSnapshot("rs-1", &RestoreResourceSnapshotRequest{Instance: &RestoreInstanceSnapshotRequest{
					Description:    "rollback",
					Hostname:       "web-2",
					PrivateIPv4:    "10.0.0.5",
					IncludeVolumes: true,
				}})
			},
			want: &ResourceSnapshotRestore{ResourceType: "instance", Instance: restore},
		},
	})
}
