package funcs

import (
	"context"
)

func getPackage(ctx context.Context, client client, s *VarStore) error {
	packageId, err := int64Var(s, "packageId")
	if err != nil {
		return err
	}
	_, _, err = client.PackagesAPI.GetPackage(ctx, packageId).Execute()
	return err
}
