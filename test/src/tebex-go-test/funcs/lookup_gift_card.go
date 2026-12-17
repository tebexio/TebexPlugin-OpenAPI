package funcs

import (
	"context"
)

func lookupGiftCard(ctx context.Context, client client, s *VarStore) error {
	code, err := s.require("giftCardCode")
	if err != nil {
		return err
	}
	_, _, err = client.GiftCardsAPI.LookupGiftCard(ctx, code).Execute()
	return err
}
