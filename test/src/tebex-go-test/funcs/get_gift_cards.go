package funcs

import (
	"context"
)

func getGiftCards(ctx context.Context, client client, s *VarStore) error {
	_, _, err := client.GiftCardsAPI.GetGiftCards(ctx).Paginated(optString(s, "paginated", "true")).Page(1).Execute()
	return err
}
