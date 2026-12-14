package civogo

import (
	"errors"
	"reflect"
	"testing"
)

const (
	testFilestoreJSON  = `{"id":"fs-1","account_id":"acc-1","region":"lon1","label":"data","logical_capacity_gb":12,"status":"ready","created_at":"2026-01-02T15:04:05Z"}`
	testShareJSON      = `{"id":"sh-1","account_id":"acc-1","region":"lon1","filestore_id":"fs-1","label":"app","path":"/data/app","protocols":["nfsv3","nfsv4"],"size_gb":100,"nfsv3_alias":"/alias","mount_path":"10.0.0.5:/alias","logical_capacity_gb":3,"status":"provisioning","created_at":"2026-01-02T15:04:05Z","capacity_last_reported_at":""}`
	testConnectionJSON = `{"id":"cn-1","filestore_id":"fs-1","network_id":"net-1","mount_ip":"10.0.0.5","status":"waiting_for_acl","created_at":"2026-01-02T15:04:05Z"}`
)

var (
	testFilestoreStruct = Filestore{ID: "fs-1", AccountID: "acc-1", Region: "lon1", Label: "data", LogicalCapacityGB: 12, Status: FilestoreStatusReady, CreatedAt: "2026-01-02T15:04:05Z"}
	testShareStruct     = FilestoreShare{ID: "sh-1", AccountID: "acc-1", Region: "lon1", FilestoreID: "fs-1", Label: "app", Path: "/data/app",
		Protocols: []string{FilestoreProtocolNFSv3, FilestoreProtocolNFSv4}, SizeGB: 100, NFSv3Alias: "/alias", MountPath: "10.0.0.5:/alias",
		LogicalCapacityGB: 3, Status: FilestoreShareStatusProvisioning, CreatedAt: "2026-01-02T15:04:05Z"}
	testConnectionStruct = FilestoreNetworkConnection{ID: "cn-1", FilestoreID: "fs-1", NetworkID: "net-1", MountIP: "10.0.0.5",
		Status: FilestoreConnectionStatusWaitingForACL, CreatedAt: "2026-01-02T15:04:05Z"}
)

func expectEqual(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListFilestoresPaginates(t *testing.T) {
	client := newTestClient(t,
		apiCall{Method: "GET", Path: "/v2/filestores", Query: pagedListQuery(1), Response: `{"page":1,"per_page":100,"pages":2,"items":[` + testFilestoreJSON + `]}`},
		apiCall{Method: "GET", Path: "/v2/filestores", Query: pagedListQuery(2), Response: `{"page":2,"per_page":100,"pages":2,"items":[{"id":"fs-2","label":"two"}]}`},
	)
	got, err := client.ListFilestores()
	if err != nil {
		t.Fatal(err)
	}
	expectEqual(t, got, &PaginatedFilestores{Page: 1, Pages: 1, PerPage: 2, Items: []Filestore{testFilestoreStruct, {ID: "fs-2", Label: "two"}}})
}

func TestGetFilestore(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/filestores/data", Response: testFilestoreJSON})
	got, err := client.GetFilestore("data")
	if err != nil {
		t.Fatal(err)
	}
	expectEqual(t, got, &testFilestoreStruct)
}

func TestNewFilestore(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "POST", Path: "/v2/filestores", Body: `{"label":"data"}`, Response: testFilestoreJSON})
	got, err := client.NewFilestore(&CreateFilestoreRequest{Label: "data"})
	if err != nil {
		t.Fatal(err)
	}
	expectEqual(t, got, &testFilestoreStruct)
}

func TestDeleteFilestore(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "DELETE", Path: "/v2/filestores/fs-1", Response: `{"result":"success"}`})
	got, err := client.DeleteFilestore("fs-1")
	if err != nil {
		t.Fatal(err)
	}
	expectEqual(t, got, &SimpleResponse{Result: ResultSuccess})
}

func TestListFilestoreSharesPaginates(t *testing.T) {
	client := newTestClient(t,
		apiCall{Method: "GET", Path: "/v2/filestores/fs-1/shares", Query: pagedListQuery(1), Response: `{"page":1,"per_page":100,"pages":2,"items":[` + testShareJSON + `]}`},
		apiCall{Method: "GET", Path: "/v2/filestores/fs-1/shares", Query: pagedListQuery(2), Response: `{"page":2,"per_page":100,"pages":2,"items":[{"id":"sh-2","path":"/two"}]}`},
	)
	got, err := client.ListFilestoreShares("fs-1")
	if err != nil {
		t.Fatal(err)
	}
	expectEqual(t, got, &PaginatedFilestoreShares{Page: 1, Pages: 1, PerPage: 2, Items: []FilestoreShare{testShareStruct, {ID: "sh-2", Path: "/two"}}})
}

func TestGetFilestoreShare(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/filestores/fs-1/shares/sh-1", Response: testShareJSON})
	got, err := client.GetFilestoreShare("fs-1", "sh-1")
	if err != nil {
		t.Fatal(err)
	}
	expectEqual(t, got, &testShareStruct)
}

func TestNewFilestoreShare(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "POST", Path: "/v2/filestores/fs-1/shares",
		Body:     `{"path":"/data/app","size_gb":100,"protocols":["nfsv3","nfsv4"],"label":"app","nfsv3_alias":"/alias"}`,
		Response: testShareJSON})
	got, err := client.NewFilestoreShare("fs-1", &CreateFilestoreShareRequest{Path: "/data/app", SizeGB: 100,
		Protocols: []string{FilestoreProtocolNFSv3, FilestoreProtocolNFSv4}, Label: "app", NFSv3Alias: "/alias"})
	if err != nil {
		t.Fatal(err)
	}
	expectEqual(t, got, &testShareStruct)
}

func TestNewFilestoreShareOmitsOptionalFields(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "POST", Path: "/v2/filestores/fs-1/shares",
		Body: `{"path":"/","size_gb":1,"protocols":["nfsv4"]}`, Response: testShareJSON})
	if _, err := client.NewFilestoreShare("fs-1", &CreateFilestoreShareRequest{Path: "/", SizeGB: 1, Protocols: []string{FilestoreProtocolNFSv4}}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateFilestoreShare(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "PUT", Path: "/v2/filestores/fs-1/shares/sh-1",
		Body: `{"protocols":["nfsv3","nfsv4"]}`, Response: testShareJSON})
	got, err := client.UpdateFilestoreShare("fs-1", "sh-1", &UpdateFilestoreShareRequest{Protocols: []string{FilestoreProtocolNFSv3, FilestoreProtocolNFSv4}})
	if err != nil {
		t.Fatal(err)
	}
	expectEqual(t, got, &testShareStruct)
}

func TestResizeFilestoreShare(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "PUT", Path: "/v2/filestores/fs-1/shares/sh-1/resize",
		Body: `{"size_gb":200}`, Response: testShareJSON})
	got, err := client.ResizeFilestoreShare("fs-1", "sh-1", &ResizeFilestoreShareRequest{SizeGB: 200})
	if err != nil {
		t.Fatal(err)
	}
	expectEqual(t, got, &testShareStruct)
}

func TestDeleteFilestoreShare(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "DELETE", Path: "/v2/filestores/fs-1/shares/sh-1", Response: `{"result":"success"}`})
	got, err := client.DeleteFilestoreShare("fs-1", "sh-1")
	if err != nil {
		t.Fatal(err)
	}
	expectEqual(t, got, &SimpleResponse{Result: ResultSuccess})
}

func TestListFilestoreNetworkConnectionsPaginates(t *testing.T) {
	client := newTestClient(t,
		apiCall{Method: "GET", Path: "/v2/filestores/fs-1/networks", Query: pagedListQuery(1), Response: `{"page":1,"per_page":100,"pages":2,"items":[` + testConnectionJSON + `]}`},
		apiCall{Method: "GET", Path: "/v2/filestores/fs-1/networks", Query: pagedListQuery(2), Response: `{"page":2,"per_page":100,"pages":2,"items":[{"id":"cn-2","network_id":"net-2"}]}`},
	)
	got, err := client.ListFilestoreNetworkConnections("fs-1")
	if err != nil {
		t.Fatal(err)
	}
	expectEqual(t, got, &PaginatedFilestoreNetworkConnections{Page: 1, Pages: 1, PerPage: 2,
		Items: []FilestoreNetworkConnection{testConnectionStruct, {ID: "cn-2", NetworkID: "net-2"}}})
}

func TestConnectFilestoreNetwork(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "POST", Path: "/v2/filestores/fs-1/networks", Body: `{"network_id":"net-1","mount_ip":"10.0.0.5"}`, Response: testConnectionJSON})
	got, err := client.ConnectFilestoreNetwork("fs-1", &ConnectFilestoreNetworkRequest{NetworkID: "net-1", MountIP: "10.0.0.5"})
	if err != nil {
		t.Fatal(err)
	}
	expectEqual(t, got, &testConnectionStruct)
}

func TestDisconnectFilestoreNetwork(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "DELETE", Path: "/v2/filestores/fs-1/networks/cn-1", Response: `{"result":"success"}`})
	got, err := client.DisconnectFilestoreNetwork("fs-1", "cn-1")
	if err != nil {
		t.Fatal(err)
	}
	expectEqual(t, got, &SimpleResponse{Result: ResultSuccess})
}

func TestFilestoreEscapesCallerValues(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/filestores/my%20label", Response: testFilestoreJSON})
	if _, err := client.GetFilestore("my label"); err != nil {
		t.Fatal(err)
	}
}

func TestFilestoreErrors(t *testing.T) {
	notFound := `{"code":"filestore_not_found","reason":"filestore not found"}`
	tests := []struct {
		name string
		call apiCall
		run  func(*Client) error
		want error
	}{
		{"get", apiCall{Method: "GET", Path: "/v2/filestores/x", Status: 404, Response: notFound},
			func(c *Client) error { _, err := c.GetFilestore("x"); return err }, FilestoreNotFoundError},
		{"list", apiCall{Method: "GET", Path: "/v2/filestores", Query: pagedListQuery(1), Status: 503, Response: `{"code":"filestore_service_unavailable","reason":"unavailable"}`},
			func(c *Client) error { _, err := c.ListFilestores(); return err }, FilestoreServiceUnavailableError},
		{"create", apiCall{Method: "POST", Path: "/v2/filestores", Body: `{"label":"x"}`, Status: 409, Response: `{"code":"filestore_already_exists","reason":"exists"}`},
			func(c *Client) error { _, err := c.NewFilestore(&CreateFilestoreRequest{Label: "x"}); return err }, FilestoreAlreadyExistsError},
		{"delete", apiCall{Method: "DELETE", Path: "/v2/filestores/x", Status: 404, Response: notFound},
			func(c *Client) error { _, err := c.DeleteFilestore("x"); return err }, FilestoreNotFoundError},
		{"get share", apiCall{Method: "GET", Path: "/v2/filestores/f/shares/s", Status: 404, Response: notFound},
			func(c *Client) error { _, err := c.GetFilestoreShare("f", "s"); return err }, FilestoreNotFoundError},
		{"create share", apiCall{Method: "POST", Path: "/v2/filestores/f/shares", Body: `{"path":"bad","size_gb":1,"protocols":["nfsv4"]}`, Status: 400, Response: `{"code":"filestore_invalid_parameter","reason":"bad","details":"invalid path"}`},
			func(c *Client) error {
				_, err := c.NewFilestoreShare("f", &CreateFilestoreShareRequest{Path: "bad", SizeGB: 1, Protocols: []string{FilestoreProtocolNFSv4}})
				return err
			}, FilestoreInvalidParameterError},
		{"update share", apiCall{Method: "PUT", Path: "/v2/filestores/f/shares/s", Body: `{"protocols":["nfsv4"]}`, Status: 409, Response: `{"code":"filestore_conflict","reason":"retry"}`},
			func(c *Client) error {
				_, err := c.UpdateFilestoreShare("f", "s", &UpdateFilestoreShareRequest{Protocols: []string{FilestoreProtocolNFSv4}})
				return err
			}, FilestoreConflictError},
		{"resize share", apiCall{Method: "PUT", Path: "/v2/filestores/f/shares/s/resize", Body: `{"size_gb":0}`, Status: 400, Response: `{"code":"filestore_invalid_parameter","reason":"bad","details":"invalid size"}`},
			func(c *Client) error {
				_, err := c.ResizeFilestoreShare("f", "s", &ResizeFilestoreShareRequest{})
				return err
			}, FilestoreInvalidParameterError},
		{"delete share", apiCall{Method: "DELETE", Path: "/v2/filestores/f/shares/s", Status: 409, Response: `{"code":"filestore_conflict","reason":"retry"}`},
			func(c *Client) error { _, err := c.DeleteFilestoreShare("f", "s"); return err }, FilestoreConflictError},
		{"list shares", apiCall{Method: "GET", Path: "/v2/filestores/f/shares", Query: pagedListQuery(1), Status: 404, Response: notFound},
			func(c *Client) error { _, err := c.ListFilestoreShares("f"); return err }, FilestoreNotFoundError},
		{"list connections", apiCall{Method: "GET", Path: "/v2/filestores/f/networks", Query: pagedListQuery(1), Status: 504, Response: `{"code":"filestore_service_timeout","reason":"timeout"}`},
			func(c *Client) error { _, err := c.ListFilestoreNetworkConnections("f"); return err }, FilestoreServiceTimeoutError},
		{"connect", apiCall{Method: "POST", Path: "/v2/filestores/f/networks", Body: `{"network_id":"n","mount_ip":"1.2.3.4"}`, Status: 500, Response: `{"code":"filestore_internal_error","reason":"internal"}`},
			func(c *Client) error {
				_, err := c.ConnectFilestoreNetwork("f", &ConnectFilestoreNetworkRequest{NetworkID: "n", MountIP: "1.2.3.4"})
				return err
			}, FilestoreInternalError},
		{"disconnect", apiCall{Method: "DELETE", Path: "/v2/filestores/f/networks/c", Status: 404, Response: notFound},
			func(c *Client) error { _, err := c.DisconnectFilestoreNetwork("f", "c"); return err }, FilestoreNotFoundError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.run(newTestClient(t, tt.call))
			if !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}
}
