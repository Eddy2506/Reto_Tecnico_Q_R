package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/eddy/matrix-pipeline/go-api/internal/model"
)

type StatsClient struct {
	baseURL    string
	httpClient *http.Client
}

type statsRequest struct {
	Matrices map[string][][]float64 `json:"matrices"`
}

func NewStatsClient(baseURL string, timeout time.Duration) *StatsClient {
	return &StatsClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *StatsClient) Compute(ctx context.Context, token string, q, r [][]float64) (*model.StatsResult, error) {
	payload := statsRequest{
		Matrices: map[string][][]float64{
			"Q": q,
			"R": r,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal stats payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/stats", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create stats request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call stats api: %w", err)
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("read stats response: %w", err)
	}

	if res.StatusCode >= 300 {
		return nil, fmt.Errorf("stats api returned %d: %s", res.StatusCode, string(raw))
	}

	var stats model.StatsResult
	if err := json.Unmarshal(raw, &stats); err != nil {
		return nil, fmt.Errorf("decode stats response: %w", err)
	}
	return &stats, nil
}
