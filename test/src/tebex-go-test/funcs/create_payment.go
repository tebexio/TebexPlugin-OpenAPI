package funcs

import (
	"context"
	TebexPlugin "github.com/tebexio/TebexPlugin"
)

func createPayment(ctx context.Context, client client, s *VarStore) error {
	packageId, err := int64Var(s, "packageId")
	if err != nil {
		return err
	}
	pkg := TebexPlugin.CreatePaymentRequestPackagesInner{Id: packageId}
	pkg.SetOptions(map[string]interface{}{"quantity": 1})
	body := TebexPlugin.CreatePaymentRequest{Price: 0, Packages: []TebexPlugin.CreatePaymentRequestPackagesInner{pkg}}
	body.SetIgn(optString(s, "username", "TebexDev"))
	body.SetNote("Created by the Plugin API test suite")
	_, err = client.PaymentsAPI.CreatePayment(ctx).CreatePaymentRequest(body).Execute()
	return err
}
