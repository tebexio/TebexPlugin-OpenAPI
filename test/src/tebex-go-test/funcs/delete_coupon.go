package funcs

import (
	"context"
)

func deleteCoupon(ctx context.Context, client client, s *VarStore) error {
	id, err := int64Var(s, "couponId")
	if err != nil {
		return err
	}
	_, err = client.CouponsAPI.DeleteCoupon(ctx, id).Execute()
	return err
}
