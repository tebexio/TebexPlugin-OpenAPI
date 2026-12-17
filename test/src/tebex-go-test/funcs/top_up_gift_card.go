package funcs

import (
	"context"
	TebexPlugin "github.com/tebexio/TebexPlugin"
)

func topUpGiftCard(ctx context.Context, client client, s *VarStore) error {
	id, err := int64Var(s, "giftCardId")
	if err != nil {
		return err
	}
	_, _, err = client.GiftCardsAPI.TopUpGiftCard(ctx, id).TopUpGiftCardRequest(TebexPlugin.TopUpGiftCardRequest{Amount: 1}).Execute()
	return err
}
