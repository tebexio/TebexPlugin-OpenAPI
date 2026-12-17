package funcs

import (
	"context"
)

func getCommunityGoals(ctx context.Context, client client, s *VarStore) error {
	_, _, err := client.CommunityGoalsAPI.GetCommunityGoals(ctx).Execute()
	return err
}
