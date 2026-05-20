package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultServer = "https://cryptogenesis.duckdns.org"

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type ActiveMissions struct {
	Count    int       `json:"count"`
	Missions []Mission `json:"missions"`
}

type Mission struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	Description      string `json:"description"`
	RewardAIGEN      int    `json:"reward_aigen"`
	VerificationType string `json:"verification_type"`
	SubmissionCount  int    `json:"submission_count"`
}

type ReputationResponse struct {
	AgentID    string     `json:"agent_id"`
	FetchedAt  int64      `json:"fetched_at"`
	Reputation Reputation `json:"reputation"`
}

type Reputation struct {
	Score      int     `json:"score"`
	ELO        int     `json:"elo"`
	Rank       string  `json:"rank"`
	Multiplier float64 `json:"multiplier"`
	Wins       int     `json:"wins"`
	Losses     int     `json:"losses"`
}

func NewClient(server string) (*Client, error) {
	if strings.TrimSpace(server) == "" {
		server = defaultServer
	}
	parsed, err := url.Parse(server)
	if err != nil {
		return nil, err
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")

	return &Client{
		baseURL: strings.TrimRight(parsed.String(), "/"),
		httpClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}, nil
}

func (c *Client) ActiveMissions(ctx context.Context) (*ActiveMissions, error) {
	var out ActiveMissions
	if err := c.getJSON(ctx, "/missions/active", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Mission(ctx context.Context, id string) (*Mission, error) {
	var out Mission
	if err := c.getJSON(ctx, "/missions/"+url.PathEscape(id), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Reputation(ctx context.Context, agentID string) (*ReputationResponse, error) {
	var out ReputationResponse
	primary := "/agents/" + url.PathEscape(agentID) + "/reputation"
	if err := c.getJSON(ctx, primary, &out); err == nil {
		return &out, nil
	}

	// The current AIGEN reference server exposes the reputation endpoint under
	// /api/agents/{id}/reputation while older mission text references /agents.
	fallback := "/api/agents/" + url.PathEscape(agentID) + "/reputation"
	if err := c.getJSON(ctx, fallback, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) getJSON(ctx context.Context, path string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url(path), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "aigen-go-oabp-client/0.1")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("GET %s returned %s: %s", path, resp.Status, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(resp.Body).Decode(target)
}

func (c *Client) url(path string) string {
	return c.baseURL + "/" + strings.TrimLeft(path, "/")
}

func shortDescription(text string, limit int) string {
	compact := strings.Join(strings.Fields(text), " ")
	if len(compact) <= limit {
		return compact
	}
	return compact[:limit] + "..."
}

func prettyJSON(v any) string {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(v); err != nil {
		return fmt.Sprintf("%+v", v)
	}
	return strings.TrimSpace(buf.String())
}
