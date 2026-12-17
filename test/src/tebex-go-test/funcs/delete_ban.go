package funcs

import (
	"context"
)

func deleteBan(ctx context.Context, client client, s *VarStore) error {
	_, err := client.BansAPI.DeleteBan(ctx, optString(s, "banUser", "TebexDev")).Execute()
	return err
}
