// Code generated from compute.openapi3.json (proto commit 4ed7e0dd6c43a8d531db94964db26f8a2f067bfb) by gencmd. DO NOT EDIT.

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
