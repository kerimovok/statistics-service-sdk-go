package statisticssdk

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	apiPathPrefix  = "/api/v1"
	defaultTimeout = 30 * time.Second
)

// Config holds configuration for the statistics service client
type Config struct {
	BaseURL string        // Statistics service base URL (e.g. "http://localhost:3006")
	Timeout time.Duration // Request timeout (default 30 seconds)
}

// Client is the statistics service HTTP client
type Client struct {
	baseURL string
	client  *http.Client
}

// APIError represents an error returned by the statistics service API
type APIError struct {
	StatusCode int
	Message    string
	Body       string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("statistics service returned status %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("statistics service returned status %d: %s", e.StatusCode, e.Body)
}

// IsAPIError checks if an error is an APIError and returns it
func IsAPIError(err error) (*APIError, bool) {
	var apiErr *APIError
	if err != nil && errors.As(err, &apiErr) {
		return apiErr, true
	}
	return nil, false
}

func parseErrorResponse(statusCode int, body []byte) *APIError {
	var errorResp struct {
		Message string `json:"message"`
		Success bool   `json:"success"`
		Status  int    `json:"status"`
		Error   string `json:"error"`
	}
	bodyStr := string(body)
	if err := json.Unmarshal(body, &errorResp); err == nil && (errorResp.Message != "" || errorResp.Error != "") {
		errMessage := errorResp.Error
		if errMessage == "" {
			errMessage = errorResp.Message
		}
		return &APIError{StatusCode: statusCode, Message: errMessage, Body: bodyStr}
	}
	return &APIError{StatusCode: statusCode, Message: bodyStr, Body: bodyStr}
}

func statusIn(code int, codes []int) bool {
	for _, c := range codes {
		if code == c {
			return true
		}
	}
	return false
}

func (c *Client) do(ctx context.Context, method, path string, body []byte, successStatuses []int, result interface{}, wrapErr string) error {
	var req *http.Request
	var err error
	if len(body) > 0 {
		req, err = http.NewRequestWithContext(ctx, method, path, bytes.NewReader(body))
	} else {
		req, err = http.NewRequestWithContext(ctx, method, path, nil)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", wrapErr, err)
	}
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", wrapErr, err)
	}
	defer resp.Body.Close()

	if !statusIn(resp.StatusCode, successStatuses) {
		respBody, _ := io.ReadAll(resp.Body)
		return parseErrorResponse(resp.StatusCode, respBody)
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("%s: %w", wrapErr, err)
		}
	}
	return nil
}

// NewClient creates a new statistics service client
func NewClient(config Config) (*Client, error) {
	if config.BaseURL == "" {
		return nil, fmt.Errorf("base URL is required")
	}
	baseURL := strings.TrimRight(config.BaseURL, "/")
	timeout := config.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}
	return &Client{
		baseURL: baseURL,
		client:  &http.Client{Timeout: timeout},
	}, nil
}

// EventsAggregateResponse is the response from GET /api/v1/events/aggregate (time-series, grouped-counts, or list format)
type EventsAggregateResponse struct {
	Data interface{}            `json:"data"`
	Meta map[string]interface{} `json:"meta,omitempty"`
}

// EventsAggregate calls GET /api/v1/events/aggregate with the given query string (format, group_by, interval, etc.)
func (c *Client) EventsAggregate(ctx context.Context, queryString string) (*EventsAggregateResponse, error) {
	path := c.baseURL + apiPathPrefix + "/events/aggregate"
	if queryString != "" {
		path += "?" + queryString
	}
	var result EventsAggregateResponse
	err := c.do(ctx, http.MethodGet, path, nil, []int{http.StatusOK}, &result, "failed to aggregate events")
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// EventsTimeSeries calls GET /api/v1/events/time-series (time-series)
func (c *Client) EventsTimeSeries(ctx context.Context, queryString string) (*EventsAggregateResponse, error) {
	path := c.baseURL + apiPathPrefix + "/events/time-series"
	if queryString != "" {
		path += "?" + queryString
	}
	var result EventsAggregateResponse
	err := c.do(ctx, http.MethodGet, path, nil, []int{http.StatusOK}, &result, "failed to get events time-series")
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// EventsGroupedCounts calls GET /api/v1/events/grouped-counts (grouped counts)
func (c *Client) EventsGroupedCounts(ctx context.Context, queryString string) (*EventsAggregateResponse, error) {
	path := c.baseURL + apiPathPrefix + "/events/grouped-counts"
	if queryString != "" {
		path += "?" + queryString
	}
	var result EventsAggregateResponse
	err := c.do(ctx, http.MethodGet, path, nil, []int{http.StatusOK}, &result, "failed to get events grouped-counts")
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// EventsList calls GET /api/v1/events/list (filtered, paginated list)
func (c *Client) EventsList(ctx context.Context, queryString string) (*EventsAggregateResponse, error) {
	path := c.baseURL + apiPathPrefix + "/events/list"
	if queryString != "" {
		path += "?" + queryString
	}
	var result EventsAggregateResponse
	err := c.do(ctx, http.MethodGet, path, nil, []int{http.StatusOK}, &result, "failed to list events")
	if err != nil {
		return nil, err
	}
	return &result, nil
}
