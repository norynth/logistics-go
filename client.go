package logistics

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	apiKey  string
	baseURL string
	http    *http.Client

	Tracking *TrackingService
	Fleet    *FleetService
	Routes   *RoutesService
}

func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:  apiKey,
		baseURL: "https://api.logistics.norynth.com/v1",
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}

	for _, opt := range opts {
		opt(c)
	}

	c.Tracking = &TrackingService{client: c}
	c.Fleet = &FleetService{client: c}
	c.Routes = &RoutesService{client: c}

	return c
}

type Option func(*Client)

func WithBaseURL(url string) Option {
	return func(c *Client) { c.baseURL = url }
}

func (c *Client) do(ctx context.Context, method, path string, body any) ([]byte, error) {
	url := fmt.Sprintf("%s%s", c.baseURL, path)
	// HTTP request logic with retries
	_ = url
	return nil, nil
}
