package civogo

import (
	"testing"
	"time"
)

func TestCreateSnapshotSchedule(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/resourcesnapshotschedules": `{
			"id": "schedule-123",
			"name": "daily-schedule",
			"description": "Daily snapshot schedule for instances",
			"cron_expression": "0 0 * * *",
			"paused": false,
			"retention": {
				"period": "48h",
				"max_snapshots": 7
			},
			"instances": [
				{
					"id": "instance-123",
					"size": "g3.small",
					"included_volumes": ["volume-1", "volume-2"]
				}
			],
			"status": {
				"state": "active",
				"last_snapshot": {
					"id": "",
					"name": "",
					"state": ""
				}
			},
			"created_at": "2025-04-01T09:11:14Z"
		}`})
	defer server.Close()

	createReq := &CreateSnapshotScheduleRequest{
		Name:           "daily-schedule",
		Description:    "Daily snapshot schedule for instances",
		CronExpression: "0 0 * * *",
		Retention: SnapshotRetention{
			Period:       "48h",
			MaxSnapshots: 7,
		},
		Instances: []CreateSnapshotInstance{
			{
				InstanceID:     "instance-123",
				IncludeVolumes: true,
			},
		},
	}

	got, err := client.CreateSnapshotSchedule(createReq)

	if err != nil {
		t.Errorf("CreateSnapshotSchedule returned an error: %s", err)
	}

	if got.Name != "daily-schedule" {
		t.Errorf("Expected Name daily-schedule, got %s", got.Name)
	}

	if got.CronExpression != "0 0 * * *" {
		t.Errorf("Expected CronExpression 0 0 * * *, got %s", got.CronExpression)
	}
}

func TestListSnapshotSchedules(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/resourcesnapshotschedules": `[
			{
				"id": "schedule-123",
				"name": "daily-schedule",
				"description": "Daily snapshot schedule",
				"cron_expression": "0 0 * * *",
				"paused": false,
				"retention": {
					"period": "48h",
					"max_snapshots": 7
				},
				"instances": [],
				"status": {
					"state": "active",
					"last_snapshot": {
						"id": "",
						"name": "",
						"state": ""
					}
				},
				"created_at": "2025-04-01T09:11:14Z"
			}
		]`})
	defer server.Close()

	got, err := client.ListSnapshotSchedules()

	if err != nil {
		t.Errorf("ListSnapshotSchedules returned an error: %s", err)
	}

	if len(got) != 1 {
		t.Errorf("Expected 1 snapshot schedule, got %d", len(got))
	}

	if got[0].Name != "daily-schedule" {
		t.Errorf("Expected Name daily-schedule, got %s", got[0].Name)
	}
}

func TestGetSnapshotSchedule(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/resourcesnapshotschedules/schedule-123": `{
			"id": "schedule-123",
			"name": "daily-schedule",
			"description": "Daily snapshot schedule",
			"cron_expression": "0 0 * * *",
			"paused": false,
			"retention": {
				"period": "48h",
				"max_snapshots": 7
			},
			"instances": [],
			"status": {
				"state": "active",
				"last_snapshot": {
					"id": "",
					"name": "",
					"state": ""
				}
			},
			"created_at": "2025-04-01T09:11:14Z"
		}`})
	defer server.Close()

	got, err := client.GetSnapshotSchedule("schedule-123")

	if err != nil {
		t.Errorf("GetSnapshotSchedule returned an error: %s", err)
	}

	if got.ID != "schedule-123" {
		t.Errorf("Expected ID schedule-123, got %s", got.ID)
	}
}

func TestDeleteSnapshotSchedule(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/resourcesnapshotschedules/schedule-123": `{"result": "success"}`})
	defer server.Close()

	got, err := client.DeleteSnapshotSchedule("schedule-123")

	if err != nil {
		t.Errorf("DeleteSnapshotSchedule returned an error: %s", err)
	}

	if got.Result != "success" {
		t.Errorf("Expected result success, got %s", got.Result)
	}
}

const netSnapshotScheduleJSON = `{
	"id": "sched-1",
	"name": "nightly",
	"description": "every night",
	"cron_expression": "0 2 * * *",
	"paused": true,
	"retention": {"period": "7d", "max_snapshots": 7},
	"instances": [{"id": "inst-1", "size": "g3.small", "included_volumes": ["vol-1"]}],
	"status": {"state": "active", "last_snapshot": {"id": "rs-1", "name": "nightly-1", "state": "ready"}},
	"created_at": "2024-01-02T03:04:05Z"
}`

var netSnapshotSchedule = SnapshotSchedule{
	ID:             "sched-1",
	Name:           "nightly",
	Description:    "every night",
	CronExpression: "0 2 * * *",
	Paused:         true,
	Retention:      SnapshotRetention{Period: "7d", MaxSnapshots: 7},
	Instances:      []SnapshotInstance{{ID: "inst-1", Size: "g3.small", IncludedVolumes: []string{"vol-1"}}},
	Status: SnapshotScheduleStatus{
		State:        "active",
		LastSnapshot: LastSnapshotInfo{ID: "rs-1", Name: "nightly-1", State: "ready"},
	},
	CreatedAt: time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
}

const netFindSnapshotSchedulesJSON = `[
	{"id":"net-aaa111","name":"web-frontend"},
	{"id":"net-bbb222","name":"web"},
	{"id":"net-ccc333","name":"db"},
	{"id":"net-ddd444","name":"web-backend"}
]`

func TestSnapshotScheduleRequests(t *testing.T) {
	schedule := netSnapshotSchedule
	paused := true
	runNetCases(t, []netCase{
		{
			name: "CreateSnapshotSchedule",
			calls: []apiCall{{
				Method:   "POST",
				Path:     "/v2/resourcesnapshotschedules",
				Body:     `{"name":"nightly","description":"every night","cron_expression":"0 2 * * *","retention":{"period":"7d","max_snapshots":7},"instances":[{"instance_id":"inst-1","include_volumes":true}]}`,
				Response: netSnapshotScheduleJSON,
			}},
			run: func(c *Client) (any, error) {
				return c.CreateSnapshotSchedule(&CreateSnapshotScheduleRequest{
					Name:           "nightly",
					Description:    "every night",
					CronExpression: "0 2 * * *",
					Retention:      SnapshotRetention{Period: "7d", MaxSnapshots: 7},
					Instances:      []CreateSnapshotInstance{{InstanceID: "inst-1", IncludeVolumes: true}},
				})
			},
			want: &schedule,
		},
		{
			name:  "ListSnapshotSchedules",
			calls: []apiCall{{Method: "GET", Path: "/v2/resourcesnapshotschedules", Response: "[" + netSnapshotScheduleJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.ListSnapshotSchedules() },
			want:  []SnapshotSchedule{schedule},
		},
		{
			name:  "FindSnapshotSchedule",
			calls: []apiCall{{Method: "GET", Path: "/v2/resourcesnapshotschedules", Response: "[" + netSnapshotScheduleJSON + "]"}},
			run:   func(c *Client) (any, error) { return c.FindSnapshotSchedule("night") },
			want:  &schedule,
		},
		{
			name:  "GetSnapshotSchedule",
			calls: []apiCall{{Method: "GET", Path: "/v2/resourcesnapshotschedules/sched-1", Response: netSnapshotScheduleJSON}},
			run:   func(c *Client) (any, error) { return c.GetSnapshotSchedule("sched-1") },
			want:  &schedule,
		},
		{
			name:  "DeleteSnapshotSchedule",
			calls: []apiCall{{Method: "DELETE", Path: "/v2/resourcesnapshotschedules/sched-1", Response: `{"result":"success"}`}},
			run:   func(c *Client) (any, error) { return c.DeleteSnapshotSchedule("sched-1") },
			want:  netSuccess,
		},
		{
			name:  "UpdateSnapshotSchedule",
			calls: []apiCall{{Method: "PUT", Path: "/v2/resourcesnapshotschedules/sched-1", Body: `{"name":"nightly","paused":true}`, Response: netSnapshotScheduleJSON}},
			run: func(c *Client) (any, error) {
				return c.UpdateSnapshotSchedule("sched-1", &UpdateSnapshotScheduleRequest{Name: "nightly", Paused: &paused})
			},
			want: &schedule,
		},
	})
}

func TestFindSnapshotScheduleMatching(t *testing.T) {
	list := apiCall{Method: "GET", Path: "/v2/resourcesnapshotschedules", Response: netFindSnapshotSchedulesJSON}
	runNetFindCases(t, list, func(c *Client, search string) (string, error) {
		s, err := c.FindSnapshotSchedule(search)
		if err != nil {
			return "", err
		}
		return s.ID, nil
	}, netFindByIDOrName)
}
