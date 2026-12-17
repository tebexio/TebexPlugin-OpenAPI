package funcs

import (
	"context"
)

func getCommunityGoal(ctx context.Context, client client, s *VarStore) error {
	id, err := int64Var(s, "communityGoalId")
	if err != nil {
		return err
	}
	_, _, err = client.CommunityGoalsAPI.GetCommunityGoal(ctx, id).Execute()
	return err
}
