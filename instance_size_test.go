package civogo

import (
	"errors"
	"testing"
)

func TestListInstanceSizes(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/sizes": `[
			{
        "type": "Instance",
        "name": "g4s.xsmall",
        "nice_name": "xSmall - Standard",
        "cpu_cores": 1,
        "gpu_count": 0,
        "gpu_type": "",
        "ram_mb": 1024,
        "disk_gb": 25,
        "transfer_tb": 1,
        "description": "xSmall - Standard",
        "selectable": true,
        "price_monthly": 5.00,
        "price_hourly": 0.00684
    }
		]
		`,
	})
	defer server.Close()

	got, err := client.ListInstanceSizes()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got[0].Name != "g4s.xsmall" {
		t.Errorf("Expected %s, got %s", "g4s.xsmall", got[0].Name)
	}
	if got[0].Type != "Instance" {
		t.Errorf("Expected %s, got %s", "Instance", got[0].Type)
	}
	if got[0].NiceName != "xSmall - Standard" {
		t.Errorf("Expected %s, got %s", "xSmall - Standard", got[0].NiceName)
	}
	if !got[0].Selectable {
		t.Errorf("Expected first result to be selectable")
	}
	if got[0].CPUCores != 1 {
		t.Errorf("Expected %d, got %d", 1, got[0].CPUCores)
	}
	if got[0].RAMMegabytes != 1024 {
		t.Errorf("Expected %d, got %d", 1024, got[0].RAMMegabytes)
	}
	if got[0].DiskGigabytes != 25 {
		t.Errorf("Expected %d, got %d", 25, got[0].DiskGigabytes)
	}
	if got[0].Description != "xSmall - Standard" {
		t.Errorf("Expected %s, got %s", "xSmall - Standard", got[0].Description)
	}
	if got[0].PriceMonthly != 5.00 {
		t.Errorf("Expected monthly price %f, got %f", 5.00, got[0].PriceMonthly)
	}
	if got[0].PriceHourly != 0.00684 {
		t.Errorf("Expected hourly price %f, got %f", 0.00684, got[0].PriceHourly)
	}
}

func TestFindInstanceSizes(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/sizes": `[
			{
        "type": "Instance",
        "name": "g3.xsmall",
        "nice_name": "Extra Small",
        "cpu_cores": 1,
        "gpu_count": 0,
        "gpu_type": "",
        "ram_mb": 1024,
        "disk_gb": 25,
        "transfer_tb": 1,
        "description": "Extra Small",
        "selectable": true,
        "price_monthly": 5.00,
        "price_hourly": 0.00684
    },
    {
        "type": "Instance",
        "name": "g3.small",
        "nice_name": "Small",
        "cpu_cores": 1,
        "gpu_count": 0,
        "gpu_type": "",
        "ram_mb": 2048,
        "disk_gb": 25,
        "transfer_tb": 2,
        "description": "Small",
        "selectable": true,
        "price_monthly": 10.00,
        "price_hourly": 0.01369
    }
		]
		`,
	})
	defer server.Close()

	got, _ := client.FindInstanceSizes("g3.small")
	if got.Name != "g3.small" {
		t.Errorf("Expected %s, got %s", "g3.small", got.Name)
	}

	got, _ = client.FindInstanceSizes("xsmall")
	if got.Name != "g3.xsmall" {
		t.Errorf("Expected %s, got %s", "g3.xsmall", got.Name)
	}
}

const instanceSizesJSON = `[
	{"type":"instance","name":"g3.small","nice_name":"Small","cpu_cores":1,"gpu_count":0,"ram_mb":2048,"disk_gb":25,"transfer_tb":2,"description":"Small instance","selectable":true},
	{"type":"instance","name":"g3.medium","nice_name":"Medium","cpu_cores":2,"ram_mb":4096,"disk_gb":50,"transfer_tb":3,"selectable":true},
	{"type":"kubernetes","name":"g4g.40d.kube.small","nice_name":"GPU Small","cpu_cores":8,"gpu_count":1,"gpu_type":"A100","ram_mb":65536,"disk_gb":200,"selectable":false}
]`

func TestListInstanceSizesRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/sizes", Response: instanceSizesJSON})

	got, err := client.ListInstanceSizes()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d sizes, want 3", len(got))
	}
	want := InstanceSize{
		Type: "instance", Name: "g3.small", NiceName: "Small", CPUCores: 1, RAMMegabytes: 2048,
		DiskGigabytes: 25, TransferTerabytes: 2, Description: "Small instance", Selectable: true,
	}
	if got[0] != want {
		t.Errorf("got %+v, want %+v", got[0], want)
	}
	if got[2].GPUCount != 1 || got[2].GPUType != "A100" {
		t.Errorf("got GPU %d %q, want 1 A100", got[2].GPUCount, got[2].GPUType)
	}
}

func TestFindInstanceSizesMatching(t *testing.T) {
	tests := []struct {
		name    string
		search  string
		want    string
		wantErr error
	}{
		{"exact name", "g3.medium", "g3.medium", nil},
		{"single partial match", "kube", "g4g.40d.kube.small", nil},
		{"multiple partial matches", "g3", "", MultipleMatchesError},
		{"match is case-sensitive", "G3.SMALL", "", ZeroMatchesError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/sizes", Response: instanceSizesJSON})
			got, err := client.FindInstanceSizes(tt.search)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) || got != nil {
					t.Errorf("got %v, %v, want %v", got, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Name != tt.want {
				t.Errorf("got %s, want %s", got.Name, tt.want)
			}
		})
	}
}

func TestFindInstanceSizesExactAmongPartials(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/sizes", Response: `[{"name":"g3.small.v2"},{"name":"g3.small"},{"name":"g3.small.v3"}]`})
	got, err := client.FindInstanceSizes("g3.small")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "g3.small" {
		t.Errorf("got %s, want g3.small", got.Name)
	}
}

func TestInstanceSizeErrors(t *testing.T) {
	list := apiCall{Method: "GET", Path: "/v2/sizes"}
	checkMethodErrors(t, []methodErrorCase{
		{name: "ListInstanceSizes", call: list, run: func(c *Client) error { _, err := c.ListInstanceSizes(); return err }},
		{name: "FindInstanceSizes", call: list, run: func(c *Client) error { _, err := c.FindInstanceSizes("g3"); return err }},
	})
}
