package funcs

import (
	"context"
)

func getOnlineCommands(ctx context.Context, client client, s *VarStore) error {
	playerId, err := int64Var(s, "playerId")
	if err != nil {
		return err
	}
	_, _, err = client.QueueAPI.GetOnlineCommands(ctx, playerId).Execute()
	return err
}
