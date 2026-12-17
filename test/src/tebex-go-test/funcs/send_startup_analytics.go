package funcs

import (
	"context"
)

func sendStartupAnalytics(ctx context.Context, client client, s *VarStore) error {
	_, err := client.AnalyticsAPI.SendStartupAnalytics(ctx).RequestBody(map[string]interface{}{}).Execute()
	return err
}
