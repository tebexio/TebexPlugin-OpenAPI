package funcs

import (
	"context"
)

func getOfflineCommands(ctx context.Context, client client, s *VarStore) error {
	_, _, err := client.QueueAPI.GetOfflineCommands(ctx).Execute()
	return err
}
