package twitch

import (
	"errors"
	"fmt"

	"github.com/kWAYTV/twitch-points-miner/internal/domain"
	"github.com/kWAYTV/twitch-points-miner/internal/jsonvalue"
	"github.com/kWAYTV/twitch-points-miner/internal/random"
	"github.com/kWAYTV/twitch-points-miner/internal/twitchapi"
)

// ContributeToCommunityGoals mirrors the site behavior by spending points into active community goals.
func (t *Client) ContributeToCommunityGoals(streamer *domain.Streamer) {
	if streamer == nil || !streamer.Settings.CommunityGoals || len(streamer.CommunityGoals) == 0 {
		return
	}
	if !hasActiveCommunityGoal(streamer.CommunityGoals) {
		return
	}

	op := twitchapi.GQLOperations.UserPointsContribution.With(map[string]interface{}{"channelLogin": streamer.Username})
	resp, err := t.PostGQL(op)
	if err != nil {
		return
	}
	contribs := jsonvalue.At(resp, "data.user.channel.self.communityPoints.goalContributions")
	arr, ok := contribs.([]interface{})
	if !ok {
		return
	}
	for _, raw := range arr {
		goalContribution, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		goalData, _ := goalContribution["goal"].(map[string]interface{})
		goalID, _ := goalData["id"].(string)
		if goalID == "" {
			continue
		}
		goal := streamer.CommunityGoals[goalID]
		if goal == nil {
			continue
		}
		userPoints := jsonvalue.Int(goalContribution["userPointsContributedThisStream"])
		userLeft := goal.PerStreamUserMaximumContribution - userPoints
		amount := min(goal.AmountLeft(), userLeft, streamer.ChannelPoints)
		if amount > 0 {
			_ = t.ContributeToCommunityGoal(streamer, goalID, goal.Title, amount)
		}
	}
}

// ContributeToCommunityGoal sends a single contribution transaction.
func (t *Client) ContributeToCommunityGoal(streamer *domain.Streamer, goalID, title string, amount int) error {
	if amount <= 0 || goalID == "" {
		return nil
	}
	op := twitchapi.GQLOperations.ContributeCommunityPointsCommunityGoal.With(map[string]interface{}{
		"input": map[string]interface{}{
			"amount":        amount,
			"channelID":     streamer.ChannelID,
			"goalID":        goalID,
			"transactionID": random.Hex(16),
		},
	})
	err := t.mutate(op, "contributeCommunityPointsCommunityGoal")
	var refused refusedError
	if errors.As(err, &refused) {
		return fmt.Errorf("unable to contribute to %s: %s", title, refused.reason)
	}
	if err != nil {
		return err
	}
	streamer.Spend(amount)
	return nil
}

// hasActiveCommunityGoal reports whether any goal is started and still in stock.
func hasActiveCommunityGoal(goals map[string]*domain.CommunityGoal) bool {
	for _, goal := range goals {
		if goal != nil && goal.Status == "STARTED" && goal.IsInStock {
			return true
		}
	}
	return false
}
