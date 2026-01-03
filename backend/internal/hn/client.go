package hn

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	if baseURL == "" {
		// Use API root without version. Paths add /v0/...
		baseURL = "https://hacker-news.firebaseio.com"
	}
	return &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 12 * time.Second},
	}
}

func (c *Client) getJSON(ctx context.Context, path string, v any) error {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return err
	}
	u.Path = fmt.Sprintf("%s.json", path)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String()+"?print=pretty", nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("hn api status %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

func (c *Client) GetItem(ctx context.Context, id int) (Item, error) {
	var item Item
	if id <= 0 {
		return item, errors.New("invalid id")
	}
	if err := c.getJSON(ctx, fmt.Sprintf("/v0/item/%d", id), &item); err != nil {
		return Item{}, err
	}
	return item, nil
}

func (c *Client) GetUser(ctx context.Context, id string) (User, error) {
	var user User
	if id == "" {
		return user, errors.New("invalid user id")
	}
	if err := c.getJSON(ctx, fmt.Sprintf("/v0/user/%s", id), &user); err != nil {
		return User{}, err
	}
	return user, nil
}

func (c *Client) GetIDs(ctx context.Context, list string) ([]int, error) {
	var ids []int
	if err := c.getJSON(ctx, "/v0/"+list, &ids); err != nil {
		return nil, err
	}
	return ids, nil
}

func (c *Client) GetUpdates(ctx context.Context) (Updates, error) {
	var u Updates
	if err := c.getJSON(ctx, "/v0/updates", &u); err != nil {
		return u, err
	}
	return u, nil
}
