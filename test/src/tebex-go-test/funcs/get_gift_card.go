package funcs

import (
	"context"
)

func getGiftCard(ctx context.Context, client client, s *VarStore) error {
	id, err := int64Var(s, "giftCardId")
	if err != nil {
		return err
	}
	_, _, err = client.GiftCardsAPI.GetGiftCard(ctx, id).Execute()
	return err
}
