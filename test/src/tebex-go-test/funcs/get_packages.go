package funcs

import (
	"context"
)

func getPackages(ctx context.Context, client client, s *VarStore) error {
	_, _, err := client.PackagesAPI.GetPackages(ctx).Verbose(true).Execute()
	return err
}
