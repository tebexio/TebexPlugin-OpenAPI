package funcs

import (
	"context"
	"strconv"

	TebexPlugin "github.com/tebexio/TebexPlugin"
)

func createGiftCard(ctx context.Context, client client, s *VarStore) error {
	body := TebexPlugin.CreateGiftCardRequest{Amount: 1}
	body.SetNote("Created by the Plugin API test suite")
	body.SetExpiresAt("2099-12-31 23:59:59")
	resp, _, err := client.GiftCardsAPI.CreateGiftCard(ctx).CreateGiftCardRequest(body).Execute()
	// Persist the new gift card so the read, top-up and void operations use it.
	if err == nil && resp != nil {
		s.Set("giftCardId", strconv.FormatInt(resp.Data.Id, 10))
		s.Set("giftCardCode", resp.Data.Code)
	}
	return err
}
