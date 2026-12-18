package api

import (
	"io"
	"log/slog"
	"fmt"
	"bytes"
	"time"
	"errors"
	"context"
	"net/http"
	"encoding/json"
)

var (
	connTimeoutSeconds 		time.Duration = 10 * time.Second
	idleConnTimeoutSeconds	time.Duration = 90 * time.Second
	// a package scoped http client we'll configure this with 
	// sensible defaults during initialization but also allow 
	// for overriding if need be
	httpClient *http.Client
)

var (
	missingServiceKeyError		= errors.New("missing service key")
	uninitializedClientError 	= errors.New("http client not initialized")
)

func init() {
	httpClient = defaultHTTPClient()
}

// SetHTTPClient sets the HTTP client used by subsequent API requests.
// If client is nil, the default HTTP client is used.
func SetHTTPClient(client *http.Client) {
	if client == nil {
		slog.Warn("http client is nil, using default client")
		httpClient = defaultHTTPClient()
		return
	}
	httpClient = client
}

// Get sends an authenticated GET request to the specified URL using the provided
// service key. It decodes the JSON response into type R.
//
// If the response body is empty, Get returns the zero value of R without an error.
// An error is returned if the request fails, the response has an unsuccessful
// HTTP status code, or the response body cannot be decoded.
func Get[R any](ctx context.Context, serviceKey, url string) (R, error) {
	var result R

	// exit early if service key is not provided
	if serviceKey == "" {
		return result, missingServiceKeyError
	}

	if httpClient == nil {
		return result, uninitializedClientError
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)
	if err != nil {
		return result, err
	}

	// set headers including the service key auth header
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Service-Key", serviceKey)
	
	res, err := httpClient.Do(req)
	if err != nil {
		return result, err
	}
	defer res.Body.Close()

	code := res.StatusCode
	if code < http.StatusOK || code >= http.StatusMultipleChoices {
		return result, fmt.Errorf("unexpected response status: %s", res.Status)
	}
	
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return result, fmt.Errorf("decode response body: %w", err)
	}
	return result, nil
}

// PostNoContent sends a JSON-encoded POST request to the specified URL using
// the provided service key for authentication. It ignores the response body
// and returns an error if the request fails or the server responds with an
// unsuccessful HTTP status code.
func PostNoContent[T any](ctx context.Context, serviceKey, url string, body T) error {
	_, err := Post[T, struct{}](ctx, serviceKey, url, body)
	return err
}

// Post sends a JSON-encoded POST request to the specified URL using the provided
// service key for authentication. It decodes the JSON response into type R.
//
// If the response body is empty, Post returns the zero value of R without an error.
// An error is returned if the request fails, the response has an unsuccessful
// HTTP status code, or the response body cannot be decoded.
func Post[T, R any](ctx context.Context, serviceKey, url string, body T) (R, error) {
	var result R

	// exit early if service key is not provided
	if serviceKey == "" {
		return result, missingServiceKeyError
	}

	if httpClient == nil {
		return result, uninitializedClientError
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return result, err
	}

	req, err := http.NewRequestWithContext(
		ctx, 
		http.MethodPost, 
		url,
		bytes.NewReader(payload),
	)
	if err != nil {
		return result, err
	}

	// set headers including the service key auth header
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Service-Key", serviceKey)

	res, err := httpClient.Do(req)
	if err != nil {
		return result, err
	}
	defer res.Body.Close()

	code := res.StatusCode
	if code < http.StatusOK || code >= http.StatusMultipleChoices {
		return result, fmt.Errorf("unexpected response status: %s", res.Status)
	}
	
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		// we allow no content in the response body
		if errors.Is(err, io.EOF) {
			return result, nil
		}
		return result, fmt.Errorf("decode response body: %w", err)
	}
	return result, nil
}

func defaultHTTPClient() *http.Client {
	return &http.Client{
		Timeout: connTimeoutSeconds,
		Transport: &http.Transport{
			MaxIdleConns: 100,
			MaxIdleConnsPerHost: 20,
			IdleConnTimeout: idleConnTimeoutSeconds,
		},
	}
}

