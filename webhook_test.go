package civogo

import (
	"errors"
	"reflect"
	"testing"
)

func TestCreateWebhook(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/webhooks": `{
		  "id": "b8de2e4e-72f4-4911-83ee-f4fc030fc4a2",
		  "events": ["*"],
		  "url": "https://api.example.com/webhook",
		  "secret": "DfeFUON8gorc5Zj0hk4GT1M9QImnRL6J",
		  "disabled": false,
		  "failures": 0,
		  "last_failure_reason": ""
		}`,
	})
	defer server.Close()

	cfg := &WebhookConfig{
		Events: []string{"*"},
		URL:    "https://api.example.com/webhook",
		Secret: "DfeFUON8gorc5Zj0hk4GT1M9QImnRL6J",
	}
	got, err := client.CreateWebhook(cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &Webhook{
		ID:                "b8de2e4e-72f4-4911-83ee-f4fc030fc4a2",
		Events:            []string{"*"},
		URL:               "https://api.example.com/webhook",
		Secret:            "DfeFUON8gorc5Zj0hk4GT1M9QImnRL6J",
		Disabled:          false,
		Failures:          0,
		LasrFailureReason: "",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestListWebhooks(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/webhooks": `[{
		  "id": "b8de2e4e-72f4-4911-83ee-f4fc030fc4a2",
		  "events": ["*"],
		  "url": "https://api.example.com/webhook",
		  "secret": "DfeFUON8gorc5Zj0hk4GT1M9QImnRL6J",
		  "disabled": false,
		  "failures": 0,
		  "last_failure_reason": ""
		}]`,
	})
	defer server.Close()

	got, err := client.ListWebhooks()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := []Webhook{{
		ID:                "b8de2e4e-72f4-4911-83ee-f4fc030fc4a2",
		Events:            []string{"*"},
		URL:               "https://api.example.com/webhook",
		Secret:            "DfeFUON8gorc5Zj0hk4GT1M9QImnRL6J",
		Disabled:          false,
		Failures:          0,
		LasrFailureReason: "",
	}}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestFindWebhook(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/webhooks": `[
			{
				"id": "12345",
				"events": ["*"],
				"url": "https://my.example.com/webhook",
				"secret": "DfeFUON8gorc5Zj0hk4GT1M9QImnRL6J",
				"disabled": false,
				"failures": 0,
				"last_failure_reason": ""
			},
			{
				"id": "67890",
				"events": ["*"],
				"url": "https://other.example.com/webhook",
				"secret": "DfeFUON8gorc5Zj0hk4GT1M9QImnRL6J",
				"disabled": false,
				"failures": 0,
				"last_failure_reason": ""
			}
		]`,
	})
	defer server.Close()

	got, _ := client.FindWebhook("34")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindWebhook("89")
	if got.ID != "67890" {
		t.Errorf("Expected %s, got %s", "67890", got.ID)
	}

	got, _ = client.FindWebhook("my")
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}

	got, _ = client.FindWebhook("other")
	if got.ID != "67890" {
		t.Errorf("Expected %s, got %s", "67890", got.ID)
	}

	_, err := client.FindWebhook("example")
	if err.Error() != "MultipleMatchesError: unable to find example because there were multiple matches" {
		t.Errorf("Expected %s, got %s", "unable to find example because there were multiple matches", err.Error())
	}

	_, err = client.FindWebhook("missing")
	if err.Error() != "ZeroMatchesError: unable to find missing, zero matches" {
		t.Errorf("Expected %s, got %s", "unable to find missing, zero matches", err.Error())
	}
}

func TestUpdateWebhook(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/webhooks/b8de2e4e-72f4-4911-83ee-f4fc030fc4a2": `{
		  "id": "b8de2e4e-72f4-4911-83ee-f4fc030fc4a2",
		  "events": ["instance.created", "instance.active"],
		  "url": "https://api.example.com/webhook",
		  "secret": "DfeFUON8gorc5Zj0hk4GT1M9QImnRL6J",
		  "disabled": false,
		  "failures": 0,
		  "last_failure_reason": ""
		}`,
	})
	defer server.Close()
	cfg := &WebhookConfig{
		Events: []string{"instance.created", "instance.active"},
	}
	got, err := client.UpdateWebhook("b8de2e4e-72f4-4911-83ee-f4fc030fc4a2", cfg)
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &Webhook{
		ID:                "b8de2e4e-72f4-4911-83ee-f4fc030fc4a2",
		Events:            []string{"instance.created", "instance.active"},
		URL:               "https://api.example.com/webhook",
		Secret:            "DfeFUON8gorc5Zj0hk4GT1M9QImnRL6J",
		Disabled:          false,
		Failures:          0,
		LasrFailureReason: "",
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

func TestDeleteWebhook(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/webhooks/b8de2e4e-72f4-4911-83ee-f4fc030fc4a2": `{"result": "success"}`,
	})
	defer server.Close()

	got, err := client.DeleteWebhook("b8de2e4e-72f4-4911-83ee-f4fc030fc4a2")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}

	expected := &SimpleResponse{Result: "success"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Expected %+v, got %+v", expected, got)
	}
}

const webhookJSON = `{"id":"wh-1","events":["instance.created","instance.deleted"],"url":"https://hooks.example.com/civo","secret":"s3cret","disabled":true,"failures":3,"last_failure_reason":"timeout"}`

var (
	webhookConfig = &WebhookConfig{Events: []string{"instance.created", "instance.deleted"}, URL: "https://hooks.example.com/civo", Secret: "s3cret"}
	wantWebhook   = Webhook{
		ID:                "wh-1",
		Events:            []string{"instance.created", "instance.deleted"},
		URL:               "https://hooks.example.com/civo",
		Secret:            "s3cret",
		Disabled:          true,
		Failures:          3,
		LasrFailureReason: "timeout",
	}
)

const webhookConfigJSON = `{"events":["instance.created","instance.deleted"],"url":"https://hooks.example.com/civo","secret":"s3cret"}`

func TestWebhookWriteRequests(t *testing.T) {
	tests := []struct {
		name string
		call apiCall
		run  func(c *Client) (*Webhook, error)
	}{
		{
			name: "CreateWebhook",
			call: apiCall{Method: "POST", Path: "/v2/webhooks", Body: webhookConfigJSON, Response: webhookJSON},
			run:  func(c *Client) (*Webhook, error) { return c.CreateWebhook(webhookConfig) },
		},
		{
			name: "UpdateWebhook",
			call: apiCall{Method: "PUT", Path: "/v2/webhooks/wh-1", Body: webhookConfigJSON, Response: webhookJSON},
			run:  func(c *Client) (*Webhook, error) { return c.UpdateWebhook("wh-1", webhookConfig) },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.run(newTestClient(t, tt.call))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(*got, wantWebhook) {
				t.Errorf("got %+v, want %+v", *got, wantWebhook)
			}
		})
	}
}

func TestListWebhooksRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/webhooks", Response: `[` + webhookJSON + `]`})
	got, err := client.ListWebhooks()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []Webhook{wantWebhook}) {
		t.Errorf("got %+v, want %+v", got, []Webhook{wantWebhook})
	}
}

func TestDeleteWebhookRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "DELETE", Path: "/v2/webhooks/wh-1", Response: `{"result":"success"}`})
	got, err := client.DeleteWebhook("wh-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Result != ResultSuccess {
		t.Errorf("got result %q, want success", got.Result)
	}
}

func TestFindWebhookMatching(t *testing.T) {
	const list = `[
		{"id":"wh-1","url":"https://one.example.com/hook"},
		{"id":"wh-2","url":"https://two.example.com/hook"},
		{"id":"wh-10","url":"https://one.example.com/hook/extra"}
	]`
	tests := []struct {
		name    string
		search  string
		want    string
		wantErr error
	}{
		{"exact ID among partial ID matches", "wh-1", "wh-1", nil},
		{"exact URL among partial URL matches", "https://one.example.com/hook", "wh-1", nil},
		{"single partial match", "two.example", "wh-2", nil},
		{"exact ID listed after a partial match", "wh-10", "wh-10", nil},
		{"multiple partial matches", "example.com", "", MultipleMatchesError},
		{"no match", "three", "", ZeroMatchesError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/webhooks", Response: list})
			got, err := client.FindWebhook(tt.search)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) || got != nil {
					t.Errorf("got %v, %v, want %v", got, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.ID != tt.want {
				t.Errorf("got %s, want %s", got.ID, tt.want)
			}
		})
	}
}

func TestWebhookErrors(t *testing.T) {
	list := apiCall{Method: "GET", Path: "/v2/webhooks"}
	checkMethodErrors(t, []methodErrorCase{
		{
			name: "CreateWebhook",
			call: apiCall{Method: "POST", Path: "/v2/webhooks", Body: webhookConfigJSON},
			run:  func(c *Client) error { _, err := c.CreateWebhook(webhookConfig); return err },
		},
		{name: "ListWebhooks", call: list, run: func(c *Client) error { _, err := c.ListWebhooks(); return err }},
		{name: "FindWebhook", call: list, run: func(c *Client) error { _, err := c.FindWebhook("wh-1"); return err }},
		{
			name: "UpdateWebhook",
			call: apiCall{Method: "PUT", Path: "/v2/webhooks/wh-1", Body: webhookConfigJSON},
			run:  func(c *Client) error { _, err := c.UpdateWebhook("wh-1", webhookConfig); return err },
		},
		{
			name: "DeleteWebhook",
			call: apiCall{Method: "DELETE", Path: "/v2/webhooks/wh-1"},
			run:  func(c *Client) error { _, err := c.DeleteWebhook("wh-1"); return err },
		},
	})
}
