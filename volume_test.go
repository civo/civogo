package civogo

import (
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestListVolumes(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/volumes": `[{
			"id": "12345",
			"name": "my-volume",
			"instance_id": "null",
			"mountpoint": "null",
			"openstack_id": "null",
			"size_gb": 25,
			"bootable": false
		}]`,
	})
	defer server.Close()
	got, err := client.ListVolumes()

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := []Volume{{ID: "12345", InstanceID: "null", Name: "my-volume", MountPoint: "null", SizeGigabytes: 25, Bootable: false}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestListVolumesForCluster(t *testing.T) {
	const clusterID = "69a23478-a89e-41d2-97b1-6f4c341cee70"
	client, server, _ := newClientForTestingExactPaths(t, map[string]string{
		"/v2/kubernetes/clusters":              `{"page":1,"per_page":20,"pages":1,"items":[` + testClusterJSON(clusterID, "your-first-cluster-name", "null") + `]}`,
		"/v2/kubernetes/clusters/" + clusterID: testClusterJSON(clusterID, "your-first-cluster-name", `"YAML_VERSION_OF_KUBECONFIG_HERE\n"`),
		"/v2/volumes":                          `[{ "id": "12345", "name": "my-volume", "size_gb": 25, "bootable": false, "cluster_id": "69a23478-a89e-41d2-97b1-6f4c341cee70"}]`,
	})
	defer server.Close()
	got, err := client.ListVolumesForCluster("69a23478-a89e-41d2-97b1-6f4c341cee70")

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := []Volume{{ID: "12345", Name: "my-volume", SizeGigabytes: 25, Bootable: false, ClusterID: "69a23478-a89e-41d2-97b1-6f4c341cee70"}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestListDanglingVolumes(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/volumes": `[{
			"id": "12345",
			"name": "my-volume",
			"cluster_id": "69a23478-a89e-41d2-97b1-6f4c341cee70",
			"size_gb": 25,
			"bootable": false
		  },
		  {
		  	"id": "34567",
			"name": "my-volume-two",
			"size_gb": 25,
			"bootable": false
		  }]`,
	})
	defer server.Close()
	got, err := client.ListDanglingVolumes()

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	// Should only return the dangling volume (Vol with a cluster id but cluster doesn't exist)
	expected := []Volume{{ID: "12345", Name: "my-volume", ClusterID: "69a23478-a89e-41d2-97b1-6f4c341cee70", SizeGigabytes: 25, Bootable: false}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestFindVolume(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/volumes": `[
			{
				"id": "12345",
				"name": "my-volume",
				"instance_id": "null",
				"mountpoint": "null",
				"openstack_id": "null",
				"size_gb": 25,
				"bootable": false
			},
			{
				"id": "67890",
				"name": "other-volume",
				"instance_id": "null",
				"mountpoint": "null",
				"openstack_id": "null",
				"size_gb": 25,
				"bootable": false
			}
		]`,
	})
	defer server.Close()

	got, _ := client.FindVolume("34")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindVolume("89")
	if got.ID != "67890" {
		t.Errorf("Expected %s, got %s", "67890", got.ID)
	}

	got, _ = client.FindVolume("my")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindVolume("other")
	if got.ID != "67890" {
		t.Errorf("Expected %s, got %s", "67890", got.ID)
	}

	_, err := client.FindVolume("volume")
	if err.Error() != "MultipleMatchesError: unable to find volume because there were multiple matches" {
		t.Errorf("Expected %s, got %s", "unable to find volume because there were multiple matches", err.Error())
	}

	_, err = client.FindVolume("missing")
	if err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected %s, got %s", "unable to find missing, zero matches", err.Error())
	}
}

func TestNewVolume(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/volumes": `{
			"id": "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
			"name": "my-volume",
			"result": "success"
		}`,
	})
	defer server.Close()

	cfg := &VolumeConfig{Name: "my-volume", SizeGigabytes: 25, Bootable: false}
	got, err := client.NewVolume(cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &VolumeResult{
		ID:     "76cc107f-fbef-4e2b-b97f-f5d34f4075d3",
		Name:   "my-volume",
		Result: "success",
	}

	if expected.ID != got.ID {
		t.Errorf("Expected %s, got %s", expected.ID, got.ID)
	}

	if expected.Name != got.Name {
		t.Errorf("Expected %s, got %s", expected.Name, got.Name)
	}

	if expected.Result != got.Result {
		t.Errorf("Expected %s, got %s", expected.Result, got.Result)
	}
}

func TestResizeVolumes(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/volumes/12346/resize": `{"result": "success"}`,
	})
	defer server.Close()
	got, err := client.ResizeVolume("12346", 25)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestAttachVolumes(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/volumes/12346/attach": `{"result": "success"}`,
	})
	defer server.Close()
	cfg := VolumeAttachConfig{
		InstanceID: "123456",
	}
	got, err := client.AttachVolume("12346", cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDetachVolumes(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/volumes/12346/detach": `{"result": "success"}`,
	})
	defer server.Close()
	got, err := client.DetachVolume("12346")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteVolumes(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/volumes/12346": `{"result": "success"}`,
	})
	defer server.Close()
	got, err := client.DeleteVolume("12346")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestResizeVolume(t *testing.T) {
	client, _ := NewFakeClient()

	// Test case 1: Successful resize
	volume := Volume{
		ID:            "test-vol-1",
		Name:          "test-volume-1",
		SizeGigabytes: 20,
		Status:        "available",
	}
	client.Volumes = append(client.Volumes, volume)

	got, err := client.ResizeVolume("test-vol-1", 25)
	if err != nil {
		t.Errorf("Expected successful resize, got error: %s", err)
	}
	if got.Result != "success" {
		t.Errorf("Expected result 'success', got %s", got.Result)
	}

	// Test case 2: Volume not found
	_, err = client.ResizeVolume("non-existent", 25)
	if err == nil || !strings.Contains(err.Error(), "zero matches") {
		t.Errorf("Expected 'zero matches' error, got %v", err)
	}

	// Test case 3: Volume still attached
	attachedVolume := Volume{
		ID:         "test-vol-2",
		Name:       "test-volume-2",
		InstanceID: "test-instance-1",
		Status:     "in-use",
	}
	client.Volumes = append(client.Volumes, attachedVolume)

	_, err = client.ResizeVolume("test-vol-2", 25)
	if err == nil || !strings.Contains(err.Error(), "still attached") {
		t.Errorf("Expected 'still attached' error, got %v", err)
	}

	// Test case 4: Invalid size (not increasing)
	_, err = client.ResizeVolume("test-vol-1", 15)
	if err == nil || !strings.Contains(err.Error(), "must be larger than current size") {
		t.Errorf("Expected 'must be larger' error, got %v", err)
	}
}

func TestCreateVolumeSnapshot(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/volumes/12346/snapshot": `{
			"snapshot_id": "12345",
			"name": "test-snapshot",
			"snapshot_description": "snapshot for testing",
			"volume_id": "12346",
			"instance_id": "instance-123",
			"source_volume_name": "source-volume",
			"state": "available",
			"creation_time": "2020-01-01T00:00:00Z"
		}`,
	})
	defer server.Close()
	cfg := &VolumeSnapshotConfig{Name: "my-snapshot"}
	got, err := client.CreateVolumeSnapshot("12346", cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &VolumeSnapshot{
		SnapshotID:          "12345",
		Name:                "test-snapshot",
		SnapshotDescription: "snapshot for testing",
		VolumeID:            "12346",
		InstanceID:          "instance-123",
		SourceVolumeName:    "source-volume",
		State:               "available",
		CreationTime:        "2020-01-01T00:00:00Z",
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestGetVolumeSnapshotByVolumeID(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/volumes/12346/snapshots/12345": `{
			"snapshot_id": "12345",
			"name": "test-snapshot",
			"snapshot_description": "snapshot for testing",
			"volume_id": "12346",
			"instance_id": "instance-123",
			"source_volume_name": "source-volume",
			"state": "available",
			"creation_time": "2020-01-01T00:00:00Z"
		}`,
	})
	defer server.Close()

	got, err := client.GetVolumeSnapshotByVolumeID("12346", "12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &VolumeSnapshot{
		SnapshotID:          "12345",
		Name:                "test-snapshot",
		SnapshotDescription: "snapshot for testing",
		VolumeID:            "12346",
		InstanceID:          "instance-123",
		SourceVolumeName:    "source-volume",
		State:               "available",
		CreationTime:        "2020-01-01T00:00:00Z",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestListVolumeSnapshotsByVolumeID(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/volumes/12346/snapshots": `[{
			"snapshot_id": "12345",
			"name": "test-snapshot",
			"snapshot_description": "snapshot for testing",
			"volume_id": "12346",
			"instance_id": "instance-123",
			"source_volume_name": "source-volume",
			"state": "available",
			"creation_time": "2020-01-01T00:00:00Z"
		}]`,
	})
	defer server.Close()

	got, err := client.ListVolumeSnapshotsByVolumeID("12346")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := []VolumeSnapshot{
		{
			SnapshotID:          "12345",
			Name:                "test-snapshot",
			SnapshotDescription: "snapshot for testing",
			VolumeID:            "12346",
			InstanceID:          "instance-123",
			SourceVolumeName:    "source-volume",
			State:               "available",
			CreationTime:        "2020-01-01T00:00:00Z",
		},
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteVolumeAndAllSnapshot(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/volumes/12346?delete_snapshot=true": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteVolumeAndAllSnapshot("12346")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{
		Result: "success",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestGetVolumeResizeOutcome(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/volumes/12345": `{
			"id": "12345",
			"name": "my-volume",
			"status": "attached",
			"size_gb": 300,
			"delivered_size_gb": 6,
			"resize": {
				"state": "failed",
				"reason": "InsufficientStorage",
				"message": "the pool cannot fit the requested size",
				"updated_at": "2026-10-07T14:21:19Z"
			}
		}`,
	})
	defer server.Close()
	got, err := client.GetVolume("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &Volume{
		ID:                     "12345",
		Name:                   "my-volume",
		Status:                 "attached",
		SizeGigabytes:          300,
		DeliveredSizeGigabytes: 6,
		Resize: &VolumeResize{
			State:     VolumeResizeFailed,
			Reason:    "InsufficientStorage",
			Message:   "the pool cannot fit the requested size",
			UpdatedAt: time.Date(2026, 10, 7, 14, 21, 19, 0, time.UTC),
		},
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
	if got.Resize.Succeeded() || !got.Resize.Settled() {
		t.Errorf("a failed resize must be settled and not succeeded, got %+v", got.Resize)
	}
}

func TestVolumeResizeHelpers(t *testing.T) {
	cases := []struct {
		name      string
		resize    *VolumeResize
		settled   bool
		succeeded bool
	}{
		{name: "no resize reported", resize: nil, settled: true, succeeded: false},
		{name: "in progress", resize: &VolumeResize{State: VolumeResizeInProgress, Reason: "Expanding"}, settled: false, succeeded: false},
		{name: "completed", resize: &VolumeResize{State: VolumeResizeCompleted, Reason: "Completed"}, settled: true, succeeded: true},
		{name: "failed", resize: &VolumeResize{State: VolumeResizeFailed, Reason: "Timeout"}, settled: true, succeeded: false},
		{name: "cancelled", resize: &VolumeResize{State: VolumeResizeCancelled, Reason: "Cancelled"}, settled: true, succeeded: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.resize.Settled(); got != tc.settled {
				t.Errorf("Settled() = %v, want %v", got, tc.settled)
			}
			if got := tc.resize.Succeeded(); got != tc.succeeded {
				t.Errorf("Succeeded() = %v, want %v", got, tc.succeeded)
			}
		})
	}
}

func TestListVolumesRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/volumes",
		Response: `[{"id":"vol-1","name":"data","instance_id":"i-1","network_id":"net-1","mountpoint":"/dev/sdb","status":"attached","volume_type":"ssd","size_gb":25,"bootable":true,"created_at":"2026-10-20T08:55:00Z"}]`,
	})
	got, err := client.ListVolumes()
	if err != nil {
		t.Fatal(err)
	}
	want := []Volume{{
		ID: "vol-1", Name: "data", InstanceID: "i-1", NetworkID: "net-1", MountPoint: "/dev/sdb", Status: "attached",
		VolumeType: "ssd", SizeGigabytes: 25, Bootable: true, CreatedAt: time.Date(2026, 10, 20, 8, 55, 0, 0, time.UTC),
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// volumesAcrossClusters has a volume on cluster k8s-1, one on a cluster that
// no longer exists, and one on no cluster.
const volumesAcrossClusters = `[
	{"id":"vol-1","name":"on-cluster","cluster_id":"k8s-1"},
	{"id":"vol-2","name":"on-deleted-cluster","cluster_id":"k8s-gone"},
	{"id":"vol-3","name":"standalone"}
]`

func TestListVolumesForClusterRequests(t *testing.T) {
	client := newTestClient(t,
		apiCall{Method: "GET", Path: "/v2/kubernetes/clusters", Query: pagedListQuery(1), Response: `{"pages":1,"items":[{"id":"k8s-1","name":"prod"}]}`},
		apiCall{Method: "GET", Path: "/v2/kubernetes/clusters/k8s-1", Response: `{"id":"k8s-1","name":"prod"}`},
		apiCall{Method: "GET", Path: "/v2/volumes", Response: volumesAcrossClusters},
	)
	got, err := client.ListVolumesForCluster("prod")
	if err != nil {
		t.Fatal(err)
	}
	want := []Volume{{ID: "vol-1", Name: "on-cluster", ClusterID: "k8s-1"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListVolumesForClusterFailures(t *testing.T) {
	clusters := apiCall{Method: "GET", Path: "/v2/kubernetes/clusters", Query: pagedListQuery(1), Response: `{"pages":1,"items":[{"id":"k8s-1","name":"prod"}]}`}
	cluster := apiCall{Method: "GET", Path: "/v2/kubernetes/clusters/k8s-1", Response: `{"id":"k8s-1","name":"prod"}`}
	tests := []struct {
		name    string
		calls   []apiCall
		wantErr error
	}{
		{
			name:    "cluster lookup fails",
			calls:   []apiCall{{Method: "GET", Path: "/v2/kubernetes/clusters", Query: pagedListQuery(1), Status: 500, Response: internalErrorV2Body}},
			wantErr: InternalServerError,
		},
		{
			name:    "no such cluster",
			calls:   []apiCall{{Method: "GET", Path: "/v2/kubernetes/clusters", Query: pagedListQuery(1), Response: `{"pages":1,"items":[]}`}},
			wantErr: ZeroMatchesError,
		},
		{
			name:    "volume list fails",
			calls:   []apiCall{clusters, cluster, {Method: "GET", Path: "/v2/volumes", Status: 500, Response: internalErrorV2Body}},
			wantErr: InternalServerError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, tt.calls...)
			if _, err := client.ListVolumesForCluster("prod"); !errors.Is(err, tt.wantErr) {
				t.Errorf("got error %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestListDanglingVolumesRequests(t *testing.T) {
	client := newTestClient(t,
		apiCall{Method: "GET", Path: "/v2/kubernetes/clusters", Query: pagedListQuery(1), Response: `{"pages":1,"items":[{"id":"k8s-0"},{"id":"k8s-1"}]}`},
		apiCall{Method: "GET", Path: "/v2/volumes", Response: volumesAcrossClusters},
	)
	got, err := client.ListDanglingVolumes()
	if err != nil {
		t.Fatal(err)
	}
	want := []Volume{{ID: "vol-2", Name: "on-deleted-cluster", ClusterID: "k8s-gone"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListDanglingVolumesFailures(t *testing.T) {
	tests := []struct {
		name  string
		calls []apiCall
	}{
		{
			name:  "cluster list fails",
			calls: []apiCall{{Method: "GET", Path: "/v2/kubernetes/clusters", Query: pagedListQuery(1), Status: 500, Response: internalErrorV2Body}},
		},
		{
			name: "volume list fails",
			calls: []apiCall{
				{Method: "GET", Path: "/v2/kubernetes/clusters", Query: pagedListQuery(1), Response: `{"pages":1,"items":[]}`},
				{Method: "GET", Path: "/v2/volumes", Status: 500, Response: internalErrorV2Body},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, tt.calls...)
			if _, err := client.ListDanglingVolumes(); !errors.Is(err, InternalServerError) {
				t.Errorf("got error %v, want %v", err, InternalServerError)
			}
		})
	}
}

func TestGetVolumeRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/volumes/vol-1", Response: `{"id":"vol-1","name":"data","cluster_id":"k8s-1","size_gb":25,"status":"available"}`})
	got, err := client.GetVolume("vol-1")
	if err != nil {
		t.Fatal(err)
	}
	want := &Volume{ID: "vol-1", Name: "data", ClusterID: "k8s-1", SizeGigabytes: 25, Status: "available"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestGetVolumeNotFound(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/volumes/vol-9",
		Status:   404,
		Response: `{"code":"database_volume_not_found","reason":"volume not found"}`,
	})
	if _, err := client.GetVolume("vol-9"); !errors.Is(err, DatabaseVolumeNotFoundError) {
		t.Errorf("got error %v, want %v", err, DatabaseVolumeNotFoundError)
	}
}

func TestFindVolumeMatching(t *testing.T) {
	list := `[{"id":"vol-1111","name":"data-eu"},{"id":"vol-2222","name":"data-us"},{"id":"vol-3333","name":"data"},{"id":"vol-4444","name":"data-apac"}]`
	tests := []struct {
		search  string
		wantID  string
		wantErr error
	}{
		{search: "vol-2222", wantID: "vol-2222"},
		{search: "data", wantID: "vol-3333"},
		{search: "-eu", wantID: "vol-1111"},
		{search: "3333", wantID: "vol-3333"},
		{search: "data-", wantErr: MultipleMatchesError},
		{search: "DATA", wantErr: ZeroMatchesError},
	}
	for _, tt := range tests {
		t.Run(tt.search, func(t *testing.T) {
			client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/volumes", Response: list})
			got, err := client.FindVolume(tt.search)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("got error %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.ID != tt.wantID {
				t.Errorf("got volume %q, want %q", got.ID, tt.wantID)
			}
		})
	}
}

func TestNewVolumeRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method: "POST",
		Path:   "/v2/volumes",
		Body: `{"name":"data","namespace":"default","cluster_id":"k8s-1","network_id":"net-1","region":"LON1",
			"size_gb":25,"bootable":true,"volume_type":"ssd","snapshot_id":"snap-1"}`,
		Response: `{"id":"vol-1","name":"data","result":"success"}`,
	})
	got, err := client.NewVolume(&VolumeConfig{
		Name: "data", Namespace: "default", ClusterID: "k8s-1", NetworkID: "net-1", Region: "LON1",
		SizeGigabytes: 25, Bootable: true, VolumeType: "ssd", SnapshotID: "snap-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &VolumeResult{ID: "vol-1", Name: "data", Result: "success"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestVolumeActionRequests(t *testing.T) {
	tests := []struct {
		name string
		call apiCall
		run  func(*Client) (*SimpleResponse, error)
	}{
		{
			name: "resize",
			call: apiCall{Method: "PUT", Path: "/v2/volumes/vol-1/resize", Body: `{"size_gb":50,"region":"TEST"}`},
			run:  func(c *Client) (*SimpleResponse, error) { return c.ResizeVolume("vol-1", 50) },
		},
		{
			name: "attach",
			call: apiCall{Method: "PUT", Path: "/v2/volumes/vol-1/attach", Body: `{"instance_id":"i-1","attach_at_boot":true,"region":"LON1"}`},
			run: func(c *Client) (*SimpleResponse, error) {
				return c.AttachVolume("vol-1", VolumeAttachConfig{InstanceID: "i-1", AttachAtBoot: true, Region: "LON1"})
			},
		},
		{
			name: "detach",
			call: apiCall{Method: "PUT", Path: "/v2/volumes/vol-1/detach", Body: `{"region":"TEST"}`},
			run:  func(c *Client) (*SimpleResponse, error) { return c.DetachVolume("vol-1") },
		},
		{
			name: "delete",
			call: apiCall{Method: "DELETE", Path: "/v2/volumes/vol-1"},
			run:  func(c *Client) (*SimpleResponse, error) { return c.DeleteVolume("vol-1") },
		},
		{
			name: "delete with snapshots",
			call: apiCall{Method: "DELETE", Path: "/v2/volumes/vol-1", Query: url.Values{"delete_snapshot": {"true"}}},
			run:  func(c *Client) (*SimpleResponse, error) { return c.DeleteVolumeAndAllSnapshot("vol-1") },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call := tt.call
			call.Response = `{"id":"vol-1","result":"success"}`
			got, err := tt.run(newTestClient(t, call))
			if err != nil {
				t.Fatal(err)
			}
			want := &SimpleResponse{ID: "vol-1", Result: ResultSuccess}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

const volumeSnapshotJSON = `{"name":"nightly","snapshot_id":"snap-1","snapshot_description":"before upgrade","volume_id":"vol-1","instance_id":"i-1",
	"source_volume_name":"data","restore_size":25,"state":"Ready","creation_time":"2026-10-20T08:55:00Z"}`

var volumeSnapshotWant = VolumeSnapshot{
	Name: "nightly", SnapshotID: "snap-1", SnapshotDescription: "before upgrade", VolumeID: "vol-1", InstanceID: "i-1",
	SourceVolumeName: "data", RestoreSize: 25, State: "Ready", CreationTime: "2026-10-20T08:55:00Z",
}

func TestVolumeSnapshotByVolumeRequests(t *testing.T) {
	t.Run("get", func(t *testing.T) {
		client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/volumes/vol-1/snapshots/snap-1", Response: volumeSnapshotJSON})
		got, err := client.GetVolumeSnapshotByVolumeID("vol-1", "snap-1")
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(*got, volumeSnapshotWant) {
			t.Errorf("got %+v, want %+v", *got, volumeSnapshotWant)
		}
	})
	t.Run("list", func(t *testing.T) {
		client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/volumes/vol-1/snapshots", Response: "[" + volumeSnapshotJSON + "]"})
		got, err := client.ListVolumeSnapshotsByVolumeID("vol-1")
		if err != nil {
			t.Fatal(err)
		}
		if want := []VolumeSnapshot{volumeSnapshotWant}; !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})
	t.Run("create", func(t *testing.T) {
		client := newTestClient(t, apiCall{
			Method:   "POST",
			Path:     "/v2/volumes/vol-1/snapshots",
			Body:     `{"name":"nightly","description":"before upgrade","region":"LON1"}`,
			Response: volumeSnapshotJSON,
		})
		got, err := client.CreateVolumeSnapshot("vol-1", &VolumeSnapshotConfig{Name: "nightly", Description: "before upgrade", Region: "LON1"})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(*got, volumeSnapshotWant) {
			t.Errorf("got %+v, want %+v", *got, volumeSnapshotWant)
		}
	})
}

func TestVolumeFailures(t *testing.T) {
	assertCallFailures(t, internalErrorV2Body, InternalServerError, []failingCall{
		{
			name: "ListVolumes",
			call: apiCall{Method: "GET", Path: "/v2/volumes"},
			run:  func(c *Client) error { _, err := c.ListVolumes(); return err },
		},
		{
			name: "FindVolume",
			call: apiCall{Method: "GET", Path: "/v2/volumes"},
			run:  func(c *Client) error { _, err := c.FindVolume("data"); return err },
		},
		{
			name: "GetVolume",
			call: apiCall{Method: "GET", Path: "/v2/volumes/vol-1"},
			run:  func(c *Client) error { _, err := c.GetVolume("vol-1"); return err },
		},
		{
			name: "NewVolume",
			call: apiCall{
				Method: "POST",
				Path:   "/v2/volumes",
				Body:   `{"name":"data","namespace":"","cluster_id":"","network_id":"","region":"","size_gb":25,"bootable":false,"volume_type":""}`,
			},
			run: func(c *Client) error {
				_, err := c.NewVolume(&VolumeConfig{Name: "data", SizeGigabytes: 25})
				return err
			},
		},
		{
			name: "ResizeVolume",
			call: apiCall{Method: "PUT", Path: "/v2/volumes/vol-1/resize", Body: `{"size_gb":50,"region":"TEST"}`},
			run:  func(c *Client) error { _, err := c.ResizeVolume("vol-1", 50); return err },
		},
		{
			name: "AttachVolume",
			call: apiCall{Method: "PUT", Path: "/v2/volumes/vol-1/attach", Body: `{"instance_id":"i-1","attach_at_boot":false,"region":""}`},
			run: func(c *Client) error {
				_, err := c.AttachVolume("vol-1", VolumeAttachConfig{InstanceID: "i-1"})
				return err
			},
		},
		{
			name: "DetachVolume",
			call: apiCall{Method: "PUT", Path: "/v2/volumes/vol-1/detach", Body: `{"region":"TEST"}`},
			run:  func(c *Client) error { _, err := c.DetachVolume("vol-1"); return err },
		},
		{
			name: "DeleteVolume",
			call: apiCall{Method: "DELETE", Path: "/v2/volumes/vol-1"},
			run:  func(c *Client) error { _, err := c.DeleteVolume("vol-1"); return err },
		},
		{
			name: "GetVolumeSnapshotByVolumeID",
			call: apiCall{Method: "GET", Path: "/v2/volumes/vol-1/snapshots/snap-1"},
			run:  func(c *Client) error { _, err := c.GetVolumeSnapshotByVolumeID("vol-1", "snap-1"); return err },
		},
		{
			name: "ListVolumeSnapshotsByVolumeID",
			call: apiCall{Method: "GET", Path: "/v2/volumes/vol-1/snapshots"},
			run:  func(c *Client) error { _, err := c.ListVolumeSnapshotsByVolumeID("vol-1"); return err },
		},
		{
			name: "CreateVolumeSnapshot",
			call: apiCall{Method: "POST", Path: "/v2/volumes/vol-1/snapshots", Body: `{"name":"nightly","description":"","region":""}`},
			run: func(c *Client) error {
				_, err := c.CreateVolumeSnapshot("vol-1", &VolumeSnapshotConfig{Name: "nightly"})
				return err
			},
		},
		{
			name: "DeleteVolumeAndAllSnapshot",
			call: apiCall{Method: "DELETE", Path: "/v2/volumes/vol-1", Query: url.Values{"delete_snapshot": {"true"}}},
			run:  func(c *Client) error { _, err := c.DeleteVolumeAndAllSnapshot("vol-1"); return err },
		},
	})
}
