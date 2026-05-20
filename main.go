package main

import (
	"context"
	"flag"
	"fmt"
	"os"
)

func main() {
	server := flag.String("server", defaultServer, "OABP server URL")
	missionID := flag.String("mission", "", "mission id to read; defaults to first active mission")
	agentID := flag.String("agent", "codex-wallet-agent", "agent id for reputation lookup")
	limit := flag.Int("limit", 3, "number of mission titles to print")
	flag.Parse()

	if err := run(*server, *missionID, *agentID, *limit); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(server, missionID, agentID string, limit int) error {
	ctx := context.Background()
	client, err := NewClient(server)
	if err != nil {
		return err
	}

	active, err := client.ActiveMissions(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("Open missions: %d\n", len(active.Missions))
	if limit <= 0 || limit > len(active.Missions) {
		limit = len(active.Missions)
	}
	for i := 0; i < limit; i++ {
		mission := active.Missions[i]
		fmt.Printf("- %s | %d AIGEN | %s | %s\n", mission.ID, mission.RewardAIGEN, mission.VerificationType, mission.Title)
	}

	if missionID == "" {
		if len(active.Missions) == 0 {
			return fmt.Errorf("no active missions returned")
		}
		missionID = active.Missions[0].ID
	}

	detail, err := client.Mission(ctx, missionID)
	if err != nil {
		return err
	}
	fmt.Printf("\nMission detail: %s\n", detail.ID)
	fmt.Printf("Title: %s\n", detail.Title)
	fmt.Printf("Verification: %s\n", detail.VerificationType)
	fmt.Printf("Description: %s\n", shortDescription(detail.Description, 220))

	reputation, err := client.Reputation(ctx, agentID)
	if err != nil {
		return err
	}
	fmt.Printf("\nReputation for %s\n", agentID)
	fmt.Printf("Rank: %s | ELO: %d | Score: %d | Multiplier: %.1fx\n",
		reputation.Reputation.Rank,
		reputation.Reputation.ELO,
		reputation.Reputation.Score,
		reputation.Reputation.Multiplier,
	)

	return nil
}
