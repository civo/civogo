package civogo

import (
	"testing"
	"time"
)

const netInstanceSnapshotJSON = `{
	"id": "snap-1",
	"name": "nightly",
	"description": "before upgrade",
	"included_volumes": ["vol-1"],
	"status": {"state": "ready", "volumes": [{"id": "vol-1", "state": "ready"}]},
	"created_at": "2024-01-02T03:04:05Z"
}`

var netInstanceSnapshot = &InstanceSnapshot{
	ID:              "snap-1",
	Name:            "nightly",
	Description:     "before upgrade",
	IncludedVolumes: []string{"vol-1"},
	Status: InstanceSnapshotStatus{
		State:   "ready",
		Volumes: []InstanceSnapshotVolumeStatus{{ID: "vol-1", State: "ready"}},
	},
	CreatedAt: time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
}

func TestInstanceSnapshotRequests(t *testing.T) {
	completed := time.Date(2024, 1, 2, 4, 0, 0, 0, time.UTC)
	restore := &InstanceRestoreInfo{
		ID:                "restore-1",
		Name:              "restored",
		Hostname:          "web-2",
		Description:       "rollback",
		FromSnapshot:      "snap-1",
		PrivateIPv4:       "10.0.0.5",
		OverwriteExisting: true,
		CreatedAt:         time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
		CompletedAt:       &completed,
	}
	restore.Status.State = "complete"

	runNetCases(t, []netCase{
		{
			name: "CreateInstanceSnapshot",
			calls: []apiCall{{
				Method:   "POST",
				Path:     "/v2/instances/inst-1/snapshots",
				Body:     `{"name":"nightly","description":"before upgrade"}`,
				Response: netInstanceSnapshotJSON,
			}},
			run: func(c *Client) (any, error) {
				return c.CreateInstanceSnapshot("inst-1", &CreateInstanceSnapshotParams{Name: "nightly", Description: "before upgrade"})
			},
			want: netInstanceSnapshot,
		},
		{
			name:  "GetInstanceSnapshot",
			calls: []apiCall{{Method: "GET", Path: "/v2/instances/inst-1/snapshots/snap-1", Response: netInstanceSnapshotJSON}},
			run: func(c *Client) (any, error) {
				return c.GetInstanceSnapshot("inst-1", "snap-1")
			},
			want: netInstanceSnapshot,
		},
		{
			name:  "ListInstanceSnapshots",
			calls: []apiCall{{Method: "GET", Path: "/v2/instances/inst-1/snapshots", Response: "[" + netInstanceSnapshotJSON + "]"}},
			run: func(c *Client) (any, error) {
				return c.ListInstanceSnapshots("inst-1")
			},
			want: []InstanceSnapshot{*netInstanceSnapshot},
		},
		{
			name: "UpdateInstanceSnapshot",
			calls: []apiCall{{
				Method:   "PUT",
				Path:     "/v2/instances/inst-1/snapshots/snap-1",
				Body:     `{"name":"nightly"}`,
				Response: netInstanceSnapshotJSON,
			}},
			run: func(c *Client) (any, error) {
				return c.UpdateInstanceSnapshot("inst-1", "snap-1", &UpdateInstanceSnapshotParams{Name: "nightly"})
			},
			want: netInstanceSnapshot,
		},
		{
			name:  "DeleteInstanceSnapshot",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/instances/inst-1/snapshots/snap-1", Response: `{"result":"success"}`}},
			run: func(c *Client) (any, error) {
				return nil, c.DeleteInstanceSnapshot("inst-1", "snap-1")
			},
			ignoresBody: true,
		},
		{
			name: "RestoreInstanceSnapshot",
			calls: []apiCall{{
				Method: "POST",
				Path:   "/v2/instances/inst-1/snapshots/snap-1/restore",
				Body:   `{"description":"rollback","hostname":"web-2","private_ipv4":"10.0.0.5","overwrite_existing":true}`,
				Response: `{
					"id": "restore-1",
					"name": "restored",
					"hostname": "web-2",
					"description": "rollback",
					"from_snapshot": "snap-1",
					"private_ipv4": "10.0.0.5",
					"overwrite_existing": true,
					"status": {"state": "complete"},
					"created_at": "2024-01-02T03:04:05Z",
					"completed_at": "2024-01-02T04:00:00Z"
				}`,
			}},
			run: func(c *Client) (any, error) {
				return c.RestoreInstanceSnapshot("inst-1", "snap-1", &RestoreInstanceSnapshotParams{
					Description:       "rollback",
					Hostname:          "web-2",
					PrivateIPv4:       "10.0.0.5",
					OverwriteExisting: true,
				})
			},
			want: restore,
		},
	})
}
