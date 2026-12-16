package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/darvazeh/darvazeh/core/api"
)

// Client talks to darvazehd over the local API (docs/api.md).
type Client struct {
	Base string // http://127.0.0.1:<port>
	HTTP *http.Client
}

// NewClient returns a client for the service on port. The API port is also the
// proxy browsers use, so requests must never go through a proxy themselves.
func NewClient(port int) *Client {
	return &Client{
		Base: fmt.Sprintf("http://127.0.0.1:%d", port),
		HTTP: &http.Client{
			Timeout:   3 * time.Second,
			Transport: &http.Transport{Proxy: nil},
		},
	}
}

func (c *Client) do(method, path string, params url.Values, out any) error {
	u := c.Base + path
	if len(params) > 0 {
		u += "?" + params.Encode()
	}
	req, err := http.NewRequest(method, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Darvazeh", "1")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s %s: %s", method, path, resp.Status)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// Status reads GET /api/status.
func (c *Client) Status() (api.Status, error) {
	var st api.Status
	err := c.do(http.MethodGet, "/api/status", nil, &st)
	return st, err
}

// Post calls a POST endpoint such as "connect" with optional key/value pairs
// and returns the "ok" field of the answer.
func (c *Client) Post(name string, kv ...string) (bool, error) {
	params := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		params.Set(kv[i], kv[i+1])
	}
	var ans struct {
		OK bool `json:"ok"`
	}
	err := c.do(http.MethodPost, "/api/"+name, params, &ans)
	return ans.OK, err
}

// Alive reports whether the service answers.
func (c *Client) Alive() bool {
	_, err := c.Status()
	return err == nil
}
