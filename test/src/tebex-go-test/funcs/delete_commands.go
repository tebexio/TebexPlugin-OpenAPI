package funcs

import (
	"context"
	"strconv"
	"strings"

	TebexPlugin "github.com/tebexio/TebexPlugin"
)

func deleteCommands(ctx context.Context, client client, s *VarStore) error {
	var ids []int64
	for _, v := range strings.Split(optString(s, "commandIds", ""), ",") {
		if v = strings.TrimSpace(v); v == "" {
			continue
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return err
		}
		ids = append(ids, n)
	}
	if ids == nil {
		ids = []int64{}
	}
	_, err := client.QueueAPI.DeleteCommands(ctx).DeleteCommandsRequest(TebexPlugin.DeleteCommandsRequest{Ids: ids}).Execute()
	return err
}
