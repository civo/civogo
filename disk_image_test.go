package civogo

import (
	"net/url"
	"reflect"
	"testing"
	"time"
)

func TestGetDiskImage(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/disk_images/b82168fe-66f6-4b38-a3b8-5283542d5475": `{
			"id": "b82168fe-66f6-4b38-a3b8-5283542d5475",
			"name": "centos-7",
			"version": "7",
			"state": "available",
			"initial_user": "centos",
			"distribution": "centos",
			"os": "linux",
			"description": "CentOS 7 disk image",
			"label": "centos",
			"disk_image_url": "https://example.com/centos-7.img",
			"disk_image_size_bytes": 1073741824,
			"logo_url": "https://example.com/centos-logo.png",
			"created_at": "2023-01-01T00:00:00Z",
			"created_by": "system",
			"distribution_default": true
		}`})
	defer server.Close()

	results, err := client.GetDiskImage("b82168fe-66f6-4b38-a3b8-5283542d5475")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &DiskImage{
		ID:                  "b82168fe-66f6-4b38-a3b8-5283542d5475",
		Name:                "centos-7",
		Version:             "7",
		State:               "available",
		InitialUser:         "centos",
		Distribution:        "centos",
		OS:                  "linux",
		Description:         "CentOS 7 disk image",
		Label:               "centos",
		DiskImageURL:        "https://example.com/centos-7.img",
		DiskImageSizeBytes:  1073741824,
		LogoURL:             "https://example.com/centos-logo.png",
		CreatedAt:           time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		CreatedBy:           "system",
		DistributionDefault: true,
	}

	if !reflect.DeepEqual(results, expected) {
		t.Errorf("Expected %+v, got %+v", expected, results)
	}
}

func TestFindDiskImage(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/disk_images": `[{
			"id": "b82168fe-66f6-4b38-a3b8-52835428965",
			"name": "debian-10",
			"version": "10",
			"state": "available",
			"initial_user": "debian",
			"distribution": "debian",
			"os": "linux",
			"description": "Debian 10 disk image",
			"label": "debian",
			"disk_image_url": "https://example.com/debian-10.img",
			"disk_image_size_bytes": 2147483648,
			"logo_url": "https://example.com/debian-logo.png",
			"created_at": "2023-01-01T00:00:00Z",
			"created_by": "system",
			"distribution_default": true
		}]`})
	defer server.Close()

	results, err := client.FindDiskImage("debian-10")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &DiskImage{
		ID:                  "b82168fe-66f6-4b38-a3b8-52835428965",
		Name:                "debian-10",
		Version:             "10",
		State:               "available",
		InitialUser:         "debian",
		Distribution:        "debian",
		OS:                  "linux",
		Description:         "Debian 10 disk image",
		Label:               "debian",
		DiskImageURL:        "https://example.com/debian-10.img",
		DiskImageSizeBytes:  2147483648,
		LogoURL:             "https://example.com/debian-logo.png",
		CreatedAt:           time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		CreatedBy:           "system",
		DistributionDefault: true,
	}

	if !reflect.DeepEqual(results, expected) {
		t.Errorf("Expected %+v, got %+v", expected, results)
	}
}

func TestListDiskImages(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/disk_images": `[{"id":"22552dcf-aea3-4403-ae62-93651932bbd7","name":"centos-7","version":"7","state":"available","initial_user":"centos","distribution":"centos","os":"linux","description":"","label":"","disk_image_url":"https://example.com/centos-7.img","disk_image_size_bytes":1073741824,"logo_url":"https://example.com/centos-logo.png","created_at":"2023-01-01T00:00:00Z","created_by":"system","distribution_default":true},{"id":"4204229c-510c-4ba4-ab07-522e2aaa2cf8","name":"debian-10","version":"10","state":"available","initial_user":"","distribution":"debian","os":"","description":"","label":"","disk_image_url":"","disk_image_size_bytes":0,"logo_url":"","created_at":"0001-01-01T00:00:00Z","created_by":"","distribution_default":false},{"id":"cddce6c9-f84e-4e4f-ab8d-7a33cab85158","name":"debian-9","version":"9","state":"available","initial_user":"","distribution":"debian","os":"","description":"","label":"","disk_image_url":"","disk_image_size_bytes":0,"logo_url":"","created_at":"0001-01-01T00:00:00Z","created_by":"","distribution_default":false},{"id":"c3b28d45-c161-4abc-bdda-4facac38f2b1","name":"ubuntu-bionic","version":"18.04","state":"available","initial_user":"","distribution":"ubuntu","os":"","description":"","label":"","disk_image_url":"","disk_image_size_bytes":0,"logo_url":"","created_at":"0001-01-01T00:00:00Z","created_by":"","distribution_default":false},{"id":"8eb48e20-e5db-49fe-9cdf-cc8f381c61c6","name":"ubuntu-focal","version":"20.04","state":"available","initial_user":"","distribution":"ubuntu","os":"","description":"","label":"","disk_image_url":"","disk_image_size_bytes":0,"logo_url":"","created_at":"0001-01-01T00:00:00Z","created_by":"","distribution_default":false}]`,
	})
	defer server.Close()
	got, err := client.ListDiskImages()

	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	expected := []DiskImage{
		{
			ID:                  "22552dcf-aea3-4403-ae62-93651932bbd7",
			Name:                "centos-7",
			Version:             "7",
			State:               "available",
			InitialUser:         "centos",
			Distribution:        "centos",
			OS:                  "linux",
			Description:         "",
			Label:               "",
			DiskImageURL:        "https://example.com/centos-7.img",
			DiskImageSizeBytes:  1073741824,
			LogoURL:             "https://example.com/centos-logo.png",
			CreatedAt:           time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			CreatedBy:           "system",
			DistributionDefault: true,
		},
		{
			ID:           "4204229c-510c-4ba4-ab07-522e2aaa2cf8",
			Name:         "debian-10",
			Version:      "10",
			State:        "available",
			Distribution: "debian",
			Description:  "",
			Label:        "",
		},
		{
			ID:           "cddce6c9-f84e-4e4f-ab8d-7a33cab85158",
			Name:         "debian-9",
			Version:      "9",
			State:        "available",
			Distribution: "debian",
			Description:  "",
			Label:        "",
		},
		{
			ID:           "c3b28d45-c161-4abc-bdda-4facac38f2b1",
			Name:         "ubuntu-bionic",
			Version:      "18.04",
			State:        "available",
			Distribution: "ubuntu",
			Description:  "",
			Label:        "",
		},
		{
			ID:           "8eb48e20-e5db-49fe-9cdf-cc8f381c61c6",
			Name:         "ubuntu-focal",
			Version:      "20.04",
			State:        "available",
			Distribution: "ubuntu",
			Description:  "",
			Label:        "",
		},
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestGetDiskImageByName(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/disk_images": `[{ "ID": "329d473e-f110-4852-b2fa-fe65aa6bff4a", "Name": "ubuntu-bionic", "Version": "18.04", "State": "available", "Distribution": "ubuntu", "Description": "", "Label": "bionic" }, { "ID": "77bea4dd-bfd4-492c-823d-f92eb6dd962d", "Name": "ubuntu-focal", "Version": "20.04", "State": "available", "Distribution": "ubuntu", "Description": "", "Label": "focal" }]`,
	})
	defer server.Close()

	got, err := client.GetDiskImageByName("ubuntu-bionic")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	if got.ID != "329d473e-f110-4852-b2fa-fe65aa6bff4a" {
		t.Errorf("Expected %s, got %s", "329d473e-f110-4852-b2fa-fe65aa6bff4a", got.ID)
	}
}

const netDiskImageJSON = `{
	"id": "img-1",
	"name": "ubuntu-noble",
	"version": "24.04",
	"state": "available",
	"initial_user": "ubuntu",
	"distribution": "ubuntu",
	"os": "linux",
	"description": "Ubuntu 24.04",
	"label": "noble",
	"disk_image_url": "https://images.example.com/noble.qcow2",
	"disk_image_size_bytes": 1073741824,
	"logo_url": "https://images.example.com/ubuntu.svg",
	"created_at": "2024-01-02T03:04:05Z",
	"created_by": "user-1",
	"distribution_default": true
}`

var netDiskImage = DiskImage{
	ID:                  "img-1",
	Name:                "ubuntu-noble",
	Version:             "24.04",
	State:               "available",
	InitialUser:         "ubuntu",
	Distribution:        "ubuntu",
	OS:                  "linux",
	Description:         "Ubuntu 24.04",
	Label:               "noble",
	DiskImageURL:        "https://images.example.com/noble.qcow2",
	DiskImageSizeBytes:  1073741824,
	LogoURL:             "https://images.example.com/ubuntu.svg",
	CreatedAt:           time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
	CreatedBy:           "user-1",
	DistributionDefault: true,
}

// netDiskImagesJSON lists netDiskImageJSON among cluster images the client
// filters out.
const netDiskImagesJSON = `[
	{"id":"img-k3s","name":"k3s-1.30"},
	` + netDiskImageJSON + `,
	{"id":"img-talos","name":"talos-v1.7"}
]`

const netFindDiskImagesJSON = `[
	{"id":"net-aaa111","name":"web-frontend"},
	{"id":"net-bbb222","name":"web"},
	{"id":"net-ccc333","name":"db"},
	{"id":"net-ddd444","name":"web-backend"},
	{"id":"net-eee555","name":"web-k3s"}
]`

func TestDiskImageRequests(t *testing.T) {
	image := netDiskImage
	runNetCases(t, []netCase{
		{
			name:  "ListDiskImages",
			calls: []apiCall{{Method: "GET", Path: "/v2/disk_images", Response: netDiskImagesJSON}},
			run:   func(c *Client) (any, error) { return c.ListDiskImages() },
			want:  []DiskImage{image},
		},
		{
			name:  "ListDiskImages without custom images",
			calls: []apiCall{{Method: "GET", Path: "/v2/disk_images", Response: netDiskImagesJSON}},
			run:   func(c *Client) (any, error) { return c.ListDiskImages(false) },
			want:  []DiskImage{image},
		},
		{
			name:  "ListDiskImages with custom images",
			calls: []apiCall{{Method: "GET", Path: "/v2/disk_images", Query: url.Values{"type": {"custom"}}, Response: netDiskImagesJSON}},
			run:   func(c *Client) (any, error) { return c.ListDiskImages(true) },
			want:  []DiskImage{image},
		},
		{
			name:  "GetDiskImage",
			calls: []apiCall{{Method: "GET", Path: "/v2/disk_images/img-1", Response: netDiskImageJSON}},
			run:   func(c *Client) (any, error) { return c.GetDiskImage("img-1") },
			want:  &image,
		},
		{
			name:  "FindDiskImage",
			calls: []apiCall{{Method: "GET", Path: "/v2/disk_images", Response: netDiskImagesJSON}},
			run:   func(c *Client) (any, error) { return c.FindDiskImage("noble") },
			want:  &image,
		},
		{
			name:  "GetDiskImageByName",
			calls: []apiCall{{Method: "GET", Path: "/v2/disk_images", Response: netDiskImagesJSON}},
			run:   func(c *Client) (any, error) { return c.GetDiskImageByName("ubuntu-noble") },
			want:  &image,
		},
		{
			name: "CreateDiskImage",
			calls: []apiCall{{
				Method: "POST",
				Path:   "/v2/disk_images",
				Body: `{
					"name": "custom-noble",
					"distribution": "ubuntu",
					"version": "24.04",
					"source": "upload",
					"os": "linux",
					"initial_user": "ubuntu",
					"region": "TEST",
					"image_sha256": "sha",
					"image_md5": "md5",
					"logo_base64": "PHN2Zy8+",
					"image_size_bytes": 1073741824
				}`,
				Response: `{
					"id": "img-2",
					"name": "custom-noble",
					"distribution": "ubuntu",
					"version": "24.04",
					"os": "linux",
					"region": "TEST",
					"status": "pending",
					"initial_user": "ubuntu",
					"disk_image_url": "https://upload.example.com/img-2",
					"disk_image_size_bytes": 1073741824,
					"logo_url": "https://images.example.com/img-2.svg",
					"image_size": 1073741824,
					"created_at": "2024-01-02T03:04:05Z",
					"created_by": "user-1",
					"distribution_default": false
				}`,
			}},
			run: func(c *Client) (any, error) {
				return c.CreateDiskImage(&CreateDiskImageParams{
					Name:           "custom-noble",
					Distribution:   "ubuntu",
					Version:        "24.04",
					Source:         "upload",
					OS:             "linux",
					InitialUser:    "ubuntu",
					Region:         "TEST",
					ImageSHA256:    "sha",
					ImageMD5:       "md5",
					LogoBase64:     "PHN2Zy8+",
					ImageSizeBytes: 1073741824,
				})
			},
			want: &CreateDiskImageResponse{
				ID:                 "img-2",
				Name:               "custom-noble",
				Distribution:       "ubuntu",
				Version:            "24.04",
				OS:                 "linux",
				Region:             "TEST",
				Status:             "pending",
				InitialUser:        "ubuntu",
				DiskImageURL:       "https://upload.example.com/img-2",
				DiskImageSizeBytes: 1073741824,
				LogoURL:            "https://images.example.com/img-2.svg",
				ImageSize:          1073741824,
				CreatedAt:          time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
				CreatedBy:          "user-1",
			},
		},
		{
			name:        "DeleteDiskImage",
			calls:       []apiCall{{Method: "DELETE", Path: "/v2/disk_images/img-2"}},
			run:         func(c *Client) (any, error) { return nil, c.DeleteDiskImage("img-2") },
			ignoresBody: true,
		},
	})
}

func TestGetDiskImageByNameNotFound(t *testing.T) {
	tests := []struct {
		name, search string
	}{
		{name: "partial name", search: "ubuntu"},
		{name: "filtered cluster image", search: "k3s-1.30"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/disk_images", Response: netDiskImagesJSON})
			if _, err := client.GetDiskImageByName(tt.search); err == nil {
				t.Error("got nil error")
			}
		})
	}
}

func TestFindDiskImageMatching(t *testing.T) {
	list := apiCall{Method: "GET", Path: "/v2/disk_images", Response: netFindDiskImagesJSON}
	runNetFindCases(t, list, func(c *Client, search string) (string, error) {
		d, err := c.FindDiskImage(search)
		if err != nil {
			return "", err
		}
		return d.ID, nil
	}, append(netFindByIDOrName, netFindCase{search: "eee", wantErr: ZeroMatchesError}))
}
