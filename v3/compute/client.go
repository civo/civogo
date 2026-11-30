// Code generated from compute.openapi3.json (proto commit e7cd7772eaa4f55f48d35635f68858aa405ffe4f) by gencmd. DO NOT EDIT.

// Package compute is the client for the Civo Compute v3 API.
package compute

import "github.com/civo/civogo/v3/internal/transport"

// Client groups the Compute services. Use civogo.New to build one.
type Client struct {
	Instances *InstancesService
}

// NewClient is called by the root civogo package; use civogo.New.
func NewClient(t *transport.Transport) *Client {
	return &Client{
		Instances: &InstancesService{t: t},
	}
}
