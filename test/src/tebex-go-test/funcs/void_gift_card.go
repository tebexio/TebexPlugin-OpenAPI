package funcs

import (
	"context"
)

func voidGiftCard(ctx context.Context, client client, s *VarStore) error {
	id, err := int64Var(s, "giftCardId")
	if err != nil {
		return err
	}
	_, _, err = client.GiftCardsAPI.VoidGiftCard(ctx, id).Execute()
	return err
}
