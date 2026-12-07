package civogo

import (
	"errors"
	"reflect"
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestCreateKubernetesClusterPool(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/kubernetes/clusters/e733ea47-cc80-443b-b3f2-cccfe7a61ef5/pools": `{"result": "success"}`,
	})
	defer server.Close()

	newPool := &KubernetesClusterPoolConfig{
		ID:     "8a849cc5-bd51-45ce-814a-c378b09dcb06",
		Count:  3,
		Size:   "g4s.kube.small",
		Labels: map[string]string{},
		Taints: []corev1.Taint{},
		Region: "LON1",
	}

	got, err := client.CreateKubernetesClusterPool("e733ea47-cc80-443b-b3f2-cccfe7a61ef5", newPool)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}
func TestGetKubernetesPool(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/kubernetes/clusters/e733ea47-cc80-443b-b3f2-cccfe7a61ef5/pools/fad8638d-efac-41e0-8787-23d37d845685": `{
			"id": "fad8638d-efac-41e0-8787-23d37d845685",
			"size": "g4s.kube.small",
			"count": 1,
			"instance_names": [
					"k3s-second-cluster-5359-217631-node-pool-b786-3ez7r"
			],
			"instances": [
					{
							"id": "15e0a7dd-744e-4558-8113-2192e4eca040",
							"name": "k3s-second-cluster-5359-217631-node-pool-b786-3ez7r",
							"hostname": "k3s-second-cluster-5359-217631-node-pool-b786-3ez7r",
							"account_id": "eaef1dd6-1cec-4d9c-8480-96452bd94dea",
							"size": "g4s.kube.small",
							"firewall_id": "57416f92-1f81-4111-b87d-77ba77724e5b",
							"source_type": "diskimage",
							"source_id": "1.26.4-k3s1",
							"network_id": "01d7d363-93c5-4203-9f8f-39ea9e7d0098",
							"initial_user": "root",
							"initial_password": "IXnb@e#FGPB95@H6iHJL",
							"ssh_key": "-",
							"tags": [
									"k3s"
							],
							"script": "",
							"status": "ACTIVE",
							"civostatsd_token": "d14047b3-27ae-45da-ae11-f0ff906eb4d8",
							"public_ip": "74.220.20.152",
							"private_ip": "192.168.1.16",
							"namespace_id": "cust-default-eaef1dd6-7505",
							"notes": "",
							"reverse_dns": "",
							"cpu_cores": 1,
							"ram_mb": 2048,
							"disk_gb": 40,
							"created_at": "2023-09-15T10:48:13Z"
					}
			]
	}`,
	})
	defer server.Close()

	got, err := client.GetKubernetesClusterPool("e733ea47-cc80-443b-b3f2-cccfe7a61ef5", "fad8638d-efac-41e0-8787-23d37d845685")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := KubernetesPool{
		ID:               "fad8638d-efac-41e0-8787-23d37d845685",
		Count:            1,
		Size:             "g4s.kube.small",
		InstanceNames:    []string{"k3s-second-cluster-5359-217631-node-pool-b786-3ez7r"},
		Instances:        []KubernetesInstance{},
		Labels:           map[string]string{},
		Taints:           []corev1.Taint{},
		PublicIPNodePool: false,
	}

	if got.ID != expected.ID {
		t.Errorf("Expected %+v, got %+v", expected.ID, got.ID)
		return
	}

	if got.Count != expected.Count {
		t.Errorf("Expected %+v, got %+v", expected.Count, got.Count)
		return
	}

	if got.Size != expected.Size {
		t.Errorf("Expected %+v, got %+v", expected.Size, got.Size)
		return
	}

	if len(got.InstanceNames) != len(expected.InstanceNames) {
		t.Errorf("Expected %+v, got %+v", len(expected.InstanceNames), len(got.InstanceNames))
		return
	}
}

func TestDeleteKubernetesPool(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/kubernetes/clusters/e733ea47-cc80-443b-b3f2-cccfe7a61ef5/pools/fad8638d-efac-41e0-8787-23d37d845685": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteKubernetesClusterPool("e733ea47-cc80-443b-b3f2-cccfe7a61ef5", "fad8638d-efac-41e0-8787-23d37d845685")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestUpdateKubernetesPool(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/kubernetes/clusters/e733ea47-cc80-443b-b3f2-cccfe7a61ef5/pools/fad8638d-efac-41e0-8787-23d37d845685": `{
			"id": "fad8638d-efac-41e0-8787-23d37d845685",
			"size": "g4s.kube.small",
			"count": 3,
			"instance_names": [
					"k3s-second-cluster-5359-217631-node-pool-b786-3ez7r",
					"k3s-second-cluster-5359-217631-node-pool-b786-3ez7r",
					"k3s-second-cluster-5359-217631-node-pool-b786-3ez7r"
			],
			"labels": {
					"label1": "label-result"
			},
			"taints": [
				{
					"key": "app",
					"value": "frontend",
					"effect": "NoSchedule"
				}
			],
			"instances": [
					{
							"id": "15e0a7dd-744e-4558-8113-2192e4eca040",
							"name": "k3s-second-cluster-5359-217631-node-pool-b786-3ez7r",
							"hostname": "k3s-second-cluster-5359-217631-node-pool-b786-3ez7r",
							"account_id": "eaef1dd6-1cec-4d9c-8480-96452bd94dea",
							"size": "g4s.kube.small",
							"firewall_id": "57416f92-1f81-4111-b87d-77ba77724e5b",
							"source_type": "diskimage",
							"source_id": "1.26.4-k3s1",
							"network_id": "01d7d363-93c5-4203-9f8f-39ea9e7d0098",
							"initial_user": "root",
							"initial_password": "IXnb@e#FGPB95@H6iHJL",
							"ssh_key": "-",
							"tags": [
									"k3s"
							],
							"script": "",
							"status": "ACTIVE",
							"civostatsd_token": "d14047b3-27ae-45da-ae11-f0ff906eb4d8",
							"public_ip": "74.220.20.152",
							"private_ip": "192.168.1.16",
							"namespace_id": "cust-default-eaef1dd6-7505",
							"notes": "",
							"reverse_dns": "",
							"cpu_cores": 1,
							"ram_mb": 2048,
							"disk_gb": 40,
							"created_at": "2023-09-15T10:48:13Z"
					}
			]
	}`,
	})
	defer server.Close()

	updatePool := &KubernetesClusterPoolUpdateConfig{
		Count: &[]int{3}[0],
		Labels: map[string]string{
			"label1": "label",
		},
		Taints: []corev1.Taint{
			{
				Key:    "app",
				Value:  "frontend",
				Effect: "NoSchedule",
			},
		},
	}

	got, err := client.UpdateKubernetesClusterPool("e733ea47-cc80-443b-b3f2-cccfe7a61ef5", "fad8638d-efac-41e0-8787-23d37d845685", updatePool)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := KubernetesPool{
		ID:            "fad8638d-efac-41e0-8787-23d37d845685",
		Count:         3,
		Size:          "g4s.kube.small",
		InstanceNames: []string{"k3s-second-cluster-5359-217631-node-pool-b786-3ez7r", "k3s-second-cluster-5359-217631-node-pool-b786-3ez7r", "k3s-second-cluster-5359-217631-node-pool-b786-3ez7r"},
		Instances:     []KubernetesInstance{},
		Labels: map[string]string{
			"label1": "label-result",
		},
		Taints: []corev1.Taint{
			{
				Key:    "app",
				Value:  "frontend",
				Effect: "NoSchedule",
			},
		},
		PublicIPNodePool: false,
	}

	if got.ID != expected.ID {
		t.Errorf("Expected %+v, got %+v", expected.ID, got.ID)
		return
	}

	if got.Count != expected.Count {
		t.Errorf("Expected %+v, got %+v", expected.Count, got.Count)
		return
	}

	if got.Size != expected.Size {
		t.Errorf("Expected %+v, got %+v", expected.Size, got.Size)
		return
	}

	if len(got.InstanceNames) != len(expected.InstanceNames) {
		t.Errorf("Expected %+v, got %+v", len(expected.InstanceNames), len(got.InstanceNames))
		return
	}

	if !reflect.DeepEqual(got.Labels, expected.Labels) {
		t.Errorf("Expected %+v, got %+v", expected.Labels, got.Labels)
	}

	if !reflect.DeepEqual(got.Taints, expected.Taints) {
		t.Errorf("Expected %+v, got %+v", expected.Taints, got.Taints)
	}
}

func TestDeleteKubernetesPoolInstance(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/kubernetes/clusters/e733ea47-cc80-443b-b3f2-cccfe7a61ef5/pools/fad8638d-efac-41e0-8787-23d37d845685/instances/15e0a7dd-744e-4558-8113-2192e4eca040": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteKubernetesClusterPoolInstance("e733ea47-cc80-443b-b3f2-cccfe7a61ef5", "fad8638d-efac-41e0-8787-23d37d845685", "15e0a7dd-744e-4558-8113-2192e4eca040")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestListKubernetesClusterPools(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method: "GET",
		Path:   "/v2/kubernetes/clusters/k8s-1/pools",
		Response: `[{"id":"pool-1","count":2,"size":"g4s.kube.small","instance_names":["node-a","node-b"],"labels":{"tier":"web"},
			"taints":[{"key":"dedicated","value":"web","effect":"NoSchedule"}],"public_ip_node_pool":true}]`,
	})
	got, err := client.ListKubernetesClusterPools("k8s-1")
	if err != nil {
		t.Fatal(err)
	}
	want := []KubernetesPool{{
		ID: "pool-1", Count: 2, Size: "g4s.kube.small", InstanceNames: []string{"node-a", "node-b"},
		Labels:           map[string]string{"tier": "web"},
		Taints:           []corev1.Taint{{Key: "dedicated", Value: "web", Effect: corev1.TaintEffectNoSchedule}},
		PublicIPNodePool: true,
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestCreateKubernetesClusterPoolRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method: "POST",
		Path:   "/v2/kubernetes/clusters/k8s-1/pools",
		// The region always comes from the client, whatever the config says.
		Body:     `{"region":"TEST","id":"pool-1","count":3,"size":"g4s.kube.small","labels":{"tier":"web"},"taints":[{"key":"dedicated","value":"web","effect":"NoSchedule"}],"public_ip_node_pool":true}`,
		Response: `{"id":"pool-1","result":"success"}`,
	})
	got, err := client.CreateKubernetesClusterPool("k8s-1", &KubernetesClusterPoolConfig{
		Region:           "LON1",
		ID:               "pool-1",
		Count:            3,
		Size:             "g4s.kube.small",
		Labels:           map[string]string{"tier": "web"},
		Taints:           []corev1.Taint{{Key: "dedicated", Value: "web", Effect: corev1.TaintEffectNoSchedule}},
		PublicIPNodePool: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &SimpleResponse{ID: "pool-1", Result: ResultSuccess}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestGetKubernetesClusterPoolRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/kubernetes/clusters/k8s-1/pools/pool-1", Response: `{"id":"pool-1","count":1,"size":"g4s.kube.small"}`})
	got, err := client.GetKubernetesClusterPool("k8s-1", "pool-1")
	if err != nil {
		t.Fatal(err)
	}
	want := &KubernetesPool{ID: "pool-1", Count: 1, Size: "g4s.kube.small"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestFindKubernetesClusterPool(t *testing.T) {
	list := `[{"id":"pool-12"},{"id":"pool-23"},{"id":"pool-1"},{"id":"pool-14"}]`
	tests := []struct {
		search  string
		wantID  string
		wantErr error
	}{
		{search: "pool-1", wantID: "pool-1"},
		{search: "23", wantID: "pool-23"},
		{search: "pool-", wantErr: MultipleMatchesError},
		{search: "POOL-1", wantErr: ZeroMatchesError},
	}
	for _, tt := range tests {
		t.Run(tt.search, func(t *testing.T) {
			client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/kubernetes/clusters/k8s-1/pools", Response: list})
			got, err := client.FindKubernetesClusterPool("k8s-1", tt.search)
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
				t.Errorf("got pool %q, want %q", got.ID, tt.wantID)
			}
		})
	}
}

func TestUpdateKubernetesClusterPoolRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "PUT",
		Path:     "/v2/kubernetes/clusters/k8s-1/pools/pool-1",
		Body:     `{"count":4,"size":"g4s.kube.medium","labels":{"tier":"web"},"taints":[],"region":"LON1"}`,
		Response: `{"id":"pool-1","count":4,"size":"g4s.kube.medium","labels":{"tier":"web"}}`,
	})
	got, err := client.UpdateKubernetesClusterPool("k8s-1", "pool-1", &KubernetesClusterPoolUpdateConfig{
		Count:  intPtr(4),
		Size:   "g4s.kube.medium",
		Labels: map[string]string{"tier": "web"},
		Taints: []corev1.Taint{},
		Region: "LON1",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &KubernetesPool{ID: "pool-1", Count: 4, Size: "g4s.kube.medium", Labels: map[string]string{"tier": "web"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDeleteKubernetesClusterPoolRequests(t *testing.T) {
	t.Run("pool", func(t *testing.T) {
		client := newTestClient(t, apiCall{Method: "DELETE", Path: "/v2/kubernetes/clusters/k8s-1/pools/pool-1", Response: `{"result":"success"}`})
		got, err := client.DeleteKubernetesClusterPool("k8s-1", "pool-1")
		if err != nil {
			t.Fatal(err)
		}
		if got.Result != ResultSuccess {
			t.Errorf("got result %q, want %q", got.Result, ResultSuccess)
		}
	})
	t.Run("instance", func(t *testing.T) {
		client := newTestClient(t, apiCall{Method: "DELETE", Path: "/v2/kubernetes/clusters/k8s-1/pools/pool-1/instances/node-a", Response: `{"result":"success"}`})
		got, err := client.DeleteKubernetesClusterPoolInstance("k8s-1", "pool-1", "node-a")
		if err != nil {
			t.Fatal(err)
		}
		if got.Result != ResultSuccess {
			t.Errorf("got result %q, want %q", got.Result, ResultSuccess)
		}
	})
}

func TestGetKubernetesClusterPoolNotFound(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/kubernetes/clusters/k8s-1/pools/pool-9",
		Status:   404,
		Response: `{"code":"database_cluster_pool_not_found","reason":"pool not found"}`,
	})
	if _, err := client.GetKubernetesClusterPool("k8s-1", "pool-9"); !errors.Is(err, DatabaseClusterPoolNotFoundError) {
		t.Errorf("got error %v, want %v", err, DatabaseClusterPoolNotFoundError)
	}
}

func TestKubernetesClusterPoolFailures(t *testing.T) {
	assertCallFailures(t, internalErrorV2Body, InternalServerError, []failingCall{
		{
			name: "ListKubernetesClusterPools",
			call: apiCall{Method: "GET", Path: "/v2/kubernetes/clusters/k8s-1/pools"},
			run:  func(c *Client) error { _, err := c.ListKubernetesClusterPools("k8s-1"); return err },
		},
		{
			name: "FindKubernetesClusterPool",
			call: apiCall{Method: "GET", Path: "/v2/kubernetes/clusters/k8s-1/pools"},
			run:  func(c *Client) error { _, err := c.FindKubernetesClusterPool("k8s-1", "pool-1"); return err },
		},
		{
			name: "CreateKubernetesClusterPool",
			call: apiCall{Method: "POST", Path: "/v2/kubernetes/clusters/k8s-1/pools", Body: `{"region":"TEST","id":"pool-1","taints":null}`},
			run: func(c *Client) error {
				_, err := c.CreateKubernetesClusterPool("k8s-1", &KubernetesClusterPoolConfig{ID: "pool-1"})
				return err
			},
		},
		{
			name: "GetKubernetesClusterPool",
			call: apiCall{Method: "GET", Path: "/v2/kubernetes/clusters/k8s-1/pools/pool-1"},
			run:  func(c *Client) error { _, err := c.GetKubernetesClusterPool("k8s-1", "pool-1"); return err },
		},
		{
			name: "UpdateKubernetesClusterPool",
			call: apiCall{Method: "PUT", Path: "/v2/kubernetes/clusters/k8s-1/pools/pool-1", Body: `{"size":"g4s.kube.medium","taints":null}`},
			run: func(c *Client) error {
				_, err := c.UpdateKubernetesClusterPool("k8s-1", "pool-1", &KubernetesClusterPoolUpdateConfig{Size: "g4s.kube.medium"})
				return err
			},
		},
		{
			name: "DeleteKubernetesClusterPool",
			call: apiCall{Method: "DELETE", Path: "/v2/kubernetes/clusters/k8s-1/pools/pool-1"},
			run:  func(c *Client) error { _, err := c.DeleteKubernetesClusterPool("k8s-1", "pool-1"); return err },
		},
		{
			name: "DeleteKubernetesClusterPoolInstance",
			call: apiCall{Method: "DELETE", Path: "/v2/kubernetes/clusters/k8s-1/pools/pool-1/instances/node-a"},
			run: func(c *Client) error {
				_, err := c.DeleteKubernetesClusterPoolInstance("k8s-1", "pool-1", "node-a")
				return err
			},
		},
	})
}
