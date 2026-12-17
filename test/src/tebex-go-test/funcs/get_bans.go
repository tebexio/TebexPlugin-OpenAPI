package funcs

import (
	"context"
)

func getBans(ctx context.Context, client client, s *VarStore) error {
	_, _, err := client.BansAPI.GetBans(ctx).Execute()
	return err
}
