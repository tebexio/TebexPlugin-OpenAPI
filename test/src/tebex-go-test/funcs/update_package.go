package funcs

import (
	"context"
	TebexPlugin "github.com/tebexio/TebexPlugin"
)

func updatePackage(ctx context.Context, client client, s *VarStore) error {
	packageId, err := int64Var(s, "packageId")
	if err != nil {
		return err
	}
	body := TebexPlugin.UpdatePackageRequest{}
	body.SetName(optString(s, "packageName", "VIP"))
	body.SetPrice(9.99)
	body.SetDisabled(false)
	_, err = client.PackagesAPI.UpdatePackage(ctx, packageId).UpdatePackageRequest(body).Execute()
	return err
}
