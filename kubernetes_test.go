package civogo

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestListKubernetesClusters(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/kubernetes/clusters": `{"page":1,"per_page":20,"pages":1,"items":[{
		  "id": "69a23478-a89e-41d2-97b1-6f4c341cee70",
		  "name": "your-cluster-name",
		  "version": "2",
		  "status": "ACTIVE",
		  "ready": true,
		  "num_target_nodes": 1,
		  "target_nodes_size": "g2.xsmall",
		  "built_at": "2019-09-23T13:04:23.000+01:00",
		  "kubeconfig": "YAML_VERSION_OF_KUBECONFIG_HERE\n",
		  "kubernetes_version": "0.8.1",
		  "api_endpoint": "https://your.cluster.ip.address:6443",
		  "master_ip": "your.cluster.ip.address",
		  "dns_entry": "69a23478-a89e-41d2-97b1-6f4c341cee70.k8s.civo.com",
		  "tags": [],
		  "created_at": "2019-09-23T13:02:59.000+01:00",
		  "firewall_id": "42118911-44c2-4cab-ad77-bcae062815b3",
		  "instances": [{
			"hostname": "kube-master-HEXDIGITS",
			"size": "g2.xsmall",
			"region": "lon1",
			"created_at": "2019-09-23T13:03:00.000+01:00",
			"status": "ACTIVE",
			"firewall_id": "5f0ba9ed-5ca7-4e14-9a09-449a84196d64",
			"public_ip": "your.cluster.ip.address",
			"tags": ["civo-kubernetes:installed", "civo-kubernetes:master"]
		  }],
			"required_pools": [
        {"id": "d6e52d2a-9199-4b04-9118-0559e4d0ce63", "size": "g3.k3s.xsmall","count": 1},
        {"id": "fc432d8c-c3ab-4716-8ab0-d2164b932da7", "size": "g4s.kube.medium", "count": 2}
    ],
		  "installed_applications": [{
			"application": "Traefik",
			"title": null,
			"version": "(default)",
			"dependencies": null,
			"maintainer": "@Rancher_Labs",
			"description": "A reverse proxy/load-balancer that's easy, dynamic, automatic, fast, full-featured, open source, production proven and provides metrics.",
			"post_install": "Some documentation here\n",
			"installed": true,
			"url": "https://traefik.io",
			"category": "architecture",
			"updated_at": "2019-09-23T13:02:59.000+01:00",
			"image_url": "https://api.civo.com/k3s-marketplace/traefik.png",
			"plan": null,
			"configuration": {}
		  }],
			"cni_plugin": "flannel",
			"ccm_installed": "true",
			"volume_type": "standard"
		}]}`,
	})
	defer server.Close()
	got, err := client.ListKubernetesClusters()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	buildAt, _ := time.Parse(time.RFC3339, "2019-09-23T13:04:23.000+01:00")
	createAt, _ := time.Parse(time.RFC3339, "2019-09-23T13:02:59.000+01:00")
	createAtInstance, _ := time.Parse(time.RFC3339, "2019-09-23T13:03:00.000+01:00")
	updateAt, _ := time.Parse(time.RFC3339, "2019-09-23T13:02:59.000+01:00")

	// The SDK auto-paginates: the merged response always reports
	// Page=1, Pages=1, PerPage=len(Items) — see paginateAll in pagination.go.
	expected := &PaginatedKubernetesClusters{
		Page:    1,
		PerPage: 1,
		Pages:   1,
		Items: []KubernetesCluster{
			{
				ID:                "69a23478-a89e-41d2-97b1-6f4c341cee70",
				Name:              "your-cluster-name",
				Version:           "2",
				Status:            "ACTIVE",
				BuiltAt:           buildAt,
				Ready:             true,
				NumTargetNode:     1,
				TargetNodeSize:    "g2.xsmall",
				KubeConfig:        "YAML_VERSION_OF_KUBECONFIG_HERE\n",
				KubernetesVersion: "0.8.1",
				APIEndPoint:       "https://your.cluster.ip.address:6443",
				MasterIP:          "your.cluster.ip.address",
				DNSEntry:          "69a23478-a89e-41d2-97b1-6f4c341cee70.k8s.civo.com",
				CreatedAt:         createAt,
				Tags:              []string{},
				FirewallID:        "42118911-44c2-4cab-ad77-bcae062815b3",
				Instances: []KubernetesInstance{{
					Hostname:   "kube-master-HEXDIGITS",
					Size:       "g2.xsmall",
					Region:     "lon1",
					CreatedAt:  createAtInstance,
					Status:     "ACTIVE",
					FirewallID: "5f0ba9ed-5ca7-4e14-9a09-449a84196d64",
					PublicIP:   "your.cluster.ip.address",
					Tags:       []string{"civo-kubernetes:installed", "civo-kubernetes:master"},
				}},
				RequiredPools: []RequiredPools{
					{
						ID:    "d6e52d2a-9199-4b04-9118-0559e4d0ce63",
						Size:  "g3.k3s.xsmall",
						Count: 1,
					},
					{
						ID:    "fc432d8c-c3ab-4716-8ab0-d2164b932da7",
						Size:  "g4s.kube.medium",
						Count: 2,
					},
				},
				InstalledApplications: []KubernetesInstalledApplication{{
					Application:   "Traefik",
					Version:       "(default)",
					Maintainer:    "@Rancher_Labs",
					Description:   "A reverse proxy/load-balancer that's easy, dynamic, automatic, fast, full-featured, open source, production proven and provides metrics.",
					PostInstall:   "Some documentation here\n",
					URL:           "https://traefik.io",
					UpdatedAt:     updateAt,
					Installed:     true,
					Category:      "architecture",
					ImageURL:      "https://api.civo.com/k3s-marketplace/traefik.png",
					Configuration: map[string]ApplicationConfiguration{},
				}},
				CNIPlugin:    "flannel",
				CCMInstalled: "true",
				VolumeType:   "standard",
			},
		},
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

// newClientForTestingExactPaths is like NewClientForTesting but matches request
// paths exactly, so /v2/kubernetes/clusters and /v2/kubernetes/clusters/<id> get
// their own responses. It also counts the requests per path.
func newClientForTestingExactPaths(t *testing.T, responses map[string]string) (*Client, *httptest.Server, map[string]int) {
	t.Helper()
	calls := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		calls[req.URL.Path]++
		body, ok := responses[req.URL.Path]
		if !ok {
			rw.WriteHeader(http.StatusNotFound)
			rw.Write([]byte(`{"code":"not_found","reason":"no such path in test"}`))
			return
		}
		rw.Write([]byte(body))
	}))
	client, err := NewClientForTestingWithServer(server)
	if err != nil {
		t.Fatal(err)
	}
	return client, server, calls
}

// testClusterJSON is a minimal cluster as the API returns it.
func testClusterJSON(id, name, kubeconfig string) string {
	return `{"id": "` + id + `", "name": "` + name + `", "status": "ACTIVE", "ready": true, "kubeconfig": ` + kubeconfig + `}`
}

// newFindKubernetesClusterServer answers like the API does since the list
// endpoint stopped returning kubeconfigs: the list has no kubeconfig, each
// single-cluster GET has one.
func newFindKubernetesClusterServer(t *testing.T) (*Client, *httptest.Server, map[string]int) {
	t.Helper()
	const first = "69a23478-a89e-41d2-97b1-6f4c341cee70"
	const second = "d1cd0b71-5da1-492e-9d0d-a46ccdaae2fa"
	return newClientForTestingExactPaths(t, map[string]string{
		"/v2/kubernetes/clusters": `{"page":1,"per_page":20,"pages":1,"items":[` +
			testClusterJSON(first, "your-first-cluster-name", "null") + `,` +
			testClusterJSON(second, "your-second-cluster-name", "null") + `]}`,
		"/v2/kubernetes/clusters/" + first:  testClusterJSON(first, "your-first-cluster-name", `"KUBECONFIG_OF_FIRST\n"`),
		"/v2/kubernetes/clusters/" + second: testClusterJSON(second, "your-second-cluster-name", `"KUBECONFIG_OF_SECOND\n"`),
	})
}

func TestFindKubernetesCluster(t *testing.T) {
	client, server, calls := newFindKubernetesClusterServer(t)
	defer server.Close()

	tests := []struct {
		search         string
		wantID         string
		wantKubeConfig string
	}{
		{search: "69a23478", wantID: "69a23478-a89e-41d2-97b1-6f4c341cee70", wantKubeConfig: "KUBECONFIG_OF_FIRST\n"},
		{search: "d1cd0b71", wantID: "d1cd0b71-5da1-492e-9d0d-a46ccdaae2fa", wantKubeConfig: "KUBECONFIG_OF_SECOND\n"},
		{search: "first", wantID: "69a23478-a89e-41d2-97b1-6f4c341cee70", wantKubeConfig: "KUBECONFIG_OF_FIRST\n"},
		{search: "YOUR-FIRST-CLUSTER-NAME", wantID: "69a23478-a89e-41d2-97b1-6f4c341cee70", wantKubeConfig: "KUBECONFIG_OF_FIRST\n"},
		{search: "second", wantID: "d1cd0b71-5da1-492e-9d0d-a46ccdaae2fa", wantKubeConfig: "KUBECONFIG_OF_SECOND\n"},
	}
	for _, tt := range tests {
		got, err := client.FindKubernetesCluster(tt.search)
		if err != nil {
			t.Fatalf("FindKubernetesCluster(%q) error: %v", tt.search, err)
		}
		if got.ID != tt.wantID {
			t.Errorf("FindKubernetesCluster(%q) ID = %s, want %s", tt.search, got.ID, tt.wantID)
		}
		if got.KubeConfig != tt.wantKubeConfig {
			t.Errorf("FindKubernetesCluster(%q) KubeConfig = %q, want %q (fetched from the single-cluster endpoint)", tt.search, got.KubeConfig, tt.wantKubeConfig)
		}
	}
	if calls["/v2/kubernetes/clusters/69a23478-a89e-41d2-97b1-6f4c341cee70"] != 3 {
		t.Errorf("expected 3 single-cluster GETs for the first cluster, got %d", calls["/v2/kubernetes/clusters/69a23478-a89e-41d2-97b1-6f4c341cee70"])
	}

	_, err := client.FindKubernetesCluster("cluster")
	if err == nil || err.Error() != "MultipleMatchesError: unable to find cluster because there were multiple matches" {
		t.Errorf("Expected %s, got %v", "unable to find cluster because there were multiple matches", err)
	}

	_, err = client.FindKubernetesCluster("missing")
	if err == nil || err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected %s, got %v", "unable to find missing, zero matches", err)
	}
}

func TestNewKubernetesClusters(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/kubernetes/clusters": `{
		  "id": "69a23478-a89e-41d2-97b1-6f4c341cee70",
		  "name": "your-cluster-name",
		  "version": "2",
		  "status": "ACTIVE",
		  "ready": true,
		  "num_target_nodes": 1,
		  "target_nodes_size": "g2.xsmall",
		  "built_at": "2019-09-23T13:04:23.000+01:00",
		  "kubeconfig": "YAML_VERSION_OF_KUBECONFIG_HERE\n",
		  "kubernetes_version": "0.8.1",
		  "api_endpoint": "https://your.cluster.ip.address:6443",
		  "master_ip": "your.cluster.ip.address",
		  "dns_entry": "69a23478-a89e-41d2-97b1-6f4c341cee70.k8s.civo.com",
		  "tags": [],
		  "created_at": "2019-09-23T13:02:59.000+01:00",
		  "firewall_id": "42118911-44c2-4cab-ad77-bcae062815b3",
		  "instances": [{
			"hostname": "kube-master-HEXDIGITS",
			"size": "g2.xsmall",
			"region": "lon1",
			"created_at": "2019-09-23T13:03:00.000+01:00",
			"status": "ACTIVE",
			"firewall_id": "5f0ba9ed-5ca7-4e14-9a09-449a84196d64",
			"public_ip": "your.cluster.ip.address",
			"tags": ["civo-kubernetes:installed", "civo-kubernetes:master"]
		  }],
		  "installed_applications": [{
			"application": "Traefik",
			"title": null,
			"version": "(default)",
			"dependencies": null,
			"maintainer": "@Rancher_Labs",
			"description": "A reverse proxy/load-balancer that's easy, dynamic, automatic, fast, full-featured, open source, production proven and provides metrics.",
			"post_install": "Some documentation here\n",
			"installed": true,
			"url": "https://traefik.io",
			"category": "architecture",
			"updated_at": "2019-09-23T13:02:59.000+01:00",
			"image_url": "https://api.civo.com/k3s-marketplace/traefik.png",
			"plan": null,
			"configuration": {}
		  }],
			"cni_plugin": "flannel",
			"volume_type": "encrypted-standard"
		}`,
	})
	defer server.Close()

	cfg := &KubernetesClusterConfig{
		Name:              "your-cluster-name",
		Tags:              "",
		KubernetesVersion: "0.8.1",
		NumTargetNodes:    3,
		TargetNodesSize:   "g2.xsmall",
		Applications:      "traefik",
		VolumeType:        "encrypted-standard",
	}
	got, err := client.NewKubernetesClusters(cfg)

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	buildAt, _ := time.Parse(time.RFC3339, "2019-09-23T13:04:23.000+01:00")
	createAt, _ := time.Parse(time.RFC3339, "2019-09-23T13:02:59.000+01:00")
	createAtInstance, _ := time.Parse(time.RFC3339, "2019-09-23T13:03:00.000+01:00")
	updateAt, _ := time.Parse(time.RFC3339, "2019-09-23T13:02:59.000+01:00")

	expected := &KubernetesCluster{
		ID:                "69a23478-a89e-41d2-97b1-6f4c341cee70",
		Name:              "your-cluster-name",
		Version:           "2",
		Status:            "ACTIVE",
		BuiltAt:           buildAt,
		Ready:             true,
		NumTargetNode:     1,
		TargetNodeSize:    "g2.xsmall",
		KubeConfig:        "YAML_VERSION_OF_KUBECONFIG_HERE\n",
		KubernetesVersion: "0.8.1",
		APIEndPoint:       "https://your.cluster.ip.address:6443",
		MasterIP:          "your.cluster.ip.address",
		DNSEntry:          "69a23478-a89e-41d2-97b1-6f4c341cee70.k8s.civo.com",
		CreatedAt:         createAt,
		Tags:              []string{},
		FirewallID:        "42118911-44c2-4cab-ad77-bcae062815b3",
		Instances: []KubernetesInstance{{
			Hostname:   "kube-master-HEXDIGITS",
			Size:       "g2.xsmall",
			Region:     "lon1",
			CreatedAt:  createAtInstance,
			Status:     "ACTIVE",
			FirewallID: "5f0ba9ed-5ca7-4e14-9a09-449a84196d64",
			PublicIP:   "your.cluster.ip.address",
			Tags:       []string{"civo-kubernetes:installed", "civo-kubernetes:master"},
		}},
		InstalledApplications: []KubernetesInstalledApplication{{
			Application:   "Traefik",
			Version:       "(default)",
			Maintainer:    "@Rancher_Labs",
			Description:   "A reverse proxy/load-balancer that's easy, dynamic, automatic, fast, full-featured, open source, production proven and provides metrics.",
			PostInstall:   "Some documentation here\n",
			URL:           "https://traefik.io",
			UpdatedAt:     updateAt,
			Installed:     true,
			Category:      "architecture",
			ImageURL:      "https://api.civo.com/k3s-marketplace/traefik.png",
			Configuration: map[string]ApplicationConfiguration{},
		}},
		CNIPlugin:  "flannel",
		VolumeType: "encrypted-standard",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestGetKubernetesClusters(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/kubernetes/clusters/69a23478-a89e-41d2-97b1-6f4c341cee70": `{
		  "id": "69a23478-a89e-41d2-97b1-6f4c341cee70",
		  "name": "your-cluster-name",
		  "version": "2",
		  "status": "ACTIVE",
		  "ready": true,
		  "num_target_nodes": 1,
		  "target_nodes_size": "g2.xsmall",
		  "built_at": "2019-09-23T13:04:23.000+01:00",
		  "kubeconfig": "YAML_VERSION_OF_KUBECONFIG_HERE\n",
		  "kubernetes_version": "0.8.1",
		  "api_endpoint": "https://your.cluster.ip.address:6443",
		  "master_ip": "your.cluster.ip.address",
		  "dns_entry": "69a23478-a89e-41d2-97b1-6f4c341cee70.k8s.civo.com",
		  "tags": [],
		  "created_at": "2019-09-23T13:02:59.000+01:00",
		  "firewall_id": "42118911-44c2-4cab-ad77-bcae062815b3",
		  "instances": [{
			"hostname": "kube-master-HEXDIGITS",
			"size": "g2.xsmall",
			"region": "lon1",
			"created_at": "2019-09-23T13:03:00.000+01:00",
			"status": "ACTIVE",
			"firewall_id": "5f0ba9ed-5ca7-4e14-9a09-449a84196d64",
			"public_ip": "your.cluster.ip.address",
			"tags": ["civo-kubernetes:installed", "civo-kubernetes:master"]
		  }],
		  "installed_applications": [{
			"application": "Traefik",
			"title": null,
			"version": "(default)",
			"dependencies": null,
			"maintainer": "@Rancher_Labs",
			"description": "A reverse proxy/load-balancer that's easy, dynamic, automatic, fast, full-featured, open source, production proven and provides metrics.",
			"post_install": "Some documentation here\n",
			"installed": true,
			"url": "https://traefik.io",
			"category": "architecture",
			"updated_at": "2019-09-23T13:02:59.000+01:00",
			"image_url": "https://api.civo.com/k3s-marketplace/traefik.png",
			"plan": null,
			"configuration": {}
		  }],
			"cni_plugin": "flannel",
			"ccm_installed": "false"
		}`,
	})
	defer server.Close()

	got, err := client.GetKubernetesCluster("69a23478-a89e-41d2-97b1-6f4c341cee70")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	buildAt, _ := time.Parse(time.RFC3339, "2019-09-23T13:04:23.000+01:00")
	createAt, _ := time.Parse(time.RFC3339, "2019-09-23T13:02:59.000+01:00")
	createAtInstance, _ := time.Parse(time.RFC3339, "2019-09-23T13:03:00.000+01:00")
	updateAt, _ := time.Parse(time.RFC3339, "2019-09-23T13:02:59.000+01:00")

	expected := &KubernetesCluster{
		ID:                "69a23478-a89e-41d2-97b1-6f4c341cee70",
		Name:              "your-cluster-name",
		Version:           "2",
		Status:            "ACTIVE",
		BuiltAt:           buildAt,
		Ready:             true,
		NumTargetNode:     1,
		TargetNodeSize:    "g2.xsmall",
		KubeConfig:        "YAML_VERSION_OF_KUBECONFIG_HERE\n",
		KubernetesVersion: "0.8.1",
		APIEndPoint:       "https://your.cluster.ip.address:6443",
		MasterIP:          "your.cluster.ip.address",
		DNSEntry:          "69a23478-a89e-41d2-97b1-6f4c341cee70.k8s.civo.com",
		CreatedAt:         createAt,
		Tags:              []string{},
		FirewallID:        "42118911-44c2-4cab-ad77-bcae062815b3",
		Instances: []KubernetesInstance{{
			Hostname:   "kube-master-HEXDIGITS",
			Size:       "g2.xsmall",
			Region:     "lon1",
			CreatedAt:  createAtInstance,
			Status:     "ACTIVE",
			FirewallID: "5f0ba9ed-5ca7-4e14-9a09-449a84196d64",
			PublicIP:   "your.cluster.ip.address",
			Tags:       []string{"civo-kubernetes:installed", "civo-kubernetes:master"},
		}},
		InstalledApplications: []KubernetesInstalledApplication{{
			Application:   "Traefik",
			Version:       "(default)",
			Maintainer:    "@Rancher_Labs",
			Description:   "A reverse proxy/load-balancer that's easy, dynamic, automatic, fast, full-featured, open source, production proven and provides metrics.",
			PostInstall:   "Some documentation here\n",
			URL:           "https://traefik.io",
			UpdatedAt:     updateAt,
			Installed:     true,
			Category:      "architecture",
			ImageURL:      "https://api.civo.com/k3s-marketplace/traefik.png",
			Configuration: map[string]ApplicationConfiguration{},
		}},
		CNIPlugin:    "flannel",
		CCMInstalled: "false",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestUpdateKubernetesClusters(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/kubernetes/clusters/69a23478-a89e-41d2-97b1-6f4c341cee70": `{
		  "id": "69a23478-a89e-41d2-97b1-6f4c341cee70",
		  "name": "cluster-name",
		  "version": "2",
		  "status": "ACTIVE",
		  "ready": true,
		  "num_target_nodes": 6,
		  "target_nodes_size": "g2.xsmall",
		  "built_at": "2019-09-23T13:04:23.000+01:00",
		  "kubeconfig": "YAML_VERSION_OF_KUBECONFIG_HERE\n",
		  "kubernetes_version": "0.8.1",
		  "api_endpoint": "https://your.cluster.ip.address:6443",
		  "master_ip": "your.cluster.ip.address",
		  "dns_entry": "69a23478-a89e-41d2-97b1-6f4c341cee70.k8s.civo.com",
		  "tags": [],
		  "created_at": "2019-09-23T13:02:59.000+01:00",
		  "firewall_id": "42118911-44c2-4cab-ad77-bcae062815b3",
		  "instances": [{
			"hostname": "kube-master-HEXDIGITS",
			"size": "g2.xsmall",
			"region": "lon1",
			"created_at": "2019-09-23T13:03:00.000+01:00",
			"status": "ACTIVE",
			"firewall_id": "5f0ba9ed-5ca7-4e14-9a09-449a84196d64",
			"public_ip": "your.cluster.ip.address",
			"tags": ["civo-kubernetes:installed", "civo-kubernetes:master"]
		  }],
		  "installed_applications": [{
			"application": "Traefik",
			"title": null,
			"version": "(default)",
			"dependencies": null,
			"maintainer": "@Rancher_Labs",
			"description": "A reverse proxy/load-balancer that's easy, dynamic, automatic, fast, full-featured, open source, production proven and provides metrics.",
			"post_install": "Some documentation here\n",
			"installed": true,
			"url": "https://traefik.io",
			"category": "architecture",
			"updated_at": "2019-09-23T13:02:59.000+01:00",
			"image_url": "https://api.civo.com/k3s-marketplace/traefik.png",
			"plan": null,
			"configuration": {}
		  }],
			"cni_plugin": "flannel"
		}`,
	})
	defer server.Close()

	cfg := &KubernetesClusterConfig{
		Name:           "cluster-name",
		NumTargetNodes: 6,
	}

	got, err := client.UpdateKubernetesCluster("69a23478-a89e-41d2-97b1-6f4c341cee70", cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	buildAt, _ := time.Parse(time.RFC3339, "2019-09-23T13:04:23.000+01:00")
	createAt, _ := time.Parse(time.RFC3339, "2019-09-23T13:02:59.000+01:00")
	createAtInstance, _ := time.Parse(time.RFC3339, "2019-09-23T13:03:00.000+01:00")
	updateAt, _ := time.Parse(time.RFC3339, "2019-09-23T13:02:59.000+01:00")

	expected := &KubernetesCluster{
		ID:                "69a23478-a89e-41d2-97b1-6f4c341cee70",
		Name:              "cluster-name",
		Version:           "2",
		Status:            "ACTIVE",
		BuiltAt:           buildAt,
		Ready:             true,
		NumTargetNode:     6,
		TargetNodeSize:    "g2.xsmall",
		KubeConfig:        "YAML_VERSION_OF_KUBECONFIG_HERE\n",
		KubernetesVersion: "0.8.1",
		APIEndPoint:       "https://your.cluster.ip.address:6443",
		MasterIP:          "your.cluster.ip.address",
		DNSEntry:          "69a23478-a89e-41d2-97b1-6f4c341cee70.k8s.civo.com",
		CreatedAt:         createAt,
		Tags:              []string{},
		FirewallID:        "42118911-44c2-4cab-ad77-bcae062815b3",
		Instances: []KubernetesInstance{{
			Hostname:   "kube-master-HEXDIGITS",
			Size:       "g2.xsmall",
			Region:     "lon1",
			CreatedAt:  createAtInstance,
			Status:     "ACTIVE",
			FirewallID: "5f0ba9ed-5ca7-4e14-9a09-449a84196d64",
			PublicIP:   "your.cluster.ip.address",
			Tags:       []string{"civo-kubernetes:installed", "civo-kubernetes:master"},
		}},
		InstalledApplications: []KubernetesInstalledApplication{{
			Application:   "Traefik",
			Version:       "(default)",
			Maintainer:    "@Rancher_Labs",
			Description:   "A reverse proxy/load-balancer that's easy, dynamic, automatic, fast, full-featured, open source, production proven and provides metrics.",
			PostInstall:   "Some documentation here\n",
			URL:           "https://traefik.io",
			UpdatedAt:     updateAt,
			Installed:     true,
			Category:      "architecture",
			ImageURL:      "https://api.civo.com/k3s-marketplace/traefik.png",
			Configuration: map[string]ApplicationConfiguration{},
		}},
		CNIPlugin: "flannel",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestKubernetesMarketplaceApplication(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/kubernetes/applications": `[{
		  "name": "MariaDB",
		  "title": null,
		  "version": "10.4.7",
		  "default": null,
		  "dependencies": ["Longhorn"],
		  "maintainer": "hello@civo.com",
		  "description": "MariaDB is a community-developed fork of MySQL intended to remain free under the GNU GPL.",
		  "post_install": "Instructions go here\n",
		  "url": "https://mariadb.com",
		  "category": "database",
		  "image_url": "https://api.civo.com/k3s-marketplace/mariadb.png",
		  "plans": [{
			"label": "5GB",
			"configuration": {
			  "VOLUME_SIZE": {
				"value": "5Gi"
			  }
			}
		  }, {
			"label": "10GB",
			"configuration": {
			  "VOLUME_SIZE": {
				"value": "10Gi"
			  }
			}
		  }]
		}]`,
	})
	defer server.Close()
	got, err := client.ListKubernetesMarketplaceApplications()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := []KubernetesMarketplaceApplication{{
		Name:         "MariaDB",
		Version:      "10.4.7",
		Dependencies: []string{"Longhorn"},
		Maintainer:   "hello@civo.com",
		Description:  "MariaDB is a community-developed fork of MySQL intended to remain free under the GNU GPL.",
		PostInstall:  "Instructions go here\n",
		URL:          "https://mariadb.com",
		Category:     "database",
		Plans: []KubernetesMarketplacePlan{{
			Label:         "5GB",
			Configuration: map[string]KubernetesPlanConfiguration{"VOLUME_SIZE": {Value: "5Gi"}},
		}, {
			Label:         "10GB",
			Configuration: map[string]KubernetesPlanConfiguration{"VOLUME_SIZE": {Value: "10Gi"}},
		}},
	}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteKubernetesClusters(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/kubernetes/clusters/12346": `{"result": "success"}`,
	})
	defer server.Close()
	got, err := client.DeleteKubernetesCluster("12346")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestRecycleKubernetesClusters(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/kubernetes/clusters/12346": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.RecycleKubernetesCluster("12346", "test-hostname")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestListAvailableKubernetesVersions(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/kubernetes/versions": `[
		  {
			"version": "0.9.1",
			"type": "stable",
			"default": true
		  },
		  {
			"version": "0.8.1",
			"type": "legacy"
		  }
		]`,
	})
	defer server.Close()
	got, err := client.ListAvailableKubernetesVersions()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := []KubernetesVersion{{
		Default: true,
		Type:    "stable",
		Version: "0.9.1",
	}, {
		Type:    "legacy",
		Version: "0.8.1",
	}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestListKubernetesClustersPaginates(t *testing.T) {
	client := newTestClient(t,
		apiCall{Method: "GET", Path: "/v2/kubernetes/clusters", Query: pagedListQuery(1), Response: `{"page":1,"per_page":100,"pages":2,"items":[{"id":"k8s-1","name":"first"}]}`},
		apiCall{Method: "GET", Path: "/v2/kubernetes/clusters", Query: pagedListQuery(2), Response: `{"page":2,"per_page":100,"pages":2,"items":[{"id":"k8s-2","name":"second"}]}`},
	)
	got, err := client.ListKubernetesClusters()
	if err != nil {
		t.Fatal(err)
	}
	want := &PaginatedKubernetesClusters{Page: 1, Pages: 1, PerPage: 2, Items: []KubernetesCluster{{ID: "k8s-1", Name: "first"}, {ID: "k8s-2", Name: "second"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestFindKubernetesClusterMatching(t *testing.T) {
	list := `{"page":1,"per_page":100,"pages":1,"items":[
		{"id":"k8s-1111","name":"prod-eu"},
		{"id":"k8s-2222","name":"prod-us"},
		{"id":"k8s-3333","name":"Prod"},
		{"id":"k8s-4444","name":"prod-apac"}
	]}`
	tests := []struct {
		search  string
		wantID  string
		wantErr error
	}{
		{search: "k8s-2222", wantID: "k8s-2222"},
		{search: "prod", wantID: "k8s-3333"},
		{search: "EU", wantID: "k8s-1111"},
		{search: "3333", wantID: "k8s-3333"},
		{search: "prod-", wantErr: MultipleMatchesError},
		{search: "staging", wantErr: ZeroMatchesError},
	}
	for _, tt := range tests {
		t.Run(tt.search, func(t *testing.T) {
			calls := []apiCall{{Method: "GET", Path: "/v2/kubernetes/clusters", Query: pagedListQuery(1), Response: list}}
			if tt.wantErr == nil {
				calls = append(calls, apiCall{Method: "GET", Path: "/v2/kubernetes/clusters/" + tt.wantID, Response: `{"id":"` + tt.wantID + `","kubeconfig":"config"}`})
			}
			client := newTestClient(t, calls...)
			got, err := client.FindKubernetesCluster(tt.search)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("got error %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.ID != tt.wantID || got.KubeConfig != "config" {
				t.Errorf("got cluster %q with kubeconfig %q, want %q with the fetched one", got.ID, got.KubeConfig, tt.wantID)
			}
		})
	}
}

func TestFindKubernetesClusterFailures(t *testing.T) {
	list := apiCall{Method: "GET", Path: "/v2/kubernetes/clusters", Query: pagedListQuery(1), Response: `{"pages":1,"items":[{"id":"k8s-1","name":"prod"}]}`}
	tests := []struct {
		name  string
		calls []apiCall
	}{
		{name: "list fails", calls: []apiCall{{Method: "GET", Path: "/v2/kubernetes/clusters", Query: pagedListQuery(1), Status: 500, Response: internalErrorV2Body}}},
		{name: "get fails", calls: []apiCall{list, {Method: "GET", Path: "/v2/kubernetes/clusters/k8s-1", Status: 500, Response: internalErrorV2Body}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, tt.calls...)
			if _, err := client.FindKubernetesCluster("prod"); !errors.Is(err, InternalServerError) {
				t.Errorf("got error %v, want %v", err, InternalServerError)
			}
		})
	}
}

func TestNewKubernetesClustersRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method: "POST",
		Path:   "/v2/kubernetes/clusters",
		// The region always comes from the client, whatever the config says.
		Body: `{"name":"prod","region":"TEST","cluster_type":"k3s","kubernetes_version":"1.30.0-k3s1","network_id":"net-1",
			"pools":[{"id":"pool-1","count":2,"size":"g4s.kube.small","taints":null}],"applications":"traefik","firewall_id":"fw-1","cni_plugin":"cilium"}`,
		Response: `{"id":"k8s-1","name":"prod","status":"BUILDING","cluster_type":"k3s","network_id":"net-1","firewall_id":"fw-1","cni_plugin":"cilium"}`,
	})
	got, err := client.NewKubernetesClusters(&KubernetesClusterConfig{
		Name:              "prod",
		Region:            "LON1",
		ClusterType:       "k3s",
		KubernetesVersion: "1.30.0-k3s1",
		NetworkID:         "net-1",
		Pools:             []KubernetesClusterPoolConfig{{ID: "pool-1", Count: 2, Size: "g4s.kube.small"}},
		Applications:      "traefik",
		FirewallID:        "fw-1",
		CNIPlugin:         "cilium",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &KubernetesCluster{ID: "k8s-1", Name: "prod", Status: "BUILDING", ClusterType: "k3s", NetworkID: "net-1", FirewallID: "fw-1", CNIPlugin: "cilium"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestGetKubernetesClusterRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/kubernetes/clusters/k8s-1",
		Response: `{"id":"k8s-1","name":"prod","ready":true,"kubeconfig":"config","pools":[{"id":"pool-1","count":2}],"created_at":"2026-10-20T08:55:00Z"}`,
	})
	got, err := client.GetKubernetesCluster("k8s-1")
	if err != nil {
		t.Fatal(err)
	}
	want := &KubernetesCluster{
		ID: "k8s-1", Name: "prod", Ready: true, KubeConfig: "config",
		Pools:     []KubernetesPool{{ID: "pool-1", Count: 2}},
		CreatedAt: time.Date(2026, 10, 20, 8, 55, 0, 0, time.UTC),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestGetKubernetesClusterNotFound(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/kubernetes/clusters/k8s-9",
		Status:   404,
		Response: `{"code":"database_kubernetes_cluster_not_found","reason":"cluster not found"}`,
	})
	if _, err := client.GetKubernetesCluster("k8s-9"); !errors.Is(err, DatabaseKubernetesClusterNotFoundError) {
		t.Errorf("got error %v, want %v", err, DatabaseKubernetesClusterNotFoundError)
	}
}

func TestUpdateKubernetesClusterRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "PUT",
		Path:     "/v2/kubernetes/clusters/k8s-1",
		Body:     `{"name":"prod-2","region":"TEST","kubernetes_version":"1.31.0-k3s1","firewall_id":"fw-2"}`,
		Response: `{"id":"k8s-1","name":"prod-2","kubernetes_version":"1.31.0-k3s1","firewall_id":"fw-2"}`,
	})
	got, err := client.UpdateKubernetesCluster("k8s-1", &KubernetesClusterConfig{Name: "prod-2", KubernetesVersion: "1.31.0-k3s1", FirewallID: "fw-2"})
	if err != nil {
		t.Fatal(err)
	}
	want := &KubernetesCluster{ID: "k8s-1", Name: "prod-2", KubernetesVersion: "1.31.0-k3s1", FirewallID: "fw-2"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListKubernetesMarketplaceApplicationsRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/kubernetes/applications",
		Response: `[{"name":"Redis","version":"7","maintainer":"civo","description":"cache","post_install":"","url":"https://redis.io","category":"database","plans":[{"label":"small","configuration":{"MEMORY":{"value":"1Gi"}}}]}]`,
	})
	got, err := client.ListKubernetesMarketplaceApplications()
	if err != nil {
		t.Fatal(err)
	}
	want := []KubernetesMarketplaceApplication{{
		Name: "Redis", Version: "7", Maintainer: "civo", Description: "cache", URL: "https://redis.io", Category: "database",
		Plans: []KubernetesMarketplacePlan{{Label: "small", Configuration: map[string]KubernetesPlanConfiguration{"MEMORY": {Value: "1Gi"}}}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDeleteKubernetesClusterRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "DELETE", Path: "/v2/kubernetes/clusters/k8s-1", Response: `{"result":"success"}`})
	got, err := client.DeleteKubernetesCluster("k8s-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Result != ResultSuccess {
		t.Errorf("got result %q, want %q", got.Result, ResultSuccess)
	}
}

func TestRecycleKubernetesClusterRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "POST",
		Path:     "/v2/kubernetes/clusters/k8s-1/recycle",
		Body:     `{"hostname":"node-a","region":"TEST"}`,
		Response: `{"result":"success"}`,
	})
	got, err := client.RecycleKubernetesCluster("k8s-1", "node-a")
	if err != nil {
		t.Fatal(err)
	}
	if got.Result != ResultSuccess {
		t.Errorf("got result %q, want %q", got.Result, ResultSuccess)
	}
}

func TestListAvailableKubernetesVersionsRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/kubernetes/versions",
		Response: `[{"label":"1.30","version":"1.30.0-k3s1","type":"stable","default":true,"clusterType":"k3s"},{"label":"1.29","version":"1.29.0-k3s1","type":"deprecated"}]`,
	})
	got, err := client.ListAvailableKubernetesVersions()
	if err != nil {
		t.Fatal(err)
	}
	want := []KubernetesVersion{
		{Label: "1.30", Version: "1.30.0-k3s1", Type: "stable", Default: true, ClusterType: "k3s"},
		{Label: "1.29", Version: "1.29.0-k3s1", Type: "deprecated"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListKubernetesClusterInstances(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "GET",
		Path:     "/v2/kubernetes/clusters/k8s-1/instances",
		Response: `[{"id":"i-1","hostname":"node-a","size":"g4s.kube.small","public_ip":"1.2.3.4"},{"id":"i-2","hostname":"node-b"}]`,
	})
	got, err := client.ListKubernetesClusterInstances("k8s-1")
	if err != nil {
		t.Fatal(err)
	}
	want := []Instance{{ID: "i-1", Hostname: "node-a", Size: "g4s.kube.small", PublicIP: "1.2.3.4"}, {ID: "i-2", Hostname: "node-b"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestFindKubernetesClusterInstance(t *testing.T) {
	list := `[{"id":"i-1111","hostname":"node-pool-a"},{"id":"i-2222","hostname":"node-pool-b"},{"id":"i-3333","hostname":"Node"},{"id":"i-4444","hostname":"node-pool-c"}]`
	tests := []struct {
		search  string
		wantID  string
		wantErr error
	}{
		{search: "i-2222", wantID: "i-2222"},
		{search: "node", wantID: "i-3333"},
		{search: "POOL-A", wantID: "i-1111"},
		{search: "3333", wantID: "i-3333"},
		{search: "pool", wantErr: MultipleMatchesError},
		{search: "master", wantErr: ZeroMatchesError},
	}
	for _, tt := range tests {
		t.Run(tt.search, func(t *testing.T) {
			client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/kubernetes/clusters/k8s-1/instances", Response: list})
			got, err := client.FindKubernetesClusterInstance("k8s-1", tt.search)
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
				t.Errorf("got instance %q, want %q", got.ID, tt.wantID)
			}
		})
	}
}

func TestKubernetesFailures(t *testing.T) {
	assertCallFailures(t, internalErrorV2Body, InternalServerError, []failingCall{
		{
			name: "ListKubernetesClusters",
			call: apiCall{Method: "GET", Path: "/v2/kubernetes/clusters", Query: pagedListQuery(1)},
			run:  func(c *Client) error { _, err := c.ListKubernetesClusters(); return err },
		},
		{
			name: "NewKubernetesClusters",
			call: apiCall{Method: "POST", Path: "/v2/kubernetes/clusters", Body: `{"name":"prod","region":"TEST"}`},
			run: func(c *Client) error {
				_, err := c.NewKubernetesClusters(&KubernetesClusterConfig{Name: "prod"})
				return err
			},
		},
		{
			name: "GetKubernetesCluster",
			call: apiCall{Method: "GET", Path: "/v2/kubernetes/clusters/k8s-1"},
			run:  func(c *Client) error { _, err := c.GetKubernetesCluster("k8s-1"); return err },
		},
		{
			name: "UpdateKubernetesCluster",
			call: apiCall{Method: "PUT", Path: "/v2/kubernetes/clusters/k8s-1", Body: `{"name":"prod","region":"TEST"}`},
			run: func(c *Client) error {
				_, err := c.UpdateKubernetesCluster("k8s-1", &KubernetesClusterConfig{Name: "prod"})
				return err
			},
		},
		{
			name: "ListKubernetesMarketplaceApplications",
			call: apiCall{Method: "GET", Path: "/v2/kubernetes/applications"},
			run:  func(c *Client) error { _, err := c.ListKubernetesMarketplaceApplications(); return err },
		},
		{
			name: "DeleteKubernetesCluster",
			call: apiCall{Method: "DELETE", Path: "/v2/kubernetes/clusters/k8s-1"},
			run:  func(c *Client) error { _, err := c.DeleteKubernetesCluster("k8s-1"); return err },
		},
		{
			name: "RecycleKubernetesCluster",
			call: apiCall{Method: "POST", Path: "/v2/kubernetes/clusters/k8s-1/recycle", Body: `{"hostname":"node-a","region":"TEST"}`},
			run:  func(c *Client) error { _, err := c.RecycleKubernetesCluster("k8s-1", "node-a"); return err },
		},
		{
			name: "ListAvailableKubernetesVersions",
			call: apiCall{Method: "GET", Path: "/v2/kubernetes/versions"},
			run:  func(c *Client) error { _, err := c.ListAvailableKubernetesVersions(); return err },
		},
		{
			name: "ListKubernetesClusterInstances",
			call: apiCall{Method: "GET", Path: "/v2/kubernetes/clusters/k8s-1/instances"},
			run:  func(c *Client) error { _, err := c.ListKubernetesClusterInstances("k8s-1"); return err },
		},
		{
			name: "FindKubernetesClusterInstance",
			call: apiCall{Method: "GET", Path: "/v2/kubernetes/clusters/k8s-1/instances"},
			run:  func(c *Client) error { _, err := c.FindKubernetesClusterInstance("k8s-1", "node-a"); return err },
		},
	})
}
