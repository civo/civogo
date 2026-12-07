package civogo

import (
	"bytes"
	"encoding/json"
	"net/url"
	"time"
)

// Charge represents a Civo resource with number of hours within the specified billing period
type Charge struct {
	Code          string    `json:"code"`
	Label         string    `json:"label"`
	From          time.Time `json:"from"`
	To            time.Time `json:"to"`
	NumHours      int       `json:"num_hours"`
	SizeGigabytes int       `json:"size_gb"`
}

// ListCharges returns all charges for the calling API account
func (c *Client) ListCharges(from, to time.Time) ([]Charge, error) {
	query := url.Values{
		"from": {from.Format(time.RFC3339)},
		"to":   {to.Format(time.RFC3339)},
	}

	resp, err := c.SendGetRequest("/v2/charges?" + query.Encode())
	if err != nil {
		return nil, decodeError(err)
	}

	charges := make([]Charge, 0)
	if err := json.NewDecoder(bytes.NewReader(resp)).Decode(&charges); err != nil {
		return nil, err
	}

	return charges, nil
}
