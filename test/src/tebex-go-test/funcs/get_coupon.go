package funcs

import (
	"context"
)

func getCoupon(ctx context.Context, client client, s *VarStore) error {
	id, err := int64Var(s, "couponId")
	if err != nil {
		return err
	}
	_, _, err = client.CouponsAPI.GetCoupon(ctx, id).Execute()
	return err
}
