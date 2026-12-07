package civogo

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestListTeams(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/teams": `[{"id":"12345","name":"admin"}]`,
	})
	defer server.Close()

	got, err := client.ListTeams()
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got[0].ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got[0].ID)
	}
	if got[0].Name != "admin" {
		t.Errorf("Expected %s, got %s", "admin", got[0].Name)
	}
}

func TestCreateTeam(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/teams": `{"name":"Org Admin"}`,
	})
	defer server.Close()

	got, err := client.CreateTeam("Org Admin")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.Name != "Org Admin" {
		t.Errorf("Expected %s, got %s", "admin", got.Name)
	}
}

func TestRenameTeam(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/teams/12345": `{"id":"12345","name":"New Admin"}`,
	})
	defer server.Close()

	got, err := client.RenameTeam("12345", "New Admin")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}
	if got.Name != "New Admin" {
		t.Errorf("Expected %s, got %s", "admin", got.Name)
	}
}

func TestDeleteTeam(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/teams/12345": `{"result":"success"}`,
	})
	defer server.Close()

	got, err := client.DeleteTeam("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.Result != "success" {
		t.Errorf("Expected %s, got %s", "success", got.Result)
	}
}

func TestListTeamMembers(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/teams/12345/members": `[{"id":"abcde","user_id":"bcdef"}]`,
	})
	defer server.Close()

	got, err := client.ListTeamMembers("12345")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got[0].ID != "abcde" {
		t.Errorf("Expected %s, got %s", "12345", got[0].ID)
	}
	if got[0].UserID != "bcdef" {
		t.Errorf("Expected %s, got %s", "bcdef", got[0].UserID)
	}
}

func TestAddTeamMember(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/teams/12345/members": `[{"id":"abcde","user_id":"bcdef"}]`,
	})
	defer server.Close()

	got, err := client.AddTeamMember("12345", "abcde", "*.*", "")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got[0].ID != "abcde" {
		t.Errorf("Expected %s, got %s", "12345", got[0].ID)
	}
	if got[0].UserID != "bcdef" {
		t.Errorf("Expected %s, got %s", "bcdef", got[0].UserID)
	}
}

func TestUpdateTeamMember(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/teams/12345/members/abcde": `{"id":"12345","permissions":"*.*"}`,
	})
	defer server.Close()

	got, err := client.UpdateTeamMember("12345", "abcde", "*.*", "")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.ID != "12345" {
		t.Errorf("Expected %s, got %s", "12345", got.ID)
	}
	if got.Permissions != "*.*" {
		t.Errorf("Expected %s, got %s", "*.*", got.Permissions)
	}
}

func TestRemoveTeamMember(t *testing.T) {
	client, server, _ := NewClientForTesting(map[string]string{
		"/v2/teams/12345/members/abcde": `{"result":"success"}`,
	})
	defer server.Close()

	got, err := client.RemoveTeamMember("12345", "abcde")
	if err != nil {
		t.Errorf("Request returned an error: %s", err)
		return
	}
	if got.Result != "success" {
		t.Errorf("Expected %s, got %s", "success", got.Result)
	}
}

const teamJSON = `{"id":"team-1","name":"Owners","created_at":"2023-01-01T00:00:00Z","updated_at":"2023-01-02T00:00:00Z"}`

var wantTeam = Team{
	ID:        "team-1",
	Name:      "Owners",
	CreatedAt: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
	UpdatedAt: time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC),
}

const teamMemberJSON = `{"id":"member-1","team_id":"team-1","user_id":"user-1","permissions":"*.*","roles":"owner","created_at":"2023-01-01T00:00:00Z","updated_at":"2023-01-02T00:00:00Z"}`

var wantTeamMember = TeamMember{
	ID:          "member-1",
	TeamID:      "team-1",
	UserID:      "user-1",
	Permissions: "*.*",
	Roles:       "owner",
	CreatedAt:   time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
	UpdatedAt:   time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC),
}

func TestListTeamsRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/teams", Response: `[` + teamJSON + `]`})
	got, err := client.ListTeams()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []Team{wantTeam}) {
		t.Errorf("got %+v, want %+v", got, []Team{wantTeam})
	}
}

func TestTeamWriteRequests(t *testing.T) {
	tests := []struct {
		name string
		call apiCall
		run  func(c *Client) (*Team, error)
	}{
		{
			name: "CreateTeam",
			call: apiCall{Method: "POST", Path: "/v2/teams", Body: `{"name":"Owners"}`, Response: teamJSON},
			run:  func(c *Client) (*Team, error) { return c.CreateTeam("Owners") },
		},
		{
			name: "RenameTeam",
			call: apiCall{Method: "PUT", Path: "/v2/teams/team-1", Body: `{"name":"Owners"}`, Response: teamJSON},
			run:  func(c *Client) (*Team, error) { return c.RenameTeam("team-1", "Owners") },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.run(newTestClient(t, tt.call))
			if err != nil {
				t.Fatal(err)
			}
			if *got != wantTeam {
				t.Errorf("got %+v, want %+v", *got, wantTeam)
			}
		})
	}
}

func TestTeamDeleteRequests(t *testing.T) {
	tests := []struct {
		name string
		call apiCall
		run  func(c *Client) (*SimpleResponse, error)
	}{
		{
			name: "DeleteTeam",
			call: apiCall{Method: "DELETE", Path: "/v2/teams/team-1", Response: `{"result":"success"}`},
			run:  func(c *Client) (*SimpleResponse, error) { return c.DeleteTeam("team-1") },
		},
		{
			name: "RemoveTeamMember",
			call: apiCall{Method: "DELETE", Path: "/v2/teams/team-1/members/member-1", Response: `{"result":"success"}`},
			run:  func(c *Client) (*SimpleResponse, error) { return c.RemoveTeamMember("team-1", "member-1") },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.run(newTestClient(t, tt.call))
			if err != nil {
				t.Fatal(err)
			}
			if got.Result != ResultSuccess {
				t.Errorf("got result %q, want success", got.Result)
			}
		})
	}
}

func TestFindTeam(t *testing.T) {
	const list = `[{"id":"team-1","name":"Owners"},{"id":"team-2","name":"Developers"},{"id":"team-10","name":"Owners Backup"}]`
	tests := []struct {
		name    string
		search  string
		want    string
		wantErr error
	}{
		{"exact ID among partial ID matches", "team-1", "team-1", nil},
		{"exact name among partial name matches", "Owners", "team-1", nil},
		{"exact name listed after a partial match", "Owners Backup", "team-10", nil},
		{"single partial match", "Dev", "team-2", nil},
		{"multiple partial matches", "team-", "", MultipleMatchesError},
		{"no match", "Admins", "", ZeroMatchesError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/teams", Response: list})
			got, err := client.FindTeam(tt.search)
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

func TestListTeamMembersRequest(t *testing.T) {
	client := newTestClient(t, apiCall{Method: "GET", Path: "/v2/teams/team-1/members", Response: `[` + teamMemberJSON + `]`})
	got, err := client.ListTeamMembers("team-1")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []TeamMember{wantTeamMember}) {
		t.Errorf("got %+v, want %+v", got, []TeamMember{wantTeamMember})
	}
}

func TestAddTeamMemberRequest(t *testing.T) {
	client := newTestClient(t,
		apiCall{Method: "POST", Path: "/v2/teams/team-1/members", Body: `{"user_id":"user-1","permissions":"*.*","roles":"owner"}`, Response: teamMemberJSON},
		apiCall{Method: "GET", Path: "/v2/teams/team-1/members", Response: `[` + teamMemberJSON + `]`},
	)
	got, err := client.AddTeamMember("team-1", "user-1", "*.*", "owner")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []TeamMember{wantTeamMember}) {
		t.Errorf("got %+v, want %+v", got, []TeamMember{wantTeamMember})
	}
}

func TestAddTeamMemberListFails(t *testing.T) {
	client := newTestClient(t,
		apiCall{Method: "POST", Path: "/v2/teams/team-1/members", Body: `{"user_id":"user-1","permissions":"*.*","roles":"owner"}`, Response: teamMemberJSON},
		apiCall{Method: "GET", Path: "/v2/teams/team-1/members", Status: 500, Response: `{"status":500}`},
	)
	if _, err := client.AddTeamMember("team-1", "user-1", "*.*", "owner"); !errors.Is(err, InternalServerError) {
		t.Errorf("got %v, want InternalServerError", err)
	}
}

func TestUpdateTeamMemberRequest(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "POST",
		Path:     "/v2/teams/team-1/members/member-1",
		Body:     `{"permissions":"*.*","roles":"owner"}`,
		Response: teamMemberJSON,
	})
	got, err := client.UpdateTeamMember("team-1", "member-1", "*.*", "owner")
	if err != nil {
		t.Fatal(err)
	}
	if *got != wantTeamMember {
		t.Errorf("got %+v, want %+v", *got, wantTeamMember)
	}
}

func TestTeamErrors(t *testing.T) {
	teams := apiCall{Method: "GET", Path: "/v2/teams"}
	checkMethodErrors(t, []methodErrorCase{
		{name: "ListTeams", call: teams, run: func(c *Client) error { _, err := c.ListTeams(); return err }},
		{name: "FindTeam", call: teams, run: func(c *Client) error { _, err := c.FindTeam("Owners"); return err }},
		{
			name: "CreateTeam",
			call: apiCall{Method: "POST", Path: "/v2/teams", Body: `{"name":"Owners"}`},
			run:  func(c *Client) error { _, err := c.CreateTeam("Owners"); return err },
		},
		{
			name: "RenameTeam",
			call: apiCall{Method: "PUT", Path: "/v2/teams/team-1", Body: `{"name":"Owners"}`},
			run:  func(c *Client) error { _, err := c.RenameTeam("team-1", "Owners"); return err },
		},
		{
			name: "DeleteTeam",
			call: apiCall{Method: "DELETE", Path: "/v2/teams/team-1"},
			run:  func(c *Client) error { _, err := c.DeleteTeam("team-1"); return err },
		},
		{
			name: "ListTeamMembers",
			call: apiCall{Method: "GET", Path: "/v2/teams/team-1/members"},
			run:  func(c *Client) error { _, err := c.ListTeamMembers("team-1"); return err },
		},
		{
			name:   "AddTeamMember",
			call:   apiCall{Method: "POST", Path: "/v2/teams/team-1/members", Body: `{"user_id":"user-1","permissions":"*.*","roles":"owner"}`},
			run:    func(c *Client) error { _, err := c.AddTeamMember("team-1", "user-1", "*.*", "owner"); return err },
			noBody: true,
		},
		{
			name: "UpdateTeamMember",
			call: apiCall{Method: "POST", Path: "/v2/teams/team-1/members/member-1", Body: `{"permissions":"*.*","roles":"owner"}`},
			run:  func(c *Client) error { _, err := c.UpdateTeamMember("team-1", "member-1", "*.*", "owner"); return err },
		},
		{
			name: "RemoveTeamMember",
			call: apiCall{Method: "DELETE", Path: "/v2/teams/team-1/members/member-1"},
			run:  func(c *Client) error { _, err := c.RemoveTeamMember("team-1", "member-1"); return err },
		},
	})
}
