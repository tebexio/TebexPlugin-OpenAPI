package funcs

import (
	"context"
)

func getPlayerPackages(ctx context.Context, client client, s *VarStore) error {
	player, err := s.require("usernameId")
	if err != nil {
		return err
	}
	req := client.PlayersAPI.GetPlayerPackages(ctx, player)
	if filter := s.Get("packageFilter"); filter != "" {
		req = req.Package_(filter)
	}
	_, _, err = req.Execute()
	return err
}
