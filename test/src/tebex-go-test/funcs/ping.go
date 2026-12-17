package funcs

import (
	"context"
)

func ping(ctx context.Context, client client, s *VarStore) error {
	_, _, err := client.PlatformAPI.Ping(ctx).Execute()
	return err
}
