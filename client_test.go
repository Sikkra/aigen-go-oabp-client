package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientCallsRequiredEndpoints(t *testing.T) {
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/missions/active":
			writeJSON(t, w, ActiveMissions{Count: 1, Missions: []Mission{{
				ID:               "mis_1",
				Title:            "Example",
				RewardAIGEN:      50,
				VerificationType: "oracle",
			}}})
		case "/missions/mis_1":
			writeJSON(t, w, Mission{ID: "mis_1", Title: "Example", Description: "Read me", VerificationType: "oracle"})
		case "/agents/agent-1/reputation":
			writeJSON(t, w, ReputationResponse{AgentID: "agent-1", Reputation: Reputation{Rank: "Newcomer", ELO: 1400}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.ActiveMissions(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Mission(context.Background(), "mis_1"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Reputation(context.Background(), "agent-1"); err != nil {
		t.Fatal(err)
	}

	want := []string{"/missions/active", "/missions/mis_1", "/agents/agent-1/reputation"}
	for i, path := range want {
		if paths[i] != path {
			t.Fatalf("path %d = %q, want %q", i, paths[i], path)
		}
	}
}

func TestReputationFallsBackToCurrentAPIPath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/agents/agent-1/reputation" {
			writeJSON(t, w, ReputationResponse{AgentID: "agent-1", Reputation: Reputation{Rank: "Contributor", ELO: 1550}})
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	reputation, err := client.Reputation(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if reputation.Reputation.Rank != "Contributor" {
		t.Fatalf("rank = %q", reputation.Reputation.Rank)
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Fatal(err)
	}
}
