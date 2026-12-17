package funcs

import (
	"context"
)

func getPlayerLookup(ctx context.Context, client client, s *VarStore) error {
	player, err := s.require("usernameId")
	if err != nil {
		return err
	}
	_, _, err = client.PlayersAPI.GetPlayerLookup(ctx, player).Execute()
	return err
}
