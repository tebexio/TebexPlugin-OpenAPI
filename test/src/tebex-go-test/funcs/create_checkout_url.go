package funcs

import (
	"context"
	TebexPlugin "github.com/tebexio/TebexPlugin"
)

func createCheckoutUrl(ctx context.Context, client client, s *VarStore) error {
	packageId, err := int64Var(s, "packageId")
	if err != nil {
		return err
	}
	body := TebexPlugin.CheckoutRequest{}
	body.SetPackageId(packageId)
	body.SetUsername(optString(s, "username", "TebexDev"))
	_, _, err = client.CheckoutAPI.CreateCheckoutUrl(ctx).CheckoutRequest(body).Execute()
	return err
}
