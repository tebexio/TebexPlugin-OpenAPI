package funcs

import (
	"context"
)

func getCoupons(ctx context.Context, client client, s *VarStore) error {
	_, _, err := client.CouponsAPI.GetCoupons(ctx).Page(1).Execute()
	return err
}
