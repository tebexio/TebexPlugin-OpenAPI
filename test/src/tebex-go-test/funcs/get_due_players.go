package funcs

import (
	"context"
	"strconv"
)

func getDuePlayers(ctx context.Context, client client, s *VarStore) error {
	req := client.QueueAPI.GetDuePlayers(ctx)
	if from := s.Get("from"); from != "" {
		req = req.From(from)
	}
	resp, _, err := req.Execute()
	// Persist a due player so getOnlineCommands can run against a live queue.
	if err == nil && resp != nil && len(resp.Players) > 0 && s.Get("playerId") == "" {
		s.Set("playerId", strconv.FormatInt(resp.Players[0].Id, 10))
	}
	return err
}
