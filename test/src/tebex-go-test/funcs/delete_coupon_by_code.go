package funcs

import (
	"context"
)

func deleteCouponByCode(ctx context.Context, client client, s *VarStore) error {
	code, err := s.require("couponCode")
	if err != nil {
		return err
	}
	_, err = client.CouponsAPI.DeleteCouponByCode(ctx, code).Execute()
	return err
}
