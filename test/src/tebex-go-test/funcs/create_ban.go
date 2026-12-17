package funcs

import (
	"context"
	TebexPlugin "github.com/tebexio/TebexPlugin"
)

func createBan(ctx context.Context, client client, s *VarStore) error {
	body := TebexPlugin.CreateBanRequest{}
	body.SetUser(optString(s, "banUser", "TebexDev"))
	body.SetIp("")
	body.SetReason("Created by the Plugin API test suite")
	_, _, err := client.BansAPI.CreateBan(ctx).CreateBanRequest(body).Execute()
	return err
}
