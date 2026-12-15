package api

import (
	"time"
	"net/http"
)

type (
	Client struct {
		httpClient *http.Client
		serviceKey string
	}
)

func NewClient(serviceKey string) *Client {
	httpClient := &http.Client{Timeout: 10 * time.Second}
	return &Client{httpClient: httpClient, serviceKey: serviceKey}
}

func (c *Client) Post() {
}

