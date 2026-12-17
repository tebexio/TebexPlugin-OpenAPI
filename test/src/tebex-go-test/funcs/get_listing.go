package funcs

import (
	"context"
)

func getListing(ctx context.Context, client client, s *VarStore) error {
	_, _, err := client.ListingAPI.GetListing(ctx).Execute()
	return err
}
