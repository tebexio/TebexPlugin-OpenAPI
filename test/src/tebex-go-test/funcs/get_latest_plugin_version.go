package funcs

import (
	"context"
)

func getLatestPluginVersion(ctx context.Context, client client, s *VarStore) error {
	_, _, err := client.PlatformAPI.GetLatestPluginVersion(ctx, optString(s, "platform", "bukkit")).Execute()
	return err
}
