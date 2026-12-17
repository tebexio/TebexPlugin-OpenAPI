package funcs

import (
	"context"
	"time"

	TebexPlugin "github.com/tebexio/TebexPlugin"
)

func sendEvents(ctx context.Context, client client, s *VarStore) error {
	player, err := s.require("usernameId")
	if err != nil {
		return err
	}
	ev := TebexPlugin.Event{
		UsernameId: player,
		EventType:  "server.join",
		EventDate:  time.Now().UTC().Format("2006-01-02 15:04:05"),
	}
	ev.SetIp("127.0.0.1")
	_, err = client.EventsAPI.SendEvents(ctx).Event([]TebexPlugin.Event{ev}).Execute()
	return err
}
