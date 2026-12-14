package civogo

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Filestore statuses.
const (
	FilestoreStatusPending      = "pending"
	FilestoreStatusProvisioning = "provisioning"
	FilestoreStatusReady        = "ready"
	FilestoreStatusFailed       = "failed"
)

// Filestore share statuses.
const (
	FilestoreShareStatusPending      = "pending"
	FilestoreShareStatusProvisioning = "provisioning"
	FilestoreShareStatusReady        = "ready"
	FilestoreShareStatusFailed       = "failed"
)

// Filestore network connection statuses.
const (
	FilestoreConnectionStatusPending       = "pending"
	FilestoreConnectionStatusProvisioning  = "provisioning"
	FilestoreConnectionStatusWaitingForACL = "waiting_for_acl"
	FilestoreConnectionStatusActivating    = "activating"
	FilestoreConnectionStatusReady         = "ready"
	FilestoreConnectionStatusFailed        = "failed"
)

// Filestore share protocols.
const (
	FilestoreProtocolNFSv3 = "nfsv3"
	FilestoreProtocolNFSv4 = "nfsv4"
)

// Filestore is the struct for the Filestore model. Timestamps are RFC 3339 strings, empty when unset.
type Filestore struct {
	ID                string `json:"id"`
	AccountID         string `json:"account_id"`
	Region            string `json:"region"`
	Label             string `json:"label"`
	LogicalCapacityGB int64  `json:"logical_capacity_gb"`
	Status            string `json:"status"`
	CreatedAt         string `json:"created_at"`
}

// FilestoreShare is the struct for an NFS share in a filestore.
type FilestoreShare struct {
	ID                     string   `json:"id"`
	AccountID              string   `json:"account_id"`
	Region                 string   `json:"region"`
	FilestoreID            string   `json:"filestore_id"`
	Label                  string   `json:"label"`
	Path                   string   `json:"path"`
	Protocols              []string `json:"protocols"`
	SizeGB                 int64    `json:"size_gb"`
	NFSv3Alias             string   `json:"nfsv3_alias"`
	MountPath              string   `json:"mount_path"`
	LogicalCapacityGB      int64    `json:"logical_capacity_gb"`
	Status                 string   `json:"status"`
	CreatedAt              string   `json:"created_at"`
	CapacityLastReportedAt string   `json:"capacity_last_reported_at"`
}

// FilestoreNetworkConnection is the struct for a filestore's connection to a network.
type FilestoreNetworkConnection struct {
	ID          string `json:"id"`
	FilestoreID string `json:"filestore_id"`
	NetworkID   string `json:"network_id"`
	MountIP     string `json:"mount_ip"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}

// PaginatedFilestores is a paginated list of Filestores
type PaginatedFilestores struct {
	Page    int         `json:"page"`
	PerPage int         `json:"per_page"`
	Pages   int         `json:"pages"`
	Items   []Filestore `json:"items"`
}

// PaginatedFilestoreShares is a paginated list of FilestoreShares
type PaginatedFilestoreShares struct {
	Page    int              `json:"page"`
	PerPage int              `json:"per_page"`
	Pages   int              `json:"pages"`
	Items   []FilestoreShare `json:"items"`
}

// PaginatedFilestoreNetworkConnections is a paginated list of FilestoreNetworkConnections
type PaginatedFilestoreNetworkConnections struct {
	Page    int                          `json:"page"`
	PerPage int                          `json:"per_page"`
	Pages   int                          `json:"pages"`
	Items   []FilestoreNetworkConnection `json:"items"`
}

// CreateFilestoreRequest holds the request to create a filestore
type CreateFilestoreRequest struct {
	Label string `json:"label"`
}

// CreateFilestoreShareRequest holds the request to create a share in a filestore
type CreateFilestoreShareRequest struct {
	Path       string   `json:"path"`
	SizeGB     int64    `json:"size_gb"`
	Protocols  []string `json:"protocols"`
	Label      string   `json:"label,omitempty"`
	NFSv3Alias string   `json:"nfsv3_alias,omitempty"`
}

// UpdateFilestoreShareRequest holds the request to change the protocols of a share
type UpdateFilestoreShareRequest struct {
	Protocols []string `json:"protocols"`
}

// ResizeFilestoreShareRequest holds the request to resize a share
type ResizeFilestoreShareRequest struct {
	SizeGB int64 `json:"size_gb"`
}

// ConnectFilestoreNetworkRequest holds the request to connect a filestore to a network
type ConnectFilestoreNetworkRequest struct {
	NetworkID string `json:"network_id"`
	MountIP   string `json:"mount_ip"`
}

func decodeFilestoreResponse[T any](resp []byte) (*T, error) {
	result := new(T)
	if err := json.NewDecoder(bytes.NewReader(resp)).Decode(result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListFilestores returns all filestores in the current region
func (c *Client) ListFilestores() (*PaginatedFilestores, error) {
	items, err := paginateAll("filestores", func(page, perPage int) ([]Filestore, int, error) {
		resp, err := c.SendGetRequest(fmt.Sprintf("/v2/filestores?page=%d&per_page=%d", page, perPage))
		if err != nil {
			return nil, 0, decodeError(err)
		}
		pg, err := decodeFilestoreResponse[PaginatedFilestores](resp)
		if err != nil {
			return nil, 0, err
		}
		return pg.Items, pg.Pages, nil
	})
	if err != nil {
		return nil, err
	}
	return &PaginatedFilestores{Page: 1, Pages: 1, PerPage: len(items), Items: items}, nil
}

// GetFilestore returns a filestore by its ID or label
func (c *Client) GetFilestore(idOrLabel string) (*Filestore, error) {
	resp, err := c.SendGetRequest(pathf("/v2/filestores/%s", idOrLabel))
	if err != nil {
		return nil, decodeError(err)
	}
	return decodeFilestoreResponse[Filestore](resp)
}

// NewFilestore creates a new filestore
func (c *Client) NewFilestore(v *CreateFilestoreRequest) (*Filestore, error) {
	resp, err := c.SendPostRequest("/v2/filestores", v)
	if err != nil {
		return nil, decodeError(err)
	}
	return decodeFilestoreResponse[Filestore](resp)
}

// DeleteFilestore deletes a filestore
func (c *Client) DeleteFilestore(id string) (*SimpleResponse, error) {
	resp, err := c.SendDeleteRequest(pathf("/v2/filestores/%s", id))
	if err != nil {
		return nil, decodeError(err)
	}
	return c.DecodeSimpleResponse(resp)
}

// ListFilestoreShares returns all shares in a filestore
func (c *Client) ListFilestoreShares(filestoreID string) (*PaginatedFilestoreShares, error) {
	items, err := paginateAll("filestore shares", func(page, perPage int) ([]FilestoreShare, int, error) {
		resp, err := c.SendGetRequest(pathf("/v2/filestores/%s/shares", filestoreID) + fmt.Sprintf("?page=%d&per_page=%d", page, perPage))
		if err != nil {
			return nil, 0, decodeError(err)
		}
		pg, err := decodeFilestoreResponse[PaginatedFilestoreShares](resp)
		if err != nil {
			return nil, 0, err
		}
		return pg.Items, pg.Pages, nil
	})
	if err != nil {
		return nil, err
	}
	return &PaginatedFilestoreShares{Page: 1, Pages: 1, PerPage: len(items), Items: items}, nil
}

// GetFilestoreShare returns a share by its ID
func (c *Client) GetFilestoreShare(filestoreID, shareID string) (*FilestoreShare, error) {
	resp, err := c.SendGetRequest(pathf("/v2/filestores/%s/shares/%s", filestoreID, shareID))
	if err != nil {
		return nil, decodeError(err)
	}
	return decodeFilestoreResponse[FilestoreShare](resp)
}

// NewFilestoreShare creates a new share in a filestore
func (c *Client) NewFilestoreShare(filestoreID string, v *CreateFilestoreShareRequest) (*FilestoreShare, error) {
	resp, err := c.SendPostRequest(pathf("/v2/filestores/%s/shares", filestoreID), v)
	if err != nil {
		return nil, decodeError(err)
	}
	return decodeFilestoreResponse[FilestoreShare](resp)
}

// UpdateFilestoreShare changes the protocols a share is exported over
func (c *Client) UpdateFilestoreShare(filestoreID, shareID string, v *UpdateFilestoreShareRequest) (*FilestoreShare, error) {
	resp, err := c.SendPutRequest(pathf("/v2/filestores/%s/shares/%s", filestoreID, shareID), v)
	if err != nil {
		return nil, decodeError(err)
	}
	return decodeFilestoreResponse[FilestoreShare](resp)
}

// ResizeFilestoreShare changes the size of a share
func (c *Client) ResizeFilestoreShare(filestoreID, shareID string, v *ResizeFilestoreShareRequest) (*FilestoreShare, error) {
	resp, err := c.SendPutRequest(pathf("/v2/filestores/%s/shares/%s/resize", filestoreID, shareID), v)
	if err != nil {
		return nil, decodeError(err)
	}
	return decodeFilestoreResponse[FilestoreShare](resp)
}

// DeleteFilestoreShare deletes a share from a filestore
func (c *Client) DeleteFilestoreShare(filestoreID, shareID string) (*SimpleResponse, error) {
	resp, err := c.SendDeleteRequest(pathf("/v2/filestores/%s/shares/%s", filestoreID, shareID))
	if err != nil {
		return nil, decodeError(err)
	}
	return c.DecodeSimpleResponse(resp)
}

// ListFilestoreNetworkConnections returns the networks a filestore is connected to
func (c *Client) ListFilestoreNetworkConnections(filestoreID string) (*PaginatedFilestoreNetworkConnections, error) {
	items, err := paginateAll("filestore network connections", func(page, perPage int) ([]FilestoreNetworkConnection, int, error) {
		resp, err := c.SendGetRequest(pathf("/v2/filestores/%s/networks", filestoreID) + fmt.Sprintf("?page=%d&per_page=%d", page, perPage))
		if err != nil {
			return nil, 0, decodeError(err)
		}
		pg, err := decodeFilestoreResponse[PaginatedFilestoreNetworkConnections](resp)
		if err != nil {
			return nil, 0, err
		}
		return pg.Items, pg.Pages, nil
	})
	if err != nil {
		return nil, err
	}
	return &PaginatedFilestoreNetworkConnections{Page: 1, Pages: 1, PerPage: len(items), Items: items}, nil
}

// ConnectFilestoreNetwork connects a filestore to a network
func (c *Client) ConnectFilestoreNetwork(filestoreID string, v *ConnectFilestoreNetworkRequest) (*FilestoreNetworkConnection, error) {
	resp, err := c.SendPostRequest(pathf("/v2/filestores/%s/networks", filestoreID), v)
	if err != nil {
		return nil, decodeError(err)
	}
	return decodeFilestoreResponse[FilestoreNetworkConnection](resp)
}

// DisconnectFilestoreNetwork removes a filestore's network connection
func (c *Client) DisconnectFilestoreNetwork(filestoreID, connectionID string) (*SimpleResponse, error) {
	resp, err := c.SendDeleteRequest(pathf("/v2/filestores/%s/networks/%s", filestoreID, connectionID))
	if err != nil {
		return nil, decodeError(err)
	}
	return c.DecodeSimpleResponse(resp)
}
