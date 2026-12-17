package funcs

import (
	"context"
	"strconv"

	TebexPlugin "github.com/tebexio/TebexPlugin"
)

func createCoupon(ctx context.Context, client client, s *VarStore) error {
	body := TebexPlugin.CreateCouponRequest{
		Code:         optString(s, "couponCode", "PLUGINTEST"),
		EffectiveOn:  "basket",
		DiscountType: "percentage",
	}
	body.SetDiscountPercentage(10)
	body.SetDiscountAmount(0)
	body.SetRedeemUnlimited("false")
	body.SetExpireLimit(1)
	body.SetExpireNever("true")
	body.SetStartDate("2025-01-01 00:00:00")
	body.SetBasketType("both")
	body.SetMinimum(0)
	body.SetRedeemLimit(0)
	body.SetDiscountApplicationMethod(0)
	body.SetNote("Created by the Plugin API test suite")
	resp, _, err := client.CouponsAPI.CreateCoupon(ctx).CreateCouponRequest(body).Execute()
	// Persist the new coupon so the delete operations can remove it.
	if err == nil && resp != nil {
		s.Set("couponId", strconv.FormatInt(resp.Data.Id, 10))
		s.Set("couponCode", resp.Data.Code)
	}
	return err
}
