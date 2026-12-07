package civogo

import "testing"

func TestExchangeAuthToken(t *testing.T) {
	client := newTestClient(t, apiCall{
		Method:   "POST",
		Path:     "/v2/auth/exchange",
		Body:     `{"scope":"openid"}`,
		Response: `{"access_token":"at","token_type":"Bearer","refresh_token":"rt","expires_in":3600,"id_token":"it","account_id":"acc-1"}`,
	})

	got, err := client.ExchangeAuthToken(&ExchangeAuthTokenRequest{Scope: "openid"})
	if err != nil {
		t.Fatal(err)
	}
	want := ExchangeAuthTokenResponse{AccessToken: "at", TokenType: "Bearer", RefreshToken: "rt", ExpiresIn: 3600, IDToken: "it", AccountID: "acc-1"}
	if *got != want {
		t.Errorf("got %+v, want %+v", *got, want)
	}
}

func TestExchangeAuthTokenErrors(t *testing.T) {
	checkMethodErrors(t, []methodErrorCase{{
		name: "ExchangeAuthToken",
		call: apiCall{Method: "POST", Path: "/v2/auth/exchange", Body: `{"scope":"openid"}`},
		run: func(c *Client) error {
			_, err := c.ExchangeAuthToken(&ExchangeAuthTokenRequest{Scope: "openid"})
			return err
		},
	}})
}
